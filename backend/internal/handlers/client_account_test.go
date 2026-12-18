package handlers

import (
	"context"
	"net/http"
	"testing"
	"time"

	"kaikio/internal/telegram"
)

func contact(chat, from, owner int64, phone string) telegram.Update {
	u := message(chat, "")
	u.Message.From = &struct {
		ID           int64  `json:"id"`
		FirstName    string `json:"first_name"`
		LanguageCode string `json:"language_code"`
	}{ID: from}
	u.Message.Contact = &struct {
		PhoneNumber string `json:"phone_number"`
		FirstName   string `json:"first_name"`
		UserID      int64  `json:"user_id"`
	}{PhoneNumber: phone, UserID: owner}
	return u
}

// A client signs in through the bot by sharing their own number and sees
// their bookings; booking while signed in turns reminders on by itself.
func TestClientAccount(t *testing.T) {
	env := newTestEnv(t)
	bot, notify, ctx := env.bot, env.notify, context.Background()
	m := &apiClient{t: t, base: env.srv.URL}
	var auth struct {
		Token string `json:"token"`
	}
	m.do("POST", "/api/register", map[string]string{"email": "aiza@example.com", "password": "nails-in-osh-2026"}, http.StatusCreated, &auth)
	m.token = auth.Token
	m.do("PUT", "/api/master", map[string]string{"slug": "aiza-nails", "display_name": "Aiza"}, http.StatusCreated, nil)
	var svc struct {
		ID int64 `json:"id"`
	}
	m.do("POST", "/api/master/services", map[string]any{"name": "Маникюр", "price": 800, "duration_min": 60}, http.StatusCreated, &svc)
	var week []map[string]any
	for d := 1; d <= 7; d++ {
		week = append(week, map[string]any{"weekday": d, "start": "10:00", "end": "19:00"})
	}
	m.do("PUT", "/api/master/schedule/hours", map[string]any{"working_hours": week}, http.StatusOK, nil)

	day := time.Now().In(bishkek).AddDate(0, 0, 3)
	at := func(h int) time.Time { return time.Date(day.Year(), day.Month(), day.Day(), h, 0, 0, 0, bishkek) }
	type booked struct {
		Telegram bool `json:"telegram"`
	}
	book := func(c *apiClient, h int, phone string) booked {
		var b booked
		c.do("POST", "/api/public/masters/aiza-nails/bookings", map[string]any{"service_id": svc.ID, "starts_at": at(h),
			"client_name": "Bermet", "client_phone": phone}, http.StatusCreated, &b)
		return b
	}
	anon := &apiClient{t: t, base: env.srv.URL}
	book(anon, 11, "0555 123 456")
	book(anon, 13, "+996 700 000 001")

	// The browser starts a sign-in and waits.
	var login struct {
		Code, Secret, URL string
	}
	anon.do("POST", "/api/client/login", nil, http.StatusCreated, &login)
	if login.URL != "https://t.me/kaikio_test_bot?start=l_"+login.Code {
		t.Fatalf("login = %+v", login)
	}
	check := map[string]string{"code": login.Code, "secret": login.Secret}
	anon.do("POST", "/api/client/login/check", check, http.StatusAccepted, nil)
	anon.do("POST", "/api/client/login/check", map[string]string{"code": login.Code, "secret": "guess"}, http.StatusGone, nil)

	// In the bot: someone else's forwarded contact doesn't count, their own does.
	const chat = 300
	notify.HandleUpdate(ctx, message(chat, "/start l_"+login.Code))
	bot.take(t, chat, "Поделиться номером")
	notify.HandleUpdate(ctx, contact(chat, chat, 777, "+996700000001"))
	bot.take(t, chat, "собственный номер")
	anon.do("POST", "/api/client/login/check", check, http.StatusAccepted, nil)
	notify.HandleUpdate(ctx, contact(chat, chat, chat, "996555123456"))
	bot.take(t, chat, "вы вошли")
	notify.HandleUpdate(ctx, message(chat, "/start l_nope"))
	bot.take(t, chat, "устарела")

	var session struct {
		Token, Phone string
	}
	anon.do("POST", "/api/client/login/check", check, http.StatusOK, &session)
	if session.Token == "" || session.Phone != "+996555123456" {
		t.Fatalf("session = %+v", session)
	}
	anon.do("POST", "/api/client/login/check", check, http.StatusGone, nil)

	me := &apiClient{t: t, base: env.srv.URL, header: map[string]string{"X-Client-Token": session.Token}}
	var who struct{ Phone, Name string }
	me.do("GET", "/api/client/me", nil, http.StatusOK, &who)
	if who.Name != "Bermet" {
		t.Fatalf("me = %+v", who)
	}
	var list []ClientBooking
	me.do("GET", "/api/client/bookings", nil, http.StatusOK, &list)
	if len(list) != 1 || !list[0].StartsAt.Equal(at(11)) || list[0].MasterSlug != "aiza-nails" || list[0].CancelToken == "" {
		t.Fatalf("bookings = %+v", list)
	}

	// Booking with the signed-in number connects reminders; another number doesn't.
	if b := book(me, 15, "+996555123456"); !b.Telegram {
		t.Fatal("own booking without reminders")
	}
	if b := book(me, 17, "+996700000002"); b.Telegram {
		t.Fatal("someone else's booking got the client's chat")
	}
	me.do("GET", "/api/client/bookings", nil, http.StatusOK, &list)
	if len(list) != 2 || !list[0].StartsAt.Equal(at(15)) {
		t.Fatalf("bookings after booking = %+v", list)
	}

	me.do("POST", "/api/client/logout", nil, http.StatusNoContent, nil)
	me.do("GET", "/api/client/me", nil, http.StatusUnauthorized, nil)
	anon.do("GET", "/api/client/bookings", nil, http.StatusUnauthorized, nil)
}
