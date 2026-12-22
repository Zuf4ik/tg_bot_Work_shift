package main

import (
	"testing"
	"time"

	"tg_bot/model"
)

func TestShiftsInLocalMonth(t *testing.T) {
	start := time.Date(
		2026, 11, 30, 20, 0, 0, 0, time.UTC,
	)

	shifts := []model.Shift{
		{
			ID:        1,
			StartTime: start,
			EndTime:   start.Add(time.Hour),
			Timezone:  "Asia/Yekaterinburg",
		},
		{
			ID:        2,
			StartTime: start,
			EndTime:   start.Add(time.Hour),
			Timezone:  "Europe/Kaliningrad",
		},
	}

	result, err := shiftsInLocalMonth(
		shifts,
		"2026-12",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 || result[0].ID != 1 {
		t.Fatal("неверная фильтрация смен по месяцу")
	}
}
