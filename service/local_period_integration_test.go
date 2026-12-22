package service

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tg_bot/internal/repository"
	"tg_bot/model"
)

func TestLocalPeriodIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL не указан")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)

	// Защита от случайного запуска на рабочей БД.
	var databaseName string

	if err := db.QueryRow(
		ctx,
		"SELECT current_database()",
	).Scan(&databaseName); err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(databaseName, "_test") {
		t.Fatal("тест разрешён только на тестовой базе данных")
	}

	repo := repository.NewShiftRepository(db)
	svc := NewShiftService(repo)

	userID := time.Now().UnixNano()
	otherUserID := userID + 1

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := db.Exec(
			cleanupCtx,
			"DELETE FROM shifts WHERE telegram_id IN ($1, $2)",
			userID,
			otherUserID,
		)
		if err != nil {
			t.Error(err)
		}
	})

	start := time.Date(
		2026, 1, 31, 20, 0, 0, 0, time.UTC,
	)

	createShift := func(
		id int64,
		startTime time.Time,
		zone string,
	) int {
		t.Helper()

		shiftID, err := svc.CreateShift(ctx, model.Shift{
			TelegramID: id,
			StartTime:  startTime,
			EndTime:    startTime.Add(20 * time.Minute),
			HourlyRate: 300,
			Timezone:   zone,
		})
		if err != nil {
			t.Fatal(err)
		}

		return shiftID
	}

	ufaID := createShift(
		userID,
		start,
		"Asia/Yekaterinburg",
	)

	moscowID := createShift(
		userID,
		start.Add(30*time.Minute),
		"Europe/Moscow",
	)

	// Чужая смена не должна попасть в отчёт.
	createShift(
		otherUserID,
		start,
		"Asia/Yekaterinburg",
	)

	january := time.Date(
		2026, 1, 1, 0, 0, 0, 0, time.UTC,
	)
	february := january.AddDate(0, 1, 0)
	march := february.AddDate(0, 1, 0)

	januaryShifts, err := svc.GetShiftsByLocalDates(
		ctx,
		userID,
		january,
		february,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(januaryShifts) != 1 ||
		januaryShifts[0].ID != moscowID {
		t.Fatalf("неверные смены января: %+v", januaryShifts)
	}

	februaryShifts, err := svc.GetShiftsByLocalDates(
		ctx,
		userID,
		february,
		march,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(februaryShifts) != 1 ||
		februaryShifts[0].ID != ufaID {
		t.Fatalf("неверные смены февраля: %+v", februaryShifts)
	}
}
