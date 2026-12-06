package sending

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/campaign"
)

// Status is where one delivery (one contact on one channel) is. The only list of them.
type Status string

const (
	Pending               Status = "pending"
	Sent                  Status = "sent"
	Failed                Status = "failed"                  // the provider refused it, or kept failing
	SkippedNoConsent      Status = "skipped_no_consent"      // consent withdrawn after approval (D23)
	SkippedInvalidAddress Status = "skipped_invalid_address" // no usable phone / email
	Cancelled             Status = "cancelled"               // the campaign was stopped first
)

// delivery is what one send needs from the brief database.
type delivery struct {
	ID         int64
	CampaignID int64
	ContactID  int64
	Channel    string
	Status     Status
	Snoozes    int
	Campaign   campaign.Status
	Message    campaign.Message // the approved version
}

var errNoDelivery = errors.New("delivery not found")

// deliveries is the delivery rows, in the brief database.
type deliveries struct {
	db *pgxpool.Pool
}

func (d deliveries) load(ctx context.Context, id int64) (delivery, error) {
	var x delivery
	err := d.db.QueryRow(ctx, `
		SELECT d.id, d.campaign_id, d.contact_id, d.channel, d.status, d.snoozes, c.status, m.sms, m.email_subject, m.email_body
		FROM deliveries d
		JOIN campaigns c ON c.id = d.campaign_id
		JOIN approvals a ON a.campaign_id = c.id
		JOIN message_versions m ON m.campaign_id = c.id AND m.version = a.message_version
		WHERE d.id = $1`, id).
		Scan(&x.ID, &x.CampaignID, &x.ContactID, &x.Channel, &x.Status, &x.Snoozes, &x.Campaign,
			&x.Message.SMS, &x.Message.EmailSubject, &x.Message.EmailBody)
	if errors.Is(err, pgx.ErrNoRows) {
		return delivery{}, errNoDelivery
	}
	return x, err
}

// finishTx gives a pending delivery its final status (only once: a delivery already final is left
// as it is) and completes the campaign if it was its last pending one.
//
// One exception to "only once": a message the provider accepted is recorded as sent even if the
// campaign was stopped while it was on its way (its row was cancelled meanwhile). The row says
// what really happened: it went out.
func finishTx(ctx context.Context, tx pgx.Tx, d delivery, status Status, providerID, detail string, now time.Time) error {
	if err := lockCampaignTx(ctx, tx, d.CampaignID); err != nil {
		return err
	}
	from := []Status{Pending}
	if status == Sent {
		from = append(from, Cancelled)
	}
	if _, err := tx.Exec(ctx, `UPDATE deliveries SET status = $2, provider_id = $3, detail = $4, updated_at = $5
		WHERE id = $1 AND status = ANY($6)`, d.ID, status, providerID, detail, now.UTC(), from); err != nil {
		return err
	}
	return completeIfDoneTx(ctx, tx, d.CampaignID)
}

// lockCampaignTx serialises the end of a campaign's deliveries: without it, the last two finishing
// at the same moment each still see the other pending, and the campaign never completes.
func lockCampaignTx(ctx context.Context, tx pgx.Tx, campaignID int64) error {
	_, err := tx.Exec(ctx, `SELECT 1 FROM campaigns WHERE id = $1 FOR UPDATE`, campaignID)
	return err
}

// completeIfDoneTx moves a sending campaign to completed when no delivery is pending. The caller
// holds the campaign's row lock (lockCampaignTx) or is the only writer.
func completeIfDoneTx(ctx context.Context, tx pgx.Tx, campaignID int64) error {
	m := campaign.Moves[campaign.Complete]
	_, err := tx.Exec(ctx, `UPDATE campaigns SET status = $2 WHERE id = $1 AND status = ANY($3)
		AND NOT EXISTS (SELECT 1 FROM deliveries WHERE campaign_id = $1 AND status = $4)`, campaignID, m.To, m.From, Pending)
	return err
}

// snooze counts one more "retry later" from the provider and returns the count.
func (d deliveries) snooze(ctx context.Context, id int64) (int, error) {
	var n int
	err := d.db.QueryRow(ctx, `UPDATE deliveries SET snoozes = snoozes + 1, updated_at = now() WHERE id = $1 RETURNING snoozes`, id).Scan(&n)
	return n, err
}

// ChannelCounts is how many deliveries of one channel are in each status.
type ChannelCounts struct {
	Pending               int `json:"pending"`
	Sent                  int `json:"sent"`
	Failed                int `json:"failed"`
	SkippedNoConsent      int `json:"skipped_no_consent"`
	SkippedInvalidAddress int `json:"skipped_invalid_address"`
	Cancelled             int `json:"cancelled"`
}

func (c *ChannelCounts) add(s Status, n int) {
	switch s {
	case Pending:
		c.Pending += n
	case Sent:
		c.Sent += n
	case Failed:
		c.Failed += n
	case SkippedNoConsent:
		c.SkippedNoConsent += n
	case SkippedInvalidAddress:
		c.SkippedInvalidAddress += n
	case Cancelled:
		c.Cancelled += n
	}
}

// Progress is a campaign's sending, counted now.
type Progress struct {
	CampaignID int64           `json:"campaign_id"`
	Status     campaign.Status `json:"status" enum:"draft,approved,sending,paused,completed,stopped"`
	SMS        ChannelCounts   `json:"sms"`
	Email      ChannelCounts   `json:"email"`
}

func (d deliveries) progress(ctx context.Context, campaignID int64) (Progress, error) {
	p := Progress{CampaignID: campaignID}
	if err := d.db.QueryRow(ctx, `SELECT status FROM campaigns WHERE id = $1`, campaignID).Scan(&p.Status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Progress{}, campaign.ErrNotFound
		}
		return Progress{}, err
	}
	rows, err := d.db.Query(ctx, `SELECT channel, status, COUNT(*) FROM deliveries WHERE campaign_id = $1 GROUP BY channel, status`, campaignID)
	if err != nil {
		return Progress{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var channel string
		var status Status
		var n int
		if err := rows.Scan(&channel, &status, &n); err != nil {
			return Progress{}, err
		}
		if channel == "sms" {
			p.SMS.add(status, n)
		} else {
			p.Email.add(status, n)
		}
	}
	return p, rows.Err()
}
