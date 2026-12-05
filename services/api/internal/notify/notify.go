// Package notify pushes messages to users through the telegram bot service.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// New returns nil when the bot URL is not configured; a nil *Client is a no-op.
func New(baseURL, serviceToken string) *Client {
	if baseURL == "" {
		return nil
	}
	return &Client{baseURL: baseURL, token: serviceToken, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) Telegram(ctx context.Context, chatID int64, text string) error {
	if c == nil {
		return nil
	}
	body, _ := json.Marshal(map[string]any{"chatId": chatID, "text": text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/notify", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Service-Token", c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("bot responded %s", resp.Status)
	}
	return nil
}
