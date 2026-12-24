---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "01"
unit:
status: done
model: sonnet
effort: high
depends_on: []
parallel_group: A
files:
  create:
    - ruribot-hermes/CLAUDE.md
    - ruribot-hermes/mcp-server/go.mod
    - ruribot-hermes/mcp-server/go.sum
    - ruribot-hermes/mcp-server/cmd/ruribot/main.go
    - ruribot-hermes/mcp-server/internal/mcpserver/server.go
    - ruribot-hermes/mcp-server/internal/mcpserver/server_test.go
  modify:
    - CLAUDE.md
  delete: []
---
# 01 · Scaffold, profile, two MCP endpoints with spike stubs

## Task
Extend the existing repo profile, create the `ruribot-hermes/` folder rules, and a Go module whose single binary serves **two MCP endpoints** over Streamable HTTP: `/mcp/customer` and `/mcp/teller`. Each endpoint has its own bearer token. Each also gets the stub tools the Hermes spike (prompt 03, gate G1) needs:
- to prove the identity stamp reaches the server;
- to prove a Telegram photo path is readable through the shared mount;
- to prove `approvals.tools: ask` works.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`, branch `ruri-bot-proto`. Delivery is local, so don't commit.
- Plan (the contract): `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. Read **S1** (layout), **S2** (env), **S3–S5** (tools and stamp) and the **End-to-end verification** block before you start.
- Toolchain: go 1.27.1. Module path: `ruribot`, at `ruribot-hermes/mcp-server/`.
- Dependency (D20): `github.com/modelcontextprotocol/go-sdk`. Run `go get github.com/modelcontextprotocol/go-sdk@latest`, then `go doc github.com/modelcontextprotocol/go-sdk/mcp` to confirm the API before writing. Expected shapes (follow `go doc` and the compiler if they differ):
  - `mcp.NewServer(&mcp.Implementation{Name, Version}, nil)`
  - `mcp.AddTool(server, &mcp.Tool{Name, Description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, handler)`, with the handler `func(ctx, *mcp.CallToolRequest, In) (*mcp.CallToolResult, Out, error)`
  - `mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server, nil)`
  - client: `mcp.NewClient`, `(*Client).Connect(ctx, &mcp.StreamableClientTransport{Endpoint, HTTPClient}, nil)`, `session.ListTools`, `session.CallTool`
- Typed input structs get a JSON schema that rejects unknown properties. That's why every input struct declares `Caller map[string]any \`json:"_caller,omitempty" jsonschema:"Set by the system. Leave this out."\``: the Hermes plugin merges `_caller` into the args (S5).

### Files

**1. `CLAUDE.md` (repo root, existing: modify, never rewrite).** The repo profile read by `/plan-feature`, `/audit-plan` and `/build-unit`. It already has six headings for `ruri-bot/prototype`: `## Project`, `## Workflow`, `## Commands`, `## Review constraints`, `## High-stakes paths`, `## Hidden coupling`. **Keep every existing line verbatim**, above all `## Review constraints` (the synthetic-only gate, retention, rate limit). Add no heading and remove none. Add only:
- `## Project`: after the existing text, one paragraph: "`ruribot-hermes/` is the Telegram build: Customer Ruri (borrowers) and Teller Ruri (tellers) on Hermes Agent, with a Go MCP server, Postgres and a Telegram Mini App for teller decisions. `loan-file-agent/` is the Python reference implementation. `hermes-ruribot/` is an earlier Hermes deployment, not part of this build."
- `## Workflow`: unchanged (`Delivery: local`, `Plans: docs/plans` are already there).
- `## Commands`: after the existing list, the line "Run from the repo root, for `ruribot-hermes/`:" and then the 7 lines under `# ## Commands (D19)` in the plan's End-to-end verification block, verbatim, as a bash code block.
- `## Review constraints`: append, each prefixed with `` `ruribot-hermes/`: ``:
  - "Synthetic documents only (PROBLEM.md §8 Q5). No agent tool approves, declines or decides; tellers decide only in the Mini App (plan D2)."
  - "Borrower data is deleted after 30 days without case activity: `store.Purge` (startup and daily) for Postgres, and the compose `pruner` for Hermes sessions, logs and media cache (ruri-telegram-agents plan D24). Keep both. A failed run extends retention, so never state 30 days as a guarantee."
