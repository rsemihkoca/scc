package identity

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthenticate(t *testing.T) {
	if u, ok := Authenticate("ayse", "ayse.123"); !ok || u.Brand != "loreal" {
		t.Fatalf("ayse login failed: %+v %v", u, ok)
	}
	for _, c := range [][2]string{{"ayse", "wrong"}, {"nobody", "ayse.123"}, {"", ""}} {
		if _, ok := Authenticate(c[0], c[1]); ok {
			t.Fatalf("accepted %v", c)
		}
	}
}

func TestSessionCookie(t *testing.T) {
	s := NewSessions("k", time.Hour)
	u, _ := Lookup("ayse")
	rec := httptest.NewRecorder()
	s.Start(rec, httptest.NewRequest(http.MethodPost, "/", nil), u)
	cookie := rec.Result().Cookies()[0]

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	if got, ok := s.User(req); !ok || got.ID != "ayse" {
		t.Fatalf("valid cookie rejected")
	}

	tampered := *cookie
	tampered.Value = "other" + cookie.Value[len("ayse"):]
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&tampered)
	if _, ok := s.User(req); ok {
		t.Fatal("tampered cookie accepted")
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	if _, ok := NewSessions("other-key", time.Hour).User(req); ok {
		t.Fatal("cookie signed with another key accepted")
	}
}
