package repository

import (
	"context"
	"fmt"
	"time"

	"tg_bot/internal/timezone"
	"tg_bot/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ShiftRepository struct {
	db *pgxpool.Pool
}

func NewShiftRepository(db *pgxpool.Pool) *ShiftRepository {
	return &ShiftRepository{
		db: db,
	}
}

func (r *ShiftRepository) CreateShift(
	ctx context.Context,
	shift model.Shift,
) (int, error) {
	return r.CreateShiftWithExtras(ctx, shift, nil)
}

func (r *ShiftRepository) CreateShiftWithExtras(ctx context.Context, shift model.Shift, extraIDs []int64) (int, error) {
	if shift.Timezone == "" {
		shift.Timezone = timezone.Default
	}

	if _, err := timezone.Load(shift.Timezone); err != nil {
		return 0, err
	}

	var id int

	query := `
		INSERT INTO shifts (
			telegram_id,
			start_time,
			end_time,
			break_minutes,
			hourly_rate,
			timezone
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(
		ctx,
		query,
		shift.TelegramID,
		shift.StartTime,
		shift.EndTime,
		int(shift.Break.Minutes()),
		shift.HourlyRate,
		shift.Timezone,
	).Scan(&id)

	if err != nil {
		return 0, err
	}

	for _, extraID := range extraIDs {
		tag, e := tx.Exec(ctx, `INSERT INTO public.shift_extras(telegram_id,shift_id,extra_definition_id)
  SELECT telegram_id,$1,id FROM public.user_extra_types
  WHERE id=$2 AND telegram_id=$3 AND is_active`, id, extraID, shift.TelegramID)
		if e != nil {
			return 0, e
		}
		if tag.RowsAffected() != 1 {
			return 0, ErrTemplateConflict
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *ShiftRepository) DeleteShift(
	ctx context.Context,
	id int,
	telegramID int64,
) error {
	query := `
		DELETE FROM shifts
		WHERE id = $1 AND telegram_id = $2
	`

	result, err := r.db.Exec(
		ctx,
		query,
		id,
		telegramID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("смена не найдена или не принадлежит пользователю")
	}
	return nil
}

func (r *ShiftRepository) UpdateShift(
	ctx context.Context,
	id int,
	telegramID int64,
	shift model.Shift,
) error {
	query := `
        UPDATE shifts
        SET
            start_time = $1,
            end_time = $2,
            break_minutes = $3,
            hourly_rate = $4
        WHERE id = $5 AND telegram_id = $6
    `

	result, err := r.db.Exec(
		ctx,
		query,
		shift.StartTime,
		shift.EndTime,
		int(shift.Break.Minutes()),
		shift.HourlyRate,
		id,
		telegramID,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("смена не найдена или не принадлежит пользователю")
	}

	return nil
}

func (r *ShiftRepository) GetShiftByID(
	ctx context.Context,
	id int,
	telegramID int64,
) (*model.Shift, error) {
	query := `
	SELECT id, telegram_id, start_time, end_time,
	       break_minutes, hourly_rate, timezone, COALESCE(pay_bands::text, '')
	FROM shifts
	WHERE id = $1 AND telegram_id = $2
`

	var shift model.Shift
	var breakMinutes int

	err := r.db.QueryRow(
		ctx,
		query,
		id,
		telegramID,
	).Scan(
		&shift.ID,
		&shift.TelegramID,
		&shift.StartTime,
		&shift.EndTime,
		&breakMinutes,
		&shift.HourlyRate,
		&shift.Timezone, &shift.PayBands)

	if err != nil {
		return nil, err
	}

	shift.Break = time.Duration(breakMinutes) * time.Minute

	localized, err := shift.InStoredTimezone()
	if err != nil {
		return nil, err
	}

	return &localized, nil

}

// HasOverlappingShift проверяет наличие пересекающихся
// смен у конкретного пользователя.
func (r *ShiftRepository) HasOverlappingShift(
	ctx context.Context,
	telegramID int64,
	startTime time.Time,
	endTime time.Time,
	excludeID int,
) (bool, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer cancel()

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM shifts
			WHERE telegram_id = $1
			  AND start_time < $3
			  AND end_time > $2
			  AND id <> $4
		)
	`

	var exists bool

	err := r.db.QueryRow(
		ctx,
		query,
		telegramID,
		startTime,
		endTime,
		excludeID,
	).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}
