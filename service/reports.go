package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"tg_bot/internal/repository"
)

func ReportEnd(now time.Time, kind string) time.Time {
	d := civilDateUTC(now)
	if kind == "week" {
		return d.AddDate(0, 0, -(int(d.Weekday())+6)%7)
	}
	return d.AddDate(0, 0, 1-d.Day())
}

func reportStart(end time.Time, kind string) time.Time {
	if kind == "week" {
		return end.AddDate(0, 0, -7)
	}
	return end.AddDate(0, -1, 0)
}

type DigestService struct {
	Shifts *ShiftService
	Extra  *repository.ExtraRepository
}

func (d DigestService) period(ctx context.Context, id int64, start, end, now time.Time, monthly bool) (PayTotals, int, error) {
	var t PayTotals
	shifts, err := d.Shifts.GetShiftsByLocalDates(ctx, id, start, end)
	if err != nil {
		return t, 0, err
	}
	jobs, err := d.Extra.ExtrasForShifts(ctx, id, shifts)
	if err != nil {
		return t, 0, err
	}
	if monthly {
		pay, e := MonthlyPay(ctx, d.Extra, id, start.Format("2006-01"), shifts, now, jobs)
		if e != nil {
			return t, 0, e
		}
		if pay != nil {
			return pay.Actual, pay.Norm, nil
		}
	}
	var legacyTotal float64
	for _, s := range shifts {
		if s.TelegramID != id {
			return t, 0, errors.New("invalid shift owner")
		}
		if s.EndTime.After(now) {
			continue
		}
		hours, e := CalculateHours(s)
		if e != nil {
			return t, 0, e
		}
		salary, e := CalculateSalary(s)
		if e != nil {
			return t, 0, e
		}
		extras, e := ExtraTotal(s, jobs[s.ID])
		if e != nil {
			return t, 0, e
		}
		t.Count++
		t.Hours += hours
		t.Base += cents(hours * s.HourlyRate)
		t.Extras += cents(extras)
		legacyTotal += salary + extras
	}
	t.Total = cents(legacyTotal)
	t.Bands = t.Total - t.Base - t.Extras
	norm := 0
	if monthly {
		v, e := d.Extra.ReadPay(ctx, id, start.Format("2006-01"))
		if e != nil {
			return t, 0, e
		}
		norm = v.Calendar
		t.Awards = cents(CalculateBonus(t.Hours, float64(norm)/60))
		t.Total += t.Awards
	}
	t.Net = t.Total
	return t, norm, nil
}

func (d DigestService) Text(ctx context.Context, id int64, kind string, end, now time.Time) (string, error) {
	if id <= 0 || (kind != "week" && kind != "month") || !ReportEnd(end, kind).Equal(end) {
		return "", errors.New("invalid period")
	}
	first := reportStart(end, kind)
	prior := reportStart(first, kind)
	monthly := kind == "month"
	current, norm, err := d.period(ctx, id, first, end, now, monthly)
	if err != nil {
		return "", err
	}
	previous, _, err := d.period(ctx, id, prior, first, now, monthly)
	if err != nil {
		return "", err
	}
	worked := current.Hours
	if !monthly {
		month := end.AddDate(0, 0, -1).Format("2006-01")
		v, e := d.Extra.ReadPay(ctx, id, month)
		if e != nil {
			return "", e
		}
		norm = v.Calendar
		if v.Rules.Norm > 0 {
			norm = v.Rules.Norm
		}
		m, _ := time.Parse("2006-01", month)
		shifts, e := d.Shifts.GetShiftsByLocalDates(ctx, id, m, end)
		if e != nil {
			return "", e
		}
		worked = 0
		for _, s := range shifts {
			if s.EndTime.After(now) {
				continue
			}
			h, e := CalculateHours(s)
			if e != nil {
				return "", e
			}
			worked += h
		}
	}
	return digestText(kind, first, end, current, previous, norm, int(math.Round(worked*60))), nil
}

func reportMoney(n int64) string {
	sign := ""
	if n < 0 {
		sign = "−"
		n = -n
	}
	whole := fmt.Sprint(n / 100)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + " " + whole[i:]
	}
	if n%100 != 0 {
		whole += fmt.Sprintf(",%02d", n%100)
	}
	return sign + whole + " ₽"
}

func reportMinutes(m int) string { return fmt.Sprintf("%d ч %02d мин", m/60, m%60) }

func digestText(kind string, start, end time.Time, t, prev PayTotals, norm, worked int) string {
	title, compare := "Итоги недели", "предыдущей неделей"
	if kind == "month" {
		title, compare = "Итоги месяца", "предыдущим месяцем"
	}
	last := end.AddDate(0, 0, -1)
	var b strings.Builder
	fmt.Fprintf(&b, "📊 %s · WorkShift\n%s — %s\n\nНачислено %s\nСмен — %d · %s\n", title, start.Format("02.01.2006"), last.Format("02.01.2006"), reportMoney(t.Total), t.Count, reportMinutes(int(math.Round(t.Hours*60))))
	if t.Count == 0 {
		b.WriteString("Завершённых смен нет.\n")
	}
	fmt.Fprintf(&b, "\nОсновная оплата · %s\nПочасовые надбавки · %s\nДополнительные работы · %s\n", reportMoney(t.Base), reportMoney(t.Bands), reportMoney(t.Extras))
	if kind == "month" {
		fmt.Fprintf(&b, "Переработки · %s\nПремии · %s\nРайонная надбавка · %s\n", reportMoney(t.Overtime), reportMoney(t.Awards), reportMoney(t.Region))
		if t.Withheld > 0 {
			fmt.Fprintf(&b, "Оценка удержаний · %s\nК выплате ≈ %s\n", reportMoney(t.Withheld), reportMoney(t.Net))
		}
	} else {
		b.WriteString("Месячные начисления в сумму недели не входят.\n")
	}
	delta := t.Total - prev.Total
	sign := ""
	if delta > 0 {
		sign = "+"
	}
	fmt.Fprintf(&b, "\nСравнение с %s\nБыло %s · изменение %s%s", compare, reportMoney(prev.Total), sign, reportMoney(delta))
	if prev.Total > 0 {
		b.WriteString(strings.Replace(fmt.Sprintf(" (%+.1f%%)", 100*float64(delta)/float64(prev.Total)), ".", ",", 1))
	}
	fmt.Fprintf(&b, "\n\nНорма за %s на %s\n", last.Format("01.2006"), last.Format("02.01"))
	if norm > 0 {
		fmt.Fprintf(&b, "%s из %s", reportMinutes(worked), reportMinutes(norm))
		if worked < norm {
			b.WriteString(" · осталось " + reportMinutes(norm-worked))
		} else {
			b.WriteString(" · выполнена")
		}
	} else {
		b.WriteString("Норма не задана")
	}
	return b.String()
}
