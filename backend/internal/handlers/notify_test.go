package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"kaikio/internal/telegram"
)

// fakeBot keeps what would have gone to Telegram.
type fakeBot struct {
	mu   sync.Mutex
	sent []botMsg
}

type botMsg struct {
	chat int64
	text string
}

func (b *fakeBot) Send(_ context.Context, chat int64, text string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sent = append(b.sent, botMsg{chat, text})
	return nil
}

func (b *fakeBot) SendMarkup(ctx context.Context, chat int64, text string, _ any) error {
	return b.Send(ctx, chat, text)
}

// take waits for a message to chat containing want (notifications are sent
// in the background) and forgets everything sent so far.
func (b *fakeBot) take(t *testing.T, chat int64, want string) {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		b.mu.Lock()
		for _, m := range b.sent {
			if m.chat == chat && strings.Contains(m.text, want) {
				b.sent = nil
				b.mu.Unlock()
				return
			}
		}
		b.mu.Unlock()
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	t.Fatalf("no message to %d with %q; sent %+v", chat, want, b.sent)
}

// none checks that nothing was sent.
func (b *fakeBot) none(t *testing.T) {
	t.Helper()
	time.Sleep(100 * time.Millisecond)
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.sent) > 0 {
		t.Fatalf("unexpected messages %+v", b.sent)
	}
}

func message(chat int64, text string) telegram.Update {
	var m telegram.Message
	m.Chat.ID = chat
	m.Text = text
	return telegram.Update{Message: &m}
}

func TestRelDay(t *testing.T) {
	now := time.Date(2026, 10, 24, 23, 30, 0, 0, bishkek)
	for _, c := range []struct {
		at   time.Time
		lang string
		want string
	}{
		{now.Add(40 * time.Minute), "ru", "завтра"},
		{now.Add(-time.Hour), "ru", "сегодня"},
		{now.Add(49 * time.Hour), "ru", "27 октября"},
		{now.Add(49 * time.Hour), "ky", "27-октябрь"},
		{now.Add(49 * time.Hour), "en", "27 October"},
	} {
		if got := relDay(c.at, now, bishkek, c.lang); got != c.want {
			t.Errorf("relDay(%v, %s) = %q, want %q", c.at, c.lang, got, c.want)
		}
	}
}

