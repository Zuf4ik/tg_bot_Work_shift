package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"tg_bot/internal/repository"
	"tg_bot/internal/timezone"
	"time"
)

func (a *miniAppAPI) finance(w http.ResponseWriter, r *http.Request) {
	uid := miniAppUser(r).ID
	if uid <= 0 {
		http.Error(w, "unauthorized", 401)
		return
	}
	q := r.URL.Query()
	month := q.Get("month")
	if _, _, e := parseMonthPeriod(month); e != nil || len(q) != 1 || len(q["month"]) != 1 {
		http.Error(w, "invalid month", 400)
		return
	}
	ctx, stop := context.WithTimeout(r.Context(), 5*time.Second)
	defer stop()
	var v repository.FinanceMonth
	var err error
	switch r.Method {
	case "GET":
		v, err = a.users.Finance(ctx, uid, month)
	case "PUT":
		var input struct {
			Revision *int64                     `json:"revision"`
			Goal     *int64                     `json:"goal"`
			Alert    *bool                      `json:"alert"`
			Payments []repository.PaymentRecord `json:"payments"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 160<<10))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || input.Goal == nil || input.Alert == nil || input.Revision == nil {
			http.Error(w, "invalid finance", 400)
			return
		}
		v = repository.FinanceMonth{Revision: *input.Revision, Goal: *input.Goal, Alert: *input.Alert, Payments: input.Payments}
		if !v.Valid() {
			http.Error(w, "invalid finance", 400)
			return
		}
		zone, e := a.users.GetTimezone(ctx, uid)
		if e != nil {
			http.Error(w, "timezone unavailable", 500)
			return
		}
		loc, e := timezone.Load(zone)
		if e != nil {
			http.Error(w, "timezone unavailable", 500)
			return
		}
		today := time.Now().In(loc).Format("2006-01-02")
		for _, p := range v.Payments {
			if p.Date > today {
				http.Error(w, "future payment", 400)
				return
			}
		}
		v, err = a.users.SaveFinance(ctx, uid, month, v)
	default:
		miniAppMethodNotAllowed(w, "GET, PUT")
		return
	}
	if errors.Is(err, repository.ErrFinanceChanged) {
		http.Error(w, "finance conflict", 409)
		return
	}
	if err != nil {
		http.Error(w, "finance unavailable", 500)
		return
	}
	miniAppJSON(w, 200, v)
}
