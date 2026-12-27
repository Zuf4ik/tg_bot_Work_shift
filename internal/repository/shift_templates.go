package repository

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
)

var ErrTemplateConflict = errors.New("template conflict")

func (r *ExtraRepository) ReadTemplates(ctx context.Context, owner int64) (int64, []byte, error) {
	var version int64
	var data []byte
	err := r.db.QueryRow(ctx, "SELECT revision,items FROM public.workshift_templates WHERE telegram_id=$1", owner).Scan(&version, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, []byte("[]"), nil
	}
	return version, data, err
}

func (r *ExtraRepository) WriteTemplates(ctx context.Context, owner, version int64, data []byte, ids []int64) (int64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if len(ids) > 0 {
		var count int
		err = tx.QueryRow(ctx, `SELECT count(*) FROM (SELECT id FROM public.user_extra_types
   WHERE telegram_id=$1 AND id=ANY($2::bigint[]) AND is_active ORDER BY id FOR SHARE) AS available`, owner, ids).Scan(&count)
		if err != nil {
			return 0, err
		}
		if count != len(ids) {
			return 0, ErrTemplateConflict
		}
	}
	var next int64
	if version == 0 {
		err = tx.QueryRow(ctx, `INSERT INTO public.workshift_templates(telegram_id,revision,items)
   VALUES($1,1,$2::jsonb) ON CONFLICT DO NOTHING RETURNING revision`, owner, string(data)).Scan(&next)
	} else {
		err = tx.QueryRow(ctx, `UPDATE public.workshift_templates SET revision=revision+1,items=$2::jsonb
   WHERE telegram_id=$1 AND revision=$3 RETURNING revision`, owner, string(data), version).Scan(&next)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrTemplateConflict
	}
	if err != nil {
		return 0, err
	}
	return next, tx.Commit(ctx)
}
