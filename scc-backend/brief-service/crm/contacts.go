package crm

import (
	"context"
	"errors"
	pg "github.com/go-jet/jet/v2/postgres"
	ct "github.com/rsemihkoca/scc/scc-backend/dsl/crm/table"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Contacts reads, through the sender role (crm_sender), what one send needs right before it goes
// out (D23): the first name, the address and whether the contact still grants the channel.
type Contacts struct {
	db *pgxpool.Pool
}

func NewContacts(db *pgxpool.Pool) *Contacts { return &Contacts{db: db} }

// Reachable is one contact on one channel, now.
type Reachable struct {
	FirstName string
	Address   string // the phone for sms, the email for email
	Consent   bool   // granted on this channel now
}

// ErrUnknownContact: the contact no longer exists in the CRM.
var ErrUnknownContact = errors.New("contact not found in the CRM")

// Reach returns the contact's name, address and consent on channel ("sms" or "email").
func (c *Contacts) Reach(ctx context.Context, contactID int64, channel string) (Reachable, error) {
	var r Reachable
	ctc, cs := ct.Contacts, ct.Consents
	address := ctc.Email
	if channel == "sms" {
		address = ctc.Phone
	}
	granted := pg.SELECT(cs.ContactID).FROM(cs).
		WHERE(cs.ContactID.EQ(ctc.ID).AND(cs.Channel.EQ(pg.String(channel))).AND(cs.Status.EQ(pg.String("granted"))))
	sql, args := pg.SELECT(ctc.FirstName, address, pg.EXISTS(granted)).FROM(ctc).WHERE(ctc.ID.EQ(pg.Int(contactID))).Sql()
	err := c.db.QueryRow(ctx, sql, args...).Scan(&r.FirstName, &r.Address, &r.Consent)
	if errors.Is(err, pgx.ErrNoRows) {
		return Reachable{}, ErrUnknownContact
	}
	return r, err
}
