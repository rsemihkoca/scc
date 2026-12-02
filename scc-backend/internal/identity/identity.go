// Package identity owns users and which brand each user belongs to. It is the only source of that mapping (SSOT).
package identity

import "net/http"

// User is a marketer. A user belongs to exactly one brand and can only ever reach that brand's cell.
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Brand string `json:"brand"`
}

// users is the v0 user list. Each brand will have its own users; for now only Ayşe exists.
var users = map[string]User{
	"ayse": {ID: "ayse", Name: "Ayşe", Brand: "loreal"},
}

// Lookup returns the user with the given id.
func Lookup(id string) (User, bool) {
	u, ok := users[id]
	return u, ok
}

// Session resolves the signed-in user of a request.
type Session func(*http.Request) (User, bool)

// FixedSession is the v0 session: there is no login screen yet, every request is the given user.
func FixedSession(userID string) Session {
	return func(*http.Request) (User, bool) { return Lookup(userID) }
}
