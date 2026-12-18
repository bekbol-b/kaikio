// Package mail sends Kaikio's transactional emails: password reset links
// and security notices. Production sends through the Resend HTTP API; without
// an API key the messages go to the log, which is enough for local dev.
package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}

// Resend sends through https://resend.com. From must be on a domain verified
// in Resend (kaikio.com); ReplyTo is where answers to a notice go.
type Resend struct {
	APIKey  string
	From    string
	ReplyTo string
	Client  *http.Client
}

func (s Resend) Send(ctx context.Context, m Message) error {
	body := map[string]any{
		"from":    s.From,
		"to":      []string{m.To},
		"subject": m.Subject,
		"text":    m.Text,
		"html":    m.HTML,
	}
	if s.ReplyTo != "" {
		body["reply_to"] = s.ReplyTo
	}
	buf, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("resend: %s: %s", resp.Status, msg)
	}
	return nil
}

// Log prints messages instead of sending them.
type Log struct{}

func (Log) Send(_ context.Context, m Message) error {
	log.Printf("mail (not sent, no RESEND_API_KEY) to=%s subject=%q\n%s", m.To, m.Subject, m.Text)
	return nil
}
