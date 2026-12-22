package service

import (
	"math"
	"testing"
	"time"

	"tg_bot/model"
)

func TestSalaryByTimezone(t *testing.T) {
	tests := []struct {
		zone string
		want float64
	}{
		{"Asia/Yekaterinburg", 380},
		{"Europe/Kaliningrad", 320},
	}

	start := time.Date(
		2026, 12, 22, 18, 0, 0, 0, time.UTC,
	)

	for _, tt := range tests {
		t.Run(tt.zone, func(t *testing.T) {
			shift := model.Shift{
				TelegramID: 1,
				StartTime:  start,
				EndTime:    start.Add(3 * time.Hour),
				HourlyRate: 100,
				Timezone:   tt.zone,
			}

			got, err := CalculateSalary(shift)
			if err != nil {
				t.Fatal(err)
			}

			if math.Abs(got-tt.want) > 0.000001 {
				t.Errorf(
					"ожидалось %.2f, получено %.2f",
					tt.want, got,
				)
			}
		})
	}
}
