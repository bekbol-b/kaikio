package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/httpx"
	"kaikio/internal/telegram"
)

// Notifier sends Telegram messages about bookings: reminders to clients who
// connected the bot, booking changes to both sides. A nil *Notifier sends nothing.
type Notifier struct {
	DB  *pgxpool.Pool
	Bot telegram.Bot
	// BotName is the bot's username for t.me links; empty when there is no bot.
	BotName   string
	PublicURL string // kaikio.com, for the client's booking link
	AppURL    string // app.kaikio.com, for the master's calendar

	sending sync.WaitGroup // messages from Notify still on their way
}

type event string

const (
	evCreated        event = "created"       // to the master
	evClientCancel   event = "client_cancel" // to the master
	evClientMoved    event = "client_moved"  // to the master
	evClientAccept   event = "client_accept" // to the master
	evMasterMoved    event = "master_moved"  // to the client
	evMasterCancel   event = "master_cancel" // to the client
	notifyTimeout          = 20 * time.Second
	reminderInterval       = time.Minute
)

type bookingNote struct {
	client, phone, service, address, token, clientLang, masterLang, message string
	startsAt                                                                time.Time
	movedFrom                                                               *time.Time
	loc                                                                     *time.Location
	clientChat, masterChat                                                  *int64
}

func (n *Notifier) load(ctx context.Context, bookingID int64) (*bookingNote, error) {
	var b bookingNote
	var tz string
	err := n.DB.QueryRow(ctx, `SELECT b.client_name, b.client_phone, b.service_name, b.starts_at, b.moved_from,
		b.master_message, b.client_locale, b.cancel_token, b.telegram_chat_id,
		m.address, m.timezone, m.locale, m.telegram_chat_id
		FROM bookings b JOIN masters m ON m.id = b.master_id WHERE b.id = $1`, bookingID).Scan(
		&b.client, &b.phone, &b.service, &b.startsAt, &b.movedFrom, &b.message, &b.clientLang, &b.token,
		&b.clientChat, &b.address, &tz, &b.masterLang, &b.masterChat)
	if err != nil {
		return nil, err
	}
	b.loc, err = time.LoadLocation(tz)
	if err != nil {
		b.loc = bishkek
	}
	return &b, nil
}

var bishkek, _ = time.LoadLocation("Asia/Bishkek")

// Notify tells the other side about a booking change, in the background so
// the request doesn't wait for Telegram. old is the start before a move.
func (n *Notifier) Notify(bookingID int64, ev event, old time.Time) {
	if n == nil || n.Bot == nil {
		return
	}
	n.sending.Add(1)
	go func() {
		defer n.sending.Done()
		ctx, cancel := context.WithTimeout(context.Background(), notifyTimeout)
		defer cancel()
		if err := n.notify(ctx, bookingID, ev, old); err != nil {
			log.Printf("notify booking %d %s: %v", bookingID, ev, err)
		}
	}()
}

// Wait blocks until the messages Notify started have been sent or have
// failed, so a shutdown doesn't drop them.
func (n *Notifier) Wait() {
	if n != nil {
		n.sending.Wait()
	}
}

func (n *Notifier) notify(ctx context.Context, bookingID int64, ev event, old time.Time) error {
	b, err := n.load(ctx, bookingID)
	if err != nil {
		return err
	}
	link := n.PublicURL + "/b/" + b.token
	switch ev {
	case evMasterMoved, evMasterCancel:
		if b.clientChat == nil {
			return nil
		}
		lang := b.clientLang
		msg := ""
		if b.message != "" {
			msg = botText(lang, "master_message", b.message)
		}
		var text string
		if ev == evMasterMoved {
			was := old
			if b.movedFrom != nil {
				was = *b.movedFrom
			}
			text = botText(lang, "master_moved", fmtWhen(b.startsAt, b.loc, lang), fmtWhen(was, b.loc, lang), msg, link)
		} else {
			text = botText(lang, "master_cancel", fmtWhen(b.startsAt, b.loc, lang), msg, link)
		}
		return n.Bot.Send(ctx, *b.clientChat, text)
	}

	if b.masterChat == nil {
		return nil
	}
	lang := b.masterLang
	card := lineJoin(b.client+" · "+b.service, fmtWhen(b.startsAt, b.loc, lang), b.phone, n.AppURL+"/calendar")
	var text string
	switch ev {
	case evCreated:
		text = botText(lang, "new_booking", card)
	case evClientCancel:
		text = botText(lang, "client_cancel", card)
	case evClientMoved:
		text = botText(lang, "client_moved", fmtWhen(old, b.loc, lang), card)
	case evClientAccept:
		text = botText(lang, "client_accept", card)
	}
	return n.Bot.Send(ctx, *b.masterChat, text)
}

