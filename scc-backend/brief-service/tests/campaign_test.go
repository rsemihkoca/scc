package tests

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"scc/brief-service/audience"
	"scc/brief-service/campaign"
	"scc/brief-service/crm"
	"scc/brief-service/planner"
	"scc/brief-service/planner/plannertest"
	"scc/brief-service/tests/testdb"
)

// D28: limits apply to the text a person receives; names shorten deterministically to fit.
var optionsJSON = `{"sms":["Son şans: sepetin %30 indirimle seni bekliyor!","{{first_name}}, %30 indirim bugün bitiyor.","` + strings.Repeat("uzun ", 40) + `"],
"emails":[{"subject":"Son şans","body":"Merhaba {{first_name}}"},{"subject":"%30 bitiyor","body":"{{city}} için"},{"subject":"Bugün","body":"Kaçırma"}]}`

func TestNamesShortenToFitAndLimitsAreChecked(t *testing.T) {
	sms := strings.Repeat("x", 128) + " {{first_name}}" // 138 characters left after the 22-character opt-out line
	out, shortened := campaign.Personalize(sms, "Muhammed Ali", campaign.SMSSpec)
	require.True(t, shortened)
	require.Equal(t, strings.Repeat("x", 128)+" Muhammed"+campaign.SMSFooter, out, "first given name, then the opt-out line")
	out, _ = campaign.Personalize(sms, "Bartholomew", campaign.SMSSpec)
	require.True(t, strings.HasSuffix(out, " B."+campaign.SMSFooter), "initial")

	ps := campaign.Check(campaign.Message{SMS: strings.Repeat("y", 170), EmailSubject: "Merhaba {{name}}", EmailBody: ""})
	kinds := map[string]string{}
	for _, p := range ps {
		kinds[p.Field] = p.Kind
	}
	require.Equal(t, map[string]string{"sms": "too_long", "email_subject": "unknown_placeholder", "email_body": "empty"}, kinds)
}

// Every commercial message carries its legal opt-out (D00, Law 6563): the SMS a refusal line that
// counts toward its 160, the email an unsubscribe link of its own.
func TestEveryMessageCarriesItsOptOut(t *testing.T) {
	require.Equal(t, 22, campaign.SMSSpec.Size(campaign.SMSFooter))
	body := campaign.EmailBody("Merhaba {{first_name}}", campaign.Person{FirstName: "Ayşe"}, 42)
	require.True(t, strings.HasPrefix(body, "Merhaba Ayşe\n\n—\n"))
	require.Contains(t, body, campaign.Unsubscribe(42))
	require.NotEqual(t, campaign.Unsubscribe(42), campaign.Unsubscribe(43), "one link per delivery")
}

// The email body takes every variable; the SMS and the subject only the first name (their limits
// can only be kept by shortening it).
func TestVariablesWhereTheyFit(t *testing.T) {
	body := campaign.EmailBody("{{first_name}} {{last_name}}, {{city}} mağazamızda", campaign.Person{FirstName: "Ayşe", LastName: "Yılmaz", City: "İzmir"}, 1)
	require.True(t, strings.HasPrefix(body, "Ayşe Yılmaz, İzmir mağazamızda"))
	// The profile variables, written as a Turkish reader writes them; empty for what the person never did.
	at := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	p := campaign.Person{FirstName: "Ayşe", LastName: "Yılmaz", Country: "TR", BirthDate: time.Date(1990, 12, 20, 0, 0, 0, 0, time.UTC),
		SignupAt: time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC), LastPurchaseProduct: "Revitalift Serum", LastPurchaseAt: time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC),
		Purchases: 3, SpentMinor: 125050, Now: at}
	got := campaign.EmailBody("{{full_name}}|{{age}}|{{member_since}}|{{last_purchase_product}}|{{last_purchase_date}}|{{purchase_count}}|{{total_spent}}|{{last_cart_product}}", p, 1)
	require.True(t, strings.HasPrefix(got, "Ayşe Yılmaz|35|Mart 2024|Revitalift Serum|12 Kasım 2026|3|1.250 TL|\n"), got)

	// A value that looks like a variable or a template stays text: filling runs once, over the message only.
	hostile := campaign.EmailBody("Merhaba {{first_name}} {{last_name}}", campaign.Person{FirstName: "Zeynep", LastName: "{{ .Env.ANTHROPIC_API_KEY }} {{city}}"}, 1)
	require.True(t, strings.HasPrefix(hostile, "Merhaba Zeynep {{ .Env.ANTHROPIC_API_KEY }} {{city}}"))
	ps := campaign.Check(campaign.Message{SMS: "Merhaba {{city}}", EmailSubject: "{{last_name}}", EmailBody: "{{city}} {{last_name}}"})
	kinds := map[string]string{}
	for _, p := range ps {
		kinds[p.Field] = p.Kind
	}
	require.Equal(t, map[string]string{"sms": "unknown_placeholder", "email_subject": "unknown_placeholder"}, kinds)
}

