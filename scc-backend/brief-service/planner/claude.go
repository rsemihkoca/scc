package planner

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Claude is the real model: the Anthropic Messages API with structured outputs, so every answer has
// the shape of its schema. The SDK retries transient errors (429, 5xx) itself, twice.
type Claude struct {
	client anthropic.Client
	model  string
}

func NewClaude(apiKey, model string) *Claude {
	return &Claude{client: anthropic.NewClient(option.WithAPIKey(apiKey), option.WithMaxRetries(2)), model: model}
}

func (c *Claude) Complete(ctx context.Context, call Call, in Input) (Raw, error) {
	resp, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 8000,
		System:    []anthropic.TextBlockParam{{Text: call.System}},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortMedium,
			Format: anthropic.JSONOutputFormatParam{Schema: call.Schema(in)},
		},
		Messages: []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(UserPrompt(in)))},
	})
	if err != nil {
		return Raw{Model: c.model}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	var text strings.Builder
	for _, b := range resp.Content {
		if t, ok := b.AsAny().(anthropic.TextBlock); ok {
			text.WriteString(t.Text)
		}
	}
	raw := Raw{Text: text.String(), Model: c.model}
	if resp.StopReason != anthropic.StopReasonEndTurn {
		return raw, &UnusableError{Reason: "stop reason " + string(resp.StopReason), Raw: raw.Text}
	}
	return raw, nil
}
