package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tg_bot/internal/miniappauth"
	"tg_bot/internal/repository"
	"tg_bot/model"
	"tg_bot/service"
)

type miniAppContextKey struct{}

type miniAppAPI struct {
	shifts   *service.ShiftService
	users    *repository.UserRepository
	extras   *repository.ExtraRepository
	calendar *repository.CalendarRepository
}

// initData всегда проверяется на Go-сервере. Ни API_KEY, ни BOT_TOKEN не отправляем в браузер.
func miniAppAuth(next http.Handler, botToken string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		raw := r.Header.Get("X-Telegram-Init-Data")
		user, err := miniappauth.Verify(raw, botToken, time.Now(), 24*time.Hour)
		if err != nil {
			http.Error(w, "Telegram authentication required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), miniAppContextKey{}, user)))
	})
}

func miniAppUser(r *http.Request) miniappauth.User {
	user, _ := r.Context().Value(miniAppContextKey{}).(miniappauth.User)
	return user
}

func miniAppJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("ошибка записи ответа Mini App: %v", err)
	}
}

func miniAppMethodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

// Ответ календаря содержит только данные для расчёта без заметок и внутренних идентификаторов.
type miniAppReportExtra struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Minutes  int64  `json:"minutes"`
	Amount   int64  `json:"amount_kopecks"`
	Rate     int64  `json:"rate_kopecks"`
	Quantity int64  `json:"quantity_milli"`
	Unit     string `json:"unit"`
	Percent  int64  `json:"percent_bp"`
	Pay      int64  `json:"pay_kopecks"`
}

type miniAppShift struct {
	ReportExtras []miniAppReportExtra `json:"report_extras"`

	ID           int     `json:"id"`
	StartTime    string  `json:"start_time"`
	EndTime      string  `json:"end_time"`
	BreakMinutes int     `json:"break_minutes"`
	HourlyRate   float64 `json:"hourly_rate"`
	Hours        float64 `json:"hours"`
	Salary       float64 `json:"salary"`
	Timezone     string  `json:"timezone"`
}

func toMiniAppShift(
	shift model.Shift,
) (miniAppShift, error) {
	hours, err := service.CalculateHours(shift)
	if err != nil {
		return miniAppShift{}, err
	}

	salary, err := service.CalculateSalary(shift)
	if err != nil {
		return miniAppShift{}, err
	}

	return miniAppShift{
		ID:           shift.ID,
		StartTime:    shift.StartTime.Format(time.RFC3339),
		EndTime:      shift.EndTime.Format(time.RFC3339),
		BreakMinutes: int(shift.Break.Minutes()),
		HourlyRate:   shift.HourlyRate,
		Hours:        hours,
		Salary:       salary,
		Timezone:     shift.Timezone,
	}, nil
}

func (a *miniAppAPI) me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		miniAppMethodNotAllowed(w, "GET")
		return
	}
	user := miniAppUser(r)
	rate, err := a.users.GetHourlyRate(r.Context(), user.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		rate = 0
	} else if err != nil {
		http.Error(w, "failed to get user settings", http.StatusInternalServerError)
		return
	}
	miniAppJSON(w, http.StatusOK, map[string]any{
		"id": user.ID, "first_name": user.FirstName, "username": user.Username, "hourly_rate": rate,
	})
}

type miniAppShiftRequest struct {
	ExtraIDs     []string `json:"extra_ids,omitempty"`
	StartTime    string   `json:"start_time"`
	EndTime      string   `json:"end_time"`
	BreakMinutes int      `json:"break_minutes"`
}

