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

// UserHeader is set by the gateway to the signed-in user's id; TimeZoneHeader to their time zone.
const (
	UserHeader     = "X-SCC-User"
	TimeZoneHeader = "X-SCC-TZ"
)

// CampaignView is a campaign with its current segment (nil before the first plan).
type CampaignView struct {
	campaign.Campaign
	Segment *campaign.Segment `json:"segment"`
}

func userZone(r *http.Request) *time.Location {
	if loc, err := time.LoadLocation(r.Header.Get(TimeZoneHeader)); err == nil && r.Header.Get(TimeZoneHeader) != "" {
		return loc
	}
	return time.UTC
}

// Campaigns registers the campaign endpoints. composer may be nil (tests without planning).
func Campaigns(mux *http.ServeMux, store *campaign.Store, composer *Composer, log *slog.Logger) {
	segment := func(w http.ResponseWriter, r *http.Request, c campaign.Campaign, status int) {
		view := CampaignView{Campaign: c}
		if composer != nil {
			sg, err := composer.Segment(r.Context(), c, userZone(r), time.Now())
			if err != nil {
				log.Error("save segment", "campaign", c.ID, "err", err)
				WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
				return
			}
			view.Segment = &sg
		}
		WriteJSON(w, status, view)
	}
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
		sg, err := store.LatestSegment(r.Context(), c.ID)
		if err != nil {
			log.Error("get segment", "err", err)
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			return
		}
		WriteJSON(w, http.StatusOK, CampaignView{Campaign: c, Segment: sg})
	})
	// Re-plan the audience from the same brief (a new attempt; earlier ones are kept).
	mux.HandleFunc("POST /api/campaigns/{id}/segment", func(w http.ResponseWriter, r *http.Request) {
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
		segment(w, r, c, http.StatusOK)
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
		segment(w, r, c, http.StatusCreated)
	})
}
