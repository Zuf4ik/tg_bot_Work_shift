package main

import (
	"context"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"log"
	"tg_bot/internal/repository"
	"tg_bot/service"
	"time"
)

func runReports(ctx context.Context, users *repository.UserRepository, engine service.DigestService, api *tgbotapi.BotAPI) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		c, stop := context.WithTimeout(ctx, 10*time.Second)
		jobs, err := users.DueReports(c, time.Now(), 0)
		stop()
		if err != nil {
			log.Printf("отчёты: выборка %T", err)
		}
		for _, job := range jobs {
			if ctx.Err() != nil {
				return
			}
			end, e := time.Parse("2006-01-02", job.End)
			if e != nil || time.Since(job.Due) >= 6*time.Hour {
				continue
			}
			c, stop = context.WithTimeout(ctx, 15*time.Second)
			text, e := engine.Text(c, job.Owner, job.Kind, end, time.Now())
			if e != nil {
				stop()
				log.Printf("отчёты: расчёт %T", e)
				continue
			}
			ok, e := users.ClaimReport(c, job)
			stop()
			if e != nil {
				log.Printf("отчёты: резервирование %T", e)
				continue
			}
			if !ok || ctx.Err() != nil {
				continue
			}
			if _, e = api.Send(tgbotapi.NewMessage(job.Owner, text)); e != nil {
				log.Printf("отчёты: отправка %T", e)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(1100 * time.Millisecond):
			}
		}
		timer.Reset(time.Minute)
	}
}
