package tests

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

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

// tinyCRM is a CRM with the real schema: 3 contacts; sms granted by 2, email by 1; 4 events.
func tinyCRM(t *testing.T) *pgxpool.Pool {
	db := freshDB(t, "crm/init/01-schema.sql")
	testdb.Exec(t, db, `
		INSERT INTO crm.tenant VALUES ('loreal', 'L''Oréal', 'cosmetics', 'TRY');
		INSERT INTO crm.contacts (id, first_name, last_name, email, phone, language, country, city, address, birth_date, gender, signup_at)
		SELECT n, 'F', 'L', n || '@example.test', '+90500000000' || n, 'tr', 'TR', 'İstanbul', 'x', '1990-01-01', 'female', now()
		FROM generate_series(1, 3) n;
		INSERT INTO crm.events (contact_id, type, occurred_at, category, amount_minor) VALUES
		  (1, 'page_view', now(), NULL, NULL), (1, 'page_view', now(), NULL, NULL),
		  (2, 'cart_add', now(), 'makeup', 100), (2, 'purchase', now(), 'makeup', 100);
		INSERT INTO crm.consents VALUES
		  (1, 'sms', 'granted', now()), (2, 'sms', 'granted', now()), (3, 'sms', 'denied', now()),
		  (1, 'email', 'granted', now()), (2, 'email', 'denied', now()), (3, 'email', 'denied', now())`)
	return db
}

// istanbul: a scripted AI that reads every brief as clear and writes city in [İstanbul].
func istanbul() *plannertest.Scripted {
	return &plannertest.Scripted{
		Reads: []plannertest.Script{{JSON: `{"status":"ready","questions":[],"reason":"","feedback":{"mapped":[],"assumptions":[],"unmapped":[],"content":[]}}`}},
		Rules: []plannertest.Script{{JSON: `{"conditions":[{"kind":"attribute","field":"city","op":"in","values":["İstanbul"]}],"channels":[]}`}},
	}
}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	briefs := newStore(t)
	reader := crm.NewReader(tinyCRM(t))
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := api.NewHandler(api.Deps{
		Briefs:    briefs,
		CRM:       reader,
		Log:       log,
		Campaigns: &campaign.Service{Store: campaign.NewStore(briefs.DB()), Briefs: briefs, Log: log},
		Planning: &planning.Service{
			Briefs: briefs, Planner: planner.Planner{Model: istanbul()},
			Audience: audience.Service{Counter: reader}, Catalog: reader, TenantName: "L'Oréal",
			Location: time.UTC, Clock: time.Now, Log: log,
		},
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func call(t *testing.T, srv *httptest.Server, method, path, body string, out any) int {
	t.Helper()
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
	return res.StatusCode
}

func TestOverviewCountsOnlyGrantedConsents(t *testing.T) {
	var o crm.Overview
	if code := call(t, newServer(t), "GET", "/api/overview", "", &o); code != 200 {
		t.Fatalf("status %d", code)
	}
	want := crm.Overview{
		Tenant:   crm.Tenant{ID: "loreal", Name: "L'Oréal", Sector: "cosmetics", Currency: "TRY"},
		Contacts: 3, SMSGranted: 2, EmailGranted: 1,
		Events: crm.Events{PageView: 2, CartAdd: 1, Purchase: 1},
	}
	if o != want {
		t.Fatalf("got %+v\nwant %+v", o, want)
	}
}

func TestCreateThenReadBrief(t *testing.T) {
	srv := newServer(t)
	var created planning.View
	if code := call(t, srv, "POST", "/api/briefs", `{"text":"Win back skincare customers"}`, &created); code != 201 {
		t.Fatalf("create: %d", code)
	}
	if created.Brief.ID == 0 || created.Brief.Status != brief.AudienceReady || created.Plan.ID == 0 || len(created.Versions) != 1 {
		t.Fatalf("created = %+v", created)
	}

	var got planning.View
	if code := call(t, srv, "GET", "/api/briefs/"+strconv.FormatInt(created.Brief.ID, 10), "", &got); code != 200 || got.Brief.Text != created.Brief.Text {
		t.Fatalf("get: %d %+v", code, got)
	}
	var byUID planning.View
	if code := call(t, srv, "GET", "/api/b/"+created.Brief.UID, "", &byUID); code != 200 || byUID.Brief.ID != created.Brief.ID {
		t.Fatalf("by uid %q: %d %+v", created.Brief.UID, code, byUID.Brief)
	}
	if code := call(t, srv, "GET", "/api/b/00000000-0000-0000-0000-000000000000", "", nil); code != 404 {
		t.Fatalf("unknown uid: %d, want 404", code)
	}
	var list []brief.Entry
	if code := call(t, srv, "GET", "/api/briefs", "", &list); code != 200 || len(list) != 1 {
		t.Fatalf("list: %d %+v", code, list)
	}
}

func TestBadRequestsAreRejected(t *testing.T) {
	srv := newServer(t)
	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"empty brief", "POST", "/api/briefs", `{"text":"   "}`, 422},
		{"too long brief", "POST", "/api/briefs", `{"text":"` + strings.Repeat("a", 2001) + `"}`, 422},
		{"not JSON", "POST", "/api/briefs", `text=hi`, 400},
		{"unknown id", "GET", "/api/briefs/999", "", 404},
		{"non-numeric id", "GET", "/api/briefs/abc", "", 422},
		{"wrong method", "PATCH", "/api/briefs/1", "", 405},
		{"answers for an unknown brief", "POST", "/api/briefs/999/answers", `{"plan_id":1,"answers":[{"question":0,"choice":{"kind":"option","index":0}}]}`, 404},
		{"answer with an unknown choice kind", "POST", "/api/briefs/1/answers", `{"plan_id":1,"answers":[{"question":0,"choice":{"kind":"maybe"}}]}`, 422},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var problem map[string]any // RFC 9457 problem details
			var out any = &problem
			if c.want == 405 { // the router answers this one in plain text
				out = nil
			}
			if code := call(t, srv, c.method, c.path, c.body, out); code != c.want {
				t.Fatalf("status %d, want %d", code, c.want)
			}
			if out != nil && problem["detail"] == "" {
				t.Fatalf("no error detail: %v", problem)
			}
		})
	}
}

func TestHealthAndReadiness(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for name, c := range map[string]struct {
		ready func(context.Context) error
		want  int
	}{
		"databases answer":   {func(context.Context) error { return nil }, 200},
		"a database is down": {func(context.Context) error { return errors.New("crm-db: connection refused") }, 503},
	} {
		srv := httptest.NewServer(api.NewHandler(api.Deps{Ready: c.ready, Log: log}))
		if code := call(t, srv, "GET", "/healthz", "", nil); code != 200 {
			t.Errorf("%s: /healthz %d", name, code)
		}
		if code := call(t, srv, "GET", "/readyz", "", nil); code != c.want {
			t.Errorf("%s: /readyz %d, want %d", name, code, c.want)
		}
		srv.Close()
	}
}
