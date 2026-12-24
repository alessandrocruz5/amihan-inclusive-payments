// Package mcpserver serves Customer Ruri's and Teller Ruri's MCP endpoints.
package mcpserver

import (
	"bytes"
	"context"
	"crypto/subtle"
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Config holds what the MCP endpoints need.
type Config struct {
	CustomerToken string
	TellerToken   string
	MediaPrefix   string
	MediaRoot     string
}

const minTokenLen = 32

// deps is what tool handlers need. Later prompts extend it.
type deps struct {
	cfg Config
}

// New returns the HTTP handler for /mcp/customer, /mcp/teller and /healthz.
func New(cfg Config) (http.Handler, error) {
	if len(cfg.CustomerToken) < minTokenLen || len(cfg.TellerToken) < minTokenLen {
		return nil, errors.New("MCP tokens must be at least 32 characters")
	}
	if cfg.CustomerToken == cfg.TellerToken {
		return nil, errors.New("MCP customer and teller tokens must differ")
	}
	d := &deps{cfg: cfg}

	customer := mcp.NewServer(&mcp.Implementation{Name: "ruribot-customer", Version: "0.1.0"}, nil)
	registerCustomer(customer, d)
	teller := mcp.NewServer(&mcp.Implementation{Name: "ruribot-teller", Version: "0.1.0"}, nil)
	registerTeller(teller, d)

	mux := http.NewServeMux()
	mux.Handle("/mcp/customer", requireBearer(cfg.CustomerToken,
		mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return customer }, nil)))
	mux.Handle("/mcp/teller", requireBearer(cfg.TellerToken,
		mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return teller }, nil)))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	})
	return mux, nil
}

// requireBearer lets a request through only with this endpoint's own token.
func requireBearer(token string, next http.Handler) http.Handler {
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("Authorization"))
		if subtle.ConstantTimeCompare(got, want) != 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// registerCustomer adds Customer Ruri's tools.
func registerCustomer(s *mcp.Server, d *deps) {
	registerCustomerSpikeStubs(s, d)
}

// registerTeller adds Teller Ruri's tools.
func registerTeller(s *mcp.Server, d *deps) {
	registerTellerSpikeStubs(s, d)
}

// ---------------------------------------------------------------------------
// SPIKE STUBS (removed in prompt 09)
// ---------------------------------------------------------------------------

type whoamiIn struct {
	Caller map[string]any `json:"_caller,omitempty" jsonschema:"Set by the system. Leave this out."`
}

type probeFileIn struct {
	FileRef string         `json:"file_ref" jsonschema:"The local path of the photo the borrower sent in this chat."`
	Caller  map[string]any `json:"_caller,omitempty" jsonschema:"Set by the system. Leave this out."`
}

type giveConsentIn struct {
	NoticeVersion string         `json:"notice_version" jsonschema:"The privacy notice version the borrower agreed to."`
	Caller        map[string]any `json:"_caller,omitempty" jsonschema:"Set by the system. Leave this out."`
}

func whoami(_ context.Context, _ *mcp.CallToolRequest, in whoamiIn) (*mcp.CallToolResult, any, error) {
	var caller any
	if in.Caller != nil {
		caller = in.Caller
	}
	return nil, map[string]any{"stub": true, "caller": caller}, nil
}

func registerCustomerSpikeStubs(s *mcp.Server, d *deps) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "whoami",
		Description: "SPIKE STUB: echoes the caller stamp the server received.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, whoami)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "probe_file",
		Description: "SPIKE STUB: checks that a photo the borrower sent is readable by the server.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in probeFileIn) (*mcp.CallToolResult, any, error) {
		rel, ok := mediaRel(d.cfg.MediaPrefix, in.FileRef)
		if !ok {
			return nil, nil, errors.New("that file isn't available")
		}
		out := map[string]any{"stub": true, "exists": false, "bytes": int64(0), "magic": "unknown", "error": ""}
		p := filepath.Join(d.cfg.MediaRoot, filepath.FromSlash(rel))
		fi, err := os.Stat(p)
		if err != nil {
			out["error"] = err.Error()
			return nil, out, nil
		}
		out["exists"] = true
		out["bytes"] = fi.Size()
		if f, err := os.Open(p); err == nil {
			head := make([]byte, 12)
			n, _ := io.ReadFull(f, head)
			_ = f.Close()
			out["magic"] = magic(head[:n])
		}
		return nil, out, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "give_consent",
		Description: "SPIKE STUB: records nothing; used to test the approval prompt.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ giveConsentIn) (*mcp.CallToolResult, any, error) {
		return nil, map[string]any{"stub": true, "note": "spike stub: nothing saved"}, nil
	})
}

func registerTellerSpikeStubs(s *mcp.Server, _ *deps) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "whoami",
		Description: "SPIKE STUB: echoes the caller stamp the server received.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, whoami)
}

// mediaRel returns the part of ref below prefix, or false when ref is outside it.
func mediaRel(prefix, ref string) (string, bool) {
	if prefix == "" || !strings.HasPrefix(ref, prefix+"/") {
		return "", false
	}
	rel := strings.TrimPrefix(ref, prefix+"/")
	for _, el := range strings.Split(rel, "/") {
		if el == ".." {
			return "", false
		}
	}
	clean := path.Clean(rel)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
		return "", false
	}
	return clean, true
}

func magic(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "png"
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return "jpeg"
	case len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "webp"
	case bytes.HasPrefix(b, []byte("GIF8")):
		return "gif"
	case bytes.HasPrefix(b, []byte("%PDF")):
		return "pdf"
	}
	return "unknown"
}

// END SPIKE STUBS
