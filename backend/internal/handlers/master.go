package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/booking"
	"kaikio/internal/catalog"
	"kaikio/internal/client"
	"kaikio/internal/content"
	"kaikio/internal/httpx"
	"kaikio/internal/i18n"
	"kaikio/internal/middleware"
	"kaikio/internal/models"
	"kaikio/internal/schedule"
	"kaikio/internal/storage"
)

// MasterHandler serves the master's own cabinet: profile, services,
// schedule and bookings. Every route requires auth.
type MasterHandler struct {
	DB       *pgxpool.Pool
	Photos   storage.Store
	Notify   *Notifier
	Bookings *booking.Service
	Catalog  *catalog.Service
	Schedule *schedule.Service
	Clients  *client.Service
}

func NewMasterHandler(db *pgxpool.Pool) *MasterHandler {
	return &MasterHandler{DB: db}
}

// current loads the signed-in user's master profile, writing an error
// response and returning nil if there is none.
func (h *MasterHandler) current(w http.ResponseWriter, r *http.Request) *models.Master {
	m, err := masterByUser(r.Context(), h.DB, middleware.UserID(r))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "profile_required")
		return nil
	}
	if err != nil {
		httpx.Internal(w, r, err)
		return nil
	}
	return m
}

func (h *MasterHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	if m := h.current(w, r); m != nil {
		httpx.JSON(w, http.StatusOK, m)
	}
}

type profileRequest struct {
	Slug        string `json:"slug"`
	DisplayName string `json:"display_name"`
	Bio         string `json:"bio"`
	// About is left as it is when the request has none.
	About map[string]string `json:"about"`
	// Translations are left as they are when the request has none.
	Translations map[string]models.MasterText `json:"translations"`
	Phone        string                       `json:"phone"`
	Address      string                       `json:"address"`
	Instagram    string                       `json:"instagram"`
	Locale       string                       `json:"locale"`
	SlotStepMin  int                          `json:"slot_step_min"`
	IsPublished  *bool                        `json:"is_published"`
}

var allowedSteps = map[int]bool{5: true, 10: true, 15: true, 20: true, 30: true, 60: true}

