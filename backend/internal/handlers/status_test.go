package handlers

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// Integration test of booking status changes and their history; see testServer.
func TestBookingStatus(t *testing.T) {
	env := newTestEnv(t)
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
	m.do("POST", "/api/master/services", map[string]any{"name": "Manicure", "price": 800, "duration_min": 60}, http.StatusCreated, &svc)

	type booking struct {
		ID          int64  `json:"id"`
		Status      string `json:"status"`
		CancelToken string `json:"cancel_token"`
	}
	bishkek, _ := time.LoadLocation("Asia/Bishkek")
	visit := func(daysAgo int, phone string) booking {
		var b booking
		at := time.Now().In(bishkek).AddDate(0, 0, -daysAgo).Format(time.DateOnly) + "T12:00"
		m.do("POST", "/api/master/bookings", map[string]any{"service_id": svc.ID, "starts_at": at,
			"client_name": "Bermet", "client_phone": "+996 555 123 " + phone}, http.StatusCreated, &b)
		return b
	}
	set := func(b booking, status string, want int) booking {
		var out booking
		m.do("PATCH", "/api/master/bookings/"+strconv.FormatInt(b.ID, 10), map[string]string{"status": status}, want, &out)
		return out
	}

	// A visit that hasn't happened can't be marked yet.
	ahead := visit(-2, "201")
	set(ahead, "completed", http.StatusConflict)
	set(ahead, "no_show", http.StatusConflict)

	// After the visit: completed, undone, no-show; the same status twice is a no-op.
	past := visit(1, "202")
	if b := set(past, "completed", http.StatusOK); b.Status != "completed" {
		t.Fatalf("status = %q", b.Status)
	}
	set(past, "completed", http.StatusOK)
	set(past, "confirmed", http.StatusOK)
	set(past, "no_show", http.StatusOK)
	set(past, "completed", http.StatusConflict) // undo first
	set(past, "confirmed", http.StatusOK)
	set(past, "cancelled_master", http.StatusOK)
	set(past, "confirmed", http.StatusConflict) // a cancellation is final
	set(past, "cancelled_client", http.StatusBadRequest)

	// A booking the client cancelled can't be marked completed.
	var slots struct {
		Days []struct {
			Slots []struct {
				StartsAt time.Time `json:"starts_at"`
			} `json:"slots"`
		} `json:"days"`
	}
	c := &apiClient{t: t, base: env.srv.URL}
	c.do("GET", "/api/public/masters/aiza-nails/slots?days=7&service_id="+strconv.FormatInt(svc.ID, 10), nil, http.StatusOK, &slots)
	var startsAt time.Time
	for _, d := range slots.Days {
		if len(d.Slots) > 0 {
			startsAt = d.Slots[len(d.Slots)-1].StartsAt
			break
		}
	}
	var online booking
	c.do("POST", "/api/public/masters/aiza-nails/bookings", map[string]any{"service_id": svc.ID, "starts_at": startsAt,
		"client_name": "Nuria", "client_phone": "+996 555 123 203"}, http.StatusCreated, &online)
	c.do("POST", "/api/public/bookings/"+online.CancelToken+"/cancel", nil, http.StatusOK, nil)
	c.do("POST", "/api/public/bookings/"+online.CancelToken+"/cancel", nil, http.StatusOK, nil) // again: nothing changes
	set(online, "completed", http.StatusConflict)
	set(online, "cancelled_master", http.StatusConflict)

	// Every change is in the history, once.
	rows, err := env.pool.Query(context.Background(), `SELECT booking_id, actor, from_status, to_status
		FROM booking_events WHERE kind = 'status' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	type event struct {
		id              int64
		actor, from, to string
	}
	var got []event
	for rows.Next() {
		var e event
		if err := rows.Scan(&e.id, &e.actor, &e.from, &e.to); err != nil {
			t.Fatal(err)
		}
		got = append(got, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := []event{
		{past.ID, "master", "confirmed", "completed"},
		{past.ID, "master", "completed", "confirmed"},
		{past.ID, "master", "confirmed", "no_show"},
		{past.ID, "master", "no_show", "confirmed"},
		{past.ID, "master", "confirmed", "cancelled_master"},
		{online.ID, "client", "confirmed", "cancelled_client"},
	}
	if len(got) != len(want) {
		t.Fatalf("events = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
