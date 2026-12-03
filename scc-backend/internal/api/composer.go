package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/internal/audience"
	"github.com/rsemihkoca/scc/scc-backend/internal/campaign"
	"github.com/rsemihkoca/scc/scc-backend/internal/planner"
)

// Composer runs brief → plan (LLM) → validated rule → audience count, and records every attempt.
type Composer struct {
	Planner   planner.Planner
	Customers *sql.DB // read-only
	Consents  *sql.DB
	Store     *campaign.Store
	Vocab     Vocabulary
	Log       *slog.Logger
	Timeout   time.Duration
}

// Vocabulary is what the planner may know about the brand, loaded once from its data.
type Vocabulary struct {
	BrandName, Currency          string
	Cities, Countries, Languages []string
}

// LoadVocabulary reads the brand's vocabulary (distinct values, no records).
func LoadVocabulary(ctx context.Context, customers *sql.DB) (Vocabulary, error) {
	var v Vocabulary
	if err := customers.QueryRowContext(ctx, `SELECT name, currency FROM brand`).Scan(&v.BrandName, &v.Currency); err != nil {
		return v, err
	}
	var err error
	if v.Cities, err = distinct(ctx, customers, "city"); err != nil {
		return v, err
	}
	if v.Countries, err = distinct(ctx, customers, "country"); err != nil {
		return v, err
	}
	v.Languages, err = distinct(ctx, customers, "language")
	return v, err
}

func distinct(ctx context.Context, d *sql.DB, col string) ([]string, error) {
	// col is one of three constants above, never input.
	rows, err := d.QueryContext(ctx, `SELECT `+col+` FROM customers GROUP BY `+col+` ORDER BY COUNT(*) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Segment plans the campaign's audience and stores the attempt, successful or not.
// now is the reference moment of the rule.
func (c *Composer) Segment(ctx context.Context, cp campaign.Campaign, tz *time.Location, now time.Time) (campaign.Segment, error) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	sg := campaign.Segment{CampaignID: cp.ID, ReferenceAt: now.UTC().Format(time.RFC3339), TimeZone: tz.String(), PromptVersion: planner.PromptVersion}

	plan, err := c.Planner.Plan(ctx, cp.Brief, planner.Context{
		BrandName: c.Vocab.BrandName, Currency: c.Vocab.Currency,
		Cities: c.Vocab.Cities, Countries: c.Vocab.Countries, Languages: c.Vocab.Languages,
		Now: now, Location: tz,
	})
	var unusable *planner.ErrUnusable
	switch {
	case errors.As(err, &unusable):
		sg.RawOutput, sg.Error = unusable.Raw, "The AI answer could not be used ("+unusable.Reason+"). Try again or rephrase the brief."
	case errors.Is(err, context.DeadlineExceeded):
		sg.Error = "The AI did not answer in time. Try again."
	case err != nil:
		c.Log.Error("plan", "campaign", cp.ID, "err", err)
		sg.Error = "The AI service is not reachable right now. Try again."
	default:
		sg.Model, sg.RawOutput = plan.Model, plan.Raw
		sg.Rule, _ = json.Marshal(plan.Rule)
		sg.Feedback, _ = json.Marshal(plan.Feedback)
		counts, cerr := audience.Count(ctx, c.Customers, c.Consents, &plan.Rule, now)
		if cerr != nil {
			c.Log.Error("count", "campaign", cp.ID, "err", cerr)
			sg.Error = "The audience could not be counted. Try again."
		} else {
			sg.Counts = &campaign.SegmentCounts{Total: counts.Total, SMS: counts.SMS, Email: counts.Email}
		}
	}
	if sg.Model == "" {
		sg.Model = "unknown"
	}
	sg.DurationMS = time.Since(start).Milliseconds()
	saved, serr := c.Store.AddSegment(context.WithoutCancel(ctx), sg, time.Now())
	c.Log.Info("segment", "campaign", cp.ID, "ok", sg.Error == "", "ms", sg.DurationMS, "model", sg.Model)
	return saved, serr
}