// Integration test of Telegram notifications; see testServer.
func TestTelegram(t *testing.T) {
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

	// The master connects the bot with a one-time link.
	const masterChat, clientChat = 100, 200
	var tg struct {
		Bot       string `json:"bot"`
		Connected bool   `json:"connected"`
	}
	m.do("GET", "/api/master/telegram", nil, http.StatusOK, &tg)
	if tg.Bot != "kaikio_test_bot" || tg.Connected {
		t.Fatalf("telegram = %+v", tg)
	}
	var link struct {
		URL string `json:"url"`
	}
	m.do("POST", "/api/master/telegram/link", nil, http.StatusOK, &link)
	_, code, ok := strings.Cut(link.URL, "?start=")
	if !ok || !strings.HasPrefix(link.URL, "https://t.me/kaikio_test_bot?start=m_") {
		t.Fatalf("link = %q", link.URL)
	}
	notify.HandleUpdate(ctx, message(masterChat, "/start "+code))
	bot.take(t, masterChat, "Готово")
	notify.HandleUpdate(ctx, message(999, "/start "+code))
	bot.take(t, 999, "устарела")
	m.do("GET", "/api/master/telegram", nil, http.StatusOK, &tg)
	if !tg.Connected {
		t.Fatal("master not connected")
	}

	// A client books: the master hears about it.
	bishkekDay := time.Now().In(bishkek).AddDate(0, 0, 3)
	at := func(h int) time.Time {
		return time.Date(bishkekDay.Year(), bishkekDay.Month(), bishkekDay.Day(), h, 0, 0, 0, bishkek)
	}
	type booking struct {
		ID          int64  `json:"id"`
		CancelToken string `json:"cancel_token"`
		TelegramBot string `json:"telegram_bot"`
		Telegram    bool   `json:"telegram"`
	}
	c := &apiClient{t: t, base: env.srv.URL}
	var b booking
	c.do("POST", "/api/public/masters/aiza-nails/bookings", map[string]any{"service_id": svc.ID, "starts_at": at(12),
		"client_name": "Бермет", "client_phone": "+996 555 123 456"}, http.StatusCreated, &b)
	bot.take(t, masterChat, "Новая запись\nБермет · Маникюр")
	if b.TelegramBot != "kaikio_test_bot" || b.Telegram {
		t.Fatalf("booking = %+v", b)
	}

	// The client connects their booking.
	page := "/api/public/bookings/" + b.CancelToken
	notify.HandleUpdate(ctx, message(clientChat, "/start b_"+b.CancelToken))
	bot.take(t, clientChat, "Напомню о записи")
	c.do("GET", page, nil, http.StatusOK, &b)
	if !b.Telegram {
		t.Fatal("client not connected")
	}

	// Changes reach the other side.
	path := "/api/master/bookings/" + strconv.FormatInt(b.ID, 10)
	local := bishkekDay.Format(time.DateOnly)
	m.do("POST", path+"/move", map[string]string{"starts_at": local + "T15:00", "message": "Заболела"}, http.StatusOK, nil)
	bot.take(t, clientChat, "перенесена мастером")
	c.do("POST", page+"/accept", nil, http.StatusOK, nil)
	bot.take(t, masterChat, "согласен")
	c.do("POST", page+"/reschedule", map[string]any{"starts_at": at(16)}, http.StatusOK, nil)
	bot.take(t, masterChat, "Клиент перенёс")

	// Reminders: a day before, then 2 hours before, each once.
	setStart := func(in time.Duration) {
		t.Helper()
		_, err := notify.DB.Exec(ctx, `UPDATE bookings SET starts_at = now() + $2::interval,
			ends_at = now() + $2::interval + interval '1 hour', updated_at = now() - interval '3 days' WHERE id = $1`,
			b.ID, in.String())
		if err != nil {
			t.Fatal(err)
		}
	}
	setStart(20 * time.Hour)
	if err := notify.SendReminders(ctx); err != nil {
		t.Fatal(err)
	}
	bot.take(t, clientChat, "Напоминание о записи")
	if err := notify.SendReminders(ctx); err != nil {
		t.Fatal(err)
	}
	bot.none(t)
	setStart(90 * time.Minute)
	if err := notify.SendReminders(ctx); err != nil {
		t.Fatal(err)
	}
	bot.take(t, clientChat, "сегодня")
	if err := notify.SendReminders(ctx); err != nil {
		t.Fatal(err)
	}
	bot.none(t)

	// A booking made an hour ahead gets no "a day before" reminder.
	_, err := notify.DB.Exec(ctx, `UPDATE bookings SET starts_at = now() + interval '5 hours', ends_at = now() + interval '6 hours',
		updated_at = now(), reminded_24h_at = NULL, reminded_2h_at = NULL WHERE id = $1`, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := notify.SendReminders(ctx); err != nil {
		t.Fatal(err)
	}
	bot.none(t)

	// The client cancels; /stop disconnects them.
	_, _ = notify.DB.Exec(ctx, `UPDATE bookings SET starts_at = now() + interval '2 days', ends_at = now() + interval '2 days 1 hour' WHERE id = $1`, b.ID)
	c.do("POST", page+"/cancel", nil, http.StatusOK, nil)
	bot.take(t, masterChat, "Клиент отменил")
	notify.HandleUpdate(ctx, message(clientChat, "/stop"))
	bot.take(t, clientChat, "отключены")
	c.do("GET", page, nil, http.StatusOK, &b)
	if b.Telegram {
		t.Fatal("still connected after /stop")
	}
	notify.HandleUpdate(ctx, message(clientChat, "привет"))
	bot.take(t, clientChat, "Это бот Kaikio")

	m.do("DELETE", "/api/master/telegram", nil, http.StatusNoContent, nil)
	m.do("GET", "/api/master/telegram", nil, http.StatusOK, &tg)
	if tg.Connected {
		t.Fatal("master still connected")
	}
}
