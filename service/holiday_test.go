package service

import (
	"testing"
	"time"

	"tg_bot/model"
)

func TestHolidayPremiumRU(t *testing.T) {
	for _, tc := range []struct {
		start string
		hours int
		pause int
		want  float64
	}{
		{"2026-01-01T09:00", 8, 0, 2400},
		{"2026-12-31T20:00", 4, 0, 1200},
		{"2026-12-31T20:00", 8, 0, 3600},
		{"2026-12-31T20:00", 8, 60, 3150},
		{"2027-01-01T00:00", 24, 0, 14400},
		{"2027-01-08T23:30", 1, 0, 450},
		{"2027-01-09T00:00", 8, 0, 2400},
		{"2027-05-09T09:00", 8, 30, 4500},
		{"2027-12-31T09:00", 8, 0, 2400},
	} {
		start, err := time.Parse(time.RFC3339, tc.start+":00+05:00")
		if err != nil {
			t.Fatal(err)
		}
		s := model.Shift{TelegramID: 1, Timezone: "Asia/Yekaterinburg", StartTime: start.UTC(),
			EndTime: start.UTC().Add(time.Duration(tc.hours) * time.Hour), HourlyRate: 300,
			Break: time.Duration(tc.pause) * time.Minute, PayBands: "[]"}
		got, err := CalculateSalary(s)
		if err != nil || got != tc.want {
			t.Errorf("%s: got %v, want %v, err %v", tc.start, got, tc.want, err)
		}
		if tc.start == "2026-12-31T20:00" && tc.hours == 8 && tc.pause == 0 {
			s.PayBands = ""
			if got, err := CalculateSalary(s); err != nil || got != 4080 {
				t.Errorf("night: %v %v", got, err)
			}
		}
	}
}
