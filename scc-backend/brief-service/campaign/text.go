package campaign

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// The message rules (D28), in one place; the API serves them to the editor, so the client holds no
// copy of 160 or 80.

// Spec is a text's limit and the placeholders it may use.
type Spec struct {
	Field        string   `json:"field" enum:"sms,email_subject,email_body"`
	MaxChars     int      `json:"max_chars" doc:"after {{first_name}} is filled in; 0: no limit"`
	Placeholders []string `json:"placeholders"`
}

// Placeholder is the only variable a text may use.
const Placeholder = "first_name"

var Specs = []Spec{
	{Field: "sms", MaxChars: 160, Placeholders: []string{Placeholder}},
	{Field: "email_subject", MaxChars: 80, Placeholders: []string{Placeholder}},
	{Field: "email_body", MaxChars: 0, Placeholders: []string{Placeholder}},
}

// Message is a campaign's texts.
type Message struct {
	SMS          string `json:"sms" maxLength:"1000"`
	EmailSubject string `json:"email_subject" maxLength:"300"`
	EmailBody    string `json:"email_body" maxLength:"4000"`
}

func (m Message) texts() []string { return []string{m.SMS, m.EmailSubject, m.EmailBody} }

var placeholder = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)

// Problem is something wrong with a text. Over-long texts are warnings the marketer may accept
// (D28); unknown placeholders and empty texts are errors.
type Problem struct {
	Field   string `json:"field" enum:"sms,email_subject,email_body"`
	Kind    string `json:"kind" enum:"empty,unknown_placeholder,too_long"`
	Message string `json:"message"`
}

// Check checks a message against the specs. A text that is too long even with the shortest form a
// name can take (an initial, "A.") is a too_long warning.
func Check(m Message) []Problem {
	out := []Problem{}
	for i, spec := range Specs {
		text := m.texts()[i]
		if strings.TrimSpace(text) == "" {
			out = append(out, Problem{spec.Field, "empty", spec.Field + " is empty"})
			continue
		}
		for _, p := range placeholder.FindAllStringSubmatch(text, -1) {
			if p[1] != Placeholder {
				out = append(out, Problem{spec.Field, "unknown_placeholder", fmt.Sprintf("%s uses {{%s}}; only {{%s}} exists", spec.Field, p[1], Placeholder)})
			}
		}
		if n := Length(text, "A."); spec.MaxChars > 0 && n > spec.MaxChars {
			out = append(out, Problem{spec.Field, "too_long", fmt.Sprintf("%s is %d characters even with the shortest name; the limit is %d", spec.Field, n, spec.MaxChars)})
		}
	}
	return out
}

// Length is the text's length in characters with name filled in.
func Length(text, name string) int { return utf8.RuneCountInString(Fill(text, name)) }

// Fill puts name in every {{first_name}}.
func Fill(text, name string) string {
	return placeholder.ReplaceAllStringFunc(text, func(m string) string {
		if placeholder.FindStringSubmatch(m)[1] == Placeholder {
			return name
		}
		return m
	})
}

// NameForms are the forms a first name is shortened through, in order: the full name, the first
// given name ("Muhammed Ali" → "Muhammed"), the initial ("M."). Deterministic (D14, D28).
func NameForms(name string) []string {
	name = strings.TrimSpace(name)
	forms := []string{name}
	if first, _, ok := strings.Cut(name, " "); ok {
		forms = append(forms, first)
	}
	if r, _ := utf8.DecodeRuneInString(name); r != utf8.RuneError {
		forms = append(forms, string(r)+".")
	}
	return forms
}

// Personalize fills text with the longest form of name that keeps it within max (0: no limit).
// If even the initial does not fit, the text goes with the initial and fits=false: the marketer
// accepted that at approval (D28).
func Personalize(text, name string, max int) (out string, shortened, fits bool) {
	forms := NameForms(name)
	for i, f := range forms {
		out = Fill(text, f)
		if max == 0 || utf8.RuneCountInString(out) <= max {
			return out, i > 0, true
		}
	}
	return out, len(forms) > 1, false
}

// Segments is how many SMS parts a text takes, and its encoding: GSM-7 (160 for one part, 153
// per part after) or, when a character is not in GSM-7 (Turkish ş, ğ, ı, İ…), UCS-2 (70 / 67).
func Segments(text string) (parts int, encoding string) {
	n, encoding := 0, "GSM-7"
	for _, r := range text {
		if !strings.ContainsRune(gsm7, r) && !strings.ContainsRune(gsm7Extended, r) {
			encoding = "UCS-2"
		}
	}
	single, multi := 160, 153
	if encoding == "UCS-2" {
		single, multi = 70, 67
		n = utf8.RuneCountInString(text)
	} else {
		for _, r := range text {
			n++
			if strings.ContainsRune(gsm7Extended, r) {
				n++ // escape + character
			}
		}
	}
	if n <= single {
		return 1, encoding
	}
	return (n + multi - 1) / multi, encoding
}

const (
	gsm7 = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?" +
		"¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà"
	gsm7Extended = "^{}\\[~]|€\f"
)
