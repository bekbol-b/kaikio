package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the alpine image has no zoneinfo

	"kaikio/internal/booking"
	"kaikio/internal/catalog"
	"kaikio/internal/client"
	"kaikio/internal/config"
	"kaikio/internal/db"
	"kaikio/internal/handlers"
	"kaikio/internal/mail"
	"kaikio/internal/middleware"
	"kaikio/internal/schedule"
	"kaikio/internal/storage"
	"kaikio/internal/store/postgres"
	"kaikio/internal/telegram"
)

func main() {
	cfg := config.Load()
	setupLogger(cfg.LogFormat)

	// SIGTERM (docker compose stop, a deploy) or Ctrl+C: stop taking requests,
	// finish the ones in flight and the Telegram messages on their way, exit.
	stop, cancelStop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelStop()

	ctx, cancel := context.WithTimeout(stop, 30*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.PostgresDSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	log.Println("migrations applied")

	var sender mail.Sender = mail.Log{}
	if cfg.ResendAPIKey != "" {
		sender = mail.Resend{APIKey: cfg.ResendAPIKey, From: cfg.MailFrom, ReplyTo: cfg.MailReplyTo}
	} else {
		log.Println("RESEND_API_KEY not set: emails are written to the log instead of being sent")
	}

	// Telegram runs for the life of the process: polling for messages to the
	// bot and sending reminders.
	notify := &handlers.Notifier{DB: pool, Bot: telegram.Log{}, PublicURL: cfg.PublicURL, AppURL: cfg.AppURL}
	if cfg.TelegramBotToken != "" {
		bot := telegram.Client{Token: cfg.TelegramBotToken}
		// The API doesn't serve until this returns, so give Telegram at most
		// 30 seconds: tries 2, 4, 8 and 16 seconds apart, 10 seconds each.
		start, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		name, err := bot.StartUsername(start, 5, 2*time.Second)
		cancel()
		if err != nil {
			log.Printf("telegram bot not started: %v", err)
		} else {
			notify.Bot, notify.BotName = bot, name
			go bot.Poll(stop, notify.HandleUpdate)
			log.Printf("telegram bot @%s started", name)
		}
	} else {
		log.Println("TELEGRAM_BOT_TOKEN not set: Telegram messages are written to the log instead of being sent")
	}
	go notify.Reminders(stop)

	authHandler := handlers.NewAuthHandler(pool, cfg.JWTSecret, sender, cfg.AppURL)
	photos := storage.Disk{Dir: cfg.PhotosDir}
	master := handlers.NewMasterHandler(pool)
	master.Photos = photos
	master.Notify = notify
	hours := &schedule.Service{Repo: postgres.NewScheduleRepo(pool)}
	bookings := &booking.Service{Repo: postgres.NewBookingRepo(pool), Slots: hours}
	master.Bookings = bookings
	services := &catalog.Service{Repo: postgres.NewCatalogRepo(pool)}
	master.Catalog = services
	master.Schedule = hours
	master.Clients = &client.Service{Repo: postgres.NewClientRepo(pool)}
	public := handlers.NewPublicHandler(pool)
	public.Photos = photos
	public.Notify = notify
	public.Bookings = bookings
	public.Catalog = services
	public.Schedule = hours
	page := handlers.NewPageHandler(pool, handlers.CachedShell(cfg.WebIndexURL), cfg.PublicURL)
	page.Catalog = services
	requireAuth := middleware.RequireAuth(cfg.JWTSecret, pool)
	authed := func(h http.HandlerFunc) http.Handler { return requireAuth(h) }

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("POST /api/register", authHandler.Register)
	mux.HandleFunc("POST /api/login", authHandler.Login)
	mux.Handle("GET /api/me", authed(authHandler.Me))
	mux.Handle("POST /api/me/password", authed(authHandler.ChangePassword))
	mux.Handle("POST /api/me/email", authed(authHandler.ChangeEmail))
	mux.HandleFunc("POST /api/email/confirm", authHandler.ConfirmEmail)
	mux.HandleFunc("POST /api/password/forgot", authHandler.ForgotPassword)
	mux.HandleFunc("POST /api/password/reset", authHandler.ResetPassword)

	// Master cabinet
	mux.Handle("GET /api/master", authed(master.GetProfile))
	mux.Handle("PUT /api/master", authed(master.PutProfile))
	mux.Handle("GET /api/master/services", authed(master.ListServices))
	mux.Handle("POST /api/master/services", authed(master.CreateService))
	mux.Handle("PUT /api/master/services/{id}", authed(master.UpdateService))
	mux.Handle("DELETE /api/master/services/{id}", authed(master.DeleteService))
	mux.Handle("GET /api/master/schedule", authed(master.GetSchedule))
	mux.Handle("PUT /api/master/schedule/hours", authed(master.PutWorkingHours))
	mux.Handle("POST /api/master/time-off", authed(master.CreateTimeOff))
	mux.Handle("DELETE /api/master/time-off/{id}", authed(master.DeleteTimeOff))
	mux.Handle("GET /api/master/bookings", authed(master.ListBookings))
	mux.Handle("POST /api/master/bookings", authed(master.CreateBooking))
	mux.Handle("PATCH /api/master/bookings/{id}", authed(master.UpdateBooking))
	mux.Handle("POST /api/master/bookings/{id}/move", authed(master.MoveBooking))
	mux.Handle("GET /api/master/photos", authed(master.ListPhotos))
	mux.Handle("POST /api/master/photos", authed(master.UploadPhoto))
	mux.Handle("PUT /api/master/photos/order", authed(master.OrderPhotos))
	mux.Handle("DELETE /api/master/photos/{id}", authed(master.DeletePhoto))
	mux.Handle("GET /api/master/reviews", authed(master.ListReviews))
	mux.Handle("PATCH /api/master/reviews/{id}", authed(master.UpdateReview))
	mux.Handle("GET /api/master/telegram", authed(master.GetTelegram))
	mux.Handle("POST /api/master/telegram/link", authed(master.LinkTelegram))
	mux.Handle("DELETE /api/master/telegram", authed(master.UnlinkTelegram))
	mux.Handle("GET /api/master/clients", authed(master.ListClients))
	mux.Handle("GET /api/master/clients/{phone}", authed(master.GetClient))
	mux.Handle("PUT /api/master/clients/{phone}/note", authed(master.PutClientNote))
	mux.Handle("GET /api/master/chats", authed(master.ListChats))
	mux.Handle("GET /api/master/bookings/{id}/messages", authed(master.ListMessages))
	mux.Handle("POST /api/master/bookings/{id}/messages", authed(master.SendMessage))

	// Public booking page
	mux.HandleFunc("GET /api/public/pages/{slug}", page.MasterPage)
	mux.HandleFunc("GET /api/public/masters/{slug}", public.GetMaster)
	mux.HandleFunc("GET /api/public/masters/{slug}/slots", public.GetSlots)
	mux.HandleFunc("POST /api/public/masters/{slug}/bookings", public.CreateBooking)
	mux.HandleFunc("GET /api/public/bookings/{token}", public.GetBooking)
	mux.HandleFunc("POST /api/public/bookings/{token}/cancel", public.CancelBooking)
	mux.HandleFunc("POST /api/public/bookings/{token}/accept", public.AcceptBooking)
	mux.HandleFunc("POST /api/public/bookings/{token}/reschedule", public.RescheduleBooking)
	mux.HandleFunc("GET /api/public/bookings/{token}/messages", public.ListMessages)
	mux.HandleFunc("POST /api/public/bookings/{token}/messages", public.SendMessage)
	mux.HandleFunc("GET /api/public/photos/{key...}", public.ServePhoto)
	mux.HandleFunc("GET /api/public/masters/{slug}/reviews", public.ListReviews)
	mux.HandleFunc("POST /api/public/bookings/{token}/review", public.CreateReview)
	mux.HandleFunc("POST /api/client/login", public.StartClientLogin)
	mux.HandleFunc("POST /api/client/login/check", public.CheckClientLogin)
	mux.HandleFunc("GET /api/client/me", public.ClientMe)
	mux.HandleFunc("GET /api/client/bookings", public.ClientBookings)
	mux.HandleFunc("POST /api/client/logout", public.ClientLogout)

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: middleware.Log(mux),
		// A client that sends headers slowly can't hold a connection open.
		ReadHeaderTimeout: 10 * time.Second,
		// Room for an 8 MB photo over a slow mobile connection.
		ReadTimeout:  2 * time.Minute,
		WriteTimeout: 2 * time.Minute,
		IdleTimeout:  2 * time.Minute,
	}
	go func() {
		slog.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-stop.Done()
	slog.Info("shutting down")
	shutdown, cancelShutdown := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdown); err != nil {
		slog.Error("shutdown", "err", err)
	}
	notify.Wait()
	slog.Info("stopped")
}

// setupLogger makes slog the default logger, so the standard log package
// writes through it too.
func setupLogger(format string) {
	var h slog.Handler = slog.NewTextHandler(os.Stdout, nil)
	if format == "json" {
		h = slog.NewJSONHandler(os.Stdout, nil)
	}
	slog.SetDefault(slog.New(h))
}
