// Package seed fills an empty database with fake tenants, customers, consents and events.
//
// The data is generated once, at first boot, relative to the moment the seed runs
// (anchor_at in seed_runs), and is deterministic for a given anchor. See README.md.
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

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// Run seeds the database unless seed_runs already has a row, in which case it does nothing.
// Migrations must already be applied. Everything is written in one transaction.
func Run(ctx context.Context, d *sql.DB, now time.Time) error {
	now = now.UTC().Truncate(time.Second)

	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("seed: begin: %w", err)
	}
	defer tx.Rollback()

	var runs int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM seed_runs`).Scan(&runs); err != nil {
		return fmt.Errorf("seed: read seed_runs: %w", err)
	}
	if runs > 0 {
		return nil
	}

	if err := insert(ctx, tx, generate(now)); err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO seed_runs(version, anchor_at, created_at) VALUES (?, ?, ?)`,
		Version, ts(now), ts(now)); err != nil {
		return fmt.Errorf("seed: record run: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("seed: commit: %w", err)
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

func status(c consent) string {
	if c.granted {
		return "granted"
	}
	return "denied"
}

func insert(ctx context.Context, tx *sql.Tx, data []tenantData) error {
	prep := func(q string) (*sql.Stmt, error) { return tx.PrepareContext(ctx, q) }
	tenantStmt, err := prep(`INSERT INTO tenants(id, name, sector, currency) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer tenantStmt.Close()
	custStmt, err := prep(`INSERT INTO customers(tenant_id, first_name, last_name, email, phone, city, country, birth_date, gender, signup_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer custStmt.Close()
	consentStmt, err := prep(`INSERT INTO consents(tenant_id, customer_id, channel, status, updated_at) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer consentStmt.Close()
	ev, err := newEventBatcher(ctx, tx)
	if err != nil {
		return err
	}
	defer ev.close()

	for _, td := range data {
		p := td.p
		if _, err := tenantStmt.ExecContext(ctx, p.id, p.name, sector, currency); err != nil {
			return fmt.Errorf("tenant %s: %w", p.id, err)
		}
		for _, c := range td.customers {
			res, err := custStmt.ExecContext(ctx, p.id, c.first, c.last, c.email, c.phone, c.city, c.country,
				c.birthDate, c.gender, ts(c.signupAt))
			if err != nil {
				return fmt.Errorf("customer %s/%s: %w", p.id, c.email, err)
			}
			id, err := res.LastInsertId()
			if err != nil {
				return err
			}
			for _, ch := range []struct {
				name string
				c    consent
			}{{"sms", c.sms}, {"email", c.mail}} {
				if _, err := consentStmt.ExecContext(ctx, p.id, id, ch.name, status(ch.c), ts(ch.c.at)); err != nil {
					return fmt.Errorf("consent %s/%d: %w", p.id, id, err)
				}
			}
			for _, e := range c.events {
				if err := ev.add(p.id, id, e.typ, ts(e.at), nullStr(e.category), nullStr(e.product), nullInt(e.amount)); err != nil {
					return fmt.Errorf("events %s: %w", p.id, err)
				}
			}
		}
	}
	return ev.flush()
}

// eventBatcher inserts events eventBatch rows per statement; one row per Exec is the
// bottleneck of the seed otherwise.
const eventBatch = 250

type eventBatcher struct {
	ctx  context.Context
	tx   *sql.Tx
	full *sql.Stmt
	args []any
}

const eventCols = `INSERT INTO events(tenant_id, customer_id, type, occurred_at, category, product, amount_minor) VALUES `

func eventSQL(rows int) string {
	return eventCols + strings.TrimSuffix(strings.Repeat("(?, ?, ?, ?, ?, ?, ?),", rows), ",")
}

func newEventBatcher(ctx context.Context, tx *sql.Tx) (*eventBatcher, error) {
	st, err := tx.PrepareContext(ctx, eventSQL(eventBatch))
	if err != nil {
		return nil, err
	}
	return &eventBatcher{ctx: ctx, tx: tx, full: st, args: make([]any, 0, eventBatch*7)}, nil
}

func (b *eventBatcher) add(row ...any) error {
	b.args = append(b.args, row...)
	if len(b.args) == cap(b.args) {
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
	_, err := b.tx.ExecContext(b.ctx, eventSQL(len(b.args)/7), b.args...)
	b.args = b.args[:0]
	return err
}

func (b *eventBatcher) close() { b.full.Close() }
