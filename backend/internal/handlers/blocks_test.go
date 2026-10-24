package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
)

func TestCleanBlocks(t *testing.T) {
	got, ok := cleanBlocks(map[string]string{"includes": "  Снятие, форма  ", "lasts": " "}, serviceBlocks)
	if !ok || len(got) != 1 || got["includes"] != "Снятие, форма" {
		t.Fatalf("got %v, %v", got, ok)
	}
	if _, ok := cleanBlocks(map[string]string{"price": "x"}, serviceBlocks); ok {
		t.Fatal("unknown key accepted")
	}
	if _, ok := cleanBlocks(map[string]string{"experience": strings.Repeat("я", maxBlockText+1)}, aboutBlocks); ok {
		t.Fatal("long text accepted")
	}
}

// Description blocks are saved, kept when an older client leaves them out,
// and reach the booking page.
func TestDescriptionBlocks(t *testing.T) {
	env := newTestEnv(t)
	m := &client{t: t, base: env.srv.URL}
	var auth struct {
		Token string `json:"token"`
	}
	m.do("POST", "/api/register", map[string]string{"email": "aiza@example.com", "password": "nails-in-osh-2026"}, http.StatusCreated, &auth)
	m.token = auth.Token
	profile := map[string]any{"slug": "aiza-nails", "display_name": "Aiza", "bio": "Мастер маникюра",
		"about": map[string]string{"experience": "6 лет", "materials": "Kodi, Luxio"}}
	m.do("PUT", "/api/master", profile, http.StatusCreated, nil)
	delete(profile, "about")
	profile["bio"] = "Мастер маникюра в Бишкеке"
	m.do("PUT", "/api/master", profile, http.StatusOK, nil)
	m.do("PUT", "/api/master", map[string]any{"slug": "aiza-nails", "display_name": "Aiza", "about": map[string]string{"hobby": "x"}},
		http.StatusBadRequest, nil)

	type svc struct {
		ID      int64             `json:"id"`
		Details map[string]string `json:"details"`
	}
	var s svc
	m.do("POST", "/api/master/services", map[string]any{"name": "Маникюр", "price": 800, "duration_min": 60,
		"details": map[string]string{"includes": "Снятие, форма, покрытие", "lasts": "3–4 недели", "prepare": ""}}, http.StatusCreated, &s)
	if len(s.Details) != 2 {
		t.Fatalf("details = %v", s.Details)
	}
	path := "/api/master/services/" + strconv.FormatInt(s.ID, 10)
	m.do("PUT", path, map[string]any{"name": "Маникюр", "price": 900, "duration_min": 60}, http.StatusOK, &s)
	if s.Details["lasts"] != "3–4 недели" {
		t.Fatalf("details lost on update: %v", s.Details)
	}
	s = svc{} // decoding {} into the old map would keep its keys
	m.do("PUT", path, map[string]any{"name": "Маникюр", "price": 900, "duration_min": 60, "details": map[string]string{}}, http.StatusOK, &s)
	if len(s.Details) != 0 {
		t.Fatalf("details not cleared: %v", s.Details)
	}
	m.do("PUT", path, map[string]any{"name": "Маникюр", "price": 900, "duration_min": 60,
		"details": map[string]string{"aftercare": "Не мочить руки 2 часа"}}, http.StatusOK, nil)

	var page struct {
		Bio      string            `json:"bio"`
		About    map[string]string `json:"about"`
		Services []svc             `json:"services"`
	}
	(&client{t: t, base: env.srv.URL}).do("GET", "/api/public/masters/aiza-nails", nil, http.StatusOK, &page)
	if page.Bio != "Мастер маникюра в Бишкеке" || page.About["experience"] != "6 лет" || page.About["materials"] != "Kodi, Luxio" ||
		len(page.Services) != 1 || page.Services[0].Details["aftercare"] != "Не мочить руки 2 часа" {
		t.Fatalf("page = %+v", page)
	}
}
