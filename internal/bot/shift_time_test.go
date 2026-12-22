package bot

import (
	"testing"
	"time"

	"tg_bot/internal/timezone"
)

func TestShiftEndTime(t *testing.T) {
	tests := []struct {
		name      string
		zone      string
		start     string
		end       string
		wantEnd   string
		wantHours float64
		wantError bool
	}{
		{
			name:      "Обычная ночная смена",
			zone:      "Asia/Yekaterinburg",
			start:     "2026-12-22T22:00:00",
			end:       "07:00",
			wantEnd:   "2026-12-23T07:00:00",
			wantHours: 9,
		},
		{
			name:      "Переход на летнее время",
			zone:      "Europe/Berlin",
			start:     "2026-03-28T22:00:00",
			end:       "07:00",
			wantEnd:   "2026-03-29T07:00:00",
			wantHours: 8,
		},
		{
			name:      "Переход на зимнее время",
			zone:      "Europe/Berlin",
			start:     "2026-10-24T22:00:00",
			end:       "07:00",
			wantEnd:   "2026-10-25T07:00:00",
			wantHours: 10,
		},
		{
			name:      "Несуществующее время",
			zone:      "Europe/Berlin",
			start:     "2026-03-28T22:00:00",
			end:       "02:30",
			wantError: true,
		},
		{
			name:      "Неоднозначное время",
			zone:      "Europe/Berlin",
			start:     "2026-10-24T22:00:00",
			end:       "02:30",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, err := timezone.ParseShiftTime(
				tt.start, tt.zone,
			)
			if err != nil {
				t.Fatal(err)
			}

			clock, err := time.Parse("15:04", tt.end)
			if err != nil {
				t.Fatal(err)
			}

			end, err := shiftEndTime(start, clock)

			if tt.wantError {
				if err == nil {
					t.Fatal("ожидалась ошибка")
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if got := end.Format("2006-01-02T15:04:05"); got != tt.wantEnd {
				t.Errorf("ожидалось %s, получено %s", tt.wantEnd, got)
			}

			if got := end.Sub(start).Hours(); got != tt.wantHours {
				t.Errorf("ожидалось %.2f часов, получено %.2f", tt.wantHours, got)
			}
		})
	}
}
