// Spike: Telegram Login (OIDC) UX probe. Throwaway code, never merged into main.
// No database, no accounts: it only runs the login and shows what Telegram returns.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/nyaruka/phonenumbers"
	"golang.org/x/oauth2"
)

const issuer = "https://oauth.telegram.org"

// attempt is what we remember between /login and /callback, keyed by a cookie.
type attempt struct {
	State, Verifier, Nonce, Scope string
	UserAgent                     string
	Created                       time.Time
}

type app struct {
	conf     oauth2.Config
	verifier *oidc.IDTokenVerifier
	mu       sync.Mutex
	attempts map[string]attempt
}

func main() {
	clientID, secret, redirect := os.Getenv("CLIENT_ID"), os.Getenv("CLIENT_SECRET"), os.Getenv("REDIRECT_URL")
	if clientID == "" || secret == "" || redirect == "" {
		log.Fatal("set CLIENT_ID, CLIENT_SECRET, REDIRECT_URL (see README.md)")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3200"
	}

	// Endpoints are hardcoded from Telegram's docs so the spike does not depend on
	// discovery quirks; JWKS keys are still fetched and checked for every token.
	keys := oidc.NewRemoteKeySet(context.Background(), issuer+"/.well-known/jwks.json")
	a := &app{
		conf: oauth2.Config{
			ClientID: clientID, ClientSecret: secret, RedirectURL: redirect,
			Endpoint: oauth2.Endpoint{
				AuthURL: issuer + "/auth", TokenURL: issuer + "/token",
				AuthStyle: oauth2.AuthStyleInHeader,
			},
		},
		verifier: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: clientID,
			SupportedSigningAlgs: []string{oidc.RS256, oidc.ES256, oidc.EdDSA}}),
		attempts: map[string]attempt{},
	}

	http.HandleFunc("/", a.index)
	http.HandleFunc("/login", a.login)
	http.HandleFunc("/callback", a.callback)
	log.Printf("listening on :%s, redirect %s", port, redirect)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func random() string {
	b := make([]byte, 24)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (a *app) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	render(w, "start", map[string]any{"UA": r.UserAgent()})
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	scope := "openid profile phone"
	if r.URL.Query().Get("phone") == "no" {
		scope = "openid profile"
	}
	at := attempt{State: random(), Verifier: oauth2.GenerateVerifier(), Nonce: random(),
		Scope: scope, UserAgent: r.UserAgent(), Created: time.Now()}
	id := random()
	a.mu.Lock()
	a.attempts[id] = at
	a.mu.Unlock()

	http.SetCookie(w, &http.Cookie{Name: "spike_attempt", Value: id, Path: "/", MaxAge: 600,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})

	conf := a.conf
	conf.Scopes = strings.Fields(scope)
	http.Redirect(w, r, conf.AuthCodeURL(at.State,
		oauth2.S256ChallengeOption(at.Verifier), oidc.Nonce(at.Nonce)), http.StatusFound)
}

