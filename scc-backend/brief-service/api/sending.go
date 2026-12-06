package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"scc/brief-service/sending"
)

// The sending endpoints: start, progress, pause / resume / stop, and retrying failed deliveries.

type (
	progressOutput struct{ Body sending.Progress }
	listInput      struct {
		ID int64 `path:"id" minimum:"1"`
		sending.Filter
	}
	deliveriesOutput struct{ Body sending.Page }
	deliveryID       struct {
		ID int64 `path:"id" minimum:"1"`
	}
	attemptsOutput struct{ Body []sending.Attempt }
)

func registerSending(api huma.API, h handlers) {
	huma.Get(api, "/api/campaigns/{id}/progress", h.progress, op("campaign-progress", "Deliveries per channel and status, counted now"))
	huma.Get(api, "/api/campaigns/{id}/deliveries", h.deliveries, op("list-deliveries", "A campaign's deliveries, filtered by status and channel, newest first"))
	huma.Get(api, "/api/deliveries/{id}/attempts", h.attempts, op("delivery-attempts", "Every provider call of one delivery"))
	huma.Post(api, "/api/campaigns/{id}/start", h.start, op("start-campaign", "Start sending an approved campaign"))
	huma.Post(api, "/api/campaigns/{id}/retry", h.retry, op("retry-deliveries", "Send failed deliveries again: the given ones, or every failed one"))
	huma.Post(api, "/api/campaigns/{id}/pause", h.pause, op("pause-campaign", "No new message goes out until resumed"))
	huma.Post(api, "/api/campaigns/{id}/resume", h.resume, op("resume-campaign", "Sending continues where it stopped"))
	huma.Post(api, "/api/campaigns/{id}/stop", h.stop, op("stop-campaign", "Stop for good: what was not sent is cancelled"))
}

type retryInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body struct {
		DeliveryIDs []int64 `json:"delivery_ids" maxItems:"10000" doc:"the failed deliveries to retry; empty: every failed one"`
	}
}

func (h handlers) start(ctx context.Context, in *campaignID) (*progressOutput, error) {
	return h.sent(h.d.Sending.Launch(ctx, in.ID))
}

func (h handlers) retry(ctx context.Context, in *retryInput) (*progressOutput, error) {
	return h.sent(h.d.Sending.Retry(ctx, in.ID, in.Body.DeliveryIDs))
}

func (h handlers) progress(ctx context.Context, in *campaignID) (*progressOutput, error) {
	return h.sent(h.d.Sending.Progress(ctx, in.ID))
}

func (h handlers) pause(ctx context.Context, in *campaignID) (*progressOutput, error) {
	return h.sent(h.d.Sending.Pause(ctx, in.ID))
}

func (h handlers) resume(ctx context.Context, in *campaignID) (*progressOutput, error) {
	return h.sent(h.d.Sending.Resume(ctx, in.ID))
}

func (h handlers) stop(ctx context.Context, in *campaignID) (*progressOutput, error) {
	return h.sent(h.d.Sending.StopCampaign(ctx, in.ID))
}

func (h handlers) sent(p sending.Progress, err error) (*progressOutput, error) {
	if err != nil {
		return nil, h.fail(err)
	}
	return &progressOutput{p}, nil
}

func (h handlers) deliveries(ctx context.Context, in *listInput) (*deliveriesOutput, error) {
	p, err := h.d.Sending.List(ctx, in.ID, in.Filter)
	if err != nil {
		return nil, h.fail(err)
	}
	return &deliveriesOutput{p}, nil
}

func (h handlers) attempts(ctx context.Context, in *deliveryID) (*attemptsOutput, error) {
	a, err := h.d.Sending.Attempts(ctx, in.ID)
	if err != nil {
		return nil, h.fail(err)
	}
	return &attemptsOutput{a}, nil
}
