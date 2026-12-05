// Package brief is the marketer's request, its versions and its lifecycle. Statuses and the
// moves between them live here and nowhere else.
package brief

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Brief is what the marketer asked for. Its text is never edited in place: a clarification adds
// a new version (D15), and the rule is always built from the latest one.
type Brief struct {
	ID        int64     `json:"id"`
	Text      string    `json:"text"`    // the latest version's text
	Version   int       `json:"version"` // the latest version number
	Status    Status    `json:"status" enum:"draft,clarifying,audience_ready,rejected"`
	CreatedAt time.Time `json:"created_at"`
}

// Version is one version of a brief's text.
type Version struct {
	Version   int       `json:"version"`
	Text      string    `json:"text"`
	Source    Source    `json:"source" enum:"user,clarification"`
	CreatedAt time.Time `json:"created_at"`
}

// Source says who wrote a version.
type Source string

const (
	FromUser          Source = "user"          // typed by the marketer
	FromClarification Source = "clarification" // the marketer's answers, merged into the text
)

// Status is where a brief is in its lifecycle.
type Status string

const (
	Draft         Status = "draft"          // written, not planned yet
	Clarifying    Status = "clarifying"     // the AI asked questions; waiting for answers
	AudienceReady Status = "audience_ready" // a valid rule and its audience exist
	Rejected      Status = "rejected"       // cannot or must not be done (reason in the plan)
)

// transitions lists, for each status, the statuses it may move to. Rejected is final: a brief that
// must not be run is not edited into one that may; the marketer writes a new brief.
var transitions = map[Status][]Status{
	Draft:         {Clarifying, AudienceReady, Rejected},
	Clarifying:    {Clarifying, AudienceReady, Rejected},
	AudienceReady: {AudienceReady, Clarifying}, // re-planning the same version may ask again
	Rejected:      {},
}

// CanMoveTo reports whether a brief in status s may move to next.
func (s Status) CanMoveTo(next Status) bool { return slices.Contains(transitions[s], next) }

var ErrBadTransition = errors.New("brief: status change not allowed")

// MaxLength bounds the brief: it is untrusted input that goes to the LLM.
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

// Answer is the marketer's answer to one clarification question.
type Answer struct {
	Question string // the question, as asked
	Choice   string // the chosen option's brief addition, or the marketer's own words
}

// WithAnswers is the next version's text: the brief plus the answers, appended in a fixed form
// so the history shows exactly what was clarified (deterministic, D14).
func WithAnswers(text string, answers []Answer) string {
	var b strings.Builder
	b.WriteString(text)
	for _, a := range answers {
		b.WriteString("\n(Clarified: ")
		b.WriteString(strings.TrimSpace(a.Question))
		b.WriteString(" → ")
		b.WriteString(strings.TrimSpace(a.Choice))
		b.WriteString(")")
	}
	return b.String()
}
