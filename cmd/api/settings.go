package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"context"

	"tg_bot/internal/validation"
)

type updateRateRequest struct {
	HourlyRate float64 `json:"hourly_rate"`
}

func (a *miniAppAPI) updateRate(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPut {
		miniAppMethodNotAllowed(w, "PUT")
		return
	}

	user := miniAppUser(r)

	if user.ID <= 0 {
		http.Error(
			w,
			"Unauthorized",
			http.StatusUnauthorized,
		)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var req updateRateRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(
			w,
			"Некорректные данные",
			http.StatusBadRequest,
		)
		return
	}

	var extra json.RawMessage

	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(
			w,
			"Допускается только один JSON-объект",
			http.StatusBadRequest,
		)
		return
	}

	if err := validation.HourlyRate(req.HourlyRate); err != nil ||
		req.HourlyRate <= 0 {
		http.Error(
			w,
			"Ставка должна быть больше 0 и не превышать 10000",
			http.StatusBadRequest,
		)
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	if err := a.users.SetHourlyRate(
		ctx,
		user.ID,
		req.HourlyRate,
	); err != nil {
		log.Println("ошибка обновления ставки:", err)

		http.Error(
			w,
			"Не удалось сохранить ставку",
			http.StatusInternalServerError,
		)
		return
	}

	miniAppJSON(w, http.StatusOK, map[string]any{
		"hourly_rate": req.HourlyRate,
	})
}
