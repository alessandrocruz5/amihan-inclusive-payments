# ruribot-hermes

Customer Ruri and Teller Ruri on Telegram: Hermes Agent, a Go MCP server, Postgres and a Telegram Mini App.

## Source of truth
- The plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. Where it deviates
  from `docs/hermes-setup.md`, the plan wins.

## Guardrails
- People decide. No MCP tool approves, declines, decides, scores or changes a loan, and none writes to the core.
  Decisions happen only in the Mini App (`internal/miniapp`), signed by Telegram.
- The MCP server is the policy boundary. Identity comes only from a verified `_caller` stamp (plan S5), never
  from other tool arguments.
- A borrower sees only their own case and never flags, lookups or bank records (plan D9).
- The checklist is derived by code, never stored.
- Every loan-file line cites `[src: …]`, `[rule: …]` or `[record: …]`.
- Customers are matched by exact name only.
- Synthetic data only.
- Every tool call and decision is audited, and the action fails if the audit row can't be written.
- UIs render untrusted text with `textContent` only.
- Tagalog strings are drafts.

## Never edit
- `loan-file-agent/` or `ruri-bot/`. They are references; `testdata/export_golden.py` only imports and reads them.

## Never commit
- `.env`, `hermes/*/config.yaml` or Hermes runtime data (sessions, cache).

## Commands
- See the root `CLAUDE.md` `## Commands`.

## Layout
```
ruribot-hermes/
  CLAUDE.md                                   folder rules (P01)
  README.md                                   setup, runbook, checks, cleanup (P15, P16)
  SPIKE.md                                    G1 checklist; the user records results (P03)
  .gitignore  .env.example                    (P02; .env.example finalised P15)
  docker-compose.yml                          postgres, mcp-server, hermes-customer, hermes-teller, caddy (P02); proxy + networks + pruner (P15); smoke profile (P16)
  Caddyfile                                   HTTPS, /app/* only (P02)
  setup-cron.sh                               teller digest (P14; cut first)
  proxy/squid.conf                            (P15)
  hermes/
    plugins/ruri_guard/plugin.yaml __init__.py test_ruri_guard.py   probe (P03), final (P13); mounted ro in both Hermes containers
    customer/                                 mounted at /opt/data in hermes-customer
      config.example.yaml (P03, P14)  SOUL.md (P14)
    teller/                                   mounted at /opt/data in hermes-teller
      config.example.yaml (P03, P14)  SOUL.md (P14)  skills/loan-review/SKILL.md (P14)
  mcp-server/                                 Go module `ruribot`
    go.mod go.sum Dockerfile
    cmd/ruribot/main.go                       MCP :9000, Mini App :8080, daily core import + purge (D24)
    cmd/smoke/main.go                         (P16)
    internal/policy/policy.go agri.yaml       (P04, P05)
    internal/rules/ names clean evaluate messages crosscheck lookup loanfile recheck assess golden_test   (P05, P06)
    internal/core/seed.go seed/customers.csv seed/loans.csv   (P04, P07)
    internal/store/store.go purge.go migrations/001_init.sql storetest/storetest.go store_test.go purge_test.go   (P07)
    internal/reader/reader.go reader_test.go  (P08)
    internal/notify/notify.go templates.go notify_test.go   (P08)
    internal/callerid/callerid.go callerid_test.go   (P09)
    internal/mcpserver/server.go audit.go media.go customer_tools.go teller_tools.go *_test.go   (P01, P09–P11)
    internal/caseview/caseview.go caseview_test.go   shared case detail for teller tools and the Mini App (P11)
    internal/miniapp/initdata.go miniapp.go static/index.html static/app.js *_test.go   (P12)
    testdata/export_golden.py testdata/golden/{B*.json,prompt.txt,sidecars.json} testdata/samples/{B14,B14-R}/*.png   (P04)
```
