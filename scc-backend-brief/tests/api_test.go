package tests

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsemihkoca/scc/scc-backend-brief/api"
	"github.com/rsemihkoca/scc/scc-backend-brief/branddata"
	"github.com/rsemihkoca/scc/scc-backend-brief/brief"
)

// tinyBrand fills the customer and consent schemas: 3 customers; sms granted by 2, email by 1; 4 events.
func tinyBrand(t *testing.T, db *pgxpool.Pool) {
	exec(t, db, `
		CREATE TABLE customer.brand (id text, name text, sector text, currency text);
		INSERT INTO customer.brand VALUES ('loreal', 'L''Oréal', 'cosmetics', 'TRY');
		CREATE TABLE customer.customers (id bigint PRIMARY KEY);
		INSERT INTO customer.customers VALUES (1), (2), (3);
		CREATE TABLE customer.events (customer_id bigint, type text);
		INSERT INTO customer.events VALUES (1, 'page_view'), (1, 'page_view'), (2, 'cart_add'), (2, 'purchase');
		CREATE TABLE consent.consents (customer_id bigint, channel text, status text);
		INSERT INTO consent.consents VALUES (1, 'sms', 'granted'), (2, 'sms', 'granted'), (3, 'sms', 'denied'),
		                                    (1, 'email', 'granted'), (2, 'email', 'denied'), (3, 'email', 'denied')`)
}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	db := freshDB(t)
	tinyBrand(t, db)
	briefs, err := brief.NewStore(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	h := api.NewHandler(api.Deps{
		Briefs:    briefs,
		BrandData: branddata.NewReader(db),
		Log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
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
	var o branddata.Overview
	if code := call(t, newServer(t), "GET", "/api/overview", "", &o); code != 200 {
		t.Fatalf("status %d", code)
	}
	want := branddata.Overview{
		Brand:     branddata.Brand{ID: "loreal", Name: "L'Oréal", Sector: "cosmetics", Currency: "TRY"},
		Customers: 3, SMSGranted: 2, EmailGranted: 1,
		Events: branddata.Events{PageView: 2, CartAdd: 1, Purchase: 1},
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
