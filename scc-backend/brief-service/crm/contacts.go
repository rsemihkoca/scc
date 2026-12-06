package crm

import (
	"context"
	"errors"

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
	err := c.db.QueryRow(ctx, `
		SELECT c.first_name,
		       CASE WHEN $2 = 'sms' THEN c.phone ELSE c.email END,
		       EXISTS (SELECT 1 FROM crm.consents x WHERE x.contact_id = c.id AND x.channel = $2 AND x.status = 'granted')
		FROM crm.contacts c WHERE c.id = $1`, contactID, channel).Scan(&r.FirstName, &r.Address, &r.Consent)
	if errors.Is(err, pgx.ErrNoRows) {
		return Reachable{}, ErrUnknownContact
	}
	return r, err
}
