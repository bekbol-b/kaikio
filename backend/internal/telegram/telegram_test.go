package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestClient(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/botSECRET/sendMessage":
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Error(err)
			}
			w.Write([]byte(`{"ok":true,"result":{}}`))
		case "/botSECRET/getMe":
			w.Write([]byte(`{"ok":true,"result":{"username":"kaikio_bot"}}`))
		default:
			w.Write([]byte(`{"ok":false,"description":"Forbidden: bot was blocked by the user"}`))
		}
	}))
	defer srv.Close()
	c := Client{Token: "SECRET", BaseURL: srv.URL}
	ctx := context.Background()

	if err := c.Send(ctx, 42, "Привет"); err != nil {
		t.Fatal(err)
	}
	if got["chat_id"] != float64(42) || got["text"] != "Привет" {
		t.Fatalf("sent %v", got)
	}
	if name, err := c.Username(ctx); err != nil || name != "kaikio_bot" {
		t.Fatalf("username %q, %v", name, err)
	}
	if err := c.call(ctx, "other", nil, nil); err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("api error = %v", err)
	}
	// A network error must not print the URL, which holds the token.
	bad := Client{Token: "SECRET", BaseURL: "http://127.0.0.1:1"}
	if err := bad.Send(ctx, 1, "x"); err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("network error = %v", err)
	}
}

func TestStartUsername(t *testing.T) {
	var calls atomic.Int32
	hang := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/botSLOW/"):
			calls.Add(1)
			<-hang // answers only when the test ends
		case strings.HasPrefix(r.URL.Path, "/botWRONG/"):
			calls.Add(1)
			w.Write([]byte(`{"ok":false,"description":"Unauthorized"}`))
		case calls.Add(1) < 3:
			// Telegram didn't answer: the connection drops, as in "getMe: EOF".
			conn, _, _ := w.(http.Hijacker).Hijack()
			conn.Close()
		default:
			w.Write([]byte(`{"ok":true,"result":{"username":"kaikio_bot"}}`))
		}
	}))
	defer srv.Close()
	defer close(hang)
	ctx := context.Background()

	name, err := Client{Token: "SECRET", BaseURL: srv.URL}.StartUsername(ctx, 5, time.Millisecond)
	if err != nil || name != "kaikio_bot" || calls.Load() != 3 {
		t.Fatalf("got %q, %v after %d calls", name, err, calls.Load())
	}
	calls.Store(0)
	if _, err := (Client{Token: "WRONG", BaseURL: srv.URL}).StartUsername(ctx, 5, time.Millisecond); err == nil || calls.Load() != 1 {
		t.Fatalf("wrong token: %v after %d calls", err, calls.Load())
	}
	calls.Store(-10) // never answers
	if _, err := (Client{Token: "SECRET", BaseURL: srv.URL}).StartUsername(ctx, 3, time.Millisecond); err == nil || calls.Load() != -7 {
		t.Fatalf("gave up with %v after %d calls", err, calls.Load()+10)
	}
	calls.Store(0)
	begin := time.Now()
	if _, err := (Client{Token: "SLOW", BaseURL: srv.URL}).StartUsername(ctx, 2, 10*time.Millisecond); err == nil || calls.Load() != 2 {
		t.Fatalf("hanging telegram: %v after %d calls", err, calls.Load())
	}
	if d := time.Since(begin); d > 2*time.Second {
		t.Fatalf("hanging telegram held the start for %v", d)
	}
}
