package api

import (
	"encoding/json"
	"reflect"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/audience"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/guard"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planner"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planning"
)

// DTOs: the HTTP contract. They are what OpenAPI (and so the client's TypeScript types) is built
// from. Domain types stay free of HTTP concerns; this file is the only mapping between the two.

// View is a brief with its versions and its latest plan.
type View struct {
	Brief    brief.Brief     `json:"brief"`
	Versions []brief.Version `json:"versions"`
	Plan     Plan            `json:"plan"`
}

// Plan is one planning attempt.
type Plan struct {
	ID            int64     `json:"id"`
	BriefVersion  int       `json:"brief_version"`
	ReferenceAt   time.Time `json:"reference_at" doc:"the moment every relative window was resolved against"`
	Model         string    `json:"model"`
	PromptVersion string    `json:"prompt_version"`
	Outcome       Outcome   `json:"outcome"`
	DurationMS    int       `json:"duration_ms"`
	CreatedAt     time.Time `json:"created_at"`
}

func toView(v planning.View) View {
	return View{Brief: v.Brief, Versions: v.Versions, Plan: Plan{
		ID: v.Plan.ID, BriefVersion: v.Plan.BriefVersion, ReferenceAt: v.Plan.ReferenceAt, Model: v.Plan.Model,
		PromptVersion: v.Plan.PromptVersion, Outcome: Outcome(v.Plan.Result), DurationMS: v.Plan.DurationMS, CreatedAt: v.Plan.CreatedAt,
	}}
}

// Outcome is planning.Outcome on the wire: one of four objects told apart by "status".
type Outcome json.RawMessage

func (o Outcome) MarshalJSON() ([]byte, error) { return json.RawMessage(o), nil }

// The five members, as OpenAPI sees them.
type (
	PlanningOutcome struct {
		Status string    `json:"status" enum:"planning"`
		Since  time.Time `json:"since"`
	}
	ReadyOutcome struct {
		Status   string            `json:"status" enum:"ready"`
		Audience audience.Audience `json:"audience"`
		Feedback planner.Feedback  `json:"feedback"`
	}
	ClarifyOutcome struct {
		Status    string                  `json:"status" enum:"clarify"`
		Questions []planning.QuestionView `json:"questions"`
		Feedback  planner.Feedback        `json:"feedback"`
	}
	RejectedOutcome struct {
		Status   string           `json:"status" enum:"reject"`
		Reason   string           `json:"reason"`
		Findings []guard.Finding  `json:"findings"`
		Feedback planner.Feedback `json:"feedback"`
	}
	FailedOutcome struct {
		Status string `json:"status" enum:"error"`
		Error  string `json:"error"`
	}
)

func (Outcome) Schema(r huma.Registry) *huma.Schema {
	return union(r, "status", map[string]any{
		planning.StatusPlanning: PlanningOutcome{}, planning.StatusReady: ReadyOutcome{}, planning.StatusClarify: ClarifyOutcome{},
		planning.StatusReject: RejectedOutcome{}, planning.StatusError: FailedOutcome{},
	})
}

// AnswerRequest is planning.AnswerRequest on the wire.
type AnswerRequest struct {
	PlanID  int64 `json:"plan_id" doc:"the plan whose questions are answered; a stale plan is refused (409)"`
	Answers []struct {
		Question int    `json:"question" minimum:"0"`
		Choice   Choice `json:"choice"`
	} `json:"answers" minItems:"1"`
}

// Choice: {"kind":"option","index":N} or {"kind":"text","text":"..."}.
type Choice json.RawMessage

func (c *Choice) UnmarshalJSON(b []byte) error { *c = append((*c)[:0], b...); return nil }
func (c Choice) MarshalJSON() ([]byte, error)  { return json.RawMessage(c), nil }

type (
	OptionChoice struct {
		Kind  string `json:"kind" enum:"option"`
		Index int    `json:"index" minimum:"0"`
	}
	TextChoice struct {
		Kind string `json:"kind" enum:"text"`
		Text string `json:"text" minLength:"1" maxLength:"2000"`
	}
)

func (Choice) Schema(r huma.Registry) *huma.Schema {
	return union(r, "kind", map[string]any{"option": OptionChoice{}, "text": TextChoice{}})
}

func (a AnswerRequest) toDomain() (planning.AnswerRequest, error) {
	raw, err := json.Marshal(a)
	if err != nil {
		return planning.AnswerRequest{}, err
	}
	var out planning.AnswerRequest
	err = json.Unmarshal(raw, &out)
	return out, err
}

// union is a oneOf of the given member types with a discriminator.
func union(r huma.Registry, property string, members map[string]any) *huma.Schema {
	s := &huma.Schema{Discriminator: &huma.Discriminator{PropertyName: property, Mapping: map[string]string{}}}
	for value, m := range members {
		ref := r.Schema(reflect.TypeOf(m), true, "")
		s.OneOf = append(s.OneOf, ref)
		s.Discriminator.Mapping[value] = ref.Ref
	}
	return s
}
