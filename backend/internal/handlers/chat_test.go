package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Integration test of the booking chat (#11); see testServer.
func TestChat(t *testing.T) {
	env := newTestEnv(t)
	bot, notify, ctx := env.bot, env.notify, context.Background()
	master := func(email, slug string) *apiClient {
		m := &apiClient{t: t, base: env.srv.URL}
		var auth struct {
			Token string `json:"token"`
		}
		m.do("POST", "/api/register", map[string]string{"email": email, "password": "nails-in-osh-2026"}, http.StatusCreated, &auth)
		m.token = auth.Token
		m.do("PUT", "/api/master", map[string]string{"slug": slug, "display_name": "Aiza"}, http.StatusCreated, nil)
		return m
	}
	m := master("aiza@example.com", "aiza-nails")
	other := master("bermet@example.com", "bermet-brows")
	var svc struct {
		ID int64 `json:"id"`
	}
	m.do("POST", "/api/master/services", map[string]any{"name": "Маникюр", "price": 800, "duration_min": 60}, http.StatusCreated, &svc)
	var week []map[string]any
	for d := 1; d <= 7; d++ {
		week = append(week, map[string]any{"weekday": d, "start": "10:00", "end": "19:00"})
	}
	m.do("PUT", "/api/master/schedule/hours", map[string]any{"working_hours": week}, http.StatusOK, nil)

	// Both sides have the bot, so each message reaches the other one.
	const masterChat, clientChat = 100, 200
	var link struct {
		URL string `json:"url"`
	}
	m.do("POST", "/api/master/telegram/link", nil, http.StatusOK, &link)
	_, code, _ := strings.Cut(link.URL, "?start=")
	notify.HandleUpdate(ctx, message(masterChat, "/start "+code))
	bot.take(t, masterChat, "Готово")

	day := time.Now().In(bishkek).AddDate(0, 0, 3)
	c := &apiClient{t: t, base: env.srv.URL}
	var b struct {
		ID          int64  `json:"id"`
		CancelToken string `json:"cancel_token"`
	}
	c.do("POST", "/api/public/masters/aiza-nails/bookings", map[string]any{"service_id": svc.ID,
		"starts_at":   time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, bishkek),
		"client_name": "Бермет", "client_phone": "+996 555 123 456"}, http.StatusCreated, &b)
	bot.take(t, masterChat, "Новая запись")
	notify.HandleUpdate(ctx, message(clientChat, "/start b_"+b.CancelToken))
	bot.take(t, clientChat, "Напомню")

	type msg struct {
		ID     int64      `json:"id"`
		Author string     `json:"author"`
		Body   string     `json:"body"`
		ReadAt *time.Time `json:"read_at"`
	}
	page := "/api/public/bookings/" + b.CancelToken + "/messages"
	c.do("POST", page, map[string]string{"body": "  Можно с дочкой?  "}, http.StatusCreated, nil)
	bot.take(t, masterChat, "Бермет · Маникюр")
	c.do("POST", page, map[string]string{"body": " "}, http.StatusBadRequest, nil)
	c.do("POST", page, map[string]string{"body": strings.Repeat("я", maxChatMessage+1)}, http.StatusBadRequest, nil)
	c.do("GET", "/api/public/bookings/nope/messages", nil, http.StatusNotFound, nil)

	type chat struct {
		BookingID int64  `json:"booking_id"`
		LastBody  string `json:"last_body"`
		Unread    int    `json:"unread"`
	}
	var chats []chat
	m.do("GET", "/api/master/chats", nil, http.StatusOK, &chats)
	if len(chats) != 1 || chats[0].BookingID != b.ID || chats[0].Unread != 1 || chats[0].LastBody != "Можно с дочкой?" {
		t.Fatalf("chats = %+v", chats)
	}

	// The master opens the chat (it becomes read) and answers.
	path := "/api/master/bookings/" + strconv.FormatInt(b.ID, 10) + "/messages"
	var list []msg
	m.do("GET", path, nil, http.StatusOK, &list)
	if len(list) != 1 || list[0].Author != "client" {
		t.Fatalf("messages = %+v", list)
	}
	m.do("GET", "/api/master/chats", nil, http.StatusOK, &chats)
	if chats[0].Unread != 0 {
		t.Fatalf("still unread: %+v", chats)
	}
	m.do("POST", path, map[string]string{"body": "Да, конечно"}, http.StatusCreated, nil)
	bot.take(t, clientChat, "«Да, конечно»")

	c.do("GET", page, nil, http.StatusOK, &list)
	if len(list) != 2 || list[1].Author != "master" || list[0].ReadAt == nil {
		t.Fatalf("client sees %+v", list)
	}

	// Nobody else gets in.
	other.do("GET", path, nil, http.StatusNotFound, nil)
	other.do("POST", path, map[string]string{"body": "Привет"}, http.StatusNotFound, nil)
	(&apiClient{t: t, base: env.srv.URL}).do("GET", path, nil, http.StatusUnauthorized, nil)
	other.do("GET", "/api/master/chats", nil, http.StatusOK, &chats)
	if len(chats) != 0 {
		t.Fatalf("other master sees %+v", chats)
	}
}
