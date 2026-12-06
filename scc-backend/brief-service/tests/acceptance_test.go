package tests

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"scc/brief-service/api"
	"scc/brief-service/audience"
	"scc/brief-service/brief"
	"scc/brief-service/campaign"
	"scc/brief-service/crm"
	"scc/brief-service/planner"
	"scc/brief-service/planner/plannertest"
	"scc/brief-service/planning"
	"scc/brief-service/tests/testdb"
)

// The case end to end, over HTTP only, as the UI does it, without an API key (a scripted AI):
// a brief → its audience → the AI's messages (streamed) → review → approval → start → every
// message delivered by the mock providers, each once, and only to people who consented.
func TestTheCaseEndToEndOverHTTP(t *testing.T) {
	env := newSendEnv(t, reliable, nil)
	testdb.Exec(t, env.crm, `
		INSERT INTO crm.contacts (id, first_name, last_name, email, phone, language, country, city, address, birth_date, gender, signup_at)
		SELECT n, 'Ayşe', 'L', 'c' || n || '@example.com', '+9053000000' || lpad(n::text, 2, '0'), 'tr', 'TR',
		       CASE WHEN n <= 4 THEN 'İstanbul' ELSE 'Ankara' END, 'x', '1990-01-01', 'female', now()
		FROM generate_series(1, 6) n;
		INSERT INTO crm.consents SELECT n, 'sms', CASE WHEN n IN (1, 2, 3) THEN 'granted' ELSE 'denied' END, now() FROM generate_series(1, 6) n;
		INSERT INTO crm.consents SELECT n, 'email', CASE WHEN n IN (2, 4, 5) THEN 'granted' ELSE 'denied' END, now() FROM generate_series(1, 6) n;`)

	briefs := brief.NewStore(env.brief)
	reader := crm.NewReader(env.crm)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ai := istanbul()
	ai.Messages = []plannertest.Script{{JSON: messageJSON}}
	model := planner.Planner{Model: ai}
	sender := env.start()
	srv := httptest.NewServer(api.NewHandler(api.Deps{
		Briefs: briefs, CRM: reader, Log: log, Sending: sender,
		Campaigns: &campaign.Service{Store: campaign.NewStore(env.brief), Briefs: briefs, Audience: audience.Service{Counter: reader},
			CRM: reader, Names: crm.NewNames(env.crm), Planner: model, TenantName: "L'Oréal", Location: time.UTC, Clock: time.Now, Log: log},
		Planning: &planning.Service{Briefs: briefs, Planner: model, Audience: audience.Service{Counter: reader}, Catalog: reader,
			TenantName: "L'Oréal", Location: time.UTC, Clock: time.Now, Log: log},
	}))
	t.Cleanup(srv.Close)

	// 1. The brief, planned: İstanbul is contacts 1–4.
	var b planning.View
	require.Equal(t, 201, call(t, srv, "POST", "/api/briefs", `{"text":"İstanbul'daki müşterilere sepet hatırlatması"}`, &b))
	require.Equal(t, brief.AudienceReady, b.Brief.Status)
	bid := strconv.FormatInt(b.Brief.ID, 10)

	// 2. Its campaign, and the messages the AI writes, streamed as text events then done.
	var d campaign.Details
	require.Equal(t, 200, call(t, srv, "POST", "/api/briefs/"+bid+"/campaign", "", &d))
	cid := strconv.FormatInt(d.Campaign.ID, 10)
	events := stream(t, srv, "/api/campaigns/"+cid+"/generate")
	require.Contains(t, events, "text")
	require.Equal(t, "done", events[len(events)-1])

	// 3. Review: SMS to 1, 2, 3 and email to 2, 4 (5 consented but is in Ankara); approve every warning.
	var r campaign.Review
	require.Equal(t, 200, call(t, srv, "GET", "/api/campaigns/"+cid+"/review", "", &r))
	require.Equal(t, 3, r.SMSRecipients)
	require.Equal(t, 2, r.EmailRecipients)
	ack := make([]string, len(r.Warnings))
	for i, w := range r.Warnings {
		ack[i] = strconv.Quote(w.ID)
	}
	body := `{"message_version":` + strconv.Itoa(r.MessageVersion) + `,"acknowledged":[` + strings.Join(ack, ",") + `]}`
	require.Equal(t, 200, call(t, srv, "POST", "/api/campaigns/"+cid+"/approve", body, &d))
	require.Equal(t, campaign.Approved, d.Campaign.Status)

	// 4. Approval sends nothing; starting does, and every delivery ends sent, once.
	require.Zero(t, env.stats().Totals.Requests, "approval alone sends nothing")
	require.Equal(t, 200, call(t, srv, "POST", "/api/campaigns/"+cid+"/start", "", nil))
	p := env.waitFinal(sender, d.Campaign.ID, 15*time.Second)
	require.Equal(t, campaign.Completed, p.Status)
	s := env.stats()
	require.Equal(t, 5, s.Totals.Accepted)
	require.Equal(t, 1, s.MaxPerKey, "never twice")
}

// stream posts to an SSE endpoint and returns the event names in order.
func stream(t *testing.T, srv *httptest.Server, path string) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "POST", srv.URL+path, nil)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, 200, res.StatusCode)
	var names []string
	sc := bufio.NewScanner(res.Body)
	for sc.Scan() {
		if name, ok := strings.CutPrefix(sc.Text(), "event: "); ok {
			names = append(names, name)
		}
	}
	return names
}
