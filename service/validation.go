package service

import (
	"errors"
	"tg_bot/internal/validation"
	"tg_bot/model"
	"time"
)

const (
	MinShiftDuration = time.Minute
	MaxShiftDuration = 24 * time.Hour
	MaxBreakDuration = 6 * time.Hour
	MaxHourlyRate    = validation.MaxHourlyRate

	MinShiftYear = 2020
	MaxShiftYear = 2036
)

// ValidateHourlyRate проверяет допустимость почасовой ставки.
func ValidateHourlyRate(rate float64) error {
	return validation.HourlyRate(rate)
}

// ValidateShiftTime проверяет даты, продолжительность
// смены и длительность перерыва.
func ValidateShiftTime(shift model.Shift) error {
	if shift.StartTime.IsZero() || shift.EndTime.IsZero() {
		return errors.New("не указано время смены")
	}

	if shift.StartTime.Year() < MinShiftYear ||
		shift.StartTime.Year() > MaxShiftYear ||
		shift.EndTime.Year() < MinShiftYear ||
		shift.EndTime.Year() > MaxShiftYear {
		return errors.New("дата смены вне допустимого диапазона")
	}

	if !shift.EndTime.After(shift.StartTime) {
		return errors.New("время окончания должно быть позже начала")
	}

	duration := shift.EndTime.Sub(shift.StartTime)

	if duration < MinShiftDuration {
		return errors.New("смена не может быть короче одной минуты")
	}

	if duration > MaxShiftDuration {
		return errors.New("смена не может превышать 24 часа")
	}

	if shift.Break < 0 {
		return errors.New("перерыв не может быть отрицательным")
	}

	if shift.Break > MaxBreakDuration {
		return errors.New("перерыв не может превышать 6 часов")
	}

	if shift.Break >= duration {
		return errors.New("перерыв должен быть короче смены")
	}

	return nil
}

// ValidateShift выполняет общую валидацию смены.
func ValidateShift(shift model.Shift) error {
	if err := ValidateShiftTime(shift); err != nil {
		return err
	}

	return ValidateHourlyRate(shift.HourlyRate)
}
