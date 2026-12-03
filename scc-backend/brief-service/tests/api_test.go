package tests

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/api"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/crm"
)

// tinyCRM is a CRM with the real schema: 3 contacts; sms granted by 2, email by 1; 4 events.
func tinyCRM(t *testing.T) *pgxpool.Pool {
	db := freshDB(t, "crm/init/01-schema.sql")
	exec(t, db, `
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

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	h := api.NewHandler(api.Deps{
		Briefs: newStore(t),
		CRM:    crm.NewReader(tinyCRM(t)),
		Log:    slog.New(slog.NewTextHandler(io.Discard, nil)),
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
	var created brief.Brief
	if code := call(t, srv, "POST", "/api/briefs", `{"text":"Win back skincare customers"}`, &created); code != 201 {
		t.Fatalf("create: %d", code)
	}
	if created.ID == 0 || created.Status != brief.Draft {
		t.Fatalf("created = %+v", created)
	}

	var got brief.Brief
	if code := call(t, srv, "GET", "/api/briefs/"+strconv.FormatInt(created.ID, 10), "", &got); code != 200 || got.Text != created.Text {
		t.Fatalf("get: %d %+v", code, got)
	}
	var list []brief.Brief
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
		{"non-numeric id", "GET", "/api/briefs/abc", "", 404},
		{"wrong method", "DELETE", "/api/briefs/1", "", 405},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var body map[string]string
			var out any = &body
			if c.want == 405 { // the router answers this one in plain text
				out = nil
			}
			if code := call(t, srv, c.method, c.path, c.body, out); code != c.want {
				t.Fatalf("status %d, want %d", code, c.want)
			}
			if out != nil && body["error"] == "" {
				t.Fatalf("no error message: %v", body)
			}
		})
	}
}
