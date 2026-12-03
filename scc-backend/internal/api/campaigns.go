package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/internal/campaign"
)

// UserHeader is set by the gateway to the signed-in user's id.
const UserHeader = "X-SCC-User"

// Campaigns registers the campaign endpoints.
func Campaigns(mux *http.ServeMux, store *campaign.Store, log *slog.Logger) {
	mux.HandleFunc("GET /api/campaigns", func(w http.ResponseWriter, r *http.Request) {
		list, err := store.List(r.Context(), 100)
		if err != nil {
			log.Error("list campaigns", "err", err)
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			return
		}
		WriteJSON(w, http.StatusOK, list)
	})
	mux.HandleFunc("GET /api/campaigns/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			WriteJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		c, err := store.Get(r.Context(), id)
		if errors.Is(err, sql.ErrNoRows) {
			WriteJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		if err != nil {
			log.Error("get campaign", "err", err)
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			return
		}
		WriteJSON(w, http.StatusOK, c)
	})
	mux.HandleFunc("POST /api/campaigns", func(w http.ResponseWriter, r *http.Request) {
		user := r.Header.Get(UserHeader)
		if user == "" {
			WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "no user"})
			return
		}
		var body struct {
			Brief string `json:"brief"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
			WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
			return
		}
		c, err := store.Create(r.Context(), body.Brief, user, time.Now())
		if errors.Is(err, campaign.ErrInvalidBrief) {
			WriteJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Brief must be 1–2000 characters"})
			return
		}
		if err != nil {
			log.Error("create campaign", "err", err)
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			return
		}
		log.Info("campaign created", "id", c.ID, "user", user)
		WriteJSON(w, http.StatusCreated, c)
	})
}
