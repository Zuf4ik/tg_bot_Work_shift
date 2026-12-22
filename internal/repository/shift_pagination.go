package repository

import (
	"context"
	"errors"
	"time"

	"tg_bot/model"
)

const (
	DefaultPageSize = 50
	MaxPageSize     = 100
	MaxPageOffset   = 10000
)

func (r *ShiftRepository) GetShiftsPaginated(
	ctx context.Context,
	telegramID int64,
	limit int,
	offset int,
) ([]model.Shift, error) {
	if telegramID <= 0 {
		return nil, errors.New("некорректный Telegram ID")
	}

	if limit <= 0 || limit > MaxPageSize {
		return nil, errors.New("некорректный размер страницы")
	}

	if offset < 0 || offset > MaxPageOffset {
		return nil, errors.New("некорректное смещение")
	}

	ctx, cancel := context.WithTimeout(ctx, QueryTimeout)
	defer cancel()

	query := `
		SELECT
			id,
			telegram_id,
			start_time,
			end_time,
			break_minutes,
			hourly_rate,
timezone, COALESCE(pay_bands::text, '')
		FROM shifts
		WHERE telegram_id = $1
		ORDER BY start_time DESC, id DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(
		ctx,
		query,
		telegramID,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	shifts := make([]model.Shift, 0, limit)

	for rows.Next() {
		var shift model.Shift
		var breakMinutes int

		err := rows.Scan(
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

		shifts = append(shifts, localized)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return shifts, nil
}
