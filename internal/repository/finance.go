package repository

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type PaymentRecord struct {
	Date   string `json:"date"`
	Kind   string `json:"kind"`
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

type FinanceMonth struct {
	Revision int64           `json:"revision"`
	Goal     int64           `json:"goal"`
	Alert    bool            `json:"alert"`
	Payments []PaymentRecord `json:"payments"`
}

var ErrFinanceChanged = errors.New("finance revision conflict")

func (v FinanceMonth) Valid() bool {
	if v.Revision < 0 || v.Goal < 0 || v.Goal > 10000000000 || v.Alert && v.Goal == 0 || v.Payments == nil || len(v.Payments) > 200 {
		return false
	}
	for _, p := range v.Payments {
		d, e := time.Parse("2006-01-02", p.Date)
		if e != nil || d.Year() < 2020 || d.Year() > 2037 || p.Amount <= 0 || p.Amount > 10000000000 ||
			(p.Kind != "advance" && p.Kind != "salary" && p.Kind != "other") ||
			utf8.RuneCountInString(p.Note) > 120 || strings.IndexFunc(p.Note, unicode.IsControl) >= 0 {
			return false
		}
	}
	return true
}

func (r *UserRepository) Finance(ctx context.Context, id int64, month string) (v FinanceMonth, err error) {
	var raw []byte
	err = r.db.QueryRow(ctx, `SELECT revision,goal,alert_enabled,payments FROM public.workshift_finance
 WHERE telegram_id=$1 AND month_key=$2`, id, month).Scan(&v.Revision, &v.Goal, &v.Alert, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return FinanceMonth{Payments: []PaymentRecord{}}, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &v.Payments)
	}
	return
}

func (r *UserRepository) SaveFinance(ctx context.Context, id int64, month string, v FinanceMonth) (FinanceMonth, error) {
	if id <= 0 || !validPayMonth(month) || !v.Valid() {
		return v, errors.New("invalid finance month")
	}
	raw, err := json.Marshal(v.Payments)
	if err != nil {
		return v, err
	}
	args := []any{id, month, v.Goal, v.Alert, string(raw)}
	q := `INSERT INTO public.workshift_finance(telegram_id,month_key,goal,alert_enabled,payments)
 VALUES($1,$2,$3,$4,$5::jsonb) ON CONFLICT DO NOTHING RETURNING revision`
	if v.Revision > 0 {
		args = append(args, v.Revision)
		q = `UPDATE public.workshift_finance SET goal=$3,alert_enabled=$4,payments=$5::jsonb,revision=revision+1
     WHERE telegram_id=$1 AND month_key=$2 AND revision=$6 RETURNING revision`
	}
	err = r.db.QueryRow(ctx, q, args...).Scan(&v.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrFinanceChanged
	}
	return v, err
}

type GoalCheck struct {
	ID, Goal, Revision int64
	Month              string
}

func (r *UserRepository) PendingGoals(ctx context.Context, now time.Time, after int64) ([]GoalCheck, error) {
	rows, err := r.db.Query(ctx, `WITH candidates AS (
 SELECT f.*,($1::timestamptz AT TIME ZONE coalesce(u.timezone,'Asia/Yekaterinburg'))::date AS today
 FROM public.workshift_finance f LEFT JOIN public.users u USING(telegram_id)
 WHERE f.alert_enabled AND NOT f.notified AND f.telegram_id>$2)
 SELECT telegram_id,goal,revision,month_key FROM candidates WHERE
 month_key=to_char(today,'YYYY-MM') OR month_key=to_char(today-2,'YYYY-MM')
 ORDER BY telegram_id FETCH FIRST 100 ROWS WITH TIES`, now, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GoalCheck
	for rows.Next() {
		var g GoalCheck
		if e := rows.Scan(&g.ID, &g.Goal, &g.Revision, &g.Month); e != nil {
			return nil, e
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *UserRepository) ClaimGoal(ctx context.Context, g GoalCheck) (bool, error) {
	tag, err := r.db.Exec(ctx, `UPDATE public.workshift_finance SET notified=true WHERE telegram_id=$1
 AND month_key=$2 AND revision=$3 AND goal=$4 AND alert_enabled AND NOT notified`, g.ID, g.Month, g.Revision, g.Goal)
	return tag.RowsAffected() == 1, err
}
