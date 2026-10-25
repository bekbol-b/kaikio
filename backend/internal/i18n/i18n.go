// Package i18n holds API messages in Kyrgyz, Russian and English and picks
// the request's language.
package i18n

import (
	"net/http"
	"strings"
)

const Default = "ru"

var Supported = []string{"ky", "ru", "en"}

func IsSupported(lang string) bool {
	for _, l := range Supported {
		if l == lang {
			return true
		}
	}
	return false
}

// FromRequest reads the language from ?lang=, the X-Lang header, then
// Accept-Language, falling back to Russian.
func FromRequest(r *http.Request) string {
	if l := normalize(r.URL.Query().Get("lang")); l != "" {
		return l
	}
	if l := normalize(r.Header.Get("X-Lang")); l != "" {
		return l
	}
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag := strings.TrimSpace(strings.SplitN(part, ";", 2)[0])
		if l := normalize(tag); l != "" {
			return l
		}
	}
	return Default
}

func normalize(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(tag))
	if i := strings.IndexAny(tag, "-_"); i >= 0 {
		tag = tag[:i]
	}
	if tag == "kg" || tag == "kir" {
		tag = "ky"
	}
	if IsSupported(tag) {
		return tag
	}
	return ""
}

// T returns the message for key in lang, or the key itself if unknown.
func T(lang, key string) string {
	m, ok := messages[key]
	if !ok {
		return key
	}
	if s, ok := m[lang]; ok {
		return s
	}
	return m[Default]
}

