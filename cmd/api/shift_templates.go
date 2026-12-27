package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"tg_bot/internal/repository"
	"time"
	"unicode"
	"unicode/utf8"
)

type shiftTemplate struct {
	Name    string   `json:"name"`
	Start   string   `json:"start"`
	End     string   `json:"end"`
	Minutes int      `json:"minutes"`
	Color   string   `json:"color"`
	Icon    string   `json:"icon"`
	Extras  []string `json:"extras"`
}
type templateSet struct {
	Revision int64           `json:"revision"`
	Items    []shiftTemplate `json:"items"`
}

func templateIDs(raw []string) ([]int64, bool) {
	if len(raw) > 12 {
		return nil, false
	}
	seen := map[int64]bool{}
	ids := make([]int64, 0, len(raw))
	for _, s := range raw {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil || id <= 0 || strconv.FormatInt(id, 10) != s || seen[id] {
			return nil, false
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, true
}

func (v templateSet) validate() ([]int64, bool) {
	if v.Items == nil || len(v.Items) > 100 || v.Revision < 0 {
		return nil, false
	}
	names := map[string]bool{}
	all := map[int64]bool{}
	for i := range v.Items {
		p := &v.Items[i]
		p.Name = strings.TrimSpace(p.Name)
		k := strings.ToLower(p.Name)
		if k == "" || names[k] || utf8.RuneCountInString(k) > 40 || strings.IndexFunc(k, unicode.IsControl) >= 0 {
			return nil, false
		}
		names[k] = true
		switch p.Icon {
		case "sun", "moon", "clock", "coffee", "award":
		default:
			return nil, false
		}
		switch p.Color {
		case "mint", "violet", "gold", "blue", "rose":
		default:
			return nil, false
		}
		a, e := time.Parse("15:04", p.Start)
		b, f := time.Parse("15:04", p.End)
		if e != nil || f != nil || len(p.Start) != 5 || len(p.End) != 5 {
			return nil, false
		}
		d := int(b.Sub(a) / time.Minute)
		if d <= 0 {
			d += 1440
		}
		if p.Minutes < 0 || p.Minutes > 360 || p.Minutes >= d {
			return nil, false
		}
		ids, ok := templateIDs(p.Extras)
		if !ok {
			return nil, false
		}
		if p.Extras == nil {
			p.Extras = []string{}
		}
		for _, id := range ids {
			all[id] = true
		}
	}
	result := make([]int64, 0, len(all))
	for id := range all {
		result = append(result, id)
	}
	return result, true
}

func (a *miniAppAPI) shiftTemplates(w http.ResponseWriter, r *http.Request) {
	uid := miniAppUser(r).ID
	w.Header().Set("Cache-Control", "private, no-store")
	if uid <= 0 {
		http.Error(w, "unauthorized", 401)
		return
	}
	if r.URL.RawQuery != "" {
		http.Error(w, "unexpected query", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	switch r.Method {
	case "GET":
		rev, data, err := a.extras.ReadTemplates(ctx, uid)
		if err != nil {
			extraProblem(w, err)
			return
		}
		miniAppJSON(w, 200, map[string]any{"revision": rev, "items": json.RawMessage(data)})
	case "PUT":
		var v templateSet
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
		dec.DisallowUnknownFields()
		if dec.Decode(&v) != nil || dec.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid templates", 400)
			return
		}
		ids, ok := v.validate()
		if !ok {
			http.Error(w, "invalid templates", 400)
			return
		}
		data, err := json.Marshal(v.Items)
		if err != nil {
			extraProblem(w, err)
			return
		}
		v.Revision, err = a.extras.WriteTemplates(ctx, uid, v.Revision, data, ids)
		if errors.Is(err, repository.ErrTemplateConflict) {
			http.Error(w, "template conflict", 409)
			return
		}
		if err != nil {
			extraProblem(w, err)
			return
		}
		miniAppJSON(w, 200, v)
	default:
		miniAppMethodNotAllowed(w, "GET, PUT")
	}
}
