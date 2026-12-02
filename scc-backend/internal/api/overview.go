// Package api holds the HTTP handlers.
package api

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
)

// Overview is what the marketer's tenant looks like right now.
type Overview struct {
	Tenant       Tenant         `json:"tenant"`
	Customers    int            `json:"customers"`
	SMSGranted   int            `json:"sms_granted"`
	EmailGranted int            `json:"email_granted"`
	Events       map[string]int `json:"events"`
	SeedAnchorAt string         `json:"seed_anchor_at"`
}

type Tenant struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Sector   string `json:"sector"`
	Currency string `json:"currency"`
}

// OverviewHandler serves GET /api/overview for the session's tenant.
// tenantOf decides the tenant from the request (the session), never from user input.
func OverviewHandler(d *sql.DB, tenantOf func(*http.Request) string, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ov, err := loadOverview(r, d, tenantOf(r))
		if err == sql.ErrNoRows {
			WriteJSON(w, http.StatusNotFound, map[string]string{"error": "tenant not found"})
			return
		}
		if err != nil {
			log.Error("overview", "err", err)
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			return
		}
		WriteJSON(w, http.StatusOK, ov)
	}
}

func loadOverview(r *http.Request, d *sql.DB, tenantID string) (*Overview, error) {
	ctx := r.Context()
	ov := &Overview{Events: map[string]int{}}
	if err := d.QueryRowContext(ctx,
		`SELECT id, name, sector, currency FROM tenants WHERE id = ?`, tenantID,
	).Scan(&ov.Tenant.ID, &ov.Tenant.Name, &ov.Tenant.Sector, &ov.Tenant.Currency); err != nil {
		return nil, err
	}
	if err := d.QueryRowContext(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM customers WHERE tenant_id = ?1),
		  (SELECT COUNT(*) FROM consents WHERE tenant_id = ?1 AND channel = 'sms' AND status = 'granted'),
		  (SELECT COUNT(*) FROM consents WHERE tenant_id = ?1 AND channel = 'email' AND status = 'granted'),
		  COALESCE((SELECT anchor_at FROM seed_runs ORDER BY created_at DESC LIMIT 1), '')`, tenantID,
	).Scan(&ov.Customers, &ov.SMSGranted, &ov.EmailGranted, &ov.SeedAnchorAt); err != nil {
		return nil, err
	}
	rows, err := d.QueryContext(ctx, `SELECT type, COUNT(*) FROM events WHERE tenant_id = ? GROUP BY type`, tenantID)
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
