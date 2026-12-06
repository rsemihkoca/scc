package campaign

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"golang.org/x/text/unicode/norm"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The message rules (D28), in one place; the API serves them to the editor, so the client holds no
// copy of them. An SMS is always exactly one SMS: standard GSM characters only, at most 160 after
// {{first_name}} is filled in. An email is one email: its subject at most 80.

// Spec is a text's limit and the placeholders it may use.
type Spec struct {
	Field        string            `json:"field" enum:"sms,email_subject,email_body"`
	MaxChars     int               `json:"max_chars" doc:"after {{first_name}} is filled in; 0: no limit"`
	GSMOnly      bool              `json:"gsm_only" doc:"standard SMS characters only (Turkish letters are written without accents)"`
	Alphabet     string            `json:"alphabet" doc:"the characters allowed when gsm_only; empty: any"`
	Fold         map[string]string `json:"fold" doc:"how a character outside the alphabet is written (ş→s); the editor's Fix applies it"`
	CountsTwice  string            `json:"counts_twice" doc:"characters that take two of the limit (an SMS: € ^ { } [ ] ~ | \\)"`
	Placeholders []string          `json:"placeholders"`
	Footer       string            `json:"footer" doc:"what the system adds after the text, by law: the SMS opt-out line, the email's unsubscribe link (counts toward the limit)"`
}

// Size is how much of the limit a text uses: characters, and for an SMS septets (€ ^ { } [ ] ~ | \
// take two in the GSM alphabet, so 160 of them would not fit one SMS).
func (s Spec) Size(text string) int {
	n := utf8.RuneCountInString(text)
	if s.CountsTwice != "" {
		for _, r := range text {
			if strings.ContainsRune(s.CountsTwice, r) {
				n++
			}
		}
	}
	return n
}

// The specs by name, for the code that fills a message for one person.
var (
	SMSSpec     = Specs[0]
	SubjectSpec = Specs[1]
)

// The variables a text may use. The SMS and the subject have limits (160, 80) and only the first
// name can be shortened to fit (D28), so only it goes there; the email body has no limit and takes
// all of them.
const (
	Placeholder = "first_name"
	LastName    = "last_name"
	City        = "city"
)

// Person is what a delivery fills the variables with, read from the CRM at send time.
type Person struct {
	FirstName, LastName, City, Country string
	BirthDate, SignupAt                time.Time
	LastPurchaseProduct                string
	LastPurchaseCategory               string
	LastPurchaseAt                     time.Time // zero: never bought
	LastCartProduct                    string
	Purchases                          int64
	SpentMinor                         int64
	Now                                time.Time // for the age
}

// BodyVariables are the email body's variables, in the order the editor offers them: one table for
// what each is called and how it is written (dates and money as a Turkish reader writes them). A
// value the person does not have (never bought) is written as an empty text.
var BodyVariables = []struct {
	Name  string
	Value func(Person) string
}{
	{Placeholder, func(p Person) string { return p.FirstName }},
	{LastName, func(p Person) string { return p.LastName }},
	{"full_name", func(p Person) string { return strings.TrimSpace(p.FirstName + " " + p.LastName) }},
	{City, func(p Person) string { return p.City }},
	{"country", func(p Person) string { return p.Country }},
	{"age", func(p Person) string { return ageOf(p) }},
	{"member_since", func(p Person) string { return monthYear(p.SignupAt) }},
	{"last_purchase_product", func(p Person) string { return p.LastPurchaseProduct }},
	{"last_purchase_category", func(p Person) string { return p.LastPurchaseCategory }},
	{"last_purchase_date", func(p Person) string { return dayMonthYear(p.LastPurchaseAt) }},
	{"last_cart_product", func(p Person) string { return p.LastCartProduct }},
	{"purchase_count", func(p Person) string { return strconv.FormatInt(p.Purchases, 10) }},
	{"total_spent", func(p Person) string { return lira(p.SpentMinor) }},
}

var months = []string{"Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"}

func monthYear(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return fmt.Sprintf("%s %d", months[t.Month()-1], t.Year())
}

func dayMonthYear(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return fmt.Sprintf("%d %s %d", t.Day(), months[t.Month()-1], t.Year())
}

func ageOf(p Person) string {
	if p.BirthDate.IsZero() || p.Now.IsZero() {
		return ""
	}
	age := p.Now.Year() - p.BirthDate.Year()
	if m, d := p.Now.Month(), p.Now.Day(); m < p.BirthDate.Month() || (m == p.BirthDate.Month() && d < p.BirthDate.Day()) {
		age--
	}
	return strconv.Itoa(age)
}