var messages = map[string]map[string]string{
	"invalid_body": {
		"ky": "Сурам туура эмес",
		"ru": "Некорректный запрос",
		"en": "Invalid request",
	},
	"email_invalid": {
		"ky": "Туура email дарегин жазыңыз",
		"ru": "Введите корректный email",
		"en": "Enter a valid email",
	},
	"password_short": {
		"ky": "Сырсөз кеминде 8 белгиден турушу керек",
		"ru": "Пароль должен быть не короче 8 символов",
		"en": "Password must be at least 8 characters",
	},
	"password_long": {
		"ky": "Сырсөз өтө узун, кыскартыңыз",
		"ru": "Пароль слишком длинный, сократите его",
		"en": "Password is too long, make it shorter",
	},
	"password_common": {
		"ky": "Бул сырсөз өтө жөнөкөй жана көп колдонулат, башкасын ойлоп табыңыз",
		"ru": "Этот пароль слишком простой и часто встречается, придумайте другой",
		"en": "This password is too common, choose another one",
	},
	"password_like_email": {
		"ky": "Сырсөздө email дарегиңиз болбошу керек",
		"ru": "Пароль не должен совпадать с email или содержать его",
		"en": "Password must not match or contain your email",
	},
	"current_password_wrong": {
		"ky": "Учурдагы сырсөз туура эмес",
		"ru": "Текущий пароль введён неверно",
		"en": "Current password is incorrect",
	},
	"reset_link_invalid": {
		"ky": "Шилтеменин мөөнөтү бүткөн же ал колдонулган, жаңысын сураңыз",
		"ru": "Ссылка устарела или уже использована, запросите новую",
		"en": "This link has expired or was already used, request a new one",
	},
	"email_same": {
		"ky": "Бул сиздин учурдагы email дарегиңиз",
		"ru": "Это ваш текущий email",
		"en": "This is your current email",
	},
	"email_link_invalid": {
		"ky": "Шилтеменин мөөнөтү бүткөн же ал колдонулган. Email дарегин профилден кайра алмаштырыңыз",
		"ru": "Ссылка устарела или уже использована. Смените email в профиле ещё раз",
		"en": "This link has expired or was already used. Change the email in your profile again",
	},
	"too_many_attempts": {
		"ky": "Аракет өтө көп болду, бир аз күтүп, кайра аракет кылыңыз",
		"ru": "Слишком много попыток, подождите немного и попробуйте снова",
		"en": "Too many attempts, wait a bit and try again",
	},
	"email_taken": {
		"ky": "Бул email мурунтан катталган",
		"ru": "Этот email уже зарегистрирован",
		"en": "This email is already registered",
	},
	"invalid_credentials": {
		"ky": "Email же сырсөз туура эмес",
		"ru": "Неверный email или пароль",
		"en": "Invalid email or password",
	},
	"unauthorized": {
		"ky": "Кирүү талап кылынат",
		"ru": "Нужно войти в аккаунт",
		"en": "Please sign in",
	},
	"token_invalid": {
		"ky": "Сессия бүттү, кайра кириңиз",
		"ru": "Сессия истекла, войдите снова",
		"en": "Session expired, please sign in again",
	},
	"internal": {
		"ky": "Сервер катасы, бир аздан кийин кайра аракет кылыңыз",
		"ru": "Ошибка сервера, попробуйте позже",
		"en": "Server error, please try again later",
	},
	"not_found": {
		"ky": "Табылган жок",
		"ru": "Не найдено",
		"en": "Not found",
	},
	"master_not_found": {
		"ky": "Чебер табылган жок",
		"ru": "Мастер не найден",
		"en": "Master not found",
	},
	"profile_required": {
		"ky": "Адегенде профилиңизди толтуруңуз",
		"ru": "Сначала заполните профиль",
		"en": "Fill in your profile first",
	},
	"slug_invalid": {
		"ky": "Шилтеме 3–40 белгиден турушу керек: кичине латын тамгалары, сандар жана дефис",
		"ru": "Ссылка: 3–40 символов, строчные латинские буквы, цифры и дефис",
		"en": "Link must be 3–40 characters: lowercase latin letters, digits and hyphens",
	},
	"slug_taken": {
		"ky": "Бул шилтеме бош эмес",
		"ru": "Эта ссылка уже занята",
		"en": "This link is already taken",
	},
	"slug_reserved": {
		"ky": "Бул шилтемени колдонууга болбойт",
		"ru": "Эту ссылку нельзя использовать",
		"en": "This link can't be used",
	},
	"name_required": {
		"ky": "Атын жазыңыз",
		"ru": "Укажите название",
		"en": "Name is required",
	},
	"locale_invalid": {
		"ky": "Тил туура эмес",
		"ru": "Неподдерживаемый язык",
		"en": "Unsupported language",
	},
	"slot_step_invalid": {
		"ky": "Убакыт кадамы туура эмес",
		"ru": "Некорректный шаг записи",
		"en": "Invalid booking step",
	},
	"service_not_found": {
		"ky": "Кызмат табылган жок",
		"ru": "Услуга не найдена",
		"en": "Service not found",
	},
	"price_invalid": {
		"ky": "Баасы туура эмес",
		"ru": "Некорректная цена",
		"en": "Invalid price",
	},
	"duration_invalid": {
		"ky": "Узактыгы 5 мүнөттөн 12 саатка чейин болушу керек",
		"ru": "Длительность должна быть от 5 минут до 12 часов",
		"en": "Duration must be between 5 minutes and 12 hours",
	},
	"hours_invalid": {
		"ky": "Иш убактысы туура эмес же аралыктар кайчылашат",
		"ru": "Некорректные часы работы или интервалы пересекаются",
		"en": "Invalid working hours or overlapping intervals",
	},
	"cycle_invalid": {
		"ky": "Смена графиги туура эмес: 1ден 14кө чейинки иш жана дем алыш күндөрү жана биринчи иш күнү керек",
		"ru": "Некорректный сменный график: нужно от 1 до 14 рабочих и выходных дней и дата первого рабочего дня",
		"en": "Invalid shift pattern: it needs 1 to 14 working days and days off, and the date of the first working day",
	},
	"review_not_allowed": {
		"ky": "Бул жазылууга пикир калтырууга болбойт: визит али боло элек же 30 күндөн ашык өттү",
		"ru": "Отзыв можно оставить только после визита и не позже чем через 30 дней",
		"en": "You can leave a review only after the visit and within 30 days",
	},
	"review_exists": {
		"ky": "Бул визитке пикир мурун эле калтырылган",
		"ru": "Отзыв об этом визите уже оставлен",
		"en": "This visit already has a review",
	},
	"rating_invalid": {
		"ky": "1ден 5ке чейин баа коюңуз",
		"ru": "Поставьте оценку от 1 до 5",
		"en": "Choose a rating from 1 to 5",
	},
	"hide_reason_invalid": {
		"ky": "Жашыруунун себебин тандаңыз",
		"ru": "Выберите причину, почему скрываете отзыв",
		"en": "Choose why you're hiding the review",
	},
	"review_not_found": {
		"ky": "Пикир табылган жок",
		"ru": "Отзыв не найден",
		"en": "Review not found",
	},
	"login_expired": {
		"ky": "Кирүү шилтемесинин мөөнөтү өтүп калды, дагы бир жолу кириңиз",
		"ru": "Время на вход истекло, попробуйте войти ещё раз",
		"en": "The sign-in has expired, please try again",
	},
	"message_invalid": {
		"ky": "Билдирүү бош же өтө узун: 1000 белгиге чейин",
		"ru": "Сообщение пустое или слишком длинное: до 1000 символов",
		"en": "The message is empty or too long: up to 1000 characters",
	},
	"translation_invalid": {
		"ky": "Котормо туура эмес: тил ky, ru же en болушу керек, тексттер негизгидей узундукта",
		"ru": "Перевод не подходит: язык ky, ru или en, длина текстов как у основных",
		"en": "The translation is invalid: language must be ky, ru or en, texts as long as the main ones at most",
	},
	"details_invalid": {
		"ky": "Сүрөттөмөнүн бөлүгү өтө узун же туура эмес: ар бири 500 белгиге чейин",
		"ru": "Блок описания слишком длинный или неизвестный: до 500 символов в каждом",
		"en": "A description block is too long or unknown: up to 500 characters each",
	},
	"telegram_unavailable": {
		"ky": "Telegram бот азырынча туташтырылган эмес",
		"ru": "Telegram-бот пока не подключён",
		"en": "The Telegram bot isn't set up yet",
	},
	"booking_not_reschedulable": {
		"ky": "Бул жазылууну башка убакытка которууга болбойт",
		"ru": "Эту запись нельзя перенести",
		"en": "This booking can't be moved",
	},
	"photo_invalid": {
		"ky": "Сүрөт ачылбай жатат: JPEG же PNG, жок дегенде 200×200 пиксел керек",
		"ru": "Не получилось открыть фото: нужен JPEG или PNG от 200×200 пикселей",
		"en": "Couldn't open the photo: it needs to be a JPEG or PNG of at least 200×200 pixels",
	},
	"photo_too_big": {
		"ky": "Сүрөт өтө чоң, 8 МБдан ашпашы керек",
		"ru": "Фото слишком большое, нужно до 8 МБ",
		"en": "The photo is too big, the limit is 8 MB",
	},
	"photos_limit": {
		"ky": "20 сүрөткө чейин жүктөсө болот. Жаңысын кошуу үчүн бирөөнү өчүрүңүз",
		"ru": "Можно загрузить до 20 фото. Удалите одно, чтобы добавить новое",
		"en": "You can upload up to 20 photos. Delete one to add a new one",
	},
	"photo_not_found": {
		"ky": "Сүрөт табылган жок",
		"ru": "Фото не найдено",
		"en": "Photo not found",
	},
	"time_off_invalid": {
		"ky": "Дем алыш мезгили туура эмес",
		"ru": "Некорректный период отдыха",
		"en": "Invalid time off period",
	},
	"date_invalid": {
		"ky": "Күнү туура эмес",
		"ru": "Некорректная дата",
		"en": "Invalid date",
	},
	"slot_unavailable": {
		"ky": "Бул убакыт бош эмес, башкасын тандаңыз",
		"ru": "Это время уже занято, выберите другое",
		"en": "This time is no longer available, pick another",
	},
	"client_name_required": {
		"ky": "Атыңызды жазыңыз",
		"ru": "Укажите имя",
		"en": "Enter your name",
	},
	"phone_invalid": {
		"ky": "Телефон номерин туура жазыңыз",
		"ru": "Введите корректный номер телефона",
		"en": "Enter a valid phone number",
	},
	"booking_not_found": {
		"ky": "Жазылуу табылган жок",
		"ru": "Запись не найдена",
		"en": "Booking not found",
	},
	"status_invalid": {
		"ky": "Статус туура эмес",
		"ru": "Некорректный статус",
		"en": "Invalid status",
	},
	"status_change_invalid": {
		"ky": "Жазылуунун абалын азыр мындай өзгөртүүгө болбойт",
		"ru": "Так изменить статус записи сейчас нельзя",
		"en": "This booking's status can't be changed like that now",
	},
	"booking_not_cancellable": {
		"ky": "Бул жазылууну жокко чыгарууга болбойт",
		"ru": "Эту запись уже нельзя отменить",
		"en": "This booking can't be cancelled",
	},
	"instagram_invalid": {
		"ky": "Instagram атын туура жазыңыз",
		"ru": "Проверьте имя в Instagram",
		"en": "Check the Instagram username",
	},
	"client_not_found": {
		"ky": "Кардар табылган жок",
		"ru": "Клиент не найден",
		"en": "Client not found",
	},
	"booking_time_invalid": {
		"ky": "Убакытты туура тандаңыз",
		"ru": "Укажите корректное время",
		"en": "Pick a valid time",
	},
	"service_required": {
		"ky": "Кызматты тандаңыз",
		"ru": "Выберите услугу",
		"en": "Choose a service",
	},
}
