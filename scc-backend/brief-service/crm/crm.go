// Package crm reads the tenant's CRM: contacts, their events and consents. The CRM owns that
// data; this service connects with a read-only role and never writes it.
package crm

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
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
