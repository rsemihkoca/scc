package planner

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Replay answers from recorded model answers (D18) instead of calling the model: without an API key,
// `docker compose up` still plans every brief that was ever recorded (the start screen's examples,
// the eval cases) with the model's real answers. A brief never recorded is "AI unavailable".
// Answers are matched on the exact call: kind, brief text, final round and the problems sent back.
type Replay struct {
	answers map[string]string // key -> raw answer; the latest recording wins
}

// ErrNotRecorded: replay mode has no answer for this call. It is an ErrUnavailable.
var ErrNotRecorded = fmt.Errorf("%w: no API key, and this exact brief has no recorded answer", ErrUnavailable)

// LoadReplay reads every *.jsonl recording in dir.
func LoadReplay(dir string) (*Replay, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return nil, err
	}
	slices.Sort(files) // by day: later recordings overwrite earlier ones
	r := &Replay{answers: map[string]string{}}
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			var rec Recorded
			if json.Unmarshal(sc.Bytes(), &rec) != nil || rec.Call == "" || rec.Error != "" || rec.Raw == "" {
				continue // other files (plan exports) or failed calls
			}
			r.answers[replayKey(rec.Call, Input{Brief: rec.Brief, FinalRound: rec.FinalRound, Problems: rec.Problems, Request: rec.Request, Current: rec.Current})] = rec.Raw
		}
		f.Close()
		if err := sc.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return r, nil
}

// Len is how many answers can be replayed.
func (r *Replay) Len() int { return len(r.answers) }

// replayKey is everything a call's answer depends on besides the clock and the catalog: the brief,
// the round, the problems, and for options what was asked and the messages it was asked about.
func replayKey(call string, in Input) string {
	return fmt.Sprintf("%s\x00%s\x00%t\x00%s\x00%s\x00%s\x00%s\x00%s", call, in.Brief, in.FinalRound, strings.Join(in.Problems, "\x01"),
		in.Request, in.Current.SMS, in.Current.EmailSubject, in.Current.EmailBody)
}

// Complete answers with the recorded answer to exactly this call, or ErrNotRecorded.
func (r *Replay) Complete(_ context.Context, c Call, in Input) (Raw, error) {
	raw, ok := r.answers[replayKey(c.Name, in)]
	if !ok {
		return Raw{}, ErrNotRecorded
	}
	return Raw{Text: raw, Model: "replay"}, nil
}

// Stream hands a recorded answer over in small pieces, the way the model writes it, so the
// previews fill in as they do with a key (the decoding is the same; only the pacing is replayed).
func (r *Replay) Stream(ctx context.Context, c Call, in Input, onText func(string)) (Raw, error) {
	raw, err := r.Complete(ctx, c, in)
	if err != nil {
		return raw, err
	}
	text := []rune(raw.Text)
	for i := 0; i < len(text); i += replayChunk {
		onText(string(text[i:min(i+replayChunk, len(text))]))
		select {
		case <-ctx.Done():
			return Raw{}, ctx.Err()
		case <-time.After(replayPause):
		}
	}
	return raw, nil
}

// The replay's pace: about 600 characters a second.
const (
	replayChunk = 12
	replayPause = 20 * time.Millisecond
)
