package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"tg_bot/internal/repository"
	"time"
)

func (a *miniAppAPI) reminders(w http.ResponseWriter, r *http.Request) {
	uid := miniAppUser(r).ID
	if uid <= 0 {
		http.Error(w, "unauthorized", 401)
		return
	}
	if r.URL.RawQuery != "" {
		http.Error(w, "unexpected query", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var v repository.ReminderSettings
	var err error
	switch r.Method {
	case http.MethodGet:
		v, err = a.users.Reminders(ctx, uid)
	case http.MethodPut:
		var input struct {
			Lead     *int   `json:"lead"`
			Evening  *int   `json:"evening"`
			Finish   *bool  `json:"finish"`
			Revision *int64 `json:"revision"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || input.Lead == nil || input.Evening == nil || input.Finish == nil || input.Revision == nil {
			http.Error(w, "invalid settings", 400)
			return
		}
		v = repository.ReminderSettings{Lead: *input.Lead, Evening: *input.Evening, Finish: *input.Finish, Revision: *input.Revision}
		if !v.Valid() {
			http.Error(w, "invalid settings", 400)
			return
		}
		v, err = a.users.SaveReminders(ctx, uid, v)
	default:
		miniAppMethodNotAllowed(w, "GET, PUT")
		return
	}
	if errors.Is(err, repository.ErrReminderConflict) {
		http.Error(w, "reminder conflict", 409)
		return
	}
	if err != nil {
		http.Error(w, "reminders unavailable", 500)
		return
	}
	miniAppJSON(w, 200, v)
}
