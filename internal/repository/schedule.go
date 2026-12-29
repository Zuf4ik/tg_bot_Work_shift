package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"tg_bot/model"
)

var ErrScheduleChanged = errors.New("schedule changed")

type BatchInfo struct {
	Ticket string `json:"ticket"`
	Count  int    `json:"count"`
	First  string `json:"first"`
	Last   string `json:"last"`
}

const batchFields = `ticket::text,cardinality(shift_ids),to_char(first_day,'YYYY-MM-DD'),to_char(last_day,'YYYY-MM-DD')`

func (r *ExtraRepository) LastBatch(ctx context.Context, uid int64) (b BatchInfo, err error) {
	err = r.db.QueryRow(ctx, "SELECT "+batchFields+" FROM public.workshift_batches WHERE telegram_id=$1", uid).Scan(&b.Ticket, &b.Count, &b.First, &b.Last)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return
}

type ScheduleTx struct {
	ctx       context.Context
	tx        pgx.Tx
	uid       int64
	Rate      float64
	Zone      string
	Revision  int64
	Templates []byte
}

// Все проверки и запись используют один снимок. Предпросмотр не получает прав записи.
func (r *ExtraRepository) Schedule(ctx context.Context, uid int64, save bool, fn func(*ScheduleTx) error) error {
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	suffix := ""
	if save {
		opts.AccessMode = pgx.ReadWrite
		suffix = " FOR SHARE"
	}
	return pgx.BeginTxFunc(ctx, r.db, opts, func(tx pgx.Tx) error {
		p := &ScheduleTx{ctx: ctx, tx: tx, uid: uid}
		err := tx.QueryRow(ctx, `SELECT coalesce(u.hourly_rate,0),u.timezone,t.revision,t.items
    FROM public.users u JOIN public.workshift_templates t USING(telegram_id)
    WHERE u.telegram_id=$1`+suffix, uid).Scan(&p.Rate, &p.Zone, &p.Revision, &p.Templates)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrScheduleChanged
		}
		if err != nil {
			return err
		}
		return fn(p)
	})
}

func (p *ScheduleTx) Occupied(start, end time.Time) (bool, error) {
	var found bool
	err := p.tx.QueryRow(p.ctx, `SELECT EXISTS(SELECT 1 FROM public.shifts
 WHERE telegram_id=$1 AND start_time<$3 AND end_time>$2)`, p.uid, start, end).Scan(&found)
	return found, err
}

func (p *ScheduleTx) Bands(month string) (string, error) {
	var raw string
	err := p.tx.QueryRow(p.ctx, `SELECT (rules->'Bands')::text FROM public.workshift_payroll
 WHERE telegram_id=$1 AND month_key<=$2 ORDER BY month_key DESC LIMIT 1`, p.uid, month).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return raw, err
}

func (p *ScheduleTx) Job(id int64) (x model.ExtraTerms, err error) {
	err = p.tx.QueryRow(p.ctx, `SELECT name,`+extraRead+` FROM public.user_extra_types
 WHERE telegram_id=$1 AND id=$2 AND is_active`, p.uid, id).Scan(&x.Name, &x.Kind, &x.Amount, &x.Minutes, &x.Rate, &x.Quantity, &x.Unit, &x.Percent, &x.Note)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrScheduleChanged
	}
	return
}

func (p *ScheduleTx) Add(s model.Shift, jobs []int64) (int32, error) {
	var id int32
	err := p.tx.QueryRow(p.ctx, `INSERT INTO public.shifts(telegram_id,start_time,end_time,break_minutes,hourly_rate,timezone)
 VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, p.uid, s.StartTime, s.EndTime, int(s.Break/time.Minute), p.Rate, p.Zone).Scan(&id)
	if err != nil {
		return 0, err
	}
	if len(jobs) > 0 {
		tag, e := p.tx.Exec(p.ctx, `INSERT INTO public.shift_extras(telegram_id,shift_id,extra_definition_id)
   SELECT $1,$2,j.id FROM unnest($3::bigint[]) AS j(id)`, p.uid, id, jobs)
		if e != nil {
			return 0, e
		}
		if tag.RowsAffected() != int64(len(jobs)) {
			return 0, ErrScheduleChanged
		}
	}
	return id, nil
}

// xmin меняется даже при правке с возвратом прежних значений.
// Если версии перестали совпадать, например после восстановления БД, отмена запрещена.
const batchVersions = `SELECT jsonb_agg(jsonb_build_array(s.id,s.xmin::text,
 (SELECT jsonb_agg(jsonb_build_array(e.id,e.xmin::text) ORDER BY e.id)
  FROM public.shift_extras e WHERE e.shift_id=s.id AND e.telegram_id=$1)) ORDER BY s.id)
 FROM public.shifts s WHERE s.telegram_id=$1 AND s.id=ANY($2::integer[])`

func (p *ScheduleTx) Remember(ids []int32, first, last string) (b BatchInfo, err error) {
	err = p.tx.QueryRow(p.ctx, `INSERT INTO public.workshift_batches(telegram_id,shift_ids,versions,first_day,last_day)
 VALUES($1,$2,(`+batchVersions+`),$3::text::date,$4::text::date)
 ON CONFLICT(telegram_id) DO UPDATE SET ticket=excluded.ticket,shift_ids=excluded.shift_ids,
 versions=excluded.versions,first_day=excluded.first_day,last_day=excluded.last_day
 RETURNING `+batchFields, p.uid, ids, first, last).Scan(&b.Ticket, &b.Count, &b.First, &b.Last)
	return
}

func (r *ExtraRepository) UndoBatch(ctx context.Context, uid int64, ticket string) error {
	return pgx.BeginTxFunc(ctx, r.db, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var ids []int32
		err := tx.QueryRow(ctx, `SELECT shift_ids FROM public.workshift_batches WHERE telegram_id=$1 AND ticket::text=$2 FOR UPDATE`, uid, ticket).Scan(&ids)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrScheduleChanged
		}
		if err != nil {
			return err
		}
		// После блокировок повторно читаем версии, включая все дополнительные работы.
		for _, q := range []string{
			"SELECT id FROM public.shifts WHERE telegram_id=$1 AND id=ANY($2::integer[]) ORDER BY id FOR UPDATE",
			"SELECT id FROM public.shift_extras WHERE telegram_id=$1 AND shift_id=ANY($2::integer[]) ORDER BY id FOR UPDATE",
		} {
			if _, err = tx.Exec(ctx, q, uid, ids); err != nil {
				return err
			}
		}
		var same bool
		err = tx.QueryRow(ctx, `SELECT coalesce(versions=(`+batchVersions+`),false) FROM public.workshift_batches WHERE telegram_id=$1`, uid, ids).Scan(&same)
		if err != nil {
			return err
		}
		if !same {
			return ErrScheduleChanged
		}
		tag, err := tx.Exec(ctx, "DELETE FROM public.shifts WHERE telegram_id=$1 AND id=ANY($2::integer[])", uid, ids)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != int64(len(ids)) {
			return ErrScheduleChanged
		}
		_, err = tx.Exec(ctx, "DELETE FROM public.workshift_batches WHERE telegram_id=$1", uid)
		return err
	})
}
