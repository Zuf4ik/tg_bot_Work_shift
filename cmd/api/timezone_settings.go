package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"tg_bot/internal/timezone"
)

type timezoneRequest struct {
	Timezone string `json:"timezone"`
}

func (a *miniAppAPI) timezoneSettings(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet &&
		r.Method != http.MethodPut {
		miniAppMethodNotAllowed(w, "GET, PUT")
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

	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	if r.Method == http.MethodGet {
		tz, err := a.users.GetTimezone(ctx, user.ID)
		if err != nil {
			log.Println("ошибка получения часового пояса:", err)
			http.Error(
				w,
				"Не удалось получить часовой пояс",
				http.StatusInternalServerError,
			)
			return
		}

		miniAppJSON(w, http.StatusOK, timezoneRequest{
			Timezone: tz,
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var req timezoneRequest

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

	if _, err := timezone.Load(req.Timezone); err != nil {
		http.Error(
			w,
			"Некорректный часовой пояс",
			http.StatusBadRequest,
		)
		return
	}

	if err := a.users.SetTimezone(
		ctx,
		user.ID,
		req.Timezone,
	); err != nil {
		log.Println("ошибка сохранения часового пояса:", err)
		http.Error(
			w,
			"Не удалось сохранить часовой пояс",
			http.StatusInternalServerError,
		)
		return
	}

	miniAppJSON(w, http.StatusOK, req)
}
