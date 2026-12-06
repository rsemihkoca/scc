package crm

import (
	"context"
	"errors"
	pg "github.com/go-jet/jet/v2/postgres"
	"scc/brief-service/briefdb"
	ct "scc/dsl/crm/table"
	"strconv"
	"strings"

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
	LastName  string // the email body may use it, and the city
	City      string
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
	sql, args := pg.SELECT(ctc.FirstName, ctc.LastName, ctc.City, address, pg.EXISTS(granted)).FROM(ctc).WHERE(ctc.ID.EQ(pg.Int(contactID))).Sql()
	err := c.db.QueryRow(ctx, sql, args...).Scan(&r.FirstName, &r.LastName, &r.City, &r.Address, &r.Consent)
	if errors.Is(err, pgx.ErrNoRows) {
		return Reachable{}, ErrUnknownContact
	}
	return r, err
}

// Person is who a delivery is for, as the deliveries list shows them: the address masked.
type Person struct {
	Name  string `json:"name"`
	City  string `json:"city"`
	Phone string `json:"phone" doc:"masked: +90 *** *** 45 67"`
	Email string `json:"email" doc:"masked: a***@example.com"`
}

// People returns the people behind contact ids (unknown ids are left out).
func (c *Contacts) People(ctx context.Context, ids []int64) (map[int64]Person, error) {
	out := map[int64]Person{}
	if len(ids) == 0 {
		return out, nil
	}
	x := ct.Contacts
	sql, args := pg.SELECT(x.ID, x.FirstName, x.LastName, x.City, x.Phone, x.Email).FROM(x).WHERE(briefdb.AnyID(x.ID, ids)).Sql()
	rows, err := c.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var first, last, city, phone, email string
		if err := rows.Scan(&id, &first, &last, &city, &phone, &email); err != nil {
			return nil, err
		}
		out[id] = Person{Name: first + " " + last, City: city, Phone: maskPhone(phone), Email: maskEmail(email)}
	}
	return out, rows.Err()
}

// Search returns the ids of contacts whose name contains q (case-insensitive), or whose id is q.
func (c *Contacts) Search(ctx context.Context, q string, limit int) ([]int64, error) {
	x := ct.Contacts
	like := pg.String("%" + strings.ToLower(strings.TrimSpace(q)) + "%")
	cond := pg.LOWER(x.FirstName.CONCAT(pg.String(" ")).CONCAT(x.LastName)).LIKE(like)
	if id, err := strconv.ParseInt(strings.TrimPrefix(strings.TrimSpace(q), "#"), 10, 64); err == nil {
		cond = cond.OR(x.ID.EQ(pg.Int(id)))
	}
	sql, args := pg.SELECT(x.ID).FROM(x).WHERE(cond).LIMIT(int64(limit)).Sql()
	rows, _ := c.db.Query(ctx, sql, args...)
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func maskPhone(p string) string {
	if len(p) < 6 {
		return "***"
	}
	return p[:3] + " *** *** " + p[len(p)-4:len(p)-2] + " " + p[len(p)-2:]
}

func maskEmail(e string) string {
	user, domain, ok := strings.Cut(e, "@")
	if !ok || user == "" {
		return "***"
	}
	r := []rune(user)
	return string(r[0]) + "***@" + domain
}
