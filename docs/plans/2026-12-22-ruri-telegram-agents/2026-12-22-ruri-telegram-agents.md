---
type: plan
kind: feature
status: draft
repo: amihan-inclusive-payments
delivery: local
base:
sprint:
epic:
created: 2026-12-22
risk: high
prompts: 16
graph_built: none
tags: [plan]
---
# Ruri on Telegram: Customer Ruri and Teller Ruri (Hermes + Go)

## Request
> help me create ruri bot agents. the main focus is that we will use telegram to interact with the agent. the point is so that we remove the need for a farmer or someone in provincial areas to have to keep going back and forth to the bank to apply for a loan. it handles loan case creation and management. there is a customer facing agent and a teller facing agent. teller ruri will allow tellers to get the details of loan cases and run approval. customer ruri will allow them to create a loan case and upload the necessary documents needed. let me  know if you have other contexts you need for this but this is the main idea of the agent system.

| # | Requirement |
|---|---|
| R1 | Telegram is the channel for both agents. **Customer Ruri** (borrowers) and **Teller Ruri** (tellers) are separate bots, both run by Hermes Agent. Hermes is the demo's highlight (memory `hermes-go-build-decision`). |
| R2 | A borrower in a provincial area starts a loan case from Telegram with no bank visit. They give privacy consent first; the case is bound to their Telegram account. |
| R3 | The borrower sends the required documents as Telegram photos. Ruri says what each one counts for and what is still missing, and submits the file for review once it is complete. |
| R4 | The borrower manages their case in Telegram: status, what the teller asked for, more documents, withdraw. |
| R5 | A teller lists loan cases and gets a case's details: checklist, flags, documents, bank records and the cited loan file. |
| R6 | A teller runs approval: **approve, decline or ask for more**. The teller makes the decision, and it is recorded with the teller's Telegram identity as Telegram signs it (D2). The borrower is told through Customer Ruri's bot. |
| R7 | Separation. A borrower reaches only their own case and never sees bank records, flags or other borrowers. No agent can record a decision. |
| R8 | Every tool call, Mini App case view and decision writes an audit row in the case engine. If the audit row can't be written, the call fails (fails closed). Source: `ruri-bot/PROBLEM.md` §6, `docs/hermes-setup.md` §3. |
| R9 | Ready by **5 Jan 2027** on one box with docker compose: agri product, synthetic data only (user, 2026-12-22). |

