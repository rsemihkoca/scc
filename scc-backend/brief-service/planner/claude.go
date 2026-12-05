package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Claude is the real planner: the Anthropic Messages API with structured outputs, so every answer
// has the shape of its schema. The SDK retries transient errors (429, 5xx) itself.
type Claude struct {
	client anthropic.Client
	model  string
}

func NewClaude(apiKey, model string) *Claude {
	return &Claude{client: anthropic.NewClient(option.WithAPIKey(apiKey), option.WithMaxRetries(2)), model: model}
}

func (c *Claude) Read(ctx context.Context, in Input) (Answer[Reading], error) {
	raw, err := c.call(ctx, readPrompt, ReadSchema(), UserPrompt(in))
	a := Answer[Reading]{Model: c.model, Raw: raw}
	if err != nil {
		return a, err
	}
	a.Value, err = DecodeReading([]byte(raw))
	return a, err
}

func (c *Claude) Rule(ctx context.Context, in Input) (Answer[json.RawMessage], error) {
	raw, err := c.call(ctx, rulePrompt, RuleSchema(in.Catalog), UserPrompt(in))
	return Answer[json.RawMessage]{Value: json.RawMessage(raw), Model: c.model, Raw: raw}, err
}

func (c *Claude) call(ctx context.Context, system string, schema map[string]any, user string) (string, error) {
	resp, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 8000,
		System:    []anthropic.TextBlockParam{{Text: system}},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortMedium,
			Format: anthropic.JSONOutputFormatParam{Schema: schema},
		},
		Messages: []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(user))},
	})
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	var raw strings.Builder
	for _, b := range resp.Content {
		if t, ok := b.AsAny().(anthropic.TextBlock); ok {
			raw.WriteString(t.Text)
		}
	}
	if resp.StopReason != anthropic.StopReasonEndTurn {
		return raw.String(), &UnusableError{Reason: "stop reason " + string(resp.StopReason), Raw: raw.String()}
	}
	return raw.String(), nil
}
