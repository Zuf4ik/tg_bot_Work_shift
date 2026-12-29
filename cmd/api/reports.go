package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"tg_bot/internal/repository"
	"tg_bot/internal/timezone"
	"tg_bot/service"
)

func (a *miniAppAPI) reportSettings(w http.ResponseWriter, r *http.Request) {
	uid := miniAppUser(r).ID
	if uid <= 0 {
		http.Error(w, "unauthorized", 401)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	if r.URL.RawQuery != "" {
		q := r.URL.Query()
		kind := q.Get("preview")
		if r.Method != "GET" || len(q) != 1 || len(q["preview"]) != 1 || (kind != "week" && kind != "month") {
			http.Error(w, "invalid preview", 400)
			return
		}
		zone, err := a.users.GetTimezone(ctx, uid)
		if err != nil {
			http.Error(w, "timezone unavailable", 500)
			return
		}
		loc, err := timezone.Load(zone)
		if err != nil {
			http.Error(w, "timezone unavailable", 500)
			return
		}
		now := time.Now().In(loc)
		engine := service.DigestService{Shifts: a.shifts, Extra: a.extras}
		text, err := engine.Text(ctx, uid, kind, service.ReportEnd(now, kind), now)
		if err != nil {
			http.Error(w, "report unavailable", 500)
			return
		}
		miniAppJSON(w, 200, map[string]string{"text": text})
		return
	}
	var v repository.ReportSettings
	var err error
	switch r.Method {
	case "GET":
		v, err = a.users.ReportSettings(ctx, uid)
	case "PUT":
		var in struct {
			Weekly    *bool  `json:"weekly"`
			Monthly   *bool  `json:"monthly"`
			WeekDay   *int   `json:"weekDay"`
			MonthDay  *int   `json:"monthDay"`
			WeekHour  *int   `json:"weekHour"`
			MonthHour *int   `json:"monthHour"`
			Revision  *int64 `json:"revision"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
		dec.DisallowUnknownFields()
		if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || in.Weekly == nil || in.Monthly == nil || in.WeekDay == nil || in.MonthDay == nil || in.WeekHour == nil || in.MonthHour == nil || in.Revision == nil {
			http.Error(w, "invalid settings", 400)
			return
		}
		v = repository.ReportSettings{Weekly: *in.Weekly, Monthly: *in.Monthly, WeekDay: *in.WeekDay, MonthDay: *in.MonthDay, WeekHour: *in.WeekHour, MonthHour: *in.MonthHour, Revision: *in.Revision}
		if !v.Valid() {
			http.Error(w, "invalid settings", 400)
			return
		}
		v, err = a.users.SaveReports(ctx, uid, v)
	default:
		miniAppMethodNotAllowed(w, "GET, PUT")
		return
	}
	if errors.Is(err, repository.ErrReportChanged) {
		http.Error(w, "report conflict", 409)
		return
	}
	if err != nil {
		http.Error(w, "reports unavailable", 500)
		return
	}
	miniAppJSON(w, 200, v)
}
