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

func (c *Claude) params(call Call, in Input) anthropic.MessageNewParams {
	return anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 8000,
		System:    []anthropic.TextBlockParam{{Text: call.System}},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortMedium,
			Format: anthropic.JSONOutputFormatParam{Schema: call.Schema(in)},
		},
		Messages: []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(UserPrompt(in)))},
	}
}

func (c *Claude) Complete(ctx context.Context, call Call, in Input) (Raw, error) {
	resp, err := c.client.Messages.New(ctx, c.params(call, in))
	if err != nil {
		return Raw{Model: c.model}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return c.answer(*resp)
}

// Stream is Complete, handing over the text while the model writes it.
func (c *Claude) Stream(ctx context.Context, call Call, in Input, onText func(string)) (Raw, error) {
	stream := c.client.Messages.NewStreaming(ctx, c.params(call, in))
	defer stream.Close()
	var msg anthropic.Message
	for stream.Next() {
		ev := stream.Current()
		if err := msg.Accumulate(ev); err != nil {
			return Raw{Model: c.model}, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		if d, ok := ev.AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			if t, ok := d.Delta.AsAny().(anthropic.TextDelta); ok {
				onText(t.Text)
			}
		}
	}
	if err := stream.Err(); err != nil {
		return Raw{Model: c.model}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return c.answer(msg)
}

func (c *Claude) answer(resp anthropic.Message) (Raw, error) {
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
