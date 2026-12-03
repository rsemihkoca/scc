// Package overview answers "what does this brand look like right now?".
package overview

import (
	"context"

	"github.com/rsemihkoca/scc/services/campaign/consents"
	"github.com/rsemihkoca/scc/services/campaign/customers"
)

// Overview is the brand at a glance.
type Overview struct {
	Brand        customers.Brand `json:"brand"`
	Customers    int             `json:"customers"`
	SMSGranted   int             `json:"sms_granted"`
	EmailGranted int             `json:"email_granted"`
	Events       EventCounts     `json:"events"`
}

// EventCounts is how many events of each type exist.
type EventCounts struct {
	PageView int `json:"page_view"`
	CartAdd  int `json:"cart_add"`
	Purchase int `json:"purchase"`
}

// Build reads the overview from the two stores.
func Build(ctx context.Context, cust *customers.Store, cons *consents.Store) (Overview, error) {
	var o Overview
	var err error

	if o.Brand, err = cust.Brand(ctx); err != nil {
		return o, err
	}
	if o.Customers, err = cust.CountCustomers(ctx); err != nil {
		return o, err
	}
	if o.SMSGranted, err = cons.CountGranted(ctx, consents.SMS); err != nil {
		return o, err
	}
	if o.EmailGranted, err = cons.CountGranted(ctx, consents.Email); err != nil {
		return o, err
	}
	if o.Events.PageView, err = cust.CountEvents(ctx, customers.PageView); err != nil {
		return o, err
	}
	if o.Events.CartAdd, err = cust.CountEvents(ctx, customers.CartAdd); err != nil {
		return o, err
	}
	if o.Events.Purchase, err = cust.CountEvents(ctx, customers.Purchase); err != nil {
		return o, err
	}
	return o, nil
}
