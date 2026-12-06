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

// Create stores a new draft brief as version 1, with its first plan record (normally the
// "not planned yet" placeholder), in one transaction: a brief never exists without a plan.
func (s *Store) Create(ctx context.Context, text string, now time.Time, first PlanRecord) (Brief, error) {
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
		if _, err := tx.Exec(ctx, `INSERT INTO brief_versions (brief_id, version, text, source, created_at) VALUES ($1, 1, $2, $3, $4)`,
			b.ID, b.Text, FromUser, b.CreatedAt); err != nil {
			return err
		}
		first.BriefVersion = 1
		_, err := insertPlan(ctx, tx, b.ID, first)
		return err
	})
	return b, err
}

// ErrStaleVersion: the brief changed since the caller read it (another tab, a double submit).
var ErrStaleVersion = errors.New("the brief has changed since it was read")

// AddVersion stores the next version, if the brief is still at version expected.
// The version's first plan record (the "planning" placeholder) is stored with it, in the same
// transaction: until the attempt finishes, every reader sees that this version is being planned.
func (s *Store) AddVersion(ctx context.Context, id int64, expected int, text string, source Source, now time.Time, first PlanRecord) (Brief, error) {
	text, err := CleanText(text)
	if err != nil {
		return Brief{}, err
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var v int
		err := tx.QueryRow(ctx, `UPDATE briefs SET text = $3, version = version + 1 WHERE id = $1 AND version = $2 RETURNING version`,
			id, expected, text).Scan(&v)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrStaleVersion
		}
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO brief_versions (brief_id, version, text, source, created_at) VALUES ($1, $2, $3, $4, $5)`,
			id, v, text, source, now.UTC().Truncate(time.Second)); err != nil {
			return err
		}
		first.BriefVersion = v
		_, err = insertPlan(ctx, tx, id, first)
		return err
	})
	if err != nil {
		return Brief{}, err
	}
	return s.Get(ctx, id)
}

// Record stores a plan attempt and, if move is set, moves the brief to next, in one transaction,
// and only if the brief is still at the attempt's version (ErrStaleVersion) and the lifecycle
// allows the move (ErrBadTransition). Nothing is stored otherwise.
func (s *Store) Record(ctx context.Context, briefID int64, p PlanRecord, next Status, move bool) (Brief, error) {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var current int
		if err := tx.QueryRow(ctx, `SELECT version FROM briefs WHERE id = $1 FOR UPDATE`, briefID).Scan(&current); err != nil {
			return err
		}
		if current != p.BriefVersion {
			return ErrStaleVersion
		}
		if move {
			tag, err := tx.Exec(ctx, `UPDATE briefs SET status = $2 WHERE id = $1 AND status = ANY($3)`, briefID, next, allowedFrom(next))
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return fmt.Errorf("%w: to %s", ErrBadTransition, next)
			}
		}
		_, err := insertPlan(ctx, tx, briefID, p)
		return err
	})
	if err != nil {
		return Brief{}, err
	}
	return s.Get(ctx, briefID)
}

// allowedFrom lists the statuses that may move to next.
func allowedFrom(next Status) []string {
	var out []string
	for from := range transitions {
		if from.CanMoveTo(next) {
			out = append(out, string(from))
		}
	}
	return out
}

func insertPlan(ctx context.Context, tx pgx.Tx, briefID int64, p PlanRecord) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, `INSERT INTO plans (brief_id, brief_version, reference_at, status, model,
		prompt_version, raw_output, result, duration_ms, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		briefID, p.BriefVersion, p.ReferenceAt, p.Status, p.Model, p.PromptVersion, p.RawOutput,
		p.Result, p.DurationMS, p.CreatedAt).Scan(&id)
	return id, err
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
	ReferenceAt   time.Time       `json:"reference_at"`
	Status        string          `json:"status"`
	Model         string          `json:"model"`
	PromptVersion string          `json:"prompt_version"`
	RawOutput     string          `json:"-"`
	Result        json.RawMessage `json:"result"`
	DurationMS    int             `json:"duration_ms"`
	CreatedAt     time.Time       `json:"created_at"`
}

// LatestPlan returns the newest planning attempt (every brief has one from its creation).
func (s *Store) LatestPlan(ctx context.Context, briefID int64) (PlanRecord, error) {
	var p PlanRecord
	err := s.db.QueryRow(ctx, `SELECT id, brief_version, reference_at, status, model, prompt_version,
		raw_output, result, duration_ms, created_at FROM plans WHERE brief_id = $1 ORDER BY id DESC LIMIT 1`, briefID).
		Scan(&p.ID, &p.BriefVersion, &p.ReferenceAt, &p.Status, &p.Model, &p.PromptVersion,
			&p.RawOutput, &p.Result, &p.DurationMS, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return PlanRecord{}, ErrNotFound
	}
	return p, err
}

// PlanFor returns the newest planning attempt of one version.
func (s *Store) PlanFor(ctx context.Context, briefID int64, version int) (PlanRecord, error) {
	var p PlanRecord
	err := s.db.QueryRow(ctx, `SELECT id, brief_version, reference_at, status, model, prompt_version,
		raw_output, result, duration_ms, created_at FROM plans WHERE brief_id = $1 AND brief_version = $2
		ORDER BY id DESC LIMIT 1`, briefID, version).
		Scan(&p.ID, &p.BriefVersion, &p.ReferenceAt, &p.Status, &p.Model, &p.PromptVersion,
			&p.RawOutput, &p.Result, &p.DurationMS, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return PlanRecord{}, ErrNotFound
	}
	return p, err
}

// BudgetError: the AI budget for the day or the month is used up (D25).
type BudgetError struct{ Msg string }

func (e *BudgetError) Error() string { return e.Msg }

// SpendAI takes one AI request from the budget, or returns *BudgetError. Days and months are
// counted in loc. One at a time (advisory lock), so two requests cannot both take the last one.
func (s *Store) SpendAI(ctx context.Context, daily, monthly int, now time.Time, loc *time.Location) error {
	local := now.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	month := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(25)`); err != nil {
			return err
		}
		var today, thisMonth int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FILTER (WHERE at >= $1), COUNT(*) FROM ai_requests WHERE at >= $2`,
			day, month).Scan(&today, &thisMonth); err != nil {
			return err
		}
		switch {
		case today >= daily:
			return &BudgetError{fmt.Sprintf("The AI limit of %d requests a day is used up; it resets at midnight. Recorded briefs (the examples) still work.", daily)}
		case thisMonth >= monthly:
			return &BudgetError{fmt.Sprintf("The AI limit of %d requests a month is used up. Recorded briefs (the examples) still work.", monthly)}
		}
		_, err := tx.Exec(ctx, `INSERT INTO ai_requests (at) VALUES ($1)`, now.UTC())
		return err
	})
}
