package brief

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("brief not found")

// Store keeps briefs, their versions and their plans. Schema: scc-db/brief/init/01-schema.sql.
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// Create stores a new draft brief as version 1.
func (s *Store) Create(ctx context.Context, text string, now time.Time) (Brief, error) {
	text, err := CleanText(text)
	if err != nil {
		return Brief{}, err
	}
	b := Brief{Text: text, Version: 1, Status: Draft, CreatedAt: now.UTC().Truncate(time.Second)}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO briefs (text, version, status, created_at) VALUES ($1, 1, $2, $3) RETURNING id`,
			b.Text, b.Status, b.CreatedAt).Scan(&b.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO brief_versions (brief_id, version, text, source, created_at) VALUES ($1, 1, $2, $3, $4)`,
			b.ID, b.Text, FromUser, b.CreatedAt)
		return err
	})
	return b, err
}

// AddVersion stores a new version and makes it the brief's text.
func (s *Store) AddVersion(ctx context.Context, id int64, text string, source Source, now time.Time) (Brief, error) {
	text, err := CleanText(text)
	if err != nil {
		return Brief{}, err
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var v int
		if err := tx.QueryRow(ctx, `UPDATE briefs SET text = $2, version = version + 1 WHERE id = $1 RETURNING version`,
			id, text).Scan(&v); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO brief_versions (brief_id, version, text, source, created_at) VALUES ($1, $2, $3, $4, $5)`,
			id, v, text, source, now.UTC().Truncate(time.Second))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Brief{}, ErrNotFound
	}
	if err != nil {
		return Brief{}, err
	}
	return s.Get(ctx, id)
}

// SetStatus moves a brief to next, if its lifecycle allows it.
func (s *Store) SetStatus(ctx context.Context, id int64, next Status) error {
	b, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if !b.Status.CanMoveTo(next) {
		return fmt.Errorf("%w: %s -> %s", ErrBadTransition, b.Status, next)
	}
	_, err = s.db.Exec(ctx, `UPDATE briefs SET status = $2 WHERE id = $1`, id, next)
	return err
}

// Get returns one brief.
func (s *Store) Get(ctx context.Context, id int64) (Brief, error) {
	rows, _ := s.db.Query(ctx, `SELECT id, text, version, status, created_at FROM briefs WHERE id = $1`, id)
	b, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Brief])
	if errors.Is(err, pgx.ErrNoRows) {
		return Brief{}, ErrNotFound
	}
	b.CreatedAt = b.CreatedAt.UTC()
	return b, err
}

// List returns the newest briefs first.
func (s *Store) List(ctx context.Context, limit int) ([]Brief, error) {
	rows, _ := s.db.Query(ctx, `SELECT id, text, version, status, created_at FROM briefs ORDER BY id DESC LIMIT $1`, limit)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Brief])
	for i := range list {
		list[i].CreatedAt = list[i].CreatedAt.UTC()
	}
	if list == nil {
		list = []Brief{}
	}
	return list, err
}

// Versions returns every version of a brief, oldest first.
func (s *Store) Versions(ctx context.Context, id int64) ([]Version, error) {
	rows, _ := s.db.Query(ctx, `SELECT version, text, source, created_at FROM brief_versions WHERE brief_id = $1 ORDER BY version`, id)
	vs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Version])
	for i := range vs {
		vs[i].CreatedAt = vs[i].CreatedAt.UTC()
	}
	return vs, err
}

// PlanRecord is one stored planning attempt.
type PlanRecord struct {
	ID            int64           `json:"id"`
	BriefVersion  int             `json:"brief_version"`
	Round         int             `json:"round"`
	ReferenceAt   time.Time       `json:"reference_at"`
	Status        string          `json:"status"`
	Model         string          `json:"model"`
	PromptVersion string          `json:"prompt_version"`
	RawOutput     string          `json:"-"`
	Result        json.RawMessage `json:"result"`
	DurationMS    int             `json:"duration_ms"`
	CreatedAt     time.Time       `json:"created_at"`
}

// AddPlan stores a planning attempt. Never updated.
func (s *Store) AddPlan(ctx context.Context, briefID int64, p PlanRecord) (PlanRecord, error) {
	err := s.db.QueryRow(ctx, `INSERT INTO plans (brief_id, brief_version, round, reference_at, status, model,
		prompt_version, raw_output, result, duration_ms, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
		briefID, p.BriefVersion, p.Round, p.ReferenceAt, p.Status, p.Model, p.PromptVersion, p.RawOutput,
		p.Result, p.DurationMS, p.CreatedAt).Scan(&p.ID)
	return p, err
}

// LatestPlan returns the newest planning attempt, or nil if there is none.
func (s *Store) LatestPlan(ctx context.Context, briefID int64) (*PlanRecord, error) {
	var p PlanRecord
	err := s.db.QueryRow(ctx, `SELECT id, brief_version, round, reference_at, status, model, prompt_version,
		raw_output, result, duration_ms, created_at FROM plans WHERE brief_id = $1 ORDER BY id DESC LIMIT 1`, briefID).
		Scan(&p.ID, &p.BriefVersion, &p.Round, &p.ReferenceAt, &p.Status, &p.Model, &p.PromptVersion,
			&p.RawOutput, &p.Result, &p.DurationMS, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}
