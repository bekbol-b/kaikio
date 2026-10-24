package handlers

import (
	"net/http"
	"net/url"
	"testing"
	"time"
)

// Integration test of manual bookings and the client base; see testServer.
func TestManualBookingAndClients(t *testing.T) {
	srv := testServer(t)
	m := &client{t: t, base: srv.URL}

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

	// The master writes a client in by hand, in local time; a typo'd phone is refused.
	day := time.Now().AddDate(0, 0, 3).Format("2006-01-02")
	book := map[string]any{"service_id": svc.ID, "starts_at": day + "T12:00", "client_name": "Bermet", "client_phone": "0555 123 456"}
	m.do("POST", "/api/master/bookings", map[string]any{"service_id": svc.ID, "starts_at": day + "T15:00",
		"client_name": "Bermet", "client_phone": "+996 555 12 34 5"}, http.StatusBadRequest, nil)
	m.do("POST", "/api/master/bookings", book, http.StatusCreated, nil)

	// An overlapping booking is refused even when the master adds it.
	book["starts_at"] = day + "T12:30"
	m.do("POST", "/api/master/bookings", book, http.StatusConflict, nil)

	// The client shows up once, under the normalized phone.
	var clients []Client
	m.do("GET", "/api/master/clients", nil, http.StatusOK, &clients)
	if len(clients) != 1 || clients[0].Phone != "+996555123456" || clients[0].Bookings != 1 {
		t.Fatalf("clients = %+v", clients)
	}

	path := "/api/master/clients/" + url.PathEscape("+996555123456")
	m.do("PUT", path+"/note", map[string]string{"note": "  likes short nails "}, http.StatusOK, nil)
	var card struct {
		Client   Client `json:"client"`
		Bookings []struct {
			ServiceName string `json:"service_name"`
		} `json:"bookings"`
	}
	m.do("GET", path, nil, http.StatusOK, &card)
	if card.Client.Note != "likes short nails" || len(card.Bookings) != 1 || card.Bookings[0].ServiceName != "Manicure" {
		t.Fatalf("client card = %+v", card)
	}

	// Unknown and empty phones are not found, never another client's card.
	m.do("GET", "/api/master/clients/"+url.PathEscape("+996700000000"), nil, http.StatusNotFound, nil)
	m.do("GET", "/api/master/clients/%20", nil, http.StatusNotFound, nil)
	m.do("PUT", "/api/master/clients/%20/note", map[string]string{"note": "x"}, http.StatusNotFound, nil)
}
