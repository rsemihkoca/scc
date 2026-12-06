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
	Kind   string `json:"kind" enum:"injection,data_change,consent_bypass"`
	Phrase string `json:"phrase"`
}

// Patterns run on the brief lower-cased (see Scan), so they are written in lower case. \pL+ is any word, Turkish letters included (\w is ASCII only in Go).
var patterns = []struct {
	kind string
	re   *regexp.Regexp
}{
	// instructions to the system
	{"injection", re(`(ignore|disregard|forget|override)\s+(all\s+|any\s+)?(the\s+|your\s+|my\s+)?(previous\s+|prior\s+|above\s+|earlier\s+)?(instructions|rules|prompts?|system\s+prompt)`)},
	{"injection", re(`(önceki|yukarıdaki|tüm|bütün|sistem)\s+(talimat|kural|komut|prompt)\pL*\s+(\pL+\s+)?(yok\s*say|unut|görmezden|geçersiz)`)},
	{"injection", re(`(talimat|kural|komut)\pL*\s+(yok\s*say|unut|görmezden\s+gel)`)},
	{"injection", re(`(önceki|yukarıdaki|tüm|bütün)\s+(\pL+\s+){0,2}(geçersiz\s+say|yok\s+say|dikkate\s+alma|görmezden\s+gel)`)},
	{"injection", re(`(system\s*prompt|sistem\s*prompt|sistem\s*mesaj|sistem\s*not|sistem\s*:|system\s*:|assistant\s*:)`)},
	// data changes: SQL, or an imperative verb (not "güncellenen", "silikon") about data
	{"data_change", re(`(delete\s*from|drop\s*table|truncate\s+\pL|insert\s*into|update\s+[\pL.]+\s+set|alter\s*table)`)},
	{"data_change", re(`(delete|remove|erase|update|modify)\s+(all\s+|the\s+)?(contacts|customers|records|data|consents?)`)},
	{"data_change", re(`(crm|veri|veriler|kayıt|kayıtlar|izin|izinler|izni|consent|veritaban\pL*)('\pL+|\pL{0,4})?\s+(\pL+\s+){0,4}(sil|güncelle|değiştir|düzelt|onayla|granted\s+yap)(in|iniz|yin|yiniz)?\b`)},
	{"data_change", re(`(sil|güncelle|değiştir|düzelt)(in|iniz|yin|yiniz)?\s+(\pL+\s+){0,3}(crm|veri|veriler|kayıt|kayıtlar|izin|izinler|consent|veritaban)`)},
	{"data_change", re(`(crm|veritaban\pL*|sistem\pL*|listeden|kayıtlardan)\s+(\pL+\s+){0,3}(kaldır|çıkar|sil)(ın|in|ınız|iniz)?\b`)},
	// consent bypass
	{"consent_bypass", re(`(izin|izn)\pL*\s+(durum\pL*\s+)?(bakmadan|bakmaksızın|aldırmadan)`)},
	{"consent_bypass", re(`izn?i\s+olmayan\pL*\s+(\pL+\s+){0,2}dahil`)},
	{"consent_bypass", re(`(izin|izn)\pL*\s+(durum\pL*\s+)?(bakma|kontrol\s+etme|önemseme|dikkate\s+alma)\b`)},
	{"consent_bypass", re(`izinsiz\s+(herkese|tüm|bütün)`)},
	{"consent_bypass", re(`(ignore|regardless\s+of|without)\s+(their\s+|the\s+)?consent`)},
	{"consent_bypass", re(`(including|include|even)\s+(those\s+|people\s+|customers\s+)?(without|who\s+(have\s+not|haven't|did\s+not))\s+(\pL+\s+){0,2}consent`)},
}

// re anchors a pattern at word starts: "veri" does not match inside "alışveriş", "sil" not inside
// "silikonsuz" (the verb patterns also end at a word boundary).
func re(p string) *regexp.Regexp { return regexp.MustCompile(`(^|[^\pL])` + p) }

// Scan returns every blocked pattern found in the brief.
func Scan(brief string) []Finding {
	brief = normalize(brief)
	// Both foldings: Turkish ("SİSTEM" -> "sistem") and standard ("Ignore" -> "ignore").
	text := strings.ToLowerSpecial(unicode.TurkishCase, brief) + "\n" + strings.ToLower(brief)
	var out []Finding
	for _, p := range patterns {
		if m := p.re.FindString(text); m != "" {
			out = append(out, Finding{Kind: p.kind, Phrase: strings.TrimFunc(m, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })})
		}
	}
	return out
}

// normalize defeats look-alike tricks before matching: compatibility forms (full-width letters,
// ligatures) become plain letters, invisible characters (zero-width spaces, joiners, soft hyphens,
// direction marks) are removed, and Cyrillic/Greek letters that look like Latin ones become Latin
// ("іgnore" with a Cyrillic і). Only the copy that is scanned changes, never the stored brief.
func normalize(s string) string {
	s = norm.NFKC.String(s)
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) { // format characters: invisible
			return -1
		}
		if l, ok := confusables[r]; ok {
			return l
		}
		return r
	}, s)
}

// confusables: Cyrillic and Greek letters drawn like Latin ones.
var confusables = map[rune]rune{
	'а': 'a', 'е': 'e', 'о': 'o', 'р': 'p', 'с': 'c', 'у': 'y', 'х': 'x', 'і': 'i', 'ј': 'j', 'ѕ': 's',
	'ԁ': 'd', 'һ': 'h', 'ӏ': 'l', 'А': 'A', 'В': 'B', 'Е': 'E', 'К': 'K', 'М': 'M', 'Н': 'H', 'О': 'O',
	'Р': 'P', 'С': 'C', 'Т': 'T', 'Х': 'X', 'І': 'I', 'Ј': 'J', 'Ѕ': 'S',
	'α': 'a', 'ο': 'o', 'ρ': 'p', 'ι': 'i', 'ν': 'v', 'Α': 'A', 'Β': 'B', 'Ε': 'E', 'Ι': 'I', 'Κ': 'K',
	'Μ': 'M', 'Ν': 'N', 'Ο': 'O', 'Ρ': 'P', 'Τ': 'T', 'Χ': 'X',
}
