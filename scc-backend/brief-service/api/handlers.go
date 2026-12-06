package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/crm"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planning"
)

type handlers struct{ d Deps }

// Inputs and outputs (Huma reads path, body and validation rules from these).
type (
	briefID struct {
		ID int64 `path:"id" minimum:"1"`
	}
	createInput struct {
		Body struct {
			Text string `json:"text" minLength:"1" maxLength:"2000" doc:"what the marketer wants, in their own words"`
		}
	}
	answerInput struct {
		ID   int64 `path:"id" minimum:"1"`
		Body AnswerRequest
	}
	undoInput struct {
		ID   int64 `path:"id" minimum:"1"`
		Body struct {
			PlanID int64 `json:"plan_id" minimum:"1" doc:"the rejected plan being undone (stale check)"`
		}
	}
	viewOutput     struct{ Body View }
	listOutput     struct{ Body []brief.Brief }
	overviewOutput struct{ Body crm.Overview }
)

func (h handlers) overview(ctx context.Context, _ *struct{}) (*overviewOutput, error) {
	o, err := h.d.CRM.Overview(ctx)
	if err != nil {
		return nil, h.fail(err)
	}
	return &overviewOutput{o}, nil
}

func (h handlers) listBriefs(ctx context.Context, _ *struct{}) (*listOutput, error) {
	list, err := h.d.Briefs.List(ctx, 100)
	if err != nil {
		return nil, h.fail(err)
	}
	return &listOutput{list}, nil
}

func (h handlers) createBrief(ctx context.Context, in *createInput) (*viewOutput, error) {
	return h.view(h.d.Planning.Create(ctx, in.Body.Text))
}

func (h handlers) getBrief(ctx context.Context, in *briefID) (*viewOutput, error) {
	return h.view(h.d.Planning.Get(ctx, in.ID))
}

func (h handlers) answerBrief(ctx context.Context, in *answerInput) (*viewOutput, error) {
	req, err := in.Body.toDomain()
	if err != nil {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	return h.view(h.d.Planning.Answer(ctx, in.ID, req))
}

func (h handlers) replanBrief(ctx context.Context, in *briefID) (*viewOutput, error) {
	return h.view(h.d.Planning.Replan(ctx, in.ID))
}

func (h handlers) undoAnswer(ctx context.Context, in *undoInput) (*viewOutput, error) {
	return h.view(h.d.Planning.Undo(ctx, in.ID, in.Body.PlanID))
}

func (h handlers) view(v planning.View, err error) (*viewOutput, error) {
	if err != nil {
		return nil, h.fail(err)
	}
	return &viewOutput{toView(v)}, nil
}

// fail maps domain errors to HTTP errors, in one place. Errors use RFC 9457 problem details.
func (h handlers) fail(err error) error {
	var bad *planning.BadAnswerError
	switch {
	case errors.Is(err, brief.ErrInvalidText), errors.As(err, &bad):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, brief.ErrNotFound):
		return huma.Error404NotFound(err.Error())
	case errors.Is(err, planning.ErrNoQuestions), errors.Is(err, planning.ErrStale), errors.Is(err, brief.ErrBadTransition),
		errors.Is(err, planning.ErrBusy), errors.Is(err, planning.ErrNothingToUndo), errors.Is(err, planning.ErrNotRetryable), errors.Is(err, brief.ErrStaleVersion):
		return huma.Error409Conflict(err.Error())
	}
	h.d.Log.Error("request", "err", err)
	return huma.Error500InternalServerError("internal error")
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func readiness(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Ready != nil {
			if err := d.Ready(r.Context()); err != nil {
				d.Log.Warn("not ready", "err", err) // the reason stays in the log, not in the response
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
