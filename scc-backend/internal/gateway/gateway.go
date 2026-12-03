// Package gateway is the single entry point: it serves the UI and forwards /api requests to the cell of
// the signed-in user's brand (DECISIONS D03). The brand comes from the session only, never from the request.
package gateway

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/rsemihkoca/scc/scc-backend/internal/identity"
)

// ParseCells parses "loreal=http://host:8080,avon=http://other:8080" into brand → cell base URL.
func ParseCells(s string) (map[string]*url.URL, error) {
	cells := map[string]*url.URL{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		brand, raw, ok := strings.Cut(part, "=")
		if !ok || brand == "" {
			return nil, fmt.Errorf("bad cell entry %q, want brand=url", part)
		}
		u, err := url.Parse(raw)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("bad cell url for %s: %q", brand, raw)
		}
		cells[brand] = u
	}
	if len(cells) == 0 {
		return nil, fmt.Errorf("no cells configured")
	}
	return cells, nil
}

// UserHeader carries the signed-in user's id from the gateway to the cell (audit: who created/approved).
// The gateway always overwrites it; cells are reachable only from the gateway.
const UserHeader = "X-SCC-User"

// TimeZoneHeader carries the signed-in user's time zone to the cell. Also always overwritten.
const TimeZoneHeader = "X-SCC-TZ"

// New returns the gateway handler.
func New(cells map[string]*url.URL, sessions *identity.Sessions, staticDir string, log *slog.Logger) http.Handler {
	proxies := map[string]*httputil.ReverseProxy{}
	for brand, target := range cells {
		p := httputil.NewSingleHostReverseProxy(target)
		p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			log.Error("cell unreachable", "brand", brand, "err", err)
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "brand service unavailable"})
		}
		proxies[brand] = p
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
			return
		}
		u, ok := identity.Authenticate(strings.TrimSpace(body.Username), body.Password)
		if !ok {
			log.Info("login failed", "username", body.Username)
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "wrong username or password"})
			return
		}
		sessions.Start(w, r, u)
		log.Info("login", "user", u.ID, "brand", u.Brand)
		writeJSON(w, http.StatusOK, u)
	})
	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		sessions.End(w, r)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/me", func(w http.ResponseWriter, r *http.Request) {
		u, ok := sessions.User(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not signed in"})
			return
		}
		writeJSON(w, http.StatusOK, u)
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		u, ok := sessions.User(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not signed in"})
			return
		}
		p, ok := proxies[u.Brand]
		if !ok {
			log.Error("no cell for brand", "brand", u.Brand, "user", u.ID)
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "brand service unavailable"})
			return
		}
		r.Header.Set(UserHeader, u.ID)
		r.Header.Set(TimeZoneHeader, u.TimeZone)
		r.Header.Del("Cookie") // the cell has no use for the session
		p.ServeHTTP(w, r)
	})
	mux.Handle("/", spa(staticDir))
	return mux
}

// spa serves built files and falls back to index.html for client-side routes.
func spa(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
