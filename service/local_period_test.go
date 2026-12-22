package service

import (
	"testing"
	"time"

	"tg_bot/model"
)

func TestFilterShiftsByLocalDates(t *testing.T) {
	start := time.Date(
		2026, 12, 1, 0, 0, 0, 0, time.UTC,
	)

	end := start.AddDate(0, 1, 0)

	shiftStart := time.Date(
		2026, 12, 31, 20, 0, 0, 0, time.UTC,
	)

	shifts := []model.Shift{
		{
			ID:        1,
			StartTime: shiftStart,
			EndTime:   shiftStart.Add(2 * time.Hour),
			Timezone:  "Europe/Moscow",
		},
		{
			ID:        2,
			StartTime: shiftStart,
			EndTime:   shiftStart.Add(2 * time.Hour),
			Timezone:  "Asia/Yekaterinburg",
		},
		{
			ID:        3,
			StartTime: shiftStart,
			EndTime:   shiftStart.Add(2 * time.Hour),
			Timezone:  "Europe/Kaliningrad",
		},
		{
			ID:        4,
			StartTime: shiftStart,
			EndTime:   shiftStart.Add(2 * time.Hour),
			Timezone:  "Asia/Vladivostok",
		},
	}

	result, err := filterShiftsByLocalDates(
		shifts,
		start,
		end,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 2 {
		t.Fatalf(
			"ожидалось 2 смены, получено %d",
			len(result),
		)
	}

	if result[0].ID != 1 || result[1].ID != 3 {
		t.Fatalf("выбраны неправильные смены: %+v", result)
	}

	if result[0].StartTime.Format("15:04") != "23:00" {
		t.Fatal("неверное местное время московской смены")
	}

	if result[1].StartTime.Format("15:04") != "22:00" {
		t.Fatal("неверное местное время калининградской смены")
	}
}
