package mail

import (
	"fmt"
	"html"
)

func layout(title, intro, buttonText, link string) string {
	return fmt.Sprintf(`<!doctype html><html><body style="font-family:system-ui,sans-serif;background:#f5f5f7;padding:24px">
<div style="max-width:480px;margin:auto;background:#fff;border-radius:12px;padding:32px">
<h2 style="margin-top:0">%s</h2><p>%s</p>
<p><a href="%s" style="display:inline-block;background:#4f46e5;color:#fff;padding:12px 20px;border-radius:8px;text-decoration:none">%s</a></p>
<p style="color:#888;font-size:12px">If the button does not work, open this link: %s</p>
</div></body></html>`,
		html.EscapeString(title), html.EscapeString(intro), html.EscapeString(link),
		html.EscapeString(buttonText), html.EscapeString(link))
}

func VerifyEmail(to, link string) Message {
	return Message{
		To:      to,
		Subject: "Confirm your email",
		Text:    "Welcome! Confirm your email by opening this link:\n\n" + link + "\n\nThe link is valid for 48 hours.",
		HTML:    layout("Confirm your email", "Welcome! Please confirm your email address. The link is valid for 48 hours.", "Confirm email", link),
	}
}

func ResetPassword(to, link string) Message {
	return Message{
		To:      to,
		Subject: "Reset your password",
		Text:    "Someone requested a password reset for your account. If it was you, open:\n\n" + link + "\n\nThe link is valid for 1 hour. Otherwise ignore this email.",
		HTML:    layout("Reset your password", "Someone requested a password reset. The link is valid for 1 hour. If it was not you, ignore this email.", "Choose a new password", link),
	}
}