// PutProfile creates the profile on first save and updates it afterwards.
// A new profile gets Mon–Sat 10:00–19:00 working hours to start from.
func (h *MasterHandler) PutProfile(w http.ResponseWriter, r *http.Request) {
	var req profileRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Slug = strings.ToLower(strings.TrimSpace(req.Slug))
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	switch {
	case !slugRe.MatchString(req.Slug):
		httpx.Error(w, r, http.StatusBadRequest, "slug_invalid")
		return
	case reservedSlugs[req.Slug]:
		httpx.Error(w, r, http.StatusBadRequest, "slug_reserved")
		return
	case req.DisplayName == "":
		httpx.Error(w, r, http.StatusBadRequest, "name_required")
		return
	}
	if req.Locale == "" {
		req.Locale = i18n.FromRequest(r)
	}
	if !i18n.IsSupported(req.Locale) {
		httpx.Error(w, r, http.StatusBadRequest, "locale_invalid")
		return
	}
	if req.SlotStepMin == 0 {
		req.SlotStepMin = 15
	}
	if !allowedSteps[req.SlotStepMin] {
		httpx.Error(w, r, http.StatusBadRequest, "slot_step_invalid")
		return
	}
	if req.Phone != "" {
		p, ok := normalizePhone(req.Phone)
		if !ok {
			httpx.Error(w, r, http.StatusBadRequest, "phone_invalid")
			return
		}
		req.Phone = p
	}
	ig, ok := normalizeInstagram(req.Instagram)
	if !ok {
		httpx.Error(w, r, http.StatusBadRequest, "instagram_invalid")
		return
	}
	req.Instagram = ig
	if req.About != nil {
		about, ok := content.CleanBlocks(req.About, content.AboutBlocks)
		if !ok {
			httpx.Error(w, r, http.StatusBadRequest, "details_invalid")
			return
		}
		req.About = about
	}
	if req.Translations != nil {
		texts, ok := content.CleanMasterTexts(req.Translations)
		if !ok {
			httpx.Error(w, r, http.StatusBadRequest, "translation_invalid")
			return
		}
		req.Translations = texts
	}
	published := true
	if req.IsPublished != nil {
		published = *req.IsPublished
	}

	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	defer tx.Rollback(ctx)

	var inserted bool
	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO masters (user_id, slug, display_name, bio, phone, address, locale, slot_step_min, is_published, instagram,
			about, translations)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, COALESCE($11::jsonb, '{}'), COALESCE($12::jsonb, '{}'))
		ON CONFLICT (user_id) DO UPDATE SET
			slug = EXCLUDED.slug, display_name = EXCLUDED.display_name, bio = EXCLUDED.bio,
			about = COALESCE($11::jsonb, masters.about), translations = COALESCE($12::jsonb, masters.translations),
			phone = EXCLUDED.phone, address = EXCLUDED.address, locale = EXCLUDED.locale,
			instagram = EXCLUDED.instagram,
			slot_step_min = EXCLUDED.slot_step_min, is_published = EXCLUDED.is_published,
			updated_at = now()
		RETURNING id, (xmax = 0)`,
		middleware.UserID(r), req.Slug, req.DisplayName, strings.TrimSpace(req.Bio), req.Phone,
		strings.TrimSpace(req.Address), req.Locale, req.SlotStepMin, published, req.Instagram, jsonOrNull(req.About),
		jsonOrNull(req.Translations),
	).Scan(&id, &inserted)
	if pgCode(err) == pgUniqueViolation {
		httpx.Error(w, r, http.StatusConflict, "slug_taken")
		return
	}
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	if inserted {
		// A new master owns their business and is its one person on staff (ADR 0013).
		if _, err := tx.Exec(ctx, `
			WITH hours AS (
				INSERT INTO working_hours (master_id, weekday, start_time, end_time)
				SELECT $1, d, '10:00', '19:00' FROM generate_series(1, 6) AS d
			), member AS (
				INSERT INTO business_members (master_id, user_id, role) VALUES ($1, $2, 'owner')
			)
			INSERT INTO staff (master_id, user_id, display_name) VALUES ($1, $2, $3)`,
			id, middleware.UserID(r), req.DisplayName); err != nil {
			httpx.Internal(w, r, err)
			return
		}
	} else if _, err := tx.Exec(ctx, `UPDATE staff SET display_name = $2 WHERE master_id = $1 AND user_id = $3`,
		id, req.DisplayName, middleware.UserID(r)); err != nil {
		httpx.Internal(w, r, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		httpx.Internal(w, r, err)
		return
	}

	m, err := masterByUser(ctx, h.DB, middleware.UserID(r))
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	status := http.StatusOK
	if inserted {
		status = http.StatusCreated
	}
	httpx.JSON(w, status, m)
}

// --- Services ---

type serviceRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Details is left as it is when the request has none.
	Details map[string]string `json:"details"`
	// Translations are left as they are when the request has none.
	Translations map[string]models.ServiceText `json:"translations"`
	Price        int                           `json:"price"`
	DurationMin  int                           `json:"duration_min"`
	IsActive     *bool                         `json:"is_active"`
	SortOrder    int                           `json:"sort_order"`
}

func (req serviceRequest) input() catalog.Input {
	return catalog.Input{
		Name: req.Name, Description: req.Description, Details: req.Details, Translations: req.Translations,
		Price: req.Price, DurationMin: req.DurationMin, IsActive: req.IsActive == nil || *req.IsActive, SortOrder: req.SortOrder,
	}
}

// catalogError answers with the error code for a catalog error.
func catalogError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		httpx.Error(w, r, http.StatusNotFound, "service_not_found")
	case errors.Is(err, catalog.ErrNameRequired):
		httpx.Error(w, r, http.StatusBadRequest, "name_required")
	case errors.Is(err, catalog.ErrPriceInvalid):
		httpx.Error(w, r, http.StatusBadRequest, "price_invalid")
	case errors.Is(err, catalog.ErrDurationInvalid):
		httpx.Error(w, r, http.StatusBadRequest, "duration_invalid")
	case errors.Is(err, catalog.ErrDetailsInvalid):
		httpx.Error(w, r, http.StatusBadRequest, "details_invalid")
	case errors.Is(err, catalog.ErrTranslationInvalid):
		httpx.Error(w, r, http.StatusBadRequest, "translation_invalid")
	default:
		httpx.Internal(w, r, err)
	}
}

func (h *MasterHandler) ListServices(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	services, err := h.Catalog.List(r.Context(), m.ID, false)
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, services)
}

func (h *MasterHandler) CreateService(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req serviceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	s, err := h.Catalog.Create(r.Context(), m.ID, req.input())
	if err != nil {
		catalogError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, s)
}

func (h *MasterHandler) UpdateService(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "service_not_found")
		return
	}
	var req serviceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	s, err := h.Catalog.Update(r.Context(), m.ID, id, req.input())
	if err != nil {
		catalogError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

// DeleteService removes the service; past bookings keep their snapshot.
func (h *MasterHandler) DeleteService(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := h.Catalog.Delete(r.Context(), m.ID, id); err != nil {
		catalogError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Schedule ---

type scheduleResponse struct {
	Timezone     string                `json:"timezone"`
	Template     string                `json:"template"`
	Cycle        *cycleJSON            `json:"cycle"`
	WorkingHours []models.WorkingHours `json:"working_hours"`
	TimeOff      []models.TimeOff      `json:"time_off"`
}

// cycleJSON is a shift pattern: On working days, then Off days off,
// starting with a working day on Start (YYYY-MM-DD).
type cycleJSON struct {
	On    int    `json:"on"`
	Off   int    `json:"off"`
	Start string `json:"start"`
}

func (h *MasterHandler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	ctx := r.Context()
	week, err := h.Schedule.Week(ctx, m.ID)
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	timeOff, err := h.Schedule.UpcomingTimeOff(ctx, m.ID)
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	resp := scheduleResponse{Timezone: m.Timezone, Template: week.Template,
		WorkingHours: []models.WorkingHours{}, TimeOff: timeOff}
	if c := week.Cycle; c.On > 0 {
		resp.Cycle = &cycleJSON{On: c.On, Off: c.Off, Start: c.Start.Format(time.DateOnly)}
	}
	for _, iv := range week.Hours {
		resp.WorkingHours = append(resp.WorkingHours, models.WorkingHours{
			Weekday: iv.Weekday, Start: schedule.FormatHHMM(iv.StartMin), End: schedule.FormatHHMM(iv.EndMin),
		})
	}
	httpx.JSON(w, http.StatusOK, resp)
}

// PutWorkingHours replaces the whole weekly schedule, the template it came
// from and the shift cycle. Without a cycle every week follows the hours.
func (h *MasterHandler) PutWorkingHours(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req struct {
		WorkingHours []models.WorkingHours `json:"working_hours"`
		Template     string                `json:"template"`
		Cycle        *cycleJSON            `json:"cycle"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	week := schedule.Week{Template: req.Template}
	if c := req.Cycle; c != nil {
		start, err := time.Parse(time.DateOnly, c.Start)
		if err != nil {
			httpx.Error(w, r, http.StatusBadRequest, "cycle_invalid")
			return
		}
		week.Cycle = schedule.Cycle{On: c.On, Off: c.Off, Start: start}
	}
	for _, wh := range req.WorkingHours {
		s, err1 := schedule.ParseHHMM(wh.Start)
		e, err2 := schedule.ParseHHMM(wh.End)
		if err1 != nil || err2 != nil {
			httpx.Error(w, r, http.StatusBadRequest, "hours_invalid")
			return
		}
		week.Hours = append(week.Hours, schedule.Interval{Weekday: wh.Weekday, StartMin: s, EndMin: e})
	}
	switch err := h.Schedule.SetWeek(r.Context(), m.ID, week); {
	case errors.Is(err, schedule.ErrTemplateInvalid):
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
	case errors.Is(err, schedule.ErrCycleInvalid):
		httpx.Error(w, r, http.StatusBadRequest, "cycle_invalid")
	case errors.Is(err, schedule.ErrHoursInvalid):
		httpx.Error(w, r, http.StatusBadRequest, "hours_invalid")
	case err != nil:
		httpx.Internal(w, r, err)
	default:
		h.GetSchedule(w, r)
	}
}

