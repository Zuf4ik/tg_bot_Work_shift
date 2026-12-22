package service

import (
	"encoding/json"
	"testing"
	"time"

	"tg_bot/model"
)

func TestWorkShiftPayRules(t *testing.T) {
	p := model.DefaultPayRules()
	for _, tc := range []struct {
		hours float64
		want  int64
	}{{79.99, 0}, {80, 150000}, {120, 300000}, {126, 300000}, {140, 800000}, {168, 1500000}} {
		row := PayTotals{Hours: tc.hours}
		finishPay(&row, p, 168*60)
		if row.Awards != tc.want {
			t.Fatalf("%.2f ч: %d", tc.hours, row.Awards)
		}
	}
	b := p.Bands[0]
	b.End = 30
	p.Bands[0] = b
	if p.Validate() == nil {
		t.Fatal("пересечение через полночь должно отклоняться")
	}
	p.Bands[1].Active = false
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.Awards = []model.Award{
		{Name: "Разовая", Active: true, Condition: "always", Amount: 50000, Once: true},
		{Name: "Ручная", Active: true, Condition: "always", Amount: 30000, Manual: true, Confirmed: true},
		{Name: "10%", Active: true, Condition: "always", Percent: 1000},
		{Name: "Смены", Active: true, Condition: "shifts", Target: 2, Amount: 100000},
	}
	p.Deduction = 1000
	p.Norm = 360
	p.Overtime = 10000
	p.Region = 1500
	p.RegionExtras = true
	p.RegionAwards = true
	start := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	s := model.Shift{ID: 1, TelegramID: 42, StartTime: start, EndTime: start.Add(8 * time.Hour), HourlyRate: 300, Timezone: "UTC", PayBands: "[]"}
	next := s
	next.ID = 2
	next.StartTime = start.AddDate(0, 0, 1)
	next.EndTime = next.StartTime.Add(8 * time.Hour)
	r, err := BuildPayReport(p, 0, []model.Shift{next, s}, map[int]int64{1: 10000}, s.EndTime)
	if err != nil {
		t.Fatal(err)
	}
	if r.Actual.Net != 428490 || r.Actual.Withheld != 47610 || r.Actual.Total != 476100 || r.Actual.Awards != 104000 || r.Actual.Region != 62100 || r.Actual.Overtime != 60000 || r.Forecast.Awards != 228000 || r.Forecast.Overtime != 300000 {
		t.Fatalf("итоги %+v", r)
	}
	v := p.NextMonth()
	if len(v.Awards) != 3 || v.Awards[0].Confirmed || !p.Awards[1].Confirmed {
		t.Fatal("ошибка переноса премий")
	}
	if fraction(1, 5000) != 1 {
		t.Fatal("половина копейки")
	}
	p = model.DefaultPayRules()
	a := PayTotals{Hours: 150}
	finishPay(&a, p, 0)
	if a.Awards != 800000 || a.Lines[3].Status != "Нужна норма" {
		t.Fatalf("нет нормы: %+v", a)
	}
}

func TestWorkShiftPayBands(t *testing.T) {
	bands, _ := json.Marshal(model.DefaultPayRules().Bands)
	for _, tc := range []struct {
		start, zone string
		hours, br   int
		want        float64
	}{
		{"2026-03-29T00:00:00Z", "Europe/Berlin", 3, 0, 1170},
		{"2026-10-25T00:00:00Z", "Europe/Berlin", 4, 0, 1560},
		{"2026-10-25T17:00:00Z", "Asia/Yekaterinburg", 9, 30, 3300},
	} {
		start, err := time.Parse(time.RFC3339, tc.start)
		if err != nil {
			t.Fatal(err)
		}
		s := model.Shift{ID: 1, TelegramID: 42, StartTime: start, EndTime: start.Add(time.Duration(tc.hours) * time.Hour), HourlyRate: 300, Break: time.Duration(tc.br) * time.Minute, Timezone: tc.zone, PayBands: string(bands)}
		amount, err := CalculateSalary(s)
		if err != nil || amount != tc.want {
			t.Fatalf("%s: %.2f %v", tc.zone, amount, err)
		}
	}
}
