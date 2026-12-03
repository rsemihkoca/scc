package overview

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/rsemihkoca/scc/services/campaign/consents"
	"github.com/rsemihkoca/scc/services/campaign/customers"
)

// Handler serves GET /api/overview.
func Handler(cust *customers.Store, cons *consents.Store, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		o, err := Build(r.Context(), cust, cons)
		if err != nil {
			log.Error("overview", "err", err)
			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(o)
	}
}
