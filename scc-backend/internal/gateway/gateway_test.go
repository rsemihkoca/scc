package gateway

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/rsemihkoca/scc/scc-backend/internal/identity"
)

func cell(name string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, name)
	}))
}

func TestRoutesOnlyToTheSessionBrandsCell(t *testing.T) {
	loreal, avon := cell("loreal"), cell("avon")
	defer loreal.Close()
	defer avon.Close()
	cells, err := ParseCells("loreal=" + loreal.URL + ",avon=" + avon.URL)
	if err != nil {
		t.Fatal(err)
	}
	h := New(cells, identity.FixedSession("ayse"), t.TempDir(), slog.New(slog.NewTextHandler(io.Discard, nil)))

	// Whatever the request says about a brand, Ayşe's requests go to the L'Oréal cell.
	for _, path := range []string{"/api/overview", "/api/overview?brand=avon", "/api/avon/overview"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Brand", "avon")
		h.ServeHTTP(rec, req)
		if got := rec.Body.String(); got != "loreal" {
			t.Fatalf("%s → %q, want loreal", path, got)
		}
	}
}

func TestUnknownUserAndMissingCell(t *testing.T) {
	cells, _ := ParseCells("avon=http://127.0.0.1:1")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	rec := httptest.NewRecorder()
	New(cells, identity.FixedSession("nobody"), t.TempDir(), log).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown user: %d, want 401", rec.Code)
	}

	rec = httptest.NewRecorder()
	New(cells, identity.FixedSession("ayse"), t.TempDir(), log).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("no loreal cell: %d, want 502", rec.Code)
	}
}

func TestServesSPA(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("app"), 0o644)
	cells, _ := ParseCells("loreal=http://127.0.0.1:1")
	h := New(cells, identity.FixedSession("ayse"), dir, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/campaigns/42", nil))
	if rec.Body.String() != "app" {
		t.Fatalf("spa fallback = %q", rec.Body.String())
	}
}

func TestParseCellsRejectsGarbage(t *testing.T) {
	for _, s := range []string{"", "loreal", "loreal=notaurl", "=http://x"} {
		if _, err := ParseCells(s); err == nil {
			t.Fatalf("ParseCells(%q) accepted", s)
		}
	}
}
