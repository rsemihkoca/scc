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

// DB is the brief database (the campaign store shares it; tests read it).
func (s *Store) DB() *pgxpool.Pool { return s.db }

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

// Record stores a plan attempt and applies what happened (events: none for a failed attempt), in
// one transaction, only if the brief is still at the attempt's version (ErrStaleVersion) and the
// lifecycle allows the event in its status (ErrBadTransition). Nothing is stored otherwise.
func (s *Store) Record(ctx context.Context, briefID int64, p PlanRecord, events ...Event) (Brief, error) {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var current int
		if err := tx.QueryRow(ctx, `SELECT version FROM briefs WHERE id = $1 FOR UPDATE`, briefID).Scan(&current); err != nil {
			return err
		}
		if current != p.BriefVersion {
			return ErrStaleVersion
		}
		for _, e := range events {
			m := Moves[e]
			tag, err := tx.Exec(ctx, `UPDATE briefs SET status = $2 WHERE id = $1 AND status = ANY($3)`, briefID, m.To, m.From)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return fmt.Errorf("%w: %s", ErrBadTransition, e)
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
	b, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Brief])
	if errors.Is(err, pgx.ErrNoRows) {
		return Brief{}, ErrNotFound
	}
	b.CreatedAt = b.CreatedAt.UTC()
	return b, err
}

// List returns the newest briefs first.
func (s *Store) List(ctx context.Context, limit int) ([]Brief, error) {
	rows, _ := s.db.Query(ctx, `SELECT id, text, version, status, created_at FROM briefs ORDER BY id DESC LIMIT $1`, limit)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByName[Brief])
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
	vs, err := pgx.CollectRows(rows, pgx.RowToStructByName[Version])
	for i := range vs {
		vs[i].CreatedAt = vs[i].CreatedAt.UTC()
	}
	return vs, err
}

// PlanRecord is one stored planning attempt (a row of plans; the API has its own view of it).
type PlanRecord struct {
	ID            int64           `db:"id"`
	BriefVersion  int             `db:"brief_version"`
	ReferenceAt   time.Time       `db:"reference_at"`
	Status        string          `db:"status"`
	Model         string          `db:"model"`
	PromptVersion string          `db:"prompt_version"`
	RawOutput     string          `db:"raw_output"`
	Result        json.RawMessage `db:"result"`
	DurationMS    int             `db:"duration_ms"`
	CreatedAt     time.Time       `db:"created_at"`
}

const planColumns = `id, brief_version, reference_at, status, model, prompt_version, raw_output, result, duration_ms, created_at`

// newestPlan returns the newest plan row matching where (a constant condition, never input).
func (s *Store) newestPlan(ctx context.Context, where string, args ...any) (PlanRecord, error) {
	rows, _ := s.db.Query(ctx, `SELECT `+planColumns+` FROM plans WHERE `+where+` ORDER BY id DESC LIMIT 1`, args...)
	p, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[PlanRecord])
	if errors.Is(err, pgx.ErrNoRows) {
		return PlanRecord{}, ErrNotFound
	}
	return p, err
}

// LatestPlan returns the newest planning attempt (every brief has one from its creation).
func (s *Store) LatestPlan(ctx context.Context, briefID int64) (PlanRecord, error) {
	return s.newestPlan(ctx, `brief_id = $1`, briefID)
}

// Interrupted returns the briefs whose newest attempt is still "planning": at startup, attempts
// the previous process did not finish.
func (s *Store) Interrupted(ctx context.Context) ([]Brief, error) {
	rows, _ := s.db.Query(ctx, `SELECT b.id, b.text, b.version, b.status, b.created_at FROM briefs b
		JOIN LATERAL (SELECT status FROM plans p WHERE p.brief_id = b.id ORDER BY p.id DESC LIMIT 1) last ON true
		WHERE last.status = 'planning'`)
	return pgx.CollectRows(rows, pgx.RowToStructByName[Brief])
}

// PlanFor returns the newest planning attempt of one version.
func (s *Store) PlanFor(ctx context.Context, briefID int64, version int) (PlanRecord, error) {
	return s.newestPlan(ctx, `brief_id = $1 AND brief_version = $2`, briefID, version)
}
