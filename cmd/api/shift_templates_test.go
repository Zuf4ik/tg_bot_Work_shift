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

func TestShiftTemplatesHTTP(t *testing.T) {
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
		for _, table := range []string{"shifts", "workshift_templates", "user_extra_types", "users"} {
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
	foreignID := getID(call(other, "POST", catalog, fee, 200))
	body := func(id string) string {
		return fmt.Sprintf(`{"revision":0,"items":[{"name":"Ночь","start":"22:00","end":"07:00","minutes":30,"color":"mint","icon":"moon","extras":["%s"]}]}`, id)
	}
	call(owner, "PUT", route, body(foreignID), 409)
	call(owner, "PUT", route, body(own), 200)
	call(owner, "PUT", route, body(own), 409)
	if !strings.Contains(call(owner, "GET", route, "", 200), "Ночь") || strings.Contains(call(other, "GET", route, "", 200), "Ночь") {
		t.Fatal("изоляция")
	}
	if err := api.users.SetHourlyRate(ctx, owner, 300); err != nil {
		t.Fatal(err)
	}
	shift := func(ids string) string {
		return `{"start_time":"2026-03-10T09:00:00","end_time":"2026-03-10T17:00:00","break_minutes":0,"extra_ids":[` + ids + `]}`
	}
	call(owner, "POST", "shifts", shift(fmt.Sprintf("%q,%q", own, foreignID)), 409)
	if strings.TrimSpace(call(owner, "GET", "shifts?month=2026-03", "", 200)) != "[]" {
		t.Fatal("частичная запись")
	}
	call(owner, "POST", "shifts", shift(fmt.Sprintf("%q", own)), 201)
	var rows []miniAppShift
	if err := json.Unmarshal([]byte(call(owner, "GET", "shifts?month=2026-03", "", 200)), &rows); err != nil || len(rows) != 1 || rows[0].Salary != 2900 || len(rows[0].ReportExtras) != 1 {
		t.Fatal("неверная смена с доплатой")
	}
	call(owner, "PUT", route, `{"revision":1,"items":[]}`, 200)
}

func TestShiftTemplateValidation(t *testing.T) {
	p := shiftTemplate{Name: "Ночь", Start: "22:00", End: "06:00", Minutes: 30, Color: "mint", Icon: "moon"}
	valid := func(items ...shiftTemplate) bool { _, ok := (templateSet{Items: items}).validate(); return ok }
	if !valid(p) || valid(p, p) {
		t.Fatal("названия")
	}
	p.Extras = []string{"1", "1"}
	if valid(p) {
		t.Fatal("повторная работа")
	}
	p.Extras = nil
	p.End = "22:30"
	if valid(p) {
		t.Fatal("перерыв")
	}
	p.End = "24:00"
	if valid(p) {
		t.Fatal("время")
	}
}
