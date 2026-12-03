package brief

import (
	"context"
	_ "embed"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

var ErrNotFound = errors.New("brief not found")

// Store keeps briefs in the brief schema.
type Store struct {
	db *pgxpool.Pool
}

// NewStore creates the briefs table if needed.
func NewStore(ctx context.Context, db *pgxpool.Pool) (*Store, error) {
	if _, err := db.Exec(ctx, schema); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// Create stores a new draft brief.
func (s *Store) Create(ctx context.Context, text string, now time.Time) (Brief, error) {
	text, err := CleanText(text)
	if err != nil {
		return Brief{}, err
	}
	b := Brief{Text: text, Status: Draft, CreatedAt: now.UTC().Truncate(time.Second)}
	err = s.db.QueryRow(ctx,
		`INSERT INTO brief.briefs (text, status, created_at) VALUES ($1, $2, $3) RETURNING id`,
		b.Text, b.Status, b.CreatedAt,
	).Scan(&b.ID)
	return b, err
}

// Get returns one brief.
func (s *Store) Get(ctx context.Context, id int64) (Brief, error) {
	rows, _ := s.db.Query(ctx, `SELECT id, text, status, created_at FROM brief.briefs WHERE id = $1`, id)
	b, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Brief])
	if errors.Is(err, pgx.ErrNoRows) {
		return Brief{}, ErrNotFound
	}
	if err == nil {
		b.CreatedAt = b.CreatedAt.UTC()
	}
	return b, err
}

// List returns the newest briefs first.
func (s *Store) List(ctx context.Context, limit int) ([]Brief, error) {
	rows, _ := s.db.Query(ctx, `SELECT id, text, status, created_at FROM brief.briefs ORDER BY id DESC LIMIT $1`, limit)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Brief])
	for i := range list {
		list[i].CreatedAt = list[i].CreatedAt.UTC()
	}
	if list == nil {
		list = []Brief{}
	}
	return list, err
}
