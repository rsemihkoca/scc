package planner

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Claude plans with the Anthropic Messages API and structured outputs.
type Claude struct {
	client anthropic.Client
	model  string
}

func NewClaude(apiKey, model string) *Claude {
	return &Claude{client: anthropic.NewClient(option.WithAPIKey(apiKey)), model: model}
}

func (c *Claude) Plan(ctx context.Context, brief string, bc Context) (*Plan, error) {
	if err := check(brief); err != nil {
		return nil, err
	}
	resp, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 8000,
		System:    []anthropic.TextBlockParam{{Text: systemPrompt}},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortMedium,
			Format: anthropic.JSONOutputFormatParam{Schema: outputSchema()},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt(brief, bc))),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("claude: %w", err)
	}
	var raw strings.Builder
	for _, b := range resp.Content {
		if t, ok := b.AsAny().(anthropic.TextBlock); ok {
			raw.WriteString(t.Text)
		}
	}
	switch resp.StopReason {
	case anthropic.StopReasonEndTurn:
	default:
		return nil, &ErrUnusable{Reason: "stop reason " + string(resp.StopReason), Raw: raw.String()}
	}
	p, err := parse(raw.String())
	if err != nil {
		return nil, err
	}
	p.Model = c.model
	p.Prompt = PromptVersion
	return p, nil
}
