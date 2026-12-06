// Package crm reads the tenant's CRM: contacts, their events and consents. The CRM owns that
// data; this service connects with a read-only role and never writes it.
package crm

import (
	"context"
	"fmt"
	pg "github.com/go-jet/jet/v2/postgres"
	ct "github.com/rsemihkoca/scc/scc-backend/dsl/crm/table"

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
	n := 0
	count := func(from pg.ReadableTable, where pg.BoolExpression) pg.Projection {
		n++ // a sub-select is a projection with a name
		return pg.SELECT(pg.COUNT(pg.STAR)).FROM(from).WHERE(where).AS(fmt.Sprintf("count_%d", n))
	}
	granted := func(ch string) pg.BoolExpression {
		return ct.Consents.Channel.EQ(pg.String(ch)).AND(ct.Consents.Status.EQ(pg.String("granted")))
	}
	events := func(kind string) pg.BoolExpression { return ct.Events.Type.EQ(pg.String(kind)) }
	stmt := pg.SELECT(ct.Tenant.ID, ct.Tenant.Name, ct.Tenant.Sector, ct.Tenant.Currency,
		count(ct.Contacts, ct.Contacts.ID.IS_NOT_NULL()), count(ct.Consents, granted("sms")), count(ct.Consents, granted("email")),
		count(ct.Events, events("page_view")), count(ct.Events, events("cart_add")), count(ct.Events, events("purchase")),
	).FROM(ct.Tenant)
	var o Overview
	sql, args := stmt.Sql()
	err := r.db.QueryRow(ctx, sql, args...).Scan(&o.Tenant.ID, &o.Tenant.Name, &o.Tenant.Sector, &o.Tenant.Currency,
		&o.Contacts, &o.SMSGranted, &o.EmailGranted, &o.Events.PageView, &o.Events.CartAdd, &o.Events.Purchase)
	return o, err
}

// Catalog is the tenant's catalog: our CRM schema's fields, with the values its data holds (most
// common first).
func (r *Reader) Catalog(ctx context.Context) (catalog.Catalog, error) {
	read := func(col pg.ColumnString) ([]string, error) {
		sql, args := pg.SELECT(col).FROM(ct.Contacts).GROUP_BY(col).ORDER_BY(pg.COUNT(pg.STAR).DESC(), col).Sql()
		rows, _ := r.db.Query(ctx, sql, args...)
		return pgx.CollectRows(rows, pgx.RowTo[string])
	}
	var v catalog.Values
	var err error
	if v.Cities, err = read(ct.Contacts.City); err != nil {
		return catalog.Catalog{}, err
	}
	if v.Countries, err = read(ct.Contacts.Country); err != nil {
		return catalog.Catalog{}, err
	}
	if v.Languages, err = read(ct.Contacts.Language); err != nil {
		return catalog.Catalog{}, err
	}
	c := catalog.CRM(v)
	sql, args := pg.SELECT(ct.Tenant.Currency).FROM(ct.Tenant).Sql()
	if err := r.db.QueryRow(ctx, sql, args...).Scan(&c.Currency); err != nil {
		return catalog.Catalog{}, err
	}
	return c, nil
}

// Snapshot runs f's counts in one read-only, repeatable-read transaction: one consistent view of the
// CRM for all of them. Each statement is bounded in time (D12).
func (r *Reader) Snapshot(ctx context.Context, f func(count audience.CountFunc) error) error {
	return r.readOnly(ctx, func(tx pgx.Tx) error {
		return f(func(ctx context.Context, q audience.Query) (compile.Counts, error) {
			var c compile.Counts
			sql, args := q.Sql()
			err := tx.QueryRow(ctx, sql, args...).Scan(&c.Total, &c.SMS, &c.Email, &c.Both)
			return c, err
		})
	})
}

// Consented is one contact matching a rule, and the channels it granted.
type Consented struct {
	ID    int64
	SMS   bool
	Email bool
}

// Recipients runs a compiled recipients query (compile.Recipients) in one read-only snapshot.
func (r *Reader) Recipients(ctx context.Context, q audience.Query) ([]Consented, error) {
	var out []Consented
	err := r.readOnly(ctx, func(tx pgx.Tx) error {
		sql, args := q.Sql()
		rows, _ := tx.Query(ctx, sql, args...)
		var err error
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Consented])
		return err
	})
	return out, err
}

// Names reads first names through the sender role (crm_sender): the only reader of personal data,
// used to fill {{first_name}} (D28). The audience side (Reader) cannot read names.
type Names struct {
	db *pgxpool.Pool
}

func NewNames(db *pgxpool.Pool) *Names { return &Names{db: db} }

// FirstNames returns the first name of each contact id.
func (n *Names) FirstNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	in := make([]pg.Expression, len(ids))
	for i, id := range ids {
		in[i] = pg.Int(id)
	}
	sql, args := pg.SELECT(ct.Contacts.ID, ct.Contacts.FirstName).FROM(ct.Contacts).WHERE(ct.Contacts.ID.IN(in...)).Sql()
	rows, err := n.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(ids))
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

func (r *Reader) readOnly(ctx context.Context, f func(pgx.Tx) error) error {
	// The statement timeout is the crm_reader role's default (scc-db/crm/init/03-roles.sql): one source.
	return pgx.BeginTxFunc(ctx, r.db, pgx.TxOptions{AccessMode: pgx.ReadOnly, IsoLevel: pgx.RepeatableRead}, f)
}
