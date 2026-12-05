package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planning"
)

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func readiness(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Ready != nil {
			if err := d.Ready(r.Context()); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable", "error": err.Error()})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	}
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

func createBrief(d Deps) http.HandlerFunc {
	type request struct {
		Text string `json:"text"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if !decode(w, r, &req) {
			return
		}
		v, err := d.Planning.Create(r.Context(), req.Text)
		respond(d, w, v, err, http.StatusCreated)
	}
}

func getBrief(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		v, err := d.Planning.Get(r.Context(), id)
		respond(d, w, v, err, http.StatusOK)
	}
}

func answerBrief(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		var req planning.AnswerRequest
		if !decode(w, r, &req) {
			return
		}
		v, err := d.Planning.Answer(r.Context(), id, req)
		respond(d, w, v, err, http.StatusOK)
	}
}

func replanBrief(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		v, err := d.Planning.Replan(r.Context(), id)
		respond(d, w, v, err, http.StatusOK)
	}
}

// respond maps domain errors to HTTP statuses in one place.
func respond(d Deps, w http.ResponseWriter, v any, err error, okStatus int) {
	switch {
	case err == nil:
		writeJSON(w, okStatus, v)
	case errors.Is(err, brief.ErrInvalidText):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, brief.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, planning.ErrNoQuestions), errors.Is(err, planning.ErrStale), errors.Is(err, brief.ErrBadTransition):
		writeError(w, http.StatusConflict, err.Error())
	default:
		var bad *planning.BadAnswerError
		if errors.As(err, &bad) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		d.Log.Error("request", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "body must be JSON")
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, brief.ErrNotFound.Error())
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
