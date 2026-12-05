// Package crm reads the tenant's CRM: contacts, their events and consents. The CRM owns that
// data; this service connects with a read-only role and never writes it.
package crm

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/audience"
	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/compile"
)

// Tenant is the company using the platform.
type Tenant struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Sector   string `json:"sector"`
	Currency string `json:"currency"`
}

// Overview is the tenant's CRM at a glance.
type Overview struct {
	Tenant       Tenant `json:"tenant"`
	Contacts     int    `json:"contacts"`
	SMSGranted   int    `json:"sms_granted"`
	EmailGranted int    `json:"email_granted"`
	Events       Events `json:"events"`
}

// Events is how many events of each type exist.
type Events struct {
	PageView int `json:"page_view"`
	CartAdd  int `json:"cart_add"`
	Purchase int `json:"purchase"`
}

// Reader reads the CRM database.
type Reader struct {
	db *pgxpool.Pool
}

func NewReader(db *pgxpool.Pool) *Reader { return &Reader{db: db} }

// Overview counts the tenant's contacts, consents and events.
func (r *Reader) Overview(ctx context.Context) (Overview, error) {
	var o Overview
	err := r.db.QueryRow(ctx, `
		SELECT t.id, t.name, t.sector, t.currency,
		  (SELECT COUNT(*) FROM crm.contacts),
		  (SELECT COUNT(*) FROM crm.consents WHERE channel = 'sms'   AND status = 'granted'),
		  (SELECT COUNT(*) FROM crm.consents WHERE channel = 'email' AND status = 'granted'),
		  (SELECT COUNT(*) FROM crm.events WHERE type = 'page_view'),
		  (SELECT COUNT(*) FROM crm.events WHERE type = 'cart_add'),
		  (SELECT COUNT(*) FROM crm.events WHERE type = 'purchase')
		FROM crm.tenant t`,
	).Scan(&o.Tenant.ID, &o.Tenant.Name, &o.Tenant.Sector, &o.Tenant.Currency,
		&o.Contacts, &o.SMSGranted, &o.EmailGranted,
		&o.Events.PageView, &o.Events.CartAdd, &o.Events.Purchase)
	return o, err
}

// Catalog is the tenant's catalog: our CRM schema's fields, with the values its data holds.
func (r *Reader) Catalog(ctx context.Context) (catalog.Catalog, error) {
	read := func(col string) ([]string, error) {
		// col is one of the constants below, never input.
		rows, _ := r.db.Query(ctx, `SELECT `+col+` FROM crm.contacts GROUP BY `+col+` ORDER BY COUNT(*) DESC`)
		return pgx.CollectRows(rows, pgx.RowTo[string])
	}
	var v catalog.Values
	var err error
	if v.Cities, err = read("city"); err != nil {
		return catalog.Catalog{}, err
	}
	if v.Countries, err = read("country"); err != nil {
		return catalog.Catalog{}, err
	}
	if v.Languages, err = read("language"); err != nil {
		return catalog.Catalog{}, err
	}
	c := catalog.CRM(v)
	if err := r.db.QueryRow(ctx, `SELECT currency FROM crm.tenant`).Scan(&c.Currency); err != nil {
		return catalog.Catalog{}, err
	}
	return c, nil
}

// Count runs a compiled audience query. Read-only transaction, bounded time (D12).
func (r *Reader) Count(ctx context.Context, q audience.Query) (compile.Counts, error) {
	var c compile.Counts
	err := r.readOnly(ctx, func(tx pgx.Tx) error {
		sql, args := q.Sql()
		return tx.QueryRow(ctx, sql, args...).Scan(&c.Total, &c.SMS, &c.Email, &c.Both)
	})
	return c, err
}

// Breakdown runs a compiled breakdown query (value, count rows).
func (r *Reader) Breakdown(ctx context.Context, q audience.Query) ([]audience.Group, error) {
	var out []audience.Group
	err := r.readOnly(ctx, func(tx pgx.Tx) error {
		sql, args := q.Sql()
		rows, _ := tx.Query(ctx, sql, args...)
		var err error
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[audience.Group])
		return err
	})
	return out, err
}

func (r *Reader) readOnly(ctx context.Context, f func(pgx.Tx) error) error {
	return pgx.BeginTxFunc(ctx, r.db, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL statement_timeout = '5s'`); err != nil {
			return err
		}
		return f(tx)
	})
}
