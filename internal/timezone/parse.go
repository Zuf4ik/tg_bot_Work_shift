package timezone

import (
	"errors"
	"time"
)

func ParseShiftTime(value, tz string) (time.Time, error) {
	loc, err := Load(tz)
	if err != nil {
		return time.Time{}, err
	}

	const layout = "2006-01-02T15:04:05"

	parsed, err := time.ParseInLocation(layout, value, loc)
	if err != nil {
		return time.Time{}, err
	}

	if parsed.Format(layout) != value {
		return time.Time{}, errors.New(
			"несуществующее местное время",
		)
	}

	_, offset := parsed.Zone()
	zoneStart, zoneEnd := parsed.ZoneBounds()

	var nearby []time.Time

	if !zoneStart.IsZero() {
		nearby = append(nearby, zoneStart.Add(-time.Second))
	}

	if !zoneEnd.IsZero() {
		nearby = append(nearby, zoneEnd)
	}

	for _, point := range nearby {
		_, otherOffset := point.In(loc).Zone()

		if otherOffset == offset {
			continue
		}

		alternative := parsed.Add(
			time.Duration(offset-otherOffset) * time.Second,
		)

		if alternative.Format(layout) == value {
			return time.Time{}, errors.New(
				"неоднозначное местное время",
			)
		}
	}

	return parsed, nil
}