## Context used
- User answers (2026-12-22, this session): Mini App for decisions, open onboarding with caps, target Jan 5, supersede the Nov 30 plan, and our server reads the photos.
- Memory `hermes-go-build-decision` (2026-11-30): Hermes is mandatory and the highlight; Go is settled (don't relitigate it); the Python app is the reference and its outputs are the golden fixtures.
- `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md` (draft, never built; `ruribot-hermes/` doesn't exist). Reused here:
  - its S6–S8 (rules API, golden fixture, Python parity traps), copied below as S10–S12;
  - its store and audit patterns (D19 fail closed, D20 checklist derived);
  - its Hermes hardening (D16 toolsets, D17 config.example);
  - prompts 01–07 and 09–13 as templates for prompts here.
- `docs/hermes-setup.md` §2 (models), §3 (tools, no decision tool), §4 (approvals), §6 (BotFather steps), §7 (verify list).
- `ruri-bot/PROBLEM.md`: §2 says v1 scope excludes borrower messaging and credit decisioning. This request brings both in (D2, D10). §3 users. §6: human in the loop, auditability, Data Privacy Act. §8 Q5: cloud processing is unresolved, hence synthetic data only.
- `loan-file-agent/CLAUDE.md`: guardrails (people decide, cite every line, exact name matching, fictional data, `textContent` only). "No approve/decline buttons" applies inside `loan-file-agent/` only; D2 supersedes it for `ruribot-hermes/`.
- Code:
  - `loan-file-agent/app/app.py:50` (`MODEL = claude-haiku-5-5`), `:53` (`MAX_SIDE = 1568`), `:55-79` (`DOC_TYPES`, `PROMPT`), `:98-151` (`sniff`, `to_block`, `parse_json`, `ReadError`, `read_live` with `max_tokens=16000` and the stop_reason handling), `:154-157` (`read_offline`), `:160-212` (`to_number`, `clean`, `read_one`).
  - `loan-file-agent/app/samples/borrowers/{B01..B20,B14-R}`: B14 and B14-R PNGs are 18–38 KB each.
- Hermes docs (hermesagent.com, read 2026-12-22 by a fetch agent; some parts were summaries of truncated pages):
  - **MCP servers get no per-request user identity.** Headers support only `${VAR}` expansion at connect time.
  - Plugin hooks:
    - `pre_tool_call` gets `tool_name, args, session_id, …` and can return `block | approve | modify`; `modify` is shallow-merged over the args and fails closed on timeout.
    - `pre_llm_call` gets `session_id, platform, sender_id, user_message`.
    - `pre_gateway_dispatch` can `skip`.
  - Access:
    - `GATEWAY_ALLOW_ALL_USERS=true` or `*` opens the bot to everyone. The docs warn against this for bots with a terminal.
    - DM pairing allows at most 3 pending codes.
  - Sessions are keyed `agent:<profile>:telegram:dm:{chat_id}:{thread_id}`; in a DM, `chat_id` is the user ID.
  - Approvals:
    - `approvals.tools` takes `ask | deny` per tool glob. `ask` fires even under `/yolo` and `approvals.mode: off`.
    - `approvals.approvers` with `approvers_only`.
  - Commands: `allow_admin_from` and `user_allowed_commands` gate slash commands.
  - Multi-profile gateways exist (one bot token per agent).
  - Inbound media: voice notes are saved under `~/.hermes/cache/audio/`, and the path is shown to the agent. Photo paths aren't documented. The Bot API caps downloads at 20 MB.
- OpenCode docs (read 2026-12-22):
  - Zen Anthropic Messages endpoint: `https://opencode.ai/inference/anthropic/v1/messages` (Claude models).
  - Auth is shown only as `Authorization: Bearer`.
  - Image input isn't documented for Claude on Zen.
  - Retention: Zen's Anthropic models keep requests 30 days; on Go, Kimi K3 and GLM-5.3-Flash keep 0 days.
- Telegram Mini App rules, used in S6: `initData` is checked with HMAC-SHA256 keyed by `HMAC_SHA256("WebAppData", bot_token)`; `web_app` inline buttons work only in private chats. The test vector was computed in this session (S6).
- Toolchain: go 1.27.1, docker 29.8.2 / compose 5.6.0, uv, psql. No caddy or cloudflared locally (they run in containers). `loan-file-agent/app/.venv` is missing and gets rebuilt in P04.
- Graph: none (`graphify-out/` is absent). All new code lives in a new folder, and the blast radius comes from grep and notes.

## Options
**Recording the teller's decision** (asked 2026-12-22)

| Option | Cost | Time | Risk | Maintenance | Compliance |
|---|---|---|---|---|---|
| Telegram Mini App, signed `initData` | HTTPS host (Caddy) | +1 prompt | Medium: HTTPS and BotFather `/newapp` setup | Small vanilla page | Strongest: Telegram signs the teller's identity, and no model is in the decision path |
| Hermes `record_decision` tool with `approvals.tools: ask` | None | Fastest | The model drafts the decision | Low | Weak: the server can't prove who tapped Allow (hermes-setup §4) |
| Browser teller screen | Basic auth | +1 prompt | Low | Second UI | Good, but not on Telegram |

**Recommendation:** Mini App. **Chosen:** Mini App (user).

**Who reads the borrower's photos** (asked 2026-12-22)

| Option | Cost | Time | Risk | Compliance |
|---|---|---|---|---|
| Our server reads the stored original with the fixed Python prompt | One model call per photo (Haiku 5.5) | +~1 day | Low; the endpoint shape needs a spike check | Readings are reproducible (prompt hash) and the borrower can't talk the reader into a value |
| Hermes's model reads and passes the fields | None | Fastest | The borrower can steer the reading by chat | The checklist is only as good as the teller's check |

**Recommendation:** the server reads. **Chosen:** the server reads (user).

## Decisions
- **D1 Supersede the Nov 30 plan** *(user)*. It is marked `abandoned` in `_index.md`. Its rules port, fixtures, store pattern and Hermes hardening are reused here (S10–S12 are copies), so no prompt reads the old plan.

- **D2 Tellers decide in a Telegram Mini App** *(user)*.
  - Teller Ruri replies with a review link. The page shows the file and the original photos. Approve, Decline and Ask-for-more go straight to our server with `initData` that Telegram signed; the server checks it with the teller bot token and requires the teller's ID in `TELLER_TELEGRAM_IDS`.
  - No MCP tool approves, declines or decides, and the agent has no path to `/app/`.
  - This supersedes, for `ruribot-hermes/` only:
    - Nov 30 D10;
    - hermes-setup §3's "no tool to approve" (it still holds: the decision isn't a tool);
    - `loan-file-agent/CLAUDE.md`'s "no approve/decline buttons";
    - PROBLEM.md §2's "credit decisioning" exclusion. People decide; the agent still never decides, recommends or scores.

- **D3 Anyone can start, with caps** *(user)*.
  - The customer bot is open to all Telegram users. Consent comes first (D12).
  - Each Telegram account may have **one open case**, enforced by a partial unique index.
  - `MAX_NEW_CASES_PER_DAY` (default 30) is a global cap per Manila day.
  - At most **20 documents per case**.
  - The plugin limits messages per sender: `RURI_RATE_PER_HOUR`, default 40 a rolling hour.
  - The teller checks identity from the ID photo and core records before deciding.

- **D4 Target 5 Jan 2027** *(user)*. Only about 6 working days remain once the PH holidays (Dec 24–25, 30–31, Jan 1) are out.
  - **Cut rule:** if P12 isn't done by **31 Dec, 18:00 Manila**, cut in this order:
    1. the teller cron digest (P14 `setup-cron.sh`);
    2. the squid egress proxy (P15);
    3. `withdraw_application` (P10);
    4. the smoke binary (P16), replaced by the README rehearsal.
  - **Never cut:** the identity stamp, the decision path, audit, consent, the caps, or the parity tests.

- **D5 Our server reads photos** *(user)*. `internal/reader` ports `read_one` (S13):
  - the same `sniff`, the **byte-identical `PROMPT`** (checked against `testdata/golden/prompt.txt`), `parse_json` and `clean`;
  - model `READER_MODEL` (default `claude-haiku-5-5` = reference `CASE_MODEL`), `max_tokens` 16000;
  - if the reply stops on `max_tokens` or `refusal`, the document becomes illegible with the Python note;
  - every document row stores the model and the prompt's sha256.

  **Recorded divergences:**
  - no resize to 1568 px (Telegram photos are already 1280 px or smaller; files over 5 MiB are refused);
  - a transport failure is a refusal ("try again"), not a stored illegible document.

  `READER_MODE=fixture` (sha256 → sidecar) exists for tests and the smoke only: Telegram recompresses photos, so it can't serve live use.

- **D6 Two Hermes containers**: `hermes-customer` (public) and `hermes-teller` (allowlisted). Each has its own data dir, bot token, MCP bearer token and stamp key. **Reason:** the public agent shares no process, config or credential with the staff agent, and this doesn't depend on the newer multi-profile gateway.

- **D7 Caller identity comes from the `ruri_guard` Hermes plugin** (S5).
  - The plugin learns the Telegram sender for each session and merges a `_caller` stamp into every `ruribot` tool call. The stamp is HMAC-signed with `RURI_STAMP_KEY`, which the model can't read: the file, terminal and code toolsets are off.
  - The server refuses a missing, forged or stale (>300 s) stamp and audits the refusal.
  - **Threat model:** the customer agent is treated as the borrower. Even fully prompt-injected, it can only do what that borrower could do to their own case.
  - **Pending G1.** Fallback F1 if it fails.

- **D8 File handoff**:
  - `hermes-customer`'s media cache is mounted **read-only** into `mcp-server`.
  - The plugin signs a `file_ref` only if that path arrived in the **same chat** (it keeps a list per session).
  - The server checks the prefix and refuses `..` and symlink escapes, sniffs the type (PNG, JPEG, WEBP, GIF, PDF), and refuses files over 5 MiB.
  - The original is stored in Postgres (`document_files.bytes`) for the teller.
  - **Pending G1.** Fallback F2 if it fails.

- **D9 What the borrower sees**: their checklist items (status, label en/tl, reason), unrecognised labels, gap text, status, the teller's request (items + note) and the decision.
  - **Never:** flags, alteration signs, lookups, bank records, other cases or Telegram IDs. A name match could point at another customer's core record, so even "their" record is off-limits.
  - Tellers see everything.

- **D10 Notifications are deterministic templates** (S7), sent by the Go server through the Bot API.
  - **To the borrower**, through the customer bot, on a decision.
  - **To each teller**, by DM through the teller bot, when a case is submitted. The message carries a `web_app` "Review" button; those buttons only work in private chats.
  - **Best effort:** one attempt, recorded in `notifications`. `get_my_status` is the reliable path. `NOTIFY_ENABLED != true` logs instead of sending.
  - Tagalog text is a draft.

- **D11 No SMS/Twilio, no field officers.** The borrower is on Telegram, and the request names only customers and tellers.

- **D12 Consent**:
  - The privacy notice is server-owned: version `v1`, tl/en drafts.
  - It says this is a test pilot and asks people not to send real documents.
  - `give_consent` sits behind Hermes `approvals.tools: ask`, so the borrower's own confirmation (outside the model) is needed. `withdraw_application` has the same gate.
  - `start_application` refuses without consent.

- **D13 Case lifecycle**:
  - `collecting → in_review → approved | declined | more_info`.
  - `more_info → in_review` needs at least one document added after the request, and a complete file.
  - `withdrawn` is reachable from any open status.
  - Open means `collecting`, `in_review` or `more_info`.
  - A decision is accepted only on `in_review`, inside one transaction.

- **D14 Loan packet**:
  - Built by `rules.BuildLoanFile` at `submit_for_review`: versioned, sha256 stored.
  - The Mini App posts the `packet_version` the teller saw, and the server refuses a stale one (409).
  - The decision row stores the packet's sha256.

- **D15 The teller endpoint is read-only**: `list_cases` and `get_case`.
  - `get_case` returns `review_link` = `https://t.me/<TELLER_BOT_USERNAME>/<MINIAPP_SHORT_NAME>?startapp=<case_no>`. This needs BotFather `/newapp`.
  - The submit notification's button uses `https://<RURI_PUBLIC_HOST>/app/?case=<case_no>`.

- **D16 Hosting**:
  - One EC2 box.
  - Caddy terminates HTTPS for `RURI_PUBLIC_HOST` (an sslip.io name for the box's IP works with Let's Encrypt) and routes **only** `/app/*` to `mcp-server:8080`.
  - The MCP listener `:9000` isn't published.

- **D17 Hermes hardening**, from hermes-setup §3–4 and Nov 30 D16/D17:
  - Toolsets off: `memory, web, search, terminal, browser, code_execution, file, delegation, cronjob, session_search`. The customer bot also turns off `skills` (public: nothing to load or edit).
  - Approvals: `approvals.mode: manual`, `cron_mode: deny`.
  - Config: `config.example.yaml` is copied to a git-ignored `config.yaml`.
  - Customer bot:
    - `allow_admin_from: []` and `user_allowed_commands: [new, help]`;
    - DM only (BotFather `/setjoingroups` → Disable);
    - `dm_threads: shared`, so one session per DM.

- **D18 Delivery is `local`**: no Jira key and no TASKS.md. Prompts run in order on `ruri-bot-proto`.
  - New code goes in `ruribot-hermes/`.
  - `loan-file-agent/`, `ruri-bot/`, `docs/hermes-setup.md`, `docs/diagrams/` and `docs/mockups/` are read-only.

- **D19 Commands**: the `## Commands` lines in End-to-end verification. P01 writes them into a new root `CLAUDE.md`. Lines for files that don't exist yet are guarded, so they pass from P01 on.

- **D20 Go dependencies**, nothing else:
  - `github.com/modelcontextprotocol/go-sdk`
  - `github.com/jackc/pgx/v5`
  - `gopkg.in/yaml.v3`
  - `golang.org/x/text` (NFKD parity)

  Reader, notify, callerid and initData use only the stdlib. The plugin uses only Python's stdlib.

- **D21 Models**:
  - Both agents: `claude-sonnet-5-5` on OpenCode Zen (Tagalog quality). Haiku is commented in as the customer cost option.
  - Reader: `claude-haiku-5-5`.
  - One key, `OPENCODE_API_KEY`, is passed to Hermes as `OPENCODE_ZEN_API_KEY`.

- **D22 Kept from Nov 30**:
  - The checklist is derived on read and never stored (D20).
  - Audit is append-only, and a failed audit write fails the call (D19).
  - Golden pin today = 2026-11-29, case id `GOLDEN` (D13).

- **D23 Agri only.** Microenterprise is a non-goal (PROBLEM.md §2; "a farmer" in the request).

**Fallbacks** (a G1 no-go stops the build at that point, and the CTO re-plans with the user):
- **F1, the plugin can't stamp identity:** case PIN.
  - `start_application` returns a 6-digit PIN, shown once.
  - Customer tools take `case_no` + `pin`. The server stores a salted sha256 and locks after 5 failures.
  - Teller tools take no identity (the bot is allowlisted, the tools are read-only).
  - Affects P09, P10, P13 and P14.
- **F2, the agent can't see a photo path:** a customer Mini App upload page on the customer bot.
  - The page checks `initData` with the customer bot token and uploads straight to our server.
  - Customer Ruri links to it.
  - Affects P10 and adds one prompt.

**Assumptions** (for `/audit-plan` to challenge; G1 verifies the Hermes ones):
- **Plugins:** they load from `/opt/data/plugins/<name>/` (`plugin.yaml` + `__init__.py` with `register(ctx)`), possibly listed under `plugins.enabled`. `pre_llm_call` (or `post_gateway_admission`) exposes `sender_id` together with `session_id`, and `pre_tool_call`'s `modify` reaches the MCP call.
- **Photos:** inbound photos are saved under `/opt/data/cache/…`, and the agent sees that path. `mcp-server` (distroless uid 65532) can read them through the mount; otherwise compose sets `user:` or a group.
- **Env and access:** Hermes reads `TELEGRAM_BOT_TOKEN`, `TELEGRAM_ALLOWED_USERS`, `OPENCODE_ZEN_API_KEY` and `GATEWAY_ALLOW_ALL_USERS` from the container environment, so compose `.env` is the single source. Otherwise there's an `/opt/data/.env` per agent.
- **Consent prompt:** `approvals.tools` applies to a `trust: full` server, and the DM requester can answer the prompt.
- **OpenCode:** the Anthropic endpoint accepts base64 image and PDF blocks, with `x-api-key` + `anthropic-version: 2023-06-01` or `Authorization: Bearer`. SPIKE item 9 records which.
- **Go SDK:** the API shape is `mcp.NewServer`, `mcp.AddTool`, `mcp.NewStreamableHTTPHandler`, `mcp.ToolAnnotations{ReadOnlyHint}`, `CallToolResult{IsError}`. Typed input structs reject unknown properties, so every input struct declares `_caller`.
- **User's out-of-repo steps:**
  - two BotFather bots;
  - `/newapp` on the teller bot with `https://<RURI_PUBLIC_HOST>/app/`;
  - teller Telegram IDs;
  - the OpenCode key, plus a spend limit in the OpenCode console;
  - the EC2 box with ports 80/443 open;
  - the spike (G1) and the rehearsal (G2).
- **Bot username:** kept private during the pilot, so strangers are unlikely to send real documents.

**Non-goals:**
- SMS/Twilio, Messenger, field-officer flows.
- Microenterprise (D23).
- Disbursement, any write to the core, eKYC beyond the teller's own check, maker-checker (two-teller) approval.
- Model-written summaries, ratios, scores, the Higala score, search over policy, RAG.
- A teller web screen outside Telegram.
- Borrowers deleting or replacing documents (they send another photo).
- Resizing; files over 5 MiB.
- Automatic notification retries.
- Retention automation, EKS/RDS.
- Editing the read-only folders (D18).

## Shared specification
Prompts point here by section number. This section is the contract between prompts. A prompt that needs to change it stops and reports instead.

### S1 Layout
```
CLAUDE.md                                     repo profile (P01)
ruribot-hermes/
  CLAUDE.md                                   folder rules (P01)
  README.md                                   setup, runbook, checks, cleanup (P15, P16)
  SPIKE.md                                    G1 checklist; the user records results (P03)
  .gitignore  .env.example                    (P02; .env.example finalised P15)
  docker-compose.yml                          postgres, mcp-server, hermes-customer, hermes-teller, caddy (P02); proxy + networks (P15); smoke profile (P16)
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
    cmd/ruribot/main.go                       MCP :9000, Mini App :8080, core import ticker
    cmd/smoke/main.go                         (P16)
    internal/policy/policy.go agri.yaml       (P04, P05)
    internal/rules/ names clean evaluate messages crosscheck lookup loanfile recheck assess golden_test   (P05, P06)
    internal/core/seed.go seed/customers.csv seed/loans.csv   (P04, P07)
    internal/store/store.go migrations/001_init.sql storetest/storetest.go store_test.go   (P07)
    internal/reader/reader.go reader_test.go  (P08)
    internal/notify/notify.go templates.go notify_test.go   (P08)
    internal/callerid/callerid.go callerid_test.go   (P09)
    internal/mcpserver/server.go audit.go media.go customer_tools.go teller_tools.go *_test.go   (P01, P09–P11)
    internal/caseview/caseview.go caseview_test.go   shared case detail for teller tools and the Mini App (P11)
    internal/miniapp/initdata.go miniapp.go static/index.html static/app.js *_test.go   (P12)
    testdata/export_golden.py testdata/golden/{B*.json,prompt.txt,sidecars.json} testdata/samples/{B14,B14-R}/*.png   (P04)
```

### S2 Environment keys
All secrets live in `ruribot-hermes/.env` (compose level). Compose passes each container only what it needs.

| Key | Read by | Notes |
|---|---|---|
| `POSTGRES_PASSWORD` | postgres; compose builds `DATABASE_URL` | |
| `DATABASE_URL` | mcp-server | `postgres://ruribot:${POSTGRES_PASSWORD}@postgres:5432/ruribot?sslmode=disable` |
| `MCP_ADDR` (`:9000`), `APP_ADDR` (`:8080`) | mcp-server | defaults in brackets |
| `MCP_CUSTOMER_TOKEN`, `MCP_TELLER_TOKEN` | mcp-server; each Hermes's config headers `${…}` | ≥32 chars each, and they must differ; the server refuses to start otherwise |
| `RURI_STAMP_KEY_CUSTOMER`, `RURI_STAMP_KEY_TELLER` | mcp-server; passed to each Hermes as `RURI_STAMP_KEY` | ≥32, must differ, and must differ from the MCP tokens |
| `CUSTOMER_BOT_TOKEN`, `TELLER_BOT_TOKEN` | mcp-server (notify; `initData` = teller); each Hermes as `TELEGRAM_BOT_TOKEN` | never logged |
| `TELLER_BOT_USERNAME`, `MINIAPP_SHORT_NAME` | mcp-server | `review_link` (D15) |
| `TELLER_TELEGRAM_IDS` | mcp-server; hermes-teller as `TELEGRAM_ALLOWED_USERS` | comma-separated numeric IDs |
| `TELLER_HOME_CHANNEL` | hermes-teller as `TELEGRAM_HOME_CHANNEL` | digest target (P14) |
| `RURI_PUBLIC_HOST` | mcp-server (button URL), caddy | e.g. `203-0-113-7.sslip.io` |
| `OPENCODE_API_KEY` | mcp-server (reader); each Hermes as `OPENCODE_ZEN_API_KEY` | |
| `READER_MODE` (`live`), `READER_MODEL` (`claude-haiku-5-5`), `READER_BASE_URL` (`https://opencode.ai/inference/anthropic`), `READER_FIXTURES` (`/golden/sidecars.json`), `READER_AUTH` (`x-api-key`) | mcp-server | `fixture` mode for tests/smoke only. `READER_AUTH` is `x-api-key` or `bearer`, per SPIKE item 9. |
| `HERMES_MEDIA_PREFIX` (`/opt/data/cache`), `HERMES_MEDIA_ROOT` (`/media/customer`) | mcp-server; the prefix also goes to hermes-customer as `RURI_MEDIA_PREFIX` | from SPIKE item 2 |
| `MAX_NEW_CASES_PER_DAY` (`30`) | mcp-server | D3 |
| `NOTIFY_ENABLED` (`false`) | mcp-server | `true` sends through Telegram |
| `RURI_AGENT`, `RURI_STAMP_KEY`, `RURI_MEDIA_PREFIX`, `RURI_RATE_PER_HOUR` (`40`) | the Hermes containers (plugin) | `RURI_AGENT` is `customer` or `teller` |
| `GATEWAY_ALLOW_ALL_USERS=true` | hermes-customer only | or `TELEGRAM_ALLOWED_USERS=*`, per SPIKE item 3 |
| `HERMES_TAG` (`stable`) | compose | pinned after G1 |
| `HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY` | the Hermes containers, mcp-server | P15 |
| `TEST_DATABASE_URL` | go tests | DB tests `t.Skip` without it |

### S3 Customer tools (`/mcp/customer` → Hermes server `ruribot`, `trust: full`)
- **Input and identity.** Every input struct has `_caller` (S5) plus the fields below. The identity is the verified `_caller.tg` (int64), and only that.
- **Refusals** are `IsError` results with one plain-English reason that the agent translates.
- **Every output is projected per D9.** No output contains the keys `flags`, `lookup`, `alteration_signs`, `record`, `customer_id` or `tg`.

| Tool | readOnlyHint | Input | Output |
|---|---|---|---|
| `get_my_status` | true | — | `consent{given, version:"v1", notice?{en,tl}}` (notice only when not given). `case`: null, or `{case_no, product, applicant, status, created_at, required[{id,label,label_tl,accepts}], items[{id,label,label_tl,status,file,reason}], unrecognised, counts, complete, gap_text{en,tl}, request?{items[{id,label,label_tl}], note, at}, decision?{decision, at}}`. `case` = the open case, else the latest case. Plus `can_start` (bool) and `why_not?`. |
| `give_consent` | false | `notice_version` (enum `["v1"]`) | `{given:true, version, at}`. Idempotent. Hermes asks the borrower first (D12). |
| `start_application` | false | `applicant_name` (1–120, as printed on their ID), `product` (enum = `policy.Names()`), `lang` (enum `tl`/`en`, default `tl`) | `{case_no, status:"collecting", required[…], gap_text{en,tl}}` |
| `submit_document` | false | `file_ref` (the local path of the photo the borrower sent in this chat) | `{file_label, doc_type, legible, legibility_note, read{name_on_document, issue_date, expiry_date, address, farm_size_ha, amount_php}, counts_for[item ids], changed{resolved, still_open, new_gaps}, counts, complete, gap_text{en,tl}}` |
| `submit_for_review` | false | — | `{case_no, status:"in_review", packet_version}` |
| `withdraw_application` | false | `confirm` (must be `true`) | `{case_no, status:"withdrawn"}`. Hermes asks first (D12). |

**Refusals** (no state change; audit row with `ok=false`):

`start_application` refuses with:
- "please agree to the privacy notice first"
- "you already have an open application <case_no>"
- "we're not taking new applications today; please try again tomorrow" (daily cap)

`submit_document` refuses with:
- "you have no application that is collecting documents"
- "this application already has 20 documents; contact the bank"
- "that file isn't available; please send the photo again" (not found, outside the root, or the ref doesn't match the stamp)
- "unsupported file type (use PNG, JPEG, WEBP, GIF or PDF)"
- "the file is larger than 5 MB; send it as a photo instead"
- "couldn't read the photo right now; please try again in a minute" (reader transport error; nothing stored)

`submit_for_review` refuses with:
- "the file is not complete yet: <gap list>"
- "send at least one new document for what the bank asked before resubmitting"
- "this application can't be submitted now (<status>)"

`withdraw_application` refuses with "you have no open application".

**Further rules:**
- `file_label` = `doc-NN.<ext>` (NN = the case's document count + 1, two digits; ext from the media type: `jpg`, `png`, `webp`, `gif`, `pdf`).
- `counts_for` = the ids of the items whose `file == file_label` after assessment.
- `changed` = `rules.Compare` before vs after, without the flag lists.
- Timeline: `case_opened`, `document_added {file_label, doc_type, legible}`, `submitted {packet_version}`, `withdrawn`.

### S4 Teller tools (`/mcp/teller` → Hermes server `ruribot`, `trust: full`, all `readOnlyHint: true`)
The stamp's `tg` must be in `TELLER_TELEGRAM_IDS`; otherwise the refusal is "not a teller".

| Tool | Input | Output |
|---|---|---|
| `list_cases` | `status?` (enum `open, collecting, in_review, more_info, approved, declined, withdrawn`; default `open`) | `{as_of, cases[{case_no, applicant, product, status, days_open, submitted_at, counts, gaps[ids], flags[ids], packet_version}]}` |
| `get_case` | `case_no` (`^LF-\d{4}-\d{4,}$`) | `{case_no, product, applicant, status, lang, created_at, submitted_at, assessment, lookup, documents[{file_label, doc_type, legible, legibility_note, fields, reader_model, created_at}], packet{version, markdown}\|null, decisions[{decision, teller_name, reason, requested_items, packet_version, at}], timeline[{at, step, actor, detail}], review_link, note}` |

- `list_cases` sorting: `in_review` first (oldest `submitted_at` first), then `more_info`, then `collecting`, then the rest by `case_no`. At most 50 rows.
- `get_case`:
  - `assessment` is the full `rules.Assess` result: items, unrecognised, extra, flags, counts, complete, gap_text.
  - `lookup` is the `rules.Lookup` JSON.
  - `note` = "Fields were read from the photos by the server's reader; check the originals in the Review app. Decisions are made only in the Review app."

### S5 Caller stamp (plugin ↔ server)
**What the plugin merges.** Into the args of every call to a `ruribot` tool, the plugin merges:

`"_caller": {"v":1, "agent":"customer"|"teller", "tg":"<sender id, digits>", "tool":"<bare tool name>", "ts":<unix seconds>, "ref":"<file_ref arg or empty>", "sig":"<hex>"}`

`sig = hex(HMAC_SHA256(RURI_STAMP_KEY, "v1|" + agent + "|" + tg + "|" + tool + "|" + ts + "|" + ref))`

**What the server verifies** (`internal/callerid`), with the endpoint's key and agent:
- `v == 1`;
- `agent` matches the endpoint;
- `tool` equals the tool being called;
- `|now − ts| ≤ 300`;
- `tg` matches `^[1-9][0-9]{0,18}$` and parses as int64;
- `ref` equals the call's `file_ref` (`""` for tools without one);
- the signature matches (constant-time compare).

Any failure → `IsError` "caller could not be verified", plus an audit row with `actor = "unverified"`. The `sig` is never stored: audit `args` keep `_caller` minus `sig`.

**What the plugin does around the stamp:**
- It blocks a `ruribot` call when:
  - the sender is unknown for the session;
  - `file_ref` isn't a path seen in **this session's** user messages under `RURI_MEDIA_PREFIX`;
  - `RURI_STAMP_KEY` is missing or shorter than 32 characters (fail closed).
- Customer only: it skips inbound messages above `RURI_RATE_PER_HOUR` per sender (a rolling hour).
- Tool names may be `mcp__ruribot__<tool>` or `mcp_ruribot_<tool>`. Parse with `^mcp_{1,2}ruribot_{1,2}(.+)$`. SPIKE item 7 records which one Hermes uses.

**Test vectors** (key `test-stamp-key-0123456789abcdef0123`; both Go and Python tests assert all three):

| agent | tg | tool | ts | ref | sig |
|---|---|---|---|---|---|
| customer | 123456789 | submit_document | 1767225600 | `/opt/data/cache/images/a.jpg` | `b8ce40f5bb8c8c81e9d55f5bc95857d0fb56a79869327ec16ca408259b2cc1eb` |
| customer | 123456789 | submit_document | 1767225600 | (empty) | `31379d15c7ec84ceec8cc8f3993a1aee237ce6c7b7ca432b8a37c6d562b2da63` |
| teller | 111222333 | get_case | 1767225600 | (empty) | `fec8900e3aa7107dfa6b8f473d9a099e85cf8a90dc71b54b722dec7f23770a9f` |

### S6 Teller Mini App (`internal/miniapp`, listener `APP_ADDR`, public as `https://<RURI_PUBLIC_HOST>/app/`)
**Auth.** Every API request sends `Authorization: tma <initData>` (no cookies, so no CSRF surface). The check:
1. Parse the query string. `hash` is required.
2. `data_check_string` = every other field as `key=value` (URL-decoded), sorted by key, joined with `\n`.
3. `secret = HMAC_SHA256(key="WebAppData", msg=TELLER_BOT_TOKEN)`; the hash must equal `hex(HMAC_SHA256(secret, data_check_string))` (constant-time).
4. `auth_date` must be ≤ 24 h old for GET and ≤ 1 h for POST; otherwise 401 "reopen the review".
5. `user.id` must be in `TELLER_TELEGRAM_IDS`; otherwise 403.

**Routes:**

| Route | Behaviour |
|---|---|
| `GET /app/`, `GET /app/app.js` | Embedded static files. The page loads `https://telegram.org/js/telegram-web-app.js`. |
| `GET /app/api/cases/{case_no}` | Same body as teller `get_case` (S4) minus `review_link`; each document adds `url`. Audit `{endpoint:"miniapp", tool:"view_case", actor:"tg:<id>"}`. 404 if unknown. |
| `GET /app/api/cases/{case_no}/files/{file_label}` | The original bytes with the stored media type, `Content-Disposition: inline`, `Cache-Control: no-store`. |
| `POST /app/api/cases/{case_no}/decision` | Body below. Results: 200 `{case_no, status, notified}`; 400 validation; 409 wrong status or stale version. |

**Decision body:** JSON, at most 4 KiB, `Content-Type: application/json`:
- `decision`: `approve`, `decline` or `more_info`;
- `packet_version`: int;
- `reason`: trimmed and `OneLine`d. Required, 3–500 chars, for decline and more_info; optional, ≤500, for approve;
- `items`: ≥1 id from the product's items for more_info; otherwise empty.

**Decision processing:**
1. `store.Decide` runs in one transaction: lock the case, require `in_review`, require the latest packet version, insert the decision (teller id and name, packet sha256, initData hash), update status and `decided_at`, add timeline `decided`, insert the audit row.
2. Then notify the borrower (S7).

**Headers on every response:**
- `X-Content-Type-Options: nosniff`
- `Referrer-Policy: no-referrer`
- `Cache-Control: no-store`
- CSP: `default-src 'none'; script-src 'self' https://telegram.org; style-src 'self' 'unsafe-inline'; img-src 'self' blob:; connect-src 'self'; frame-ancestors https://web.telegram.org https://*.telegram.org`

**UI** (`textContent` only):
- Banner: "Synthetic data only · Ruri prepares the file; you decide."
- The checklist, flags, bank records and documents (images loaded with `fetch` + `URL.createObjectURL`, labelled "read by the server's reader; check the original"), the loan file in a `<pre>`, and the decision history.
- Approve / Decline / Ask for more, each confirmed with `Telegram.WebApp.showConfirm`.
- The case comes from `initDataUnsafe.start_param`, else the `?case=` query.

**Test vector:**
- bot token: `123456:TEST-TOKEN-for-ruribot-tests`
- initData: `auth_date=1767225600&query_id=AAEtest&start_param=LF-2612-0001&user=%7B%22id%22%3A111222333%2C%22first_name%22%3A%22Tess%22%2C%22username%22%3A%22tess_teller%22%7D&hash=8ae9a5abec676c8d489f43de10e505d488793fe2b64a300d295c708f72bdae40`

It is valid at now = 1767225660. A changed `user` or a changed token makes it invalid.

### S7 Notifications and fixed texts (`internal/notify`)
**Sender.** `POST https://api.telegram.org/bot<token>/sendMessage` with JSON `{chat_id, text, reply_markup?}`:
- plain text, no `parse_mode`;
- 10 s timeout;
- errors are redacted so they never contain the token;
- `reply_markup` for tellers is `{"inline_keyboard":[[{"text":"Review","web_app":{"url":"https://<RURI_PUBLIC_HOST>/app/?case=<case_no>"}}]]}`.

**Fixed texts** (Go constants; tl/en are drafts pending a native speaker; `{…}` are placeholders; the name and note are flattened with `OneLine` and capped at 80/300 chars):
- `PrivacyNoticeV1.en`: "Ruri is a TEST PILOT of a rural bank's loan application assistant. Please do not send real documents. If you continue, the bank will store the photos you send, what is read from them, and this chat's case record, only to prepare your loan file. A bank teller makes every decision. You can withdraw your application at any time. Do you agree?"
- `PrivacyNoticeV1.tl`: "Si Ruri ay TEST PILOT ng loan application assistant ng isang rural bank. Huwag magpadala ng totoong dokumento. Kung magpapatuloy ka, itatago ng bangko ang mga larawang ipapadala mo, ang mga nabasa mula rito, at ang record ng kasong ito, para lamang ihanda ang iyong loan file. Isang teller ng bangko ang magpapasya. Maaari mong bawiin ang iyong aplikasyon anumang oras. Pumapayag ka ba?"
- Borrower `approved`: en "Good news: the bank approved your loan application {case_no}. The bank will contact you about the next steps. — Ruri (test pilot)"; tl "Magandang balita: inaprubahan ng bangko ang iyong loan application {case_no}. Kokontakin ka ng bangko tungkol sa susunod na hakbang. — Ruri (test pilot)".
- Borrower `declined`: en "Your loan application {case_no} was not approved this time. You can ask the bank for the reason. — Ruri (test pilot)"; tl "Hindi naaprubahan ang iyong loan application {case_no} sa ngayon. Maaari mong itanong sa bangko ang dahilan. — Ruri (test pilot)".
- Borrower `more_info`: en "The bank needs more for your loan application {case_no}:\n- {label}…\nNote from the bank: {note}\nSend the photos here and tell Ruri when you're done."; tl "Kailangan pa ng bangko para sa iyong loan application {case_no}:\n- {label_tl}…\nPaalala mula sa bangko: {note}\nIpadala ang mga larawan dito at sabihan si Ruri kapag tapos na."
- Teller `ready`: "New loan file ready: {case_no} · {applicant} · {product} · {present}/{total} present · {flags} flag(s)", with the Review button.

**Recording.** Every send writes `notifications {bot, chat_id, kind, body, status sent|failed|logged, error}` and a timeline `notified {bot, kind, status}` event.

### S8 Database (`internal/store/migrations/001_init.sql`, embedded, applied at startup in one transaction)
The runner creates `schema_migrations (version int PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())` itself (`IF NOT EXISTS`, under `pg_advisory_xact_lock(727401)`). `001_init.sql`:
```sql
CREATE TABLE core_customers (customer_id text PRIMARY KEY, full_name text NOT NULL, birth_date text NOT NULL,
  address text NOT NULL, member_since text NOT NULL);
CREATE TABLE core_loans (loan_id text PRIMARY KEY, customer_id text NOT NULL, product text NOT NULL,
  amount_php text NOT NULL, released text NOT NULL, due text NOT NULL, status text NOT NULL);
CREATE TABLE core_import (id bigserial PRIMARY KEY, as_of timestamptz NOT NULL, customers int NOT NULL, loans int NOT NULL);
CREATE TABLE consents (id bigserial PRIMARY KEY, tg_user_id bigint NOT NULL, version text NOT NULL,
  at timestamptz NOT NULL DEFAULT now(), UNIQUE (tg_user_id, version));
CREATE SEQUENCE case_no_seq;
CREATE TABLE cases (id bigserial PRIMARY KEY, case_no text UNIQUE NOT NULL, product text NOT NULL, applicant text NOT NULL,
  tg_user_id bigint NOT NULL, lang text NOT NULL CHECK (lang IN ('tl','en')),
  status text NOT NULL DEFAULT 'collecting'
    CHECK (status IN ('collecting','in_review','more_info','approved','declined','withdrawn')),
  manila_date date NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
  submitted_at timestamptz, decided_at timestamptz);
CREATE UNIQUE INDEX cases_one_open_per_user ON cases (tg_user_id) WHERE status IN ('collecting','in_review','more_info');
CREATE INDEX cases_manila_date ON cases (manila_date);
CREATE TABLE documents (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id), file_label text NOT NULL,
  raw jsonb NOT NULL, fields jsonb NOT NULL, source text NOT NULL, reader_model text NOT NULL DEFAULT '',
  prompt_sha256 text NOT NULL DEFAULT '', file_sha256 text NOT NULL, media_type text NOT NULL, size_bytes int NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE (case_id, file_label));
CREATE TABLE document_files (document_id bigint PRIMARY KEY REFERENCES documents(id), bytes bytea NOT NULL);
CREATE TABLE packets (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id), version int NOT NULL,
  markdown text NOT NULL, sha256 text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), UNIQUE (case_id, version));
CREATE TABLE decisions (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id),
  decision text NOT NULL CHECK (decision IN ('approve','decline','more_info')),
  teller_tg_id bigint NOT NULL, teller_name text NOT NULL, reason text NOT NULL DEFAULT '',
  requested_items jsonb NOT NULL DEFAULT '[]', packet_version int NOT NULL, packet_sha256 text NOT NULL,
  init_data_hash text NOT NULL, at timestamptz NOT NULL DEFAULT now());
CREATE TABLE timeline (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id),
  at timestamptz NOT NULL DEFAULT now(), step text NOT NULL, actor text NOT NULL, detail jsonb NOT NULL DEFAULT '{}');
CREATE TABLE audit (id bigserial PRIMARY KEY, at timestamptz NOT NULL DEFAULT now(),
  endpoint text NOT NULL CHECK (endpoint IN ('customer','teller','miniapp','system')),
  tool text NOT NULL, actor text NOT NULL, case_no text, args jsonb NOT NULL, ok boolean NOT NULL,
  error text NOT NULL DEFAULT '', result jsonb);
CREATE TABLE notifications (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id),
  bot text NOT NULL CHECK (bot IN ('customer','teller')), chat_id bigint NOT NULL, kind text NOT NULL, body text NOT NULL,
  status text NOT NULL CHECK (status IN ('sent','failed','logged')), error text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now());
```
- **Actors:** `tg:<id>`, `system` or `unverified`.
- **Timeline steps:**
  - `case_opened`
  - `document_added`
  - `submitted`
  - `decided {decision, packet_version, by}`
  - `withdrawn`
  - `notified`
- **Append-only:** `audit`, `timeline` and `decisions` never get an UPDATE or DELETE.

### S9 Store API (`internal/store`, P07; used unchanged by P09–P12, P16)
```go
var (ErrNotFound, ErrOpenCaseExists, ErrDailyCap, ErrDocCap, ErrWrongStatus, ErrStaleVersion, ErrNoNewDocument error)
const MaxDocsPerCase = 20
type Case struct{ ID int64; CaseNo, Product, Applicant, Lang, Status string; TgUserID int64; ManilaDate, CreatedAt time.Time; SubmittedAt, DecidedAt *time.Time }
type NewDocument struct{ Raw map[string]any; Fields rules.Doc; Source, ReaderModel, PromptSHA256, MediaType string; Bytes []byte }
type Document struct{ ID int64; FileLabel string; Raw map[string]any; Fields rules.Doc; Source, ReaderModel, PromptSHA256, FileSHA256, MediaType string; SizeBytes int; CreatedAt time.Time }
type Packet struct{ Version int; Markdown, SHA256 string; CreatedAt time.Time }
type NewDecision struct{ CaseNo, Decision, TellerName, Reason, InitDataHash string; TellerTgID int64; RequestedItems []string; PacketVersion int; AuditArgs json.RawMessage }
type Decision struct{ Decision, TellerName, Reason string; TellerTgID int64; RequestedItems []string; PacketVersion int; PacketSHA256 string; At time.Time }
type Event struct{ At time.Time; Step, Actor string; Detail json.RawMessage }
type Audit struct{ At time.Time; Endpoint, Tool, Actor, CaseNo string; Args, Result json.RawMessage; OK bool; Error string }
type Notification struct{ CaseID, ChatID int64; Bot, Kind, Body, Status, Error string }

func Open(ctx context.Context, url string) (*Store, error)          // pgxpool, retry ping 10×2s, migrate
func (s *Store) Close(); SetClock(now func() time.Time); Now() time.Time
func (s *Store) ImportCore(ctx, cs []rules.Customer, ls []rules.Loan) (time.Time, error)
func (s *Store) Core(ctx) ([]rules.Customer, []rules.Loan, time.Time, error)
func (s *Store) HasConsent(ctx, tg int64, version string) (bool, error)
func (s *Store) AddConsent(ctx, tg int64, version string) (time.Time, error)          // idempotent; returns first consent time
func (s *Store) CreateCase(ctx, tg int64, product, applicant, lang string, dailyCap int) (Case, error) // ErrDailyCap | ErrOpenCaseExists
func (s *Store) OpenCaseFor(ctx, tg int64) (Case, error)            // ErrNotFound
func (s *Store) LatestCaseFor(ctx, tg int64) (Case, error)          // any status, newest; ErrNotFound
func (s *Store) GetCase(ctx, caseNo string) (Case, error)
func (s *Store) ListCases(ctx, statuses []string, limit int) ([]Case, error)
func (s *Store) AddDocument(ctx, caseID int64, d NewDocument) (Document, error) // ErrWrongStatus | ErrDocCap; label doc-NN.ext
func (s *Store) Documents(ctx, caseID int64) ([]Document, error)    // id order, no bytes
func (s *Store) DocumentFile(ctx, caseID int64, label string) (mediaType string, b []byte, err error)
func (s *Store) Submit(ctx, caseID int64, markdown string) (int, error) // ErrWrongStatus | ErrNoNewDocument
func (s *Store) Withdraw(ctx, caseID int64, actor string) error     // ErrWrongStatus
func (s *Store) Decide(ctx, d NewDecision) (Case, error)            // ErrNotFound | ErrWrongStatus | ErrStaleVersion; audit row in the same tx
func (s *Store) LatestPacket(ctx, caseID int64) (*Packet, error)    // nil if none
func (s *Store) Decisions(ctx, caseID int64) ([]Decision, error)    // oldest first
func (s *Store) AddEvent(ctx, caseID int64, step, actor string, detail any) error
func (s *Store) Timeline(ctx, caseID int64) ([]Event, error)
func (s *Store) AddAudit(ctx, a Audit) error
func (s *Store) AuditForCase(ctx, caseNo string) ([]Audit, error)
func (s *Store) AddNotification(ctx, n Notification) error
// storetest.Open(t) *store.Store: fresh schema per test from TEST_DATABASE_URL, core seeded, dropped on cleanup; t.Skip if unset
```

### S10 Rules API (`internal/rules`, P05–P06; copied from Nov 30 S6, without SearchPolicy or mobile)
```go
type Doc struct { DocType string; Legible bool; LegibilityNote string; NameOnDocument, IssueDate, ExpiryDate, Address *string;
  FarmSizeHa, AmountPHP *float64; AlterationSigns []string }            // JSON keys = Python keys; nulls preserved
type NamedDoc struct { Name string; Doc Doc }                           // ordered: insertion order
func Clean(raw map[string]any) Doc                                       // port of app.clean (DocTypes = policy.DocTypes())
func Evaluate(p policy.Product, applicant string, docs []NamedDoc, today time.Time) (items []Item, unrecognised, extra []string)
func GapText(applicant string, items []Item, unrecognised []string, lang string) string
func CrossCheck(p policy.Product, docs []NamedDoc, today time.Time, lk *Lookup) []Flag
func LookupCustomer(applicant string, cs []Customer, ls []Loan) Lookup
func BuildLoanFile(p policy.Product, applicant string, items []Item, flags []Flag, docs []NamedDoc, unrec, extra []string, lk *Lookup, caseID, prepared string) string
func Compare(prevItems []Item, prevFlags []Flag, items []Item, flags []Flag) Recheck
func Assess(p policy.Product, applicant string, docs []NamedDoc, lk Lookup, today time.Time) Assessment
func ManilaToday(now time.Time) time.Time                               // civil date at 00:00 UTC; main imports _ "time/tzdata"
func OneLine(s string) string; func PHP(x float64) string; const Footer = "RuriBot prepares this file. It makes no decision and no recommendation; the loan officer decides."
```

### S11 Golden fixtures (P04)
`testdata/golden/<ID>.json` (21 files: B01–B20, B14-R):
```json
{"id":"B14","product":"agri","applicant":"Teresa Lopez","today":"2026-11-29","case_id":"GOLDEN",
 "raw":[["01_id.png",{…sidecar…}],…], "docs":[["01_id.png",{…clean()…}],…],
 "items":[…],"unrecognised":[…],"extra":[…],"lookup":{…},"flags":[…],"checks_run":["POL-AGRI-2.1",…],
 "loan_file_markdown":"…","messages":{"en":"…","tl":"…"},"recheck":null}
```
- `raw`/`docs` keep the sorted `*.png` order.
- B14-R's `recheck` is `caselog.compare({B14 record}, B14-R items, flags)`.
- Go compares structures as decoded JSON, and `loan_file_markdown` and `messages` **byte for byte**.
- Also written:
  - `testdata/golden/prompt.txt` = `app.PROMPT` exactly;
  - `testdata/golden/sidecars.json` = `{sha256 hex of each sample PNG: its sidecar}` for every borrower (identical bytes must map to identical sidecars);
  - `testdata/samples/B14/*.png` and `testdata/samples/B14-R/*.png` (byte copies).

### S12 Python parity traps (P05, P06; copied from Nov 30 S8)
1. Docs are an **ordered** list. Every iteration follows Python dict insertion order.
2. `norm_tokens`: NFKD (`golang.org/x/text/unicode/norm`), drop non-ASCII, lowercase, split on `[^a-z]+`, aliases `ma→maria, sto→santo, sta→santa`, then drop `jr sr ii iii iv`. `names_match`: every applicant token with len > 1 must be in the doc's tokens, and there must be at least one.
3. `barangay_key`: ASCII-lower → split on `,` → strip → first part containing `brgy` or `barangay`, else the first part → replace `.` with a space → remove `\b(brgy|barangay)\b` → collapse spaces.
4. `{v:g}` → `strconv.FormatFloat(v, 'g', 6, 64)` (same exponent rule and trailing-zero removal).
5. `php(x)` = `"PHP " +` thousands-separated, 2 decimals, sign-aware.
6. `one_line`: collapse runs of Python-whitespace to one space, then trim. Python `str` whitespace = `unicode.IsSpace(r) || 0x1c <= r <= 0x1f`.
7. `to_number`: bool → nil; number → float; string → remove `(?i)php|₱|,|hectares?|ha`, trim, `ParseFloat`. **Go rejects NaN, ±Inf and `_`** (a recorded divergence: Python accepts them, and the golden data has none).
8. Dates: accept `2006-01-02` and `20060102` only (Python 3.11+ `fromisoformat` accepts more forms; a recorded divergence, absent from the golden data).
9. `problems_for`: an illegible doc gives only `illegible(note)`. Then name, expiry (`exp < today`), and age (`issued < today − max_age_days`, or `issue_unreadable`).
10. `evaluate`: the first problem-free candidate is `present`; otherwise the first candidate's problems make it `problem`. `unrecognised` = types no item accepts. `extra` = accepted types not chosen.
11. `render_reason` (en): `illegible` appends ` (<note>)` when the note is non-empty. `gap_text` line: `- {verb}: {label}{why} [{clause}]`, with `label_tl` falling back to `label`.
12. `check_dates` uses `elif` (expiry-before-issue is checked only when the issue date isn't in the future). `check_farm` excludes 0 and nil and needs at least 2 sizes with `max/min > 1.10`. XC-BANK-ADDR adds `record`. The em dash `—` in XC-ALTER and the loan-file Problem lines is U+2014.
13. Loan file: header `# Loan file: {one_line(applicant)} (prepared {date}, case {case_id})`. Each section is preceded by a blank line. It ends `\n---\n<FOOTER>\n`. `INCOME_TYPES` comes from the product (`income_types`, default `[gcash_statement, buyer_receipt]`). Section 5 is present whenever a lookup is given.
14. `lookup` loans are rows of strings (CSV); `summary` counts use the order `paid_on_time, paid_late, open, written_off`.

### S13 Reader (`internal/reader`, P08)
```go
type Result struct{ Raw map[string]any; Model, PromptSHA256 string; InputTokens, OutputTokens int }
type Reader interface{ Read(ctx context.Context, data []byte, mediaType string) (Result, error) } // error = transport/HTTP failure only
const Prompt = "…"            // byte-identical to app.PROMPT (golden prompt.txt)
func Sniff(data []byte) string // port of app.sniff: application/pdf, image/png, image/jpeg, image/webp, image/gif, or ""
func NewOpenCode(baseURL, apiKey, model, auth string, hc *http.Client) Reader
func NewFixture(index map[string]map[string]any) Reader
func LoadFixtures(path string) (map[string]map[string]any, error)
```
- **Request (`NewOpenCode`):** `POST {baseURL}/v1/messages`, `anthropic-version: 2023-06-01`. The auth header is `x-api-key: <key>`, or `Authorization: Bearer <key>` when `auth == "bearer"`. Body: `{"model", "max_tokens":16000, "messages":[{"role":"user","content":[<block>, {"type":"text","text":Prompt}]}]}`. The block is `{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":…}}` for PDFs, otherwise `{"type":"image","source":{"type":"base64","media_type":<sniffed>,"data":…}}`.
- **Response:**
  - a non-2xx status or a network error → `error` (the API key is never in the message);
  - `stop_reason` `max_tokens` or `refusal` → `Raw = {"doc_type":"other","legible":false,"legibility_note":"reader stopped early (<reason>); check this document by hand"}`;
  - otherwise `parse_json` (first `{` to last `}`) over the concatenated text blocks. A parse failure → `Raw = {"doc_type":"other","legible":false,"legibility_note":"could not read file (ValueError)"}`.
- **Fixture:** an unknown sha → `{"doc_type":"other","legible":false,"legibility_note":"offline demo: no sidecar for this file"}`.

## Change list
| File | Action | Why | Req | Prompt |
|---|---|---|---|---|
| `CLAUDE.md` (root) | C | Profile: Project, Workflow (`Delivery: local`), Commands (D19), High-stakes paths, Hidden coupling | D19 | 01 |
| `ruribot-hermes/CLAUDE.md` | C | Folder guardrails | R7, R8, D18 | 01 |
| `mcp-server/go.mod`, `go.sum` | C, then M | Module `ruribot`, deps D20 | R1 | 01, 05, 07 |
| `mcp-server/cmd/ruribot/main.go` | C, then M | Listeners, env, DB, core ticker, wiring | R1–R8 | 01, 07, 09, 12 |
| `mcp-server/internal/mcpserver/server.go`, `server_test.go` | C, then M | Two endpoints, per-endpoint bearer, spike stubs, then the real tools | R1, R7 | 01, 09, 10, 11 |
| `mcp-server/Dockerfile` | C, then M | Static image, then smoke and golden files | R9 | 02, 16 |
| `ruribot-hermes/docker-compose.yml` | C, then M | 5 services, then proxy/networks, then smoke profile | R9 | 02, 15, 16 |
| `ruribot-hermes/Caddyfile` | C | HTTPS for `/app/*` only (D16) | R6 | 02 |
| `ruribot-hermes/.env.example`, `.gitignore` | C, then M | S2 keys; ignore secrets and runtime data | R9 | 02, 15 |
| `hermes/customer/config.example.yaml`, `hermes/teller/config.example.yaml` | C, then M | Two agents, hardening, approvals (D6, D12, D17) | R1, R7 | 03, 14 |
| `hermes/plugins/ruri_guard/{plugin.yaml,__init__.py}` | C, then M | Probe (G1), then the identity stamp, media allowlist, rate limit | R2, R7 | 03, 13 |
| `hermes/plugins/ruri_guard/test_ruri_guard.py` | C | Plugin tests, S5 vectors | R7 | 13 |
| `ruribot-hermes/SPIKE.md` | C | G1 checklist | R1 | 03 |
| `mcp-server/internal/policy/agri.yaml`, `internal/core/seed/*.csv` | C | Byte copies of the reference policy and bank export | R5 | 04 |
| `mcp-server/testdata/export_golden.py`, `testdata/golden/*`, `testdata/samples/**` | C | Python reference → fixtures, prompt, sidecars, sample PNGs (S11) | R3, R5 | 04 |
| `mcp-server/internal/policy/policy.go`, `internal/rules/{names,clean,evaluate,messages}.go`, `golden_test.go` | C | Rules port 1 | R3 | 05 |
| `mcp-server/internal/rules/{crosscheck,lookup,loanfile,recheck,assess}.go` | C; `golden_test.go` M | Rules port 2 | R3, R5 | 06 |
| `mcp-server/internal/store/**`, `internal/core/seed.go` | C | Case engine (S8, S9) | R2–R6, R8 | 07 |
| `mcp-server/internal/reader/{reader,reader_test}.go` | C | Server reads photos (D5, S13) | R3 | 08 |
| `mcp-server/internal/notify/{notify,templates,notify_test}.go` | C | Telegram sends and fixed texts (D10, D12, S7) | R2, R6 | 08 |
| `mcp-server/internal/callerid/{callerid,callerid_test}.go` | C | Stamp check (S5) | R7 | 09 |
| `mcp-server/internal/mcpserver/audit.go` | C | Tool registration: stamp, teller allowlist, audit that fails closed | R7, R8 | 09 |
| `mcp-server/internal/mcpserver/{customer_tools,media,customer_tools_test}.go` | C | Customer Ruri's tools (S3) | R2–R4, R7 | 10 |
| `mcp-server/internal/mcpserver/{teller_tools,teller_tools_test}.go`, `internal/caseview/{caseview,caseview_test}.go` | C | Teller Ruri's tools (S4); one case-detail builder shared with the Mini App | R5, R6 | 11 |
| `mcp-server/internal/miniapp/**` | C | Review and decision app (S6) | R6, R8 | 12 |
| `hermes/customer/SOUL.md`, `hermes/teller/SOUL.md`, `hermes/teller/skills/loan-review/SKILL.md`, `setup-cron.sh` | C | Agent identities, procedure, digest | R1–R6 | 14 |
| `ruribot-hermes/proxy/squid.conf`, `README.md` | C | Egress allowlist; setup, runbook, checks | R9 | 15 |
| `mcp-server/cmd/smoke/main.go` | C | End-to-end check over the real stack | R2–R8 | 16 |
| `docs/plans/_index.md` | M | Add this plan; mark Nov 30 `abandoned` (D1) | D1 | plan-feature (done) |
| `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md` | M | `status: abandoned` + Log line (D1) | D1 | plan-feature (done) |

Paths under `mcp-server/`, `hermes/` and `proxy/` are relative to `ruribot-hermes/`.

## Blast radius
**Risk: high.** Existing code isn't modified, so the breakage risk to it is low. The risk is in:
- a **public, LLM-driven bot** with tool access;
- a **compliance-relevant decision path**;
- personal data at rest (photos, transcripts);
- **undocumented Hermes plugin and media behaviour** (gated by G1);
- about 6 working days to 5 Jan.

| Affected | Kind | Via | Breaks? | Mitigation |
|---|---|---|---|---|
| `loan-file-agent/app/*` | Non-graph | P04 imports the modules and reads samples/CSVs | No: read-only; `lookup.BANK` is patched in-process only | The scorer stays in Commands; P04's Done-when includes `git status --porcelain loan-file-agent` empty |
| `loan-file-agent/app/reports/`, `.venv` | Non-graph | The scorer writes reports; uv rebuilds `.venv` | Untracked files only | The Commands line runs `git clean -fq reports/`; `.venv` is git-ignored |
| `ruri-bot/`, `docs/hermes-setup.md`, `docs/diagrams`, `docs/mockups` | — | none | No | D18: read-only. The README lists the deviations from hermes-setup (no SMS, two bots, Mini App decisions, server reader) |
| `docs/plans/2026-11-30-hermes-go-mcp` | Non-graph | Superseded (D1) | Status changes to `abandoned` | Done in this planning step, with a Log line pointing here |
| `docs/plans/2026-11-26-mvp-hardening` | Non-graph | Its D1 ("no MCP server") and Vercel target no longer apply | Left `audited` but stale | Open question |
| Memory `hermes-go-build-decision` | Non-graph | "Demo target 3 Dec", field-officer Telegram, SMS | Stale facts | Updated after this plan (user decisions 2026-12-22) |
| Root `CLAUDE.md` (new) | Non-graph | Loads in every session under the repo, including `loan-file-agent/` | Adds project facts only | Profile headings only; nothing that conflicts with `loan-file-agent/CLAUDE.md` |
| Tool names and JSON (S3, S4) | Non-graph | Go ↔ `SOUL.md` ×2, `SKILL.md`, `setup-cron.sh`, plugin tool regex, smoke | Drift breaks the agents silently | S3/S4 are the contract; P14 and P16 are written from them; root `## Hidden coupling` |
| Stamp format (S5) | Non-graph | Python plugin ↔ Go `callerid` | A mismatch rejects every call (fail closed) | Shared test vectors in both test suites |
| `initData` check (S6) | External | Telegram's algorithm | Every Mini App call → 401 | Precomputed vector; G2 opens the app for real |
| Hermes media path (D8) | External | Hermes cache layout ↔ `HERMES_MEDIA_PREFIX/ROOT` ↔ compose mount | Every upload → "file isn't available" | SPIKE item 2 fixes the values before P10/P15; fallback F2 |
| Env keys (S2) | Non-graph | `.env.example` ↔ compose ↔ `config.example.yaml` ×2 ↔ Go `Getenv` ↔ plugin `os.environ` | A missing key means fail closed at startup | S2 table; P15 cross-checks all of them |
| `TELLER_TELEGRAM_IDS` ↔ `TELEGRAM_ALLOWED_USERS` | Non-graph | One value, two consumers | A teller gets into one but not the other | Compose maps one variable to both |
| `RURI_PUBLIC_HOST` ↔ Caddy ↔ BotFather `/newapp` URL | External | Manual setup | Mini App doesn't load | README setup and pre-demo checks |
| `agri.yaml` ↔ `loan-file-agent/app/policy.yaml`; seed CSVs ↔ golden lookups; `prompt.txt` ↔ `reader.Prompt` | Non-graph | Copies | Drift breaks parity | Tests assert sha256 / byte equality |
| Hermes runtime data (`hermes/*/` sessions, cache) and Postgres photos | Non-graph | Personal data at rest | Privacy exposure | Synthetic only; the notice says don't send real documents; the bot stays unlisted; README: encrypted EBS and the after-demo deletion steps |
| `command_allowlist` / `/yolo` | Non-graph | "Always" answers, admin commands | Skipped prompts | Customer has no admins and minimal commands; `approvals.tools: ask` fires under yolo; README check `! grep mcp:ruribot` |

**Known risks in the touched area:**
- Tagalog texts are drafts (PLAN §8).
- Clause IDs are placeholders.
- The reader's accuracy on real phone photos is unmeasured. Parity covers the rules, not the reading.
- The alteration flag is a hint, not detection.
- OpenCode Zen keeps Anthropic requests 30 days (hermes-setup §2).
- Hermes session transcripts can't be turned off (§7).
- A public bot can receive real IDs despite the notice.
- Model spend is bounded only by the plugin rate limit, the daily case cap, the per-case document cap and the OpenCode console limit.
- Telegram's photo compression can cut legibility; borrowers may send the image as a file (≤ 5 MiB).
- PROBLEM.md §8 Q5 (cloud processing of borrower data) is still open, so the pilot must stay synthetic.

## Prompts
Local delivery: each prompt is its own unit and runs in order on `ruri-bot-proto`. Go prompts share `go.mod`, so each gets its own group. P13 (Python) touches no Go and can run any time after G1.

| # | Title | Model | Effort | Depends | Group | Files |
|---|---|---|---|---|---|---|
| 01 | Scaffold, profile, two MCP endpoints with spike stubs | sonnet | high | — | A | `CLAUDE.md`, `ruribot-hermes/CLAUDE.md`, `go.mod`, `cmd/ruribot/main.go`, `internal/mcpserver/{server,server_test}.go` |
| 02 | Container stack | sonnet | medium | 01 | B | `Dockerfile`, `docker-compose.yml`, `Caddyfile`, `.env.example`, `.gitignore` |
| 03 | Hermes spike kit: two agent configs, probe plugin, SPIKE.md | sonnet | high | 02 | C | `hermes/{customer,teller}/config.example.yaml`, `hermes/plugins/ruri_guard/{plugin.yaml,__init__.py}`, `SPIKE.md` |
| 04 | Golden fixtures, prompt, sidecars, seed | sonnet | medium | 01 | D | `internal/policy/agri.yaml`, `internal/core/seed/*.csv`, `testdata/**` |
| 05 | Rules port 1 | sonnet | high | 04 | E | `internal/policy/policy.go`, `internal/rules/{names,clean,evaluate,messages,golden_test}.go` |
| 06 | Rules port 2 | opus | high | 05 | F | `internal/rules/{crosscheck,lookup,loanfile,recheck,assess}.go`, `golden_test.go` |
| 07 | Case engine (Postgres) and core import | opus | high | 06 | G | `internal/store/**`, `internal/core/seed.go`, `cmd/ruribot/main.go` |
| 08 | Reader and notifier | sonnet | high | 06 | H | `internal/reader/*`, `internal/notify/*` |
| 09 | Caller stamp, audit wrapper, server wiring | opus | high | 07, 08, G1 | I | `internal/callerid/*`, `internal/mcpserver/{audit,server,server_test}.go`, `cmd/ruribot/main.go` |
| 10 | Customer Ruri's tools | opus | high | 09 | J | `internal/mcpserver/{customer_tools,media,customer_tools_test,server}.go` |
| 11 | Teller Ruri's tools | sonnet | high | 10 | K | `internal/caseview/{caseview,caseview_test}.go`, `internal/mcpserver/{teller_tools,teller_tools_test,server}.go` |
| 12 | Teller Mini App: review and decision | opus | high | 11 | L | `internal/miniapp/**`, `cmd/ruribot/main.go` |
| 13 | `ruri_guard` plugin (final) | opus | high | 03, G1 | M | `hermes/plugins/ruri_guard/{plugin.yaml,__init__.py,test_ruri_guard.py}` |
| 14 | Hermes agents: SOULs, teller skill, configs, digest | sonnet | medium | 10, 11, 12, 13 | N | `hermes/customer/{SOUL.md,config.example.yaml}`, `hermes/teller/{SOUL.md,config.example.yaml,skills/loan-review/SKILL.md}`, `setup-cron.sh` |
| 15 | Stack finish: proxy, networks, README | sonnet | medium | 14 | O | `proxy/squid.conf`, `docker-compose.yml`, `.env.example`, `README.md` |
| 16 | End-to-end smoke | sonnet | medium | 15 | P | `cmd/smoke/main.go`, `Dockerfile`, `docker-compose.yml`, `README.md` |

Paths under `internal/`, `cmd/` and `testdata/` are relative to `ruribot-hermes/mcp-server/`; the others are relative to `ruribot-hermes/`.

- **06 opus:** byte-exact parity of the compliance-critical cited loan file and cross-check messages, including Python formatting semantics (S12).
- **07 opus:** the migration and the transactional guarantees the decision path relies on: one open case per account, the daily cap race, the decision status/version check with the audit row in the same transaction.
- **09 opus:** the identity boundary. Stamp verification and the teller allowlist decide what a public, injectable agent can reach; audit fails closed.
- **10 opus:** the public-facing tool surface. It enforces scope to the caller's case, the D9 projection (no bank data leaks), path-traversal-safe file reads, caps and lifecycle rules.
- **12 opus:** the loan decision path. Telegram `initData` auth, teller authorisation, stale-version and status guards, an audit row that can't be skipped, and an untrusted-text UI.
- **13 opus:** the security plugin inside Hermes. Its identity mapping, media allowlist and fail-closed behaviour are what D7 rests on, and it runs in-process with no sandbox.

**Gates (people, not prompts):**
- **G1, after 03 (run while 04–08 build).** The user runs `ruribot-hermes/SPIKE.md` and records the results.
  - **NO-GO 1:** the plugin can't learn the sender per session, or can't merge `_caller` into a `ruribot` call. Stop before 09 and re-plan with F1.
  - **NO-GO 2:** the agent doesn't get a readable photo path. Stop before 10 and re-plan with F2.
  - The other items adjust values that P09–P15 read from SPIKE.md.
- **G2, after 16.** A live rehearsal on two phones (one borrower account, one teller account) using the README runbook. It covers consent → application → B14 photos → B14-R photos → submit → teller notification → Mini App "ask for more" → photo → resubmit → approve → the borrower's notice.
- **Cut rule:** D4.

## End-to-end verification
```bash
# ## Commands (D19), run from the repo root
cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)"
cd ruribot-hermes/mcp-server && go vet ./...
docker run -d --rm --name ruribot-pg-test -e POSTGRES_PASSWORD=test -p 55432:5432 postgres:17-alpine 2>/dev/null || true
cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...
test ! -f ruribot-hermes/hermes/plugins/ruri_guard/test_ruri_guard.py || python3 -I -m unittest discover -s ruribot-hermes/hermes/plugins/ruri_guard -p 'test_*.py'
test ! -f ruribot-hermes/docker-compose.yml || docker compose -f ruribot-hermes/docker-compose.yml config -q
test ! -d loan-file-agent/app/.venv || (cd loan-file-agent/app && .venv/bin/python score.py; rc=$?; git clean -fq reports/; exit $rc)   # RESULT: PASS (20/20)

# R3/R5 rules parity: every fixture passes, byte-exact loan files and messages
cd ruribot-hermes/mcp-server && go test ./internal/rules/ -run Golden -v | grep -c -- '--- PASS: TestGolden/'   # 21
# R7: no agent tool decides, the MCP server never imports the Mini App, the teller endpoint is read-only (server_test)
! grep -rnE 'Name: *"[a-z_]*(approv|declin|decid|decision)[a-z_]*"' ruribot-hermes/mcp-server/internal/mcpserver
! grep -rn '"ruribot/internal/miniapp"' ruribot-hermes/mcp-server/internal/mcpserver
# R7: the S5 vectors agree in Go and Python
cd ruribot-hermes/mcp-server && go test ./internal/callerid/ -run Vector -v
python3 -I -m unittest discover -s ruribot-hermes/hermes/plugins/ruri_guard -p 'test_*.py' -k vector
# R2–R8 on the real stack (after 16), with READER_MODE=fixture and NOTIFY_ENABLED=false
cd ruribot-hermes && docker compose up -d --build && docker compose --profile smoke run --rm smoke   # SMOKE: PASS
# R1/R7 pre-demo Hermes checks
cd ruribot-hermes && ! grep -n 'mcp:ruribot' hermes/customer/config.yaml hermes/teller/config.yaml && grep -c 'mode: manual' hermes/customer/config.yaml hermes/teller/config.yaml
# R1/R6/R9: G1 recorded in SPIKE.md; G2 rehearsal (manual, README runbook)
```

## Rollback
Everything is new files under `ruribot-hermes/`, a new root `CLAUDE.md`, and this plan folder. Revert with `git rm -r ruribot-hermes CLAUDE.md`, or revert the build changes.

On the box:
- `docker compose down -v` removes Postgres (cases, photos) and Caddy's certificates.
- Delete `hermes/customer/` and `hermes/teller/` runtime data (sessions, cache) and the copied `config.yaml` and `.env`.
- Revoke both bot tokens in BotFather and rotate the OpenCode key.

To restore the Nov 30 plan, set its status back to `draft` in `_index.md` and its frontmatter.

## Open questions
- Mark `2026-11-26-mvp-hardening` as `abandoned` too? Its D1 and Vercel target were superseded on Nov 30 and again here.
- Does the pilot bank require maker-checker (two people) for approvals, or a reason code list for declines? Both are non-goals here; ask before any real pilot.
- Who checks the Tagalog drafts (privacy notice, decision notices) before G2?
- After G1, pin `HERMES_TAG` to the version the spike ran on.

## Log
- 2026-12-22: planned (CTO). User decisions: D2 (Mini App), D3 (open with caps), D4 (Jan 5), D1 (supersede Nov 30), D5 (server reads photos).