// lira writes minor units as Turkish lira with a thousands dot: 125000 → "1.250 TL".
func lira(minor int64) string {
	whole := strconv.FormatInt(minor/100, 10)
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteRune('.')
		}
		b.WriteRune(r)
	}
	return b.String() + " TL"
}

func bodyNames() []string {
	out := make([]string, len(BodyVariables))
	for i, v := range BodyVariables {
		out[i] = v.Name
	}
	return out
}

// The opt-out every commercial message carries in Turkey (Law 6563, İYS): the SMS says how to
// refuse (the number is an example until the brand's own is configured), the email links to
// unsubscribing for that one person. The system adds them; the marketer and the AI never write them (D00).
const (
	SMSFooter   = "\nRET yaz 3333'e gönder"
	EmailFooter = "\n\n—\nBu e-postaları almak istemiyorsanız: " + UnsubscribeLink
	// UnsubscribeLink is filled per delivery (Unsubscribe).
	UnsubscribeLink = "{{unsubscribe_link}}"
)

var Specs = []Spec{
	{Field: "sms", MaxChars: 160, GSMOnly: true, Alphabet: gsm7 + gsm7Extended, CountsTwice: gsm7Extended, Fold: gsmPairs, Placeholders: []string{Placeholder}, Footer: SMSFooter},
	{Field: "email_subject", MaxChars: 80, Fold: map[string]string{}, Placeholders: []string{Placeholder}},
	{Field: "email_body", MaxChars: 0, Fold: map[string]string{}, Placeholders: bodyNames(), Footer: EmailFooter},
}

// Unsubscribe is one delivery's unsubscribe link: a token derived from the delivery, so the link
// says nothing about the person. (A real deployment points it at the brand's preference page.)
func Unsubscribe(deliveryID int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("unsubscribe:%d", deliveryID)))
	return "https://unsubscribe.example.com/u/" + hex.EncodeToString(sum[:12])
}

// EmailBody is the email body as one person receives it: every variable filled in, the unsubscribe
// footer added with that delivery's link.
func EmailBody(text string, p Person, deliveryID int64) string {
	filled := placeholder.ReplaceAllStringFunc(text, func(m string) string {
		name := placeholder.FindStringSubmatch(m)[1]
		for _, v := range BodyVariables {
			if v.Name == name {
				return Plain(v.Value(p))
			}
		}
		return m
	})
	return filled + strings.ReplaceAll(EmailFooter, UnsubscribeLink, Unsubscribe(deliveryID))
}

// Message is a campaign's texts.
type Message struct {
	SMS          string `json:"sms" maxLength:"1000"`
	EmailSubject string `json:"email_subject" maxLength:"300"`
	EmailBody    string `json:"email_body" maxLength:"4000"`
}

func (m Message) texts() []string { return []string{m.SMS, m.EmailSubject, m.EmailBody} }

// Normalized is the message with its SMS in standard characters (ToGSM): what is stored and sent.
func (m Message) Normalized() Message {
	m.SMS = ToGSM(m.SMS)
	return m
}

var placeholder = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)

// Problem is something that keeps a message from being approved: an empty text, an unknown
// placeholder, a character an SMS cannot carry, or a text over its limit even with the shortest
// name (an initial, "A."). An SMS that would need two parts is never sent (D28).
type Problem struct {
	Field   string `json:"field" enum:"sms,email_subject,email_body"`
	Kind    string `json:"kind" enum:"empty,unknown_placeholder,not_gsm,too_long"`
	Message string `json:"message"`
}

// Check checks a message against the specs.
func Check(m Message) []Problem {
	out := []Problem{}
	for i, spec := range Specs {
		text := m.texts()[i]
		if strings.TrimSpace(text) == "" {
			out = append(out, Problem{spec.Field, "empty", spec.Field + " is empty"})
			continue
		}
		for _, p := range placeholder.FindAllStringSubmatch(text, -1) {
			if !slices.Contains(spec.Placeholders, p[1]) {
				out = append(out, Problem{spec.Field, "unknown_placeholder", fmt.Sprintf("%s uses {{%s}}; it can use {{%s}}", spec.Field, p[1], strings.Join(spec.Placeholders, "}}, {{"))})
			}
		}
		if spec.GSMOnly {
			if bad := nonGSM(Fill(text, "A.")); bad != "" {
				out = append(out, Problem{spec.Field, "not_gsm", fmt.Sprintf("%s has characters an SMS cannot carry: %s", spec.Field, bad)})
			}
		}
		if n := spec.Size(Fill(text, "A.") + spec.Footer); spec.MaxChars > 0 && n > spec.MaxChars {
			out = append(out, Problem{spec.Field, "too_long", fmt.Sprintf("%s is %d characters even with the shortest name; the limit is %d", spec.Field, n, spec.MaxChars)})
		}
	}
	return out
}

