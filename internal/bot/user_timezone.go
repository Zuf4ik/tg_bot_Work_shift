package bot

import (
	"context"
	"time"

	"tg_bot/internal/timezone"
)

func (b *Bot) getUserLocation(
	telegramID int64,
) (*time.Location, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	tz, err := b.userRepo.GetTimezone(ctx, telegramID)
	if err != nil {
		return nil, err
	}

	return timezone.Load(tz)
}
