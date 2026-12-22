package service

import (
	"context"
	"errors"
	"time"

	"tg_bot/internal/repository"
	"tg_bot/model"
)

// civilDateUTC сохраняет календарную дату,
// независимо от исходного часового пояса.
func civilDateUTC(date time.Time) time.Time {
	return time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		0, 0, 0, 0,
		time.UTC,
	)
}

// filterShiftsByLocalDates отбирает смены
// по дате начала в их сохранённом часовом поясе.
func filterShiftsByLocalDates(
	shifts []model.Shift,
	start, end time.Time,
) ([]model.Shift, error) {
	result := make([]model.Shift, 0, len(shifts))

	for _, shift := range shifts {
		localized, err := shift.InStoredTimezone()
		if err != nil {
			return nil, err
		}

		day := civilDateUTC(localized.StartTime)

		if !day.Before(start) && day.Before(end) {
			result = append(result, localized)
		}
	}

	return result, nil
}

// GetShiftsByLocalDates возвращает смены
// за календарный период [startDate, endDate).
func (s *ShiftService) GetShiftsByLocalDates(
	ctx context.Context,
	telegramID int64,
	startDate, endDate time.Time,
) ([]model.Shift, error) {
	if telegramID <= 0 {
		return nil, errors.New("некорректный Telegram ID")
	}

	if startDate.IsZero() || endDate.IsZero() {
		return nil, errors.New("не указан период")
	}

	start := civilDateUTC(startDate)
	end := civilDateUTC(endDate)

	if !end.After(start) {
		return nil, errors.New("некорректный период")
	}

	if end.Sub(start) > repository.MaxQueryPeriod {
		return nil, errors.New(
			"период не может превышать 366 дней",
		)
	}

	// Расширяем границы поиска,
	// чтобы не потерять смены из других часовых поясов.
	queryStart := start.Add(-24 * time.Hour)
	queryEnd := end.Add(24 * time.Hour)

	result := make([]model.Shift, 0)
	totalRows := 0

	// При необходимости разбиваем расширенный период
	// на несколько запросов, сохраняя ограничения репозитория.
	for queryEnd.After(queryStart) {
		lower := queryEnd.Add(-repository.MaxQueryPeriod)

		if lower.Before(queryStart) {
			lower = queryStart
		}

		shifts, err := s.GetShiftsByPeriod(
			ctx,
			telegramID,
			lower,
			queryEnd,
		)
		if err != nil {
			return nil, err
		}

		totalRows += len(shifts)

		if totalRows > repository.MaxPeriodRows {
			return nil, errors.New(
				"слишком много смен: сократите период",
			)
		}

		filtered, err := filterShiftsByLocalDates(
			shifts,
			start,
			end,
		)
		if err != nil {
			return nil, err
		}

		result = append(result, filtered...)
		queryEnd = lower
	}

	return result, nil
}
