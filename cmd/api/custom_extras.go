package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tg_bot/model"
	"tg_bot/service"
)

func extraProblem(w http.ResponseWriter, err error) {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		http.Error(w, "not found", 404)
	case errors.As(err, &pg) && pg.Code == "23505":
		http.Error(w, "already assigned", 409)
	case errors.As(err, &pg) && pg.Code == "23503":
		http.Error(w, "not found", 404)
	default:
		log.Printf("ошибка дополнительных работ: %T", err)
		http.Error(w, "extras unavailable", 500)
	}
}

func readExtraJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(target) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid payload", 400)
		return false
	}
	return true
}

func (a *miniAppAPI) customExtras(w http.ResponseWriter, r *http.Request) {
	owner := miniAppUser(r).ID
	if owner <= 0 {
		http.Error(w, "unauthorized", 401)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	isShift := r.URL.Path == "/api/miniapp/shift-extras"
	q := r.URL.Query()
	for key, v := range q {
		if len(v) != 1 || (key != "id" && !(isShift && key == "shift_id")) {
			http.Error(w, "invalid query", 400)
			return
		}
	}
	var id int64
	var shiftID int
	var err error
	if q.Has("id") {
		id, err = strconv.ParseInt(q.Get("id"), 10, 64)
		if err != nil || id <= 0 {
			http.Error(w, "invalid id", 400)
			return
		}
	}
	var shift *model.Shift
	if isShift {
		n, e := strconv.ParseInt(q.Get("shift_id"), 10, 32)
		if e != nil || n <= 0 {
			http.Error(w, "invalid shift", 400)
			return
		}
		shiftID = int(n)
		shift, err = a.shifts.GetShiftByID(ctx, shiftID, owner)
		if err != nil {
			extraProblem(w, err)
			return
		}
		if shift == nil {
			http.Error(w, "not found", 404)
			return
		}
	}
	switch {
	case r.Method == "GET" && id == 0:
		rows, e := a.extras.ExtraEntries(ctx, owner, shiftID)
		if e != nil {
			extraProblem(w, e)
			return
		}
		type item struct {
			model.ExtraEntry
			Pay int64 `json:"pay_kopecks"`
		}
		result := make([]item, 0, len(rows))
		for _, row := range rows {
			it := item{ExtraEntry: row}
			if shift != nil {
				it.Pay, err = service.ExtraKopecks(*shift, row.ExtraTerms)
				if err != nil {
					extraProblem(w, err)
					return
				}
			}
			result = append(result, it)
		}
		miniAppJSON(w, 200, result)
		return
	case (r.Method == "POST" && id == 0) || (r.Method == "PUT" && id > 0):
		var in struct {
			Terms    *model.ExtraTerms `json:"terms"`
			Template *string           `json:"template_id"`
		}
		if !readExtraJSON(w, r, &in) {
			return
		}
		if in.Terms != nil && in.Template == nil {
			if e := in.Terms.Validate(); e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			id, err = a.extras.SaveExtraTerms(ctx, owner, shiftID, id, *in.Terms)
		} else if in.Terms == nil && in.Template != nil && isShift && id == 0 {
			templateID, e := strconv.ParseInt(*in.Template, 10, 64)
			if e != nil || templateID <= 0 {
				http.Error(w, "invalid template", 400)
				return
			}
			id, err = a.extras.AttachTemplate(ctx, owner, shiftID, templateID)
		} else {
			http.Error(w, "invalid terms", 400)
			return
		}
	case !isShift && r.Method == "PATCH" && id > 0:
		var in struct {
			Active *bool `json:"active"`
		}
		if !readExtraJSON(w, r, &in) {
			return
		}
		if in.Active == nil {
			http.Error(w, "active required", 400)
			return
		}
		err = a.extras.ToggleTemplate(ctx, owner, id, *in.Active)
	case isShift && r.Method == "DELETE" && id > 0:
		err = a.extras.RemoveEntry(ctx, owner, shiftID, id)
	default:
		if isShift {
			miniAppMethodNotAllowed(w, "GET, POST, PUT, DELETE")
		} else {
			miniAppMethodNotAllowed(w, "GET, POST, PUT, PATCH")
		}
		return
	}
	if err != nil {
		extraProblem(w, err)
		return
	}
	miniAppJSON(w, 200, map[string]string{"id": strconv.FormatInt(id, 10)})
}
