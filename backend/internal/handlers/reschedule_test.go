package handlers

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// Integration test of "can't make it": the master moves or cancels a booking
// with a message, and the client answers on their booking page.
func TestMoveAndReschedule(t *testing.T) {
	env := newTestEnv(t)
	srv := env.srv
	m := &apiClient{t: t, base: srv.URL}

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
	var week []map[string]any
	for d := 1; d <= 7; d++ {
		week = append(week, map[string]any{"weekday": d, "start": "10:00", "end": "19:00"})
	}
	m.do("PUT", "/api/master/schedule/hours", map[string]any{"working_hours": week}, http.StatusOK, nil)

	bishkek, _ := time.LoadLocation("Asia/Bishkek")
	day := time.Now().In(bishkek).AddDate(0, 0, 3)
	at := func(h, min int) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day(), h, min, 0, 0, bishkek)
	}
	local := func(h int) string { return day.Format(time.DateOnly) + "T" + strconv.Itoa(h) + ":00" }

	type booking struct {
		ID            int64      `json:"id"`
		Status        string     `json:"status"`
		StartsAt      time.Time  `json:"starts_at"`
		MovedFrom     *time.Time `json:"moved_from"`
		MasterMessage string     `json:"master_message"`
		CancelToken   string     `json:"cancel_token"`
		ClientToken   string     `json:"client_token"`
	}
	c := &apiClient{t: t, base: srv.URL}
	book := func(h int) booking {
		var b booking
		c.do("POST", "/api/public/masters/aiza-nails/bookings", map[string]any{"service_id": svc.ID, "starts_at": at(h, 0),
			"client_name": "Bermet", "client_phone": "+996 555 123 456"}, http.StatusCreated, &b)
		return b
	}
	first := book(12)
	other := book(15)
	page := "/api/public/bookings/" + first.CancelToken

	// The master can't make it at 12 and moves the booking to 16; 15 is taken.
	var moved booking
	path := "/api/master/bookings/" + strconv.FormatInt(first.ID, 10)
	m.do("POST", path+"/move", map[string]string{"starts_at": local(15), "message": "x"}, http.StatusConflict, nil)
	m.do("POST", path+"/move", map[string]string{"starts_at": local(16), "message": " Заболела, извините "}, http.StatusOK, &moved)
	if !moved.StartsAt.Equal(at(16, 0)) || moved.MovedFrom == nil || !moved.MovedFrom.Equal(at(12, 0)) ||
		moved.MasterMessage != "Заболела, извините" || moved.ClientToken != first.CancelToken {
		t.Fatalf("moved = %+v", moved)
	}
	// Moving back to the client's time is no longer a move.
	m.do("POST", path+"/move", map[string]string{"starts_at": local(12)}, http.StatusOK, &moved)
	if moved.MovedFrom != nil {
		t.Fatalf("moved back = %+v", moved)
	}
	m.do("POST", path+"/move", map[string]string{"starts_at": local(16)}, http.StatusOK, &moved)
	// A second move keeps the time the client chose.
	m.do("POST", path+"/move", map[string]string{"starts_at": local(17)}, http.StatusOK, &moved)
	if moved.MovedFrom == nil || !moved.MovedFrom.Equal(at(12, 0)) {
		t.Fatalf("moved twice = %+v", moved)
	}

	// The client sees the move and accepts it.
	var seen booking
	c.do("GET", page, nil, http.StatusOK, &seen)
	if seen.MovedFrom == nil || !seen.StartsAt.Equal(at(17, 0)) {
		t.Fatalf("client sees %+v", seen)
	}
	c.do("POST", page+"/accept", nil, http.StatusOK, &seen)
	if seen.MovedFrom != nil || seen.Status != "confirmed" {
		t.Fatalf("after accept = %+v", seen)
	}

	// The client moves it themselves: half an hour earlier overlaps only their
	// own booking, so it's free; the other client's 15:00 is not.
	c.do("POST", page+"/reschedule", map[string]any{"starts_at": at(15, 30)}, http.StatusConflict, nil)
	c.do("POST", page+"/reschedule", map[string]any{"starts_at": at(16, 30)}, http.StatusOK, &seen)
	if !seen.StartsAt.Equal(at(16, 30)) {
		t.Fatalf("after reschedule = %+v", seen)
	}
	// Outside working hours is not free either.
	c.do("POST", page+"/reschedule", map[string]any{"starts_at": at(19, 0)}, http.StatusConflict, nil)

	// The master cancels with a message; the client picks a new time and the booking is back.
	m.do("PATCH", path, map[string]string{"status": "cancelled_master", "message": "Уезжаю"}, http.StatusOK, nil)
	c.do("GET", page, nil, http.StatusOK, &seen)
	if seen.Status != "cancelled_master" || seen.MasterMessage != "Уезжаю" {
		t.Fatalf("after master cancel = %+v", seen)
	}
	c.do("POST", page+"/reschedule", map[string]any{"starts_at": at(11, 0)}, http.StatusOK, &seen)
	if seen.Status != "confirmed" || seen.MasterMessage != "" || !seen.StartsAt.Equal(at(11, 0)) {
		t.Fatalf("after reschedule of a cancelled booking = %+v", seen)
	}

	// A booking the client cancelled stays cancelled.
	c.do("POST", "/api/public/bookings/"+other.CancelToken+"/cancel", nil, http.StatusOK, nil)
	c.do("POST", "/api/public/bookings/"+other.CancelToken+"/reschedule", map[string]any{"starts_at": at(14, 0)}, http.StatusConflict, nil)
	m.do("POST", "/api/master/bookings/"+strconv.FormatInt(other.ID, 10)+"/move", map[string]string{"starts_at": local(14)}, http.StatusConflict, nil)

	// The first booking's history, with who did what and the times of each move.
	rows, err := env.pool.Query(context.Background(), `SELECT kind, actor, from_status, to_status,
		from_starts_at, to_starts_at, message FROM booking_events WHERE booking_id = $1 ORDER BY id`, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	type event struct {
		kind, actor, from, to string
		fromAt, toAt          *time.Time
		message               string
	}
	var got []event
	for rows.Next() {
		var e event
		if err := rows.Scan(&e.kind, &e.actor, &e.from, &e.to, &e.fromAt, &e.toAt, &e.message); err != nil {
			t.Fatal(err)
		}
		got = append(got, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	type want struct {
		kind, actor, from, to string
		fromAt, toAt          time.Time
		message               string
	}
	var none time.Time
	for i, w := range []want{
		{"created", "client", "confirmed", "confirmed", none, at(12, 0), ""},
		{"moved", "master", "confirmed", "confirmed", at(12, 0), at(16, 0), "Заболела, извините"},
		{"moved", "master", "confirmed", "confirmed", at(16, 0), at(12, 0), ""},
		{"moved", "master", "confirmed", "confirmed", at(12, 0), at(16, 0), ""},
		{"moved", "master", "confirmed", "confirmed", at(16, 0), at(17, 0), ""},
		{"accepted", "client", "confirmed", "confirmed", none, none, ""},
		{"moved", "client", "confirmed", "confirmed", at(17, 0), at(16, 30), ""},
		{"status", "master", "confirmed", "cancelled_master", none, none, "Уезжаю"},
		{"moved", "client", "cancelled_master", "confirmed", at(16, 30), at(11, 0), ""},
	} {
		if i >= len(got) {
			t.Fatalf("%d events, want more: %+v", len(got), got)
		}
		g := got[i]
		sameTime := func(p *time.Time, w time.Time) bool { return (p == nil) == w.IsZero() && (p == nil || p.Equal(w)) }
		if g.kind != w.kind || g.actor != w.actor || g.from != w.from || g.to != w.to || g.message != w.message ||
			!sameTime(g.fromAt, w.fromAt) || !sameTime(g.toAt, w.toAt) {
			t.Errorf("event %d = %+v, want %+v", i, g, w)
		}
	}
	if len(got) != 9 {
		t.Errorf("%d events, want 9", len(got))
	}
}