func (a *app) callback(w http.ResponseWriter, r *http.Request) {
	res := map[string]any{"UA": r.UserAgent(), "Query": r.URL.RawQuery}
	defer func() { render(w, "result", res) }()

	// Did the cookie survive the trip to Telegram and back (same browser)?
	c, err := r.Cookie("spike_attempt")
	if err != nil {
		res["Error"] = "cookie spike_attempt is missing: returned to a different browser or the cookie was dropped"
		return
	}
	a.mu.Lock()
	at, ok := a.attempts[c.Value]
	delete(a.attempts, c.Value) // single use
	a.mu.Unlock()
	if !ok {
		res["Error"] = "unknown or already used attempt"
		return
	}
	res["StartUA"], res["Scope"] = at.UserAgent, at.Scope
	res["SameUA"] = at.UserAgent == r.UserAgent()
	res["Elapsed"] = time.Since(at.Created).Round(time.Second).String()

	q := r.URL.Query()
	if e := q.Get("error"); e != "" {
		res["Error"] = "Telegram returned error=" + e + " " + q.Get("error_description")
		return
	}
	if q.Get("state") != at.State {
		res["Error"] = "state mismatch"
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	tok, err := a.conf.Exchange(ctx, q.Get("code"), oauth2.VerifierOption(at.Verifier))
	if err != nil {
		res["Error"] = "token exchange: " + err.Error()
		return
	}
	raw, _ := tok.Extra("id_token").(string)
	if raw == "" {
		res["Error"] = "no id_token in token response"
		return
	}
	res["Header"] = jwtHeader(raw)

	idt, err := a.verifier.Verify(ctx, raw)
	if err != nil {
		res["Error"] = "id_token verification: " + err.Error()
		return
	}
	var claims map[string]any
	idt.Claims(&claims)
	pretty, _ := json.MarshalIndent(claims, "", "  ")
	res["Claims"] = string(pretty)
	res["NonceOK"] = idt.Nonce == at.Nonce
	res["NonceGot"] = idt.Nonce

	if p, ok := claims["phone_number"].(string); ok {
		res["Phone"] = normalize(p)
	} else {
		res["Phone"] = "no phone_number claim"
	}
}

// normalize shows how layer 1 (format) would treat the number Telegram gave us.
func normalize(raw string) string {
	in := raw
	if !strings.HasPrefix(in, "+") {
		in = "+" + in
	}
	n, err := phonenumbers.Parse(in, "")
	if err != nil {
		return fmt.Sprintf("raw %q: parse error %v", raw, err)
	}
	return fmt.Sprintf("raw %q -> E.164 %s, region %s, valid %v, type %v",
		raw, phonenumbers.Format(n, phonenumbers.E164), phonenumbers.GetRegionCodeForNumber(n),
		phonenumbers.IsValidNumber(n), phonenumbers.GetNumberType(n))
}

func jwtHeader(raw string) string {
	part, _, _ := strings.Cut(raw, ".")
	b, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return "undecodable"
	}
	return string(b)
}

var pages = template.Must(template.New("").Parse(`
{{define "head"}}<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Kaikio login spike</title><style>body{font:16px system-ui;margin:16px;max-width:720px}
a.b{display:block;padding:14px;margin:10px 0;background:#2AABEE;color:#fff;text-align:center;border-radius:10px;text-decoration:none}
pre{white-space:pre-wrap;word-break:break-all;background:#f3f3f3;padding:10px;border-radius:8px;font-size:13px}
.err{color:#b00020;font-weight:600}</style>{{end}}
{{define "start"}}{{template "head"}}<h2>Kaikio: Telegram Login test</h2>
<p>Test page only. Nothing is saved.</p>
<a class="b" href="/login">Войти через Telegram (с телефоном)</a>
<a class="b" href="/login?phone=no">Войти без запроса телефона</a>
<p>Browser:</p><pre>{{.UA}}</pre>{{end}}
{{define "result"}}{{template "head"}}<h2>Result</h2>
{{with .Error}}<p class="err">{{.}}</p>{{end}}
<p>Scope: {{.Scope}} · elapsed: {{.Elapsed}} · same browser UA: {{.SameUA}}</p>
<p>Phone: <b>{{.Phone}}</b></p>
<p>Nonce returned and matches: {{.NonceOK}} (got {{printf "%q" .NonceGot}})</p>
<p>Token header:</p><pre>{{.Header}}</pre>
<p>Claims:</p><pre>{{.Claims}}</pre>
<p>Callback query (code is single-use):</p><pre>{{.Query}}</pre>
<p>UA at start:</p><pre>{{.StartUA}}</pre><p>UA now:</p><pre>{{.UA}}</pre>
<a class="b" href="/">Again</a>{{end}}
`))

func render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := pages.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render: %v", err)
	}
}
