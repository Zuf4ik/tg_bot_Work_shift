package main

import "testing"

func TestParseShiftTimeInTimezone(t *testing.T) {
	tests := []struct {
		zone string
		want string
	}{
		{"Asia/Yekaterinburg", "04:00"},
		{"Europe/Moscow", "06:00"},
		{"Europe/Kaliningrad", "07:00"},
		{"Asia/Kathmandu", "03:15"},
	}

	for _, tt := range tests {
		t.Run(tt.zone, func(t *testing.T) {
			parsed, err := parseShiftTimeInTimezone(
				"2026-12-22T09:00:00",
				tt.zone,
			)

			if err != nil {
				t.Fatal(err)
			}

			if parsed.UTC().Format("15:04") != tt.want {
				t.Fatalf(
					"ожидалось %s, получено %s",
					tt.want,
					parsed.UTC().Format("15:04"),
				)
			}
		})
	}
}

func TestParseInvalidDSTTime(t *testing.T) {
	dates := []string{
		"2026-03-29T02:30:00",
		"2026-10-25T02:30:00",
	}

	for _, date := range dates {
		t.Run(date, func(t *testing.T) {
			_, err := parseShiftTimeInTimezone(
				date,
				"Europe/Berlin",
			)

			if err == nil {
				t.Fatal("ожидалась ошибка времени")
			}
		})
	}
}
