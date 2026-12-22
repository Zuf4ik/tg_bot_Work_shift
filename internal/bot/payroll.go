package bot

import (
	"fmt"
	"tg_bot/service"
)

func monthlyPayText(p *service.PayReport) string {
	t := p.Actual
	text := fmt.Sprintf("\n\n📊 Начисления за месяц\nОсновная оплата: %.2f ₽\nПочасовые надбавки: %.2f ₽\nДополнительные работы: %.2f ₽\nПереработка: %.2f ₽\nПремии: %.2f ₽\nРайонная надбавка: %.2f ₽\nИтого: %.2f ₽\nС учётом плана: %.2f ₽", float64(t.Base)/100, float64(t.Bands)/100, float64(t.Extras)/100, float64(t.Overtime)/100, float64(t.Awards)/100, float64(t.Region)/100, float64(t.Total)/100, float64(p.Forecast.Total)/100)
	if t.Withheld > 0 || p.Forecast.Withheld > 0 {
		text += fmt.Sprintf("\nПосле удержаний ≈ %.2f ₽ / с планом ≈ %.2f ₽", float64(t.Net)/100, float64(p.Forecast.Net)/100)
	}
	if p.Norm == 0 {
		text += "\nНорма не указана. Расчёты, зависящие от неё, пропущены."
	} else {
		text += fmt.Sprintf("\nНорма: %.2f ч", float64(p.Norm)/60)
	}
	return text
}
