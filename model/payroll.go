package model

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Все суммы в копейках, проценты в сотых долях процента, интервалы в минутах.
type PayBand struct {
	Name                string
	Start, End, Percent int
	Active              bool
}
type Award struct {
	Name, Condition, Group          string
	Target, Amount, Percent         int64
	Active, Manual, Confirmed, Once bool
}
type PayRules struct {
	Bands                                                               []PayBand
	Awards                                                              []Award
	Break, Norm, Overtime, Region, Deduction                            int
	RegionBase, RegionBands, RegionExtras, RegionAwards, RegionOvertime bool
}

func DefaultPayRules() PayRules {
	return PayRules{
		Break: 30, RegionBase: true, RegionBands: true, RegionOvertime: true,
		Bands: []PayBand{{"Вечерняя", 1320, 0, 2000, true}, {"Ночная", 0, 420, 3000, true}},
		Awards: []Award{
			{Name: "80 часов", Condition: "hours", Group: "Часы за месяц", Target: 4800, Amount: 150000, Active: true},
			{Name: "120 часов", Condition: "hours", Group: "Часы за месяц", Target: 7200, Amount: 300000, Active: true},
			{Name: "140 часов", Condition: "hours", Group: "Часы за месяц", Target: 8400, Amount: 800000, Active: true},
			{Name: "Выполнение нормы", Condition: "norm", Group: "Часы за месяц", Target: 10000, Amount: 1500000, Active: true},
		},
	}
}

func payName(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 80 && strings.IndexFunc(s, unicode.IsControl) < 0
}

func (p PayRules) Validate() error {
	if p.Bands == nil || p.Awards == nil || len(p.Bands) > 24 || len(p.Awards) > 64 || p.Norm < 0 || p.Norm > 44640 || p.Break < 0 || p.Break > 360 || p.Overtime < 0 || p.Overtime > 100000 || p.Deduction < 0 || p.Deduction > 10000 || p.Region < 0 || p.Region > 100000 {
		return errors.New("проверьте параметры оплаты")
	}
	if p.Region > 0 && !(p.RegionBase || p.RegionBands || p.RegionOvertime || p.RegionExtras || p.RegionAwards) {
		return errors.New("нет базы районной надбавки")
	}
	var busy [1440]bool
	for _, b := range p.Bands {
		if !payName(b.Name) || b.Start < 0 || b.Start >= 1440 || b.End < 0 || b.End >= 1440 || b.Start == b.End || b.Percent <= 0 || b.Percent > 100000 {
			return errors.New("некорректная надбавка")
		}
		if b.Active {
			for i := b.Start; i != b.End; i = (i + 1) % 1440 {
				if busy[i] {
					return errors.New("интервалы надбавок пересекаются")
				}
				busy[i] = true
			}
		}
	}
	for _, a := range p.Awards {
		if !payName(a.Name) || (a.Group != "" && !payName(a.Group)) || a.Amount < 0 || a.Amount > 100000000 || a.Percent < 0 || a.Percent > 100000 || (a.Amount > 0) == (a.Percent > 0) || (!a.Manual && a.Confirmed) {
			return errors.New("некорректная премия")
		}
		var limit int64
		switch a.Condition {
		case "always":
			if a.Target != 0 {
				return errors.New("лишний порог")
			}
			continue
		case "hours":
			limit = 44640
		case "shifts":
			limit = 10000
		case "norm":
			limit = 100000
		default:
			return errors.New("неизвестное условие")
		}
		if a.Target < 1 || a.Target > limit {
			return errors.New("проверьте порог")
		}
	}
	return nil
}

// Подтверждение и разовые выплаты относятся только к одному месяцу.
func (p PayRules) NextMonth() PayRules {
	previous := p.Awards
	p.Awards = []Award{}
	for _, a := range previous {
		if !a.Once {
			a.Confirmed = false
			p.Awards = append(p.Awards, a)
		}
	}
	return p
}
