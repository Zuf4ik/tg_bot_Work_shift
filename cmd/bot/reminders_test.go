package main

import (
	"strings"
	"testing"
	"tg_bot/internal/repository"
	"time"
)

func TestNoticeMessage(t *testing.T) {
	start := time.Date(2026, 12, 31, 17, 0, 0, 0, time.UTC)
	n := repository.ShiftNotice{Start: start, End: start.Add(9 * time.Hour), Zone: "Asia/Yekaterinburg"}
	for k, v := range map[string]string{"before": "Скоро", "evening": "Завтра", "finish": "Смена завершилась"} {
		n.Kind = k
		s, err := noticeMessage(n)
		if err != nil || !strings.HasPrefix(s, v) || !strings.Contains(s, "31.12 22:00 — 01.01 07:00") {
			t.Fatal(s, err)
		}
	}
}
