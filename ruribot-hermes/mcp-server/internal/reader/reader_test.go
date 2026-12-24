package reader

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

const testKey = "sk-test-SECRET-123"

func TestPromptMatchesGolden(t *testing.T) {
	want, err := os.ReadFile("../../testdata/golden/prompt.txt")
	if err != nil {
		t.Fatal(err)
	}
	if Prompt != string(want) {
		t.Fatalf("Prompt differs from testdata/golden/prompt.txt (%d vs %d bytes)", len(Prompt), len(want))
	}
	if got := PromptSHA256(); len(got) != 64 {
		t.Fatalf("PromptSHA256 = %q", got)
	}
}

func TestSniff(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"pdf", []byte("%PDF-1.7 ..."), "application/pdf"},
		{"png", []byte("\x89PNG\r\n\x1a\n"), "image/png"},
		{"jpeg", []byte("\xff\xd8\xff\xe0"), "image/jpeg"},
		{"webp", []byte("RIFF\x00\x00\x00\x00WEBPVP8 "), "image/webp"},
		{"gif", []byte("GIF89a"), "image/gif"},
		{"junk", []byte("hello world"), ""},
		{"riff not webp", []byte("RIFF\x00\x00\x00\x00WAVEfmt "), ""},
		{"short", []byte("RIFF"), ""},
		{"empty", nil, ""},
	}
	for _, c := range cases {
		if got := Sniff(c.data); got != c.want {
			t.Errorf("%s: Sniff = %q, want %q", c.name, got, c.want)
		}
	}
}

type captured struct {
	path, key, bearer, version string
	body                       map[string]any
}

// fake serves one canned reply and records what it was sent.
func fake(t *testing.T, status int, reply string, cap *captured) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cap.path = r.URL.Path
		cap.key = r.Header.Get("x-api-key")
		cap.bearer = r.Header.Get("Authorization")
		cap.version = r.Header.Get("anthropic-version")
		_ = json.NewDecoder(r.Body).Decode(&cap.body)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
}

func msgReply(stop, text string) string {
	b, _ := json.Marshal(map[string]any{
		"stop_reason": stop,
		"content":     []any{map[string]any{"type": "text", "text": text}},
		"usage":       map[string]any{"input_tokens": 11, "output_tokens": 7},
	})
	return string(b)
}

var png = append([]byte("\x89PNG\r\n\x1a\n"), []byte("not really a png")...)

func TestOpenCodeRequestShape(t *testing.T) {
	var c captured
	srv := fake(t, 200, msgReply("end_turn", `Here you go: {"doc_type":"national_id","legible":true} thanks`), &c)
	defer srv.Close()

	rd := NewOpenCode(srv.URL+"/", testKey, "claude-haiku-5-5", "", srv.Client())
	res, err := rd.Read(context.Background(), png, Sniff(png))
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/v1/messages" {
		t.Errorf("path = %q", c.path)
	}
	if c.key != testKey || c.bearer != "" {
		t.Errorf("auth headers: x-api-key=%q authorization=%q", c.key, c.bearer)
	}
	if c.version != "2023-06-01" {
		t.Errorf("anthropic-version = %q", c.version)
	}
	if c.body["model"] != "claude-haiku-5-5" || c.body["max_tokens"] != float64(16000) {
		t.Errorf("model/max_tokens: %v %v", c.body["model"], c.body["max_tokens"])
	}
	msgs := c.body["messages"].([]any)
	content := msgs[0].(map[string]any)["content"].([]any)
	if len(content) != 2 {
		t.Fatalf("content blocks = %d", len(content))
	}
	img := content[0].(map[string]any)
	src := img["source"].(map[string]any)
	if img["type"] != "image" || src["type"] != "base64" || src["media_type"] != "image/png" {
		t.Errorf("image block = %v", img)
	}
	if src["data"] != base64.StdEncoding.EncodeToString(png) {
		t.Errorf("image data does not equal the input")
	}
	txt := content[1].(map[string]any)
	if txt["type"] != "text" || txt["text"] != Prompt {
		t.Errorf("text block is not the prompt")
	}
	want := map[string]any{"doc_type": "national_id", "legible": true}
	if !reflect.DeepEqual(res.Raw, want) {
		t.Errorf("Raw = %v", res.Raw)
	}
	if res.Model != "claude-haiku-5-5" || res.PromptSHA256 != PromptSHA256() || res.InputTokens != 11 || res.OutputTokens != 7 {
		t.Errorf("result meta = %+v", res)
	}
}

