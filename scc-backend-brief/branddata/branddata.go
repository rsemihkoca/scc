// Package branddata reads the brand's customer data and consents. The data platform (the seed
// stands in for it) owns them; this service's database role can only SELECT them.
package branddata

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Brand is the brand this service serves.
type Brand struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Sector   string `json:"sector"`
	Currency string `json:"currency"`
}

// Overview is the brand at a glance.
type Overview struct {
	Brand        Brand  `json:"brand"`
	Customers    int    `json:"customers"`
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

// Reader reads the customer and consent schemas.
type Reader struct {
	db *pgxpool.Pool
}

func NewReader(db *pgxpool.Pool) *Reader { return &Reader{db: db} }

// Overview counts the brand's customers, consents and events.
func (r *Reader) Overview(ctx context.Context) (Overview, error) {
	var o Overview
	err := r.db.QueryRow(ctx, `
		SELECT b.id, b.name, b.sector, b.currency,
		  (SELECT COUNT(*) FROM customer.customers),
		  (SELECT COUNT(*) FROM consent.consents WHERE channel = 'sms'   AND status = 'granted'),
		  (SELECT COUNT(*) FROM consent.consents WHERE channel = 'email' AND status = 'granted'),
		  (SELECT COUNT(*) FROM customer.events WHERE type = 'page_view'),
		  (SELECT COUNT(*) FROM customer.events WHERE type = 'cart_add'),
		  (SELECT COUNT(*) FROM customer.events WHERE type = 'purchase')
		FROM customer.brand b`,
	).Scan(&o.Brand.ID, &o.Brand.Name, &o.Brand.Sector, &o.Brand.Currency,
		&o.Customers, &o.SMSGranted, &o.EmailGranted,
		&o.Events.PageView, &o.Events.CartAdd, &o.Events.Purchase)
	return o, err
}
