package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/booking"
	"kaikio/internal/catalog"
	"kaikio/internal/client"
	"kaikio/internal/db"
	"kaikio/internal/mail"
	"kaikio/internal/middleware"
	"kaikio/internal/schedule"
	"kaikio/internal/storage"
	"kaikio/internal/store/postgres"
)

// Integration test of the main booking flow against a real Postgres.
// It runs only when KAIKIO_TEST_DATABASE_URL is set, and it wipes the
// public schema of that database first, so never point it at real data:
//
//	KAIKIO_TEST_DATABASE_URL=postgres://test@localhost:5433/kaikio_test go test ./...
func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv, _ := testServerWithMail(t)
	return srv
}

// mailbox is a mail.Sender that keeps messages for the test to read.
type mailbox chan mail.Message

func (b mailbox) Send(_ context.Context, m mail.Message) error {
	b <- m
	return nil
}

// next waits for the next email sent in the background.
func (b mailbox) next(t *testing.T) mail.Message {
	t.Helper()
	select {
	case m := <-b:
		return m
	case <-time.After(5 * time.Second):
		t.Fatal("no email sent")
		return mail.Message{}
	}
}

func testServerWithMail(t *testing.T) (*httptest.Server, mailbox) {
	t.Helper()
	env := newTestEnv(t)
	return env.srv, env.box
}

// testEnv is a test server with what the tests look into: sent mail, Telegram
// messages and the notifier.
type testEnv struct {
	srv    *httptest.Server
	box    mailbox
	bot    *fakeBot
	notify *Notifier
	pool   *pgxpool.Pool
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dsn := os.Getenv("KAIKIO_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("KAIKIO_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	if err := db.RunMigrations(ctx, pool, "../../migrations"); err != nil {
		t.Fatal(err)
	}

	const secret = "test-secret"
	box := make(mailbox, 10)
	authH := NewAuthHandler(pool, secret, box, "https://app.example.com")
	photos := storage.Disk{Dir: t.TempDir()}
	master := NewMasterHandler(pool)
	master.Photos = photos
	public := NewPublicHandler(pool)
	public.Photos = photos
	bot := &fakeBot{}
	notify := &Notifier{DB: pool, Bot: bot, BotName: "kaikio_test_bot", PublicURL: "https://kaikio.com", AppURL: "https://app.kaikio.com"}
	master.Notify = notify
	public.Notify = notify
	hours := &schedule.Service{Repo: postgres.NewScheduleRepo(pool)}
	bookings := &booking.Service{Repo: postgres.NewBookingRepo(pool), Slots: hours}
	master.Bookings, public.Bookings = bookings, bookings
	services := &catalog.Service{Repo: postgres.NewCatalogRepo(pool)}
	master.Catalog, public.Catalog = services, services
	master.Schedule, public.Schedule = hours, hours
	master.Clients = &client.Service{Repo: postgres.NewClientRepo(pool)}
	shell := appShell(t)
	page := NewPageHandler(pool, func(context.Context) (string, error) { return shell, nil }, "https://kaikio.com")
	page.Catalog = services
	authed := func(h http.HandlerFunc) http.Handler { return middleware.RequireAuth(secret, pool)(h) }

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/register", authH.Register)
	mux.HandleFunc("POST /api/login", authH.Login)
	mux.Handle("GET /api/me", authed(authH.Me))
	mux.Handle("POST /api/me/password", authed(authH.ChangePassword))
	mux.Handle("POST /api/me/email", authed(authH.ChangeEmail))
	mux.HandleFunc("POST /api/email/confirm", authH.ConfirmEmail)
	mux.HandleFunc("POST /api/password/forgot", authH.ForgotPassword)
	mux.HandleFunc("POST /api/password/reset", authH.ResetPassword)
	mux.Handle("PUT /api/master", authed(master.PutProfile))
	mux.Handle("POST /api/master/services", authed(master.CreateService))
	mux.Handle("PUT /api/master/services/{id}", authed(master.UpdateService))
	mux.Handle("GET /api/master/schedule", authed(master.GetSchedule))
	mux.Handle("GET /api/master/photos", authed(master.ListPhotos))
	mux.Handle("POST /api/master/photos", authed(master.UploadPhoto))
	mux.Handle("PUT /api/master/photos/order", authed(master.OrderPhotos))
	mux.Handle("DELETE /api/master/photos/{id}", authed(master.DeletePhoto))
	mux.HandleFunc("GET /api/public/masters/{slug}", public.GetMaster)
	mux.HandleFunc("GET /api/public/photos/{key...}", public.ServePhoto)
	mux.HandleFunc("GET /api/public/masters/{slug}/reviews", public.ListReviews)
	mux.HandleFunc("POST /api/public/bookings/{token}/review", public.CreateReview)
	mux.HandleFunc("POST /api/client/login", public.StartClientLogin)
	mux.HandleFunc("POST /api/client/login/check", public.CheckClientLogin)
	mux.HandleFunc("GET /api/client/me", public.ClientMe)
	mux.HandleFunc("GET /api/client/bookings", public.ClientBookings)
	mux.HandleFunc("POST /api/client/logout", public.ClientLogout)
	mux.Handle("PUT /api/master/schedule/hours", authed(master.PutWorkingHours))
	mux.Handle("GET /api/master/bookings", authed(master.ListBookings))
	mux.Handle("POST /api/master/bookings", authed(master.CreateBooking))
	mux.Handle("PATCH /api/master/bookings/{id}", authed(master.UpdateBooking))
	mux.Handle("POST /api/master/bookings/{id}/move", authed(master.MoveBooking))
	mux.Handle("GET /api/master/reviews", authed(master.ListReviews))
	mux.Handle("PATCH /api/master/reviews/{id}", authed(master.UpdateReview))
	mux.Handle("GET /api/master/telegram", authed(master.GetTelegram))
	mux.Handle("POST /api/master/telegram/link", authed(master.LinkTelegram))
	mux.Handle("DELETE /api/master/telegram", authed(master.UnlinkTelegram))
	mux.Handle("GET /api/master/clients", authed(master.ListClients))
	mux.Handle("GET /api/master/clients/{phone}", authed(master.GetClient))
	mux.Handle("PUT /api/master/clients/{phone}/note", authed(master.PutClientNote))
	mux.HandleFunc("GET /api/public/masters/{slug}/slots", public.GetSlots)
	mux.HandleFunc("POST /api/public/masters/{slug}/bookings", public.CreateBooking)
	mux.HandleFunc("GET /api/public/pages/{slug}", page.MasterPage)
	mux.HandleFunc("POST /api/public/bookings/{token}/cancel", public.CancelBooking)
	mux.HandleFunc("GET /api/public/bookings/{token}", public.GetBooking)
	mux.HandleFunc("POST /api/public/bookings/{token}/accept", public.AcceptBooking)
	mux.HandleFunc("POST /api/public/bookings/{token}/reschedule", public.RescheduleBooking)
	mux.HandleFunc("GET /api/public/bookings/{token}/messages", public.ListMessages)
	mux.HandleFunc("POST /api/public/bookings/{token}/messages", public.SendMessage)
	mux.Handle("GET /api/master/chats", authed(master.ListChats))
	mux.Handle("GET /api/master/bookings/{id}/messages", authed(master.ListMessages))
	mux.Handle("POST /api/master/bookings/{id}/messages", authed(master.SendMessage))

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &testEnv{srv: srv, box: box, bot: bot, notify: notify, pool: pool}
}

type apiClient struct {
	t      *testing.T
	base   string
	token  string
	header map[string]string
}

// do sends body as JSON, checks the status and decodes the response into out.
func (c *apiClient) do(method, path string, body any, wantStatus int, out any) {
	c.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, c.base+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	for k, v := range c.header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		var e map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&e) // only for the failure message
		c.t.Fatalf("%s %s: status %d, want %d (%v)", method, path, resp.StatusCode, wantStatus, e)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			c.t.Fatal(err)
		}
	}
}

