package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"tg_bot/model"
)

type PayVersion struct {
	Rules           model.PayRules
	Source, Version string
	Calendar        int
}

var ErrPayConflict = errors.New("настройки уже изменены")

func validPayMonth(m string) bool {
	d, err := time.Parse("2006-01", m)
	return err == nil && d.Year() >= 2020 && d.Year() <= 2036
}

type payReader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func readPay(ctx context.Context, db payReader, owner int64, month string) (PayVersion, error) {
	v := PayVersion{Rules: model.DefaultPayRules(), Version: "0"}
	if owner <= 0 || !validPayMonth(month) {
		return v, errors.New("неверные параметры")
	}
	var raw []byte
	var rev int64
	err := db.QueryRow(ctx, `SELECT month_key,revision,rules FROM public.workshift_payroll
 WHERE telegram_id=$1 AND month_key<=$2 ORDER BY month_key DESC LIMIT 1`, owner, month).Scan(&v.Source, &rev, &raw)
	if err == nil {
		v.Rules = model.PayRules{}
		if err = json.Unmarshal(raw, &v.Rules); err != nil {
			return v, err
		}
		if err = v.Rules.Validate(); err != nil {
			return v, err
		}
		v.Version = fmt.Sprintf("%s/%d", v.Source, rev)
		if v.Source != month {
			v.Rules = v.Rules.NextMonth()
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return v, err
	}
	d, _ := time.Parse("2006-01", month)
	err = db.QueryRow(ctx, `SELECT COALESCE((SELECT round(norm_hours*60)::int FROM public.production_calendar WHERE year=$1 AND month=$2),0)`, d.Year(), int(d.Month())).Scan(&v.Calendar)
	return v, err
}

func (r *ExtraRepository) ReadPay(ctx context.Context, owner int64, month string) (PayVersion, error) {
	ctx, cancel := context.WithTimeout(ctx, QueryTimeout)
	defer cancel()
	return readPay(ctx, r.db, owner, month)
}

func (r *ExtraRepository) SavePay(ctx context.Context, owner int64, month, version string, rules model.PayRules) (PayVersion, error) {
	var empty PayVersion
	if err := rules.Validate(); err != nil {
		return empty, err
	}
	ctx, cancel := context.WithTimeout(ctx, QueryTimeout)
	defer cancel()
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return empty, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1::bigint)", owner); err != nil {
		return empty, err
	}
	old, err := readPay(ctx, tx, owner, month)
	if err != nil {
		return empty, err
	}
	if old.Version != version {
		return empty, ErrPayConflict
	}
	data, err := json.Marshal(rules)
	if err != nil {
		return empty, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO public.workshift_payroll AS p(telegram_id,month_key,rules) VALUES($1,$2,$3::jsonb)
 ON CONFLICT(telegram_id,month_key) DO UPDATE SET revision=p.revision+1,rules=EXCLUDED.rules`, owner, month, string(data))
	if err != nil {
		return empty, err
	}
	result, err := readPay(ctx, tx, owner, month)
	if err != nil {
		return empty, err
	}
	return result, tx.Commit(ctx)
}
