package handlers

import (
	"net/http"
	"strconv"
	"testing"
	"time"
)

// Integration test of schedule templates and shift cycles; see testServer.
func TestScheduleTemplates(t *testing.T) {
	srv := testServer(t)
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

	type cycle struct {
		On    int    `json:"on"`
		Off   int    `json:"off"`
		Start string `json:"start"`
	}
	var sched struct {
		Template     string `json:"template"`
		Cycle        *cycle `json:"cycle"`
		WorkingHours []struct {
			Weekday int `json:"weekday"`
		} `json:"working_hours"`
	}

	// A new master starts on 6/1 with no cycle.
	m.do("GET", "/api/master/schedule", nil, http.StatusOK, &sched)
	if sched.Template != "6/1" || sched.Cycle != nil || len(sched.WorkingHours) != 6 {
		t.Fatalf("new master schedule = %+v", sched)
	}

	// 2/2 works every weekday, so the cycle alone decides the days.
	var week []map[string]any
	for d := 1; d <= 7; d++ {
		week = append(week, map[string]any{"weekday": d, "start": "10:00", "end": "20:00"})
	}
	bishkek, _ := time.LoadLocation("Asia/Bishkek")
	today := time.Now().In(bishkek)
	tomorrow := today.AddDate(0, 0, 1).Format(time.DateOnly)

	m.do("PUT", "/api/master/schedule/hours", map[string]any{"template": "2/2", "working_hours": week}, http.StatusBadRequest, nil)
	m.do("PUT", "/api/master/schedule/hours", map[string]any{"template": "2/2", "working_hours": week,
		"cycle": cycle{On: 2, Off: 0, Start: tomorrow}}, http.StatusBadRequest, nil)
	m.do("PUT", "/api/master/schedule/hours", map[string]any{"template": "4/3", "working_hours": week}, http.StatusBadRequest, nil)
	m.do("PUT", "/api/master/schedule/hours", map[string]any{"template": "2/2", "working_hours": week,
		"cycle": cycle{On: 2, Off: 2, Start: tomorrow}}, http.StatusOK, &sched)
	if sched.Template != "2/2" || sched.Cycle == nil || *sched.Cycle != (cycle{2, 2, tomorrow}) || len(sched.WorkingHours) != 7 {
		t.Fatalf("2/2 schedule = %+v", sched)
	}

	// Clients see slots only on working days of the cycle: today is the
	// last day off before it starts, then 2 on, 2 off, 2 on.
	var slots struct {
		Days []struct {
			Date  string `json:"date"`
			Slots []any  `json:"slots"`
		} `json:"days"`
	}
	c := &apiClient{t: t, base: srv.URL}
	path := "/api/public/masters/aiza-nails/slots?days=7&date=" + today.Format(time.DateOnly) + "&service_id=" + strconv.FormatInt(svc.ID, 10)
	c.do("GET", path, nil, http.StatusOK, &slots)
	works := []bool{false, true, true, false, false, true, true}
	for i, d := range slots.Days {
		if got := len(d.Slots) > 0; got != works[i] {
			t.Errorf("%s: has slots = %v, want %v", d.Date, got, works[i])
		}
	}

	// A day off can't be booked directly either.
	dayOff := time.Date(today.Year(), today.Month(), today.Day()+3, 12, 0, 0, 0, bishkek)
	c.do("POST", "/api/public/masters/aiza-nails/bookings", map[string]any{"service_id": svc.ID, "starts_at": dayOff,
		"client_name": "Bermet", "client_phone": "+996 555 123 456"}, http.StatusConflict, nil)

	// Back to a weekly template: the cycle is gone.
	m.do("PUT", "/api/master/schedule/hours", map[string]any{"template": "5/2", "working_hours": week[:5]}, http.StatusOK, &sched)
	if sched.Template != "5/2" || sched.Cycle != nil {
		t.Fatalf("5/2 schedule = %+v", sched)
	}
}
