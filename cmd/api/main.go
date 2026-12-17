package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"tg_bot/config"
	"tg_bot/internal/database"
	"tg_bot/internal/repository"
	"tg_bot/model"
	"tg_bot/service"
	"time"
)

type createShiftRequest struct {
	TelegramID   int64   `json:"telegram_id"`
	StartTime    string  `json:"start_time"`
	EndTime      string  `json:"end_time"`
	BreakMinutes int     `json:"break_minutes"`
	HourlyRate   float64 `json:"hourly_rate"`
}

// validateShiftInput отсекает заведомо неверные поля до обращения к БД.
// Для PUT идентификатор пользователя берётся из query-параметра, а не из тела.
func validateShiftInput(req createShiftRequest, requireTelegramID bool) error {
	if requireTelegramID && req.TelegramID <= 0 {
		return fmt.Errorf("telegram_id must be positive")
	}
	if req.BreakMinutes < 0 || req.BreakMinutes > 360 {
		return fmt.Errorf("break_minutes must be between 0 and 360")
	}
	if math.IsNaN(req.HourlyRate) || math.IsInf(req.HourlyRate, 0) || req.HourlyRate <= 0 || req.HourlyRate > 10000 {
		return fmt.Errorf("hourly_rate must be between 0 (exclusive) and 10000")
	}
	return nil
}

func main() {
	if err := config.Load(); err != nil {
		log.Fatal("ошибка загрузки .env:", err)
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatal("ошибка подключения к базе данных:", err)
	}
	defer db.Close()

	log.Println("Database connected!")

	apiKey := os.Getenv("API_KEY")

	if apiKey == "" {
		log.Fatal("API_KEY не задан")
	}

	shiftRepo := repository.NewShiftRepository(db)
	shiftService := service.NewShiftService(shiftRepo)

	// Регистрируем защищённые маршруты Telegram Mini App.
	if err := registerMiniAppRoutes(
		http.DefaultServeMux,
		config.GetBotToken(),
		miniAppAPI{
			shifts:   shiftService,
			users:    repository.NewUserRepository(db),
			extras:   repository.NewExtraRepository(db),
			calendar: repository.NewCalendarRepository(db),
		},
	); err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	http.Handle(
		"/api/shifts",
		apiKeyAuth(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodGet:
					getShiftsHandler(shiftService)(w, r)

				case http.MethodPost:
					createShiftHandler(shiftService)(w, r)

				default:
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				}
			}),
			apiKey,
		),
	)

	http.Handle(
		"/api/shifts/{id}",
		apiKeyAuth(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodGet:
					getShiftByIDHandler(shiftService)(w, r)

				case http.MethodPut:
					updateShiftHandler(shiftService)(w, r)

				default:
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				}
			}),
			apiKey,
		),
	)

	log.Println("API запущен на 127.0.0.1:8080")

	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           http.DefaultServeMux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 * 1024,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func getShiftsHandler(
	shiftService *service.ShiftService,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		telegramID, err := strconv.ParseInt(
			query.Get("telegram_id"),
			10,
			64,
		)

		if err != nil || telegramID <= 0 {
			http.Error(
				w,
				"invalid telegram_id",
				http.StatusBadRequest,
			)
			return
		}

		limit := repository.DefaultPageSize
		offset := 0

		if value := query.Get("limit"); value != "" {
			limit, err = strconv.Atoi(value)

			if err != nil ||
				limit <= 0 ||
				limit > repository.MaxPageSize {
				http.Error(
					w,
					"limit must be between 1 and 100",
					http.StatusBadRequest,
				)
				return
			}
		}

		if value := query.Get("offset"); value != "" {
			offset, err = strconv.Atoi(value)

			if err != nil ||
				offset < 0 ||
				offset > repository.MaxPageOffset {
				http.Error(
					w,
					"offset must be between 0 and 10000",
					http.StatusBadRequest,
				)
				return
			}
		}

		shifts, err := shiftService.GetShiftsPaginated(
			r.Context(),
			telegramID,
			limit,
			offset,
		)

		if err != nil {
			log.Println("ошибка получения истории смен:", err)

			http.Error(
				w,
				"failed to get shifts",
				http.StatusInternalServerError,
			)
			return
		}

		w.Header().Set(
			"Content-Type",
			"application/json",
		)

		w.Header().Set("Cache-Control", "no-store")

		if err := json.NewEncoder(w).Encode(shifts); err != nil {
			log.Println("ошибка записи ответа:", err)
		}
	}
}

