package audience

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// Counts is the audience size, overall and per channel (customers with that consent granted).
type Counts struct {
	Total int `json:"total"`
	SMS   int `json:"sms"`
	Email int `json:"email"`
}

// Count runs the rule. customers is the brand's customer data (read-only); consents is the
// consent store. The two are separate stores with separate owners, so the ids are passed
// from one to the other instead of joining across files.
func Count(ctx context.Context, customers, consents *sql.DB, r *Rule, now time.Time) (Counts, error) {
	q, err := Compile(r, now)
	if err != nil {
		return Counts{}, err
	}
	rows, err := customers.QueryContext(ctx, q.SQL, q.Args...)
	if err != nil {
		return Counts{}, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return Counts{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return Counts{}, err
	}
	out := Counts{Total: len(ids)}
	if len(ids) == 0 {
		return out, nil
	}
	js, _ := json.Marshal(ids)
	err = consents.QueryRowContext(ctx, `
		SELECT
		  COUNT(*) FILTER (WHERE channel = 'sms'),
		  COUNT(*) FILTER (WHERE channel = 'email')
		FROM consents
		WHERE status = 'granted' AND customer_id IN (SELECT value FROM json_each(?))`, string(js),
	).Scan(&out.SMS, &out.Email)
	return out, err
}
