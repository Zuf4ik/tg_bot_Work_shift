package main

import (
	"errors"
	"time"
)

func parseMonthPeriod(
	value string,
) (time.Time, time.Time, error) {
	if len(value) != 7 {
		return time.Time{}, time.Time{},
			errors.New("month must be YYYY-MM")
	}

	loc, err := time.LoadLocation("Asia/Yekaterinburg")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	start, err := time.ParseInLocation(
		"2006-01",
		value,
		loc,
	)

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
