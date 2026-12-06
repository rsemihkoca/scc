package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/brief-service/briefdb"
	t "scc/brief-service/briefdb/table"
)

// Store keeps campaigns, their message versions, approvals and frozen recipients (brief database;
// schema: scc-db/brief/schema.sql). Every query is built with Jet (D34).
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

var campaignColumns = briefdb.Named(t.Campaigns.ID, t.Campaigns.BriefID, t.Campaigns.PlanID, t.Campaigns.Rule,
	t.Campaigns.RuleHash, t.Campaigns.Status, t.Campaigns.MessageVersion, t.Campaigns.CreatedAt)

// revisionRow is a message_versions row (the message's three texts are columns).
type revisionRow struct {
	Version      int       `db:"version"`
	Source       Source    `db:"source"`
	SMS          string    `db:"sms"`
	EmailSubject string    `db:"email_subject"`
	EmailBody    string    `db:"email_body"`
	Model        string    `db:"model"`
	CreatedAt    time.Time `db:"created_at"`
}

var revisionColumns = briefdb.Named(t.MessageVersions.Version, t.MessageVersions.Source, t.MessageVersions.Sms,
	t.MessageVersions.EmailSubject, t.MessageVersions.EmailBody, t.MessageVersions.Model, t.MessageVersions.CreatedAt)

// Create stores a brief's campaign, or returns the one it already has (one per brief, D19).
func (s *Store) Create(ctx context.Context, briefID, planID int64, rule json.RawMessage, hash string, now time.Time) (Campaign, error) {
	c := t.Campaigns
	_, err := briefdb.Exec(ctx, s.db, c.INSERT(c.BriefID, c.PlanID, c.Rule, c.RuleHash, c.Status, c.CreatedAt).
		VALUES(briefID, planID, pg.Json([]byte(rule)), hash, string(Draft), now.UTC()).
		ON_CONFLICT(c.BriefID).DO_NOTHING())
	if err != nil {
		return Campaign{}, err
	}
	return s.one(ctx, c.BriefID.EQ(pg.Int(briefID)))
}

// Get returns one campaign.
func (s *Store) Get(ctx context.Context, id int64) (Campaign, error) {
	return s.one(ctx, t.Campaigns.ID.EQ(pg.Int(id)))
}

// ForBrief returns a brief's campaign.
func (s *Store) ForBrief(ctx context.Context, briefID int64) (Campaign, error) {
	return s.one(ctx, t.Campaigns.BriefID.EQ(pg.Int(briefID)))
}

func (s *Store) one(ctx context.Context, where pg.BoolExpression) (Campaign, error) {
	c, err := briefdb.One[Campaign](ctx, s.db, briefdb.Select(campaignColumns).FROM(t.Campaigns).WHERE(where))
	if errors.Is(err, pgx.ErrNoRows) {
		return Campaign{}, ErrNotFound
	}
	c.CreatedAt = c.CreatedAt.UTC()
	return c, err
}

// AddVersion stores the next message version, if the campaign is still a draft at version expected
// (another tab or another marketer may have saved first: ErrStaleVersion).
func (s *Store) AddVersion(ctx context.Context, id int64, expected int, v Revision, raw string) (Revision, error) {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		c := t.Campaigns
		bump := c.UPDATE(c.MessageVersion).SET(c.MessageVersion.ADD(pg.Int(1))).
			WHERE(c.ID.EQ(pg.Int(id)).AND(c.MessageVersion.EQ(pg.Int(int64(expected)))).AND(c.Status.EQ(pg.String(string(Draft))))).
			RETURNING(c.MessageVersion)
		err := briefdb.Scan(ctx, tx, bump, &v.Version)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrStaleVersion
		}
		if err != nil {
			return err
		}
		m := t.MessageVersions
		_, err = briefdb.Exec(ctx, tx, m.INSERT(m.CampaignID, m.Version, m.Source, m.Sms, m.EmailSubject, m.EmailBody, m.Model, m.RawOutput, m.CreatedAt).
			VALUES(id, v.Version, string(v.Source), v.Message.SMS, v.Message.EmailSubject, v.Message.EmailBody, v.Model, raw, v.CreatedAt.UTC()))
		return err
	})
	return v, err
}

// Versions returns every message version, oldest first.
func (s *Store) Versions(ctx context.Context, id int64) ([]Revision, error) {
	rows, err := briefdb.All[revisionRow](ctx, s.db, briefdb.Select(revisionColumns).FROM(t.MessageVersions).
		WHERE(t.MessageVersions.CampaignID.EQ(pg.Int(id))).ORDER_BY(t.MessageVersions.Version))
	out := make([]Revision, len(rows))
	for i, r := range rows {
		out[i] = Revision{Version: r.Version, Source: r.Source, Model: r.Model, CreatedAt: r.CreatedAt.UTC(),
			Message: Message{SMS: r.SMS, EmailSubject: r.EmailSubject, EmailBody: r.EmailBody}}
	}
	return out, err
}

// Recipient is one contact on one channel.
type Recipient struct {
	ContactID int64
	Channel   string
}

