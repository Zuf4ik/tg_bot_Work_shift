package bot

import (
	"time"

	"tg_bot/internal/timezone"
)

func shiftTimeOnDay(
	day time.Time,
	clock time.Time,
	tz string,
) (time.Time, error) {
	value := day.Format("2006-01-02") +
		"T" + clock.Format("15:04") + ":00"

	return timezone.ParseShiftTime(value, tz)
}

func shiftEndTime(
	start time.Time,
	clock time.Time,
) (time.Time, error) {
	day := time.Date(
		start.Year(),
		start.Month(),
		start.Day(),
		0, 0, 0, 0,
		time.UTC,
	)

	if clock.Format("15:04") < start.Format("15:04") {
		day = day.AddDate(0, 0, 1)
	}

	return shiftTimeOnDay(
		day,
		clock,
		start.Location().String(),
	)
}
