package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	custTok = "111:CUSTOMER-SECRET"
	tellTok = "222:TELLER-SECRET"
)

func useAPI(t *testing.T, url string) {
	t.Helper()
	old := APIBase
	APIBase = url
	t.Cleanup(func() { APIBase = old })
}

func TestTelegramSend(t *testing.T) {
	var path string
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		got = nil
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer srv.Close()
	useAPI(t, srv.URL)
	s := NewTelegram(custTok, tellTok, srv.Client())

	st, err := s.Send(context.Background(), "teller", 42, "hello", "https://x.example/app/?case=C-1")
	if err != nil || st != "sent" {
		t.Fatalf("status=%q err=%v", st, err)
	}
	if path != "/bot"+tellTok+"/sendMessage" {
		t.Errorf("path = %q", path)
	}
	if got["chat_id"] != float64(42) || got["text"] != "hello" {
		t.Errorf("body = %v", got)
	}
	btn := got["reply_markup"].(map[string]any)["inline_keyboard"].([]any)[0].([]any)[0].(map[string]any)
	if btn["text"] != "Review" || btn["web_app"].(map[string]any)["url"] != "https://x.example/app/?case=C-1" {
		t.Errorf("button = %v", btn)
	}

	st, err = s.Send(context.Background(), "customer", 7, "hi", "")
	if err != nil || st != "sent" {
		t.Fatalf("status=%q err=%v", st, err)
	}
	if path != "/bot"+custTok+"/sendMessage" {
		t.Errorf("customer path = %q", path)
	}
	if _, has := got["reply_markup"]; has {
		t.Errorf("reply_markup present without a web app URL: %v", got)
	}
	if _, has := got["parse_mode"]; has {
		t.Errorf("parse_mode must not be set")
	}
}

func TestTelegramFailures(t *testing.T) {
	for name, tc := range map[string]struct {
		code  int
		reply string
	}{
		"ok false":   {200, `{"ok":false,"description":"chat not found"}`},
		"http error": {403, `{"ok":false,"description":"Forbidden: bot was blocked by ` + custTok + `"}`},
		"not json":   {502, `bad gateway`},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.reply))
			}))
			defer srv.Close()
			useAPI(t, srv.URL)
			st, err := NewTelegram(custTok, tellTok, srv.Client()).Send(context.Background(), "customer", 1, "x", "")
			if st != "failed" || err == nil {
				t.Fatalf("status=%q err=%v", st, err)
			}
			if strings.Contains(err.Error(), custTok) {
				t.Errorf("error leaks the token: %q", err)
			}
		})
	}
}

func TestTelegramTransportErrorHasNoToken(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // connection refused
	useAPI(t, url)
	st, err := NewTelegram(custTok, tellTok, nil).Send(context.Background(), "customer", 1, "x", "")
	if st != "failed" || err == nil {
		t.Fatalf("status=%q err=%v", st, err)
	}
	if strings.Contains(err.Error(), "SECRET") || strings.Contains(err.Error(), "/bot") {
		t.Errorf("error leaks the token or URL: %q", err)
	}
}

func TestTelegramUnknownBot(t *testing.T) {
	st, err := NewTelegram(custTok, "", nil).Send(context.Background(), "teller", 1, "x", "")
	if st != "failed" || err == nil {
		t.Fatalf("empty teller token: status=%q err=%v", st, err)
	}
	st, err = NewTelegram(custTok, tellTok, nil).Send(context.Background(), "admin", 1, "x", "")
	if st != "failed" || err == nil {
		t.Fatalf("unknown bot: status=%q err=%v", st, err)
	}
}

