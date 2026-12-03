package overview_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rsemihkoca/scc/services/campaign/overview"
	"github.com/rsemihkoca/scc/tests/campaign/fixture"
)

func TestBuild(t *testing.T) {
	b := fixture.Loreal(t)
	o, err := overview.Build(context.Background(), b.Customers, b.Consents)
	if err != nil {
		t.Fatal(err)
	}
	if o.Brand.ID != "loreal" || o.Brand.Currency != "TRY" {
		t.Errorf("brand = %+v", o.Brand)
	}
	if o.Customers != 10000 || o.SMSGranted != 7043 || o.EmailGranted != 7972 {
		t.Errorf("counts = %d/%d/%d", o.Customers, o.SMSGranted, o.EmailGranted)
	}
	if o.Events.PageView == 0 || o.Events.CartAdd == 0 || o.Events.Purchase == 0 {
		t.Errorf("events = %+v", o.Events)
	}
}

func TestHandler(t *testing.T) {
	b := fixture.Loreal(t)
	h := overview.Handler(b.Customers, b.Consents, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, "/api/overview", nil))

	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("status %d, type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var o overview.Overview
	if err := json.NewDecoder(rec.Body).Decode(&o); err != nil {
		t.Fatal(err)
	}
	if o.Customers != 10000 {
		t.Fatalf("customers = %d", o.Customers)
	}
}
