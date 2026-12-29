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

func TestScheduleHTTP(t *testing.T) {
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
		for _, table := range []string{"workshift_batches", "shifts", "workshift_templates", "user_extra_types", "users"} {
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
	getID := func(raw string) string {
		var v struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(raw), &v); err != nil || v.ID == "" {
			t.Fatal(raw)
		}
		return v.ID
	}
	const catalog = "extra-templates"

	const fee = `{"terms":{"kind":"fixed_amount","name":"Работа","amount_kopecks":50000}}`
	const route = "shift-templates"
	call(0, "GET", route, "", 401)
	call(owner, "PUT", route, `{"telegram_id":1,"items":[]}`, 400)
	own := getID(call(owner, "POST", catalog, fee, 200))
	call(owner, "PUT", route, fmt.Sprintf(`{"revision":0,"items":[{"name":"День","start":"09:00","end":"17:00","minutes":0,"color":"mint","icon":"sun","extras":["%s"]}]}`, own), 200)
	setRate := func(rate float64) {
		t.Helper()
		if err := api.users.SetHourlyRate(ctx, owner, rate); err != nil {
			t.Fatal(err)
		}
	}
	setRate(300)
	const path = "schedule"
	call(0, "POST", path, "{}", 401)
	call(owner, "PUT", path, `{"telegram_id":1}`, 400)
	call(owner, "POST", "shifts", `{"start_time":"2027-01-02T11:00:00","end_time":"2027-01-02T12:00:00","break_minutes":0}`, 201)
	days := []planChoice{{"2027-01-01", "День"}, {"2027-01-02", "День"}, {"2027-01-03", "День"}}
	body := func(hash string) string {
		b, e := json.Marshal(planInput{Revision: 1, Days: days, Review: hash})
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	request := func(method, hash string, status int) planResult {
		t.Helper()
		var x planResult
		text := call(owner, method, path, body(hash), status)
		if status < 300 {
			if e := json.Unmarshal([]byte(text), &x); e != nil {
				t.Fatal(e)
			}
		}
		return x
	}
	check := func(want int) {
		t.Helper()
		var n int
		if e := pool.QueryRow(ctx, "SELECT count(*) FROM shifts WHERE telegram_id=$1", owner).Scan(&n); e != nil || n != want {
			t.Fatalf("want %d got %d: %v", want, n, e)
		}
	}
	preview := request("PUT", "", 200)
	if len(preview.Rows) != 3 || !preview.Rows[1].Blocked || preview.Rows[0].Pay != 290000 || len(preview.Review) != 64 {
		t.Fatal(preview)
	}
	check(1)
	// Первая вставка допустима, вторая пересекается с уже сохранённой сменой.
	inserted := false
	err = repo.Schedule(ctx, owner, true, func(tx *repository.ScheduleTx) error {
		for _, date := range []string{"2027-01-01", "2027-01-02"} {
			sh, e := scheduledShift(date, shiftTemplate{Start: "09:00", End: "17:00"}, owner, tx.Zone, tx.Rate)
			if e != nil {
				return e
			}
			if _, e = tx.Add(sh, nil); e != nil {
				return e
			}
			inserted = true
		}
		return nil
	})
	if !inserted || err == nil {
		t.Fatal("ожидался откат после первой записи", err)
	}
	check(1)
	setRate(310)
	request("POST", preview.Review, 409)
	check(1)
	saved := request("POST", request("PUT", "", 200).Review, 201)
	check(3)
	if saved.Batch.Count != 2 || len(saved.Batch.Ticket) != 36 {
		t.Fatal(saved)
	}
	request("POST", saved.Review, 409)
	if !strings.Contains(call(owner, "GET", path, "", 200), saved.Batch.Ticket) || strings.Contains(call(other, "GET", path, "", 200), saved.Batch.Ticket) {
		t.Fatal("изоляция серии")
	}
	ticket := func(x planResult) string { return fmt.Sprintf(`{"ticket":"%s"}`, x.Batch.Ticket) }
	call(other, "DELETE", path, ticket(saved), 409)
	check(3)
	call(owner, "DELETE", path, ticket(saved), 204)
	check(1)
	call(owner, "DELETE", path, ticket(saved), 409)
	second := request("POST", request("PUT", "", 200).Review, 201)
	tag, err := pool.Exec(ctx, "UPDATE shift_extras SET note='изменено' WHERE telegram_id=$1", owner)
	if err != nil || tag.RowsAffected() != 2 {
		t.Fatal("доплаты", err)
	}
	call(owner, "DELETE", path, ticket(second), 409)
	check(3)
}

func TestScheduleDates(t *testing.T) {
	day := func(s string) planChoice { return planChoice{s, "Ночь"} }
	a, b, c := day("2027-01-01"), day("2027-04-03"), day("2027-04-04")
	if !validPlanDays([]planChoice{a, b}) || validPlanDays([]planChoice{a, c}) || validPlanDays([]planChoice{a, a}) || validPlanDays([]planChoice{b, a}) || validPlanDays([]planChoice{day("2027-02-29")}) {
		t.Fatal("период")
	}
	p := shiftTemplate{Start: "22:00", End: "06:00", Minutes: 30}
	s, e := scheduledShift("2026-12-31", p, 1, "Asia/Yekaterinburg", 300)
	if e != nil || s.EndTime.Year() != 2027 || s.EndTime.Sub(s.StartTime) != 8*time.Hour {
		t.Fatal(s, e)
	}
	p.Start = "02:30"
	if _, e = scheduledShift("2026-03-29", p, 1, "Europe/Berlin", 300); e == nil {
		t.Fatal("DST")
	}
}
