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

func TestRemindersHTTP(t *testing.T) {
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
		for _, table := range []string{"workshift_reminders", "shifts", "users"} {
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
	const path = "settings/reminders"
	const body = `{"lead":60,"evening":20,"finish":true,"revision":0}`
	call(0, "GET", path, "", 401)
	call(owner, "PUT", path, `{"lead":60,"evening":20,"finish":true,"revision":0,"telegram_id":1}`, 400)
	call(owner, "PUT", path, `{"lead":1,"evening":20,"finish":true,"revision":0}`, 400)
	call(owner, "PUT", path, body, 200)
	call(owner, "PUT", path, body, 409)
	for _, uid := range []int64{owner, other} {
		var result repository.ReminderSettings
		if e := json.Unmarshal([]byte(call(uid, "GET", path, "", 200)), &result); e != nil {
			t.Fatal(e)
		}
		if uid == other && result != (repository.ReminderSettings{}) {
			t.Fatal("изоляция")
		}
		if uid == owner && (result.Revision != 1 || result.Lead != 60 || !result.Finish) {
			t.Fatal(result)
		}
	}
	if err := api.users.SetHourlyRate(ctx, owner, 300); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2035, 5, 21, 4, 0, 0, 0, time.UTC)
	end := start.Add(8 * time.Hour)
	var id int
	err = pool.QueryRow(ctx, `INSERT INTO shifts(telegram_id,start_time,end_time,break_minutes,hourly_rate,timezone)
 VALUES($1,$2,$3,30,300,'Asia/Yekaterinburg') RETURNING id`, owner, start, end).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	check := func(at time.Time, want string) {
		t.Helper()
		n, e := api.users.ClaimNoticeFor(ctx, at, owner)
		if e != nil {
			t.Fatal(e)
		}
		if want == "" {
			if n != nil {
				t.Fatal("лишнее уведомление", n)
			}
			return
		}
		if n == nil || n.Owner != owner || n.Kind != want {
			t.Fatal(want, n)
		}
	}
	check(start.Add(-13*time.Hour), "evening")
	check(start.Add(-13*time.Hour+time.Second), "")
	check(start.Add(-time.Hour-time.Second), "")
	check(start.Add(-time.Hour), "before")
	check(start.Add(-time.Hour+time.Minute), "")
	check(end, "finish")
	if _, e := pool.Exec(ctx, "DELETE FROM shifts WHERE telegram_id=$1 AND id=$2", owner, id); e != nil {
		t.Fatal(e)
	}
	var n int
	if e := pool.QueryRow(ctx, "SELECT count(*) FROM workshift_reminder_log WHERE shift_id=$1", id).Scan(&n); e != nil || n != 0 {
		t.Fatal(n, e)
	}
	// Начало в 21:00 следующего дня. После отключения не должно быть уведомлений.
	start = start.Add(36 * time.Hour)
	if _, e := pool.Exec(ctx, `INSERT INTO shifts(telegram_id,start_time,end_time,break_minutes,hourly_rate,timezone)
 VALUES($1,$2,$3,30,300,'Asia/Yekaterinburg')`, owner, start, start.Add(8*time.Hour)); e != nil {
		t.Fatal(e)
	}
	check(start.Add(-time.Hour+6*time.Minute), "")
	call(owner, "PUT", path, `{"lead":0,"evening":0,"finish":false,"revision":1}`, 200)
	check(start.Add(8*time.Hour), "")
}