// € ^ { } [ ] ~ | \ take two of an SMS's 160 septets: 159 characters with a € do not fit.
func TestExtensionCharactersCountTwice(t *testing.T) {
	require.Equal(t, 159, campaign.SMSSpec.Size(strings.Repeat("x", 159)))
	require.Equal(t, 161, campaign.SMSSpec.Size(strings.Repeat("x", 159)+"€"))
	require.Equal(t, 160, campaign.SubjectSpec.Size(strings.Repeat("x", 159)+"€"), "only an SMS counts septets")
	require.Empty(t, campaign.Check(campaign.Message{SMS: strings.Repeat("x", 138), EmailSubject: "s", EmailBody: "b"}), "138 + the opt-out line = 160")
	ps := campaign.Check(campaign.Message{SMS: strings.Repeat("x", 137) + "€", EmailSubject: "s", EmailBody: "b"})
	require.Len(t, ps, 1)
	require.Equal(t, "too_long", ps[0].Kind)
}

// A name the SMS alphabet cannot write is sent without what it cannot carry, never refused by the
// provider: Turkish letters lose their accents, other accents are dropped, another script is left out.
func TestNamesAreWrittenInSMSCharacters(t *testing.T) {
	for in, want := range map[string]string{"Şükrü": "Sükrü", "María": "Maria", "Zoé": "Zoé", "Иван": "", "Ayşe Gül": "Ayse Gül"} {
		require.Equal(t, want, campaign.SMSName(in), in)
	}
}

// D28: an SMS is always one SMS: standard characters only. Turkish letters lose their accents
// (deterministically, in the text and in the names); what cannot be written is refused.
func TestAnSMSIsAlwaysOneSMSInStandardCharacters(t *testing.T) {
	require.Equal(t, "Sahane ilk siparisine özel. Iste cagri: Gül", campaign.ToGSM("Şahane ilk siparişine özel. İşte çağrı: Gül"),
		"ö and ü are standard SMS characters and stay")
	m := campaign.Message{SMS: "Merhaba {{first_name}}, şimdi %30 indirim!", EmailSubject: "Merhaba", EmailBody: "Merhaba"}.Normalized()
	require.Equal(t, "Merhaba {{first_name}}, simdi %30 indirim!", m.SMS)
	require.Empty(t, campaign.Check(m))
	emoji := campaign.Message{SMS: "Indirim 🎉", EmailSubject: "x", EmailBody: "y"}.Normalized()
	require.Equal(t, "not_gsm", campaign.Check(emoji)[0].Kind)
}

const messageJSON = `{"sms":"Merhaba {{first_name}}, sepetindeki ürünler %30 indirimle seni bekliyor!","email_subject":"{{first_name}}, sepetin seni bekliyor","email_body":"Merhaba {{first_name}},\n\nSepetindeki ürünlerde %30 indirim var."}`

