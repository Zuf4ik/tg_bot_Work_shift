package service

import (
	"context"
	"errors"
	"time"

	"tg_bot/internal/repository"
	"tg_bot/model"
)

func CalculateHours(shift model.Shift) (float64, error) {
	if err := ValidateShiftTime(shift); err != nil {
		return 0, err
	}

	duration := shift.EndTime.Sub(shift.StartTime) - shift.Break

	return duration.Hours(), nil
}

func CalculateSalary(shift model.Shift) (float64, error) {
	if shift.PayBands != "" {
		local, err := shift.InStoredTimezone()
		if err != nil {
			return 0, err
		}
		if err := ValidateShift(local); err != nil {
			return 0, err
		}
		pay, err := bandPay(local)
		if err != nil {
			return 0, err
		}
		return pay + holidayPremium(local), nil
	}

	localized, err := shift.InStoredTimezone()
	if err != nil {
		return 0, err
	}

	shift = localized
	if err := ValidateShift(shift); err != nil {
		return 0, err
	}

	var salary float64

	current := shift.StartTime

	for current.Before(shift.EndTime) {
		year, month, day := current.Date()
		location := current.Location()

		var next time.Time
		var coefficient float64

		switch {
		case current.Hour() < 7:
			// Ночные часы: до 07:00.
			coefficient = 1.3

			next = time.Date(
				year, month, day,
				7, 0, 0, 0, location,
			)

		case current.Hour() < 22:
			// Дневные часы: до 22:00.
			coefficient = 1.0

			next = time.Date(
				year, month, day,
				22, 0, 0, 0, location,
			)

		default:
			// Вечерние часы: до полуночи.
			coefficient = 1.2

			next = time.Date(
				year, month, day+1,
				0, 0, 0, 0, location,
			)
		}

		// Не выходим за пределы смены.
		if next.After(shift.EndTime) {
			next = shift.EndTime
		}

		// Защита от некорректного временного интервала.
		if !next.After(current) {
			return 0, errors.New(
				"некорректный интервал расчёта зарплаты",
			)
		}

		hours := next.Sub(current).Hours()

		salary += hours * shift.HourlyRate * coefficient

		current = next
	}

	// Вычитаем перерыв по базовой ставке.
	salary -= shift.Break.Hours() * shift.HourlyRate

	if salary < 0 {
		return 0, errors.New(
			"расчёт зарплаты дал отрицательный результат",
		)
	}

	return salary + holidayPremium(shift), nil
}

type ShiftService struct {
	repo *repository.ShiftRepository
}

func NewShiftService(repo *repository.ShiftRepository) *ShiftService {
	return &ShiftService{
		repo: repo,
	}
}

// validateNoOverlap запрещает пересечение смен одного пользователя.
// Смены, которые соприкасаются границами (например, 07:00–16:00 и 16:00–20:00), допустимы.
func (s *ShiftService) validateNoOverlap(
	ctx context.Context,
	shift model.Shift,
	excludeID int,
) error {
	exists, err := s.repo.HasOverlappingShift(
		ctx,
		shift.TelegramID,
		shift.StartTime,
		shift.EndTime,
		excludeID,
	)

	if err != nil {
		return err
	}

	if exists {
		return errors.New(
			"эта смена пересекается с уже сохранённой сменой",
		)
	}

	return nil
}

func (s *ShiftService) CreateShift(
	ctx context.Context,
	shift model.Shift,
) (int, error) {
	return s.CreateShiftWithExtras(ctx, shift, nil)
}

func (s *ShiftService) CreateShiftWithExtras(ctx context.Context, shift model.Shift, extraIDs []int64) (int, error) {
	if shift.TelegramID <= 0 {
		return 0, errors.New("некорректный Telegram ID")
	}

	if err := ValidateShift(shift); err != nil {
		return 0, err
	}

	if err := s.validateNoOverlap(ctx, shift, 0); err != nil {
		return 0, err
	}

	return s.repo.CreateShiftWithExtras(ctx, shift, extraIDs)
}

func (s *ShiftService) GetShiftsByPeriod(
	ctx context.Context,
	telegramID int64,
	start time.Time,
	end time.Time,
) ([]model.Shift, error) {
	return s.repo.GetShiftsByPeriod(
		ctx,
		telegramID,
		start,
		end,
	)
}

func (s *ShiftService) GetShiftByID(
	ctx context.Context,
	id int,
	telegramID int64,
) (*model.Shift, error) {
	return s.repo.GetShiftByID(ctx, id, telegramID)
}

func (s *ShiftService) UpdateShift(
	ctx context.Context,
	id int,
	telegramID int64,
	shift model.Shift,
) error {
	if id <= 0 || telegramID <= 0 {
		return errors.New("некорректный ID")
	}

	if shift.TelegramID != telegramID {
		return errors.New("некорректный владелец смены")
	}

	if err := ValidateShift(shift); err != nil {
		return err
	}

	if err := s.validateNoOverlap(ctx, shift, id); err != nil {
		return err
	}

	return s.repo.UpdateShift(ctx, id, telegramID, shift)
}

func (s *ShiftService) DeleteShift(
	ctx context.Context,
	id int,
	telegramID int64,
) error {
	return s.repo.DeleteShift(ctx, id, telegramID)
}

func (s *ShiftService) GetShiftsPaginated(
	ctx context.Context,
	telegramID int64,
	limit int,
	offset int,
) ([]model.Shift, error) {
	return s.repo.GetShiftsPaginated(
		ctx,
		telegramID,
		limit,
		offset,
	)
}
