package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	testCustomerToken = "customer-token-0123456789abcdef0123456789"
	testTellerToken   = "teller-token-0123456789abcdef0123456789ab"
	testPrefix        = "/opt/data/cache"
)

type bearer struct {
	token string
	base  http.RoundTripper
}

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return b.base.RoundTrip(r)
}

func newTestServer(t *testing.T, mediaRoot string) *httptest.Server {
	t.Helper()
	h, err := New(Config{
		CustomerToken: testCustomerToken,
		TellerToken:   testTellerToken,
		MediaPrefix:   testPrefix,
		MediaRoot:     mediaRoot,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func connect(t *testing.T, url, token string) *mcp.ClientSession {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	hc := &http.Client{Transport: bearer{token: token, base: http.DefaultTransport}}
	cs, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:             url,
		HTTPClient:           hc,
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect %s: %v", url, err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %s: %v", name, err)
	}
	if res.IsError {
		return res, nil
	}
	if len(res.Content) == 0 {
		t.Fatalf("%s: empty content", name)
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("%s: content is %T", name, res.Content[0])
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
		t.Fatalf("%s: decode %q: %v", name, tc.Text, err)
	}
	return res, out
}

func tools(t *testing.T, cs *mcp.ClientSession) map[string]*mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	m := map[string]*mcp.Tool{}
	for _, tl := range res.Tools {
		m[tl.Name] = tl
	}
	return m
}

func names(m map[string]*mcp.Tool) []string {
	var n []string
	for k := range m {
		n = append(n, k)
	}
	slices.Sort(n)
	return n
}

// (a) each endpoint accepts only its own token.
func TestAuth(t *testing.T) {
	srv := newTestServer(t, t.TempDir())
	cases := []struct {
		path, auth string
	}{
		{"/mcp/customer", ""},
		{"/mcp/customer", "Bearer wrong-token-0123456789abcdef0123456789"},
		{"/mcp/customer", "Bearer " + testTellerToken},
		{"/mcp/customer", testCustomerToken},
		{"/mcp/teller", ""},
		{"/mcp/teller", "Bearer wrong-token-0123456789abcdef0123456789"},
		{"/mcp/teller", "Bearer " + testCustomerToken},
	}
	for _, c := range cases {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+c.path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		if c.auth != "" {
			req.Header.Set("Authorization", c.auth)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s with %q: status %d, want 401", c.path, c.auth, resp.StatusCode)
		}
	}
}

// (b) the customer endpoint lists exactly the spike stubs, with the right hints.
func TestCustomerTools(t *testing.T) {
	srv := newTestServer(t, t.TempDir())
	m := tools(t, connect(t, srv.URL+"/mcp/customer", testCustomerToken))
	if got, want := names(m), []string{"give_consent", "probe_file", "whoami"}; !slices.Equal(got, want) {
		t.Fatalf("customer tools = %v, want %v", got, want)
	}
	for _, n := range []string{"whoami", "probe_file"} {
		if a := m[n].Annotations; a == nil || !a.ReadOnlyHint {
			t.Errorf("%s: want ReadOnlyHint true", n)
		}
	}
	if a := m["give_consent"].Annotations; a != nil && a.ReadOnlyHint {
		t.Errorf("give_consent: must not be read-only")
	}
}

// (c) the teller endpoint lists only whoami.
func TestTellerTools(t *testing.T) {
	srv := newTestServer(t, t.TempDir())
	m := tools(t, connect(t, srv.URL+"/mcp/teller", testTellerToken))
	if got, want := names(m), []string{"whoami"}; !slices.Equal(got, want) {
		t.Fatalf("teller tools = %v, want %v", got, want)
	}
	if a := m["whoami"].Annotations; a == nil || !a.ReadOnlyHint {
		t.Errorf("teller whoami: want ReadOnlyHint true")
	}
}

// (d) whoami echoes the stamp.
func TestWhoami(t *testing.T) {
	srv := newTestServer(t, t.TempDir())
	for _, ep := range []struct{ path, token string }{
		{"/mcp/customer", testCustomerToken},
		{"/mcp/teller", testTellerToken},
	} {
		cs := connect(t, srv.URL+ep.path, ep.token)
		res, out := call(t, cs, "whoami", map[string]any{"_caller": map[string]any{"tg": "1"}})
		if res.IsError {
			t.Fatalf("%s whoami: IsError", ep.path)
		}
		c, ok := out["caller"].(map[string]any)
		if out["stub"] != true || !ok || c["tg"] != "1" {
			t.Errorf("%s whoami = %v", ep.path, out)
		}
		_, out = call(t, cs, "whoami", map[string]any{})
		if v, ok := out["caller"]; !ok || v != nil {
			t.Errorf("%s whoami without stamp: caller = %v, want null", ep.path, v)
		}
	}
}

// (e) probe_file reads only under the media prefix.
func TestProbeFile(t *testing.T) {
	root := t.TempDir()
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 20)...)
	if err := os.WriteFile(filepath.Join(root, "x.png"), png, 0o600); err != nil {
		t.Fatal(err)
	}
	srv := newTestServer(t, root)
	cs := connect(t, srv.URL+"/mcp/customer", testCustomerToken)

	res, out := call(t, cs, "probe_file", map[string]any{"file_ref": testPrefix + "/x.png"})
	if res.IsError || out["exists"] != true || out["magic"] != "png" || out["bytes"] != float64(len(png)) {
		t.Errorf("probe x.png = %v (IsError %v)", out, res.IsError)
	}

	res, out = call(t, cs, "probe_file", map[string]any{"file_ref": testPrefix + "/missing.jpg"})
	if res.IsError || out["exists"] != false || out["error"] == "" {
		t.Errorf("probe missing = %v (IsError %v)", out, res.IsError)
	}

	for _, ref := range []string{
		testPrefix + "/../etc/passwd",
		testPrefix + "/a/../../etc/passwd",
		"/etc/passwd",
		testPrefix + "x.png",
		testPrefix + "/",
	} {
		if res, _ := call(t, cs, "probe_file", map[string]any{"file_ref": ref}); !res.IsError {
			t.Errorf("probe %q: want IsError", ref)
		}
	}
}

// (f) New refuses weak or shared tokens.
func TestNewRejectsBadTokens(t *testing.T) {
	long := strings.Repeat("a", 32)
	for _, c := range []Config{
		{CustomerToken: "short", TellerToken: long + "b"},
		{CustomerToken: long + "b", TellerToken: "short"},
		{CustomerToken: long, TellerToken: long},
	} {
		if _, err := New(c); err == nil {
			t.Errorf("New(%+v): want error", c)
		}
	}
}

// (g) /healthz needs no token.
func TestHealthz(t *testing.T) {
	srv := newTestServer(t, t.TempDir())
	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("healthz status %d", resp.StatusCode)
	}
}