func (h *MasterHandler) CreateTimeOff(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req struct {
		StartsAt string `json:"starts_at"`
		EndsAt   string `json:"ends_at"`
		Reason   string `json:"reason"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	loc := masterLoc(m)
	s, err1 := parseLocalTime(req.StartsAt, loc)
	e, err2 := parseLocalTime(req.EndsAt, loc)
	if err1 != nil || err2 != nil {
		httpx.Error(w, r, http.StatusBadRequest, "time_off_invalid")
		return
	}
	t, err := h.Schedule.AddTimeOff(r.Context(), m.ID, models.TimeOff{StartsAt: s, EndsAt: e, Reason: req.Reason})
	if errors.Is(err, schedule.ErrTimeOffInvalid) {
		httpx.Error(w, r, http.StatusBadRequest, "time_off_invalid")
		return
	}
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, t)
}

func (h *MasterHandler) DeleteTimeOff(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	err := h.Schedule.DeleteTimeOff(r.Context(), m.ID, id)
	if errors.Is(err, schedule.ErrNotFound) {
		httpx.Error(w, r, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Bookings ---

// ListBookings returns bookings starting in [from, to] (dates in the
// master's timezone, both inclusive). Defaults to today and the next 30 days.
func (h *MasterHandler) ListBookings(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	loc := masterLoc(m)
	now := time.Now().In(loc)
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	to := from.AddDate(0, 0, 31)
	if s := r.URL.Query().Get("from"); s != "" {
		d, err := time.ParseInLocation("2006-01-02", s, loc)
		if err != nil {
			httpx.Error(w, r, http.StatusBadRequest, "date_invalid")
			return
		}
		from = d
	}
	if s := r.URL.Query().Get("to"); s != "" {
		d, err := time.ParseInLocation("2006-01-02", s, loc)
		if err != nil {
			httpx.Error(w, r, http.StatusBadRequest, "date_invalid")
			return
		}
		to = d.AddDate(0, 0, 1)
	}
	if !from.Before(to) || to.Sub(from) > 370*24*time.Hour {
		httpx.Error(w, r, http.StatusBadRequest, "date_invalid")
		return
	}

	rows, err := h.DB.Query(r.Context(), `SELECT `+bookingCols+` FROM bookings
		WHERE master_id = $1 AND starts_at >= $2 AND starts_at < $3 ORDER BY starts_at`, m.ID, from, to)
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	defer rows.Close()
	out := []models.Booking{}
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			httpx.Internal(w, r, err)
			return
		}
		out = append(out, *b)
	}
	httpx.JSON(w, http.StatusOK, out)
}

var masterStatuses = map[string]bool{
	models.StatusConfirmed:       true,
	models.StatusCancelledMaster: true,
	models.StatusCompleted:       true,
	models.StatusNoShow:          true,
}

// UpdateBooking lets the master cancel a booking or mark how it went; which
// changes are allowed and when is decided in internal/booking.
func (h *MasterHandler) UpdateBooking(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req struct {
		Status  string `json:"status"`
		Message string `json:"message"` // to the client, when the master cancels
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Message = strings.TrimSpace(req.Message)
	if !masterStatuses[req.Status] {
		httpx.Error(w, r, http.StatusBadRequest, "status_invalid")
		return
	}
	if len([]rune(req.Message)) > maxMasterMessage {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	b, from, err := h.Bookings.SetStatusByMaster(r.Context(), m.ID, id, booking.Status(req.Status), req.Message)
	switch {
	case errors.Is(err, booking.ErrNotFound):
		httpx.Error(w, r, http.StatusNotFound, "booking_not_found")
	case errors.Is(err, booking.ErrTransition):
		httpx.Error(w, r, http.StatusConflict, "status_change_invalid")
	case errors.Is(err, booking.ErrSlotTaken):
		httpx.Error(w, r, http.StatusConflict, "slot_unavailable")
	case err != nil:
		httpx.Internal(w, r, err)
	default:
		if from != booking.CancelledMaster && b.Status == models.StatusCancelledMaster {
			h.Notify.Notify(b.ID, evMasterCancel, time.Time{})
		}
		httpx.JSON(w, http.StatusOK, b)
	}
}

const maxMasterMessage = 500

// MoveBooking moves a confirmed booking to another time, for when the master
// can't make it. The client sees the old time and the message on their
// booking page until they accept the new time or pick another one.
func (h *MasterHandler) MoveBooking(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req struct {
		StartsAt string `json:"starts_at"` // local "YYYY-MM-DDTHH:MM"
		Message  string `json:"message"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Message = strings.TrimSpace(req.Message)
	startsAt, err := parseLocalTime(req.StartsAt, masterLoc(m))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "booking_time_invalid")
		return
	}
	if len([]rune(req.Message)) > maxMasterMessage {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	b, old, err := h.Bookings.MoveByMaster(r.Context(), m.ID, id, startsAt, req.Message)
	switch {
	case errors.Is(err, booking.ErrNotFound):
		httpx.Error(w, r, http.StatusNotFound, "booking_not_found")
	case errors.Is(err, booking.ErrTransition):
		httpx.Error(w, r, http.StatusConflict, "booking_not_reschedulable")
	case errors.Is(err, booking.ErrSlotTaken):
		httpx.Error(w, r, http.StatusConflict, "slot_unavailable")
	case err != nil:
		httpx.Internal(w, r, err)
	default:
		h.Notify.Notify(b.ID, evMasterMoved, old)
		httpx.JSON(w, http.StatusOK, b)
	}
}
