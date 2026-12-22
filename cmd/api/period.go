package main

import (
	"context"
	"errors"
	"tg_bot/model"
	"time"
)

func parseMonthPeriod(
	value string,
) (time.Time, time.Time, error) {
	if len(value) != 7 {
		return time.Time{}, time.Time{},
			errors.New("month must be YYYY-MM")
	}

	start, err := time.Parse("2006-01", value)

	if err != nil ||
		start.Year() < 2020 ||
		start.Year() > 2036 ||
		start.Format("2006-01") != value {
		return time.Time{}, time.Time{},
			errors.New("invalid month")
	}

	end := start.AddDate(0, 1, 0)

	return start, end, nil
}

func shiftsInLocalMonth(
	shifts []model.Shift,
	month string,
) ([]model.Shift, error) {
	result := make([]model.Shift, 0, len(shifts))

	for _, shift := range shifts {
		localized, err := shift.InStoredTimezone()
		if err != nil {
			return nil, err
		}

		if localized.StartTime.Format("2006-01") == month {
			result = append(result, localized)
		}
	}

	return result, nil
}

func (a *miniAppAPI) getLocalMonthShifts(
	ctx context.Context,
	userID int64,
	monthStart time.Time,
) ([]model.Shift, error) {
	start := time.Date(
		monthStart.Year(),
		monthStart.Month(),
		1, 0, 0, 0, 0,
		time.UTC,
	)

	end := start.AddDate(0, 1, 0)

	return a.shifts.GetShiftsByLocalDates(
		ctx,
		userID,
		start,
		end,
	)
}
