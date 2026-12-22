package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"tg_bot/model"
)

// На границе БД переводим NUMERIC в целые единицы без float64.
const extraRead = `calculation_type,coalesce(amount*100,0)::bigint,coalesce(duration_minutes,0),
coalesce(hourly_rate*100,0)::bigint,coalesce(quantity*1000,0)::bigint,
coalesce(unit_label,''),coalesce(percent*100,0)::bigint,coalesce(note,'')`

func (r *ExtraRepository) ExtraEntries(ctx context.Context, owner int64, shiftID int) ([]model.ExtraEntry, error) {
	if owner <= 0 || shiftID < 0 {
		return nil, errors.New("некорректный владелец или смена")
	}
	var rows pgx.Rows
	var err error
	if shiftID == 0 {
		if _, err = r.db.Exec(ctx, "SELECT public.workshift_extra_defaults($1)", owner); err != nil {
			return nil, err
		}
		rows, err = r.db.Query(ctx, `SELECT id,0::bigint,is_active,name,`+extraRead+
			` FROM public.user_extra_types WHERE telegram_id=$1 ORDER BY is_active DESC,id`, owner)
	} else {
		rows, err = r.db.Query(ctx, `SELECT id,coalesce(extra_definition_id,0),true,extra_name,`+extraRead+
			` FROM public.shift_extras WHERE telegram_id=$1 AND shift_id=$2 ORDER BY id`, owner, shiftID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.ExtraEntry, 0)
	for rows.Next() {
		var x model.ExtraEntry
		if err := rows.Scan(&x.ID, &x.TemplateID, &x.Active, &x.Name, &x.Kind, &x.Amount, &x.Minutes, &x.Rate, &x.Quantity, &x.Unit, &x.Percent, &x.Note); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}

const extraColumns = "calculation_type,amount,duration_minutes,hourly_rate,quantity,unit_label,percent,note"

// Параметры запроса зависят только от фиксированной схемы полей.
func termParams(args []any, x model.ExtraTerms) (string, []any) {
	bind := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
	number := func(v int64, scale string) string { return "NULLIF(" + bind(v) + "::bigint,0)::numeric/" + scale }
	values := []string{bind(x.Name), bind(x.Kind), number(x.Amount, "100"), "NULLIF(" + bind(x.Minutes) + "::integer,0)",
		number(x.Rate, "100"), number(x.Quantity, "1000"), "NULLIF(" + bind(x.Unit) + "::text,'')",
		number(x.Percent, "100"), "NULLIF(" + bind(x.Note) + "::text,'')"}
	return strings.Join(values, ","), args
}

// shiftID=0 обозначает каталог, entryID=0 — создание.
func (r *ExtraRepository) SaveExtraTerms(ctx context.Context, owner int64, shiftID int, entryID int64, x model.ExtraTerms) (int64, error) {
	if owner <= 0 || shiftID < 0 || entryID < 0 {
		return 0, errors.New("некорректный ID")
	}
	if err := x.Validate(); err != nil {
		return 0, err
	}
	args := []any{owner}
	table, name, where := "public.user_extra_types", "name", "telegram_id=$1"
	if shiftID > 0 {
		args = append(args, shiftID)
		table, name, where = "public.shift_extras", "extra_name", "telegram_id=$1 AND shift_id=$2"
	}
	if entryID != 0 {
		args = append(args, entryID)
		where += " AND id=$" + strconv.Itoa(len(args))
	}
	values, args := termParams(args, x)
	cols := name + "," + extraColumns
	var q string
	switch {
	case entryID > 0:
		q = "UPDATE " + table + " SET (" + cols + ")=(" + values + ")"
		if shiftID == 0 {
			q += ", updated_at=now()"
		}
		q += " WHERE " + where
	case shiftID > 0:
		q = "INSERT INTO " + table + " (telegram_id,shift_id," + cols + ") SELECT telegram_id,id," + values +
			" FROM public.shifts WHERE telegram_id=$1 AND id=$2"
	default:
		q = "INSERT INTO " + table + " (telegram_id," + cols + ") VALUES ($1," + values + ")"
	}
	var id int64
	err := r.db.QueryRow(ctx, q+" RETURNING id", args...).Scan(&id)
	return id, err
}

func (r *ExtraRepository) AttachTemplate(ctx context.Context, owner int64, shiftID int, templateID int64) (int64, error) {
	var id int64
	err := r.db.QueryRow(ctx, `INSERT INTO public.shift_extras(telegram_id,shift_id,extra_definition_id)
  SELECT s.telegram_id,s.id,t.id FROM public.shifts s
  JOIN public.user_extra_types t ON t.telegram_id=s.telegram_id
  WHERE s.telegram_id=$1 AND s.id=$2 AND t.id=$3 AND t.is_active RETURNING id`,
		owner, shiftID, templateID).Scan(&id)
	return id, err
}

func (r *ExtraRepository) ToggleTemplate(ctx context.Context, owner, id int64, active bool) error {
	tag, err := r.db.Exec(ctx, `UPDATE public.user_extra_types SET is_active=$3,updated_at=now()
  WHERE telegram_id=$1 AND id=$2`, owner, id, active)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
func (r *ExtraRepository) RemoveEntry(ctx context.Context, owner int64, shiftID int, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM public.shift_extras WHERE telegram_id=$1 AND shift_id=$2 AND id=$3`, owner, shiftID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// Одна выборка всех начислений для уже отобранных смен пользователя.
func (r *ExtraRepository) ExtrasForShifts(ctx context.Context, owner int64, shifts []model.Shift) (map[int][]model.ExtraEntry, error) {
	result := make(map[int][]model.ExtraEntry)
	if len(shifts) == 0 {
		return result, nil
	}
	ids := make([]int32, len(shifts))
	for i, s := range shifts {
		ids[i] = int32(s.ID)
	}
	rows, err := r.db.Query(ctx, `SELECT shift_id,id,coalesce(extra_definition_id,0),extra_name,`+extraRead+
		` FROM public.shift_extras WHERE telegram_id=$1 AND shift_id=ANY($2::integer[]) ORDER BY id`, owner, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var shiftID int
		var x model.ExtraEntry
		if err := rows.Scan(&shiftID, &x.ID, &x.TemplateID, &x.Name, &x.Kind, &x.Amount, &x.Minutes, &x.Rate, &x.Quantity, &x.Unit, &x.Percent, &x.Note); err != nil {
			return nil, err
		}
		x.Active = true
		result[shiftID] = append(result[shiftID], x)
	}
	return result, rows.Err()
}