func TestOpenCodeBearerAndPDF(t *testing.T) {
	var c captured
	srv := fake(t, 200, msgReply("end_turn", `{"doc_type":"other"}`), &c)
	defer srv.Close()
	pdf := []byte("%PDF-1.4 fake")
	if _, err := NewOpenCode(srv.URL, testKey, "m", "bearer", srv.Client()).Read(context.Background(), pdf, Sniff(pdf)); err != nil {
		t.Fatal(err)
	}
	if c.bearer != "Bearer "+testKey || c.key != "" {
		t.Errorf("auth headers: x-api-key=%q authorization=%q", c.key, c.bearer)
	}
	block := c.body["messages"].([]any)[0].(map[string]any)["content"].([]any)[0].(map[string]any)
	if block["type"] != "document" || block["source"].(map[string]any)["media_type"] != "application/pdf" {
		t.Errorf("pdf block = %v", block)
	}
}

func TestOpenCodeUnusableReplies(t *testing.T) {
	cases := []struct {
		name, reply, note string
	}{
		{"refusal", msgReply("refusal", ""), "reader stopped early (refusal); check this document by hand"},
		{"max_tokens", msgReply("max_tokens", `{"doc_type":"other"`), "reader stopped early (max_tokens); check this document by hand"},
		{"non-json text", msgReply("end_turn", "I cannot read that."), "could not read file (ValueError)"},
		{"broken json", msgReply("end_turn", `{"doc_type": }`), "could not read file (ValueError)"},
		{"envelope not json", "<html>oops</html>", "could not read file (ValueError)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var cp captured
			srv := fake(t, 200, c.reply, &cp)
			defer srv.Close()
			res, err := NewOpenCode(srv.URL, testKey, "m", "", srv.Client()).Read(context.Background(), png, "image/png")
			if err != nil {
				t.Fatalf("want nil error, got %v", err)
			}
			want := map[string]any{"doc_type": "other", "legible": false, "legibility_note": c.note}
			if !reflect.DeepEqual(res.Raw, want) {
				t.Errorf("Raw = %v", res.Raw)
			}
		})
	}
}

func TestOpenCodeHTTPErrorHasNoKey(t *testing.T) {
	var c captured
	// A hostile or buggy upstream that echoes the key and sends a long body.
	srv := fake(t, 500, testKey+strings.Repeat("x", 500), &c)
	defer srv.Close()
	_, err := NewOpenCode(srv.URL, testKey, "m", "", srv.Client()).Read(context.Background(), png, "image/png")
	if err == nil {
		t.Fatal("want an error")
	}
	msg := err.Error()
	if strings.Contains(msg, testKey) {
		t.Errorf("error leaks the API key: %q", msg)
	}
	if !strings.Contains(msg, "500") {
		t.Errorf("error lacks the status: %q", msg)
	}
	if len(msg) > 300 {
		t.Errorf("error too long (%d bytes): body not capped", len(msg))
	}
}

func TestOpenCodeTransportErrorHasNoKeyOrURL(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // connection refused
	_, err := NewOpenCode(url, testKey, "m", "", nil).Read(context.Background(), png, "image/png")
	if err == nil {
		t.Fatal("want an error")
	}
	if strings.Contains(err.Error(), testKey) || strings.Contains(err.Error(), url) {
		t.Errorf("error leaks key or URL: %q", err.Error())
	}
}

func TestFixtureReader(t *testing.T) {
	idx, err := LoadFixtures("../../testdata/golden/sidecars.json")
	if err != nil {
		t.Fatal(err)
	}
	rd := NewFixture(idx)

	img, err := os.ReadFile("../../testdata/samples/B14/01_id.png")
	if err != nil {
		t.Fatal(err)
	}
	res, err := rd.Read(context.Background(), img, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if res.Model != "fixture" {
		t.Errorf("Model = %q", res.Model)
	}
	gb, err := os.ReadFile("../../testdata/golden/B14.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Raw [][]json.RawMessage `json:"raw"`
	}
	if err := json.Unmarshal(gb, &golden); err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	if err := json.Unmarshal(golden.Raw[0][1], &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res.Raw, want) {
		t.Errorf("Raw = %v\nwant %v", res.Raw, want)
	}

	res, err = rd.Read(context.Background(), []byte("unknown bytes"), "")
	if err != nil {
		t.Fatal(err)
	}
	wantOff := map[string]any{"doc_type": "other", "legible": false, "legibility_note": "offline demo: no sidecar for this file"}
	if !reflect.DeepEqual(res.Raw, wantOff) {
		t.Errorf("unknown Raw = %v", res.Raw)
	}
}
