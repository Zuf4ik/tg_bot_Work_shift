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

func TestCustomExtrasHTTP(t *testing.T) {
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
	owner := time.Now().UnixNano() / 1000
	other := owner + 1
	var shiftID, foreign int
	makeShift := func(uid int64) int {
		var id int
		err := pool.QueryRow(ctx, `INSERT INTO shifts(telegram_id,start_time,end_time,hourly_rate,timezone)
  VALUES($1,'2025-11-05 09:00+00','2025-11-05 17:00+00',300,'UTC') RETURNING id`, uid).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	defer func() {
		c, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := pool.Exec(c, "DELETE FROM shifts WHERE id IN ($1,$2) AND telegram_id IN ($3,$4)", shiftID, foreign, owner, other); err != nil {
			t.Error(err)
		}
		if _, err := pool.Exec(c, "DELETE FROM user_extra_types WHERE telegram_id IN ($1,$2)", owner, other); err != nil {
			t.Error(err)
		}
	}()
	shiftID = makeShift(owner)
	foreign = makeShift(other)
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
	charges := "shift-extras?shift_id=" + fmt.Sprint(shiftID)
	otherCharges := "shift-extras?shift_id=" + fmt.Sprint(foreign)
	const fee = `{"terms":{"kind":"fixed_amount","name":"Работа","amount_kopecks":50000}}`
	const changed = `{"terms":{"kind":"paid_minutes","name":"Новое","minutes":30}}`
	call(0, "GET", catalog, "", 401)
	call(owner, "POST", catalog, `{"telegram_id":1,"terms":{}}`, 400)
	call(owner, "GET", catalog, "", 200)
	id := getID(call(owner, "POST", catalog, fee, 200))
	link := `{"template_id":"` + id + `"}`
	call(other, "PUT", catalog+"?id="+id, changed, 404)
	call(other, "POST", otherCharges, link, 404)
	call(other, "GET", charges, "", 404)
	row := getID(call(owner, "POST", charges, link, 200))
	call(owner, "POST", charges, link, 409)
	call(owner, "PUT", catalog+"?id="+id, changed, 200)
	call(owner, "PATCH", catalog+"?id="+id, `{"active":false}`, 200)
	if !strings.Contains(call(owner, "GET", charges, "", 200), `"pay_kopecks":50000`) {
		t.Fatal("изменилась историческая доплата")
	}
	call(other, "DELETE", otherCharges+"&id="+row, "", 404)
	if err := repo.AddExtra(ctx, owner, shiftID, repository.ExtraTrash); err != nil {
		t.Fatal(err)
	}
	var listed []miniAppShift
	if err := json.Unmarshal([]byte(call(owner, "GET", "shifts?month=2025-11", "", 200)), &listed); err != nil || len(listed) != 1 {
		t.Fatalf("список смен для Excel: %v, %d", err, len(listed))
	}
	if listed[0].Salary != 2975 || len(listed[0].ReportExtras) != 2 {
		t.Fatalf("нарушена сумма или детализация смены: %+v", listed[0])
	}
	var names = make(map[string]int64)
	for _, item := range listed[0].ReportExtras {
		names[item.Name] += item.Pay
	}
	if names["Работа"] != 50000 || listed[0].ReportExtras[0].Pay+listed[0].ReportExtras[1].Pay != 57500 {
		t.Fatal("неверная разбивка дополнительных работ")
	}
	var otherList []miniAppShift
	if err := json.Unmarshal([]byte(call(other, "GET", "shifts?month=2025-11", "", 200)), &otherList); err != nil || len(otherList) != 1 || len(otherList[0].ReportExtras) != 0 {
		t.Fatal("чужая доплата в списке смен")
	}

	var summary struct {
		Salary float64 `json:"salary"`
	}
	if err := json.Unmarshal([]byte(call(owner, "GET", "summary?month=2025-11", "", 200)), &summary); err != nil || summary.Salary != 2975 {
		t.Fatalf("ожидалось 2400+500+75, получено %v", summary.Salary)
	}
	call(owner, "PUT", charges+"&id="+row, changed, 200)
	call(owner, "DELETE", charges+"&id="+row, "", 200)
	call(owner, "POST", charges, link, 404)
	call(owner, "POST", charges, fee, 200)
	call(owner, "POST", charges, fee, 200)
}
