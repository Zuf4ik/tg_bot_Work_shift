package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tg_bot/model"
)

func TestShiftUserIsolation(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL не указан")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("некорректная конфигурация тестовой БД")
	}

	const testDB = "shift_tracker_integration_test"

	// Защита от случайного запуска на рабочей БД.
	if cfg.ConnConfig.Database != testDB {
		t.Fatal("разрешена только отдельная тестовая БД")
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	var databaseName string

	err = pool.QueryRow(
		ctx,
		"SELECT current_database()",
	).Scan(&databaseName)

	if err != nil {
		t.Fatal(err)
	}

	if databaseName != testDB {
		t.Fatal("подключение к неправильной БД")
	}

	repo := NewShiftRepository(pool)

	const userA int64 = 100001
	const userB int64 = 100002

	_, err = pool.Exec(ctx, `
		INSERT INTO users (telegram_id, hourly_rate)
		VALUES ($1, 250), ($2, 350)
	`, userA, userB)

	if err != nil {
		t.Fatal(err)
	}

	// Удаляем только созданные тестовые данные.
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(cleanupCtx, `
			DELETE FROM shifts
			WHERE telegram_id IN ($1, $2)
		`, userA, userB)

		if err != nil {
			t.Error(err)
		}

		_, err = pool.Exec(cleanupCtx, `
			DELETE FROM users
			WHERE telegram_id IN ($1, $2)
		`, userA, userB)

		if err != nil {
			t.Error(err)
		}
	})

	location := time.FixedZone("Ufa", 5*60*60)

	start := time.Date(
		2026, 12, 10, 9, 0, 0, 0,
		location,
	)

	end := start.Add(8 * time.Hour)

	shiftA := model.Shift{
		TelegramID: userA,
		StartTime:  start,
		EndTime:    end,
		HourlyRate: 250,
	}

	shiftB := model.Shift{
		TelegramID: userB,
		StartTime:  start,
		EndTime:    end,
		HourlyRate: 350,
	}

	idA, err := repo.CreateShift(ctx, shiftA)
	if err != nil {
		t.Fatal(err)
	}

	idB, err := repo.CreateShift(ctx, shiftB)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("ReadOwnShift", func(t *testing.T) {
		shift, err := repo.GetShiftByID(ctx, idA, userA)
		if err != nil {
			t.Fatal(err)
		}

		if shift.TelegramID != userA {
			t.Fatal("неверный владелец смены")
		}
	})

	t.Run("ReadForeignShift", func(t *testing.T) {
		_, err := repo.GetShiftByID(ctx, idB, userA)

		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("чужая смена должна быть недоступна: %v", err)
		}
	})

	t.Run("UpdateForeignShift", func(t *testing.T) {
		modified := shiftA
		modified.HourlyRate = 999

		err := repo.UpdateShift(
			ctx, idB, userA, modified,
		)

		if err == nil {
			t.Fatal("удалось изменить чужую смену")
		}

		actual, err := repo.GetShiftByID(ctx, idB, userB)
		if err != nil {
			t.Fatal(err)
		}

		if actual.HourlyRate != 350 {
			t.Fatal("ставка чужой смены изменилась")
		}
	})

	t.Run("DeleteForeignShift", func(t *testing.T) {
		err := repo.DeleteShift(ctx, idB, userA)
		if err == nil {
			t.Fatal("удалось удалить чужую смену")
		}

		_, err = repo.GetShiftByID(ctx, idB, userB)
		if err != nil {
			t.Fatal("смена второго пользователя недоступна:", err)
		}
	})

	t.Run("ListIsolation", func(t *testing.T) {
		for _, user := range []int64{userA, userB} {
			shifts, err := repo.GetShiftsByPeriod(
				ctx,
				user,
				start.Add(-time.Hour),
				end.Add(time.Hour),
			)

			if err != nil {
				t.Fatal(err)
			}

			if len(shifts) != 1 {
				t.Fatalf("ожидалась одна смена, получено %d", len(shifts))
			}

			if shifts[0].TelegramID != user {
				t.Fatal("получена смена другого пользователя")
			}
		}
	})

	t.Run("PaginationIsolation", func(t *testing.T) {
		shifts, err := repo.GetShiftsPaginated(
			ctx, userA, 10, 0,
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(shifts) != 1 || shifts[0].ID != idA {
			t.Fatal("нарушена изоляция истории смен")
		}
	})

	t.Run("ExtrasIsolation", func(t *testing.T) {
		extraRepo := NewExtraRepository(pool)

		check := func(userID int64, shiftID int, want ...ExtraType) {
			t.Helper()

			got, err := extraRepo.GetExtras(ctx, userID, shiftID)
			if err != nil {
				t.Fatal(err)
			}

			if len(got) != len(want) {
				t.Fatalf("got %v, want %v", got, want)
			}

			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("got %v, want %v", got, want)
				}
			}
		}

		// Добавляем работы к собственным сменам.
		if err := extraRepo.AddExtra(
			ctx, userA, idA, ExtraUnloading,
		); err != nil {
			t.Fatal(err)
		}

		if err := extraRepo.AddExtra(
			ctx, userB, idB, ExtraDelivery,
		); err != nil {
			t.Fatal(err)
		}

		check(userA, idA, ExtraUnloading)
		check(userB, idB, ExtraDelivery)

		// Чужие дополнительные работы недоступны.
		check(userA, idB)
		check(userB, idA)

		// Запрещаем добавление работы к чужой смене.
		if err := extraRepo.AddExtra(
			ctx, userA, idB, ExtraTrash,
		); err == nil {
			t.Fatal("удалось добавить работу к чужой смене")
		}

		// Запрещаем удаление чужой работы.
		if err := extraRepo.DeleteExtra(
			ctx, userA, idB, ExtraDelivery,
		); err == nil {
			t.Fatal("удалось удалить чужую работу")
		}

		// Запрещаем повторное начисление доплаты.
		if err := extraRepo.AddExtra(
			ctx, userA, idA, ExtraUnloading,
		); err == nil {
			t.Fatal("удалось добавить повторную работу")
		}

		// Запрещаем неизвестные типы работ.
		if err := extraRepo.AddExtra(
			ctx, userA, idA, ExtraType("invalid"),
		); err == nil {
			t.Fatal("принят неизвестный тип работы")
		}

		// Проверяем сохранность данных.
		check(userA, idA, ExtraUnloading)
		check(userB, idB, ExtraDelivery)

		// Собственную работу удалять разрешено.
		if err := extraRepo.DeleteExtra(
			ctx, userA, idA, ExtraUnloading,
		); err != nil {
			t.Fatal(err)
		}

		check(userA, idA)
		check(userB, idB, ExtraDelivery)
	})

	t.Run("OverlapIsolation", func(t *testing.T) {
		exists, err := repo.HasOverlappingShift(
			ctx, userA, start, end, idA,
		)

		if err != nil {
			t.Fatal(err)
		}

		if exists {
			t.Fatal("чужая смена влияет на проверку пересечений")
		}
	})
}