// NotifyMessage sends a chat message to the other side of the booking (#11).
func (n *Notifier) NotifyMessage(bookingID int64, author, body string) {
	if n == nil || n.Bot == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), notifyTimeout)
		defer cancel()
		b, err := n.load(ctx, bookingID)
		if err == nil {
			if author == "master" && b.clientChat != nil {
				err = n.Bot.Send(ctx, *b.clientChat, botText(b.clientLang, "chat_from_master", body, n.PublicURL+"/b/"+b.token))
			} else if author == "client" && b.masterChat != nil {
				card := lineJoin(b.client+" · "+b.service, fmtWhen(b.startsAt, b.loc, b.masterLang))
				err = n.Bot.Send(ctx, *b.masterChat, botText(b.masterLang, "chat_from_client", card, body,
					n.AppURL+"/messages/"+strconv.FormatInt(bookingID, 10)))
			}
		}
		if err != nil {
			log.Printf("notify booking %d message: %v", bookingID, err)
		}
	}()
}

// HandleUpdate answers a message to the bot. "/start b_<token>" connects the
// client's booking, "/start m_<code>" the master; "/stop" disconnects the chat.
func (n *Notifier) HandleUpdate(ctx context.Context, u telegram.Update) {
	msg := u.Message
	chat := msg.Chat.ID
	lang := "ru"
	if msg.From != nil && (msg.From.LanguageCode == "ky" || msg.From.LanguageCode == "en") {
		lang = msg.From.LanguageCode
	}
	reply := func(text string) {
		if err := n.Bot.Send(ctx, chat, text); err != nil {
			log.Printf("telegram reply: %v", err)
		}
	}
	if msg.Contact != nil {
		n.confirmClientLogin(ctx, msg, lang)
		return
	}
	cmd, payload, _ := strings.Cut(strings.TrimSpace(msg.Text), " ")
	switch {
	case cmd == "/start" && strings.HasPrefix(payload, "l_"):
		n.startClientLogin(ctx, chat, strings.TrimPrefix(payload, "l_"), lang)
	case cmd == "/stop":
		_, err1 := n.DB.Exec(ctx, `UPDATE bookings SET telegram_chat_id = NULL WHERE telegram_chat_id = $1`, chat)
		_, err2 := n.DB.Exec(ctx, `UPDATE masters SET telegram_chat_id = NULL WHERE telegram_chat_id = $1`, chat)
		if err := errors.Join(err1, err2); err != nil {
			log.Printf("telegram stop: %v", err)
			return
		}
		reply(botText(lang, "stopped"))
	case cmd == "/start" && strings.HasPrefix(payload, "b_"):
		var id int64
		err := n.DB.QueryRow(ctx, `UPDATE bookings SET telegram_chat_id = $2 WHERE cancel_token = $1 RETURNING id`,
			strings.TrimPrefix(payload, "b_"), chat).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			reply(botText(lang, "bad_link"))
			return
		}
		if err != nil {
			log.Printf("telegram link booking: %v", err)
			return
		}
		b, err := n.load(ctx, id)
		if err != nil {
			log.Printf("telegram link booking: %v", err)
			return
		}
		lang = b.clientLang
		details := lineJoin(b.service, fmtWhen(b.startsAt, b.loc, lang), b.address, botText(lang, "open_booking", n.PublicURL+"/b/"+b.token))
		reply(botText(lang, "client_linked", details))
	case cmd == "/start" && strings.HasPrefix(payload, "m_"):
		err := n.DB.QueryRow(ctx, `UPDATE masters SET telegram_chat_id = $2, telegram_link_code = NULL
			WHERE telegram_link_code = $1 RETURNING locale`, strings.TrimPrefix(payload, "m_"), chat).Scan(&lang)
		if errors.Is(err, pgx.ErrNoRows) {
			reply(botText(lang, "bad_link"))
			return
		}
		if err != nil {
			log.Printf("telegram link master: %v", err)
			return
		}
		reply(botText(lang, "master_linked"))
	default:
		reply(botText(lang, "hello"))
	}
}

