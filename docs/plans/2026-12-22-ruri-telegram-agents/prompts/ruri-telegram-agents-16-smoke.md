---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "16"
unit:
status: todo
model: sonnet
effort: medium
depends_on: ["15"]
parallel_group: P
files:
  create:
    - ruribot-hermes/mcp-server/cmd/smoke/main.go
  modify:
    - ruribot-hermes/mcp-server/Dockerfile
    - ruribot-hermes/docker-compose.yml
    - ruribot-hermes/README.md
  delete: []
---
# 16 · End-to-end smoke

## Task
Write a `smoke` binary that drives the whole borrower → teller → decision flow against the **running compose stack**, with real HTTP, real bearer tokens, real signed stamps and real signed `initData`. It exits non-zero on any deviation. It proves R2–R8 on the deployed wiring (env, mounts, listeners) before the live rehearsal (G2). Ship it in the image, give it a compose `smoke` profile, and document it.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. **S3, S4, S5 and S6 are the contract.** Also read D3, D9, D13 and D14.
- Reusable code:
  - `internal/callerid.Sign` for stamps;
  - `internal/miniapp.Build` for `initData`;
  - the SDK client pattern in `internal/mcpserver/*_test.go` (`StreamableClientTransport` plus an `http.Client` that adds the bearer header).
- The smoke runs as a one-off container from the same image, on the compose network:
  - MCP at `http://mcp-server:9000`, the Mini App at `http://mcp-server:8080` (not through Caddy);
  - it writes sample photos into the **same host directory** that mcp-server mounts read-only, so its `file_ref`s resolve.
- **The server must run with `READER_MODE=fixture` and `NOTIFY_ENABLED=false`** for the smoke: the fixture sidecars give deterministic readings, and no real Telegram messages go out.
- Env for the smoke service: `MCP_CUSTOMER_TOKEN`, `MCP_TELLER_TOKEN`, `RURI_STAMP_KEY_CUSTOMER`, `RURI_STAMP_KEY_TELLER`, `TELLER_BOT_TOKEN`, `TELLER_TELEGRAM_IDS`, `HERMES_MEDIA_PREFIX`, and `SMOKE_MEDIA_DIR` (where the smoke writes, = the host media dir mounted read-write). Samples sit at `/samples/B14` and `/samples/B14-R` in the image.

### `cmd/smoke/main.go`
Each step prints `PASS <step>` or `FAIL <step>: <why>`. Stop at the first failure with `os.Exit(1)`. At the end print the case numbers and `SMOKE: PASS`.
- **Preflight.** Use borrower tgs `9000000000 + <unix seconds mod 1e6>` and that number + 1, so reruns don't collide. Write the PNGs to `SMOKE_MEDIA_DIR/smoke-<ts>/`, with refs `HERMES_MEDIA_PREFIX + "/smoke-<ts>/<name>"`.
- **Steps:**
  1. **Tool lists.**
     - customer = the six S3 names with the S3 read-only hints; teller = `list_cases` and `get_case`, both read-only;
     - no token → 401; the customer token on `/mcp/teller` → 401.
  2. **Forged stamp.** A wrong sig on `get_my_status` → `IsError` "caller could not be verified".
  3. **Consent.** Borrower A: `get_my_status` → `consent.given == false` with the notice → `start_application` refused → `give_consent("v1")`.
  4. **Start.** `start_application("Teresa Lopez","agri","tl")` → `case_no` matching `^LF-\d{4}-\d{4,}$`. A second start → refused, and the text contains that `case_no`.
  5. **Documents.**
     - `submit_document` for each B14 PNG in sorted order.
     - The final counts: identity `problem`, farmer_registration `missing`, `unrecognised == ["doc-06.png"]`, `complete == false`.
     - No customer response contains the keys `flags`, `lookup`, `alteration_signs`, `record` or `customer_id`.
  6. **Incomplete submit.** `submit_for_review` → refused, starting "the file is not complete yet".
  7. **Isolation.** Borrower B (after consent): `get_my_status.case == null`; `submit_document` with one of A's refs → refused (the media allowlist is enforced by the plugin; here the server must at least refuse, since B has no case).
  8. **Complete.**
     - B14-R `01_id.png` and `03_rsbsa.png` → `changed.resolved == ["identity","farmer_registration"]`, `complete == true`.
     - `submit_for_review` → `in_review`, version 1.
  9. **Teller tools.**
     - `list_cases` includes the case as `in_review`.
     - `get_case`:
       - `assessment.flags` present;
       - `review_link` ends with `?startapp=<case_no>`;
       - `packet.version == 1`;
       - every packet line that starts with `- ` contains `[src: `, `[rule: ` or `[record: `.
  10. **Mini App, view.**
      - `GET /app/api/cases/<case_no>` with `initData` from `miniapp.Build` (user = the first ID in `TELLER_TELEGRAM_IDS`, `auth_date` = now) → 200.
      - A user not in the list → 403. No header → 401.
      - The `documents[0].url` file → 200 with an `image/png` content type.
  11. **Mini App, ask for more.**
      - POST `more_info` with `{items:["identity"], reason:"Smoke: clearer ID please", packet_version:1}` → `more_info`.
      - Borrower A `get_my_status` → `request.items[0].id == "identity"`, and the note matches.
      - `submit_for_review` → refused (no new document).
  12. **Resubmit and approve.**
      - Submit B14-R `01_id.png` again (a new file name in the smoke dir) → `submit_for_review` → version 2.
      - POST approve with `packet_version:1` → 409; with 2 → 200 `approved`.
      - Borrower A `get_my_status.decision.decision == "approve"` and `can_start == true`.
  13. **Withdraw.** Borrower B: `start_application` → `withdraw_application(confirm:true)` → `withdrawn`.
  14. **Audit and notices** (via teller `get_case`):
      - the timeline has `case_opened`, `document_added` (×9), `submitted` (×2), `decided` (×2) and `notified` entries;
      - `decisions` has 2 rows with the teller's display name.
