// Package consents holds each customer's permission per channel. Nothing is sent without it.
package consents

// FileName is the store's SQLite file inside the service's data directory.
const FileName = "consents.db"

// Channel is a way to reach a customer.
type Channel string

const (
	SMS   Channel = "sms"
	Email Channel = "email"
)

// Status is a customer's answer for one channel.
type Status string

const (
	Granted Status = "granted"
	Denied  Status = "denied"
)
