package timezone

import (
	"testing"
	"time"
)

func TestLoadValidTimezone(t *testing.T) {
	tests := []struct {
		name   string
		offset int
	}{
		{"UTC", 0},
		{"Europe/Moscow", 3},
		{"Asia/Yekaterinburg", 5},
		{"Asia/Novosibirsk", 7},
		{"Asia/Vladivostok", 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc, err := Load(tt.name)
			if err != nil {
				t.Fatal(err)
			}

			date := time.Date(
				2026, 12, 20, 12, 0, 0, 0, loc,
			)

			_, offset := date.Zone()

			if offset != tt.offset*3600 {
				t.Errorf(
					"ожидалось UTC%+d, получено UTC%+.1f",
					tt.offset,
					float64(offset)/3600,
				)
			}
		})
	}
}

func TestLoadInvalidTimezone(t *testing.T) {
	names := []string{
		"",
		"Local",
		"Mars/Olympus",
		" Europe/Moscow ",
		"UTC+999",
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(name); err == nil {
				t.Errorf("ожидалась ошибка для %q", name)
			}
		})
	}
}
