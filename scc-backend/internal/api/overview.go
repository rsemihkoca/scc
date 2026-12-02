// Package api holds the HTTP handlers of a cell. A cell serves exactly one brand (D03),
// so no handler takes a brand or tenant from the request.
package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
)

// Overview is what the cell's brand looks like right now.
type Overview struct {
	Brand        Brand          `json:"brand"`
	Customers    int            `json:"customers"`
	SMSGranted   int            `json:"sms_granted"`
	EmailGranted int            `json:"email_granted"`
	Events       map[string]int `json:"events"`
	SeedAnchorAt string         `json:"seed_anchor_at"`
}

type Brand struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Sector   string `json:"sector"`
	Currency string `json:"currency"`
}

// OverviewHandler serves GET /api/overview from the cell's customer data (read-only) and consents.
func OverviewHandler(customers, consents *sql.DB, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ov, err := loadOverview(r.Context(), customers, consents)
		if err != nil {
			log.Error("overview", "err", err)
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			return
		}
		WriteJSON(w, http.StatusOK, ov)
	}
}

func loadOverview(ctx context.Context, customers, consents *sql.DB) (*Overview, error) {
	ov := &Overview{Events: map[string]int{}}
	if err := customers.QueryRowContext(ctx, `
		SELECT b.id, b.name, b.sector, b.currency,
		       (SELECT COUNT(*) FROM customers),
		       COALESCE((SELECT anchor_at FROM seed_runs ORDER BY created_at DESC LIMIT 1), '')
		FROM brand b`,
	).Scan(&ov.Brand.ID, &ov.Brand.Name, &ov.Brand.Sector, &ov.Brand.Currency, &ov.Customers, &ov.SeedAnchorAt); err != nil {
		return nil, err
	}
	if err := consents.QueryRowContext(ctx, `
		SELECT
		  COUNT(*) FILTER (WHERE channel = 'sms' AND status = 'granted'),
		  COUNT(*) FILTER (WHERE channel = 'email' AND status = 'granted')
		FROM consents`,
	).Scan(&ov.SMSGranted, &ov.EmailGranted); err != nil {
		return nil, err
	}
	rows, err := customers.QueryContext(ctx, `SELECT type, COUNT(*) FROM events GROUP BY type`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var t string
		var n int
		if err := rows.Scan(&t, &n); err != nil {
			return nil, err
		}
		ov.Events[t] = n
	}
	return ov, rows.Err()
}

// WriteJSON writes v as a JSON response.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
