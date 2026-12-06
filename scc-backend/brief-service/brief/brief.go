// Package brief is the marketer's request, its versions and its lifecycle. Statuses and the
// moves between them live here and nowhere else.
package brief

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Brief is what the marketer asked for. Its text is never edited in place: a clarification adds
// a new version (D15), and the rule is always built from the latest one.
type Brief struct {
	ID        int64     `json:"id" db:"id"`
	UID       string    `json:"uid" db:"uid" doc:"the public id (UUID): links, the UI, logs and traces"`
	Text      string    `json:"text" db:"text"`       // the latest version's text
	Version   int       `json:"version" db:"version"` // the latest version number
	Status    Status    `json:"status" db:"status" enum:"draft,clarifying,audience_ready,rejected"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Version is one version of a brief's text.
type Version struct {
	Version   int       `json:"version" db:"version"`
	Text      string    `json:"text" db:"text"`
	Source    Source    `json:"source" db:"source" enum:"user,clarification,undo"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Restated  string    `json:"restated" db:"restated" doc:"a clarified version as one brief, rewritten by the AI for reading; empty until written (the text is what is planned)"`
}

// Source says who wrote a version.
type Source string

const (
	FromUser          Source = "user"          // typed by the marketer
	FromClarification Source = "clarification" // the marketer's answers, merged into the text
	FromUndo          Source = "undo"          // an answer taken back: the version before it, again
)

// Status is where a brief is in its lifecycle.
type Status string

const (
	Draft         Status = "draft"          // written, not planned yet
	Clarifying    Status = "clarifying"     // the AI asked questions; waiting for answers
	AudienceReady Status = "audience_ready" // a valid rule and its audience exist
	Rejected      Status = "rejected"       // cannot or must not be done (reason in the plan)
)

// Event is what happened to a brief. Moves is the lifecycle, in one table: for each event, the
// statuses it may happen in and the status it leads to. The store applies it as one conditional
// UPDATE, so the table is also the database's guard. A failed attempt is not an event: the brief
// stays where it was. Rejected is final: a brief that must not be run is not edited into one that
// may; only an answer the AI rejected leaves the brief open (the answer can be undone).
type Event string

const (
	AudienceFound  Event = "audience_found"
	QuestionsAsked Event = "questions_asked"
	BriefRejected  Event = "brief_rejected"
	AnswerRejected Event = "answer_rejected"
)

// Move is one row of the lifecycle.
type Move struct {
	From []Status
	To   Status
}

var Moves = map[Event]Move{
	AudienceFound:  {From: []Status{Draft, Clarifying}, To: AudienceReady},
	QuestionsAsked: {From: []Status{Draft, Clarifying}, To: Clarifying},
	BriefRejected:  {From: []Status{Draft}, To: Rejected},
	AnswerRejected: {From: []Status{Clarifying}, To: Clarifying},
}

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

// UserText cleans text the marketer typed (a brief or a free-text answer) before it is stored or
// shown to the AI: invisible and control characters are removed (they are used to hide words from
// checks and to fake delimiters), compatibility forms become plain letters (NFKC), and our own
// "(Clarified: …)" marker cannot be typed: only WithAnswers writes it.
func UserText(text string) (string, error) {
	text = norm.NFKC.String(text)
	text = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case unicode.Is(unicode.Cf, r), unicode.IsControl(r):
			return -1
		}
		return r
	}, text)
	text = clarifiedMarker.ReplaceAllString(text, "(clarified -")
	return CleanText(text)
}

var clarifiedMarker = regexp.MustCompile(`(?i)\(\s*clarified\s*:`)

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
