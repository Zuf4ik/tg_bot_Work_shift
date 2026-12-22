package bot

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	"tg_bot/internal/timezone"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *Bot) handleShiftCalendarCallback(callback *tgbotapi.CallbackQuery) {
	if callback.Message == nil {
		b.answerCallback(callback.ID, "Сообщение недоступно")
		return
	}

	chatID := callback.Message.Chat.ID
	messageID := callback.Message.MessageID

	if !b.isActiveInlineMessage(chatID, messageID) {
		b.answerCallback(callback.ID, "Календарь устарел")
		return
	}

	if callback.From == nil || callback.From.ID != chatID {
		b.answerCallback(callback.ID, "Нет доступа")
		return
	}

	data := callback.Data
	mode := CalendarModeShifts

	switch {
	case strings.HasPrefix(data, "calendar:extras:"):
		mode = CalendarModeExtras
		data = "calendar:" +
			strings.TrimPrefix(data, "calendar:extras:")

	case strings.HasPrefix(data, "calendar:add:day:"),
		strings.HasPrefix(data, "calendar:add:month:"):
		mode = CalendarModeAdd
		data = "calendar:" +
			strings.TrimPrefix(data, "calendar:add:")

	case strings.HasPrefix(data, "calendar:edit:"):
		mode = CalendarModeEdit
		data = "calendar:" +
			strings.TrimPrefix(data, "calendar:edit:")

	case strings.HasPrefix(data, "calendar:delete:"):
		mode = CalendarModeDelete
		data = "calendar:" +
			strings.TrimPrefix(data, "calendar:delete:")

	case strings.HasPrefix(data, "calendar:shifts:"):
		mode = CalendarModeShifts
		data = "calendar:" +
			strings.TrimPrefix(data, "calendar:shifts:")
	}

	if data == "calendar:noop" {
		b.answerCallback(callback.ID, "")
		return
	}

	// Дополнительные работы.
	if strings.HasPrefix(data, "calendar:extra:") {
		shiftIDText := strings.TrimPrefix(
			data,
			"calendar:extra:",
		)

		shiftID, err := strconv.Atoi(shiftIDText)
		if err != nil || shiftID <= 0 {
			b.answerCallback(callback.ID, "Некорректный ID смены")
			return
		}

		b.answerCallback(callback.ID, "")
		b.handleExtraShift(callback, shiftID)
		return
	}

	// Открытие карточки смены.
	if strings.HasPrefix(data, "calendar:shift:") {
		shiftIDText := strings.TrimPrefix(
			data,
			"calendar:shift:",
		)

		shiftID, err := strconv.Atoi(shiftIDText)
		if err != nil || shiftID <= 0 {
			b.answerCallback(callback.ID, "Некорректный ID смены")
			return
		}

		shift, err := b.shiftService.GetShiftByID(
			context.Background(),
			shiftID,
			callback.From.ID,
		)
		if err != nil || shift == nil {
			b.answerCallback(callback.ID, "Смена не найдена")
			return
		}

		// Используем сохранённый часовой пояс смены.
		loc, err := timezone.Load(shift.Timezone)
		if err != nil {
			log.Println("ошибка загрузки часового пояса:", err)
			b.answerCallback(callback.ID, "Ошибка обработки времени")
			return
		}

		start := shift.StartTime.In(loc)
		text := formatCalendarShift(*shift, loc)

		keyboard := buildCalendarShiftKeyboard(
			shiftID,
			start,
		)

		edit := tgbotapi.NewEditMessageText(
			chatID,
			messageID,
			text,
		)
		edit.ReplyMarkup = &keyboard

		if _, err := b.api.Send(edit); err != nil {
			log.Println("ошибка открытия карточки смены:", err)
			b.answerCallback(callback.ID, "Ошибка открытия смены")
			return
		}

		b.answerCallback(callback.ID, "")
		return
	}

	// Открытие выбранного календарного дня.
	if strings.HasPrefix(data, "calendar:day:") {
		dateText := strings.TrimPrefix(
			data,
			"calendar:day:",
		)

		date, err := time.Parse("2006-01-02", dateText)
		if err != nil || date.Year() < 2020 || date.Year() > 2036 {
			b.answerCallback(callback.ID, "Некорректная дата")
			return
		}

		text, err := b.buildCalendarDayText(chatID, date)
		if err != nil {
			log.Println("ошибка получения смен за день:", err)
			b.answerCallback(callback.ID, "Ошибка загрузки смен")
			return
		}

		dayStart := date
		dayEnd := dayStart.AddDate(0, 0, 1)

		shifts, err := b.shiftService.GetShiftsByLocalDates(
			context.Background(),
			chatID,
			dayStart,
			dayEnd,
		)
		if err != nil {
			log.Println("ошибка получения смен:", err)
			b.answerCallback(callback.ID, "Не удалось загрузить смены")
			return
		}

		keyboard := buildCalendarDayKeyboardForMode(
			date,
			shifts,
			mode,
		)

		edit := tgbotapi.NewEditMessageText(
			chatID,
			messageID,
			text,
		)
		edit.ReplyMarkup = &keyboard

		if _, err := b.api.Send(edit); err != nil {
			log.Println("ошибка обновления календаря:", err)
			b.answerCallback(callback.ID, "Не удалось показать смены")
			return
		}

		b.answerCallback(callback.ID, "")
		return
	}

	// Добавление смены за выбранную дату.
	if strings.HasPrefix(data, "calendar:add:") {
		dateText := strings.TrimPrefix(
			data,
			"calendar:add:",
		)

		date, err := time.Parse("2006-01-02", dateText)
		if err != nil || date.Year() < 2020 || date.Year() > 2036 {
			b.answerCallback(callback.ID, "Некорректная дата")
			return
		}

		b.resetUserFlow(chatID)

		b.userStates[chatID] = &UserState{
			Step:      "waiting_start_time",
			StartTime: startOfShiftDay(date),
		}

		msg := tgbotapi.NewMessage(
			chatID,
			"➕ Добавление смены\n\n"+
				"📅 Дата: "+date.Format("02.01.2006")+
				"\n\nВведи время начала смены в формате ЧЧ:ММ.",
		)

		if _, err := b.api.Send(msg); err != nil {
			log.Println("ошибка начала добавления смены:", err)
			delete(b.userStates, chatID)
			b.answerCallback(callback.ID, "Ошибка отправки сообщения")
			return
		}

		b.answerCallback(callback.ID, "")
		return
	}

	// Переключение календарного месяца.
	if !strings.HasPrefix(data, "calendar:month:") {
		b.answerCallback(callback.ID, "Неизвестная команда")
		return
	}

	monthText := strings.TrimPrefix(
		data,
		"calendar:month:",
	)

	month, err := time.Parse("2006-01", monthText)
	if err != nil || month.Year() < 2020 || month.Year() > 2036 {
		b.answerCallback(callback.ID, "Некорректный месяц")
		return
	}

	ctx := context.Background()

	monthStart := calendarMonthStart(month)
	monthEnd := monthStart.AddDate(0, 1, 0)

	// Получаем смены по их сохранённым местным датам.
	shifts, err := b.shiftService.GetShiftsByLocalDates(
		ctx,
		chatID,
		monthStart,
		monthEnd,
	)
	if err != nil {
		log.Println("ошибка загрузки смен:", err)
		b.answerCallback(callback.ID, "Не удалось загрузить смены")
		return
	}

	stats, err := b.calculateCalendarMonthStats(
		ctx,
		callback.From.ID,
		month,
		shifts,
	)
	if err != nil {
		log.Println("ошибка расчёта статистики:", err)
		b.answerCallback(callback.ID, "Ошибка расчёта статистики")
		return
	}

	busyDays := calendarBusyDaysFromShifts(shifts, month)

	keyboard := buildShiftCalendarForMode(
		month,
		busyDays,
		mode,
	)

	edit := tgbotapi.NewEditMessageText(
		chatID,
		messageID,
		calendarMonthSummary(month, stats),
	)

	edit.ReplyMarkup = &keyboard

	if _, err := b.api.Send(edit); err != nil {
		log.Println("ошибка обновления календаря:", err)
		b.answerCallback(callback.ID, "Ошибка обновления календаря")
		return
	}

	b.answerCallback(callback.ID, "")
}
