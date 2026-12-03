package campaign

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// Segment is one planning attempt for a campaign's audience.
type Segment struct {
	ID            int64           `json:"id"`
	CampaignID    int64           `json:"campaign_id"`
	ReferenceAt   string          `json:"reference_at"`
	TimeZone      string          `json:"time_zone"`
	Model         string          `json:"model"`
	PromptVersion string          `json:"prompt_version"`
	RawOutput     string          `json:"-"`
	Rule          json.RawMessage `json:"rule"`
	Feedback      json.RawMessage `json:"feedback"`
	Counts        *SegmentCounts  `json:"counts"`
	Error         string          `json:"error,omitempty"`
	DurationMS    int64           `json:"duration_ms"`
	CreatedAt     string          `json:"created_at"`
}

type SegmentCounts struct {
	Total int `json:"total"`
	SMS   int `json:"sms"`
	Email int `json:"email"`
}

// AddSegment appends a planning attempt.
func (s *Store) AddSegment(ctx context.Context, sg Segment, now time.Time) (Segment, error) {
	sg.CreatedAt = now.UTC().Format(time.RFC3339)
	var total, sms, email any
	if sg.Counts != nil {
		total, sms, email = sg.Counts.Total, sg.Counts.SMS, sg.Counts.Email
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO segments
		(campaign_id, reference_at, time_zone, model, prompt_version, raw_output, rule, feedback, total, sms, email, error, duration_ms, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sg.CampaignID, sg.ReferenceAt, sg.TimeZone, sg.Model, sg.PromptVersion, sg.RawOutput,
		nullJSON(sg.Rule), nullJSON(sg.Feedback), total, sms, email, nullStr(sg.Error), sg.DurationMS, sg.CreatedAt)
	if err != nil {
		return Segment{}, err
	}
	sg.ID, err = res.LastInsertId()
	return sg, err
}

// LatestSegment returns the newest attempt, or nil if the campaign has none.
func (s *Store) LatestSegment(ctx context.Context, campaignID int64) (*Segment, error) {
	var sg Segment
	var rule, fb, errS sql.NullString
	var total, sms, email sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT id, campaign_id, reference_at, time_zone, model, prompt_version, raw_output,
		rule, feedback, total, sms, email, error, duration_ms, created_at
		FROM segments WHERE campaign_id = ? ORDER BY id DESC LIMIT 1`, campaignID).
		Scan(&sg.ID, &sg.CampaignID, &sg.ReferenceAt, &sg.TimeZone, &sg.Model, &sg.PromptVersion, &sg.RawOutput,
			&rule, &fb, &total, &sms, &email, &errS, &sg.DurationMS, &sg.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if rule.Valid {
		sg.Rule = json.RawMessage(rule.String)
	}
	if fb.Valid {
		sg.Feedback = json.RawMessage(fb.String)
	}
	if total.Valid {
		sg.Counts = &SegmentCounts{int(total.Int64), int(sms.Int64), int(email.Int64)}
	}
	sg.Error = errS.String
	return &sg, nil
}

func nullJSON(b json.RawMessage) any {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
