package gateway

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/internal/identity"
)

func cell(name string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, name+":"+r.Header.Get(UserHeader))
	}))
}

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// login returns the session cookie for ayse.
func login(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"username":"ayse","password":"ayse.123"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("login: %d %s", rec.Code, rec.Body)
	}
	return rec.Result().Cookies()[0]
}

func TestRoutesOnlyToTheSessionBrandsCell(t *testing.T) {
	loreal, avon := cell("loreal"), cell("avon")
	defer loreal.Close()
	defer avon.Close()
	cells, err := ParseCells("loreal=" + loreal.URL + ",avon=" + avon.URL)
	if err != nil {
		t.Fatal(err)
	}
	h := New(cells, identity.NewSessions("k", time.Hour), t.TempDir(), quiet)
	cookie := login(t, h)

	// Whatever the request says about a brand or a user, Ayşe's requests go to the L'Oréal cell as ayse.
	for _, path := range []string{"/api/overview", "/api/overview?brand=avon", "/api/avon/overview"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Brand", "avon")
		req.Header.Set(UserHeader, "someone-else")
		req.AddCookie(cookie)
		h.ServeHTTP(rec, req)
		if got := rec.Body.String(); got != "loreal:ayse" {
			t.Fatalf("%s → %q, want loreal:ayse", path, got)
		}
	}
}

func TestAuth(t *testing.T) {
	cells, _ := ParseCells("avon=http://127.0.0.1:1")
	h := New(cells, identity.NewSessions("k", time.Hour), t.TempDir(), quiet)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no session: %d, want 401", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"username":"ayse","password":"nope"}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d, want 401", rec.Code)
	}

	// Signed in, but no cell for loreal configured.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	req.AddCookie(login(t, h))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("no loreal cell: %d, want 502", rec.Code)
	}
}

func TestServesSPA(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("app"), 0o644)
	cells, _ := ParseCells("loreal=http://127.0.0.1:1")
	h := New(cells, identity.NewSessions("k", time.Hour), dir, quiet)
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
