package service

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"time"

	"tg_bot/model"
)

// ExtraKopecks округляет каждое начисление один раз до ближайшей копейки.
// При равном расстоянии округляем вверх.
func ExtraKopecks(s model.Shift, x model.ExtraTerms) (int64, error) {
	if err := x.Validate(); err != nil {
		return 0, err
	}
	if _, err := CalculateHours(s); err != nil {
		return 0, err
	}
	if math.IsNaN(s.HourlyRate) || math.IsInf(s.HourlyRate, 0) || s.HourlyRate < 0 || s.HourlyRate > 10000 {
		return 0, errors.New("неверная ставка смены")
	}
	rate, ok := new(big.Rat).SetString(strconv.FormatFloat(s.HourlyRate, 'f', -1, 64))
	if !ok {
		return 0, errors.New("неверная ставка смены")
	}
	rate.Mul(rate, big.NewRat(100, 1))
	switch x.Kind {
	case "fixed_amount":
		return x.Amount, nil
	case "unit_price":
		return (x.Amount*x.Quantity + 500) / 1000, nil
	case "paid_minutes":
		if x.Rate > 0 {
			rate.SetInt64(x.Rate)
		}
		rate.Mul(rate, big.NewRat(x.Minutes, 60))
	case "base_percent":
		paid := s.EndTime.Sub(s.StartTime) - s.Break
		rate.Mul(rate, big.NewRat(int64(paid), int64(time.Hour)))
		rate.Mul(rate, big.NewRat(x.Percent, 10000))
	default:
		return 0, errors.New("неизвестный тип работы")
	}
	rate.Add(rate, big.NewRat(1, 2))
	return new(big.Int).Quo(rate.Num(), rate.Denom()).Int64(), nil
}

func ExtraTotal(s model.Shift, entries []model.ExtraEntry) (float64, error) {
	var total int64
	for _, e := range entries {
		amount, err := ExtraKopecks(s, e.ExtraTerms)
		if err != nil {
			return 0, err
		}
		if amount > math.MaxInt64-total {
			return 0, errors.New("слишком большая сумма доплат")
		}
		total += amount
	}
	return float64(total) / 100, nil
}
