// Package campaign owns the brand's campaigns: brief → (later) segment, messages, approval, sending.
package campaign

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"io/fs"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rsemihkoca/scc/scc-backend/internal/db"
)

//go:embed migrations/*.sql
var migrations embed.FS

// FileName is the SQLite file of this store inside a cell's data directory.
const FileName = "campaigns.db"

// MaxBriefRunes bounds the brief: it is untrusted input that will go to the LLM.
const MaxBriefRunes = 2000

var ErrInvalidBrief = errors.New("brief must be 1–2000 characters")

type Campaign struct {
	ID        int64  `json:"id"`
	Brief     string `json:"brief"`
	CreatedBy string `json:"created_by"`
	CreatedAt string `json:"created_at"`
}

type Store struct{ db *sql.DB }

// Open opens the store and applies migrations.
func Open(ctx context.Context, path string) (*Store, error) {
	d, err := db.Open(path, false)
	if err != nil {
		return nil, err
	}
	sub, _ := fs.Sub(migrations, "migrations")
	if err := db.Migrate(ctx, d, sub); err != nil {
		d.Close()
		return nil, err
	}
	return &Store{db: d}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Create stores a new campaign with its brief.
func (s *Store) Create(ctx context.Context, brief, user string, now time.Time) (Campaign, error) {
	brief = strings.TrimSpace(brief)
	if brief == "" || utf8.RuneCountInString(brief) > MaxBriefRunes {
		return Campaign{}, ErrInvalidBrief
	}
	c := Campaign{Brief: brief, CreatedBy: user, CreatedAt: now.UTC().Format(time.RFC3339)}
	res, err := s.db.ExecContext(ctx, `INSERT INTO campaigns(brief, created_by, created_at) VALUES (?, ?, ?)`, c.Brief, c.CreatedBy, c.CreatedAt)
	if err != nil {
		return Campaign{}, err
	}
	c.ID, err = res.LastInsertId()
	return c, err
}

// List returns campaigns, newest first.
func (s *Store) List(ctx context.Context, limit int) ([]Campaign, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, brief, created_by, created_at FROM campaigns ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Campaign{}
	for rows.Next() {
		var c Campaign
		if err := rows.Scan(&c.ID, &c.Brief, &c.CreatedBy, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Get returns one campaign.
func (s *Store) Get(ctx context.Context, id int64) (Campaign, error) {
	var c Campaign
	err := s.db.QueryRowContext(ctx, `SELECT id, brief, created_by, created_at FROM campaigns WHERE id = ?`, id).
		Scan(&c.ID, &c.Brief, &c.CreatedBy, &c.CreatedAt)
	return c, err
}
