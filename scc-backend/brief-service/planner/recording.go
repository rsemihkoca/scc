package planner

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Recording keeps every answer of the model, independent of the database (D18): one JSON line per
// call in Dir/<day>.jsonl. Resetting the database never loses them; they become test cases and
// the source of a replaying planner. Briefs only: no customer data reaches the planner.
type Recording struct {
	Inner Model
	Dir   string

	mu sync.Mutex
}

// Recorded is one line of a recording.
type Recorded struct {
	At            time.Time `json:"at"`
	Call          string    `json:"call"` // read | rule
	PromptVersion string    `json:"prompt_version"`
	Model         string    `json:"model"`
	Brief         string    `json:"brief"`
	FinalRound    bool      `json:"final_round"`
	Problems      []string  `json:"problems"`
	Request       string    `json:"request,omitempty"` // options: what the marketer asked for
	Current       Message   `json:"current"`           // options: the messages as they were
	Raw           string    `json:"raw"`
	Error         string    `json:"error"`
	DurationMS    int64     `json:"duration_ms"`
}

func (r *Recording) Complete(ctx context.Context, c Call, in Input) (Raw, error) {
	start := time.Now()
	raw, err := r.Inner.Complete(ctx, c, in)
	r.write(c.Name, in, raw.Model, raw.Text, err, start)
	return raw, err
}

// Stream records like Complete; it streams when the recorded model can.
func (r *Recording) Stream(ctx context.Context, c Call, in Input, onText func(string)) (Raw, error) {
	start := time.Now()
	var raw Raw
	var err error
	if s, ok := r.Inner.(Streamer); ok {
		raw, err = s.Stream(ctx, c, in, onText)
	} else {
		raw, err = r.Inner.Complete(ctx, c, in)
		onText(raw.Text)
	}
	r.write(c.Name, in, raw.Model, raw.Text, err, start)
	return raw, err
}

// write never fails the call: a recording problem is not the marketer's problem.
func (r *Recording) write(call string, in Input, model, raw string, err error, start time.Time) {
	rec := Recorded{At: start.UTC(), Call: call, PromptVersion: PromptVersion, Model: model, Brief: in.Brief,
		FinalRound: in.FinalRound, Problems: in.Problems, Request: in.Request, Current: in.Current, Raw: raw, DurationMS: time.Since(start).Milliseconds()}
	if rec.Problems == nil {
		rec.Problems = []string{}
	}
	if err != nil {
		rec.Error = err.Error()
	}
	line, mErr := json.Marshal(rec)
	if mErr != nil {
		slog.Warn("recording an AI answer failed", "err", mErr)
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	f, oErr := os.OpenFile(filepath.Join(r.Dir, start.UTC().Format("2006-01-02")+".jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if oErr != nil {
		slog.Warn("recording an AI answer failed: without a key it will not replay", "err", oErr)
		return
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		slog.Warn("recording an AI answer failed: without a key it will not replay", "err", err)
	}
}
