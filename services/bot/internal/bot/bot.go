package bot

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"time"

	"erkek/bot/internal/apiclient"
	"erkek/bot/internal/telegram"
)

type Sender interface {
	SendMessage(ctx context.Context, chatID int64, text string) error
}

type API interface {
	Link(ctx context.Context, code string, chatID int64, username string) (apiclient.User, error)
	UserByChat(ctx context.Context, chatID int64) (apiclient.User, error)
	Unlink(ctx context.Context, chatID int64) error
	Stats(ctx context.Context) (apiclient.Stats, error)
}

type Bot struct {
	tg        Sender
	api       API
	publicURL string
	log       *slog.Logger
}

func New(tg Sender, api API, publicURL string, log *slog.Logger) *Bot {
	return &Bot{tg: tg, api: api, publicURL: strings.TrimRight(publicURL, "/"), log: log}
}

var Commands = []telegram.BotCommand{
	{Command: "start", Description: "Start / link your account"},
	{Command: "me", Description: "Show the linked account"},
	{Command: "unlink", Description: "Unlink this chat from your account"},
	{Command: "stats", Description: "Service statistics (admins)"},
	{Command: "help", Description: "Help"},
}

// ParseCommand splits "/cmd@BotName arg..." into ("cmd", "arg...").
func ParseCommand(text string) (cmd, arg string) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return "", text
	}
	head, rest, _ := strings.Cut(text, " ")
	head = strings.TrimPrefix(head, "/")
	if at := strings.IndexByte(head, '@'); at >= 0 {
		head = head[:at]
	}
	return strings.ToLower(head), strings.TrimSpace(rest)
}

func (b *Bot) Handle(ctx context.Context, msg telegram.Message) {
	if msg.Chat.Type != "private" {
		return // account linking only makes sense in private chats
	}
	chatID := msg.Chat.ID
	username := ""
	if msg.From != nil {
		username = msg.From.Username
	}

	cmd, arg := ParseCommand(msg.Text)
	var reply string
	switch cmd {
	case "start", "link":
		if arg == "" {
			reply = b.welcome()
		} else {
			reply = b.link(ctx, arg, chatID, username)
		}
	case "me":
		reply = b.me(ctx, chatID)
	case "unlink":
		reply = b.unlink(ctx, chatID)
	case "stats":
		reply = b.stats(ctx, chatID)
	case "help":
		reply = b.help()
	default:
		reply = "I don't understand that. Try /help"
	}
	if err := b.tg.SendMessage(ctx, chatID, reply); err != nil {
		b.log.Error("send reply", "chat", chatID, "err", err)
	}
}

func (b *Bot) welcome() string {
	return fmt.Sprintf("👋 Hi! To link this chat with your account, open your profile at %s/profile and press <b>Link Telegram</b>.\n\n%s",
		html.EscapeString(b.publicURL), b.help())
}

func (b *Bot) help() string {
	var sb strings.Builder
	sb.WriteString("Commands:\n")
	for _, c := range Commands {
		fmt.Fprintf(&sb, "/%s — %s\n", c.Command, html.EscapeString(c.Description))
	}
	return sb.String()
}

func (b *Bot) link(ctx context.Context, code string, chatID int64, username string) string {
	u, err := b.api.Link(ctx, code, chatID, username)
	if errors.Is(err, apiclient.ErrNotFound) {
		return "❌ This link code is invalid or expired. Generate a new one in your profile."
	}
	if err != nil {
		b.log.Error("link", "err", err)
		return "⚠️ Something went wrong, please try again later."
	}
	return fmt.Sprintf("✅ Linked to <b>%s</b>. You will receive notifications here.", html.EscapeString(u.Email))
}

func (b *Bot) me(ctx context.Context, chatID int64) string {
	u, err := b.api.UserByChat(ctx, chatID)
	if errors.Is(err, apiclient.ErrNotFound) {
		return "This chat is not linked to any account. Use /start for instructions."
	}
	if err != nil {
		b.log.Error("me", "err", err)
		return "⚠️ Something went wrong, please try again later."
	}
	verified := "no"
	if u.EmailVerifiedAt != nil {
		verified = "yes"
	}
	return fmt.Sprintf("👤 <b>%s</b>\nEmail: %s\nVerified: %s\nRole: %s\nMember since: %s",
		html.EscapeString(nonEmpty(u.Name, "—")), html.EscapeString(u.Email), verified,
		html.EscapeString(u.Role), u.CreatedAt.Format("2006-01-02"))
}

func (b *Bot) unlink(ctx context.Context, chatID int64) string {
	err := b.api.Unlink(ctx, chatID)
	if errors.Is(err, apiclient.ErrNotFound) {
		return "This chat is not linked."
	}
	if err != nil {
		b.log.Error("unlink", "err", err)
		return "⚠️ Something went wrong, please try again later."
	}
	return "🔓 Unlinked. You will no longer receive notifications here."
}

func (b *Bot) stats(ctx context.Context, chatID int64) string {
	u, err := b.api.UserByChat(ctx, chatID)
	if err != nil || u.Role != "admin" {
		return "⛔ Admins only."
	}
	s, err := b.api.Stats(ctx)
	if err != nil {
		b.log.Error("stats", "err", err)
		return "⚠️ Could not load stats."
	}
	return fmt.Sprintf("📊 <b>Stats</b>\nUsers: %d (verified %d, +%d in 7 days)\nActive sessions: %d\nTelegram linked: %d\nNotes: %d\nDB size: %d MiB",
		s.Users, s.VerifiedUsers, s.UsersLast7Days, s.ActiveSessions, s.TelegramLinked, s.Notes, s.DatabaseSizeMiB)
}

func nonEmpty(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

// Poll runs the long-polling loop until ctx is cancelled.
func (b *Bot) Poll(ctx context.Context, tg *telegram.Client) {
	if err := tg.DeleteWebhook(ctx); err != nil {
		b.log.Warn("deleteWebhook", "err", err)
	}
	if err := tg.SetMyCommands(ctx, Commands); err != nil {
		b.log.Warn("setMyCommands", "err", err)
	}
	b.log.Info("telegram polling started")

	var offset int64
	backoff := time.Second
	for ctx.Err() == nil {
		updates, err := tg.GetUpdates(ctx, offset, 30)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			wait := backoff
			var apiErr *telegram.APIError
			if errors.As(err, &apiErr) && apiErr.RetryAfter > 0 {
				wait = apiErr.RetryAfter
			}
			b.log.Warn("getUpdates failed", "err", err, "retry_in", wait)
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
			backoff = min(backoff*2, time.Minute)
			continue
		}
		backoff = time.Second
		for _, u := range updates {
			offset = u.UpdateID + 1
			if u.Message == nil || u.Message.Text == "" {
				continue
			}
			hctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			b.Handle(hctx, *u.Message)
			cancel()
		}
	}
}
