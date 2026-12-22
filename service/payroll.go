package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strings"
	"time"

	"tg_bot/internal/repository"
	"tg_bot/model"
)

type AwardLine struct {
	Name, Status string
	Progress     float64
	Amount, Paid int64
}
type PayTotals struct {
	Hours                                                               float64
	Count                                                               int
	Base, Bands, Extras, Overtime, Awards, Region, Total, Withheld, Net int64
	Lines                                                               []AwardLine
}
type PayReport struct {
	Actual, Forecast PayTotals
	Norm             int
}

func bandPay(s model.Shift) (float64, error) {
	var bands []model.PayBand
	if err := json.Unmarshal([]byte(s.PayBands), &bands); err != nil {
		return 0, err
	}
	p := model.PayRules{Bands: bands, Awards: []model.Award{}}
	if err := p.Validate(); err != nil {
		return 0, err
	}
	if s.EndTime.Sub(s.StartTime) > 24*time.Hour {
		return 0, errors.New("слишком длинная смена")
	}
	var pct [1440]int
	for _, b := range bands {
		if b.Active {
			for m := b.Start; m != b.End; m = (m + 1) % 1440 {
				pct[m] = b.Percent
			}
		}
	}
	// Идём по реальным минутам. Пропущенный час DST не оплачивается, повторённый учитывается дважды.
	var weighted int64
	for t := s.StartTime; t.Before(s.EndTime); {
		next := t.Truncate(time.Minute).Add(time.Minute)
		if next.After(s.EndTime) {
			next = s.EndTime
		}
		weighted += int64(next.Sub(t)) * int64(pct[60*t.Hour()+t.Minute()])
		t = next
	}
	base := (s.EndTime.Sub(s.StartTime) - s.Break).Hours() * s.HourlyRate
	return float64(cents(base)+cents(float64(weighted)/float64(time.Hour)/10000*s.HourlyRate)) / 100, nil
}

func cents(x float64) int64      { return int64(math.Round(x*100 + 1e-8)) }
func fraction(n, bp int64) int64 { return n/10000*bp + (n%10000*bp+5000)/10000 }

func finishPay(t *PayTotals, p model.PayRules, norm int) {
	t.Lines = []AwardLine{}
	winners := map[string]int{}
	for _, a := range p.Awards {
		if !a.Active {
			continue
		}
		progress := 1.0
		missing := false
		switch a.Condition {
		case "hours":
			progress = t.Hours * 60 / float64(a.Target)
		case "shifts":
			progress = float64(t.Count) / float64(a.Target)
		case "norm":
			if norm == 0 {
				progress = 0
				missing = true
			} else {
				progress = t.Hours * 60 * 10000 / float64(norm) / float64(a.Target)
			}
		}
		amount := a.Amount
		if a.Percent > 0 {
			amount = fraction(t.Base, a.Percent)
		}
		line := AwardLine{Name: a.Name, Progress: math.Min(1, progress), Amount: amount}
		switch {
		case missing:
			line.Status = "Нужна норма"
		case progress+1e-10 < 1:
			line.Status = "Порог не достигнут"
		case a.Manual && !a.Confirmed:
			line.Status = "Ждёт подтверждения"
		default:
			line.Paid = amount
			line.Status = "Начислено"
			key := strings.ToLower(strings.TrimSpace(a.Group))
			if key != "" {
				if j, ok := winners[key]; ok {
					if t.Lines[j].Paid >= amount {
						line.Paid = 0
						line.Status = "Учтена другая премия"
					} else {
						t.Lines[j].Paid = 0
						t.Lines[j].Status = "Учтена другая премия"
						winners[key] = len(t.Lines)
					}
				} else {
					winners[key] = len(t.Lines)
				}
			}
		}
		t.Lines = append(t.Lines, line)
	}
	for _, line := range t.Lines {
		t.Awards += line.Paid
	}
	var base int64
	if p.RegionBase {
		base += t.Base
	}
	if p.RegionBands {
		base += t.Bands
	}
	if p.RegionExtras {
		base += t.Extras
	}
	if p.RegionAwards {
		base += t.Awards
	}
	if p.RegionOvertime {
		base += t.Overtime
	}
	t.Region = fraction(base, int64(p.Region))
	t.Total = t.Base + t.Bands + t.Extras + t.Overtime + t.Awards + t.Region
	t.Withheld = fraction(t.Total, int64(p.Deduction))
	t.Net = t.Total - t.Withheld
}

func BuildPayReport(p model.PayRules, norm int, shifts []model.Shift, extras map[int]int64, now time.Time) (PayReport, error) {
	if err := p.Validate(); err != nil {
		return PayReport{}, err
	}
	if p.Norm > 0 {
		norm = p.Norm
	}
	r := PayReport{Norm: norm}
	rows := append([]model.Shift(nil), shifts...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].StartTime.Before(rows[j].StartTime) })
	for _, s := range rows {
		hours, err := CalculateHours(s)
		if err != nil {
			return PayReport{}, err
		}
		salary, err := CalculateSalary(s)
		if err != nil {
			return PayReport{}, err
		}
		base := cents(hours * s.HourlyRate)
		add := func(t *PayTotals) {
			if norm > 0 && p.Overtime > 0 {
				over := math.Min(hours, math.Max(0, t.Hours+hours-float64(norm)/60))
				t.Overtime += cents(over * s.HourlyRate * float64(p.Overtime) / 10000)
			}
			t.Count++
			t.Hours += hours
			t.Base += base
			t.Bands += cents(salary) - base
			t.Extras += extras[s.ID]
		}
		add(&r.Forecast)
		if !s.EndTime.After(now) {
			add(&r.Actual)
		}
	}
	finishPay(&r.Actual, p, norm)
	finishPay(&r.Forecast, p, norm)
	return r, nil
}

// Для месяцев без настроек остаётся прежняя премия.
func MonthlyPay(ctx context.Context, repo *repository.ExtraRepository, uid int64, month string, shifts []model.Shift, now time.Time, rows map[int][]model.ExtraEntry) (*PayReport, error) {
	v, err := repo.ReadPay(ctx, uid, month)
	if err != nil || v.Source == "" {
		return nil, err
	}
	if rows == nil {
		rows, err = repo.ExtrasForShifts(ctx, uid, shifts)
		if err != nil {
			return nil, err
		}
	}
	extras := map[int]int64{}
	for _, s := range shifts {
		if s.TelegramID != uid {
			return nil, errors.New("чужая смена")
		}
		for _, x := range rows[s.ID] {
			amount, e := ExtraKopecks(s, x.ExtraTerms)
			if e != nil {
				return nil, e
			}
			extras[s.ID] += amount
		}
	}
	result, err := BuildPayReport(v.Rules, v.Calendar, shifts, extras, now)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
