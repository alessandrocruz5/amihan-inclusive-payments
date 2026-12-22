---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 01
unit:
status: todo
model: sonnet
effort: high
depends_on: []
parallel_group: A
files:
  create:
    - CLAUDE.md
    - ruribot-hermes/CLAUDE.md
    - ruribot-hermes/mcp-server/go.mod
    - ruribot-hermes/mcp-server/go.sum
    - ruribot-hermes/mcp-server/cmd/ruribot/main.go
    - ruribot-hermes/mcp-server/internal/mcpserver/server.go
    - ruribot-hermes/mcp-server/internal/mcpserver/server_test.go
  modify: []
  delete: []
---
# 01 · Scaffold, profile and MCP skeleton

## Task
Create the repo profile, the `ruribot-hermes/` folder rules, and a Go module whose single binary serves **two MCP endpoints** over Streamable HTTP, behind bearer-token auth. Each endpoint gets one stub tool, so the Hermes spike (prompt 02, gate G1) can check the trust split before the real tools exist.

## Context
- Repo root: `/home/apa/Code/amihan-inclusive-payments`, branch `ruri-bot-proto`. Delivery is local, so don't commit.
- Plan (the contract): `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. Read **S1** (layout), **S2** (env keys) and **S3** (tool tables) before you start.
- Toolchain: go 1.27.1. Module path: `ruribot`, at `ruribot-hermes/mcp-server/`.
- Dependency (D21): `github.com/modelcontextprotocol/go-sdk` (official MCP Go SDK). Run `go get github.com/modelcontextprotocol/go-sdk@latest`, then `go doc github.com/modelcontextprotocol/go-sdk/mcp` to confirm the API before writing. Expected shapes:
  - `mcp.NewServer(&mcp.Implementation{Name, Version}, nil)`
  - `mcp.AddTool(server, &mcp.Tool{Name, Description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, handler)`, where the handler is `func(ctx, *mcp.CallToolRequest, In) (*mcp.CallToolResult, Out, error)`
  - `mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server, nil)`
  - client: `mcp.NewClient`, `(*Client).Connect(ctx, &mcp.StreamableClientTransport{Endpoint, HTTPClient}, nil)`, `session.ListTools`

  If the names differ, follow `go doc` and the compiler.

### Files

**1. `CLAUDE.md` (repo root, new).** The repo profile read by `/plan-feature`, `/audit-plan` and `/build-unit`. Write exactly these headings:
- `## Project`: one paragraph: "Inclusive Payments prototype (Talino Fintech Foundry branding). `loan-file-agent/` is the Python reference implementation; `ruribot-hermes/` is the Hermes + Go MCP build for the 3 Dec 2026 demo; `ruri-bot/` is the original prototype. No Jira key."
- `## Workflow`: `Delivery: local`, `Plans: docs/plans`.
- `## Commands`: copy the 6 lines under "## Commands (D6)" in the plan's `## End-to-end verification` block, verbatim.
- `## High-stakes paths`:
  - `ruribot-hermes/mcp-server/internal/mcpserver/outbound_tools.go`
  - `ruribot-hermes/mcp-server/internal/mcpserver/audit.go`
  - `ruribot-hermes/mcp-server/internal/sms/**`
  - `ruribot-hermes/mcp-server/internal/store/migrations/**`
  - `ruribot-hermes/mcp-server/internal/rules/loanfile.go`
  - `ruribot-hermes/hermes-data/config.example.yaml`
  - `ruribot-hermes/hermes-data/SOUL.md`
- `## Hidden coupling`:
  - (a) MCP tool names and JSON fields (plan S3) ↔ `hermes-data/skills/loan-file-assembly/SKILL.md`, `hermes-data/SOUL.md`, `setup-cron.sh`, `cmd/smoke`.
  - (b) Env keys (plan S2) ↔ `ruribot-hermes/.env.example`, `hermes-data/.env.example`, `docker-compose.yml`, `config.example.yaml`, Go `os.Getenv`.
  - (c) `internal/policy/agri.yaml` must stay byte-identical to `loan-file-agent/app/policy.yaml`.
  - (d) `internal/core/seed/*.csv` ↔ `testdata/golden/*.json` lookups.
  - (e) `loan-file-agent/` and `ruri-bot/` are read-only references.

  Nothing else. Don't add rules that conflict with `loan-file-agent/CLAUDE.md`.

