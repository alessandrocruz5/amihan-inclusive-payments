---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "10"
unit:
status: todo
model: opus
effort: high
depends_on: ["09"]
parallel_group: J
files:
  create:
    - ruribot-hermes/mcp-server/internal/mcpserver/media.go
    - ruribot-hermes/mcp-server/internal/mcpserver/customer_tools.go
    - ruribot-hermes/mcp-server/internal/mcpserver/customer_tools_test.go
  modify:
    - ruribot-hermes/mcp-server/internal/mcpserver/server.go
  delete: []
---
# 10 · Customer Ruri's tools

## Task
Implement the six Customer Ruri tools from plan S3 on `/mcp/customer`, each registered through prompt 09's `addTool` wrapper. They cover consent, starting an application, submitting document photos (read by our server), status, submitting for review (which notifies the tellers) and withdrawing. Every tool is **scoped to the verified caller's own case**, and every output is **projected per D9**.

**Gate:** run this only after G1 is GO on `ruribot-hermes/SPIKE.md` item 2 (photo path). If it's NO-GO or blank, stop: fallback F2 replaces `submit_document`'s file handoff.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Existing:
  - `internal/mcpserver/audit.go` (P09): `addTool`, `base`, `fileRef()`, `refuse`, `noteCase`, `deps.today()`; endpoint `customer`.
  - `internal/store` (S9), `internal/rules` (S10), `internal/policy`, `internal/reader` (`Sniff`, `Reader`, `NewFixture`, `LoadFixtures`), `internal/notify` (`Sender`, `TellerReady`, `PrivacyNotice`), `internal/callerid.Sign` (for tests), `internal/core.Seed`.
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. **S3 is the contract**: names, `readOnlyHint`, inputs, outputs and the exact refusal texts. Also read **D3, D5, D8, D9, D10, D12, D13, D14** and **S7** (teller `ready` text, the button URL, notification recording).
- SPIKE.md item 2 gives the real `HERMES_MEDIA_PREFIX` and `ROOT`. They arrive through `Config.MediaPrefix`/`MediaRoot`; don't hard-code them.
- Python reference for the `read_one` behaviour you mirror: `loan-file-agent/app/app.py:192-212`.

### `media.go`
- `func resolveMedia(prefix, root, ref string) (string, error)`:
  - `ref` must start with `prefix + "/"`.
  - `rel := filepath.Clean(strings.TrimPrefix(ref, prefix+"/"))`. Reject it if it's absolute, `.`, or contains a `..` element.
  - `p := filepath.Join(root, rel)`. Resolve both `p` and `root` with `filepath.EvalSymlinks`. The resolved `p` must be under the resolved root plus the separator, and must be a regular file.
  - Every failure returns one sentinel, `errMediaUnavailable`.
- `func readMedia(path string) ([]byte, string, error)`:
  - more than 5 MiB (`5 << 20`) → `errMediaTooLarge`;
  - `reader.Sniff` returns `""` → `errMediaUnsupported`.

### `customer_tools.go`
Register the six tools from S3 in `registerCustomer`, with these `readOnlyHint`s: `get_my_status` true; the others false. Descriptions are plain instructions to the agent. For example, `submit_document`: "Call once for each photo the borrower sent in this chat. Pass the local path of that photo exactly as you received it. The bank's reader reads it; you never pass document fields."

**Shared helpers:**
- `projectItems(items []rules.Item) []customerItem`, with `{id, label, label_tl, status, file, reason}` only.
- `required(p policy.Product)`.
- `customerAssess(p, applicant, docs, today)`: calls `rules.Assess` with `rules.Lookup{Status: "not_found"}`, so the customer path never touches core records. Customer outputs never include flags anyway.
- `namedDocs(docs []store.Document) []rules.NamedDoc` (label, fields).