- `## High-stakes paths`: append:
  - `ruribot-hermes/mcp-server/internal/store/**`
  - `ruribot-hermes/mcp-server/internal/callerid/**`
  - `ruribot-hermes/mcp-server/internal/mcpserver/audit.go`
  - `ruribot-hermes/mcp-server/internal/mcpserver/customer_tools.go`
  - `ruribot-hermes/mcp-server/internal/mcpserver/media.go`
  - `ruribot-hermes/mcp-server/internal/miniapp/**`
  - `ruribot-hermes/mcp-server/internal/rules/loanfile.go`
  - `ruribot-hermes/hermes/plugins/ruri_guard/**`
  - `ruribot-hermes/hermes/*/config.example.yaml`
  - `ruribot-hermes/hermes/*/SOUL.md`
- `## Hidden coupling`: append:
  - (a) MCP tool names and JSON fields (plan S3/S4) ↔ `hermes/*/SOUL.md`, `hermes/teller/skills/loan-review/SKILL.md`, `setup-cron.sh`, `cmd/smoke`.
  - (b) The stamp format (S5) ↔ `hermes/plugins/ruri_guard/__init__.py` and `internal/callerid`, kept in step by shared test vectors.
  - (c) Env keys (S2) ↔ `ruribot-hermes/.env.example`, `docker-compose.yml`, `hermes/*/config.example.yaml`, Go `os.Getenv`, plugin `os.environ`.
  - (d) `internal/policy/agri.yaml` and `internal/core/seed/*.csv` are byte copies of `loan-file-agent/app/policy.yaml` and `data/bank_export/*.csv`; `testdata/golden/prompt.txt` = the Python `PROMPT`.
  - (e) `HERMES_MEDIA_PREFIX`/`ROOT` ↔ the Hermes cache layout recorded in `ruribot-hermes/SPIKE.md` ↔ the compose mount.
  - (f) `loan-file-agent/` and `ruri-bot/` are read-only references.
  - (g) The compose `pruner` paths ↔ the Hermes data layout recorded in `ruribot-hermes/SPIKE.md` items 2 and 12; `store.RetentionDays` ↔ the pruner's `-mtime` ↔ the privacy notice (S7) ↔ the README.

  Nothing else. Don't add rules that conflict with `loan-file-agent/CLAUDE.md`. Check your work with `git diff CLAUDE.md`: it must show only added lines.

**2. `ruribot-hermes/CLAUDE.md` (new).** Short bullets:
- **Source of truth:** the plan above. Where it deviates from `docs/hermes-setup.md`, the plan wins.
- **Guardrails:**
  - People decide. No MCP tool approves, declines, decides, scores or changes a loan, and none writes to the core. Decisions happen only in the Mini App (`internal/miniapp`), signed by Telegram.
  - The MCP server is the policy boundary. Identity comes only from a verified `_caller` stamp (S5), never from other tool arguments.
  - A borrower sees only their own case and never flags, lookups or bank records (D9).
  - The checklist is derived by code, never stored.
  - Every loan-file line cites `[src: …]`, `[rule: …]` or `[record: …]`.
  - Customers are matched by exact name only.
  - Synthetic data only.
  - Every tool call and decision is audited, and the action fails if the audit row can't be written.
  - UIs render untrusted text with `textContent` only.
  - Tagalog strings are drafts.
- **Never edit** `loan-file-agent/` or `ruri-bot/` (references; `testdata/export_golden.py` only imports and reads them).
- **Never commit** `.env`, `hermes/*/config.yaml` or Hermes runtime data (sessions, cache).
- **Commands:** see the root `CLAUDE.md` `## Commands`.
- **Layout:** copy plan S1 (the `ruribot-hermes/` part).

