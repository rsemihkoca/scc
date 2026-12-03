package brief

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("brief not found")

// Store keeps briefs in the brief database. Its schema is scc-db/brief/init/01-schema.sql.
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// Create stores a new draft brief.
func (s *Store) Create(ctx context.Context, text string, now time.Time) (Brief, error) {
	text, err := CleanText(text)
	if err != nil {
		return Brief{}, err
	}
	b := Brief{Text: text, Status: Draft, CreatedAt: now.UTC().Truncate(time.Second)}
	err = s.db.QueryRow(ctx,
		`INSERT INTO briefs (text, status, created_at) VALUES ($1, $2, $3) RETURNING id`,
		b.Text, b.Status, b.CreatedAt,
	).Scan(&b.ID)
	return b, err
}

// Get returns one brief.
func (s *Store) Get(ctx context.Context, id int64) (Brief, error) {
	rows, _ := s.db.Query(ctx, `SELECT id, text, status, created_at FROM briefs WHERE id = $1`, id)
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
	rows, _ := s.db.Query(ctx, `SELECT id, text, status, created_at FROM briefs ORDER BY id DESC LIMIT $1`, limit)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Brief])
	for i := range list {
		list[i].CreatedAt = list[i].CreatedAt.UTC()
	}
	if list == nil {
		list = []Brief{}
	}
	return list, err
}