**Behaviour per tool** (refusal texts exactly as in S3):
- **`get_my_status`:**
  - consent: `HasConsent(tg, "v1")`; when not given, include `notice{en,tl}` from `notify.PrivacyNotice("v1")`.
  - case: `OpenCaseFor`, else `LatestCaseFor`, else null.
  - `request` only when the status is `more_info`: from the latest decision, labels from the policy, `note` = the reason.
  - `decision` only when the status is `approved`/`declined`: `{decision, at}`.
  - `can_start` = consent given and no open case; `why_not` explains otherwise.
  - Call `noteCase` when there's a case.
- **`give_consent`:** the enum is `v1` → `AddConsent`.
- **`start_application`:**
  - consent required;
  - `applicant_name` = `rules.OneLine(strings.TrimSpace(x))`, 1–120 runes;
  - `product` must be in `policy.Names()`; `lang` is `tl` (the default) or `en`;
  - `CreateCase(tg, product, applicant, lang, cfg.MaxNewCasesPerDay)`. On `ErrOpenCaseExists`, look up the open case and refuse with its `case_no`. `ErrDailyCap` → the daily-cap text.
  - Return `required` and the `gap_text` of an empty-docs assessment.
- **`submit_document`:**
  1. `OpenCaseFor(tg)`; the status must be `collecting` or `more_info`.
  2. `resolveMedia(cfg.MediaPrefix, cfg.MediaRoot, in.FileRef)`, then `readMedia`. Map the errors to the S3 texts.
  3. `before := customerAssess(…)`.
  4. `res, err := cfg.Reader.Read(ctx, b, media)`. An error → the "couldn't read the photo right now" refusal, with nothing stored.
  5. `fields := rules.Clean(res.Raw)`.
  6. `AddDocument(NewDocument{Raw: res.Raw, Fields: fields, Source: "server-reader", ReaderModel: res.Model, PromptSHA256: res.PromptSHA256, MediaType: media, Bytes: b})`. Map `ErrDocCap`/`ErrWrongStatus`.
  7. `after := customerAssess(…)`; `changed := rules.Compare(before.Items, before.Flags, after.Items, after.Flags)`, and output only `resolved`/`still_open`/`new_gaps`.
  8. `counts_for` = the ids of the items whose `File == label`.
  9. `read` = the six named fields from `fields`. Never `alteration_signs`.
- **`submit_for_review`:**
  1. `OpenCaseFor`; the status must be `collecting` or `more_info`.
  2. Build the full assessment **with the real lookup**: `store.Core` + `rules.LookupCustomer(applicant, …)`.
  3. If not complete, refuse with "the file is not complete yet: " + `rules.GapText(applicant, items, unrec, "en")` flattened with `rules.OneLine`.
  4. `md := rules.BuildLoanFile(p, applicant, items, flags, docs, unrec, extra, &lk, case_no, today.Format("2006-01-02"))`, then `Submit(caseID, md)`. `ErrNoNewDocument` → the S3 text.
  5. Then, for each id in `cfg.TellerIDs` (sorted):
     - `cfg.Notify.Send(ctx, "teller", id, notify.TellerReady(case_no, applicant, product, present, total, len(flags)), "https://"+cfg.PublicHost+"/app/?case="+case_no)`;
     - `AddNotification` with the status and error text;
     - timeline `notified {bot:"teller", kind:"ready", status}` with actor `system`.
     A notification failure never fails the tool.
  6. Return `{case_no, status:"in_review", packet_version}`.
- **`withdraw_application`:** `confirm` must be true, otherwise refuse "set confirm to true only after the borrower clearly asks to withdraw". Then `OpenCaseFor` → `Withdraw(caseID, "tg:<id>")`.

### `customer_tools_test.go`
Setup:
- `storetest.Open(t)`, with the clock at **2026-11-29 10:00 Manila** (matches the golden pin).
- `reader.NewFixture(LoadFixtures("../../testdata/golden/sidecars.json"))`.
- A recording fake `notify.Sender`.
- `TellerIDs {111222333, 444555666}`.
- A temp media root with copies of `../../testdata/samples/B14/*.png` and `B14-R/*.png`. The prefix is `/opt/data/cache` and each `file_ref` = prefix + `/<subdir>/<name>`.
- Stamps signed with `callerid.Sign` (the `tool` and `ref` must match each call). Calls go over `httptest` with the customer bearer token.

