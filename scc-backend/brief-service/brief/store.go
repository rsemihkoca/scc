package brief

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/brief-service/briefdb"
	t "scc/brief-service/briefdb/table"
)

var ErrNotFound = errors.New("brief not found")

// Store keeps briefs, their versions and their plans (schema: scc-db/brief/schema.sql). Every
// query is built with Jet (D34).
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// DB is the brief database (the campaign store shares it; tests read it).
func (s *Store) DB() *pgxpool.Pool { return s.db }

var (
	briefColumns   = briefdb.Named(t.Briefs.ID, t.Briefs.UID, t.Briefs.Text, t.Briefs.Version, t.Briefs.Status, t.Briefs.CreatedAt)
	versionColumns = briefdb.Named(t.BriefVersions.Version, t.BriefVersions.Text, t.BriefVersions.Source, t.BriefVersions.CreatedAt, t.BriefVersions.Restated)
	planColumns    = briefdb.Named(t.Plans.ID, t.Plans.BriefVersion, t.Plans.ReferenceAt, t.Plans.Status, t.Plans.Model,
		t.Plans.PromptVersion, t.Plans.RawOutput, t.Plans.Result, t.Plans.DurationMs, t.Plans.CreatedAt, t.Plans.TraceID)
)

// Create stores a new draft brief as version 1, with its first plan record (normally the
// "planning" placeholder), in one transaction: a brief never exists without a plan.
func (s *Store) Create(ctx context.Context, text string, now time.Time, first PlanRecord) (Brief, error) {
	text, err := CleanText(text)
	if err != nil {
		return Brief{}, err
	}
	b := Brief{Text: text, Version: 1, Status: Draft, CreatedAt: now.UTC().Truncate(time.Second)}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		insert := t.Briefs.INSERT(t.Briefs.Text, t.Briefs.Version, t.Briefs.Status, t.Briefs.CreatedAt).
			VALUES(b.Text, 1, string(b.Status), b.CreatedAt).RETURNING(t.Briefs.ID, t.Briefs.UID)
		if err := briefdb.Scan(ctx, tx, insert, &b.ID, &b.UID); err != nil {
			return err
		}
		if err := insertVersion(ctx, tx, b.ID, 1, b.Text, FromUser, b.CreatedAt); err != nil {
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

// AddVersion stores the next version, if the brief is still at version expected. The version's
// first plan record (the "planning" placeholder) is stored with it, in the same transaction: until
// the attempt finishes, every reader sees that this version is being planned.
func (s *Store) AddVersion(ctx context.Context, id int64, expected int, text string, source Source, now time.Time, first PlanRecord) (Brief, error) {
	text, err := CleanText(text)
	if err != nil {
		return Brief{}, err
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		bump := t.Briefs.UPDATE(t.Briefs.Text, t.Briefs.Version).
			SET(pg.String(text), t.Briefs.Version.ADD(pg.Int(1))).
			WHERE(t.Briefs.ID.EQ(pg.Int(id)).AND(t.Briefs.Version.EQ(pg.Int(int64(expected))))).
			RETURNING(t.Briefs.Version)
		var v int
		err := briefdb.Scan(ctx, tx, bump, &v)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrStaleVersion
		}
		if err != nil {
			return err
		}
		if err := insertVersion(ctx, tx, id, v, text, source, now.UTC().Truncate(time.Second)); err != nil {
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
		lock := pg.SELECT(t.Briefs.Version).FROM(t.Briefs).WHERE(t.Briefs.ID.EQ(pg.Int(briefID))).FOR(pg.UPDATE())
		var current int
		if err := briefdb.Scan(ctx, tx, lock, &current); err != nil {
			return err
		}
		if current != p.BriefVersion {
			return ErrStaleVersion
		}
		for _, e := range events {
			m := Moves[e]
			move := t.Briefs.UPDATE(t.Briefs.Status).SET(pg.String(string(m.To))).
				WHERE(t.Briefs.ID.EQ(pg.Int(briefID)).AND(t.Briefs.Status.IN(statuses(m.From)...)))
			n, err := briefdb.Exec(ctx, tx, move)
			if err != nil {
				return err
			}
			if n == 0 {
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

func statuses(ss []Status) []pg.Expression {
	out := make([]pg.Expression, len(ss))
	for i, st := range ss {
		out[i] = pg.String(string(st))
	}
	return out
}

func insertVersion(ctx context.Context, tx pgx.Tx, briefID int64, version int, text string, source Source, at time.Time) error {
	_, err := briefdb.Exec(ctx, tx, t.BriefVersions.
		INSERT(t.BriefVersions.BriefID, t.BriefVersions.Version, t.BriefVersions.Text, t.BriefVersions.Source, t.BriefVersions.CreatedAt).
		VALUES(briefID, version, text, string(source), at))
	return err
}

func insertPlan(ctx context.Context, tx pgx.Tx, briefID int64, p PlanRecord) (int64, error) {
	var id int64
	err := briefdb.Scan(ctx, tx, t.Plans.
		INSERT(t.Plans.BriefID, t.Plans.BriefVersion, t.Plans.ReferenceAt, t.Plans.Status, t.Plans.Model, t.Plans.PromptVersion,
			t.Plans.RawOutput, t.Plans.Result, t.Plans.DurationMs, t.Plans.CreatedAt, t.Plans.TraceID).
		VALUES(briefID, p.BriefVersion, p.ReferenceAt, p.Status, p.Model, p.PromptVersion, p.RawOutput, pg.Json([]byte(p.Result)),
			p.DurationMS, p.CreatedAt, p.TraceID).
		RETURNING(t.Plans.ID), &id)
	return id, err
}

// Get returns one brief.
func (s *Store) Get(ctx context.Context, id int64) (Brief, error) {
	b, err := briefdb.One[Brief](ctx, s.db, briefdb.Select(briefColumns).FROM(t.Briefs).WHERE(t.Briefs.ID.EQ(pg.Int(id))))
	if errors.Is(err, pgx.ErrNoRows) {
		return Brief{}, ErrNotFound
	}
	b.CreatedAt = b.CreatedAt.UTC()
	return b, err
}

// List returns the newest briefs first.
func (s *Store) List(ctx context.Context, limit int) ([]Brief, error) {
	list, err := briefdb.All[Brief](ctx, s.db, briefdb.Select(briefColumns).FROM(t.Briefs).
		ORDER_BY(t.Briefs.ID.DESC()).LIMIT(int64(limit)))
	for i := range list {
		list[i].CreatedAt = list[i].CreatedAt.UTC()
	}
	return list, err
}

// ByUID finds a brief by its public id.
func (s *Store) ByUID(ctx context.Context, uid string) (Brief, error) {
	parsed, err := uuid.Parse(uid)
	if err != nil {
		return Brief{}, ErrNotFound
	}
	list, err := briefdb.All[Brief](ctx, s.db, briefdb.Select(briefColumns).FROM(t.Briefs).WHERE(t.Briefs.UID.EQ(pg.UUID(parsed))))
	if err != nil {
		return Brief{}, err
	}
	if len(list) == 0 {
		return Brief{}, ErrNotFound
	}
	return list[0], nil
}

// UIDOf is a brief's public id.
func (s *Store) UIDOf(ctx context.Context, id int64) (string, error) {
	var uid string
	err := briefdb.Scan(ctx, s.db, pg.SELECT(t.Briefs.UID).FROM(t.Briefs).WHERE(t.Briefs.ID.EQ(pg.Int(id))), &uid)
	return uid, err
}

// SetRestated keeps the AI's one-brief reading of a clarified version (the version's text is not
// changed: it is what was planned, D15).
func (s *Store) SetRestated(ctx context.Context, id int64, version int, restated string) error {
	v := t.BriefVersions
	_, err := briefdb.Exec(ctx, s.db, v.UPDATE(v.Restated).SET(restated).
		WHERE(v.BriefID.EQ(pg.Int(id)).AND(v.Version.EQ(pg.Int(int64(version))))))
	return err
}

// Versions returns every version of a brief, oldest first.
func (s *Store) Versions(ctx context.Context, id int64) ([]Version, error) {
	vs, err := briefdb.All[Version](ctx, s.db, briefdb.Select(versionColumns).FROM(t.BriefVersions).
		WHERE(t.BriefVersions.BriefID.EQ(pg.Int(id))).ORDER_BY(t.BriefVersions.Version))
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
	TraceID       string          `db:"trace_id"` // the attempt's trace: follow it in Grafana Tempo
}

// newestPlan returns the newest plan row matching where.
func (s *Store) newestPlan(ctx context.Context, where pg.BoolExpression) (PlanRecord, error) {
	p, err := briefdb.One[PlanRecord](ctx, s.db, briefdb.Select(planColumns).FROM(t.Plans).
		WHERE(where).ORDER_BY(t.Plans.ID.DESC()).LIMIT(1))
	if errors.Is(err, pgx.ErrNoRows) {
		return PlanRecord{}, ErrNotFound
	}
	return p, err
}

// Plans returns every planning attempt of a brief, oldest first.
func (s *Store) Plans(ctx context.Context, briefID int64) ([]PlanRecord, error) {
	return briefdb.All[PlanRecord](ctx, s.db, briefdb.Select(planColumns).FROM(t.Plans).
		WHERE(t.Plans.BriefID.EQ(pg.Int(briefID))).ORDER_BY(t.Plans.ID))
}

// LatestPlan returns the newest planning attempt (every brief has one from its creation).
func (s *Store) LatestPlan(ctx context.Context, briefID int64) (PlanRecord, error) {
	return s.newestPlan(ctx, t.Plans.BriefID.EQ(pg.Int(briefID)))
}

// PlanFor returns the newest planning attempt of one version.
func (s *Store) PlanFor(ctx context.Context, briefID int64, version int) (PlanRecord, error) {
	return s.newestPlan(ctx, t.Plans.BriefID.EQ(pg.Int(briefID)).AND(t.Plans.BriefVersion.EQ(pg.Int(int64(version)))))
}

// Interrupted returns the briefs whose newest attempt is still "planning": at startup, attempts
// the previous process did not finish.
func (s *Store) Interrupted(ctx context.Context) ([]Brief, error) {
	newest := pg.SELECT(t.Plans.Status).FROM(t.Plans).WHERE(t.Plans.BriefID.EQ(t.Briefs.ID)).ORDER_BY(t.Plans.ID.DESC()).LIMIT(1)
	return briefdb.All[Brief](ctx, s.db, briefdb.Select(briefColumns).FROM(t.Briefs).
		WHERE(pg.StringExp(newest).EQ(pg.String("planning"))))
}
