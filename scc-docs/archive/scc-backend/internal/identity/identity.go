// Package identity owns users, their credentials and which brand each user belongs to (SSOT for that mapping).
package identity

import "golang.org/x/crypto/bcrypt"

// User is a marketer. A user belongs to exactly one brand and can only ever reach that brand's cell.
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Brand string `json:"brand"`
	// TimeZone is the user's IANA zone: relative windows ("last 30 days") and dates are shown in it.
	TimeZone string `json:"time_zone"`

	passwordHash string
}

// users is the v0 user list. Each brand will have its own users; for now only Ayşe exists.
// Demo credentials (README): ayse / ayse.123. Only the bcrypt hash is stored.
var users = map[string]User{
	"ayse": {ID: "ayse", Name: "Ayşe", Brand: "loreal", TimeZone: "Europe/Istanbul",
		passwordHash: "$2a$12$o64PmTKwJCRp8tiqlMbWh.cJT15V7rG5LjJsZ/stDHM4/4NJnYxTS"},
}

// dummyHash keeps the response time the same for unknown usernames.
const dummyHash = "$2a$12$o64PmTKwJCRp8tiqlMbWh.cJT15V7rG5LjJsZ/stDHM4/4NJnYxTS"

// Lookup returns the user with the given id.
func Lookup(id string) (User, bool) {
	u, ok := users[id]
	return u, ok
}

// Authenticate checks a username and password.
func Authenticate(username, password string) (User, bool) {
	u, ok := users[username]
	hash := dummyHash
	if ok {
		hash = u.passwordHash
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if !ok || err != nil {
		return User{}, false
	}
	return u, true
}
