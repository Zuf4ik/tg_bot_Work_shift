package service

import (
	"context"
	"fmt"
	"tg_bot/internal/repository"
	"time"
)

// Цель относится к начисленной сумме до удержаний, независимо от полученных выплат.
func (d DigestService) GoalMessage(ctx context.Context, g repository.GoalCheck, now time.Time) (string, error) {
	first, err := time.Parse("2006-01", g.Month)
	if err != nil {
		return "", err
	}
	actual, _, err := d.period(ctx, g.ID, first, first.AddDate(0, 1, 0), now, true)
	if err != nil || actual.Total < g.Goal || g.Goal <= 0 {
		return "", err
	}
	return fmt.Sprintf("🎯 Цель за %s достигнута!\nНачислено %s при цели %s.", first.Format("01.2006"), reportMoney(actual.Total), reportMoney(g.Goal)), nil
}