// Approve applies the approval in one transaction: the campaign moves (only from draft, only if its
// latest message version is the one approved), the approval is stored and the recipients are
// frozen (D17), each contact once per channel (D27). then runs last, in the same transaction
// (sending enqueues the jobs there); nil: the campaign stays approved.
func (s *Store) Approve(ctx context.Context, id int64, a Approval, recipients []Recipient, then func(ctx context.Context, tx pgx.Tx, id int64) error) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		mv, c := Moves[Approve], t.Campaigns
		from := make([]pg.Expression, len(mv.From))
		for i, st := range mv.From {
			from[i] = pg.String(string(st))
		}
		n, err := briefdb.Exec(ctx, tx, c.UPDATE(c.Status).SET(pg.String(string(mv.To))).
			WHERE(c.ID.EQ(pg.Int(id)).AND(c.Status.IN(from...)).AND(c.MessageVersion.EQ(pg.Int(int64(a.MessageVersion))))))
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("%w (or the messages changed since they were shown)", ErrBadTransition)
		}
		acks, err := json.Marshal(a.Acknowledged)
		if err != nil {
			return err
		}
		ap := t.Approvals
		if _, err := briefdb.Exec(ctx, tx, ap.INSERT(ap.CampaignID, ap.MessageVersion, ap.Acknowledged, ap.SmsRecipients, ap.EmailRecipients, ap.ApprovedAt, ap.TraceID).
			VALUES(id, a.MessageVersion, pg.Json(acks), a.SMSRecipients, a.EmailRecipients, a.ApprovedAt.UTC(), a.TraceID)); err != nil {
			return err
		}
		// Bulk copy (COPY protocol), not a SQL statement.
		_, err = tx.CopyFrom(ctx, pgx.Identifier{t.Deliveries.TableName()},
			[]string{t.Deliveries.CampaignID.Name(), t.Deliveries.ContactID.Name(), t.Deliveries.Channel.Name(), t.Deliveries.Status.Name(), t.Deliveries.CreatedAt.Name()},
			pgx.CopyFromSlice(len(recipients), func(i int) ([]any, error) {
				return []any{id, recipients[i].ContactID, recipients[i].Channel, "pending", a.ApprovedAt.UTC()}, nil
			}))
		if err != nil || then == nil {
			return err
		}
		return then(ctx, tx, id)
	})
}

// MoveTx applies one lifecycle event inside tx: ErrBadTransition if the campaign is not in a
// status the event may happen in.
func MoveTx(ctx context.Context, tx pgx.Tx, id int64, e Event) error {
	m, c := Moves[e], t.Campaigns
	from := make([]pg.Expression, len(m.From))
	for i, st := range m.From {
		from[i] = pg.String(string(st))
	}
	n, err := briefdb.Exec(ctx, tx, c.UPDATE(c.Status).SET(pg.String(string(m.To))).WHERE(c.ID.EQ(pg.Int(id)).AND(c.Status.IN(from...))))
	if err != nil {
		return err
	}
	if n == 0 {
		var exists int64
		if err := briefdb.Scan(ctx, tx, pg.SELECT(pg.COUNT(pg.STAR)).FROM(c).WHERE(c.ID.EQ(pg.Int(id))), &exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrNotFound // 404, not "status change not allowed"
		}
		return fmt.Errorf("%w: %s", ErrBadTransition, e)
	}
	return nil
}

// approvalRow is an approvals row.
type approvalRow struct {
	MessageVersion  int       `db:"message_version"`
	Acknowledged    []byte    `db:"acknowledged"`
	SMSRecipients   int       `db:"sms_recipients"`
	EmailRecipients int       `db:"email_recipients"`
	ApprovedAt      time.Time `db:"approved_at"`
	TraceID         string    `db:"trace_id"`
}

// ApprovalOf returns a campaign's approval.
func (s *Store) ApprovalOf(ctx context.Context, id int64) (Approval, error) {
	ap := t.Approvals
	cols := briefdb.Named(ap.MessageVersion, ap.Acknowledged, ap.SmsRecipients, ap.EmailRecipients, ap.ApprovedAt, ap.TraceID)
	r, err := briefdb.One[approvalRow](ctx, s.db, briefdb.Select(cols).FROM(ap).WHERE(ap.CampaignID.EQ(pg.Int(id))))
	if errors.Is(err, pgx.ErrNoRows) {
		return Approval{}, ErrNotFound
	}
	if err != nil {
		return Approval{}, err
	}
	a := Approval{MessageVersion: r.MessageVersion, SMSRecipients: r.SMSRecipients, EmailRecipients: r.EmailRecipients, ApprovedAt: r.ApprovedAt.UTC(), TraceID: r.TraceID}
	return a, json.Unmarshal(r.Acknowledged, &a.Acknowledged)
}

// BriefOf is the public id of the brief a campaign was made from.
func (s *Store) BriefOf(ctx context.Context, campaignID int64) (string, error) {
	var uid string
	err := briefdb.Scan(ctx, s.db, pg.SELECT(t.Briefs.UID).FROM(t.Campaigns.INNER_JOIN(t.Briefs, t.Briefs.ID.EQ(t.Campaigns.BriefID))).
		WHERE(t.Campaigns.ID.EQ(pg.Int(campaignID))), &uid)
	return uid, err
}
