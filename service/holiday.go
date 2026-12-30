package service

import (
	"time"

	"tg_bot/model"
)

// Федеральные праздники РФ (ст. 112 ТК РФ), с 01.01.2027.
// https://www.consultant.ru/law/ref/calendar/proizvodstvennye/
// Обычные и перенесённые выходные отдельно не оплачиваются по двойной ставке.
func federalHoliday(t time.Time) bool {
	if t.Year() < 2027 {
		return false
	}
	switch int(t.Month())*100 + t.Day() {
	case 101, 102, 103, 104, 105, 106, 107, 108, 223, 308, 501, 509, 612, 1104:
		return true
	}
	return false
}

// Время перерыва неизвестно. Доля оплачиваемого времени одинакова
// для всех отрезков. Вторая ставка не умножает ночные надбавки.
func holidayPremium(s model.Shift) float64 {
	total := s.EndTime.Sub(s.StartTime)
	var holiday time.Duration
	for t := s.StartTime; t.Before(s.EndTime); {
		next := t.Truncate(time.Minute).Add(time.Minute)
		if next.After(s.EndTime) {
			next = s.EndTime
		}
		if federalHoliday(t) {
			holiday += next.Sub(t)
		}
		t = next
	}
	if holiday == 0 {
		return 0
	}
	base := (total - s.Break).Hours() * s.HourlyRate
	return float64(cents(base*float64(holiday)/float64(total))) / 100
}
