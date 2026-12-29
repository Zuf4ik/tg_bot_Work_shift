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

func TestReportsHTTP(t *testing.T) {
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
		for _, table := range []string{"workshift_reports", "shifts", "users"} {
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
	const path = "settings/reports"
	const body = `{"weekly":true,"monthly":true,"weekDay":1,"monthDay":1,"weekHour":9,"monthHour":10,"revision":0}`
	call(0, "GET", path, "", 401)
	call(owner, "PUT", path, `{"telegram_id":1}`, 400)
	call(owner, "PUT", path, "{}", 400)
	call(owner, "PUT", path, strings.Replace(body, `"monthDay":1`, `"monthDay":29`, 1), 400)
	call(owner, "PUT", path, body, 200)
	call(owner, "PUT", path, body, 409)
	call(owner, "GET", path+"?preview=year", "", 400)
	var otherSettings repository.ReportSettings
	if e := json.Unmarshal([]byte(call(other, "GET", path, "", 200)), &otherSettings); e != nil || otherSettings.Weekly || otherSettings.Monthly {
		t.Fatal(otherSettings, e)
	}
	if err = api.users.SetTimezone(ctx, owner, "Asia/Yekaterinburg"); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2035, 1, 1, 4, 0, 0, 0, time.UTC)
	due := func(clock time.Time, n int) []repository.ReportTask {
		t.Helper()
		tasks, e := api.users.DueReports(ctx, clock, owner)
		if e != nil || len(tasks) != n {
			t.Fatalf("ожидалось %d, получено %v, %v", n, tasks, e)
		}
		return tasks
	}
	due(at.Add(-time.Minute), 0)
	task := due(at, 1)[0]
	if task.Kind != "week" || task.End != "2035-01-01" {
		t.Fatal(task)
	}
	if ok, e := api.users.ClaimReport(ctx, task); !ok || e != nil {
		t.Fatal(ok, e)
	}
	if ok, e := api.users.ClaimReport(ctx, task); ok || e != nil {
		t.Fatal(ok, e)
	}
	due(at, 0)
	month := due(at.Add(time.Hour), 1)[0]
	if month.Kind != "month" {
		t.Fatal(month)
	}
	call(owner, "PUT", path, strings.ReplaceAll(strings.Replace(body, `"revision":0`, `"revision":1`, 1), "true", "false"), 200)
	if ok, e := api.users.ClaimReport(ctx, month); ok || e != nil {
		t.Fatal(ok, e)
	}
	due(at.Add(time.Hour), 0)
	if e := api.users.SetHourlyRate(ctx, owner, 300); e != nil {
		t.Fatal(e)
	}
	call(owner, "POST", "shifts", `{"start_time":"2034-12-31T09:00:00","end_time":"2034-12-31T17:00:00","break_minutes":0}`, 201)
	engine := service.DigestService{Shifts: api.shifts, Extra: api.extras}
	for _, kind := range []string{"week", "month"} {
		text, e := engine.Text(ctx, owner, kind, time.Date(2035, 1, 1, 0, 0, 0, 0, time.UTC), at)
		if e != nil || !strings.Contains(text, "2 400 ₽") || !strings.Contains(text, "8 ч 00 мин") {
			t.Fatal(text, e)
		}
		if !strings.Contains(call(owner, "GET", path+"?preview="+kind, "", 200), "Начислено") {
			t.Fatal("нет предпросмотра")
		}
	}
}
