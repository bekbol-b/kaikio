package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClient(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/botSECRET/sendMessage":
			json.NewDecoder(r.Body).Decode(&got)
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
