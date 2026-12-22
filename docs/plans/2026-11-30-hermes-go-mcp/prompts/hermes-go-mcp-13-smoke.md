---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 13
unit:
status: todo
model: sonnet
effort: medium
depends_on: [11]
parallel_group: K
files:
  create:
    - ruribot-hermes/mcp-server/cmd/smoke/main.go
  modify:
    - ruribot-hermes/mcp-server/Dockerfile
    - ruribot-hermes/README.md
  delete: []
---
# 13 · End-to-end smoke over the real stack

## Task
Write a `smoke` binary that runs inside the `mcp-server` container. It drives the demo flow over **real HTTP with real auth**: both MCP endpoints, plus the teller API for the one staff step. It exits non-zero on any deviation, which proves R2–R5 and R7 on the deployed stack before the live rehearsal (G2). Ship it in the image, and document how to run it and how to reset the database afterwards.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. **S3 is the contract.** Also read D4 (never a real number) and D12.
- Inside the container, the env already holds `MCP_TOKEN`, `TELLER_USER`, `TELLER_PASSWORD` and `SMS_SEND_ENABLED`. The MCP server listens on `:9000` and the teller on `:8080`, both reachable as `localhost`.
- The image is distroless (no shell): run with `docker compose exec mcp-server /smoke`.
- Fixtures: the golden files `testdata/golden/{B14,B14-R}.json` (and `M01.json` if prompt 12 shipped), each with `raw` = `[[file, sidecar], …]`. Copy `testdata/golden/` into the image at `/golden/`; the smoke reads `GOLDEN_DIR` (default `/golden`).
- MCP client: `github.com/modelcontextprotocol/go-sdk/mcp` with `StreamableClientTransport` and an `http.Client` that adds `Authorization: Bearer $MCP_TOKEN`. Use the same pattern as `internal/mcpserver/server_test.go`.

### `cmd/smoke/main.go`
Each step prints `PASS <step>` or `FAIL <step>: <why>`. Stop at the first failure (`os.Exit(1)`). At the end, print the case numbers created and `SMOKE: PASS`.
- **Safety:** if `SMS_SEND_ENABLED == "true"` and `SMOKE_MOBILE` is unset, refuse to run, because a real SMS would go out. The mobile used is `SMOKE_MOBILE`, else `+639000000000`.
- **Steps:**
  1. **Tool lists.** `tools/list` on `/mcp/case` equals the ten S3 names with the S3 `readOnlyHint`s. `/mcp/outbound` is exactly `queue_borrower_sms`, not read-only. A call without the token gets 401.
  2. `open_case("Teresa Lopez", "agri")` → a `case_no` matching `^LF-\d{4}-\d{4,}$`.
  3. `attach_document` for every B14 `raw` entry (`file_label` = file name).
  4. `check_completeness` → identity `problem`, farmer_registration `missing`, `unrecognised == ["07_unrelated_photo.png"]`, `complete == false`.
  5. `queue_borrower_sms(gap_list, tl)` → `IsError` mentioning "teller screen".
  6. Teller: `POST /teller/api/cases/<case_no>/mobile` with basic auth, `Sec-Fetch-Site: same-origin` and `{"mobile": SMOKE_MOBILE}` → 204.
  7. `queue_borrower_sms` → status `queued` (or `sent` if sending is enabled), and `to` is masked. A second call → `IsError` "one SMS per case per day".
  8. Attach B14-R `01_id.png` and `03_rsbsa.png` (labels `r_01_id.png`, `r_03_rsbsa.png`) → `changed.resolved == ["identity","farmer_registration"]`. Then `check_completeness.complete == true`.
  9. `draft_loan_packet` → version 1. Every line starting with `- ` contains `[src: `, `[rule: ` or `[record: `. The last non-empty line is the footer (`rules.Footer`).
  10. Teller `GET /teller/api/cases/<case_no>`:
      - the audit has at least one row per case-scoped MCP call made above;
      - every outbound audit row has the approval note;
      - `sms[0].status` is as in step 7;
      - the response body has no unmasked `\+639\d{9}`.
  11. If `open_case("Rosalinda Dela Cruz", "micro")` succeeds (micro shipped): attach M01 `raw`, then `check_completeness` → flags include `XC-BANK-ADDR` and barangay_clearance is `missing`. If the product is unknown, print `SKIP micro`.
- **Implementation:** HTTP timeouts of 15 s. No dependencies beyond go-sdk and the stdlib. Reuse `rules.Footer` and `sms` masking helpers where that's simpler than re-deriving them.

### `Dockerfile` (modify)
- Also build `/out/smoke` from `./cmd/smoke`.
- Copy `/smoke` and `testdata/golden/` (→ `/golden/`) into the runtime image.
- Keep `ENTRYPOINT ["/ruribot"]`.

### `README.md` (modify)
Add a section "Smoke test and reset":
- `docker compose up -d --build && docker compose exec mcp-server /smoke`.
- It creates real cases. Before the rehearsal, reset the DB with `docker compose down && docker volume rm ruribot_pgdata && docker compose up -d`. The core re-imports at startup; Hermes data is untouched.
- Never run it with `SMS_SEND_ENABLED=true` unless `SMOKE_MOBILE` is the team's own phone.

## Do not
- Touch files outside the `files` list. Don't change server behaviour to make the smoke pass. If a step fails, report the server bug.
- Use any phone number other than `SMOKE_MOBILE` or the `+639000000000` default.
- Create or switch branches, commit, or push.

## Done when
```bash
cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)" && go vet ./... && go build ./cmd/smoke
cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...
docker compose -f ruribot-hermes/docker-compose.yml config -q
```
- With the stack up (`.env` filled with test values: random `MCP_TOKEN`, `TELLER_USER`/`TELLER_PASSWORD`, `SMS_SEND_ENABLED=false`), `cd ruribot-hermes && docker compose up -d --build && docker compose exec mcp-server /smoke` prints `SMOKE: PASS`. Hermes needn't be configured for this. If its container fails without a bot token, `docker compose up -d --build postgres proxy mcp-server` is enough.