func getShiftByIDHandler(shiftService *service.ShiftService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		telegramIDText := r.URL.Query().Get("telegram_id")
		if telegramIDText == "" {
			http.Error(w, "telegram_id is required", http.StatusBadRequest)
			return
		}

		telegramID, err := strconv.ParseInt(telegramIDText, 10, 64)
		if err != nil || telegramID <= 0 {
			http.Error(w, "invalid telegram_id", http.StatusBadRequest)
			return
		}

		shiftIDText := r.PathValue("id")

		shiftID, err := strconv.Atoi(shiftIDText)
		if err != nil || shiftID <= 0 {
			http.Error(w, "invalid shift id", http.StatusBadRequest)
			return
		}

		shift, err := shiftService.GetShiftByID(
			r.Context(),
			shiftID,
			telegramID,
		)
		if err != nil {
			http.Error(w, "shift not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(shift); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
			return
		}
	}
}

func updateShiftHandler(shiftService *service.ShiftService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		telegramIDText := r.URL.Query().Get("telegram_id")

		if telegramIDText == "" {
			http.Error(w, "telegram_id is required", http.StatusBadRequest)
			return
		}

		telegramID, err := strconv.ParseInt(telegramIDText, 10, 64)
		if err != nil || telegramID <= 0 {
			http.Error(w, "invalid telegram_id", http.StatusBadRequest)
			return
		}

		shiftID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || shiftID <= 0 {
			http.Error(w, "invalid shift id", http.StatusBadRequest)
			return
		}

		var req createShiftRequest

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if err := validateShiftInput(req, false); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		startTime, err := parseShiftTime(req.StartTime)
		if err != nil {
			http.Error(w, "invalid start_time", http.StatusBadRequest)
			return
		}

		endTime, err := parseShiftTime(req.EndTime)
		if err != nil {
			http.Error(w, "invalid end_time", http.StatusBadRequest)
			return
		}

		if startTime.Year() < 2020 || startTime.Year() > 2036 ||
			endTime.Year() < 2020 || endTime.Year() > 2036 {
			http.Error(w, "year must be between 2020 and 2036", http.StatusBadRequest)
			return
		}

		shift := model.Shift{
			ID:         shiftID,
			TelegramID: telegramID,
			StartTime:  startTime,
			EndTime:    endTime,
			Break:      time.Duration(req.BreakMinutes) * time.Minute,
			HourlyRate: req.HourlyRate,
		}

		if err := shiftService.UpdateShift(
			r.Context(),
			shiftID,
			telegramID,
			shift,
		); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(shift); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
			return
		}
	}
}

func parseShiftTime(value string) (time.Time, error) {
	loc, err := time.LoadLocation("Asia/Yekaterinburg")
	if err != nil {
		return time.Time{}, err
	}

	return time.ParseInLocation(
		"2006-01-02T15:04:05",
		value,
		loc,
	)
}

func createShiftHandler(shiftService *service.ShiftService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createShiftRequest

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if err := validateShiftInput(req, true); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		startTime, err := parseShiftTime(req.StartTime)

		if err != nil {
			http.Error(w, "invalid start_time", http.StatusBadRequest)
			return
		}

		endTime, err := parseShiftTime(req.EndTime)

		if err != nil {
			http.Error(w, "invalid end_time", http.StatusBadRequest)
			return
		}

		if startTime.Year() < 2020 || startTime.Year() > 2036 ||
			endTime.Year() < 2020 || endTime.Year() > 2036 {
			http.Error(w, "year must be between 2020 and 2036", http.StatusBadRequest)
			return
		}

		shift := model.Shift{
			TelegramID: req.TelegramID,
			StartTime:  startTime,
			EndTime:    endTime,
			Break:      time.Duration(req.BreakMinutes) * time.Minute,
			HourlyRate: req.HourlyRate,
		}

		id, err := shiftService.CreateShift(
			r.Context(),
			shift,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]int{
			"id": id,
		})
	}
}
