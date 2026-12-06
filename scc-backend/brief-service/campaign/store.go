package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store keeps campaigns, their message versions, approvals and frozen recipients (brief database;
// schema: scc-db/brief/init/01-schema.sql).
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

const campaignColumns = `id, brief_id, plan_id, rule, rule_hash, status, message_version, created_at`

// Create stores a brief's campaign, or returns the one it already has (one per brief, D19).
func (s *Store) Create(ctx context.Context, briefID, planID int64, rule json.RawMessage, hash string, now time.Time) (Campaign, error) {
	_, err := s.db.Exec(ctx, `INSERT INTO campaigns (brief_id, plan_id, rule, rule_hash, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (brief_id) DO NOTHING`, briefID, planID, rule, hash, Draft, now.UTC())
	if err != nil {
		return Campaign{}, err
	}
	return s.one(ctx, `brief_id = $1`, briefID)
}

// Get returns one campaign.
func (s *Store) Get(ctx context.Context, id int64) (Campaign, error) {
	return s.one(ctx, `id = $1`, id)
}

// ForBrief returns a brief's campaign.
func (s *Store) ForBrief(ctx context.Context, briefID int64) (Campaign, error) {
	return s.one(ctx, `brief_id = $1`, briefID)
}

func (s *Store) one(ctx context.Context, where string, arg any) (Campaign, error) {
	rows, _ := s.db.Query(ctx, `SELECT `+campaignColumns+` FROM campaigns WHERE `+where, arg)
	c, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Campaign])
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
		err := tx.QueryRow(ctx, `UPDATE campaigns SET message_version = message_version + 1
			WHERE id = $1 AND message_version = $2 AND status = $3 RETURNING message_version`, id, expected, Draft).Scan(&v.Version)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrStaleVersion
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO message_versions (campaign_id, version, source, sms, email_subject, email_body, model, raw_output, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, id, v.Version, v.Source, v.Message.SMS, v.Message.EmailSubject,
			v.Message.EmailBody, v.Model, raw, v.CreatedAt.UTC())
		return err
	})
	return v, err
}

// Versions returns every message version, oldest first.
func (s *Store) Versions(ctx context.Context, id int64) ([]Revision, error) {
	rows, err := s.db.Query(ctx, `SELECT version, source, sms, email_subject, email_body, model, created_at
		FROM message_versions WHERE campaign_id = $1 ORDER BY version`, id)
	if err != nil {
		return nil, err
	}
	out := []Revision{}
	for rows.Next() {
		var v Revision
		if err := rows.Scan(&v.Version, &v.Source, &v.Message.SMS, &v.Message.EmailSubject, &v.Message.EmailBody, &v.Model, &v.CreatedAt); err != nil {
			return nil, err
		}
		v.CreatedAt = v.CreatedAt.UTC()
		out = append(out, v)
	}
	return out, rows.Err()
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
		m := Moves[Approve]
		tag, err := tx.Exec(ctx, `UPDATE campaigns SET status = $2 WHERE id = $1 AND status = ANY($3) AND message_version = $4`,
			id, m.To, m.From, a.MessageVersion)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("%w (or the messages changed since they were shown)", ErrBadTransition)
		}
		acks, err := json.Marshal(a.Acknowledged)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO approvals (campaign_id, message_version, acknowledged, sms_recipients, email_recipients, approved_at)
			VALUES ($1, $2, $3, $4, $5, $6)`, id, a.MessageVersion, acks, a.SMSRecipients, a.EmailRecipients, a.ApprovedAt.UTC()); err != nil {
			return err
		}
		_, err = tx.CopyFrom(ctx, pgx.Identifier{"deliveries"}, []string{"campaign_id", "contact_id", "channel", "status", "created_at"},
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
	m := Moves[e]
	tag, err := tx.Exec(ctx, `UPDATE campaigns SET status = $2 WHERE id = $1 AND status = ANY($3)`, id, m.To, m.From)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s", ErrBadTransition, e)
	}
	return nil
}

// ApprovalOf returns a campaign's approval.
func (s *Store) ApprovalOf(ctx context.Context, id int64) (Approval, error) {
	var a Approval
	var acks []byte
	err := s.db.QueryRow(ctx, `SELECT message_version, acknowledged, sms_recipients, email_recipients, approved_at
		FROM approvals WHERE campaign_id = $1`, id).Scan(&a.MessageVersion, &acks, &a.SMSRecipients, &a.EmailRecipients, &a.ApprovedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Approval{}, ErrNotFound
	}
	if err != nil {
		return Approval{}, err
	}
	a.ApprovedAt = a.ApprovedAt.UTC()
	return a, json.Unmarshal(acks, &a.Acknowledged)
}
