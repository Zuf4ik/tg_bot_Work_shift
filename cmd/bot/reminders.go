package main

import (
	"context"
	"fmt"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"tg_bot/internal/repository"
	"tg_bot/internal/timezone"
)

func noticeMessage(n repository.ShiftNotice) (string, error) {
	loc, err := timezone.Load(n.Zone)
	if err != nil {
		return "", err
	}
	title := "Скоро начало смены"
	switch n.Kind {
	case "evening":
		title = "Завтра на смену"
	case "finish":
		title = "Смена завершилась"
	}
	return fmt.Sprintf("%s\n%s — %s\n%s", title, n.Start.In(loc).Format("02.01 15:04"), n.End.In(loc).Format("02.01 15:04"), n.Zone), nil
}

func runNotices(ctx context.Context, repo *repository.UserRepository, api *tgbotapi.BotAPI) {
	wait := time.NewTimer(0)
	defer wait.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-wait.C:
		}
		c, cancel := context.WithTimeout(ctx, 5*time.Second)
		n, err := repo.ClaimNotice(c, time.Now())
		cancel()
		delay := 20 * time.Second
		if err != nil {
			log.Printf("напоминания: ошибка выборки %T", err)
			delay = time.Minute
		} else if n != nil {
			delay = 1100 * time.Millisecond
			text, e := noticeMessage(*n)
			if e == nil && ctx.Err() == nil {
				_, e = api.Send(tgbotapi.NewMessage(n.Owner, text))
			}
			if e != nil {
				log.Printf("напоминания: ошибка отправки %T", e)
			}
		}
		wait.Reset(delay)
	}
}
