package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/sending"
)

// The sending endpoints: a campaign's progress, and pause / resume / stop.

type progressOutput struct{ Body sending.Progress }

func registerSending(api huma.API, h handlers) {
	huma.Get(api, "/api/campaigns/{id}/progress", h.progress, op("campaign-progress", "Deliveries per channel and status, counted now"))
	huma.Post(api, "/api/campaigns/{id}/pause", h.pause, op("pause-campaign", "No new message goes out until resumed"))
	huma.Post(api, "/api/campaigns/{id}/resume", h.resume, op("resume-campaign", "Sending continues where it stopped"))
	huma.Post(api, "/api/campaigns/{id}/stop", h.stop, op("stop-campaign", "Stop for good: what was not sent is cancelled"))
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
