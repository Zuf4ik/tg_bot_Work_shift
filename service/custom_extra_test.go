package service

import (
	"strings"
	"testing"
	"tg_bot/model"
	"time"
)

func TestCustomExtraPay(t *testing.T) {
	start := time.Date(2026, 1, 1, 21, 0, 0, 0, time.UTC)
	s := model.Shift{StartTime: start, EndTime: start.Add(9 * time.Hour), Break: time.Hour, HourlyRate: 300, Timezone: "UTC", TelegramID: 1}
	cases := []struct {
		name  string
		terms model.ExtraTerms
		want  int64
	}{
		{"фиксированная оплата с временем для учёта", model.ExtraTerms{Kind: "fixed_amount", Amount: 37520, Minutes: 25}, 37520},
		{"разгрузка", model.ExtraTerms{Kind: "paid_minutes", Minutes: 120}, 60000},
		{"мусор", model.ExtraTerms{Kind: "paid_minutes", Minutes: 15}, 7500},
		{"своя ставка", model.ExtraTerms{Kind: "paid_minutes", Minutes: 30, Rate: 40000}, 20000},
		{"доставка, без ночной надбавки", model.ExtraTerms{Kind: "base_percent", Percent: 5000}, 120000},
		{"количество", model.ExtraTerms{Kind: "unit_price", Amount: 15000, Quantity: 2500}, 37500},
		{"половина копейки", model.ExtraTerms{Kind: "unit_price", Amount: 1, Quantity: 500}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.terms.Name = "Работа"
			got, err := ExtraKopecks(s, c.terms)
			if err != nil || got != c.want {
				t.Fatalf("получено %d, ожидалось %d, ошибка %v", got, c.want, err)
			}
		})
	}
}
func TestCustomExtraValidation(t *testing.T) {
	for _, x := range []model.ExtraTerms{
		{Kind: "fixed_amount", Name: " ", Amount: 100}, {Kind: "fixed_amount", Name: "А", Amount: -1},
		{Kind: "fixed_amount", Name: "А", Amount: 1, Percent: 1}, {Name: "А", Kind: "other"},
		{Kind: "unit_price", Name: "А", Amount: 1}, {Kind: "paid_minutes", Name: "А", Minutes: 1441},
		{Kind: "base_percent", Name: "А", Percent: 100001}, {Kind: "paid_minutes", Name: "А", Minutes: 1, Rate: 1000001},
		{Kind: "fixed_amount", Name: strings.Repeat("я", 81), Amount: 1},
	} {
		if err := x.Validate(); err == nil {
			t.Errorf("должна быть ошибка: %+v", x)
		}
	}
}
