package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tg_bot/internal/repository"
	"tg_bot/service"
)

func TestMiniAppHTTPIsolation(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL не указан")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("некорректная конфигурация тестовой БД")
	}

	const testDB = "shift_tracker_integration_test"

	if cfg.ConnConfig.Database != testDB {
		t.Fatal("разрешена только тестовая БД")
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	var databaseName string

	if err := pool.QueryRow(
		ctx, "SELECT current_database()",
	).Scan(&databaseName); err != nil {
		t.Fatal(err)
	}

	if databaseName != testDB {
		t.Fatal("подключение к неправильной БД")
	}

	const (
		userA int64 = 100011
		userB int64 = 100012
		token       = "123456:integration-test-token"
	)

	_, err = pool.Exec(ctx, `
		INSERT INTO users (telegram_id, hourly_rate)
		VALUES ($1, 250), ($2, 350)
	`, userA, userB)

	if err != nil {
		t.Fatal(err)
	}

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

	shiftRepo := repository.NewShiftRepository(pool)
	userRepo := repository.NewUserRepository(pool)

	mux := http.NewServeMux()

	err = registerMiniAppRoutes(
		mux,
		token,
		miniAppAPI{
			shifts:   service.NewShiftService(shiftRepo),
			users:    userRepo,
			extras:   repository.NewExtraRepository(pool),
			calendar: repository.NewCalendarRepository(pool),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	signUser := func(id int64) string {
		return signForMiniAppTest(token, url.Values{
			"auth_date": {fmt.Sprint(time.Now().Unix())},
			"user": {
				fmt.Sprintf(
					`{"id":%d,"first_name":"Test"}`,
					id,
				),
			},
		})
	}

	authA := signUser(userA)
	authB := signUser(userB)

	request := func(
		t *testing.T,
		method string,
		path string,
		auth string,
		body string,
		expected int,
	) *httptest.ResponseRecorder {
		t.Helper()

		req := httptest.NewRequest(
			method, path, strings.NewReader(body),
		).WithContext(ctx)

		req.Header.Set("Content-Type", "application/json")

		if auth != "" {
			req.Header.Set("X-Telegram-Init-Data", auth)
		}

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != expected {
			t.Fatalf(
				"%s %s: ожидался %d, получен %d: %s",
				method,
				path,
				expected,
				rec.Code,
				rec.Body.String(),
			)
		}

		return rec
	}

	const shiftsPath = "/api/miniapp/shifts"
	const month = "2025-12"

	const shiftBody = `{
		"start_time":"2025-12-10T09:00:00",
		"end_time":"2025-12-10T17:00:00",
		"break_minutes":0
	}`

	type shiftResponse struct {
		ID int `json:"id"`
	}

	createShift := func(auth string) int {
		rec := request(
			t, http.MethodPost,
			shiftsPath, auth, shiftBody,
			http.StatusCreated,
		)

		var shift shiftResponse

		if err := json.Unmarshal(
			rec.Body.Bytes(), &shift,
		); err != nil {
			t.Fatal(err)
		}

		if shift.ID <= 0 {
			t.Fatal("API вернул некорректный ID смены")
		}

		return shift.ID
	}

	idA := createShift(authA)
	idB := createShift(authB)

	if idA == idB {
		t.Fatal("ID смен должны различаться")
	}

	foreignShift := fmt.Sprintf(
		"%s/%d?telegram_id=%d",
		shiftsPath, idB, userB,
	)

	t.Run("OwnShiftList", func(t *testing.T) {
		for _, user := range []struct {
			auth string
			id   int
		}{
			{authA, idA},
			{authB, idB},
		} {
			rec := request(
				t, http.MethodGet,
				shiftsPath+"?month="+month,
				user.auth, "",
				http.StatusOK,
			)

			var shifts []shiftResponse

			if err := json.Unmarshal(
				rec.Body.Bytes(), &shifts,
			); err != nil {
				t.Fatal(err)
			}

			if len(shifts) != 1 || shifts[0].ID != user.id {
				t.Fatal("нарушена изоляция списка смен")
			}
		}
	})

	t.Run("ForgedTelegramID", func(t *testing.T) {
		path := fmt.Sprintf(
			"%s?month=%s&telegram_id=%d",
			shiftsPath, month, userB,
		)

		rec := request(
			t, http.MethodGet,
			path, authA, "",
			http.StatusOK,
		)

		var shifts []shiftResponse

		if err := json.Unmarshal(
			rec.Body.Bytes(), &shifts,
		); err != nil {
			t.Fatal(err)
		}

		if len(shifts) != 1 || shifts[0].ID != idA {
			t.Fatal("удалось подменить Telegram ID")
		}
	})

	t.Run("UpdateForeignShift", func(t *testing.T) {
		request(
			t, http.MethodPut,
			foreignShift, authA,
			`{
				"start_time":"2025-12-10T10:00:00",
				"end_time":"2025-12-10T12:00:00",
				"break_minutes":0
			}`,
			http.StatusNotFound,
		)

		shift, err := shiftRepo.GetShiftByID(
			ctx, idB, userB,
		)

		if err != nil {
			t.Fatal(err)
		}

		if shift.EndTime.Sub(shift.StartTime) != 8*time.Hour ||
			shift.HourlyRate != 350 {
			t.Fatal("чужая смена была изменена")
		}
	})

	t.Run("DeleteForeignShift", func(t *testing.T) {
		request(
			t, http.MethodDelete,
			foreignShift, authA, "",
			http.StatusNotFound,
		)

		if _, err := shiftRepo.GetShiftByID(
			ctx, idB, userB,
		); err != nil {
			t.Fatal("чужая смена была удалена:", err)
		}
	})

	t.Run("SummaryIsolation", func(t *testing.T) {
		for _, user := range []struct {
			auth   string
			salary float64
			target int64
		}{
			{authA, 2000, userB},
			{authB, 2800, userA},
		} {
			path := fmt.Sprintf(
				"/api/miniapp/summary?month=%s&telegram_id=%d",
				month, user.target,
			)

			rec := request(
				t, http.MethodGet,
				path, user.auth, "",
				http.StatusOK,
			)

			var summary miniAppSummary

			if err := json.Unmarshal(
				rec.Body.Bytes(), &summary,
			); err != nil {
				t.Fatal(err)
			}

			if summary.Salary != user.salary ||
				summary.WorkedHours != 8 {
				t.Fatalf(
					"неверная статистика: %+v",
					summary,
				)
			}
		}
	})

	t.Run("SummaryWithExtrasIsolation", func(t *testing.T) {
		extraRepo := repository.NewExtraRepository(pool)

		if err := extraRepo.AddExtra(
			ctx, userA, idA, repository.ExtraUnloading,
		); err != nil {
			t.Fatal(err)
		}

		if err := extraRepo.AddExtra(
			ctx, userB, idB, repository.ExtraDelivery,
		); err != nil {
			t.Fatal(err)
		}

		for _, user := range []struct {
			auth   string
			salary float64
			target int64
		}{
			{authA, 2500, userB},
			{authB, 4200, userA},
		} {
			path := fmt.Sprintf(
				"/api/miniapp/summary?month=%s&telegram_id=%d",
				month, user.target,
			)

			rec := request(
				t, http.MethodGet,
				path, user.auth, "",
				http.StatusOK,
			)

			var summary miniAppSummary

			if err := json.Unmarshal(
				rec.Body.Bytes(), &summary,
			); err != nil {
				t.Fatal(err)
			}

			if summary.Salary != user.salary {
				t.Fatalf(
					"ожидалась зарплата %.2f, получена %.2f",
					user.salary,
					summary.Salary,
				)
			}

			if summary.WorkedHours != 8 {
				t.Fatal("дополнительные работы изменили часы")
			}
		}
	})

	t.Run("HourlyRateIsolation", func(t *testing.T) {
		path := fmt.Sprintf(
			"/api/miniapp/settings/rate?telegram_id=%d",
			userB,
		)

		request(
			t, http.MethodPut,
			path, authA,
			`{"hourly_rate":500}`,
			http.StatusOK,
		)

		rateA, err := userRepo.GetHourlyRate(ctx, userA)
		if err != nil {
			t.Fatal(err)
		}

		rateB, err := userRepo.GetHourlyRate(ctx, userB)
		if err != nil {
			t.Fatal(err)
		}

		if rateA != 500 || rateB != 350 {
			t.Fatal("нарушена изоляция часовых ставок")
		}
	})

	t.Run("ForgedRateBody", func(t *testing.T) {
		body := fmt.Sprintf(
			`{"telegram_id":%d,"hourly_rate":999}`,
			userB,
		)

		request(
			t, http.MethodPut,
			"/api/miniapp/settings/rate",
			authA, body,
			http.StatusBadRequest,
		)

		rateA, err := userRepo.GetHourlyRate(ctx, userA)
		if err != nil {
			t.Fatal(err)
		}

		rateB, err := userRepo.GetHourlyRate(ctx, userB)
		if err != nil {
			t.Fatal(err)
		}

		if rateA != 500 || rateB != 350 {
			t.Fatal("недопустимый запрос изменил ставки")
		}
	})

	t.Run("TimezoneIsolationAndHistory", func(t *testing.T) {
		const settingsPath = "/api/miniapp/settings/timezone"

		request(
			t, http.MethodGet,
			settingsPath, "", "",
			http.StatusUnauthorized,
		)

		// Пользователь A пытается передать ID пользователя B.
		request(
			t, http.MethodPut,
			fmt.Sprintf("%s?telegram_id=%d", settingsPath, userB),
			authA,
			`{"timezone":"Europe/Moscow"}`,
			http.StatusOK,
		)

		for _, user := range []struct {
			auth string
			want string
		}{
			{authA, "Europe/Moscow"},
			{authB, "Asia/Yekaterinburg"},
		} {
			rec := request(
				t, http.MethodGet,
				settingsPath, user.auth, "",
				http.StatusOK,
			)

			var response timezoneRequest

			if err := json.Unmarshal(
				rec.Body.Bytes(), &response,
			); err != nil {
				t.Fatal(err)
			}

			if response.Timezone != user.want {
				t.Fatal("нарушена изоляция часовых поясов")
			}
		}

		// Некорректный часовой пояс отклоняется.
		request(
			t, http.MethodPut,
			settingsPath, authA,
			`{"timezone":"Mars/Olympus"}`,
			http.StatusBadRequest,
		)

		// Создаём смену в новом часовом поясе.
		rec := request(
			t, http.MethodPost,
			shiftsPath, authA,
			`{
			"start_time":"2025-12-11T09:00:00",
			"end_time":"2025-12-11T17:00:00",
			"break_minutes":0
		}`,
			http.StatusCreated,
		)

		var created miniAppShift

		if err := json.Unmarshal(
			rec.Body.Bytes(), &created,
		); err != nil {
			t.Fatal(err)
		}

		if created.ID <= 0 ||
			created.Timezone != "Europe/Moscow" ||
			created.StartTime != "2025-12-11T09:00:00+03:00" {
			t.Fatalf("неверная смена: %+v", created)
		}

		// Повторно меняем часовой пояс пользователя.
		request(
			t, http.MethodPut,
			settingsPath, authA,
			`{"timezone":"Europe/Kaliningrad"}`,
			http.StatusOK,
		)

		// Редактируем смену, сохраняя первоначальный пояс.
		request(
			t, http.MethodPut,
			fmt.Sprintf("%s/%d", shiftsPath, created.ID),
			authA,
			`{
			"start_time":"2025-12-11T10:00:00",
			"end_time":"2025-12-11T18:00:00",
			"break_minutes":0
		}`,
			http.StatusOK,
		)

		stored, err := shiftRepo.GetShiftByID(
			ctx, created.ID, userA,
		)
		if err != nil {
			t.Fatal(err)
		}

		if stored.Timezone != "Europe/Moscow" ||
			stored.StartTime.UTC().Format("15:04") != "07:00" {
			t.Fatal("часовой пояс смены изменился")
		}

		// Проверяем первоначальную смену пользователя.
		oldShift, err := shiftRepo.GetShiftByID(
			ctx, idA, userA,
		)
		if err != nil {
			t.Fatal(err)
		}

		if oldShift.Timezone != "Asia/Yekaterinburg" ||
			oldShift.StartTime.Format("15:04") != "09:00" {
			t.Fatal("старая смена была изменена")
		}
	})

	t.Run("MissingAuthorization", func(t *testing.T) {
		request(
			t, http.MethodGet,
			shiftsPath+"?month="+month,
			"", "",
			http.StatusUnauthorized,
		)
	})

	t.Run("TamperedAuthorization", func(t *testing.T) {
		values, err := url.ParseQuery(authA)
		if err != nil {
			t.Fatal(err)
		}

		values.Set(
			"user",
			fmt.Sprintf(`{"id":%d}`, userB),
		)

		request(
			t, http.MethodGet,
			shiftsPath+"?month="+month,
			values.Encode(), "",
			http.StatusUnauthorized,
		)
	})
}
