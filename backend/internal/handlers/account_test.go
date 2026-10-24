package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"testing"
)

type apiErr struct {
	Error string `json:"error"`
}

type authOut struct {
	Token string `json:"token"`
	User  struct {
		Email string `json:"email"`
	} `json:"user"`
}

// Integration test of password rules, password and email changes and the
// reset link; see testServer.
func TestAccountSecurity(t *testing.T) {
	srv, box := testServerWithMail(t)
	phone := &client{t: t, base: srv.URL}

	// Weak passwords are refused with a reason.
	for pw, code := range map[string]string{
		"short":                "password_short",
		"qwerty123":            "password_common",
		"aiza.nails@gmail.com": "password_like_email",
		"aiza.nails-secret":    "password_like_email",
	} {
		var e apiErr
		phone.do("POST", "/api/register", map[string]string{"email": "aiza.nails@gmail.com", "password": pw}, http.StatusBadRequest, &e)
		if e.Error != code {
			t.Errorf("password %q: error %q, want %q", pw, e.Error, code)
		}
	}

	var a authOut
	phone.do("POST", "/api/register", map[string]string{"email": "aiza.nails@gmail.com", "password": "nails-in-osh-2026"}, http.StatusCreated, &a)
	phone.token = a.Token

	// The same master is also signed in on a laptop.
	laptop := &client{t: t, base: srv.URL}
	laptop.do("POST", "/api/login", map[string]string{"email": "aiza.nails@gmail.com", "password": "nails-in-osh-2026"}, http.StatusOK, &a)
	laptop.token = a.Token

	// Changing the password needs the current one, keeps this device signed
	// in and signs out the others.
	var e apiErr
	phone.do("POST", "/api/me/password", map[string]string{"current_password": "wrong-password", "new_password": "sunny-bishkek-77"}, http.StatusBadRequest, &e)
	if e.Error != "current_password_wrong" {
		t.Fatalf("wrong current password: %q", e.Error)
	}
	phone.do("POST", "/api/me/password", map[string]string{"current_password": "nails-in-osh-2026", "new_password": "sunny-bishkek-77"}, http.StatusOK, &a)
	oldPhoneToken := phone.token
	phone.token = a.Token
	phone.do("GET", "/api/me", nil, http.StatusOK, nil)
	laptop.do("GET", "/api/me", nil, http.StatusUnauthorized, nil)
	(&client{t: t, base: srv.URL, token: oldPhoneToken}).do("GET", "/api/me", nil, http.StatusUnauthorized, nil)

	// "Forgot password" answers the same for unknown emails and sends nothing.
	anon := &client{t: t, base: srv.URL}
	anon.do("POST", "/api/password/forgot", map[string]string{"email": "nobody@example.com"}, http.StatusNoContent, nil)
	anon.do("POST", "/api/password/forgot", map[string]string{"email": " Aiza.Nails@gmail.com "}, http.StatusNoContent, nil)
	msg := box.next(t)
	if msg.To != "aiza.nails@gmail.com" {
		t.Fatalf("reset email went to %q", msg.To)
	}
	link := regexp.MustCompile(`https://app\.example\.com/reset\?token=([a-f0-9]{64})`).FindStringSubmatch(msg.Text)
	if link == nil {
		t.Fatalf("no reset link in:\n%s", msg.Text)
	}
	token := link[1]

	// A weak password doesn't use up the link; a good one signs in and
	// signs out everyone else; the link then stops working.
	anon.do("POST", "/api/password/reset", map[string]string{"token": token, "password": "12345678"}, http.StatusBadRequest, &e)
	if e.Error != "password_common" {
		t.Fatalf("weak reset password: %q", e.Error)
	}
	anon.do("POST", "/api/password/reset", map[string]string{"token": token, "password": "rainy-osh-2026"}, http.StatusOK, &a)
	anon.token = a.Token
	anon.do("GET", "/api/me", nil, http.StatusOK, nil)
	phone.do("GET", "/api/me", nil, http.StatusUnauthorized, nil)
	anon.do("POST", "/api/password/reset", map[string]string{"token": token, "password": "another-pass-2026"}, http.StatusBadRequest, &e)
	if e.Error != "reset_link_invalid" {
		t.Fatalf("reused link: %q", e.Error)
	}
	anon.do("POST", "/api/login", map[string]string{"email": "aiza.nails@gmail.com", "password": "rainy-osh-2026"}, http.StatusOK, nil)

	// A link requested before an email change dies with the change.
	anon.do("POST", "/api/password/forgot", map[string]string{"email": "aiza.nails@gmail.com"}, http.StatusNoContent, nil)
	staleToken := regexp.MustCompile(`token=([a-f0-9]{64})`).FindStringSubmatch(box.next(t).Text)[1]

	// The email moves to a new address; the old one is told about it.
	anon.do("POST", "/api/me/email", map[string]string{"email": "aiza@example.com", "password": "wrong-password"}, http.StatusBadRequest, nil)
	anon.do("POST", "/api/me/email", map[string]string{"email": "aiza@example.com", "password": "rainy-osh-2026"}, http.StatusOK, &a)
	if a.User.Email != "aiza@example.com" {
		t.Fatalf("email after change = %q", a.User.Email)
	}
	if notice := box.next(t); notice.To != "aiza.nails@gmail.com" {
		t.Fatalf("change notice went to %q", notice.To)
	}
	anon.do("POST", "/api/password/reset", map[string]string{"token": staleToken, "password": "another-pass-2026"}, http.StatusBadRequest, nil)
	anon.do("POST", "/api/login", map[string]string{"email": "aiza@example.com", "password": "rainy-osh-2026"}, http.StatusOK, nil)

	// The new email can't be one that another master already uses.
	other := &client{t: t, base: srv.URL}
	other.do("POST", "/api/register", map[string]string{"email": "bermet@example.com", "password": "barber-in-bishkek-9"}, http.StatusCreated, &a)
	other.token = a.Token
	other.do("POST", "/api/me/email", map[string]string{"email": "aiza@example.com", "password": "barber-in-bishkek-9"}, http.StatusConflict, nil)
}

func TestLoginRateLimit(t *testing.T) {
	srv := testServer(t)
	c := &client{t: t, base: srv.URL}
	c.do("POST", "/api/register", map[string]string{"email": "aiza@example.com", "password": "nails-in-osh-2026"}, http.StatusCreated, nil)

	wrong := map[string]string{"email": "aiza@example.com", "password": "guess-number-x"}
	for i := 0; i < 10; i++ {
		c.do("POST", "/api/login", wrong, http.StatusUnauthorized, nil)
	}
	// Even the right password is refused until the window passes.
	body, _ := json.Marshal(map[string]string{"email": "aiza@example.com", "password": "nails-in-osh-2026"})
	resp, err := http.Post(srv.URL+"/api/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("11th attempt: status %d, Retry-After %q", resp.StatusCode, resp.Header.Get("Retry-After"))
	}
}
