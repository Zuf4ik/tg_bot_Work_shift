package repository

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"time"
)

type ReportSettings struct {
	Weekly    bool  `json:"weekly"`
	Monthly   bool  `json:"monthly"`
	WeekDay   int   `json:"weekDay"`
	MonthDay  int   `json:"monthDay"`
	WeekHour  int   `json:"weekHour"`
	MonthHour int   `json:"monthHour"`
	Revision  int64 `json:"revision"`
}

func (s ReportSettings) Valid() bool {
	return s.Revision >= 0 && s.WeekDay >= 1 && s.WeekDay <= 7 && s.MonthDay >= 1 && s.MonthDay <= 28 &&
		s.WeekHour >= 0 && s.WeekHour <= 23 && s.MonthHour >= 0 && s.MonthHour <= 23
}

var ErrReportChanged = errors.New("report settings changed")

func (r *UserRepository) ReportSettings(ctx context.Context, id int64) (s ReportSettings, err error) {
	err = r.db.QueryRow(ctx, `SELECT weekly,monthly,week_day,month_day,week_hour,month_hour,revision
 FROM public.workshift_reports WHERE telegram_id=$1`, id).Scan(&s.Weekly, &s.Monthly, &s.WeekDay, &s.MonthDay, &s.WeekHour, &s.MonthHour, &s.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return ReportSettings{WeekDay: 1, MonthDay: 1, WeekHour: 9, MonthHour: 10}, nil
	}
	return
}

func (r *UserRepository) SaveReports(ctx context.Context, id int64, s ReportSettings) (ReportSettings, error) {
	if id <= 0 || !s.Valid() {
		return s, errors.New("invalid report settings")
	}
	args := []any{id, s.Weekly, s.Monthly, s.WeekDay, s.MonthDay, s.WeekHour, s.MonthHour}
	query := `INSERT INTO public.workshift_reports(telegram_id,weekly,monthly,week_day,month_day,week_hour,month_hour)
 VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT DO NOTHING RETURNING revision`
	if s.Revision > 0 {
		args = append(args, s.Revision)
		query = `UPDATE public.workshift_reports SET weekly=$2,monthly=$3,week_day=$4,month_day=$5,
    week_hour=$6,month_hour=$7,revision=revision+1,changed_at=now() WHERE telegram_id=$1 AND revision=$8 RETURNING revision`
	}
	err := r.db.QueryRow(ctx, query, args...).Scan(&s.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrReportChanged
	}
	return s, err
}

type ReportTask struct {
	Owner, Revision int64
	Kind, End, Zone string
	Due             time.Time
}

// Даты строятся в часовом поясе профиля. Проверяем и вчерашний день после полуночи.
func (r *UserRepository) DueReports(ctx context.Context, at time.Time, owner int64) ([]ReportTask, error) {
	rows, err := r.db.Query(ctx, `
 WITH prefs AS (
  SELECT p.*,coalesce(u.timezone,'Asia/Yekaterinburg') AS zone
  FROM public.workshift_reports p LEFT JOIN public.users u USING(telegram_id)
  WHERE (weekly OR monthly) AND ($2::bigint=0 OR p.telegram_id=$2)
 ), due AS (
  SELECT p.telegram_id,p.revision,p.zone,e.kind,e.period_end,
    (d.day+make_time(e.hr,0,0)) AT TIME ZONE p.zone AS due_at,p.changed_at
  FROM prefs p CROSS JOIN (VALUES(0),(1)) AS n(offset_days)
  CROSS JOIN LATERAL (SELECT ($1::timestamptz AT TIME ZONE p.zone)::date-n.offset_days AS day) d
  CROSS JOIN LATERAL (VALUES
   ('week',p.week_hour,p.weekly AND extract(isodow FROM d.day)=p.week_day,date_trunc('week',d.day::timestamp)::date),
   ('month',p.month_hour,p.monthly AND extract(day FROM d.day)=p.month_day,date_trunc('month',d.day::timestamp)::date)
  ) AS e(kind,hr,enabled,period_end)
  WHERE e.enabled
 )
 SELECT telegram_id,revision,kind,to_char(period_end,'YYYY-MM-DD'),zone,due_at FROM due d
 WHERE due_at>=changed_at AND due_at<=$1 AND due_at>$1::timestamptz-interval '6 hours'
 AND NOT EXISTS(SELECT 1 FROM public.workshift_report_log l
 WHERE l.telegram_id=d.telegram_id AND l.kind=d.kind AND l.period_end=d.period_end)
 ORDER BY due_at,telegram_id,kind LIMIT 100`, at, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []ReportTask
	for rows.Next() {
		var t ReportTask
		if e := rows.Scan(&t.Owner, &t.Revision, &t.Kind, &t.End, &t.Zone, &t.Due); e != nil {
			return nil, e
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *UserRepository) ClaimReport(ctx context.Context, t ReportTask) (bool, error) {
	tag, err := r.db.Exec(ctx, `INSERT INTO public.workshift_report_log(telegram_id,kind,period_end)
 SELECT p.telegram_id,$2::text,$3::text::date FROM public.workshift_reports p LEFT JOIN public.users u USING(telegram_id)
 WHERE p.telegram_id=$1 AND p.revision=$4 AND coalesce(u.timezone,'Asia/Yekaterinburg')=$5
 AND (($2='week' AND p.weekly) OR ($2='month' AND p.monthly))
 ON CONFLICT DO NOTHING`, t.Owner, t.Kind, t.End, t.Revision, t.Zone)
	return tag.RowsAffected() == 1, err
}
