package repository

import (
	"testing"
	"time"

	"tg_bot/model"
)

func TestShiftTimezone(t *testing.T) {
	startUTC := time.Date(
		2026, 11, 11, 9, 0, 0, 0, time.UTC,
	)

	endUTC := startUTC.Add(7 * time.Hour)

	tests := []struct {
		zone  string
		start string
		end   string
	}{
		{
			"Asia/Yekaterinburg",
			"2026-11-11 14:00",
			"2026-11-11 21:00",
		},
		{
			"Europe/Kaliningrad",
			"2026-11-11 11:00",
			"2026-11-11 18:00",
		},
		{
			"Asia/Vladivostok",
			"2026-11-11 19:00",
			"2026-11-12 02:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.zone, func(t *testing.T) {
			shift := model.Shift{
				StartTime: startUTC,
				EndTime:   endUTC,
				Timezone:  tt.zone,
			}

			localized, err := shift.InStoredTimezone()
			if err != nil {
				t.Fatal(err)
			}

			const layout = "2006-01-02 15:04"

			if localized.StartTime.Format(layout) != tt.start ||
				localized.EndTime.Format(layout) != tt.end {
				t.Fatalf(
					"неверное время смены: %s — %s",
					localized.StartTime,
					localized.EndTime,
				)
			}

			if !localized.StartTime.Equal(startUTC) ||
				!localized.EndTime.Equal(endUTC) {
				t.Fatal("изменился фактический момент времени")
			}

			if localized.StartTime.Location().String() != tt.zone {
				t.Fatal("неверный часовой пояс")
			}
		})
	}
}
