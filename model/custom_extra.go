package model

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Денежные поля в копейках, количество в тысячных, процент в сотых.
// Нулевое необязательное число означает отсутствие значения.
type ExtraTerms struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Amount   int64  `json:"amount_kopecks"`
	Minutes  int64  `json:"minutes"`
	Rate     int64  `json:"rate_kopecks"`
	Quantity int64  `json:"quantity_milli"`
	Unit     string `json:"unit"`
	Percent  int64  `json:"percent_bp"`
	Note     string `json:"note"`
}

type ExtraEntry struct {
	ExtraTerms
	ID         int64 `json:"id,string"`
	TemplateID int64 `json:"template_id,string"`
	Active     bool  `json:"active"`
}

func (x *ExtraTerms) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	x.Unit = strings.TrimSpace(x.Unit)
	x.Note = strings.TrimSpace(x.Note)
	valid := func(s string, n int, multiline bool) bool {
		if !utf8.ValidString(s) || utf8.RuneCountInString(s) > n {
			return false
		}
		for _, c := range s {
			if unicode.IsControl(c) && !(multiline && (c == '\n' || c == '\r' || c == '\t')) {
				return false
			}
		}
		return true
	}
	if x.Name == "" || !valid(x.Name, 80, false) || !valid(x.Unit, 20, false) || !valid(x.Note, 500, true) {
		return errors.New("проверьте название, единицу измерения и комментарий")
	}
	if x.Amount < 0 || x.Amount > 10000000 || x.Minutes < 0 || x.Minutes > 1440 ||
		x.Rate < 0 || x.Rate > 1000000 || x.Quantity < 0 || x.Quantity > 10000000 ||
		x.Percent < 0 || x.Percent > 100000 {
		return errors.New("недопустимое значение доплаты")
	}
	ok := false
	switch x.Kind {
	case "fixed_amount":
		ok = x.Amount > 0 && x.Quantity == 0 && x.Rate == 0 && x.Unit == "" && x.Percent == 0
	case "paid_minutes":
		ok = x.Minutes > 0 && x.Quantity == 0 && x.Amount == 0 && x.Unit == "" && x.Percent == 0
	case "unit_price":
		ok = x.Amount > 0 && x.Quantity > 0 && x.Rate == 0 && x.Percent == 0
	case "base_percent":
		ok = x.Percent > 0 && x.Amount == 0 && x.Rate == 0 && x.Quantity == 0 && x.Unit == ""
	}
	if !ok {
		return errors.New("параметры работы не соответствуют способу оплаты")
	}
	return nil
}
