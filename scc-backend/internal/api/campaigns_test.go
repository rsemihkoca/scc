package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rsemihkoca/scc/scc-backend/internal/campaign"
)

func TestCampaignsCreateAndList(t *testing.T) {
	store, err := campaign.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	mux := http.NewServeMux()
	Campaigns(mux, store, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))

	post := func(body, user string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/campaigns", strings.NewReader(body))
		if user != "" {
			req.Header.Set(UserHeader, user)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	if rec := post(`{"brief":"  "}`, "ayse"); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty brief: %d", rec.Code)
	}
	if rec := post(`{"brief":"`+strings.Repeat("a", 2001)+`"}`, "ayse"); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("long brief: %d", rec.Code)
	}
	if rec := post(`{"brief":"x"}`, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no user: %d", rec.Code)
	}
	if rec := post(`{"brief":"İstanbul'daki sepet terk edenlere hatırlatma"}`, "ayse"); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	post(`{"brief":"ikinci"}`, "ayse")

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/campaigns", nil))
	var list []campaign.Campaign
	json.NewDecoder(rec.Body).Decode(&list)
	if len(list) != 2 || list[0].Brief != "ikinci" || list[1].CreatedBy != "ayse" {
		t.Fatalf("list: %+v", list)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/campaigns/999", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing: %d", rec.Code)
	}
}
