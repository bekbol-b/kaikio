package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"kaikio/internal/models"
)

func TestCleanTexts(t *testing.T) {
	got, ok := cleanServiceTexts(map[string]models.ServiceText{
		"en": {Name: " Manicure ", Details: map[string]string{"lasts": "3–4 weeks", "prepare": " "}},
		"ky": {Name: " ", Details: map[string]string{"prepare": ""}},
	})
	if !ok || len(got) != 1 || got["en"].Name != "Manicure" || len(got["en"].Details) != 1 {
		t.Fatalf("got %+v, %v", got, ok)
	}
	for _, in := range []map[string]models.ServiceText{
		{"de": {Name: "Maniküre"}},
		{"en": {Name: strings.Repeat("a", maxServiceName+1)}},
		{"en": {Details: map[string]string{"price": "1"}}},
	} {
		if _, ok := cleanServiceTexts(in); ok {
			t.Errorf("accepted %+v", in)
		}
	}
	if _, ok := cleanMasterTexts(map[string]models.MasterText{"ru": {Bio: strings.Repeat("я", maxBioText+1)}}); ok {
		t.Error("long bio accepted")
	}
	if got, ok := cleanMasterTexts(map[string]models.MasterText{"ky": {About: map[string]string{"experience": "6 жыл"}}}); !ok || got["ky"].About["experience"] != "6 жыл" {
		t.Errorf("got %+v, %v", got, ok)
	}
}

// Translations are saved, kept when an older client leaves them out, and
// reach the booking page.
func TestTranslations(t *testing.T) {
	env := newTestEnv(t)
	m := &client{t: t, base: env.srv.URL}
	var auth struct {
		Token string `json:"token"`
	}
	m.do("POST", "/api/register", map[string]string{"email": "aiza@example.com", "password": "nails-in-osh-2026"}, http.StatusCreated, &auth)
	m.token = auth.Token
	profile := map[string]any{"slug": "aiza-nails", "display_name": "Aiza", "bio": "Мастер маникюра", "locale": "ru",
		"translations": map[string]any{"en": map[string]any{"bio": "Nail artist", "about": map[string]string{"experience": "6 years"}}}}
	m.do("PUT", "/api/master", profile, http.StatusCreated, nil)
	delete(profile, "translations")
	m.do("PUT", "/api/master", profile, http.StatusOK, nil)
	profile["translations"] = map[string]any{"de": map[string]string{"bio": "x"}}
	m.do("PUT", "/api/master", profile, http.StatusBadRequest, nil)

	type svc struct {
		ID           int64                         `json:"id"`
		Translations map[string]models.ServiceText `json:"translations"`
	}
	var s svc
	m.do("POST", "/api/master/services", map[string]any{"name": "Маникюр", "price": 800, "duration_min": 60,
		"translations": map[string]any{"ky": map[string]any{"name": "Маникюр", "description": "Гель-лак менен"}, "en": map[string]any{}}},
		http.StatusCreated, &s)
	if len(s.Translations) != 1 || s.Translations["ky"].Description != "Гель-лак менен" {
		t.Fatalf("translations = %+v", s.Translations)
	}
	path := "/api/master/services/" + strconv.FormatInt(s.ID, 10)
	m.do("PUT", path, map[string]any{"name": "Маникюр", "price": 900, "duration_min": 60}, http.StatusOK, &s)
	if s.Translations["ky"].Name != "Маникюр" {
		t.Fatalf("translations lost on update: %+v", s.Translations)
	}
	m.do("PUT", path, map[string]any{"name": "Маникюр", "price": 900, "duration_min": 60,
		"translations": map[string]any{"ky": map[string]any{"details": map[string]string{"hobby": "x"}}}}, http.StatusBadRequest, nil)

	var page struct {
		Translations map[string]models.MasterText `json:"translations"`
		Services     []svc                        `json:"services"`
	}
	(&client{t: t, base: env.srv.URL}).do("GET", "/api/public/masters/aiza-nails", nil, http.StatusOK, &page)
	if page.Translations["en"].Bio != "Nail artist" || page.Translations["en"].About["experience"] != "6 years" {
		t.Fatalf("master translations = %+v", page.Translations)
	}
	if len(page.Services) != 1 || page.Services[0].Translations["ky"].Name != "Маникюр" {
		t.Fatalf("services = %+v", page.Services)
	}
}