- **Implementation:** HTTP timeouts of 20 s. No dependencies beyond go-sdk and the stdlib. Clean up the `smoke-<ts>` dir at the end, even on failure.

### `Dockerfile` (modify)
- Also build `/out/smoke` from `./cmd/smoke`.
- In the runtime image: copy `/smoke`, `testdata/golden/` → `/golden/` (for `READER_FIXTURES=/golden/sidecars.json`), and `testdata/samples/` → `/samples/`.
- Keep `ENTRYPOINT ["/ruribot"]`.

### `docker-compose.yml` (modify)
Add a `smoke` service under `profiles: ["smoke"]`:
- the same build as mcp-server, `entrypoint: ["/smoke"]`;
- the internal network;
- `depends_on: [mcp-server]`;
- environment: the keys listed in Context, plus `SMOKE_MEDIA_DIR: /smoke-media`;
- volume `./hermes/customer/<same subdir as mcp-server's media mount>:/smoke-media` (read-write);
- **no ports**;
- `user` the same as mcp-server's.

### `README.md` (modify)
Add a section "Smoke test and reset":
1. `READER_MODE=fixture NOTIFY_ENABLED=false docker compose up -d --build mcp-server`
2. `docker compose --profile smoke run --rm smoke`
3. Restore the live settings and reset the DB before the rehearsal: `docker compose down && docker volume rm ruribot_pgdata && docker compose up -d`.

Note that the smoke creates cases and that the core re-imports at startup. Never run it with `NOTIFY_ENABLED=true`.

## Do not
- Touch files outside the `files` list. Don't change server behaviour to make the smoke pass. If a step fails, report the server bug.
- Send real Telegram messages, or use real Telegram IDs other than those in `TELLER_TELEGRAM_IDS`.
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)" && go vet ./... && go build ./cmd/smoke)
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...)
docker compose -f ruribot-hermes/docker-compose.yml config -q
docker compose -f ruribot-hermes/docker-compose.yml --profile smoke config --format json | python3 -I -c "import json,sys; s=json.load(sys.stdin)['services']['smoke']; assert not s.get('ports'); print('ok')"
```
- With `.env` holding test values (random tokens and keys, a fake `TELLER_BOT_TOKEN`, `TELLER_TELEGRAM_IDS=111222333`), `cd ruribot-hermes && READER_MODE=fixture NOTIFY_ENABLED=false docker compose up -d --build postgres mcp-server && docker compose --profile smoke run --rm smoke` prints `SMOKE: PASS`. The Hermes and Caddy containers aren't needed for this.