func decodeMiniAppShiftInTimezone(
	w http.ResponseWriter,
	r *http.Request,
	tz string,
) (miniAppShiftRequest, time.Time, time.Time, bool) {
	var req miniAppShiftRequest
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return req, time.Time{}, time.Time{}, false
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "only one JSON object allowed", http.StatusBadRequest)
		return req, time.Time{}, time.Time{}, false
	}
	if r.Method != "POST" && len(req.ExtraIDs) > 0 {
		http.Error(w, "extras only on create", 400)
		return req, time.Time{}, time.Time{}, false
	}
	if req.BreakMinutes < 0 || req.BreakMinutes > 360 {
		http.Error(w, "break_minutes must be between 0 and 360", http.StatusBadRequest)
		return req, time.Time{}, time.Time{}, false
	}
	start, errStart := parseShiftTimeInTimezone(
		req.StartTime,
		tz,
	)

	end, errEnd := parseShiftTimeInTimezone(
		req.EndTime,
		tz,
	)
	if errStart != nil || errEnd != nil || start.Year() < 2020 || end.Year() > 2036 || start.Year() > 2036 || end.Year() < 2020 {
		http.Error(w, "invalid start_time or end_time", http.StatusBadRequest)
		return req, time.Time{}, time.Time{}, false
	}

	duration := end.Sub(start)

	if duration < time.Minute || duration > 24*time.Hour {
		http.Error(
			w,
			"shift duration must be between 1 minute and 24 hours",
			http.StatusBadRequest,
		)
		return req, time.Time{}, time.Time{}, false
	}

	if time.Duration(req.BreakMinutes)*time.Minute >= duration {
		http.Error(
			w,
			"break must be shorter than shift",
			http.StatusBadRequest,
		)
		return req, time.Time{}, time.Time{}, false
	}

	return req, start, end, true
}

func (a *miniAppAPI) shiftsCollection(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := miniAppUser(r).ID

	switch r.Method {
	case http.MethodGet:
		monthStart, _, err := parseMonthPeriod(
			r.URL.Query().Get("month"),
		)
		if err != nil {
			http.Error(
				w,
				"month must be YYYY-MM (2020–2036)",
				http.StatusBadRequest,
			)
			return
		}

		shifts, err := a.getLocalMonthShifts(
			r.Context(),
			userID,
			monthStart,
		)
		if err != nil {
			http.Error(w, "failed to load shifts",
				http.StatusInternalServerError)
			return
		}

		byShift, err := a.extras.ExtrasForShifts(r.Context(), userID, shifts)
		if err != nil {
			extraProblem(w, err)
			return
		}
		result := make([]miniAppShift, 0, len(shifts))

		for _, shift := range shifts {
			view, err := toMiniAppShift(shift)
			if err != nil {
				http.Error(w, "failed to calculate shift",
					http.StatusInternalServerError)
				return
			}

			if err := addTemplateCharges(&view, shift, byShift[shift.ID]); err != nil {
				extraProblem(w, err)
				return
			}
			result = append(result, view)
		}

		miniAppJSON(w, http.StatusOK, result)

	case http.MethodPost:
		tz, err := a.users.GetTimezone(
			r.Context(),
			userID,
		)
		if err != nil {
			http.Error(w, "failed to get timezone",
				http.StatusInternalServerError)
			return
		}

		req, start, end, ok := decodeMiniAppShiftInTimezone(
			w,
			r,
			tz,
		)
		if !ok {
			return
		}

		rate, err := a.users.GetHourlyRate(
			r.Context(),
			userID,
		)

		if errors.Is(err, pgx.ErrNoRows) ||
			(err == nil && rate <= 0) {
			http.Error(w, "set your hourly rate first",
				http.StatusConflict)
			return
		}

		if err != nil {
			http.Error(w, "failed to get hourly rate",
				http.StatusInternalServerError)
			return
		}

		shift := model.Shift{
			TelegramID: userID,
			StartTime:  start,
			EndTime:    end,
			Break:      time.Duration(req.BreakMinutes) * time.Minute,
			HourlyRate: rate,
			Timezone:   tz,
		}

		ids, valid := templateIDs(req.ExtraIDs)
		if !valid {
			http.Error(w, "invalid extras", 400)
			return
		}
		id, err := a.shifts.CreateShiftWithExtras(r.Context(), shift, ids)
		if errors.Is(err, repository.ErrTemplateConflict) {
			http.Error(w, "extra unavailable", 409)
			return
		}
		if err != nil {
			miniAppShiftError(w, err)
			return
		}

		shift.ID = id
		if stored, loadErr := a.shifts.GetShiftByID(r.Context(), id, userID); loadErr == nil && stored != nil {
			shift = *stored
		}
		view, err := toMiniAppShift(shift)
		if err != nil {
			http.Error(w, "failed to calculate shift",
				http.StatusInternalServerError)
			return
		}

		if len(ids) > 0 {
			if entries, e := a.extras.ExtraEntries(r.Context(), userID, id); e == nil {
				if calcErr := addTemplateCharges(&view, shift, entries); calcErr != nil {
					log.Printf("shift extras: %T", calcErr)
				}
			} else {
				log.Printf("shift extras: %T", e)
			}
		}
		miniAppJSON(w, http.StatusCreated, view)

	default:
		miniAppMethodNotAllowed(w, "GET, POST")
	}
}

