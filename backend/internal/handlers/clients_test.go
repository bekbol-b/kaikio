package handlers

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"kaikio/internal/client"
)

// Integration test of manual bookings and the client base; see testServer.
func TestManualBookingAndClients(t *testing.T) {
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
	var clients []client.Client
	m.do("GET", "/api/master/clients", nil, http.StatusOK, &clients)
	if len(clients) != 1 || clients[0].Phone != "+996555123456" || clients[0].Bookings != 1 {
		t.Fatalf("clients = %+v", clients)
	}

	path := "/api/master/clients/" + url.PathEscape("+996555123456")
	m.do("PUT", path+"/note", map[string]string{"note": "  likes short nails "}, http.StatusOK, nil)
	var card struct {
		Client   client.Client `json:"client"`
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
	m.do("PUT", "/api/master/clients/"+url.PathEscape("+996700000000")+"/note", map[string]string{"note": "x"}, http.StatusNotFound, nil)
	m.do("PUT", path+"/note", map[string]string{"note": strings.Repeat("я", client.MaxNote+1)}, http.StatusBadRequest, nil)

	// The new tables of ADR 0013 get the same: the master is the owner and
	// the one person on staff, and the client row has the latest name and
	// the note.
	book["starts_at"] = day + "T16:00"
	book["client_name"] = "Бермет Касымова"
	m.do("POST", "/api/master/bookings", book, http.StatusCreated, nil)
	m.do("PUT", "/api/master", map[string]string{"slug": "aiza-nails", "display_name": "Aiza K."}, http.StatusOK, nil)
	var owners, staff, wrong int
	var name, note string
	err := env.pool.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM business_members WHERE role = 'owner'),
		(SELECT count(*) FROM staff WHERE display_name = 'Aiza K.' AND user_id IS NOT NULL),
		(SELECT count(*) FROM bookings b JOIN staff s ON s.id = b.staff_id JOIN clients c ON c.id = b.client_id
		  WHERE c.phone <> b.client_phone OR s.master_id <> b.master_id),
		(SELECT name FROM clients WHERE phone = '+996555123456'),
		(SELECT note FROM clients WHERE phone = '+996555123456')`).Scan(&owners, &staff, &wrong, &name, &note)
	if err != nil {
		t.Fatal(err)
	}
	if owners != 1 || staff != 1 || wrong != 0 || name != "Бермет Касымова" || note != "likes short nails" {
		t.Errorf("owners %d, staff %d, wrong bookings %d, client %q with note %q", owners, staff, wrong, name, note)
	}

	// The list counts both bookings under the latest name; neither is a
	// visit yet, and the next one is the earlier of the two.
	m.do("GET", "/api/master/clients", nil, http.StatusOK, &clients)
	if len(clients) != 1 || clients[0].Name != "Бермет Касымова" || clients[0].Bookings != 2 || clients[0].Visits != 0 ||
		clients[0].LastVisit != nil || clients[0].NextAt == nil || clients[0].NextAt.Format("15:04") != clients[0].FirstAt.Format("15:04") {
		t.Errorf("clients = %+v", clients)
	}
}
