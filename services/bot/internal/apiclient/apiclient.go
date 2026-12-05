// Package apiclient talks to the API service's /internal endpoints.
package apiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

var ErrNotFound = errors.New("not found")

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func New(baseURL, serviceToken string) *Client {
	return &Client{baseURL: baseURL, token: serviceToken, http: &http.Client{Timeout: 10 * time.Second}}
}

type User struct {
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	Name            string     `json:"name"`
	Role            string     `json:"role"`
	EmailVerifiedAt *time.Time `json:"emailVerifiedAt"`
	CreatedAt       time.Time  `json:"createdAt"`
}

type Stats struct {
	Users           int64 `json:"users"`
	VerifiedUsers   int64 `json:"verifiedUsers"`
	TelegramLinked  int64 `json:"telegramLinked"`
	Notes           int64 `json:"notes"`
	UsersLast7Days  int64 `json:"usersLast7Days"`
	ActiveSessions  int64 `json:"activeSessions"`
	DatabaseSizeMiB int64 `json:"databaseSizeMiB"`
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body *bytes.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	} else {
		body = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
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
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("api %s %s: %s", method, path, resp.Status)
	}
	if out != nil && resp.StatusCode != http.StatusNoContent {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (c *Client) Link(ctx context.Context, code string, chatID int64, username string) (User, error) {
	var u User
	err := c.do(ctx, http.MethodPost, "/internal/telegram/link",
		map[string]any{"code": code, "chatId": chatID, "username": username}, &u)
	return u, err
}

func (c *Client) UserByChat(ctx context.Context, chatID int64) (User, error) {
	var u User
	err := c.do(ctx, http.MethodGet, "/internal/telegram/users/"+strconv.FormatInt(chatID, 10), nil, &u)
	return u, err
}

func (c *Client) Unlink(ctx context.Context, chatID int64) error {
	return c.do(ctx, http.MethodDelete, "/internal/telegram/users/"+strconv.FormatInt(chatID, 10), nil, nil)
}

func (c *Client) Stats(ctx context.Context) (Stats, error) {
	var s Stats
	err := c.do(ctx, http.MethodGet, "/internal/stats", nil, &s)
	return s, err
}
