package database

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tg_bot/config"
)

func Connect() (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig("")
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка конфигурации PostgreSQL: %w",
			err,
		)
	}

	port, err := strconv.ParseUint(
		config.GetDBPort(),
		10,
		16,
	)
	if err != nil || port == 0 {
		return nil, fmt.Errorf(
			"некорректный порт PostgreSQL",
		)
	}

	// Параметры подключения.
	poolConfig.ConnConfig.Host = config.GetDBHost()
	poolConfig.ConnConfig.Port = uint16(port)
	poolConfig.ConnConfig.User = config.GetDBUser()
	poolConfig.ConnConfig.Password = config.GetDBPassword()
	poolConfig.ConnConfig.Database = config.GetDBName()

	// Ограничение времени подключения.
	poolConfig.ConnConfig.ConnectTimeout = 5 * time.Second

	// Настройки пула подключений.
	poolConfig.MaxConns = 10
	poolConfig.MinConns = 1

	poolConfig.MaxConnLifetime = 30 * time.Minute
	poolConfig.MaxConnLifetimeJitter = 5 * time.Minute
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.HealthCheckPeriod = time.Minute

	// Ограничение времени инициализации.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(
		ctx,
		poolConfig,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка создания пула PostgreSQL: %w",
			err,
		)
	}

	// Проверяем доступность базы данных.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()

		return nil, fmt.Errorf(
			"ошибка подключения к PostgreSQL: %w",
			err,
		)
	}

	return pool, nil
}