// Reminders sends due reminders every minute until ctx ends.
func (n *Notifier) Reminders(ctx context.Context) {
	t := time.NewTicker(reminderInterval)
	defer t.Stop()
	for {
		if err := n.SendReminders(ctx); err != nil && ctx.Err() == nil {
			log.Printf("reminders: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// SendReminders sends the reminders due now: a day and 2 hours before. A
// booking made or moved closer than that skips the reminder. Each one is
// claimed in the database first, so it goes out once even with two servers.
func (n *Notifier) SendReminders(ctx context.Context) error {
	// The day-before reminder stops once the 2-hour one is due.
	for _, r := range []struct{ column, before, after string }{
		{"reminded_24h_at", "24 hours", "2 hours"},
		{"reminded_2h_at", "2 hours", "0 hours"},
	} {
		rows, err := n.DB.Query(ctx, `UPDATE bookings b SET `+r.column+` = now()
			FROM masters m
			WHERE m.id = b.master_id AND b.status = 'confirmed' AND b.telegram_chat_id IS NOT NULL
				AND b.`+r.column+` IS NULL
				AND b.starts_at > now() + interval '`+r.after+`' AND b.starts_at <= now() + interval '`+r.before+`'
				AND b.starts_at - b.updated_at > interval '`+r.before+`'
			RETURNING b.telegram_chat_id, b.client_locale, b.service_name, b.starts_at, b.cancel_token,
				m.display_name, m.address, m.timezone`)
		if err != nil {
			return err
		}
		type due struct {
			chat                                      int64
			lang, service, token, master, address, tz string
			startsAt                                  time.Time
		}
		var list []due
		for rows.Next() {
			var d due
			if err := rows.Scan(&d.chat, &d.lang, &d.service, &d.startsAt, &d.token, &d.master, &d.address, &d.tz); err != nil {
				rows.Close()
				return err
			}
			list = append(list, d)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		now := time.Now()
		for _, d := range list {
			loc, err := time.LoadLocation(d.tz)
			if err != nil {
				loc = bishkek
			}
			details := lineJoin(d.service+" · "+d.master, d.address, botText(d.lang, "open_booking", n.PublicURL+"/b/"+d.token))
			text := botText(d.lang, "reminder", relDay(d.startsAt, now, loc, d.lang), d.startsAt.In(loc).Format("15:04"), details)
			if err := n.Bot.Send(ctx, d.chat, text); err != nil {
				log.Printf("reminder: %v", err)
			}
		}
	}
	return nil
}

// --- Master connects the bot from the cabinet ---

// GetTelegram says whether the bot is set up and the master's chat connected.
func (h *MasterHandler) GetTelegram(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var connected bool
	if err := h.DB.QueryRow(r.Context(), `SELECT telegram_chat_id IS NOT NULL FROM masters WHERE id = $1`, m.ID).Scan(&connected); err != nil {
		httpx.Internal(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"bot": h.botName(), "connected": connected})
}

func (h *MasterHandler) botName() string {
	if h.Notify == nil {
		return ""
	}
	return h.Notify.BotName
}

// LinkTelegram returns a one-time t.me link that connects the master's chat.
func (h *MasterHandler) LinkTelegram(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	if h.botName() == "" {
		httpx.Error(w, r, http.StatusServiceUnavailable, "telegram_unavailable")
		return
	}
	code := newToken()
	if _, err := h.DB.Exec(r.Context(), `UPDATE masters SET telegram_link_code = $2 WHERE id = $1`, m.ID, code); err != nil {
		httpx.Internal(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"url": "https://t.me/" + h.botName() + "?start=m_" + code})
}

func (h *MasterHandler) UnlinkTelegram(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	if _, err := h.DB.Exec(r.Context(), `UPDATE masters SET telegram_chat_id = NULL, telegram_link_code = NULL WHERE id = $1`, m.ID); err != nil {
		httpx.Internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
