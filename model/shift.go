package model

import (
	"tg_bot/internal/timezone"
	"time"
)

type Shift struct {
	PayBands string `json:"-"`

	ID         int
	TelegramID int64
	StartTime  time.Time
	EndTime    time.Time
	Break      time.Duration
	HourlyRate float64
	Timezone   string
}

func (s Shift) InStoredTimezone() (Shift, error) {
	if s.Timezone == "" {
		return s, nil
	}

	loc, err := timezone.Load(s.Timezone)
	if err != nil {
		return s, err
	}

	s.StartTime = s.StartTime.In(loc)
	s.EndTime = s.EndTime.In(loc)

	return s, nil
}