// Fill puts name in every {{first_name}}.
func Fill(text, name string) string {
	if strings.TrimSpace(name) == "" { // no name in the CRM: "Merhaba, …", not "Merhaba , …"
		return strings.TrimLeft(emptyName.ReplaceAllString(text, ""), ", ")
	}
	return placeholder.ReplaceAllStringFunc(text, func(m string) string {
		if placeholder.FindStringSubmatch(m)[1] == Placeholder {
			return name
		}
		return m
	})
}

var emptyName = regexp.MustCompile(`[ \t]*\{\{\s*` + Placeholder + `\s*\}\}`)

// NameForms are the forms a first name is shortened through, in order: the full name, the first
// given name ("Muhammed Ali" → "Muhammed"), the initial ("M."). Deterministic (D14, D28).
func NameForms(name string) []string {
	name = strings.TrimSpace(Plain(name))
	forms := []string{name}
	if first, _, ok := strings.Cut(name, " "); ok {
		forms = append(forms, first)
	}
	if r, _ := utf8.DecodeRuneInString(name); r != utf8.RuneError {
		forms = append(forms, string(r)+".")
	}
	return forms
}

// Personalize fills text with the longest form of name that keeps it, with the spec's footer, within
// the spec's limit, and returns it as sent (footer included).
// Check refuses, before approval, a text that does not fit even with an initial, so the shortest
// form always fits.
func Personalize(text, name string, spec Spec) (out string, shortened bool) {
	forms := append(NameForms(name), "") // last: no name at all, so the text always fits when it can
	for i, f := range forms {
		out = Fill(text, f) + spec.Footer
		if spec.MaxChars == 0 || spec.Size(out) <= spec.MaxChars {
			return out, i > 0
		}
	}
	return out, len(forms) > 1
}

// SMSName is a first name as an SMS can carry it: Turkish letters without accents (ToGSM), other
// accents dropped (María → Maria), and any letter still outside the alphabet left out (a name in
// another script: no name). Deterministic.
func SMSName(name string) string {
	folded := ToGSM(name)
	if nonGSM(folded) == "" {
		return folded
	}
	var b strings.Builder
	for _, r := range norm.NFD.String(folded) {
		if strings.ContainsRune(gsm7, r) {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// ToGSM writes Turkish (and a few other) letters the standard SMS alphabet does not have without
// their accents: ş→s, ğ→g, ı→i, İ→I, ç→c (Ç, ö, ü are in GSM-7 and stay). Deterministic; applied to
// the SMS text and to the names filled into it.
func ToGSM(s string) string { return gsmFold.Replace(s) }

// gsmPairs is the one table of what becomes what (the client's Fix uses it too, through Spec.Fold).
var gsmPairs = map[string]string{"ş": "s", "Ş": "S", "ğ": "g", "Ğ": "G", "ı": "i", "İ": "I", "ç": "c",
	"â": "a", "Â": "A", "î": "i", "Î": "I", "û": "u", "Û": "U", "’": "'", "‘": "'", "“": "\"", "”": "\"", "–": "-", "—": "-", "…": "..."}

var gsmFold = func() *strings.Replacer {
	var oldnew []string
	for k, v := range gsmPairs {
		oldnew = append(oldnew, k, v)
	}
	return strings.NewReplacer(oldnew...)
}()

// nonGSM lists the characters of s outside the GSM-7 alphabet (default and extension tables).
func nonGSM(s string) string {
	var bad []string
	for _, r := range s {
		if !strings.ContainsRune(gsm7, r) && !strings.ContainsRune(gsm7Extended, r) && !strings.Contains(strings.Join(bad, ""), string(r)) {
			bad = append(bad, string(r))
		}
	}
	return strings.Join(bad, " ")
}

const (
	gsm7 = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?" +
		"¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà"
	gsm7Extended = "^{}\\[~]|€\f"
)

// Plain makes a CRM value safe to fill into a message: control characters (a line break in a name
// would start a new header line in an email or a new line in the SMS) become a space.
func Plain(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

// UsesProfile tells whether an email body uses a variable beyond the first name (then the person's
// profile is read at send time; otherwise it is not).
func UsesProfile(body string) bool {
	for _, m := range placeholder.FindAllStringSubmatch(body, -1) {
		if m[1] != Placeholder {
			return true
		}
	}
	return false
}

// ContentHash names a channel's message text (the template, before names are filled): two
// campaigns with the same hash send the same message (the claim in sending uses it).
func ContentHash(channel string, m Message) string {
	text := m.SMS
	if channel == "email" {
		text = m.EmailSubject + "\x00" + m.EmailBody
	}
	sum := sha256.Sum256([]byte(channel + "\x00" + text))
	return hex.EncodeToString(sum[:])
}
