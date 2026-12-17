package service

import (
	"math"
	"testing"
	"time"

	"tg_bot/model"
)

func TestValidateHourlyRate(t *testing.T) {
	tests := []struct {
		name    string
		rate    float64
		wantErr bool
	}{
		{"обычная ставка", 250, false},
		{"нулевая ставка", 0, false},
		{"максимальная ставка", 10000, false},
		{"превышение лимита", 10000.01, true},
		{"отрицательная ставка", -1, true},
		{"огромное число", math.MaxFloat64, true},
		{"отрицательное огромное число", -math.MaxFloat64, true},
		{"NaN", math.NaN(), true},
		{"положительная бесконечность", math.Inf(1), true},
		{"отрицательная бесконечность", math.Inf(-1), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateHourlyRate(tt.rate)

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"ValidateHourlyRate(%v): error = %v, wantErr = %v",
					tt.rate,
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestValidateShiftTime(t *testing.T) {
	start := time.Date(
		2026, 12, 12, 9, 0, 0, 0, time.UTC,
	)

	tests := []struct {
		name      string
		duration  time.Duration
		breakTime time.Duration
		wantErr   bool
	}{
		{"обычная смена", 8 * time.Hour, 30 * time.Minute, false},
		{"минимальная смена", time.Minute, 0, false},
		{"максимальная смена", 24 * time.Hour, 0, false},
		{"нулевая смена", 0, 0, true},
		{"отрицательная смена", -time.Hour, 0, true},
		{"смена меньше минуты", time.Second, 0, true},
		{"смена больше суток", 25 * time.Hour, 0, true},
		{"смена на год", 365 * 24 * time.Hour, 0, true},
		{"огромная длительность", time.Duration(math.MaxInt64), 0, true},
		{"отрицательный перерыв", 8 * time.Hour, -time.Minute, true},
		{"максимальный перерыв", 8 * time.Hour, 6 * time.Hour, false},
		{"перерыв больше лимита", 8 * time.Hour, 7 * time.Hour, true},
		{"перерыв равен смене", 4 * time.Hour, 4 * time.Hour, true},
		{"перерыв больше смены", 4 * time.Hour, 5 * time.Hour, true},
		{"огромный перерыв", 8 * time.Hour, time.Duration(math.MaxInt64), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shift := model.Shift{
				StartTime:  start,
				EndTime:    start.Add(tt.duration),
				Break:      tt.breakTime,
				HourlyRate: 250,
			}

			err := ValidateShiftTime(shift)

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"error = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestValidateShiftDates(t *testing.T) {
	tests := []struct {
		name  string
		start time.Time
	}{
		{"нулевая дата", time.Time{}},
		{"слишком ранняя дата", time.Date(
			1900, 1, 1, 9, 0, 0, 0, time.UTC,
		)},
		{"слишком поздняя дата", time.Date(
			9999, 1, 1, 9, 0, 0, 0, time.UTC,
		)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shift := model.Shift{
				StartTime:  tt.start,
				EndTime:    tt.start.Add(8 * time.Hour),
				HourlyRate: 250,
			}

			if err := ValidateShiftTime(shift); err == nil {
				t.Error("ожидалась ошибка валидации даты")
			}
		})
	}
}
