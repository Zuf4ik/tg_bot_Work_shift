package service

import (
	"strings"
	"testing"
	"time"
)

func TestDigestBoundaries(t *testing.T) {
	zone := time.FixedZone("local", 5*3600)
	for _, x := range []struct{ day, kind, first, end string }{
		{"2027-01-01", "week", "2026-12-21", "2026-12-28"},
		{"2027-01-04", "week", "2026-12-28", "2027-01-04"},
		{"2028-03-01", "month", "2028-02-01", "2028-03-01"},
		{"2027-01-01", "month", "2026-12-01", "2027-01-01"},
	} {
		now, _ := time.ParseInLocation("2006-01-02", x.day, zone)
		end := ReportEnd(now, x.kind)
		first := reportStart(end, x.kind)
		if first.Format("2006-01-02") != x.first || end.Format("2006-01-02") != x.end {
			t.Fatal(x, first, end)
		}
	}
}

func TestDigestMoney(t *testing.T) {
	if reportMoney(-123456789) != "−1 234 567,89 ₽" {
		t.Fatal(reportMoney(-123456789))
	}
	end := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	text := digestText("month", end.AddDate(0, -1, 0), end, PayTotals{Count: 1, Base: 200000, Awards: 50000, Total: 250000}, PayTotals{}, 9600, 480)
	for _, v := range []string{"2 500 ₽", "500 ₽", "152 ч 00 мин"} {
		if !strings.Contains(text, v) {
			t.Fatal(text)
		}
	}
	if strings.Contains(text, "%") {
		t.Fatal("нельзя делить на ноль")
	}
}
