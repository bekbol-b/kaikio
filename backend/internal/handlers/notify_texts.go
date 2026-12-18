package handlers

import (
	"fmt"
	"strings"
	"time"
)

// Telegram messages, in the reader's language: the client's booking language
// or the master's cabinet language.
var botTexts = map[string]map[string]string{
	"ru": {
		"chat_from_master": "Сообщение от мастера:\n«%s»\n\nОтветить: %s",
		"chat_from_client": "Сообщение от клиента\n%s\n\n«%s»\n\nОтветить: %s",
		"hello":            "Здравствуйте! Это бот Kaikio. Чтобы получать напоминания о записи, откройте страницу своей записи и нажмите «Напомнить в Telegram».",
		"bad_link":         "Ссылка устарела. Откройте страницу записи или кабинет и нажмите кнопку ещё раз.",
		"stopped":          "Уведомления отключены. Подключить снова можно со страницы записи.",
		"client_linked":    "Готово! Напомню о записи за сутки и за 2 часа.\n\n%s",
		"reminder":         "Напоминание о записи: %s в %s.\n\n%s",
		"master_moved":     "Ваша запись перенесена мастером на %s (было %s).%s\n\nПодтвердите время или выберите другое: %s",
		"master_cancel":    "Запись на %s отменена мастером.%s\n\nВыбрать другое время: %s",
		"master_linked":    "Готово! Сюда будут приходить новые записи, отмены и переносы.",
		"new_booking":      "Новая запись\n%s",
		"client_cancel":    "Клиент отменил запись\n%s",
		"client_moved":     "Клиент перенёс запись (было %s)\n%s",
		"client_accept":    "Клиент согласен с новым временем\n%s",
		"master_message":   "\nСообщение мастера: «%s»",
		"today":            "сегодня",
		"tomorrow":         "завтра",
		"open_booking":     "Запись: %s",
		"login_share":      "Вход в Kaikio. Нажмите «Поделиться номером» внизу: по номеру найдём ваши записи у всех мастеров.\n\nЕсли вы сами не нажимали «Войти» на сайте, ничего не отправляйте.",
		"login_button":     "Поделиться номером",
		"login_done":       "Готово, вы вошли. Вернитесь в браузер: там уже ваши записи.",
		"login_not_own":    "Нужен ваш собственный номер: нажмите кнопку «Поделиться номером» внизу.",
		"login_expired":    "Ссылка для входа устарела. Нажмите «Войти через Telegram» на сайте ещё раз.",
	},
	"ky": {
		"chat_from_master": "Чебердин билдирүүсү:\n«%s»\n\nЖооп берүү: %s",
		"chat_from_client": "Кардардын билдирүүсү\n%s\n\n«%s»\n\nЖооп берүү: %s",
		"hello":            "Саламатсызбы! Бул Kaikio боту. Жазылуу тууралуу эскертме алуу үчүн жазылууңуздун барагын ачып, «Telegram аркылуу эскертүү» баскычын басыңыз.",
		"bad_link":         "Шилтеменин мөөнөтү өтүп калган. Жазылуу барагын же кабинетти ачып, баскычты дагы бир жолу басыңыз.",
		"stopped":          "Билдирүүлөр өчүрүлдү. Кайра жазылуу барагынан туташтырсаңыз болот.",
		"client_linked":    "Даяр! Жазылуу тууралуу бир сутка жана 2 саат мурун эскертем.\n\n%s",
		"reminder":         "Жазылуу тууралуу эскертме: %s, саат %s.\n\n%s",
		"master_moved":     "Чебер жазылууңузду %s убактысына которду (мурун %s болчу).%s\n\nУбакытты ырастаңыз же башкасын тандаңыз: %s",
		"master_cancel":    "%s жазылууну чебер жокко чыгарды.%s\n\nБашка убакыт тандоо: %s",
		"master_linked":    "Даяр! Бул жерге жаңы жазылуулар, жокко чыгаруулар жана которуулар келет.",
		"new_booking":      "Жаңы жазылуу\n%s",
		"client_cancel":    "Кардар жазылууну жокко чыгарды\n%s",
		"client_moved":     "Кардар жазылууну которду (мурун %s болчу)\n%s",
		"client_accept":    "Кардар жаңы убакытка макул\n%s",
		"master_message":   "\nЧебердин билдирүүсү: «%s»",
		"today":            "бүгүн",
		"tomorrow":         "эртең",
		"open_booking":     "Жазылуу: %s",
		"login_share":      "Kaikio'го кирүү. Төмөндөгү «Номерди бөлүшүү» баскычын басыңыз: номер боюнча бардык чеберлердеги жазылууларыңызды табабыз.\n\nЭгер сайттан «Кирүү» баскычын өзүңүз баспасаңыз, эч нерсе жөнөтпөңүз.",
		"login_button":     "Номерди бөлүшүү",
		"login_done":       "Даяр, сиз кирдиңиз. Браузерге кайтыңыз: жазылууларыңыз ошол жерде.",
		"login_not_own":    "Өзүңүздүн номериңиз керек: төмөндөгү «Номерди бөлүшүү» баскычын басыңыз.",
		"login_expired":    "Кирүү шилтемесинин мөөнөтү өтүп калган. Сайттан «Telegram аркылуу кирүү» баскычын дагы бир жолу басыңыз.",
	},
	"en": {
		"chat_from_master": "Message from the master:\n“%s”\n\nReply: %s",
		"chat_from_client": "Message from a client\n%s\n\n“%s”\n\nReply: %s",
		"hello":            "Hi! This is the Kaikio bot. To get booking reminders, open your booking page and tap “Remind me in Telegram”.",
		"bad_link":         "This link has expired. Open your booking page or the cabinet and tap the button again.",
		"stopped":          "Notifications are off. You can turn them on again from your booking page.",
		"client_linked":    "Done! I'll remind you a day and 2 hours before your booking.\n\n%s",
		"reminder":         "Booking reminder: %s at %s.\n\n%s",
		"master_moved":     "The master moved your booking to %s (was %s).%s\n\nConfirm the time or pick another one: %s",
		"master_cancel":    "Your booking on %s was cancelled by the master.%s\n\nPick another time: %s",
		"master_linked":    "Done! New bookings, cancellations and changes will come here.",
		"new_booking":      "New booking\n%s",
		"client_cancel":    "A client cancelled\n%s",
		"client_moved":     "A client moved their booking (was %s)\n%s",
		"client_accept":    "A client accepted the new time\n%s",
		"master_message":   "\nMessage from the master: “%s”",
		"today":            "today",
		"tomorrow":         "tomorrow",
		"open_booking":     "Booking: %s",
		"login_share":      "Signing in to Kaikio. Tap “Share my number” below: we'll find your bookings with every master by this number.\n\nIf you didn't tap “Sign in” on the website yourself, don't send anything.",
		"login_button":     "Share my number",
		"login_done":       "Done, you're signed in. Go back to the browser: your bookings are there.",
		"login_not_own":    "We need your own number: tap “Share my number” below.",
		"login_expired":    "This sign-in link has expired. Tap “Sign in with Telegram” on the website again.",
	},
}

