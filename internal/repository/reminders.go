package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type ReminderSettings struct {
	Lead     int   `json:"lead"`
	Evening  int   `json:"evening"`
	Finish   bool  `json:"finish"`
	Revision int64 `json:"revision"`
}

func (v ReminderSettings) Valid() bool {
	switch v.Lead {
	case 0, 30, 60, 120, 180:
	default:
		return false
	}
	return v.Revision >= 0 && (v.Evening == 0 || (v.Evening >= 18 && v.Evening <= 22))
}

var ErrReminderConflict = errors.New("reminder settings changed")

func (r *UserRepository) Reminders(ctx context.Context, uid int64) (v ReminderSettings, err error) {
	err = r.db.QueryRow(ctx, `SELECT lead_minutes,evening_hour,after_shift,revision
 FROM public.workshift_reminders WHERE telegram_id=$1`, uid).Scan(&v.Lead, &v.Evening, &v.Finish, &v.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return
}

func (r *UserRepository) SaveReminders(ctx context.Context, uid int64, v ReminderSettings) (ReminderSettings, error) {
	if uid <= 0 || !v.Valid() {
		return ReminderSettings{}, errors.New("invalid reminder settings")
	}
	var err error
	if v.Revision == 0 {
		err = r.db.QueryRow(ctx, `INSERT INTO public.workshift_reminders(telegram_id,lead_minutes,evening_hour,after_shift)
   VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING RETURNING revision`, uid, v.Lead, v.Evening, v.Finish).Scan(&v.Revision)
	} else {
		err = r.db.QueryRow(ctx, `UPDATE public.workshift_reminders SET lead_minutes=$2,evening_hour=$3,
   after_shift=$4,revision=revision+1,changed_at=now() WHERE telegram_id=$1 AND revision=$5 RETURNING revision`,
			uid, v.Lead, v.Evening, v.Finish, v.Revision).Scan(&v.Revision)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrReminderConflict
	}
	return v, err
}

type ShiftNotice struct {
	Owner      int64
	Start, End time.Time
	Zone, Kind string
}

// Выбираем только актуальные события. При совпадении двух напоминаний отправляем одно.
func (r *UserRepository) ClaimNotice(ctx context.Context, at time.Time) (*ShiftNotice, error) {
	return r.ClaimNoticeFor(ctx, at, 0)
}

func (r *UserRepository) ClaimNoticeFor(ctx context.Context, at time.Time, owner int64) (*ShiftNotice, error) {
	var n ShiftNotice
	err := r.db.QueryRow(ctx, `
 WITH due AS (
  SELECT s.id,s.telegram_id,s.start_time,s.end_time,s.timezone,d.kind,d.event_at
  FROM public.workshift_reminders p JOIN public.shifts s ON s.telegram_id=p.telegram_id
  CROSS JOIN LATERAL (VALUES
   ('before',s.start_time-make_interval(mins=>p.lead_minutes),p.lead_minutes>0),
   ('evening',(((s.start_time AT TIME ZONE s.timezone)::date-1)+make_time(p.evening_hour,0,0)) AT TIME ZONE s.timezone,p.evening_hour>0),
   ('finish',s.end_time,p.after_shift)
  ) AS d(kind,event_at,enabled)
  WHERE ($2::bigint=0 OR s.telegram_id=$2) AND (p.lead_minutes>0 OR p.evening_hour>0 OR p.after_shift)
   AND s.start_time BETWEEN $1::timestamptz-interval '25 hours' AND $1::timestamptz+interval '36 hours'
   AND d.enabled AND d.event_at>=p.changed_at AND d.event_at<=$1 AND d.event_at>$1::timestamptz-interval '5 minutes'
   AND (d.kind='finish' OR s.start_time>$1)
   AND NOT EXISTS(SELECT 1 FROM public.workshift_reminder_log l WHERE l.shift_id=s.id AND l.event_at=d.event_at)
  ORDER BY d.event_at,s.id,d.kind LIMIT 1 FOR SHARE OF s,p SKIP LOCKED
 ), claimed AS (
  INSERT INTO public.workshift_reminder_log(shift_id,event_at)
  SELECT id,event_at FROM due ON CONFLICT DO NOTHING RETURNING shift_id
 )
 SELECT telegram_id,start_time,end_time,timezone,kind FROM due JOIN claimed ON claimed.shift_id=due.id
 `, at, owner).Scan(&n.Owner, &n.Start, &n.End, &n.Zone, &n.Kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}
