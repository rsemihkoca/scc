package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rsemihkoca/scc/scc-backend/internal/db"
)

// The overview only ever counts the session tenant's rows.
func TestOverviewIsTenantScoped(t *testing.T) {
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := db.Migrate(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO tenants VALUES ('a','A','cosmetics','TRY'),('b','B','cosmetics','TRY')`,
		`INSERT INTO customers VALUES
		  (1,'a','Ayşe','Y','a1@example.com','+905000000001','İstanbul','TR','1990-01-01','female','2025-01-01T00:00:00Z'),
		  (2,'b','Can','Z','b1@example.com','+905000000002','Ankara','TR','1990-01-01','male','2025-01-01T00:00:00Z'),
		  (3,'b','Ece','Z','b2@example.com','+905000000003','Ankara','TR','1990-01-01','female','2025-01-01T00:00:00Z')`,
		`INSERT INTO consents VALUES ('a',1,'sms','granted','2025-01-01T00:00:00Z'),('b',2,'sms','granted','2025-01-01T00:00:00Z'),('b',3,'sms','granted','2025-01-01T00:00:00Z')`,
		`INSERT INTO events(tenant_id,customer_id,type,occurred_at) VALUES ('b',2,'page_view','2025-01-02T00:00:00Z')`,
	} {
		if _, err := d.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	h := OverviewHandler(d, func(*http.Request) string { return "a" }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var ov Overview
	if err := json.NewDecoder(rec.Body).Decode(&ov); err != nil {
		t.Fatal(err)
	}
	if ov.Tenant.ID != "a" || ov.Customers != 1 || ov.SMSGranted != 1 || len(ov.Events) != 0 {
		t.Fatalf("leaked or wrong counts: %+v", ov)
	}
}