Scenarios:
1. Tool list = the six S3 names with the S3 read-only hints.
2. **Consent.**
   - `start_application` before consent → the S3 refusal.
   - `get_my_status` shows `consent.given=false` with the notice in en/tl.
   - `give_consent("v1")` twice → same `at`.
3. **B14 flow.**
   - Borrower tg `900000001`: `start_application("Teresa Lopez","agri","tl")` → `LF-2611-NNNN`.
   - Submit each B14 PNG in sorted order. The labels come out as `doc-01.png`…`doc-06.png`.
   - Final `get_my_status`:
     - each item's status equals the status of the same id in `golden/B14.json` `items`;
     - `unrecognised == ["doc-06.png"]`;
     - `complete == false`.
   - **No raw response JSON from any customer tool contains** the keys `"flags"`, `"lookup"`, `"alteration_signs"`, `"record"`, `"customer_id"`, `"tg"` or `"extra"`.
4. `submit_for_review` while incomplete → the refusal starts "the file is not complete yet:".
5. **B14-R.**
   - Submit B14-R `01_id.png` and `03_rsbsa.png` → `changed.resolved == ["identity","farmer_registration"]`, then `complete == true`.
   - `submit_for_review` → `in_review`, version 1.
   - The stored packet contains `(prepared 2026-11-29, case LF-2611-`, and every `- ` line has a citation.
   - The recording sender got exactly 2 `teller` sends, whose URLs end in `?case=<case_no>`.
   - 2 `notifications` rows exist.
6. **Isolation.** Borrower tg `900000002` (after consent):
   - `get_my_status.case == null`;
   - `submit_document` → "you have no application that is collecting documents";
   - borrower 1's case is untouched.
7. **Media safety.** Each of these → "that file isn't available; please send the photo again", with no document rows added:
   - a ref with `..`;
   - a ref without the prefix;
   - a symlink in the media root pointing at `/etc/hosts`;
   - a file that doesn't exist.

   Also: a text file → "unsupported file type…"; a 6 MiB file with a PNG header → "…larger than 5 MB…".
8. **Reader down.** A fake `Reader` returning an error → the "couldn't read the photo right now" refusal and no document row.
9. **Caps.**
   - With `MaxNewCasesPerDay = 1` on a fresh store, the second borrower → the daily-cap refusal.
   - A second `start_application` by borrower 1 → "you already have an open application LF-…".
   - After 20 documents (insert 19 with `store.AddDocument` directly), `submit_document` → the 20-documents refusal.
10. **Withdraw.** `confirm=false` → refused. `confirm=true` → `withdrawn`; then `get_my_status.can_start == true`.
11. **Stamp binding.** A stamp signed for `get_my_status` used on `submit_document` → "caller could not be verified". A stamp whose `ref` differs from `file_ref` → the same.
12. **Audit.** The audit rows with actor `tg:900000001` equal the number of calls borrower 1 made. Every `submit_document` row has the right `case_no`.

## Do not
- Touch files outside the `files` list. Don't change the store, rules, reader, notify or callerid APIs.
- Return any flag, lookup, bank record, alteration sign, Telegram ID or other borrower's data from a customer tool (D9). Don't call `store.Core` anywhere except `submit_for_review`.
- Accept document fields from the agent, or add a tool not in S3.
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test -race ./...)
! grep -rnE 'Name: *"[a-z_]*(approv|declin|decid|decision)[a-z_]*"' ruribot-hermes/mcp-server/internal/mcpserver
grep -c 'Core(' ruribot-hermes/mcp-server/internal/mcpserver/customer_tools.go   # 1
```
- `go test ./internal/mcpserver/ -run Customer -v` shows the 12 scenarios passing, not skipped.
