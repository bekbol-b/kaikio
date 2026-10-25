package handlers

import (
	"errors"
	"net/http"
	"strings"

	"kaikio/internal/booking"
	"kaikio/internal/catalog"
	"kaikio/internal/client"
	"kaikio/internal/httpx"
	"kaikio/internal/models"
)

// --- Manual bookings ---

type manualBookingRequest struct {
	ServiceID   int64  `json:"service_id"`
	StartsAt    string `json:"starts_at"` // RFC3339 or "2006-01-02T15:04" in the master's timezone
	ClientName  string `json:"client_name"`
	ClientPhone string `json:"client_phone"`
	ClientNote  string `json:"client_note"`
}

// CreateBooking adds a booking the master took by phone or in person.
// Unlike the public page it may go outside working hours or notice limits,
// but it still can't overlap another confirmed booking.
func (h *MasterHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req manualBookingRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.ClientName = strings.TrimSpace(req.ClientName)
	req.ClientNote = strings.TrimSpace(req.ClientNote)
	phone, ok := normalizePhone(req.ClientPhone)
	startsAt, err := parseLocalTime(req.StartsAt, masterLoc(m))
	switch {
	case req.ServiceID == 0:
		httpx.Error(w, r, http.StatusBadRequest, "service_required")
		return
	case err != nil:
		httpx.Error(w, r, http.StatusBadRequest, "booking_time_invalid")
		return
	case req.ClientName == "" || len([]rune(req.ClientName)) > 100:
		httpx.Error(w, r, http.StatusBadRequest, "client_name_required")
		return
	case !ok:
		httpx.Error(w, r, http.StatusBadRequest, "phone_invalid")
		return
	case len([]rune(req.ClientNote)) > 1000:
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}

	ctx := r.Context()
	s, err := h.Catalog.Get(ctx, m.ID, req.ServiceID, false)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, r, http.StatusNotFound, "service_not_found")
		return
	}
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}

	b, err := h.Bookings.Create(ctx, booking.ByMaster, booking.New{
		MasterID: m.ID, ServiceID: s.ID, ServiceName: s.Name, Price: s.Price, DurationMin: s.DurationMin,
		ClientName: req.ClientName, ClientPhone: phone, ClientNote: req.ClientNote, ClientLocale: m.Locale,
		StartsAt: startsAt, Source: models.SourceManual, Token: newToken(),
	})
	if errors.Is(err, booking.ErrSlotTaken) {
		httpx.Error(w, r, http.StatusConflict, "slot_unavailable")
		return
	}
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, b)
}

// --- Client base ---

func (h *MasterHandler) ListClients(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	clients, err := h.Clients.List(r.Context(), m.ID)
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, clients)
}

// GetClient returns one client with all their bookings, newest first.
func (h *MasterHandler) GetClient(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	// Not `ok`: a number stored before validation got stricter must still open.
	phone, _ := normalizePhone(r.PathValue("phone"))
	if phone == "" {
		httpx.Error(w, r, http.StatusNotFound, "client_not_found")
		return
	}
	c, history, err := h.Clients.Get(r.Context(), m.ID, phone)
	if errors.Is(err, client.ErrNotFound) {
		httpx.Error(w, r, http.StatusNotFound, "client_not_found")
		return
	}
	if err != nil {
		httpx.Internal(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"client": c, "bookings": history})
}

// PutClientNote saves the master's private note about a client.
func (h *MasterHandler) PutClientNote(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	// Not `ok`: a number stored before validation got stricter must still open.
	phone, _ := normalizePhone(r.PathValue("phone"))
	if phone == "" {
		httpx.Error(w, r, http.StatusNotFound, "client_not_found")
		return
	}
	note, err := h.Clients.SetNote(r.Context(), m.ID, phone, req.Note)
	switch {
	case errors.Is(err, client.ErrNoteTooLong):
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	case errors.Is(err, client.ErrNotFound):
		httpx.Error(w, r, http.StatusNotFound, "client_not_found")
		return
	case err != nil:
		httpx.Internal(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"note": note})
}
