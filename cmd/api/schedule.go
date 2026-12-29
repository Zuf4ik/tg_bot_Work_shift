package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"tg_bot/internal/repository"
	"tg_bot/model"
	"tg_bot/service"
)

type planChoice struct {
	Date string `json:"date"`
	Name string `json:"name"`
}
type planInput struct {
	Revision int64        `json:"revision"`
	Days     []planChoice `json:"days"`
	Review   string       `json:"review"`
}
type planLine struct {
	Date    string  `json:"date"`
	Hours   float64 `json:"hours"`
	Pay     int64   `json:"pay"`
	Blocked bool    `json:"blocked"`
	shift   model.Shift
	jobs    []int64
}
type planResult struct {
	Rows   []planLine           `json:"rows"`
	Zone   string               `json:"zone"`
	Review string               `json:"review"`
	Batch  repository.BatchInfo `json:"batch"`
}

var errPlanInput = errors.New("invalid schedule")
var errPlanRate = errors.New("missing hourly rate")

func validPlanDays(days []planChoice) bool {
	if len(days) < 1 || len(days) > 93 {
		return false
	}
	var first time.Time
	for i, d := range days {
		day, err := time.Parse("2006-01-02", d.Date)
		if err != nil || day.Year() < 2020 || day.Year() > 2036 || d.Name == "" {
			return false
		}
		if i == 0 {
			first = day
		} else if d.Date <= days[i-1].Date || day.Sub(first) > 92*24*time.Hour {
			return false
		}
	}
	return true
}

func scheduledShift(day string, t shiftTemplate, uid int64, zone string, rate float64) (model.Shift, error) {
	endDay := day
	if t.End <= t.Start {
		v, err := time.Parse("2006-01-02", day)
		if err != nil {
			return model.Shift{}, errPlanInput
		}
		endDay = v.AddDate(0, 0, 1).Format("2006-01-02")
	}
	start, e := parseShiftTimeInTimezone(day+"T"+t.Start+":00", zone)
	end, f := parseShiftTimeInTimezone(endDay+"T"+t.End+":00", zone)
	s := model.Shift{TelegramID: uid, Timezone: zone, StartTime: start, EndTime: end, HourlyRate: rate, Break: time.Duration(t.Minutes) * time.Minute}
	if e != nil || f != nil || service.ValidateShift(s) != nil {
		return s, errPlanInput
	}
	return s, nil
}

