package planner

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Claude is the real planner: the Anthropic Messages API with structured outputs, so the answer
// always has the shape of Schema. The SDK retries transient errors (429, 5xx) itself.
type Claude struct {
	client anthropic.Client
	model  string
}

func NewClaude(apiKey, model string) *Claude {
	return &Claude{client: anthropic.NewClient(option.WithAPIKey(apiKey), option.WithMaxRetries(2)), model: model}
}

func (c *Claude) Plan(ctx context.Context, in Input) (Output, error) {
	resp, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 16000,
		System:    []anthropic.TextBlockParam{{Text: systemPrompt}},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortMedium,
			Format: anthropic.JSONOutputFormatParam{Schema: Schema(in.Catalog)},
		},
		Messages: []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt(in)))},
	})
	if err != nil {
		return Output{}, fmt.Errorf("claude: %w", err)
	}
	var raw strings.Builder
	for _, b := range resp.Content {
		if t, ok := b.AsAny().(anthropic.TextBlock); ok {
			raw.WriteString(t.Text)
		}
	}
	if resp.StopReason != anthropic.StopReasonEndTurn {
		return Output{Raw: raw.String()}, &UnusableError{Reason: "stop reason " + string(resp.StopReason), Raw: raw.String()}
	}
	out, err := Decode([]byte(raw.String()))
	out.Model = c.model
	return out, err
}
