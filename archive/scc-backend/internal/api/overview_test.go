package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rsemihkoca/scc/scc-backend/internal/consent"
	"github.com/rsemihkoca/scc/scc-backend/internal/customerdata"
)

func TestOverviewCountsTheCellsOwnData(t *testing.T) {
	ctx := context.Background()
	cust, err := customerdata.OpenRW(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer cust.Close()
	cons, err := consent.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer cons.Close()
	for _, q := range []string{
		`INSERT INTO brand VALUES ('a','A','cosmetics','TRY')`,
		`INSERT INTO customers VALUES
		  (1,'Ayşe','Y','a1@example.test','+905000000001','tr','TR','İstanbul','x','1990-01-01','female','2025-01-01T00:00:00Z'),
		  (2,'Can','Z','a2@example.test','+905000000002','tr','TR','Ankara','y','1990-01-01','male','2025-01-01T00:00:00Z')`,
		`INSERT INTO events(customer_id,type,occurred_at) VALUES (2,'page_view','2025-01-02T00:00:00Z')`,
	} {
		if _, err := cust.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := cons.Exec(`INSERT INTO consents VALUES (1,'sms','granted','2025-01-01T00:00:00Z'),(2,'sms','denied','2025-01-01T00:00:00Z'),(2,'email','granted','2025-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	OverviewHandler(cust, cons, slog.New(slog.NewTextHandler(io.Discard, nil)))(rec, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var ov Overview
	if err := json.NewDecoder(rec.Body).Decode(&ov); err != nil {
		t.Fatal(err)
	}
	if ov.Brand.ID != "a" || ov.Customers != 2 || ov.SMSGranted != 1 || ov.EmailGranted != 1 || ov.Events["page_view"] != 1 {
		t.Fatalf("wrong counts: %+v", ov)
	}
}