func (a *miniAppAPI) shiftByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	userID := miniAppUser(r).ID
	switch r.Method {
	case http.MethodPut:
		existing, err := a.shifts.GetShiftByID(
			r.Context(),
			id,
			userID,
		)

		if err != nil {
			http.Error(
				w,
				"shift not found",
				http.StatusNotFound,
			)
			return
		}

		req, start, end, ok := decodeMiniAppShiftInTimezone(
			w,
			r,
			existing.Timezone,
		)

		if !ok {
			return
		}

		updated := model.Shift{
			ID:         id,
			TelegramID: userID,
			StartTime:  start,
			EndTime:    end,
			Break:      time.Duration(req.BreakMinutes) * time.Minute,
			HourlyRate: existing.HourlyRate,
			Timezone:   existing.Timezone,
		}
		if err := a.shifts.UpdateShift(r.Context(), id, userID, updated); err != nil {
			miniAppShiftError(w, err)
			return
		}
		updated.PayBands = existing.PayBands
		view, err := toMiniAppShift(updated)
		if err != nil {
			http.Error(w, "failed to calculate shift", http.StatusInternalServerError)
			return
		}
		miniAppJSON(w, http.StatusOK, view)
	case http.MethodDelete:
		if err := a.shifts.DeleteShift(r.Context(), id, userID); err != nil {
			http.Error(w, "shift not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		miniAppMethodNotAllowed(w, "PUT, DELETE")
	}
}

func miniAppShiftError(w http.ResponseWriter, err error) {
	// Не раскрываем SQL и внутреннюю структуру базы в ответах.
	var pgErr *pgconn.PgError
	if (errors.As(err, &pgErr) && pgErr.Code == "23P01") || strings.Contains(err.Error(), "пересекается") {
		http.Error(w, "смена пересекается с другой сменой", http.StatusConflict)
		return
	}
	http.Error(w, "некорректные данные смены или конфликт", http.StatusBadRequest)
}

type miniAppSummary struct {
	Payroll *service.PayReport `json:"payroll,omitempty"`

	Month         string   `json:"month"`
	WorkedHours   float64  `json:"worked_hours"`
	PlannedHours  float64  `json:"planned_hours"`
	Salary        float64  `json:"salary"`
	PlannedSalary float64  `json:"planned_salary"`
	NormHours     *float64 `json:"norm_hours"`
	Bonus         float64  `json:"bonus"`
}

func (a *miniAppAPI) summary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		miniAppMethodNotAllowed(w, "GET")
		return
	}

	// Проверяем выбранный месяц.
	monthText := r.URL.Query().Get("month")

	parsed, _, err := parseMonthPeriod(monthText)
	if err != nil {
		http.Error(
			w,
			"month must be YYYY-MM (2020–2036)",
			http.StatusBadRequest,
		)
		return
	}

	// Получаем ID авторизованного пользователя.
	userID := miniAppUser(r).ID

	// Загружаем смены только за выбранный месяц.
	shifts, err := a.getLocalMonthShifts(
		r.Context(),
		userID,
		parsed,
	)
	if err != nil {
		log.Println("ошибка получения смен для Mini App:", err)
		http.Error(
			w,
			"failed to get shifts",
			http.StatusInternalServerError,
		)
		return
	}

	now := time.Now()

	byShift, err := a.extras.ExtrasForShifts(r.Context(), userID, shifts)
	if err != nil {
		extraProblem(w, err)
		return
	}
	result := miniAppSummary{
		Month: monthText,
	}
	if pay, payErr := service.MonthlyPay(r.Context(), a.extras, userID, monthText, shifts, now, byShift); payErr != nil {
		http.Error(w, "payroll unavailable", 500)
		return
	} else if pay != nil {
		result.Payroll = pay
		result.WorkedHours = pay.Actual.Hours
		result.PlannedHours = pay.Forecast.Hours - pay.Actual.Hours
		result.Salary = float64(pay.Actual.Total-pay.Actual.Awards) / 100
		result.PlannedSalary = float64(pay.Forecast.Total-pay.Forecast.Awards-pay.Actual.Total+pay.Actual.Awards) / 100
		result.Bonus = float64(pay.Actual.Awards) / 100
		if pay.Norm > 0 {
			norm := float64(pay.Norm) / 60
			result.NormHours = &norm
		}
		miniAppJSON(w, http.StatusOK, result)
		return
	}

	// Рассчитываем статистику выбранного месяца.
	for _, shift := range shifts {
		hours, err := service.CalculateHours(shift)
		if err != nil {
			http.Error(w, "invalid shift", http.StatusInternalServerError)
			return
		}

		salary, err := service.CalculateSalary(shift)
		if err != nil {
			http.Error(w, "invalid shift salary", http.StatusInternalServerError)
			return
		}

		// Получаем дополнительные работы.
		extraSalary, err := service.ExtraTotal(shift, byShift[shift.ID])
		if err != nil {
			http.Error(w, "failed to calculate extras", http.StatusInternalServerError)
			return
		}

		// Разделяем завершённые и плановые смены.
		if shift.EndTime.After(now) {
			result.PlannedHours += hours
			result.PlannedSalary += salary + extraSalary
		} else {
			result.WorkedHours += hours
			result.Salary += salary + extraSalary
		}
	}

	// Получаем производственную норму месяца.
	norm, err := a.calendar.GetMonthlyNorm(
		r.Context(),
		parsed.Year(),
		int(parsed.Month()),
	)

	// Календарь доступен даже без установленной нормы.
	if errors.Is(err, pgx.ErrNoRows) {
		miniAppJSON(w, http.StatusOK, result)
		return
	}

	if err != nil {
		http.Error(w, "failed to get monthly norm", http.StatusInternalServerError)
		return
	}

	if norm <= 0 {
		http.Error(w, "invalid monthly norm", http.StatusInternalServerError)
		return
	}

	// Рассчитываем премию за отработанные часы.
	result.NormHours = &norm
	result.Bonus = service.CalculateBonus(
		result.WorkedHours,
		norm,
	)

	miniAppJSON(w, http.StatusOK, result)
}

