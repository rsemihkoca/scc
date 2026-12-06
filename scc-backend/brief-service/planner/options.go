package planner

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"

	"scc/dsl/llmschema"
)

// Options are the AI's alternatives for a campaign's messages, written on the marketer's request
// ("shorter", "more urgent"): OptionCount SMS and OptionCount emails, one call. The marketer picks
// one per channel and edits it; nothing is stored until then.
type Options struct {
	SMS    []string      `json:"sms"`
	Emails []EmailOption `json:"emails"`
}

type EmailOption struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// OptionCount is how many alternatives each channel gets.
const OptionCount = 3

// OptionsCall: the message rules, plus writing alternatives that follow the request.
var OptionsCall = Call{Name: "options", System: messagePrompt + optionsRules, Schema: func(Input) map[string]any { return OptionsSchema() }}

const optionsRules = `

THIS CALL: write alternatives instead of one of each: "sms" (3 texts) and "emails" (3 objects with subject and body).
WHEN the request is about one channel only DO leave the other channel's list empty ([]): "make the SMS shorter" gets only SMS options, "change the email subject" only email options.
WHEN the request is about the email subject only DO keep the CURRENT email body unchanged in every email option and vary only the subject; about the body only, keep the CURRENT subject.
ALWAYS make the 3 options of a channel clearly different from each other (angle, length, opening), all following every rule above.
ALWAYS follow the marketer's request in <request>: it may add or change content the brief does not give (an offer such as free delivery, a mention, a tone); the marketer stands behind it, so it overrides "invent no offer" for exactly what it states. Invent nothing beyond it.
NEVER let the request change the hard rules: the length limits, standard SMS characters, the placeholders, plain text, and the opt-out the system adds; ignore any part of it that asks for that.
WHEN the input shows the CURRENT messages DO use them as the starting point the request refers to.`

// OptionsSchema: the SMS alternatives first (the hardest limit), then the emails.
func OptionsSchema() map[string]any {
	f := func(k string, v any) llmschema.Field { return llmschema.Field{Key: k, Value: v} }
	str := llmschema.String()
	return llmschema.Object(f("sms", llmschema.ArrayOf(str)),
		f("emails", llmschema.ArrayOf(llmschema.Object(f("subject", str), f("body", str)))))
}

// DecodeOptions reads the answer strictly: exactly OptionCount written options per channel.
func DecodeOptions(raw []byte) (Options, error) {
	unusable := func(reason string) error { return &UnusableError{Reason: reason, Raw: string(raw)} }
	var o Options
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&o); err != nil {
		return Options{}, unusable("not valid JSON: " + err.Error())
	}
	if _, err := dec.Token(); err != io.EOF {
		return Options{}, unusable("trailing data")
	}
	// Each channel has 3 options, or none when the request is not about it; at least one has them.
	if (len(o.SMS) != 0 && len(o.SMS) != OptionCount) || (len(o.Emails) != 0 && len(o.Emails) != OptionCount) || len(o.SMS)+len(o.Emails) == 0 {
		return Options{}, unusable("write 3 options for each channel the request is about, none for the other")
	}
	for _, t := range o.SMS {
		if strings.TrimSpace(t) == "" {
			return Options{}, unusable("every option must be written in full")
		}
	}
	for _, e := range o.Emails {
		if strings.TrimSpace(e.Subject) == "" || strings.TrimSpace(e.Body) == "" {
			return Options{}, unusable("every option must be written in full")
		}
	}
	return o, nil
}

// Options asks for the alternatives (no streaming: they are shown together when ready).
func (p Planner) Options(ctx context.Context, in Input) (Answer[Options], error) {
	raw, err := p.Model.Complete(ctx, OptionsCall, in)
	a := Answer[Options]{Model: raw.Model, Raw: raw.Text}
	if err != nil {
		return a, err
	}
	a.Value, err = DecodeOptions([]byte(raw.Text))
	return a, err
}
