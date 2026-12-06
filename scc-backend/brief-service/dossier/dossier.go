// Package dossier puts everything about one brief in one document: every version, every planning
// attempt with the AI's raw answer, the campaign, its message versions and approval, how sending
// went, and the deliveries that did not go out with each provider call, each step with its trace.
// One request gives a person, or an AI asked to find a problem, the whole context (end-to-end
// traceability: the data and the traces point at each other through trace ids).
package dossier

import (
	"context"
	"encoding/json"
	"errors"

	"scc/brief-service/brief"
	"scc/brief-service/campaign"
	"scc/brief-service/sending"
)

// TraceURL is where a trace is shown (Jaeger's UI); "" when unknown.
type PlanStep struct {
	ID            int64           `json:"id"`
	BriefVersion  int             `json:"brief_version"`
	Status        string          `json:"status"`
	Model         string          `json:"model"`
	PromptVersion string          `json:"prompt_version"`
	DurationMS    int             `json:"duration_ms"`
	RawOutput     string          `json:"raw_output" doc:"the model's answers as received"`
	Result        json.RawMessage `json:"result" doc:"what the marketer saw"`
	Trace         string          `json:"trace" doc:"link to the attempt's trace; empty when untraced"`
}

type CampaignStep struct {
	Campaign campaign.Campaign   `json:"campaign"`
	Messages []campaign.Revision `json:"messages"`
	Approval []campaign.Approval `json:"approval" doc:"one item once approved"`
	Trace    string              `json:"trace" doc:"the approval's trace (its deliveries continue it)"`
	Progress sending.Progress    `json:"progress"`
	Problems []ProblemDelivery          `json:"problems" doc:"failed and skipped deliveries (at most 100), with every provider call"`
}

type ProblemDelivery struct {
	Delivery sending.Row       `json:"delivery"`
	Attempts []sending.Attempt `json:"attempts"`
}

// Dossier is one brief, end to end.
type Dossier struct {
	Brief    brief.Brief     `json:"brief"`
	Versions []brief.Version `json:"versions"`
	Plans    []PlanStep          `json:"plans"`
	Campaign []CampaignStep      `json:"campaign" doc:"one item once the brief has a campaign"`
}

// Builder reads what a dossier needs.
type Builder struct {
	Briefs    *brief.Store
	Campaigns *campaign.Service
	Sending   *sending.Sender
	TraceBase string // e.g. http://localhost:16686/trace/
}

func (b Builder) link(id string) string {
	if id == "" || b.TraceBase == "" {
		return ""
	}
	return b.TraceBase + id
}

// For builds the dossier of one brief.
func (b Builder) For(ctx context.Context, briefID int64) (Dossier, error) {
	br, err := b.Briefs.Get(ctx, briefID)
	if err != nil {
		return Dossier{}, err
	}
	d := Dossier{Brief: br, Plans: []PlanStep{}, Campaign: []CampaignStep{}}
	if d.Versions, err = b.Briefs.Versions(ctx, briefID); err != nil {
		return Dossier{}, err
	}
	plans, err := b.Briefs.Plans(ctx, briefID)
	if err != nil {
		return Dossier{}, err
	}
	for _, p := range plans {
		d.Plans = append(d.Plans, PlanStep{ID: p.ID, BriefVersion: p.BriefVersion, Status: p.Status, Model: p.Model,
			PromptVersion: p.PromptVersion, DurationMS: p.DurationMS, RawOutput: p.RawOutput, Result: p.Result, Trace: b.link(p.TraceID)})
	}
	c, err := b.Campaigns.ForBrief(ctx, briefID)
	if errors.Is(err, campaign.ErrNotFound) {
		return d, nil
	}
	if err != nil {
		return Dossier{}, err
	}
	dc := CampaignStep{Campaign: c.Campaign, Messages: c.Versions, Approval: []campaign.Approval{}, Problems: []ProblemDelivery{}}
	if a, err := b.Campaigns.Store.ApprovalOf(ctx, c.Campaign.ID); err == nil {
		dc.Approval, dc.Trace = []campaign.Approval{a}, b.link(a.TraceID)
	}
	if dc.Progress, err = b.Sending.Progress(ctx, c.Campaign.ID); err != nil {
		return Dossier{}, err
	}
	for _, status := range []string{"failed", "skipped_no_consent", "skipped_invalid_address"} {
		page, err := b.Sending.List(ctx, c.Campaign.ID, sending.Filter{Status: status, Limit: 100 - len(dc.Problems) + 1})
		if err != nil {
			return Dossier{}, err
		}
		for _, r := range page.Rows {
			if len(dc.Problems) == 100 {
				break
			}
			at, err := b.Sending.Attempts(ctx, r.ID)
			if err != nil {
				return Dossier{}, err
			}
			dc.Problems = append(dc.Problems, ProblemDelivery{Delivery: r, Attempts: at})
		}
	}
	d.Campaign = []CampaignStep{dc}
	return d, nil
}
