package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
)

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func overview(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		o, err := d.CRM.Overview(r.Context())
		if err != nil {
			d.Log.Error("overview", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusOK, o)
	}
}

func createBrief(d Deps) http.HandlerFunc {
	type request struct {
		Text string `json:"text"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "body must be JSON: {\"text\": \"...\"}")
			return
		}
		b, err := d.Briefs.Create(r.Context(), req.Text, time.Now())
		if errors.Is(err, brief.ErrInvalidText) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		if err != nil {
			d.Log.Error("create brief", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		d.Log.Info("brief created", "id", b.ID)
		writeJSON(w, http.StatusCreated, b)
	}
}

func listBriefs(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := d.Briefs.List(r.Context(), 100)
		if err != nil {
			d.Log.Error("list briefs", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func getBrief(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeError(w, http.StatusNotFound, brief.ErrNotFound.Error())
			return
		}
		b, err := d.Briefs.Get(r.Context(), id)
		if errors.Is(err, brief.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		if err != nil {
			d.Log.Error("get brief", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusOK, b)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
