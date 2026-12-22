package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"tg_bot/internal/repository"
	"tg_bot/model"
)

func (a *miniAppAPI) paySettings(w http.ResponseWriter, r *http.Request) {
	uid := miniAppUser(r).ID
	if uid <= 0 {
		http.Error(w, "unauthorized", 401)
		return
	}
	q := r.URL.Query()
	month := q.Get("month")
	if _, _, err := parseMonthPeriod(month); err != nil || len(q) != 1 || len(q["month"]) != 1 {
		http.Error(w, "invalid month", 400)
		return
	}
	var v repository.PayVersion
	var err error
	switch r.Method {
	case http.MethodGet:
		v, err = a.extras.ReadPay(r.Context(), uid, month)
	case http.MethodPut:
		var in struct {
			Rules   *model.PayRules
			Version string
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 131072))
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF || in.Rules == nil || in.Version == "" {
			http.Error(w, "invalid request", 400)
			return
		}
		if e := in.Rules.Validate(); e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		v, err = a.extras.SavePay(r.Context(), uid, month, in.Version, *in.Rules)
	default:
		miniAppMethodNotAllowed(w, "GET, PUT")
		return
	}
	if errors.Is(err, repository.ErrPayConflict) {
		http.Error(w, "Обновите настройки и повторите", 409)
		return
	}
	if err != nil {
		http.Error(w, "payroll unavailable", 500)
		return
	}
	miniAppJSON(w, 200, v)
}
