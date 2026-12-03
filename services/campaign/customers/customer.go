// Package customers is the brand's customer data: profiles and behaviour events.
// The data platform owns it; this service only reads it.
package customers

// FileName is the store's SQLite file inside the service's data directory.
const FileName = "customers.db"

// Brand is the one brand this store belongs to.
type Brand struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Sector   string `json:"sector"`
	Currency string `json:"currency"`
}

// EventType is what a customer did.
type EventType string

const (
	PageView EventType = "page_view"
	CartAdd  EventType = "cart_add"
	Purchase EventType = "purchase"
)

// EventTypes lists every event type, in a fixed order.
var EventTypes = []EventType{PageView, CartAdd, Purchase}