**3. `mcp-server/go.mod`.** `module ruribot`, `go 1.27` (or the toolchain's version), plus the go-sdk require. Generate `go.sum` with `go mod tidy`.

**4. `internal/mcpserver/server.go`.**
- `type Config struct{ CustomerToken, TellerToken, MediaPrefix, MediaRoot string }`.
- `func New(cfg Config) (http.Handler, error)`:
  - Return an error if either token is shorter than 32 characters, or if the two are equal.
  - Mux:
    - `/mcp/customer` → a Streamable HTTP handler for an MCP server named `ruribot-customer`.
    - `/mcp/teller` → server `ruribot-teller`.
    - `GET /healthz` → `200 ok`, no auth.
  - Each `/mcp/*` route checks **its own** token: header `Authorization: Bearer <token>`, compared with `crypto/subtle.ConstantTimeCompare`. A missing or wrong token gets `401` with no detail, so the customer token on `/mcp/teller` → 401.
- Keep tool registration in two functions, `registerCustomer(*mcp.Server, deps)` and `registerTeller(*mcp.Server, deps)`, so later prompts add tools in one place.
- **Spike stubs.** Put them in one clearly marked `// SPIKE STUBS (removed in prompt 09)` block. Every description starts "SPIKE STUB".
  - Customer `whoami` (`ReadOnlyHint: true`), input `{_caller}`. Returns `{"stub": true, "caller": <the _caller object or null>}`.
  - Customer `probe_file` (`ReadOnlyHint: true`), input `{file_ref string, _caller}`:
    - Refuse (`IsError`) unless `file_ref` starts with `cfg.MediaPrefix + "/"` and its cleaned relative part has no `..` element.
    - Map it to `filepath.Join(cfg.MediaRoot, rel)`, then `os.Stat` and read up to 12 bytes.
    - Return `{"stub": true, "exists": bool, "bytes": size, "magic": "png"|"jpeg"|"webp"|"gif"|"pdf"|"unknown", "error": "<stat error text or empty>"}`.
  - Customer `give_consent` (**no** read-only hint), input `{notice_version string, _caller}`. Returns `{"stub": true, "note": "spike stub: nothing saved"}`.
  - Teller `whoami` (`ReadOnlyHint: true`): same as the customer one.

**5. `cmd/ruribot/main.go`.**
- Env:
  - `MCP_CUSTOMER_TOKEN`, `MCP_TELLER_TOKEN` (required);
  - `MCP_ADDR` (default `:9000`);
  - `HERMES_MEDIA_PREFIX` (default `/opt/data/cache`);
  - `HERMES_MEDIA_ROOT` (default `/media/customer`).
- If `mcpserver.New` returns an error, `log.Fatal` with a clear message (no secret values).
- `http.Server` with `ReadHeaderTimeout` 10 s and no write timeout (streaming).
- Graceful shutdown via `signal.NotifyContext(SIGINT, SIGTERM)`.
- `import _ "time/tzdata"` (the distroless image has no tzdata; later prompts use Asia/Manila).

**6. `internal/mcpserver/server_test.go`.** Using `httptest.NewServer(handler)` and the SDK client, with an `http.Client` whose transport adds the bearer header:
- (a) No token → 401. Wrong token → 401. Customer token on `/mcp/teller` → 401, and the reverse.
- (b) `/mcp/customer` lists exactly `whoami`, `probe_file` and `give_consent`. `give_consent` has nil annotations or `ReadOnlyHint == false`; the other two have `ReadOnlyHint == true`.
- (c) `/mcp/teller` lists exactly `whoami`.
- (d) `whoami` called with `_caller: {"tg": "1"}` echoes it back.
- (e) `probe_file`, with `MediaRoot` = `t.TempDir()` holding a file that starts with the PNG magic:
  - `MediaPrefix + "/x.png"` → `exists: true`, `magic: "png"`;
  - `MediaPrefix + "/../etc/passwd"` → `IsError`;
  - a ref without the prefix → `IsError`.
- (f) `New` with a short token, or with equal tokens, returns an error.
- (g) `/healthz` returns 200 without a token.

## Do not
- Touch files outside the `files` list. If you must, stop and report why.
- Add dependencies beyond the go-sdk (and whatever it pulls in transitively), or add config, flags, logging frameworks or abstractions not listed here.
- Edit `loan-file-agent/`, `ruri-bot/` or `docs/`.
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && go test ./...)
(cd ruribot-hermes/mcp-server && go build -o /tmp/ruribot ./cmd/ruribot && (MCP_CUSTOMER_TOKEN=short MCP_TELLER_TOKEN=short /tmp/ruribot; test $? -ne 0))
grep -c '^## ' CLAUDE.md   # 6
git diff --numstat CLAUDE.md | awk '{exit !($2 == 0)}'   # no existing line removed
grep -c 'LIVE_PROCESSING_APPROVED' CLAUDE.md   # 1 (prototype constraints kept)
```
- `MCP_CUSTOMER_TOKEN=$(openssl rand -hex 32) MCP_TELLER_TOKEN=$(openssl rand -hex 32) /tmp/ruribot` starts, and `curl -s localhost:9000/healthz` prints `ok`.
- `curl -s -o /dev/null -w '%{http_code}' -X POST localhost:9000/mcp/customer` prints `401`.