**2. `ruribot-hermes/CLAUDE.md` (new).** Rules for this folder, in short bullets:
- Source of truth: the plan above and `docs/hermes-setup.md`. Where the plan's Decisions D1–D21 deviate from the doc, the plan wins.
- Guardrails:
  - The agent prepares and people decide: no tool or endpoint approves, declines, scores or changes a loan, and none writes to the core.
  - The checklist is derived by code, never stored.
  - Every loan-file line cites `[src: …]`, `[rule: …]` or `[record: …]`.
  - Customers are matched by exact name only.
  - Synthetic data only.
  - The MCP server is the policy boundary: never trust tool arguments for identity, phone numbers or approvals.
  - Every tool call is audited, and the call fails if the audit row can't be written.
  - The teller UI renders untrusted text with `textContent` only.
  - Tagalog strings are drafts.
- Never edit `loan-file-agent/` or `ruri-bot/` (references; `testdata/export_golden.py` only imports and reads them).
- Never commit `.env`, `hermes-data/config.yaml` or Hermes runtime dirs.
- Commands: point to the root `CLAUDE.md` `## Commands`.
- Layout: copy plan S1 (the `ruribot-hermes/` part).

**3. `mcp-server/go.mod`.** `module ruribot`, `go 1.27` (or the toolchain's version), plus the go-sdk require. Generate `go.sum` with `go mod tidy`.

**4. `internal/mcpserver/server.go`.**
- `type Config struct{ Token string }`.
- `func New(cfg Config) (http.Handler, error)`:
  - Return an error if `len(cfg.Token) < 32`.
  - Build a mux with `POST|GET|DELETE /mcp/case` → Streamable HTTP handler for an MCP server named `ruribot-case`.
  - `/mcp/outbound` → server `ruribot-outbound`.
  - `GET /healthz` → `200 ok`, no auth.
  - Wrap both `/mcp/*` routes in bearer auth: header `Authorization: Bearer <token>`, compared with `crypto/subtle.ConstantTimeCompare`. A missing or wrong token gets `401` with no body detail.
- Stub tools, to be replaced in prompts 07/08. Keep them in one clearly marked `// SPIKE STUBS` block:
  - `ruribot-case`: `get_case`, input `{case_no string}`, `ReadOnlyHint: true`. Returns `{"case_no": <in>, "stub": true}`.
  - `ruribot-outbound`: `queue_borrower_sms`, input `{case_no string, template string, lang string}`, **no** read-only hint. Returns `{"queued": false, "stub": true, "note": "spike stub: nothing sent"}`.
  - Descriptions say "SPIKE STUB".
- Export a small seam the later prompts will use: `func caseServer() *mcp.Server` and `func outboundServer() *mcp.Server` (unexported is fine), so 07/08 add tools in one place.

**5. `cmd/ruribot/main.go`.**
- Read `MCP_TOKEN` (required) and `MCP_ADDR` (default `:9000`).
- `log.Fatal` with a clear message if the token is missing or short.
- Serve `mcpserver.New` on `MCP_ADDR`, with `http.Server` timeouts: ReadHeader 10s, no write timeout (streaming).
- Graceful shutdown on SIGINT/SIGTERM via `signal.NotifyContext`.
- `import _ "time/tzdata"` (the Alpine/distroless images have no tzdata; later prompts use Asia/Manila).

**6. `internal/mcpserver/server_test.go`.** Using `httptest.NewServer(handler)` and the SDK client with an `http.Client` whose transport adds the bearer header:
- (a) No token → 401. Wrong token → 401.
- (b) `/mcp/case` lists exactly `get_case`, with `ReadOnlyHint == true`.
- (c) `/mcp/outbound` lists exactly `queue_borrower_sms`, whose annotations are nil or `ReadOnlyHint == false`.
- (d) Calling `get_case` returns `stub: true`.
- (e) `New` with a short token returns an error.
- (f) `/healthz` returns 200 without a token.

## Do not
- Touch files outside the `files` list. If you must, stop and report why.
- Add dependencies beyond the go-sdk (and whatever it pulls in transitively), or add config, flags, logging frameworks or abstractions not listed here.
- Edit `loan-file-agent/`, `ruri-bot/` or `docs/`.
- Create or switch branches, commit, or push.

## Done when
```bash
cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)"
cd ruribot-hermes/mcp-server && go vet ./...
cd ruribot-hermes/mcp-server && go test ./...
cd ruribot-hermes/mcp-server && go build -o /tmp/ruribot ./cmd/ruribot && (MCP_TOKEN=short /tmp/ruribot; test $? -ne 0)
grep -c '^## ' CLAUDE.md   # 5
```
- `MCP_TOKEN=$(openssl rand -hex 32) /tmp/ruribot` starts, and `curl -s localhost:9000/healthz` prints `ok`.
- `curl -s -o /dev/null -w '%{http_code}' -X POST localhost:9000/mcp/case` prints `401`.
