package main

import (
	"context"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"log"
	"tg_bot/internal/repository"
	"tg_bot/service"
	"time"
)

func runGoals(ctx context.Context, users *repository.UserRepository, engine service.DigestService, api *tgbotapi.BotAPI) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	var after int64
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		c, stop := context.WithTimeout(ctx, 10*time.Second)
		jobs, e := users.PendingGoals(c, time.Now(), after)
		stop()
		if e != nil {
			log.Printf("цели: выборка %T", e)
			timer.Reset(time.Minute)
			continue
		}
		for _, g := range jobs {
			if ctx.Err() != nil {
				return
			}
			after = g.ID
			c, stop = context.WithTimeout(ctx, 12*time.Second)
			text, err := engine.GoalMessage(c, g, time.Now())
			var ok bool
			if err == nil && text != "" {
				ok, err = users.ClaimGoal(c, g)
			}
			stop()
			if err != nil {
				log.Printf("цели: расчёт %T", err)
				continue
			}
			if !ok || ctx.Err() != nil {
				continue
			}
			if _, err = api.Send(tgbotapi.NewMessage(g.ID, text)); err != nil {
				log.Printf("цели: отправка %T", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(1100 * time.Millisecond):
			}
		}
		if len(jobs) < 100 {
			after = 0
			timer.Reset(5 * time.Minute)
		} else {
			timer.Reset(time.Second)
		}
	}
}
