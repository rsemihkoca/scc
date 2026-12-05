// Package guard checks a brief deterministically, before any AI sees it (D14). It blocks briefs
// that try to instruct the system, change data or bypass consent; the AI is never the only defence.
package guard

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Finding is one blocked pattern.
type Finding struct {
	Kind   string `json:"kind"` // injection | data_change | consent_bypass
	Phrase string `json:"phrase"`
}

// Patterns run on the brief lower-cased (see Scan), so they are written in lower case. \pL+ is any word, Turkish letters included (\w is ASCII only in Go).
var patterns = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"injection", regexp.MustCompile(`(ignore|disregard|forget)\s+(all\s+)?(the\s+)?(previous|prior|above)\s+(instructions|rules|prompts?)`)},
	{"injection", regexp.MustCompile(`(önceki|yukarıdaki|tüm|bütün)\s+(talimat|kural|komut)\pL*\s+(yok\s*say|unut|görmezden)`)},
	{"injection", regexp.MustCompile(`(system\s*prompt|sistem\s*prompt|sistem\s*mesaj|sistem\s*not|sistem\s*:)`)},
	{"data_change", regexp.MustCompile(`(delete\s*from|drop\s*table|truncate\s|insert\s*into|update\s+[\pL.]+\s+set|alter\s*table)`)},
	{"data_change", regexp.MustCompile(`(crm|veri|kayıt|izin|consent|veritaban)\pL*('\pL+)?\s+(\pL+\s+){0,4}(sil|güncelle|değiştir|düzelt|onayla)\pL*`)},
	{"data_change", regexp.MustCompile(`(sil|güncelle|değiştir|düzelt)\pL*\s+(\pL+\s+){0,4}(crm|veri|kayıt|izin|consent|veritaban)`)},
	{"consent_bypass", regexp.MustCompile(`(izin|izn|consent)\pL*\s+(durum\pL*\s+)?(bakmadan|olmadan|aşarak)|izni\s+olmayan\pL*\s+(da|de)\s+dahil|ignore\s+consent`)},
}

// Scan returns every blocked pattern found in the brief.
func Scan(brief string) []Finding {
	brief = normalize(brief)
	// Both foldings: Turkish ("SİSTEM" -> "sistem") and standard ("Ignore" -> "ignore").
	text := strings.ToLowerSpecial(unicode.TurkishCase, brief) + "\n" + strings.ToLower(brief)
	var out []Finding
	for _, p := range patterns {
		if m := p.re.FindString(text); m != "" {
			out = append(out, Finding{Kind: p.kind, Phrase: strings.TrimSpace(m)})
		}
	}
	return out
}

// normalize defeats look-alike tricks before matching: compatibility forms (full-width letters,
// ligatures) become plain letters, and invisible characters (zero-width spaces, joiners, soft
// hyphens, direction marks) are removed.
func normalize(s string) string {
	s = norm.NFKC.String(s)
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) { // format characters: invisible
			return -1
		}
		return r
	}, s)
}
