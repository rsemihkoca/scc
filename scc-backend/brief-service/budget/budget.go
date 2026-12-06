// Package budget is the AI request budget (D25): how many planning attempts may call the AI per
// day and per month. Counted in the brief database, so a restart does not reset it.
package budget

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Budget counts AI requests in ai_requests.
type Budget struct {
	db             *pgxpool.Pool
	Daily, Monthly int
	Location       *time.Location // days and months are counted in the user's zone
}

func New(db *pgxpool.Pool, daily, monthly int, loc *time.Location) *Budget {
	return &Budget{db: db, Daily: daily, Monthly: monthly, Location: loc}
}

// ExceededError: the AI budget for the day or the month is used up (D25).
type ExceededError struct{ Msg string }

func (e *ExceededError) Error() string { return e.Msg }

// Spend takes one AI request from the budget, or returns *ExceededError. Days and months are
// counted in loc. One at a time (advisory lock), so two requests cannot both take the last one.
func (b *Budget) Spend(ctx context.Context, now time.Time) error {
	daily, monthly, loc := b.Daily, b.Monthly, b.Location
	local := now.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	month := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)
	return pgx.BeginFunc(ctx, b.db, func(tx pgx.Tx) error {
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
			return &ExceededError{fmt.Sprintf("The AI limit of %d requests a day is used up; it resets at midnight. Recorded briefs (the examples) still work.", daily)}
		case thisMonth >= monthly:
			return &ExceededError{fmt.Sprintf("The AI limit of %d requests a month is used up. Recorded briefs (the examples) still work.", monthly)}
		}
		_, err := tx.Exec(ctx, `INSERT INTO ai_requests (at) VALUES ($1)`, now.UTC())
		return err
	})
}
