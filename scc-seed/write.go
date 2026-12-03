package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// version is recorded in seed_runs. Bump it when the generator's output changes.
const version = "v1"

// seedBrand writes the brand's data in ONE transaction, unless seed_runs already has a row.
// Either everything is there or nothing is: a crash leaves the database empty and the next
// start tries again. Customer ids are assigned explicitly (1..N).
func seedBrand(ctx context.Context, db *pgx.Conn, p *profile, now time.Time) (bool, error) {
	now = now.UTC().Truncate(time.Second)

	tx, err := db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var runs int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM customer.seed_runs`).Scan(&runs); err != nil {
		return false, fmt.Errorf("read seed_runs: %w", err)
	}
	if runs > 0 {
		return false, nil
	}

	data := generateBrand(p, now)

	if _, err := tx.Exec(ctx, `INSERT INTO customer.brand (id, name, sector, currency) VALUES ($1, $2, $3, $4)`,
		p.id, p.name, p.sector, p.currency); err != nil {
		return false, fmt.Errorf("brand: %w", err)
	}
	if err := copyRows(ctx, tx, "customers", customerRows(data)); err != nil {
		return false, err
	}
	if err := copyRows(ctx, tx, "events", eventRows(data)); err != nil {
		return false, err
	}
	if err := copyRows(ctx, tx, "consents", consentRows(data)); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO customer.seed_runs (version, anchor_at, created_at) VALUES ($1, $2, $3)`,
		version, now, now); err != nil {
		return false, fmt.Errorf("seed_runs: %w", err)
	}
	return true, tx.Commit(ctx)
}

// table is a COPY target: its name and columns.
type table struct {
	name pgx.Identifier
	cols []string
}

var tables = map[string]table{
	"customers": {pgx.Identifier{"customer", "customers"}, []string{"id", "first_name", "last_name", "email", "phone",
		"language", "country", "city", "address", "birth_date", "gender", "signup_at"}},
	"events":   {pgx.Identifier{"customer", "events"}, []string{"customer_id", "type", "occurred_at", "category", "product", "amount_minor"}},
	"consents": {pgx.Identifier{"consent", "consents"}, []string{"customer_id", "channel", "status", "updated_at"}},
}

func copyRows(ctx context.Context, tx pgx.Tx, name string, rows [][]any) error {
	t := tables[name]
	if _, err := tx.CopyFrom(ctx, t.name, t.cols, pgx.CopyFromRows(rows)); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func customerRows(data []customer) [][]any {
	rows := make([][]any, len(data))
	for i, c := range data {
		birth, _ := time.Parse("2006-01-02", c.birthDate)
		rows[i] = []any{int64(i + 1), c.first, c.last, c.email, c.phone, c.language, c.country, c.city, c.address,
			birth, c.gender, c.signupAt}
	}
	return rows
}

func eventRows(data []customer) [][]any {
	var rows [][]any
	for i, c := range data {
		for _, e := range c.events {
			rows = append(rows, []any{int64(i + 1), e.typ, e.at, orNull(e.category), orNull(e.product), orNullInt(e.amount)})
		}
	}
	return rows
}

func consentRows(data []customer) [][]any {
	rows := make([][]any, 0, 2*len(data))
	for i, c := range data {
		id := int64(i + 1)
		rows = append(rows, []any{id, "sms", status(c.sms), c.sms.at}, []any{id, "email", status(c.mail), c.mail.at})
	}
	return rows
}

func status(p permission) string {
	if p.granted {
		return "granted"
	}
	return "denied"
}

func orNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func orNullInt(n int64) any {
	if n == 0 {
		return nil
	}
	return n
}
