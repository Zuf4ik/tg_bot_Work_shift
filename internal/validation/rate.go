package validation

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

const (
	MaxHourlyRate      = 10000.0
	MaxRateInputLength = 32
)

// HourlyRate проверяет диапазон почасовой ставки.
func HourlyRate(rate float64) error {
	if math.IsNaN(rate) || math.IsInf(rate, 0) {
		return errors.New("ставка должна быть конечным числом")
	}

	if rate < 0 || rate > MaxHourlyRate {
		return errors.New("ставка должна быть от 0 до 10000")
	}

	return nil
}

// ParseHourlyRate безопасно преобразует пользовательский
// ввод в числовую почасовую ставку.
func ParseHourlyRate(input string) (float64, error) {
	if len(input) > MaxRateInputLength {
		return 0, errors.New("слишком длинное значение ставки")
	}

	input = strings.TrimSpace(input)

	if input == "" {
		return 0, errors.New("ставка не указана")
	}

	rate, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return 0, errors.New("некорректное значение ставки")
	}

	if err := HourlyRate(rate); err != nil {
		return 0, err
	}

	return rate, nil
}
