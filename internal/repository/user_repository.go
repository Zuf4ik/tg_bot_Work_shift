package repository

import (
	"context"
	"errors"
	"tg_bot/internal/timezone"
	"tg_bot/internal/validation"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) SetHourlyRate(
	ctx context.Context,
	telegramID int64,
	hourlyRate float64,
) error {
	if telegramID <= 0 {
		return errors.New("некорректный Telegram ID")
	}

	if err := validation.HourlyRate(hourlyRate); err != nil {
		return err
	}

	query := `
		INSERT INTO users (telegram_id, hourly_rate)
		VALUES ($1, $2)
		ON CONFLICT (telegram_id)
		DO UPDATE SET hourly_rate = EXCLUDED.hourly_rate
	`

	_, err := r.db.Exec(
		ctx,
		query,
		telegramID,
		hourlyRate,
	)

	return err
}

func (r *UserRepository) GetHourlyRate(
	ctx context.Context,
	telegramID int64,
) (float64, error) {
	var rate float64

	query := `
		SELECT COALESCE(hourly_rate, 0)
		FROM users
		WHERE telegram_id = $1
	`

	err := r.db.QueryRow(ctx, query, telegramID).Scan(&rate)

	return rate, err
}

func (r *UserRepository) SetTimezone(
	ctx context.Context,
	telegramID int64,
	tz string,
) error {
	if telegramID <= 0 {
		return errors.New("некорректный Telegram ID")
	}

	if _, err := timezone.Load(tz); err != nil {
		return err
	}

	query := `
		INSERT INTO users (telegram_id, timezone)
		VALUES ($1, $2)
		ON CONFLICT (telegram_id)
		DO UPDATE SET timezone = EXCLUDED.timezone
	`

	_, err := r.db.Exec(ctx, query, telegramID, tz)

	return err
}

func (r *UserRepository) GetTimezone(
	ctx context.Context,
	telegramID int64,
) (string, error) {
	if telegramID <= 0 {
		return "", errors.New("некорректный Telegram ID")
	}

	var tz string

	query := `
		SELECT timezone
		FROM users
		WHERE telegram_id = $1
	`

	err := r.db.QueryRow(
		ctx,
		query,
		telegramID,
	).Scan(&tz)

	if errors.Is(err, pgx.ErrNoRows) {
		return timezone.Default, nil
	}

	if err != nil {
		return "", err
	}

	if _, err := timezone.Load(tz); err != nil {
		return "", err
	}

	return tz, nil
}
