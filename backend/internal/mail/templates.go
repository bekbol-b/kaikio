package mail

import (
	"fmt"
	"html"
	"strings"
)

type texts struct {
	subject, intro, button, outro string
}

var resetTexts = map[string]texts{
	"ky": {
		subject: "Kaikio: сырсөздү калыбына келтирүү",
		intro:   "Kaikio Pro аккаунтуңуз үчүн жаңы сырсөз коюу суралды. Төмөнкү шилтемени басып, жаңы сырсөз жазыңыз.",
		button:  "Жаңы сырсөз коюу",
		outro:   "Шилтеме 1 саат иштейт жана бир жолу гана колдонулат. Эгер муну сиз сураган эмес болсоңуз, катты көңүлгө албаңыз: сырсөзүңүз өзгөрбөйт.",
	},
	"ru": {
		subject: "Kaikio: восстановление пароля",
		intro:   "Для вашего аккаунта Kaikio Pro запросили новый пароль. Нажмите на ссылку ниже и придумайте новый пароль.",
		button:  "Задать новый пароль",
		outro:   "Ссылка работает 1 час и только один раз. Если вы не запрашивали восстановление, просто не обращайте внимания на это письмо: пароль останется прежним.",
	},
	"en": {
		subject: "Kaikio: reset your password",
		intro:   "Someone asked to set a new password for your Kaikio Pro account. Follow the link below to choose a new one.",
		button:  "Set a new password",
		outro:   "The link works for 1 hour and only once. If you didn't ask for this, ignore this email: your password stays the same.",
	},
}

// PasswordReset is the email with a one-time link to set a new password.
func PasswordReset(lang, to, link string) Message {
	t := pick(resetTexts, lang)
	return build(to, t, link)
}

var confirmTexts = map[string]texts{
	"ky": {
		subject: "Kaikio: жаңы email дарегин ырастаңыз",
		intro:   "Kaikio Pro аккаунтуңуз үчүн ушул дарек көрсөтүлдү. Ал сиздики экенин ырастоо үчүн шилтемени басыңыз, ошондо email алмашат.",
		button:  "Email дарегин ырастоо",
		outro:   "Шилтеме 24 саат иштейт. Эгер муну сиз сураган эмес болсоңуз, катты көңүлгө албаңыз.",
	},
	"ru": {
		subject: "Kaikio: подтвердите новый email",
		intro:   "Этот адрес указали как новый email аккаунта Kaikio Pro. Нажмите на ссылку, чтобы подтвердить, что он ваш, и email сменится.",
		button:  "Подтвердить email",
		outro:   "Ссылка работает 24 часа. Если вы ничего не меняли, просто не обращайте внимания на это письмо.",
	},
	"en": {
		subject: "Kaikio: confirm your new email",
		intro:   "This address was entered as the new email of a Kaikio Pro account. Follow the link to confirm it's yours, and the email will change.",
		button:  "Confirm email",
		outro:   "The link works for 24 hours. If you didn't change anything, ignore this email.",
	},
}

// ConfirmEmail goes to the new address with the link that completes an
// email change.
func ConfirmEmail(lang, to, link string) Message {
	return build(to, pick(confirmTexts, lang), link)
}

var emailChangedTexts = map[string]texts{
	"ky": {
		subject: "Kaikio: аккаунттун email дареги өзгөрдү",
		intro:   "Kaikio Pro аккаунтуңуздун email дареги %s болуп өзгөртүлдү. Мындан ары кирүү жана каттар ушул дарекке келет.",
		outro:   "Эгер муну сиз кылбасаңыз, дароо ушул катка жооп жазыңыз, аккаунтту кайтарып беребиз.",
	},
	"ru": {
		subject: "Kaikio: email аккаунта изменён",
		intro:   "Email вашего аккаунта Kaikio Pro изменён на %s. Теперь вход и письма идут на этот адрес.",
		outro:   "Если это были не вы, сразу ответьте на это письмо, и мы вернём доступ к аккаунту.",
	},
	"en": {
		subject: "Kaikio: your account email was changed",
		intro:   "The email of your Kaikio Pro account was changed to %s. Sign-in and emails now use that address.",
		outro:   "If it wasn't you, reply to this email right away and we'll get the account back to you.",
	},
}

// EmailChanged goes to the old address after an email change, so a
// hijacked account doesn't change hands silently.
func EmailChanged(lang, oldEmail, newEmail string) Message {
	t := pick(emailChangedTexts, lang)
	t.intro = fmt.Sprintf(t.intro, newEmail)
	return build(oldEmail, t, "")
}

func pick(m map[string]texts, lang string) texts {
	if t, ok := m[lang]; ok {
		return t
	}
	return m["ru"]
}

func build(to string, t texts, link string) Message {
	text := []string{t.intro}
	if link != "" {
		text = append(text, link)
	}
	text = append(text, t.outro, "Kaikio")

	var b strings.Builder
	b.WriteString(`<!doctype html><html><body style="margin:0;padding:24px;background:#F6F6F4;font-family:Onest,-apple-system,'Segoe UI',Roboto,Arial,sans-serif;color:#151515">`)
	b.WriteString(`<div style="max-width:480px;margin:0 auto;background:#FFFFFF;border-radius:16px;padding:28px">`)
	b.WriteString(`<p style="margin:0 0 20px;font-size:18px;font-weight:500">Kaikio</p>`)
	fmt.Fprintf(&b, `<p style="margin:0 0 20px;font-size:15px;line-height:1.5">%s</p>`, html.EscapeString(t.intro))
	if link != "" {
		l := html.EscapeString(link)
		fmt.Fprintf(&b, `<p style="margin:0 0 20px"><a href="%s" style="display:inline-block;background:#FFE14D;color:#151515;text-decoration:none;border-radius:12px;padding:14px 22px;font-size:15px;font-weight:500">%s</a></p>`, l, html.EscapeString(t.button))
		fmt.Fprintf(&b, `<p style="margin:0 0 20px;font-size:13px;line-height:1.5;color:#6A6A6A;word-break:break-all">%s</p>`, l)
	}
	fmt.Fprintf(&b, `<p style="margin:0;font-size:13px;line-height:1.5;color:#6A6A6A">%s</p>`, html.EscapeString(t.outro))
	b.WriteString(`</div></body></html>`)

	return Message{To: to, Subject: t.subject, Text: strings.Join(text, "\n\n"), HTML: b.String()}
}
