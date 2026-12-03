// Package seed fills one brand's empty stores with fake customers, events and consents.
//
// The data is generated once, at the cell's first boot, relative to the moment the seed runs
// (anchor_at in seed_runs), and is deterministic for a given (brand, anchor). See README.md.
package seed

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Version is recorded in seed_runs. Bump it when the generator's output changes.
const Version = "v1"

const (
	sector   = "cosmetics"
	currency = "TRY"
)

// BrandIDs lists the brands the seed knows, in a fixed order.
func BrandIDs() []string {
	ids := make([]string, len(brands))
	for i, p := range brands {
		ids[i] = p.id
	}
	return ids
}

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// Run seeds brandID's customer data store (customers) and consent store (consents), both
// migrated, unless the customer store's seed_runs already has a row.
//
// The two stores are separate SQLite files, so there is no transaction across them. Crash
// safety comes from ordering instead: seed_runs is written last, in its own statement,
// after both stores have committed. If a previous attempt died midway, seed_runs is still
// empty, and this run first deletes whatever partial rows that attempt left in either store.
// Customer ids are assigned explicitly (1..N), so both stores agree on them.
// Run is meant to be called once at boot by a single process per cell.
func Run(ctx context.Context, customers, consents *sql.DB, brandID string, now time.Time) error {
	p := profileByID(brandID)
	if p == nil {
		return fmt.Errorf("seed: unknown brand %q", brandID)
	}
	now = now.UTC().Truncate(time.Second)

	var runs int
	if err := customers.QueryRowContext(ctx, `SELECT COUNT(*) FROM seed_runs`).Scan(&runs); err != nil {
		return fmt.Errorf("seed: read seed_runs: %w", err)
	}
	if runs > 0 {
		return nil
	}

	data := generateBrand(p, now)
	if err := writeCustomerData(ctx, customers, p, data); err != nil {
		return fmt.Errorf("seed %s: customer data: %w", p.id, err)
	}
	if err := writeConsents(ctx, consents, data); err != nil {
		return fmt.Errorf("seed %s: consents: %w", p.id, err)
	}
	if _, err := customers.ExecContext(ctx, `INSERT INTO seed_runs(version, anchor_at, created_at) VALUES (?, ?, ?)`,
		Version, ts(now), ts(now)); err != nil {
		return fmt.Errorf("seed %s: record run: %w", p.id, err)
	}
	return nil
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullInt(n int64) any {
	if n == 0 {
		return nil
	}
	return n
}

func status(c permission) string {
	if c.granted {
		return "granted"
	}
	return "denied"
}

// writeCustomerData replaces the brand row, customers and events in one transaction.
func writeCustomerData(ctx context.Context, d *sql.DB, p *profile, data []customer) error {
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Leftovers of an attempt that crashed before seed_runs was written.
	for _, q := range []string{`DELETE FROM events`, `DELETE FROM customers`, `DELETE FROM brand`} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO brand(id, name, sector, currency) VALUES (?, ?, ?, ?)`,
		p.id, p.name, sector, currency); err != nil {
		return err
	}
	custStmt, err := tx.PrepareContext(ctx, `INSERT INTO customers(id, first_name, last_name, email, phone, language,
		country, city, address, birth_date, gender, signup_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer custStmt.Close()
	ev, err := newEventBatcher(ctx, tx)
	if err != nil {
		return err
	}
	defer ev.close()

	for i, c := range data {
		id := int64(i + 1)
		if _, err := custStmt.ExecContext(ctx, id, c.first, c.last, c.email, c.phone, c.language,
			c.country, c.city, c.address, c.birthDate, c.gender, ts(c.signupAt)); err != nil {
			return fmt.Errorf("customer %s: %w", c.email, err)
		}
		for _, e := range c.events {
			if err := ev.add(id, e.typ, ts(e.at), nullStr(e.category), nullStr(e.product), nullInt(e.amount)); err != nil {
				return fmt.Errorf("events: %w", err)
			}
		}
	}
	if err := ev.flush(); err != nil {
		return err
	}
	return tx.Commit()
}

// writeConsents replaces every consent row in one transaction: one sms and one email row per customer.
func writeConsents(ctx context.Context, d *sql.DB, data []customer) error {
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM consents`); err != nil {
		return err
	}
	st, err := tx.PrepareContext(ctx, `INSERT INTO consents(customer_id, channel, status, updated_at) VALUES (?, 'sms', ?, ?), (?, 'email', ?, ?)`)
	if err != nil {
		return err
	}
	defer st.Close()
	for i, c := range data {
		id := int64(i + 1)
		if _, err := st.ExecContext(ctx, id, status(c.sms), ts(c.sms.at), id, status(c.mail), ts(c.mail.at)); err != nil {
			return fmt.Errorf("customer %d: %w", id, err)
		}
	}
	return tx.Commit()
}

// eventBatcher inserts events eventBatch rows per statement; one row per Exec is the
// bottleneck of the seed otherwise.
const (
	eventBatch = 250
	eventArity = 6
)

type eventBatcher struct {
	ctx  context.Context
	tx   *sql.Tx
	full *sql.Stmt
	args []any
}

func eventSQL(rows int) string {
	return `INSERT INTO events(customer_id, type, occurred_at, category, product, amount_minor) VALUES ` +
		strings.TrimSuffix(strings.Repeat("(?, ?, ?, ?, ?, ?),", rows), ",")
}

func newEventBatcher(ctx context.Context, tx *sql.Tx) (*eventBatcher, error) {
	st, err := tx.PrepareContext(ctx, eventSQL(eventBatch))
	if err != nil {
		return nil, err
	}
	return &eventBatcher{ctx: ctx, tx: tx, full: st, args: make([]any, 0, eventBatch*eventArity)}, nil
}

func (b *eventBatcher) add(row ...any) error {
	b.args = append(b.args, row...)
	if len(b.args) == eventBatch*eventArity {
		if _, err := b.full.ExecContext(b.ctx, b.args...); err != nil {
			return err
		}
		b.args = b.args[:0]
	}
	return nil
}

// flush writes the remaining partial batch, keeping insertion order.
func (b *eventBatcher) flush() error {
	if len(b.args) == 0 {
		return nil
	}
	_, err := b.tx.ExecContext(b.ctx, eventSQL(len(b.args)/eventArity), b.args...)
	b.args = b.args[:0]
	return err
}

func (b *eventBatcher) close() { b.full.Close() }