func TestLogOnly(t *testing.T) {
	var lines []string
	s := NewLogOnly(func(f string, a ...any) { lines = append(lines, fmt.Sprintf(f, a...)) })
	long := strings.Repeat("a", 79) + "BCDEF-not-logged"
	st, err := s.Send(context.Background(), "teller", 99, long, "https://x")
	if st != "logged" || err != nil {
		t.Fatalf("status=%q err=%v", st, err)
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "teller") || !strings.Contains(lines[0], "99") ||
		!strings.Contains(lines[0], strings.Repeat("a", 79)+"B") || strings.Contains(lines[0], "CDEF") {
		t.Errorf("log = %v", lines)
	}
}

func TestPrivacyNotice(t *testing.T) {
	en, tl, ok := PrivacyNotice("v1")
	if !ok || !strings.HasPrefix(en, "Ruri is a TEST PILOT") || !strings.HasPrefix(tl, "Si Ruri ay TEST PILOT") {
		t.Errorf("v1 = %q / %q / %v", en, tl, ok)
	}
	if _, _, ok := PrivacyNotice("v2"); ok {
		t.Errorf("v2 must not exist")
	}
}

func TestBorrowerTextsHaveCaseNo(t *testing.T) {
	const no = "RB-2026-0042"
	for _, lang := range []string{"en", "tl"} {
		for name, s := range map[string]string{
			"approved": BorrowerApproved(lang, no),
			"declined": BorrowerDeclined(lang, no),
			"more":     BorrowerMoreInfo(lang, no, []string{"A"}, "n"),
		} {
			if !strings.Contains(s, no) {
				t.Errorf("%s/%s lacks the case number: %q", lang, name, s)
			}
			if name != "more" && !strings.HasSuffix(s, "— Ruri (test pilot)") {
				t.Errorf("%s/%s lacks the sign-off: %q", lang, name, s)
			}
		}
	}
	if BorrowerApproved("en", no) == BorrowerApproved("tl", no) {
		t.Errorf("en and tl must differ")
	}
	if got := BorrowerApproved("en", no); got != "Good news: the bank approved your loan application RB-2026-0042. The bank will contact you about the next steps. — Ruri (test pilot)" {
		t.Errorf("en approved = %q", got)
	}
}

func TestBorrowerMoreInfo(t *testing.T) {
	got := BorrowerMoreInfo("en", "C-1", []string{"Valid ID", "Land title"}, "line one\n  line two\t!")
	want := "The bank needs more for your loan application C-1:\n- Valid ID\n- Land title\nNote from the bank: line one line two !\nSend the photos here and tell Ruri when you're done."
	if got != want {
		t.Errorf("en =\n%q\nwant\n%q", got, want)
	}
	gotTL := BorrowerMoreInfo("tl", "C-1", []string{"Balidong ID"}, "pakiusap")
	wantTL := "Kailangan pa ng bangko para sa iyong loan application C-1:\n- Balidong ID\nPaalala mula sa bangko: pakiusap\nIpadala ang mga larawan dito at sabihan si Ruri kapag tapos na."
	if gotTL != wantTL {
		t.Errorf("tl =\n%q\nwant\n%q", gotTL, wantTL)
	}

	long := BorrowerMoreInfo("en", "C-1", []string{"X"}, strings.Repeat("é", 1000))
	if n := strings.Count(long, "é"); n != 300 {
		t.Errorf("note not capped at 300 runes: %d", n)
	}
	if strings.Contains(BorrowerMoreInfo("en", "C-1", []string{"X"}, " \n "), "Note from the bank") {
		t.Errorf("empty note should leave out the note line")
	}
}

func TestTellerReady(t *testing.T) {
	got := TellerReady("C-1", "Juan\ndela\r\nCruz", "Palay loan", 5, 6, 2)
	want := "New loan file ready: C-1 · Juan dela Cruz · Palay loan · 5/6 present · 2 flag(s)"
	if got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	long := TellerReady("C-1", strings.Repeat("n", 200), "p", 0, 1, 0)
	if !strings.Contains(long, " · "+strings.Repeat("n", 80)+" · p · ") {
		t.Errorf("applicant not capped at 80: %q", long)
	}
}