// registerMiniAppRoutes не публикует старый API_KEY API в браузер.
// Для Mini App используем проверку Telegram initData и идентификатор из него.
func registerMiniAppRoutes(
	mux *http.ServeMux,
	botToken string,
	a miniAppAPI,
) error {
	if botToken == "" {
		return fmt.Errorf(
			"BOT_TOKEN не задан: Mini App API не может быть включён",
		)
	}

	limits := newAPIRateLimits()

	protect := func(handler http.HandlerFunc) http.Handler {
		return limits.globalMiddleware(
			miniAppAuth(
				limits.userMiddleware(handler),
				botToken,
			),
		)
	}

	mux.Handle("/api/miniapp/finance", protect(a.finance))
	mux.Handle("/api/miniapp/settings/reports", protect(a.reportSettings))
	mux.Handle("/api/miniapp/settings/reminders", protect(a.reminders))
	mux.Handle("/api/miniapp/settings/payroll", protect(a.paySettings))
	mux.Handle("/api/miniapp/schedule", protect(a.schedule))
	mux.Handle("/api/miniapp/shift-templates", protect(a.shiftTemplates))
	mux.Handle("/api/miniapp/extra-templates", protect(a.customExtras))
	mux.Handle("/api/miniapp/shift-extras", protect(a.customExtras))
	mux.Handle(
		"/api/miniapp/me",
		protect(a.me),
	)

	mux.Handle(
		"/api/miniapp/shifts",
		protect(a.shiftsCollection),
	)

	mux.Handle(
		"/api/miniapp/shifts/{id}",
		protect(a.shiftByID),
	)

	mux.Handle(
		"/api/miniapp/summary",
		protect(a.summary),
	)

	mux.Handle(
		"/api/miniapp/settings/rate",
		protect(a.updateRate),
	)

	mux.Handle(
		"/api/miniapp/settings/timezone",
		protect(a.timezoneSettings),
	)

	return nil
}

func addTemplateCharges(view *miniAppShift, shift model.Shift, entries []model.ExtraEntry) error {
	addedPay, err := service.ExtraTotal(shift, entries)
	if err != nil {
		return err
	}
	view.ReportExtras = make([]miniAppReportExtra, 0, len(entries))
	for _, charge := range entries {
		terms := charge.ExtraTerms
		paid, payErr := service.ExtraKopecks(shift, terms)
		if payErr != nil {
			return payErr
		}
		view.ReportExtras = append(view.ReportExtras, miniAppReportExtra{
			Name: terms.Name, Kind: terms.Kind, Minutes: terms.Minutes,
			Amount: terms.Amount, Rate: terms.Rate, Quantity: terms.Quantity,
			Unit: terms.Unit, Percent: terms.Percent, Pay: paid,
		})
	}
	view.Salary += addedPay
	return nil
}
