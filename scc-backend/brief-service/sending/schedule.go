package sending

import (
	"context"
	"errors"
	"fmt"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"scc/brief-service/briefdb"
	t "scc/brief-service/briefdb/table"
	"scc/brief-service/campaign"
)

// Scheduled sending (the case's bonus): an approved campaign starts by itself at a time the
// marketer chose. The start is a River job scheduled for that time; it runs the same start as the
// button (EnqueueTx), so consent and everything else are checked as they are then (D46).

// StartArgs is the job that starts a scheduled campaign.
type StartArgs struct {
	CampaignID int64 `json:"campaign_id"`
}

func (StartArgs) Kind() string { return "start_campaign" }

// The furthest a start can be scheduled (the nearest is Config.ScheduleLead).
const maxLead = 30 * 24 * time.Hour

// ErrBadSchedule: the time is in the past, too soon or too far away.
var ErrBadSchedule = errors.New("a start can be scheduled from 30 seconds to 30 days ahead")

type starter struct {
	river.WorkerDefaults[StartArgs]
	s *Sender
}

// Work starts the campaign if its schedule still stands; a campaign started by hand, stopped or
// unscheduled meanwhile is left as it is.
func (w *starter) Work(ctx context.Context, job *river.Job[StartArgs]) error {
	ss := t.ScheduledStarts
	return pgx.BeginFunc(ctx, w.s.db, func(tx pgx.Tx) error {
		n, err := briefdb.Exec(ctx, tx, ss.DELETE().WHERE(ss.CampaignID.EQ(pg.Int(job.Args.CampaignID)).AND(ss.JobID.EQ(pg.Int(job.ID)))))
		if err != nil || n == 0 {
			return err // unscheduled or rescheduled: nothing to do
		}
		if err := w.s.EnqueueTx(ctx, tx, job.Args.CampaignID); err != nil {
			if errors.Is(err, campaign.ErrBadTransition) {
				return nil // no longer approved (started by hand, stopped): its schedule is simply gone
			}
			return err
		}
		return nil
	})
}

// Schedule makes an approved campaign start by itself at a time; a new time replaces the old one.
func (s *Sender) Schedule(ctx context.Context, campaignID int64, at time.Time) (Progress, error) {
	now := s.clock()
	if at.Before(now.Add(s.cfg.ScheduleLead)) || at.After(now.Add(maxLead)) {
		return Progress{}, ErrBadSchedule
	}
	c, ss := t.Campaigns, t.ScheduledStarts
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var status string
		err := briefdb.Scan(ctx, tx, pg.SELECT(c.Status).FROM(c).WHERE(c.ID.EQ(pg.Int(campaignID))).FOR(pg.UPDATE()), &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return campaign.ErrNotFound
		}
		if err != nil {
			return err
		}
		if campaign.Status(status) != campaign.Approved {
			return fmt.Errorf("%w: only an approved campaign that has not started can be scheduled", campaign.ErrBadTransition)
		}
		if err := s.unscheduleTx(ctx, tx, campaignID); err != nil {
			return err
		}
		res, err := s.river.InsertTx(ctx, tx, StartArgs{CampaignID: campaignID}, &river.InsertOpts{ScheduledAt: at.UTC(), Queue: river.QueueDefault})
		if err != nil {
			return err
		}
		_, err = briefdb.Exec(ctx, tx, ss.INSERT(ss.CampaignID, ss.StartAt, ss.JobID).VALUES(campaignID, at.UTC(), res.Job.ID))
		return err
	})
	if err != nil {
		return Progress{}, err
	}
	return s.Progress(ctx, campaignID)
}

// Unschedule cancels a scheduled start; the campaign stays approved.
func (s *Sender) Unschedule(ctx context.Context, campaignID int64) (Progress, error) {
	if err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.unscheduleTx(ctx, tx, campaignID) }); err != nil {
		return Progress{}, err
	}
	return s.Progress(ctx, campaignID)
}

func (s *Sender) unscheduleTx(ctx context.Context, tx pgx.Tx, campaignID int64) error {
	ss := t.ScheduledStarts
	var jobID int64
	err := briefdb.Scan(ctx, tx, ss.DELETE().WHERE(ss.CampaignID.EQ(pg.Int(campaignID))).RETURNING(ss.JobID), &jobID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.river.JobCancelTx(ctx, tx, jobID)
	return err
}

// startsAt is when a campaign is scheduled to start, "" when it is not.
func (s *Sender) startsAt(ctx context.Context, campaignID int64) (string, error) {
	ss := t.ScheduledStarts
	var at time.Time
	err := briefdb.Scan(ctx, s.db, pg.SELECT(ss.StartAt).FROM(ss).WHERE(ss.CampaignID.EQ(pg.Int(campaignID))), &at)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return at.UTC().Format(time.RFC3339), nil
}
