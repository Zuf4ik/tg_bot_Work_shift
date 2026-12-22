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
	"tg_bot/model"
	"tg_bot/service"
)

func TestWorkShiftPayrollHTTP(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("нет TEST_DATABASE_URL")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || cfg.ConnConfig.Database != "shift_tracker_integration_test" {
		t.Fatal("только тестовая база")
	}
	ctx, stop := context.WithTimeout(context.Background(), 25*time.Second)
	defer stop()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var db string
	if err = pool.QueryRow(ctx, "SELECT current_database()").Scan(&db); err != nil || db != "shift_tracker_integration_test" {
		t.Fatal("неверная база")
	}
	owner := time.Now().UnixNano()/1000 + 3000000000000000
	other := owner + 1
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, q := range []string{"DELETE FROM shifts WHERE telegram_id IN ($1,$2)", "DELETE FROM workshift_payroll WHERE telegram_id IN ($1,$2)"} {
			if _, e := pool.Exec(c, q, owner, other); e != nil {
				t.Error(e)
			}
		}
	}()
	mux := http.NewServeMux()
	const token = "123456:integration-test-token"
	repo := repository.NewShiftRepository(pool)
	api := miniAppAPI{shifts: service.NewShiftService(repo), users: repository.NewUserRepository(pool), extras: repository.NewExtraRepository(pool), calendar: repository.NewCalendarRepository(pool)}
	if err = registerMiniAppRoutes(mux, token, api); err != nil {
		t.Fatal(err)
	}
	call := func(id int64, method, path, body string, status int, out any) {
		t.Helper()
		req := httptest.NewRequest(method, "/api/miniapp/"+path, strings.NewReader(body)).WithContext(ctx)
		if id > 0 {
			req.Header.Set("X-Telegram-Init-Data", signForMiniAppTest(token, url.Values{"auth_date": {fmt.Sprint(time.Now().Unix())}, "user": {fmt.Sprintf(`{"id":%d,"first_name":"Test"}`, id)}}))
		}
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
		if out != nil {
			if e := json.Unmarshal(rec.Body.Bytes(), out); e != nil {
				t.Fatal(e)
			}
		}
	}
	const path = "settings/payroll?month=2025-11"
	call(0, "GET", path, "", 401, nil)
	call(owner, "PUT", path, `{"telegram_id":1}`, 400, nil)
	var v repository.PayVersion
	call(owner, "GET", path, "", 200, &v)
	if v.Source != "" {
		t.Fatal("ожидались исходные настройки")
	}
	create := func(start string) int {
		var id int
		if e := pool.QueryRow(ctx, `INSERT INTO shifts(telegram_id,start_time,end_time,hourly_rate,timezone)
  VALUES($1,$2::text::timestamptz,$2::text::timestamptz+interval '2 hours',300,'Asia/Yekaterinburg') RETURNING id`, owner, start).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	before := create("2025-11-02 19:00+00")
	put := func() string {
		data, e := json.Marshal(map[string]any{"Rules": v.Rules, "Version": v.Version})
		if e != nil {
			t.Fatal(e)
		}
		return string(data)
	}
	v.Rules.Bands = []model.PayBand{{Name: "Ночь", Start: 0, End: 420, Active: true, Percent: 5000}}
	v.Rules.Awards = []model.Award{{Name: "Разовая", Condition: "always", Active: true, Amount: 70000, Once: true}}
	first := put()
	call(owner, "PUT", path, first, 200, &v)
	call(owner, "PUT", path, first, 409, nil)
	during := create("2025-10-31 19:00+00")
	v.Rules.Bands = []model.PayBand{}
	call(owner, "PUT", path, put(), 200, &v)
	after := create("2025-11-04 19:00+00")
	for id, want := range map[int]float64{before: 780, during: 900, after: 600} {
		s, e := repo.GetShiftByID(ctx, id, owner)
		if e != nil || s == nil {
			t.Fatal(e)
		}
		amount, e := service.CalculateSalary(*s)
		if e != nil || amount != want {
			t.Fatalf("смена %d: %v, %v", id, amount, e)
		}
	}
	var summary miniAppSummary
	call(owner, "GET", "summary?month=2025-11", "", 200, &summary)
	if summary.Payroll == nil || summary.Payroll.Actual.Total != 298000 || summary.Bonus != 700 {
		t.Fatalf("неверный итог %+v", summary)
	}
	var foreign, next repository.PayVersion
	call(other, "GET", path, "", 200, &foreign)
	if foreign.Source != "" {
		t.Fatal("видны чужие правила")
	}
	call(owner, "GET", "settings/payroll?month=2025-12", "", 200, &next)
	if next.Source != "2025-11" || len(next.Rules.Awards) != 0 {
		t.Fatal("разовая премия перенеслась")
	}
}
