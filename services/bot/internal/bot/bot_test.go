package bot

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"erkek/bot/internal/apiclient"
	"erkek/bot/internal/telegram"
)

func TestParseCommand(t *testing.T) {
	cases := []struct{ in, cmd, arg string }{
		{"/start", "start", ""},
		{"/start abc123", "start", "abc123"},
		{"/START@erkek_bot  abc ", "start", "abc"},
		{"hello", "", "hello"},
		{"/me@erkek_bot", "me", ""},
	}
	for _, c := range cases {
		cmd, arg := ParseCommand(c.in)
		if cmd != c.cmd || arg != c.arg {
			t.Errorf("ParseCommand(%q) = (%q, %q), want (%q, %q)", c.in, cmd, arg, c.cmd, c.arg)
		}
	}
}

type fakeSender struct{ sent []string }

func (f *fakeSender) SendMessage(_ context.Context, _ int64, text string) error {
	f.sent = append(f.sent, text)
	return nil
}

type fakeAPI struct {
	users map[int64]apiclient.User
	codes map[string]apiclient.User
}

func (f *fakeAPI) Link(_ context.Context, code string, chatID int64, _ string) (apiclient.User, error) {
	u, ok := f.codes[code]
	if !ok {
		return apiclient.User{}, apiclient.ErrNotFound
	}
	f.users[chatID] = u
	return u, nil
}

func (f *fakeAPI) UserByChat(_ context.Context, chatID int64) (apiclient.User, error) {
	u, ok := f.users[chatID]
	if !ok {
		return apiclient.User{}, apiclient.ErrNotFound
	}
	return u, nil
}

func (f *fakeAPI) Unlink(_ context.Context, chatID int64) error {
	if _, ok := f.users[chatID]; !ok {
		return apiclient.ErrNotFound
	}
	delete(f.users, chatID)
	return nil
}

func (f *fakeAPI) Stats(context.Context) (apiclient.Stats, error) {
	return apiclient.Stats{Users: 42}, nil
}

func msg(chatID int64, text string) telegram.Message {
	return telegram.Message{Chat: telegram.Chat{ID: chatID, Type: "private"}, Text: text}
}

func TestLinkFlow(t *testing.T) {
	sender := &fakeSender{}
	api := &fakeAPI{
		users: map[int64]apiclient.User{},
		codes: map[string]apiclient.User{"good": {Email: "a@b.c", Role: "user", CreatedAt: time.Now()}},
	}
	b := New(sender, api, "https://example.com/", slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	b.Handle(ctx, msg(1, "/start bad"))
	b.Handle(ctx, msg(1, "/start good"))
	b.Handle(ctx, msg(1, "/me"))
	b.Handle(ctx, msg(1, "/stats"))
	b.Handle(ctx, msg(1, "/unlink"))
	b.Handle(ctx, msg(1, "/me"))

	want := []string{"invalid or expired", "Linked to <b>a@b.c</b>", "a@b.c", "Admins only", "Unlinked", "not linked"}
	if len(sender.sent) != len(want) {
		t.Fatalf("sent %d messages, want %d: %v", len(sender.sent), len(want), sender.sent)
	}
	for i, w := range want {
		if !strings.Contains(sender.sent[i], w) {
			t.Errorf("message %d = %q, want it to contain %q", i, sender.sent[i], w)
		}
	}
}

func TestGroupChatsIgnored(t *testing.T) {
	sender := &fakeSender{}
	b := New(sender, &fakeAPI{}, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	b.Handle(context.Background(), telegram.Message{Chat: telegram.Chat{ID: -1, Type: "group"}, Text: "/me"})
	if len(sender.sent) != 0 {
		t.Fatal("group messages must be ignored")
	}
}
