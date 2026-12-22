package bot

import (
	"time"

	"tg_bot/model"
)

func calendarShiftLocation(
	shift model.Shift,
	fallback *time.Location,
) *time.Location {
	if shift.Timezone == "" {
		return fallback
	}

	// Смены, полученные из репозитория и сервиса,
	// уже приведены к сохранённому часовому поясу.
	return shift.StartTime.Location()
}
