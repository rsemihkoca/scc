package provider

import (
	"encoding/json"
	"errors"
	"strings"
)

// The two providers' APIs differ, as real SMS and email providers do.

// SMSRequest is the SMS provider's body: POST /messages {"to": "+905301234567", "text": "..."}.
type SMSRequest struct {
	To   string `json:"to"`
	Text string `json:"text"`
}

// EmailRequest is the email provider's body: POST /messages {"to", "subject", "body"}.
type EmailRequest struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// SMS: E.164 numbers only.
var SMS = Channel{Name: "sms", Valid: ValidPhone, Read: func(body []byte) (string, error) {
	var r SMSRequest
	if err := json.Unmarshal(body, &r); err != nil {
		return "", err
	}
	if strings.TrimSpace(r.Text) == "" {
		return "", errors.New("text is required")
	}
	return r.To, nil
}}

// Email: plain addresses whose domain has a dot.
var Email = Channel{Name: "email", Valid: ValidEmail, Read: func(body []byte) (string, error) {
	var r EmailRequest
	if err := json.Unmarshal(body, &r); err != nil {
		return "", err
	}
	if strings.TrimSpace(r.Subject) == "" || strings.TrimSpace(r.Body) == "" {
		return "", errors.New("subject and body are required")
	}
	return r.To, nil
}}
