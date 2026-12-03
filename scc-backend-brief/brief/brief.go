// Package brief is the marketer's request and its lifecycle. Statuses and the moves between
// them live here and nowhere else.
package brief

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Brief is what the marketer asked for, in their own words. The text is never edited:
// it is the single source of the campaign's intent.
type Brief struct {
	ID        int64     `json:"id"`
	Text      string    `json:"text"`
	Status    Status    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// Status is where a brief is in its lifecycle.
type Status string

const (
	Draft Status = "draft" // written, nothing done with it yet
)

// transitions lists, for each status, the statuses it may move to. New steps (audience,
// messages, approval, sending) add their statuses here.
var transitions = map[Status][]Status{
	Draft: {},
}

// CanMoveTo reports whether a brief in status s may move to next.
func (s Status) CanMoveTo(next Status) bool {
	for _, allowed := range transitions[s] {
		if allowed == next {
			return true
		}
	}
	return false
}

// MaxLength bounds the brief: it is untrusted input that will go to the LLM.
const MaxLength = 2000

var ErrInvalidText = errors.New("brief must be 1-2000 characters")

// CleanText trims the text and checks its length.
func CleanText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > MaxLength {
		return "", ErrInvalidText
	}
	return text, nil
}
