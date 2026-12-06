package sending

import (
	"context"
	"strings"
	"time"

	"scc/brief-service/crm"

	pg "github.com/go-jet/jet/v2/postgres"

	"scc/brief-service/briefdb"
	t "scc/brief-service/briefdb/table"
)

// The deliveries of a campaign as a list to follow and filter (status, channel), newest change
// first, and every provider call of one delivery: what a log line would say, kept as data.

// Row is one delivery in the list.
type Row struct {
	ID         int64      `json:"id" db:"id"`
	ContactID  int64      `json:"contact_id" db:"contact_id"`
	Channel    string     `json:"channel" db:"channel" enum:"sms,email"`
	Status     Status     `json:"status" db:"status" enum:"pending,sent,failed,skipped_no_consent,skipped_invalid_address,cancelled"`
	Detail     string     `json:"detail" db:"detail"`
	ProviderID string     `json:"provider_id" db:"provider_id"`
	Attempts   int        `json:"attempts" db:"attempts" doc:"provider calls so far"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
	Person     crm.Person `json:"person" db:"-" doc:"who it is for (address masked)"`
}

// Filter selects deliveries; an empty Status or Channel means all.
type Filter struct {
	Status  string `query:"status" enum:"pending,sent,failed,skipped_no_consent,skipped_invalid_address,cancelled," doc:"empty: all"`
	Channel string `query:"channel" enum:"sms,email," doc:"empty: all"`
	Person  string `query:"person" maxLength:"100" doc:"a name (or part of one) or a contact id; empty: everyone"`
	Before  int64  `query:"before" minimum:"0" doc:"the last id of the previous page; 0: the first page"`
	Limit   int    `query:"limit" minimum:"1" maximum:"200" default:"50"`
}

// Page is one page of the list.
type Page struct {
	Rows []Row `json:"rows"`
	Next int64 `json:"next" doc:"pass as before for the next page; 0: no more"`
}

// List returns one page of a campaign's deliveries, by id descending.
func (s *Sender) List(ctx context.Context, campaignID int64, f Filter) (Page, error) {
	d, a := t.Deliveries, t.DeliveryAttempts
	where := d.CampaignID.EQ(pg.Int(campaignID))
	if f.Status != "" {
		where = where.AND(d.Status.EQ(pg.String(f.Status)))
	}
	if f.Channel != "" {
		where = where.AND(d.Channel.EQ(pg.String(f.Channel)))
	}
	if strings.TrimSpace(f.Person) != "" {
		ids, err := s.contacts.Search(ctx, f.Person, 1000)
		if err != nil {
			return Page{}, err
		}
		if len(ids) == 0 {
			return Page{Rows: []Row{}}, nil
		}
		in := make([]pg.Expression, len(ids))
		for i, id := range ids {
			in[i] = pg.Int(id)
		}
		where = where.AND(d.ContactID.IN(in...))
	}
	if f.Before > 0 {
		where = where.AND(d.ID.LT(pg.Int(f.Before)))
	}
	attempts := pg.SELECT(pg.COUNT(pg.STAR)).FROM(a).WHERE(a.DeliveryID.EQ(d.ID))
	rows, err := briefdb.All[Row](ctx, s.db, pg.SELECT(
		d.ID.AS("id"), d.ContactID.AS("contact_id"), d.Channel.AS("channel"), d.Status.AS("status"), d.Detail.AS("detail"),
		d.ProviderID.AS("provider_id"), pg.IntExp(attempts).AS("attempts"), d.UpdatedAt.AS("updated_at"),
	).FROM(d).WHERE(where).ORDER_BY(d.ID.DESC()).LIMIT(int64(f.Limit)))
	if err != nil {
		return Page{}, err
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ContactID
	}
	people, err := s.contacts.People(ctx, ids)
	if err != nil {
		return Page{}, err
	}
	for i := range rows {
		rows[i].Person = people[rows[i].ContactID]
	}
	p := Page{Rows: rows}
	if len(rows) == f.Limit {
		p.Next = rows[len(rows)-1].ID
	}
	return p, nil
}

// Attempt is one provider call of a delivery.
type Attempt struct {
	Attempt    int       `json:"attempt" db:"attempt"`
	Outcome    string    `json:"outcome" db:"outcome" enum:"accepted,throttled,rejected,unreachable"`
	Detail     string    `json:"detail" db:"detail"`
	DurationMS int       `json:"duration_ms" db:"duration_ms"`
	At         time.Time `json:"at" db:"at"`
}

// Attempts returns every provider call of one delivery, oldest first.
func (s *Sender) Attempts(ctx context.Context, deliveryID int64) ([]Attempt, error) {
	a := t.DeliveryAttempts
	return briefdb.All[Attempt](ctx, s.db, briefdb.Select(briefdb.Named(a.Attempt, a.Outcome, a.Detail, a.DurationMs, a.At)).
		FROM(a).WHERE(a.DeliveryID.EQ(pg.Int(deliveryID))).ORDER_BY(a.ID))
}