func botText(lang, key string, args ...any) string {
	texts, ok := botTexts[lang]
	if !ok {
		texts = botTexts["ru"]
	}
	if len(args) == 0 {
		return texts[key]
	}
	return fmt.Sprintf(texts[key], args...)
}

var (
	monthsRu = []string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"}
	monthsKy = []string{"январь", "февраль", "март", "апрель", "май", "июнь", "июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь"}
)

// fmtDay is "25 октября", "25-октябрь" or "25 October" in loc.
func fmtDay(t time.Time, loc *time.Location, lang string) string {
	t = t.In(loc)
	switch lang {
	case "ky":
		return fmt.Sprintf("%d-%s", t.Day(), monthsKy[t.Month()-1])
	case "en":
		return fmt.Sprintf("%d %s", t.Day(), t.Month())
	}
	return fmt.Sprintf("%d %s", t.Day(), monthsRu[t.Month()-1])
}

// fmtWhen is "25 октября, 14:00".
func fmtWhen(t time.Time, loc *time.Location, lang string) string {
	return fmtDay(t, loc, lang) + ", " + t.In(loc).Format("15:04")
}

// relDay is "сегодня", "завтра" or the date, as seen at now.
func relDay(t, now time.Time, loc *time.Location, lang string) string {
	y1, m1, d1 := now.In(loc).Date()
	y2, m2, d2 := t.In(loc).Date()
	switch time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC).Sub(time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)) {
	case 0:
		return botText(lang, "today")
	case 24 * time.Hour:
		return botText(lang, "tomorrow")
	}
	return fmtDay(t, loc, lang)
}

// lineJoin drops empty lines: "Бермет · Маникюр\n25 октября, 14:00\nЧуй 120".
func lineJoin(lines ...string) string {
	out := lines[:0]
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}
