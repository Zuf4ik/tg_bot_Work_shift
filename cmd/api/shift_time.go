package main

import (
	"time"

	"tg_bot/internal/timezone"
)

func parseShiftTimeInTimezone(
	value string,
	tz string,
) (time.Time, error) {
	return timezone.ParseShiftTime(value, tz)
}