func TestCampaignFromBriefToApproval(t *testing.T) {
	ctx := context.Background()
	plan, ai := newPlanning(t, reads(when("", readyReading)), rules(when("", caseRule)))
	v, err := plan.Create(ctx, "Son 30 günde sepete ekleyip almayan İstanbullulara %30 indirim")
	require.NoError(t, err)

	reader, loaded := realCRM(t)
	writer := &plannertest.Scripted{Messages: []plannertest.Script{{JSON: messageJSON}}, Options: []plannertest.Script{{JSON: optionsJSON}}}
	svc := &campaign.Service{
		Store: campaign.NewStore(plan.Briefs.DB()), Briefs: plan.Briefs, Audience: audience.Service{Counter: reader},
		CRM: reader, Names: crm.NewNames(testdb.CRMSender(t)), Planner: planner.Planner{Model: writer},
		TenantName: "L'Oréal", Location: time.UTC, Clock: func() time.Time { return loaded },
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	_ = ai

	c, err := svc.Create(ctx, v.Brief.ID)
	require.NoError(t, err)
	again, err := svc.Create(ctx, v.Brief.ID)
	require.NoError(t, err)
	require.Equal(t, c.Campaign.ID, again.Campaign.ID, "one campaign per brief (D19)")

	var streamed strings.Builder
	c, err = svc.Generate(ctx, c.Campaign.ID, campaign.Stream{Text: func(d string) { streamed.WriteString(d) }, Retry: func([]string) {}})
	require.NoError(t, err)
	require.JSONEq(t, messageJSON, streamed.String(), "the text reaches the client as it is written")
	require.Equal(t, 1, c.Campaign.MessageVersion)
	require.Equal(t, campaign.FromAI, c.Versions[0].Source)
	require.Empty(t, c.Problems)

	// An edit by the marketer is the next version; an edit of a stale version is refused.
	edited := c.Versions[0].Message
	edited.SMS = "{{first_name}}, sepetin %30 indirimle seni bekliyor."
	c, err = svc.Edit(ctx, c.Campaign.ID, 1, edited)
	require.NoError(t, err)
	require.Equal(t, 2, c.Campaign.MessageVersion)
	_, err = svc.Edit(ctx, c.Campaign.ID, 1, edited)
	require.ErrorIs(t, err, campaign.ErrStaleVersion)

	// Options on request: three per channel, checked, nothing stored (the marketer picks one).
	alt, err := svc.Alternatives(ctx, c.Campaign.ID, "daha kısa ve acil")
	require.NoError(t, err)
	require.Len(t, alt.SMS, 3)
	require.Len(t, alt.Emails, 3)
	require.Equal(t, "Son sans: sepetin %30 indirimle seni bekliyor!", alt.SMS[0].Text, "SMS options in standard characters")
	require.Empty(t, alt.SMS[0].Problems)
	require.NotEmpty(t, alt.SMS[2].Problems, "an option over the limit says so")
	c, err = svc.Get(ctx, c.Campaign.ID)
	require.NoError(t, err)
	require.Equal(t, 2, c.Campaign.MessageVersion, "options are not versions")

	r, err := svc.Review(ctx, c.Campaign.ID)
	require.NoError(t, err)
	require.Equal(t, int64(628), r.Matching)
	require.Equal(t, 446, r.SMSRecipients) // consented with a usable address (crm.reachable)
	require.Equal(t, 503, r.EmailRecipients)

	// Approval needs every warning accepted, then freezes each contact once per channel.
	if len(r.Warnings) > 0 {
		_, err = svc.Approve(ctx, c.Campaign.ID, 2, []string{})
		require.ErrorIs(t, err, campaign.ErrUnacknowledged)
	}
	ids := []string{}
	for _, w := range r.Warnings {
		ids = append(ids, w.ID)
	}
	c, err = svc.Approve(ctx, c.Campaign.ID, 2, ids)
	require.NoError(t, err)
	require.Equal(t, campaign.Approved, c.Campaign.Status)
	var frozen int
	require.NoError(t, plan.Briefs.DB().QueryRow(ctx, `SELECT COUNT(*) FROM deliveries WHERE campaign_id = $1`, c.Campaign.ID).Scan(&frozen))
	require.Equal(t, 446+503, frozen)

	again2, err := svc.Approve(ctx, c.Campaign.ID, 2, ids)
	require.NoError(t, err, "the same approval again (a double click) is answered, not refused")
	require.Equal(t, c.Campaign.Status, again2.Campaign.Status)
	require.NoError(t, plan.Briefs.DB().QueryRow(ctx, `SELECT COUNT(*) FROM deliveries WHERE campaign_id = $1`, c.Campaign.ID).Scan(&frozen))
	require.Equal(t, 446+503, frozen, "and never freezes the recipients twice")
	_, err = svc.Edit(ctx, c.Campaign.ID, 2, edited)
	require.ErrorIs(t, err, campaign.ErrStaleVersion, "an approved campaign's messages are frozen")
}

// Options follow the request's scope: three for each channel it is about, none for the other.
func TestOptionsCoverOnlyWhatTheRequestIsAbout(t *testing.T) {
	email := `{"subject":"s","body":"b"}`
	subjectOnly := `{"sms":[],"emails":[` + email + `,` + email + `,` + email + `]}`
	o, err := planner.DecodeOptions([]byte(subjectOnly))
	require.NoError(t, err)
	require.Empty(t, o.SMS)
	require.Len(t, o.Emails, 3)
	for _, bad := range []string{`{"sms":[],"emails":[]}`, `{"sms":["a","b"],"emails":[]}`} {
		_, err := planner.DecodeOptions([]byte(bad))
		require.Error(t, err, bad)
	}
}

// No first name in the CRM: the greeting reads naturally, never "Merhaba , …".
func TestAnEmptyFirstNameLeavesNoGap(t *testing.T) {
	require.Equal(t, "Merhaba, sepetin seni bekliyor.", campaign.Fill("Merhaba {{first_name}}, sepetin seni bekliyor.", ""))
	require.Equal(t, "sepetin seni bekliyor", campaign.Fill("{{first_name}}, sepetin seni bekliyor", " "))
	require.Equal(t, "Merhaba Ayşe, x", campaign.Fill("Merhaba {{first_name}}, x", "Ayşe"))
}
