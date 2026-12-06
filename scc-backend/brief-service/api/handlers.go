package api

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"scc/brief-service/brief"
	"scc/brief-service/campaign"
	"scc/brief-service/crm"
	"scc/brief-service/dossier"
	"scc/brief-service/planner"
	"scc/brief-service/planning"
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
	listOutput     struct{ Body []brief.Entry }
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
	list, err := h.d.Briefs.Entries(ctx, 200)
	if err != nil {
		return nil, h.fail(err)
	}
	return &listOutput{list}, nil
}

func (h handlers) createBrief(ctx context.Context, in *createInput) (*viewOutput, error) {
	return h.view(h.d.Planning.Create(ctx, in.Body.Text))
}

func (h handlers) getBrief(ctx context.Context, in *briefID) (*viewOutput, error) {
	gone, err := h.d.Briefs.Deleted(ctx, in.ID)
	if err != nil {
		return nil, h.fail(err)
	}
	if gone { // deleted: off the list and closed, kept only for the record
		return nil, h.fail(brief.ErrNotFound)
	}
	return h.view(h.d.Planning.Get(ctx, in.ID))
}

type briefUID struct {
	UID string `path:"uid" format:"uuid"`
}

func (h handlers) getBriefByUID(ctx context.Context, in *briefUID) (*viewOutput, error) {
	b, err := h.d.Briefs.ByUID(ctx, in.UID)
	if err != nil {
		return nil, h.fail(err)
	}
	return h.getBrief(ctx, &briefID{ID: b.ID})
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
	if err == nil {
		return nil
	}
	var bad *planning.BadAnswerError
	var invalid *campaign.InvalidError
	var refused *campaign.RefusedRequestError
	switch {
	case errors.Is(err, brief.ErrInvalidText), errors.Is(err, brief.ErrFolderName), errors.As(err, &bad), errors.As(err, &invalid), errors.As(err, &refused):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, brief.ErrNotFound), errors.Is(err, campaign.ErrNotFound), errors.Is(err, brief.ErrFolderNotFound):
		return huma.Error404NotFound(err.Error())
	case campaign.IsBudget(err):
		return huma.Error429TooManyRequests(err.Error())
	case errors.Is(err, campaign.ErrStaleVersion), errors.Is(err, campaign.ErrBadTransition), errors.Is(err, campaign.ErrNotReady),
		errors.Is(err, campaign.ErrNoMessage), errors.Is(err, campaign.ErrUnacknowledged), errors.Is(err, campaign.ErrWriting):
		return huma.Error409Conflict(err.Error())
	case errors.As(err, new(*planner.UnusableError)):
		return huma.Error422UnprocessableEntity("The AI could not write usable messages. Try again.")
	case errors.Is(err, planner.ErrNotRecorded):
		return huma.Error503ServiceUnavailable("Demo mode (no ANTHROPIC_API_KEY): messages can only be written with a key. Add one to .env.")
	case errors.Is(err, planner.ErrUnavailable):
		return huma.Error503ServiceUnavailable("The AI service is not available right now. Try again.")
	case errors.Is(err, planning.ErrNoQuestions), errors.Is(err, planning.ErrStale), errors.Is(err, brief.ErrBadTransition),
		errors.Is(err, planning.ErrBusy), errors.Is(err, planning.ErrNothingToUndo), errors.Is(err, planning.ErrNotRetryable), errors.Is(err, brief.ErrStaleVersion):
		return huma.Error409Conflict(err.Error())
	}
	h.d.Log.Error("request", "err", err)
	return huma.Error500InternalServerError("internal error")
}

type statusOutput struct {
	Body struct {
		Status string `json:"status" enum:"ok,ready"`
	}
}

func (h handlers) health(context.Context, *struct{}) (*statusOutput, error) {
	out := &statusOutput{}
	out.Body.Status = "ok"
	return out, nil
}

func (h handlers) readiness(ctx context.Context, _ *struct{}) (*statusOutput, error) {
	if h.d.Ready != nil {
		if err := h.d.Ready(ctx); err != nil {
			h.d.Log.Warn("not ready", "err", err) // the reason stays in the log, not in the response
			return nil, huma.Error503ServiceUnavailable("unavailable")
		}
	}
	out := &statusOutput{}
	out.Body.Status = "ready"
	return out, nil
}

type dossierOutput struct{ Body dossier.Dossier }

func (h handlers) dossier(ctx context.Context, in *briefID) (*dossierOutput, error) {
	d, err := h.d.Dossier.For(ctx, in.ID)
	if err != nil {
		return nil, h.fail(err)
	}
	return &dossierOutput{d}, nil
}
