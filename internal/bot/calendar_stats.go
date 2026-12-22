package bot

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tg_bot/internal/repository"
	"tg_bot/model"
	"tg_bot/service"

	"github.com/jackc/pgx/v5"
)

func calculateCalendarPlannedHours(
	shifts []model.Shift,
	month time.Time,
	now time.Time,
) (float64, error) {
	var plannedHours float64

	for _, shift := range shifts {
		loc := calendarShiftLocation(shift, month.Location())
		start := shift.StartTime.In(loc)

		// Учитываем только смены выбранного месяца.
		if !shiftInMonth(start, month) {
			continue
		}

		// Завершённые смены уже входят в WorkedHours.
		if !shift.EndTime.After(now) {
			continue
		}

		hours, err := service.CalculateHours(shift)
		if err != nil {
			return 0, err
		}

		plannedHours += hours
	}

	return plannedHours, nil
}

func (b *Bot) calculateCalendarMonthStats(
	ctx context.Context,
	telegramID int64,
	month time.Time,
	shifts []model.Shift,
) (CalendarMonthStats, error) {
	if pay, err := service.MonthlyPay(ctx, b.extraRepo, telegramID, month.Format("2006-01"), shifts, time.Now(), nil); err != nil {
		return CalendarMonthStats{}, err
	} else if pay != nil {
		norm := float64(pay.Norm) / 60
		return CalendarMonthStats{WorkedHours: pay.Actual.Hours, PlannedHours: pay.Forecast.Hours - pay.Actual.Hours,
			Salary: float64(pay.Actual.Total) / 100, Bonus: float64(pay.Actual.Awards) / 100,
			HasNorm: norm > 0, NormHours: norm, Remaining: max(0, norm-pay.Actual.Hours)}, nil
	}

	// 1. Отработанные часы и заработанная зарплата.
	workedHours, salary, err := b.getCalendarMonthTotalsFromShifts(
		ctx,
		telegramID,
		month,
		shifts,
	)
	if err != nil {
		return CalendarMonthStats{}, err
	}

	// 2. Запланированные часы.
	plannedHours, err := calculateCalendarPlannedHours(
		shifts,
		month,
		time.Now(),
	)
	if err != nil {
		return CalendarMonthStats{}, err
	}

	stats := CalendarMonthStats{
		WorkedHours:  workedHours,
		PlannedHours: plannedHours,
		Salary:       salary,
	}

	// 3. Месячная норма и премия.
	bonusResult, err := b.salaryService.CalculateMonthlyBonus(
		ctx,
		month.Year(),
		int(month.Month()),
		workedHours,
	)

	// Если норма ещё не внесена в БД,
	// календарь всё равно должен работать.
	if errors.Is(err, pgx.ErrNoRows) {
		return stats, nil
	}

	if err != nil {
		return CalendarMonthStats{}, err
	}

	stats.NormHours = bonusResult.NormHours
	stats.Remaining = bonusResult.Remaining
	stats.Bonus = bonusResult.Bonus
	stats.HasNorm = true

	return stats, nil
}

func (b *Bot) getCalendarMonthTotalsFromShifts(
	ctx context.Context,
	telegramID int64,
	month time.Time,
	shifts []model.Shift,
) (float64, float64, error) {
	rows, err := b.extraRepo.ExtrasForShifts(ctx, telegramID, shifts)
	if err != nil {
		return 0, 0, err
	}
	now := time.Now()
	var totalHours, totalSalary float64
	for _, shift := range shifts {
		if !shouldCountCalendarShift(shift, month, now) {
			continue
		}
		hours, err := service.CalculateHours(shift)
		if err != nil {
			return 0, 0, err
		}
		pay, err := service.CalculateSalary(shift)
		if err != nil {
			return 0, 0, err
		}
		extra, err := service.ExtraTotal(shift, rows[shift.ID])
		if err != nil {
			return 0, 0, err
		}
		totalHours += hours
		totalSalary += pay + extra
	}
	return totalHours, totalSalary, nil
}

func calendarMonthSummary(
	month time.Time,
	stats CalendarMonthStats,
) string {
	summary := fmt.Sprintf(
		"🗓 Календарь смен — %s\n\n"+
			"✅ Отработано: %.2f ч.\n"+
			"📅 Запланировано: %.2f ч.\n",
		month.Format("01.2006"),
		stats.WorkedHours,
		stats.PlannedHours,
	)

	if stats.HasNorm {
		progress := stats.WorkedHours / stats.NormHours * 100

		summary += fmt.Sprintf(
			"🎯 Норма месяца: %.2f ч.\n"+
				"⌛ Осталось до нормы: %.2f ч.\n"+
				"📊 Выполнено: %.1f%%\n"+
				"🏆 Премия: %.2f ₽\n",
			stats.NormHours,
			stats.Remaining,
			progress,
			stats.Bonus,
		)
	} else {
		summary += "🎯 Норма месяца: не указана\n"
		if stats.Bonus > 0 {
			summary += fmt.Sprintf("🏆 Премия: %.2f ₽\n", stats.Bonus)
		}
	}

	summary += fmt.Sprintf(
		"\n💰 Заработано: %.2f ₽\n\n"+
			"Выбери нужную дату:",
		stats.Salary,
	)

	return summary
}

func shouldCountCalendarShift(
	shift model.Shift,
	month time.Time,
	now time.Time,
) bool {
	loc := calendarShiftLocation(shift, month.Location())
	start := shift.StartTime.In(loc)

	if start.Year() != month.Year() ||
		start.Month() != month.Month() {
		return false
	}

	if shift.EndTime.After(now) {
		return false
	}

	return true
}

func calculateCalendarShiftTotals(
	shift model.Shift,
	extras []repository.ExtraType,
) (float64, float64, error) {

	hours, err := service.CalculateHours(shift)
	if err != nil {
		return 0, 0, err
	}

	salary, err := service.CalculateSalary(shift)
	if err != nil {
		return 0, 0, err
	}

	extraSalary, err := service.CalculateExtraSalary(
		shift,
		extras,
	)
	if err != nil {
		return 0, 0, err
	}

	return hours, salary + extraSalary, nil
}

func calendarBusyDaysFromShifts(
	shifts []model.Shift,
	month time.Time,
) map[int]bool {
	busyDays := make(map[int]bool)

	for _, shift := range shifts {
		loc := calendarShiftLocation(shift, month.Location())
		start := shift.StartTime.In(loc)

		if shiftInMonth(start, month) {
			busyDays[start.Day()] = true
		}
	}

	return busyDays
}

func sumCalendarMonthTotals(
	shifts []model.Shift,
	month time.Time,
	now time.Time,
	getExtras func(int) ([]repository.ExtraType, error),
) (float64, float64, error) {
	var totalHours float64
	var totalSalary float64

	for _, shift := range shifts {
		if !shouldCountCalendarShift(shift, month, now) {
			continue
		}

		extras, err := getExtras(shift.ID)
		if err != nil {
			return 0, 0, err
		}

		hours, salary, err := calculateCalendarShiftTotals(
			shift,
			extras,
		)
		if err != nil {
			return 0, 0, err
		}

		totalHours += hours
		totalSalary += salary
	}

	return totalHours, totalSalary, nil
}
