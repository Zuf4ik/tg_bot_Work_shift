package repository

import (
	"context"
	"errors"
	"time"

	"tg_bot/model"
)

const (
	MaxQueryPeriod = 366 * 24 * time.Hour
	QueryTimeout   = 5 * time.Second
	MaxPeriodRows  = 10000
)

// GetShiftsByPeriod возвращает смены,
// начало которых входит в указанный период.
func (r *ShiftRepository) GetShiftsByPeriod(
	ctx context.Context,
	telegramID int64,
	start time.Time,
	end time.Time,
) ([]model.Shift, error) {
	if telegramID <= 0 {
		return nil, errors.New("некорректный Telegram ID")
	}

	if start.IsZero() || end.IsZero() {
		return nil, errors.New("не указан период")
	}

	if !end.After(start) {
		return nil, errors.New("некорректный период")
	}

	if end.Sub(start) > MaxQueryPeriod {
		return nil, errors.New("период не может превышать 366 дней")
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
		  AND start_time >= $2
		  AND start_time < $3
		ORDER BY start_time DESC, id DESC
		LIMIT $4
	`

	rows, err := r.db.Query(
		ctx,
		query,
		telegramID,
		start,
		end,
		MaxPeriodRows+1,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	shifts := make([]model.Shift, 0)

	for rows.Next() {
		if len(shifts) >= MaxPeriodRows {
			return nil, errors.New(
				"слишком много смен: сократите период",
			)
		}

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
