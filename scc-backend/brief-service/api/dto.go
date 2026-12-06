package api

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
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

// Outcome is planning.Outcome on the wire: one of five objects told apart by "status".
type Outcome json.RawMessage

func (o Outcome) MarshalJSON() ([]byte, error) { return json.RawMessage(o), nil }

func (Outcome) Schema(r huma.Registry) *huma.Schema { return union(r, "status", planning.Outcomes) }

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

func (Choice) Schema(r huma.Registry) *huma.Schema { return union(r, "kind", planning.Choices) }

func (a AnswerRequest) toDomain() (planning.AnswerRequest, error) {
	out := planning.AnswerRequest{PlanID: a.PlanID, Answers: make([]planning.AnswerInput, len(a.Answers))}
	for i, ans := range a.Answers {
		c, err := planning.DecodeChoice(ans.Choice)
		if err != nil {
			return planning.AnswerRequest{}, err
		}
		out.Answers[i] = planning.AnswerInput{Question: ans.Question, Choice: c}
	}
	return out, nil
}

// union is a oneOf of a registry's member types with a discriminator. Each member's schema gets
// the discriminator property (a one-value enum), so the domain types need no copy for the API.
func union[T any](r huma.Registry, property string, members map[string]T) *huma.Schema {
	s := &huma.Schema{Discriminator: &huma.Discriminator{PropertyName: property, Mapping: map[string]string{}}}
	for _, value := range slices.Sorted(maps.Keys(members)) {
		ref := r.Schema(reflect.TypeOf(members[value]), true, "")
		member := r.SchemaFromRef(ref.Ref)
		if member.Properties == nil {
			member.Properties = map[string]*huma.Schema{}
		}
		member.Properties[property] = &huma.Schema{Type: huma.TypeString, Enum: []any{value}}
		if !slices.Contains(member.Required, property) {
			member.Required = append([]string{property}, member.Required...)
		}
		s.OneOf = append(s.OneOf, ref)
		s.Discriminator.Mapping[value] = ref.Ref
	}
	return s
}