func buildSchedule(p *repository.ScheduleTx, uid int64, in planInput, out *planResult) error {
	if p.Revision != in.Revision {
		return repository.ErrScheduleChanged
	}
	if service.ValidateHourlyRate(p.Rate) != nil || p.Rate <= 0 {
		return errPlanRate
	}
	var templates []shiftTemplate
	if err := json.Unmarshal(p.Templates, &templates); err != nil {
		return err
	}
	if _, ok := (templateSet{Items: templates}).validate(); !ok {
		return repository.ErrScheduleChanged
	}
	byName := map[string]shiftTemplate{}
	for _, t := range templates {
		byName[t.Name] = t
	}
	bands := map[string]string{}
	jobs := map[int64]model.ExtraTerms{}
	out.Zone = p.Zone
	var lastEnd time.Time
	for _, d := range in.Days {
		t, ok := byName[d.Name]
		if !ok {
			return repository.ErrScheduleChanged
		}
		s, err := scheduledShift(d.Date, t, uid, p.Zone, p.Rate)
		if err != nil {
			return err
		}
		busy, err := p.Occupied(s.StartTime, s.EndTime)
		if err != nil {
			return err
		}
		busy = busy || s.StartTime.Before(lastEnd)
		if !busy {
			lastEnd = s.EndTime
		}
		month := d.Date[:7]
		if _, ok := bands[month]; !ok {
			bands[month], err = p.Bands(month)
			if err != nil {
				return err
			}
		}
		s.PayBands = bands[month]
		base, err := service.CalculateSalary(s)
		if err != nil {
			return err
		}
		row := planLine{Date: d.Date, Blocked: busy, shift: s, Pay: int64(math.Round(base*100 + 1e-8))}
		row.Hours, err = service.CalculateHours(s)
		if err != nil {
			return err
		}
		row.jobs, _ = templateIDs(t.Extras)
		for _, id := range row.jobs {
			job, ok := jobs[id]
			if !ok {
				job, err = p.Job(id)
				if err != nil {
					return err
				}
				jobs[id] = job
			}
			amount, e := service.ExtraKopecks(s, job)
			if e != nil {
				return e
			}
			row.Pay += amount
		}
		out.Rows = append(out.Rows, row)
	}
	// Сверяем исходные условия, состав дней и найденные пересечения перед вставкой.
	data, err := json.Marshal([]any{uid, in.Revision, in.Days, p.Zone, p.Rate, jobs, bands, out.Rows})
	if err != nil {
		return err
	}
	out.Review = fmt.Sprintf("%x", sha256.Sum256(data))
	if in.Review == "" {
		return nil
	}
	if out.Review != in.Review {
		return repository.ErrScheduleChanged
	}
	var ids []int32
	var first, last string
	for _, row := range out.Rows {
		if row.Blocked {
			continue
		}
		id, e := p.Add(row.shift, row.jobs)
		if e != nil {
			return e
		}
		if len(ids) == 0 {
			first = row.Date
		}
		last = row.Date
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return repository.ErrScheduleChanged
	}
	out.Batch, err = p.Remember(ids, first, last)
	return err
}

func scheduleProblem(w http.ResponseWriter, err error) {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, errPlanInput):
		http.Error(w, "invalid schedule", 400)
	case errors.Is(err, errPlanRate):
		http.Error(w, "hourly rate", 409)
	case errors.Is(err, repository.ErrScheduleChanged), errors.As(err, &pg) && (pg.Code == "40001" || pg.Code == "23P01" || pg.Code == "40P01" || pg.Code == "23503" || pg.Code == "23505"):
		http.Error(w, "schedule changed", 409)
	default:
		log.Printf("ошибка графика: %T", err)
		http.Error(w, "schedule unavailable", 500)
	}
}

func (a *miniAppAPI) schedule(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	uid := miniAppUser(r).ID
	if uid <= 0 {
		http.Error(w, "unauthorized", 401)
		return
	}
	if r.URL.RawQuery != "" {
		scheduleProblem(w, errPlanInput)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()
	read := func(v any) bool {
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
		d.DisallowUnknownFields()
		return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
	}
	switch r.Method {
	case "GET":
		info, err := a.extras.LastBatch(ctx, uid)
		if err != nil {
			scheduleProblem(w, err)
			return
		}
		miniAppJSON(w, 200, info)
	case "DELETE":
		var body struct {
			Ticket string `json:"ticket"`
		}
		if !read(&body) || len(body.Ticket) != 36 {
			scheduleProblem(w, errPlanInput)
			return
		}
		if err := a.extras.UndoBatch(ctx, uid, body.Ticket); err != nil {
			scheduleProblem(w, err)
			return
		}
		w.WriteHeader(204)
	case "POST", "PUT":
		var in planInput
		save := r.Method == "POST"
		if !read(&in) || !validPlanDays(in.Days) || in.Revision < 1 || (save && len(in.Review) != 64) || (!save && in.Review != "") {
			scheduleProblem(w, errPlanInput)
			return
		}
		var result planResult
		err := a.extras.Schedule(ctx, uid, save, func(p *repository.ScheduleTx) error { return buildSchedule(p, uid, in, &result) })
		if err != nil {
			scheduleProblem(w, err)
			return
		}
		if save {
			miniAppJSON(w, 201, result)
		} else {
			miniAppJSON(w, 200, result)
		}
	default:
		miniAppMethodNotAllowed(w, "GET, PUT, POST, DELETE")
	}
}
