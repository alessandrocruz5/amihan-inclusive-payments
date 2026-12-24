package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// APIBase is the Telegram Bot API origin. It is a variable so tests can point it
// at an httptest server.
var APIBase = "https://api.telegram.org"

const sendTimeout = 10 * time.Second

// Sender delivers one message. bot is "customer" or "teller". status is "sent",
// "failed" or "logged". webAppURL, when set, adds a "Review" web_app button.
type Sender interface {
	Send(ctx context.Context, bot string, chatID int64, text string, webAppURL string) (status string, err error)
}

type telegram struct {
	customerToken, tellerToken string
	hc                         *http.Client
}

// NewTelegram returns a Sender over the Telegram Bot API. Errors never contain a token.
func NewTelegram(customerToken, tellerToken string, hc *http.Client) Sender {
	if hc == nil {
		hc = &http.Client{}
	}
	return &telegram{customerToken: customerToken, tellerToken: tellerToken, hc: hc}
}

func (t *telegram) Send(ctx context.Context, bot string, chatID int64, text string, webAppURL string) (string, error) {
	var token string
	switch bot {
	case "customer":
		token = t.customerToken
	case "teller":
		token = t.tellerToken
	default:
		return "failed", fmt.Errorf("notify: unknown bot %q", bot)
	}
	if token == "" {
		return "failed", fmt.Errorf("notify: no token for the %s bot", bot)
	}
	redact := func(s string) string { return strings.ReplaceAll(s, token, "[redacted]") }

	payload := map[string]any{"chat_id": chatID, "text": text}
	if webAppURL != "" {
		payload["reply_markup"] = map[string]any{"inline_keyboard": []any{[]any{
			map[string]any{"text": "Review", "web_app": map[string]any{"url": webAppURL}},
		}}}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "failed", fmt.Errorf("notify: encode message")
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, APIBase+"/bot"+token+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return "failed", fmt.Errorf("notify: build request")
	}
	req.Header.Set("content-type", "application/json")

	resp, err := t.hc.Do(req)
	if err != nil {
		// *url.Error carries the URL, which holds the token; keep only the cause.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return "failed", fmt.Errorf("notify: send failed: %s", redact(err.Error()))
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var reply struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	_ = json.Unmarshal(raw, &reply)
	if resp.StatusCode < 200 || resp.StatusCode > 299 || !reply.OK {
		d := reply.Description
		if len(d) > 100 {
			d = d[:100]
		}
		return "failed", fmt.Errorf("notify: telegram status %d: %s", resp.StatusCode, redact(d))
	}
	return "sent", nil
}

type logOnly struct {
	logf func(format string, args ...any)
}

// NewLogOnly returns a Sender that logs bot, chat_id and the first 80 characters
// of the text, and sends nothing (NOTIFY_ENABLED != true).
func NewLogOnly(logf func(format string, args ...any)) Sender { return &logOnly{logf: logf} }

func (l *logOnly) Send(_ context.Context, bot string, chatID int64, text string, _ string) (string, error) {
	if r := []rune(text); len(r) > 80 {
		text = string(r[:80])
	}
	if l.logf != nil {
		l.logf("notify (log only): bot=%s chat_id=%d text=%q", bot, chatID, text)
	}
	return "logged", nil
}
