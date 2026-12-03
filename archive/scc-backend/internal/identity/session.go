package identity

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const cookieName = "scc_session"

// Sessions issues and verifies signed session cookies: "<user>|<expiry unix>|<hmac>".
type Sessions struct {
	key []byte
	ttl time.Duration
}

// NewSessions uses key to sign cookies. An empty key gets a random one: sessions then end on restart.
func NewSessions(key string, ttl time.Duration) *Sessions {
	k := []byte(key)
	if len(k) == 0 {
		k = make([]byte, 32)
		_, _ = rand.Read(k)
	}
	return &Sessions{key: k, ttl: ttl}
}

func (s *Sessions) sign(payload string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Start sets the session cookie for u.
func (s *Sessions) Start(w http.ResponseWriter, r *http.Request, u User) {
	exp := time.Now().Add(s.ttl).Unix()
	payload := u.ID + "|" + strconv.FormatInt(exp, 10)
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: payload + "|" + s.sign(payload), Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r),
		Expires: time.Unix(exp, 0),
	})
}

// End clears the session cookie.
func (s *Sessions) End(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r)})
}

// User returns the signed-in user of r.
func (s *Sessions) User(r *http.Request) (User, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return User{}, false
	}
	i := strings.LastIndexByte(c.Value, '|')
	if i < 0 {
		return User{}, false
	}
	payload, sig := c.Value[:i], c.Value[i+1:]
	if !hmac.Equal([]byte(sig), []byte(s.sign(payload))) {
		return User{}, false
	}
	id, expStr, ok := strings.Cut(payload, "|")
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if !ok || err != nil || time.Now().Unix() > exp {
		return User{}, false
	}
	return Lookup(id)
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}