func TestBookingFlow(t *testing.T) {
	srv := testServer(t)
	m := &apiClient{t: t, base: srv.URL}

	// A master signs up, creates a profile (default Mon–Sat 10:00–19:00) and a service.
	var auth struct {
		Token string `json:"token"`
	}
	m.do("POST", "/api/register", map[string]string{"email": "aiza@example.com", "password": "nails-in-osh-2026"}, http.StatusCreated, &auth)
	m.token = auth.Token
	m.do("PUT", "/api/master", map[string]string{"slug": "aiza-nails", "display_name": "Aiza"}, http.StatusCreated, nil)
	var svc struct {
		ID int64 `json:"id"`
	}
	m.do("POST", "/api/master/services", map[string]any{"name": "Manicure", "price": 800, "duration_min": 60}, http.StatusCreated, &svc)

	// A client finds the first free slot in the next week.
	c := &apiClient{t: t, base: srv.URL}
	var slots struct {
		Days []struct {
			Slots []struct {
				StartsAt time.Time `json:"starts_at"`
			} `json:"slots"`
		} `json:"days"`
	}
	slotsPath := "/api/public/masters/aiza-nails/slots?days=7&service_id=" + strconv.FormatInt(svc.ID, 10)
	c.do("GET", slotsPath, nil, http.StatusOK, &slots)
	var startsAt time.Time
	for _, d := range slots.Days {
		if len(d.Slots) > 0 {
			startsAt = d.Slots[0].StartsAt
			break
		}
	}
	if startsAt.IsZero() {
		t.Fatal("no free slots in the next 7 days")
	}

	book := map[string]any{
		"service_id": svc.ID, "starts_at": startsAt,
		"client_name": "Bermet", "client_phone": "+996 555 123 456",
	}
	var booking struct {
		Status      string `json:"status"`
		CancelToken string `json:"cancel_token"`
	}
	c.do("POST", "/api/public/masters/aiza-nails/bookings", book, http.StatusCreated, &booking)
	if booking.Status != "confirmed" || booking.CancelToken == "" {
		t.Fatalf("booking = %+v", booking)
	}

	// The same slot can't be booked twice.
	c.do("POST", "/api/public/masters/aiza-nails/bookings", book, http.StatusConflict, nil)

	// The master sees the booking.
	day := startsAt.Format("2006-01-02")
	var list []struct {
		ClientName string `json:"client_name"`
	}
	m.do("GET", "/api/master/bookings?from="+day+"&to="+day, nil, http.StatusOK, &list)
	if len(list) != 1 || list[0].ClientName != "Bermet" {
		t.Fatalf("master bookings = %+v", list)
	}

	// The client cancels, and the slot frees up again.
	c.do("POST", "/api/public/bookings/"+booking.CancelToken+"/cancel", nil, http.StatusOK, &booking)
	if booking.Status != "cancelled_client" {
		t.Fatalf("status after cancel = %q", booking.Status)
	}
	c.do("POST", "/api/public/masters/aiza-nails/bookings", book, http.StatusCreated, nil)
}
