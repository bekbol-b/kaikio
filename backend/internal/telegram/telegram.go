// Package telegram talks to the Telegram Bot API over plain HTTP: sending
// messages and long-polling for updates, so the bot needs no public webhook
// (the API runs behind a tunnel on a Mac). Without a token, Log stands in and
// messages go to the log, like package mail. See ADR 0009.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Bot sends a message to a chat.
type Bot interface {
	Send(ctx context.Context, chatID int64, text string) error
}

// Update is the part of a Telegram update the bot reads.
type Update struct {
	ID      int64    `json:"update_id"`
	Message *Message `json:"message"`
}

type Message struct {
	Chat struct {
		ID int64 `json:"id"`
	} `json:"chat"`
	From *struct {
		ID           int64  `json:"id"`
		LanguageCode string `json:"language_code"`
	} `json:"from"`
	Text string `json:"text"`
}

// Client is a bot token's connection to api.telegram.org.
type Client struct {
	Token string
	// BaseURL is for tests; empty means https://api.telegram.org.
	BaseURL string
	HTTP    *http.Client
}

func (c Client) call(ctx context.Context, method string, params, out any) error {
	base := c.BaseURL
	if base == "" {
		base = "https://api.telegram.org"
	}
	buf, _ := json.Marshal(params)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/bot"+c.Token+"/"+method, bytes.NewReader(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 70 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		// The URL holds the token; never let it reach the log.
		var uerr interface{ Unwrap() error }
		if errors.As(err, &uerr) {
			return fmt.Errorf("telegram %s: %w", method, uerr.Unwrap())
		}
		return fmt.Errorf("telegram %s: request failed", method)
	}
	defer resp.Body.Close()
	var body struct {
		OK          bool            `json:"ok"`
		Description string          `json:"description"`
		Result      json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return fmt.Errorf("telegram %s: %s", method, resp.Status)
	}
	if !body.OK {
		return fmt.Errorf("telegram %s: %s", method, body.Description)
	}
	if out != nil {
		return json.Unmarshal(body.Result, out)
	}
	return nil
}

func (c Client) Send(ctx context.Context, chatID int64, text string) error {
	return c.call(ctx, "sendMessage", map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"disable_web_page_preview": true,
	}, nil)
}

// Username is the bot's @name, for t.me links.
func (c Client) Username(ctx context.Context) (string, error) {
	var me struct {
		Username string `json:"username"`
	}
	err := c.call(ctx, "getMe", map[string]any{}, &me)
	return me.Username, err
}

// Poll long-polls for messages and hands each to handle until ctx ends.
// Only one process may poll a bot, so prod and staging need separate bots.
func (c Client) Poll(ctx context.Context, handle func(context.Context, Update)) {
	var offset int64
	for ctx.Err() == nil {
		var updates []Update
		err := c.call(ctx, "getUpdates", map[string]any{
			"offset": offset, "timeout": 50, "allowed_updates": []string{"message"},
		}, &updates)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("telegram poll: %v", err)
				sleep(ctx, 5*time.Second)
			}
			continue
		}
		for _, u := range updates {
			offset = u.ID + 1
			if u.Message != nil {
				handle(ctx, u)
			}
		}
	}
}

func sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// Log prints messages instead of sending them.
type Log struct{}

func (Log) Send(_ context.Context, chatID int64, text string) error {
	log.Printf("telegram (not sent, no TELEGRAM_BOT_TOKEN) chat=%d\n%s", chatID, text)
	return nil
}
