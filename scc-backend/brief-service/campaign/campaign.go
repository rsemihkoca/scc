// Package campaign is what a brief becomes once its audience is ready: one campaign per brief
// (D19), its message versions (AI-written or edited), and its approval, which freezes who receives
// it (D17). Sending is the next stage; it works from the frozen recipients.
package campaign

import (
	"encoding/json"
	"errors"
	"time"
)

// Campaign is one brief's campaign. Rule is copied from the plan it was created from (never read
// from "the brief's latest plan" again).
type Campaign struct {
	ID             int64           `json:"id" db:"id"`
	BriefID        int64           `json:"brief_id" db:"brief_id"`
	PlanID         int64           `json:"plan_id" db:"plan_id"`
	Rule           json.RawMessage `json:"rule" db:"rule"`
	RuleHash       string          `json:"rule_hash" db:"rule_hash"`
	Status         Status          `json:"status" db:"status" enum:"draft,approved"`
	MessageVersion int             `json:"message_version" db:"message_version" doc:"the latest message version; 0: none yet"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
}

// Status is where a campaign is. Sending adds its own statuses in the next stage.
type Status string

const (
	Draft    Status = "draft"    // messages being written and edited
	Approved Status = "approved" // a message version and the recipients are frozen
)

// Event and Moves: the lifecycle in one table, applied by the store as a conditional UPDATE (the
// same pattern as brief.Moves). An edit is not an event: it does not move the campaign.
type Event string

const Approve Event = "approve"

type Move struct {
	From []Status
	To   Status
}

var Moves = map[Event]Move{
	Approve: {From: []Status{Draft}, To: Approved},
}

// Revision is one version of the messages.
type Revision struct {
	Version   int       `json:"version" db:"version"`
	Source    Source    `json:"source" db:"source" enum:"ai,human"`
	Message   Message   `json:"message"`
	Model     string    `json:"model" db:"model"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Source string

const (
	FromAI    Source = "ai"
	FromHuman Source = "human"
)

// Approval is what was approved, what the marketer accepted and who receives it.
type Approval struct {
	MessageVersion  int       `json:"message_version" db:"message_version"`
	Acknowledged    []string  `json:"acknowledged" db:"acknowledged" doc:"the warnings the marketer accepted, as shown"`
	SMSRecipients   int       `json:"sms_recipients" db:"sms_recipients"`
	EmailRecipients int       `json:"email_recipients" db:"email_recipients"`
	ApprovedAt      time.Time `json:"approved_at" db:"approved_at"`
}

var (
	ErrNotFound       = errors.New("campaign not found")
	ErrStaleVersion   = errors.New("the messages have changed since they were read; reload")
	ErrBadTransition  = errors.New("campaign: status change not allowed")
	ErrNotReady       = errors.New("the brief has no ready audience yet")
	ErrNoMessage      = errors.New("the campaign has no messages yet")
	ErrUnacknowledged = errors.New("every warning must be accepted before approval")
)
