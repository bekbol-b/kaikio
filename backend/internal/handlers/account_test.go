package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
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
	phone := &apiClient{t: t, base: srv.URL}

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
	laptop := &apiClient{t: t, base: srv.URL}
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
	(&apiClient{t: t, base: srv.URL, token: oldPhoneToken}).do("GET", "/api/me", nil, http.StatusUnauthorized, nil)

	// "Forgot password" answers the same for unknown emails and sends nothing.
	anon := &apiClient{t: t, base: srv.URL}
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

	// Changing the email only sends a link to the new address; nothing
	// changes until it's opened.
	anon.do("POST", "/api/me/email", map[string]string{"email": "aiza@example.com", "password": "wrong-password"}, http.StatusBadRequest, nil)
	anon.do("POST", "/api/me/email", map[string]string{"email": "aiza.nails@gmail.com", "password": "rainy-osh-2026"}, http.StatusBadRequest, &e)
	if e.Error != "email_same" {
		t.Fatalf("same email: %q", e.Error)
	}
	anon.do("POST", "/api/me/email", map[string]string{"email": "aiza@example.com", "password": "rainy-osh-2026"}, http.StatusAccepted, nil)
	confirm := box.next(t)
	if confirm.To != "aiza@example.com" {
		t.Fatalf("confirmation went to %q", confirm.To)
	}
	emailToken := regexp.MustCompile(`https://app\.example\.com/confirm-email\?token=([a-f0-9]{64})`).FindStringSubmatch(confirm.Text)
	if emailToken == nil {
		t.Fatalf("no confirmation link in:\n%s", confirm.Text)
	}
	anon.do("GET", "/api/me", nil, http.StatusOK, nil)
	anon.do("POST", "/api/login", map[string]string{"email": "aiza.nails@gmail.com", "password": "rainy-osh-2026"}, http.StatusOK, nil)

	// Opening the link moves the account, signs out every device, signs in
	// the one that opened it and tells the old address.
	opener := &apiClient{t: t, base: srv.URL}
	opener.do("POST", "/api/email/confirm", map[string]string{"token": emailToken[1]}, http.StatusOK, &a)
	if a.User.Email != "aiza@example.com" {
		t.Fatalf("email after confirm = %q", a.User.Email)
	}
	opener.token = a.Token
	opener.do("GET", "/api/me", nil, http.StatusOK, nil)
	anon.do("GET", "/api/me", nil, http.StatusUnauthorized, nil)
	if notice := box.next(t); notice.To != "aiza.nails@gmail.com" {
		t.Fatalf("change notice went to %q", notice.To)
	}
	opener.do("POST", "/api/email/confirm", map[string]string{"token": emailToken[1]}, http.StatusBadRequest, &e)
	if e.Error != "email_link_invalid" {
		t.Fatalf("reused email link: %q", e.Error)
	}
	anon.do("POST", "/api/password/reset", map[string]string{"token": staleToken, "password": "another-pass-2026"}, http.StatusBadRequest, nil)
	anon.do("POST", "/api/login", map[string]string{"email": "aiza@example.com", "password": "rainy-osh-2026"}, http.StatusOK, nil)

	// A second request makes the first link useless: it may have had a typo.
	opener.do("POST", "/api/me/email", map[string]string{"email": "aiza.typo@example.com", "password": "rainy-osh-2026"}, http.StatusAccepted, nil)
	typo := regexp.MustCompile(`token=([a-f0-9]{64})`).FindStringSubmatch(box.next(t).Text)[1]
	opener.do("POST", "/api/me/email", map[string]string{"email": "aiza.right@example.com", "password": "rainy-osh-2026"}, http.StatusAccepted, nil)
	box.next(t)
	opener.do("POST", "/api/email/confirm", map[string]string{"token": typo}, http.StatusBadRequest, nil)

	// A password change cancels an email change still waiting for its link.
	opener.do("POST", "/api/me/email", map[string]string{"email": "aiza.new@example.com", "password": "rainy-osh-2026"}, http.StatusAccepted, nil)
	pending := regexp.MustCompile(`token=([a-f0-9]{64})`).FindStringSubmatch(box.next(t).Text)[1]
	opener.do("POST", "/api/me/password", map[string]string{"current_password": "rainy-osh-2026", "new_password": "windy-naryn-2026"}, http.StatusOK, &a)
	opener.token = a.Token
	opener.do("POST", "/api/email/confirm", map[string]string{"token": pending}, http.StatusBadRequest, nil)

	// The new email can't be one that another master already uses.
	other := &apiClient{t: t, base: srv.URL}
	other.do("POST", "/api/register", map[string]string{"email": "bermet@example.com", "password": "barber-in-bishkek-9"}, http.StatusCreated, &a)
	other.token = a.Token
	other.do("POST", "/api/me/email", map[string]string{"email": "aiza@example.com", "password": "barber-in-bishkek-9"}, http.StatusConflict, nil)

	// Taken by the time the link is opened: the link fails, nothing moves.
	other.do("POST", "/api/me/email", map[string]string{"email": "late@example.com", "password": "barber-in-bishkek-9"}, http.StatusAccepted, nil)
	late := regexp.MustCompile(`token=([a-f0-9]{64})`).FindStringSubmatch(box.next(t).Text)[1]
	(&apiClient{t: t, base: srv.URL}).do("POST", "/api/register", map[string]string{"email": "late@example.com", "password": "first-come-2026"}, http.StatusCreated, nil)
	other.do("POST", "/api/email/confirm", map[string]string{"token": late}, http.StatusConflict, nil)
	other.do("GET", "/api/me", nil, http.StatusOK, nil)
}

func TestLoginRateLimit(t *testing.T) {
	srv := testServer(t)
	c := &apiClient{t: t, base: srv.URL}
	c.do("POST", "/api/register", map[string]string{"email": "aiza@example.com", "password": "nails-in-osh-2026"}, http.StatusCreated, nil)

	// Each attempt comes from its own address, so only the per-email limit applies.
	n := 0
	login := func(password string) *http.Response {
		n++
		body, _ := json.Marshal(map[string]string{"email": "aiza@example.com", "password": password})
		req, _ := http.NewRequest("POST", srv.URL+"/api/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Real-IP", "10.0.0."+strconv.Itoa(n))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	// Successful logins don't use up the limit; wrong passwords do.
	for i := 0; i < 5; i++ {
		if s := login("nails-in-osh-2026").StatusCode; s != http.StatusOK {
			t.Fatalf("login %d: %d", i+1, s)
		}
	}
	for i := 0; i < 10; i++ {
		if s := login("guess-number-x").StatusCode; s != http.StatusUnauthorized {
			t.Fatalf("wrong %d: %d", i+1, s)
		}
	}
	// Even the right password is refused until the window passes.
	resp := login("nails-in-osh-2026")
	if resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("after 10 failures: status %d, Retry-After %q", resp.StatusCode, resp.Header.Get("Retry-After"))
	}
}
