package timezone

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
)

const Default = "Asia/Yekaterinburg"

func Load(name string) (*time.Location, error) {
	if name == "" ||
		name == "Local" ||
		len(name) > 128 ||
		name != strings.TrimSpace(name) {
		return nil, fmt.Errorf("некорректный часовой пояс")
	}

	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf(
			"неизвестный часовой пояс: %w",
			err,
		)
	}

	return loc, nil
}
