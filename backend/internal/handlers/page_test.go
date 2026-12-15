package handlers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"kaikio/internal/models"
)

// The real index.html, so a change to its tags can't silently break previews.
func appShell(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../../frontend/web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWithPreview(t *testing.T) {
	m := &models.Master{Slug: "aiza-nails", DisplayName: `Айза "Nails"`, Locale: "ky"}
	services := []models.Service{{Name: "Маникюр", Price: 800}, {Name: "Педикюр", Price: 1500}}
	out := withPreview(appShell(t), preview(m, services, "https://kaikio.com"))

	for _, want := range []string{
		`<html lang="ky"`,
		`<title>Айза &#34;Nails&#34; — онлайн жазылуу</title>`,
		`<meta property="og:title" content="Айза &#34;Nails&#34; — онлайн жазылуу" />`,
		"<meta property=\"og:description\" content=\"Маникюр 800\u00a0сом · Педикюр 1\u00a0500\u00a0сом\" />",
		`<meta property="og:url" content="https://kaikio.com/aiza-nails" />`,
		`<meta property="og:image" content="https://kaikio.com/og.png" />`,
		`<div id="root"></div>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s", want)
		}
	}
	for _, tag := range []string{`property="og:title"`, `property="og:description"`, `<title>`} {
		if n := strings.Count(out, tag); n != 1 {
			t.Errorf("%s appears %d times", tag, n)
		}
	}
}

// A name with "$1" must stay as typed: regexp replacement would expand it.
func TestWithPreviewDollar(t *testing.T) {
	m := &models.Master{Slug: "cash", DisplayName: "Cash $1 $$ ${x}", Locale: "ru"}
	out := withPreview(appShell(t), preview(m, nil, "https://kaikio.com"))
	if !strings.Contains(out, "<title>Cash $1 $$ ${x} — ") {
		t.Fatalf("title changed:\n%s", out)
	}
}

func TestPreviewDescription(t *testing.T) {
	services := []models.Service{{Name: "A", Price: 1}, {Name: "B", Price: 2}, {Name: "C", Price: 3}, {Name: "D", Price: 4}}
	tests := []struct {
		name string
		m    models.Master
		svc  []models.Service
		want string
	}{
		{"bio wins", models.Master{Bio: "Ногти  и\nброви", Locale: "ru"}, services, "Ногти и брови"},
		{"first three services", models.Master{Locale: "en"}, services, "A 1\u00a0som · B 2\u00a0som · C 3\u00a0som · …"},
		{"address when nothing else", models.Master{Address: "Бишкек, Киевская 1", Locale: "ru"}, nil, "Бишкек, Киевская 1"},
		{"long bio is cut", models.Master{Bio: strings.Repeat("я", 300), Locale: "ru"}, nil, strings.Repeat("я", 199) + "…"},
	}
	for _, tt := range tests {
		if got := preview(&tt.m, tt.svc, "").Description; got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

// Integration test against Postgres; see testServer.
func TestMasterPage(t *testing.T) {
	srv := testServer(t)
	m := &apiClient{t: t, base: srv.URL}
	var auth struct {
		Token string `json:"token"`
	}
	m.do("POST", "/api/register", map[string]string{"email": "aiza@example.com", "password": "nails-in-osh-2026"}, http.StatusCreated, &auth)
	m.token = auth.Token
	m.do("PUT", "/api/master", map[string]string{"slug": "aiza-nails", "display_name": "Aiza", "bio": "Маникюр в центре"}, http.StatusCreated, nil)

	get := func(slug string) (int, string) {
		resp, err := http.Get(srv.URL + "/api/public/pages/" + slug)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	if code, body := get("Aiza-Nails"); code != 200 || !strings.Contains(body, `content="Маникюр в центре"`) {
		t.Fatalf("page: %d\n%s", code, body)
	}
	if code, body := get("nobody-here"); code != 404 || !strings.Contains(body, `<div id="root">`) {
		t.Fatalf("unknown slug: %d", code)
	}

	// A hidden page is not found either.
	m.do("PUT", "/api/master", map[string]any{"slug": "aiza-nails", "display_name": "Aiza", "is_published": false}, http.StatusOK, nil)
	if code, _ := get("aiza-nails"); code != 404 {
		t.Fatalf("hidden page: %d", code)
	}
}

func TestMoney(t *testing.T) {
	for n, want := range map[int]string{0: "0", 800: "800", 1500: "1\u00a0500", 25000: "25\u00a0000", 1234567: "1\u00a0234\u00a0567"} {
		if got := money(n); got != want {
			t.Errorf("money(%d) = %q, want %q", n, got, want)
		}
	}
}

// After a deploy the shell must change at once: the old one points to
// asset files the new frontend no longer has.
func TestCachedShell(t *testing.T) {
	version, fetches := "v1", 0
	var down bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		fetches++
		w.Header().Set("ETag", `"`+version+`"`)
		if r.Header.Get("If-None-Match") == `"`+version+`"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		io.WriteString(w, "<html>"+version+"</html>")
	}))
	defer srv.Close()
	shell := CachedShell(srv.URL)
	get := func() string {
		s, err := shell(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	// Twice: the second call comes from the cache.
	for range 2 {
		if s := get(); s != "<html>v1</html>" {
			t.Fatalf("first version: %q", s)
		}
	}
	version = "v2"
	if s := get(); s != "<html>v2</html>" {
		t.Fatalf("after deploy: %q", s)
	}
	down = true
	if s := get(); s != "<html>v2</html>" {
		t.Fatalf("frontend down: %q", s)
	}
	if fetches != 3 {
		t.Fatalf("%d fetches", fetches)
	}
}
