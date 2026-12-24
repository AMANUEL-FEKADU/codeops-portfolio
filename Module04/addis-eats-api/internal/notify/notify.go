// Package notify sends messages. Sending never happens on the request path.
package notify

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	htmltmpl "html/template" // escapes: use for HTML
	"log/slog"
	mrand "math/rand/v2"
	"mime"
	"net"
	"net/smtp"
	"net/textproto"
	"strings"
	"sync"
	texttmpl "text/template" // does not escape: plain text only
	"time"
)

type Message struct {
	Key    string // deduplication key, e.g. "order.confirmed:o-123"
	UserID string
	Email  string
	Data   map[string]string
}

type Notifier interface {
	Send(ctx context.Context, m Message) error
}

// Log records that a message would be sent, without the address or body.
type Log struct{ Logger *slog.Logger }

func (l Log) Send(_ context.Context, m Message) error {
	l.Logger.Info("notification (log only)", "key", m.Key, "user_id", m.UserID)
	return nil
}

//go:embed templates/*.tmpl
var files embed.FS

var (
	plain = texttmpl.Must(texttmpl.ParseFS(files, "templates/*.plain.tmpl"))
	html  = htmltmpl.Must(htmltmpl.ParseFS(files, "templates/*.html.tmpl"))
)

type SMTP struct {
	Addr, From string
}

// compose builds a multipart/alternative message with UTF-8 on both parts.
func compose(from string, m Message) ([]byte, error) {
	if strings.ContainsAny(from+m.Email, "\r\n") {
		return nil, errors.New("newline in address") // header injection
	}
	var subject, text, rich, out bytes.Buffer
	if err := plain.ExecuteTemplate(&subject, "subject", m.Data); err != nil {
		return nil, err
	}
	if err := plain.ExecuteTemplate(&text, "plain", m.Data); err != nil {
		return nil, err
	}
	if err := html.ExecuteTemplate(&rich, "html", m.Data); err != nil {
		return nil, err
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	b := hex.EncodeToString(raw)
	fmt.Fprintf(&out, "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\n", from, m.Email, mime.QEncoding.Encode("utf-8", subject.String()))
	fmt.Fprintf(&out, "Content-Type: multipart/alternative; boundary=%s\r\n\r\n", b)
	for _, part := range []struct{ kind, body string }{{"plain", text.String()}, {"html", rich.String()}} {
		fmt.Fprintf(&out, "--%s\r\nContent-Type: text/%s; charset=UTF-8\r\n\r\n%s\r\n", b, part.kind, part.body)
	}
	fmt.Fprintf(&out, "--%s--\r\n", b)
	return out.Bytes(), nil
}

func (s SMTP) Send(ctx context.Context, m Message) error {
	body, err := compose(s.From, m)
	if err != nil {
		return err
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.Addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline) // net/smtp has no context support
	}
	host, _, _ := net.SplitHostPort(s.Addr)
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	if err := c.Mail(s.From); err != nil {
		return err
	}
	if err := c.Rcpt(m.Email); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// Reliable adds bounded retries with backoff and in-memory deduplication.
type Reliable struct {
	Next  Notifier
	Delay time.Duration // first backoff step
	mu    sync.Mutex
	sent  map[string]bool
}

func (r *Reliable) Send(ctx context.Context, m Message) error {
	r.mu.Lock()
	if r.sent[m.Key] {
		r.mu.Unlock()
		return nil
	}
	if r.sent == nil {
		r.sent = map[string]bool{}
	}
	r.sent[m.Key] = true // claim the key before sending, so two workers cannot both send
	r.mu.Unlock()

	err := r.retry(ctx, m)
	if err != nil {
		r.mu.Lock()
		delete(r.sent, m.Key)
		r.mu.Unlock()
	}
	return err
}

func (r *Reliable) retry(ctx context.Context, m Message) error {
	delay := r.Delay
	for attempt := 1; ; attempt++ {
		err := r.Next.Send(ctx, m)
		var smtpErr *textproto.Error
		permanent := errors.As(err, &smtpErr) && smtpErr.Code >= 500
		if err == nil || permanent || attempt == 4 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay + mrand.N(delay/2+1)): // jitter spreads retries out
		}
		delay *= 2
	}
}
