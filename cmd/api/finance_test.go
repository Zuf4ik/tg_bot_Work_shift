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

func TestFinanceHTTP(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL не указан")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || cfg.ConnConfig.Database != "shift_tracker_integration_test" {
		t.Fatal("разрешена только тестовая БД")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var dbName string
	if err := pool.QueryRow(ctx, "SELECT current_database()").Scan(&dbName); err != nil || dbName != "shift_tracker_integration_test" {
		t.Fatal("неверная БД")
	}
	owner := time.Now().UnixNano()/1000 + 1000000000000000
	other := owner + 1
	defer func() {
		c, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		for _, table := range []string{"workshift_finance", "shifts", "users"} {
			if _, e := pool.Exec(c, "DELETE FROM "+table+" WHERE telegram_id IN ($1,$2)", owner, other); e != nil {
				t.Error(e)
			}
		}
	}()
	mux := http.NewServeMux()
	const token = "123456:integration-test-token"
	repo := repository.NewExtraRepository(pool)
	api := miniAppAPI{shifts: service.NewShiftService(repository.NewShiftRepository(pool)), users: repository.NewUserRepository(pool), extras: repo, calendar: repository.NewCalendarRepository(pool)}
	if err := registerMiniAppRoutes(mux, token, api); err != nil {
		t.Fatal(err)
	}
	call := func(uid int64, method, path, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/miniapp/"+path, strings.NewReader(body)).WithContext(ctx)
		if uid > 0 {
			req.Header.Set("X-Telegram-Init-Data", signForMiniAppTest(token, url.Values{
				"auth_date": {fmt.Sprint(time.Now().Unix())}, "user": {fmt.Sprintf(`{"id":%d,"first_name":"Test"}`, uid)},
			}))
		}
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: %d вместо %d, %s", method, path, rec.Code, status, rec.Body.String())
		}
		return rec.Body.String()
	}
	const path = "finance?month=2025-11"
	const body = `{"revision":0,"goal":200000,"alert":true,"payments":[{"date":"2025-12-01","kind":"advance","note":"Первая часть","amount":100000}]}`
	call(0, "GET", path, "", 401)
	call(owner, "GET", "finance?month=2026-13", "", 400)
	call(owner, "PUT", path, `{"telegram_id":1}`, 400)
	call(owner, "PUT", path, strings.Replace(body, "100000", "-100", 1), 400)
	call(owner, "PUT", path, strings.Replace(body, "advance", "invalid", 1), 400)
	call(owner, "PUT", path, body, 200)
	call(owner, "PUT", path, body, 409)
	for _, x := range []struct {
		id   int64
		key  string
		want int
	}{{owner, path, 1}, {other, path, 0}, {owner, "finance?month=2025-12", 0}} {
		var v repository.FinanceMonth
		if e := json.Unmarshal([]byte(call(x.id, "GET", x.key, "", 200)), &v); e != nil || len(v.Payments) != x.want || v.Revision != int64(x.want) {
			t.Fatal(v, e)
		}
	}
	if err = api.users.SetHourlyRate(ctx, owner, 300); err != nil {
		t.Fatal(err)
	}
	call(owner, "POST", "shifts", `{"start_time":"2025-11-02T09:00:00","end_time":"2025-11-02T17:00:00","break_minutes":0}`, 201)
	now := time.Date(2025, 12, 1, 10, 0, 0, 0, time.UTC)
	jobs, e := api.users.PendingGoals(ctx, now, owner-1)
	if e != nil || len(jobs) == 0 || jobs[0].ID != owner {
		t.Fatal(jobs, e)
	}
	engine := service.DigestService{Shifts: api.shifts, Extra: api.extras}
	text, e := engine.GoalMessage(ctx, jobs[0], now)
	if e != nil || !strings.Contains(text, "2 400 ₽") {
		t.Fatal(text, e)
	}
	for _, expected := range []bool{true, false} {
		if ok, e := api.users.ClaimGoal(ctx, jobs[0]); e != nil || ok != expected {
			t.Fatal(ok, e)
		}
	}
	call(owner, "PUT", path, `{"revision":1,"goal":0,"alert":false,"payments":[]}`, 200)
}
