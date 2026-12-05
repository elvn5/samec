package mail

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestBuildMultipartMessage(t *testing.T) {
	from := &mail.Address{Name: "Samec", Address: "noreply@example.com"}
	to := &mail.Address{Address: "user@example.com"}
	raw, err := Build(from, to, VerifyEmail("user@example.com", "https://example.com/verify?token=abc"), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if got := msg.Header.Get("To"); got != "<user@example.com>" {
		t.Fatalf("To = %q", got)
	}
	if !strings.Contains(msg.Header.Get("Message-ID"), "@example.com>") {
		t.Fatalf("Message-ID = %q", msg.Header.Get("Message-ID"))
	}
	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/alternative" {
		t.Fatalf("content type %q, err %v", mediaType, err)
	}

	mr := multipart.NewReader(msg.Body, params["boundary"])
	var types []string
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(p) // multipart.Reader decodes quoted-printable
		if !strings.Contains(string(body), "https://example.com/verify?token=abc") {
			t.Fatalf("part %s does not contain the link", p.Header.Get("Content-Type"))
		}
		types = append(types, p.Header.Get("Content-Type"))
	}
	if len(types) != 2 {
		t.Fatalf("expected 2 parts, got %v", types)
	}
}
