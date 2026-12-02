# RuriBot on Hermes Agent: setup guide (loan file assembly pilot)

Hermes Agent runs the agent. Our Go MCP server is its only door to bank data, exposed as two MCP servers with different trust levels. The case engine is the system of record. People make every loan decision in the teller screen, and the agent has no tool to approve or decline.

The rule of thumb: Hermes asks before anything reaches a borrower; our server decides what's allowed; a person makes every loan decision.

## 1. Architecture

```
Telegram (bank staff) ─┐
SMS via Twilio (borrowers) ─┤──► Hermes gateway ──► Hermes agent (SOUL.md + loan-file-assembly skill)
Messenger (later, webhook bridge) ─┘                 │  model: OpenCode Zen or Go
                                                     ▼
                     ┌───────────────────────────────┴──────────────────────────┐
     ruribot-case (Go), trust: full                         ruribot-outbound (Go), trust: untrusted
     reads + internal drafts, no prompt                     queue_borrower_sms only, Hermes prompt first
                     │                                                          │
              Case engine (Postgres) ◄──────── every call logged ───────────────┘
              record · timeline · audit                Core connector (read-only) ──► Bank core
Teller screen (browser) ──► case engine: approve / decline / ask for more (people only)
```

Borrowers don't send documents by SMS (plain SMS can't carry photos). The SMS asks for the document; the borrower hands it to the field officer, who photographs it on Telegram.

## 2. Models (OpenCode)

Use the plan whose key the panel gave you. Free OpenCode models don't work in Hermes (they return HTTP 403).

| Role | OpenCode Zen (pay as you go) | OpenCode Go ($10/mo) |
|---|---|---|
| Main agent (tool calls, reads document photos) | `claude-sonnet-5-5` ($2 / $10 per 1M tokens) | `kimi-k3` (0-day retention) |
| Cron digests and lists | `claude-haiku-5-5` ($0.10 / $0.50) | `glm-5.3-flash` (0-day retention) |
| Vision | `provider: main` (Sonnet reads images) | pin a model you've confirmed reads images |
| Policy RAG embeddings | `text-embedding-3-small` | `qwen3-embedding-8b` |

Don't use models marked "Contributor" or "Not ZDR" on Go (for example Muse Spark Contributor). They train on request data.

For the pitch: on Zen, Anthropic and OpenAI models keep requests for 30 days, and models are hosted in the US and EU. If the panel asks about data residency, Go's 0-day models are the better answer. Either way, the demo uses synthetic data only.

## 3. Tools

**Hermes built-in toolsets.** Turn off `memory`, `web`, the terminal, the browser and code execution. Only `memory` and `web` are confirmed toolset names; look up the others in the Tools reference before relying on them.

**Our MCP servers (one Go binary, two endpoints, two `mcp_servers` entries in config.yaml).** Mark the read tools `readOnlyHint: true`.

`ruribot-case`, `trust: full` (no prompts):

| Tool | Kind | What it does |
|---|---|---|
| `get_case` / `list_open_cases` | read | Case engine lookup |
| `get_customer` | read | Customer record, with possible duplicate records |
| `get_loan_history` | read | Existing loans and arrears, with an "as of" date |
| `get_deposit_summary` | read | Deposit behavior used for the cash-flow check |
| `search_policy` | read | RAG over the bank manual and BSP circulars, returns citations |
| `check_completeness` | read | Applies the product checklist (a fixed rule, not AI) and derives checklist status from attached documents |
| `extract_document` | read | Extracts the fields from a photo and returns them without saving |
| `attach_document` | draft write | Saves a document and its extracted fields to the case as a draft the officer can see and undo |
| `draft_loan_packet` | draft write | Creates a draft packet for the loan officer |

`ruribot-outbound`, `trust: untrusted` (Hermes prompts before every call):

| Tool | Kind | What it does |
|---|---|---|
| `queue_borrower_sms` | outbound | Queues one SMS to a borrower |

The server, not the prompt, enforces the SMS rules: fixed templates only (Tagalog / English), sent only to the number on the customer record (the agent never supplies a number), at most one SMS per case per day.

`update_checklist` is removed: the checklist is derived by `check_completeness`, so text hidden in a document photo can't get an item marked done.

There is deliberately no tool to approve, decline or change a loan, and none that writes to the core. The MCP server logs every call (who, which case, which tool, arguments, result) in the case engine's audit trail.

## 4. Approvals (Hermes behaviour, from its docs)

- On an `untrusted` server, every tool without `readOnlyHint: true` needs approval. One prompt per call.
- Choices: **Allow Once**, **Session** (that tool for the rest of the chat), **Always** (written to `command_allowlist` as `mcp:<server>/<tool>`, applies to other chats too), Deny. Branch policy: Allow Once only.
- `approvals.timeout` defaults to 300 s; no answer means the call doesn't run, and the agent doesn't retry that turn.
- Cron and other headless runs default to deny, so cron jobs never send SMS. The 2pm job posts a chaser list; the field officer replies "send" and approves each SMS.
- YOLO (`/yolo`, `--yolo`) and `approvals.mode: off` skip the prompt.

Config to set:

```yaml
approvals:
  mode: manual          # don't rely on smart mode for MCP prompts
  approvers: [<field and loan officer Telegram IDs>]
  timeout: 300
```

Also: block `/yolo` for staff, and check before every demo that `command_allowlist` has no `mcp:ruribot-*` entries.

**Approver name in the audit trail.** Hermes approves before the call reaches our server, so the server doesn't learn who approved. Log "approved in Hermes" with the session ID, and have a nightly job copy the approver from the Hermes session transcripts in `/opt/data` into the case engine. Don't trust a user ID the agent puts in tool arguments. Fallback: an SMS whose prompt timed out sits as pending in the teller screen for the officer to confirm.

## 5. Files

```
docker-compose.yml          hermes + mcp-server + postgres + egress proxy
proxy/squid.conf            outbound allowlist: opencode.ai, api.telegram.org, api.twilio.com
setup-cron.sh               creates the 3 cron jobs
hermes-data/                mounted as /opt/data (HERMES_HOME)
  config.yaml               model, memory off, approvals, skills approval, 2 MCP servers, Telegram
  .env.example              keys and allowlists (copy to .env)
  SOUL.md                   RuriBot's identity and hard rules
  skills/loan-file-assembly/SKILL.md
  scripts/nightly-core-import.sh
```

The `config.yaml` in the earlier hermes-ruribot.zip still has one MCP server and `update_checklist`. Update it to the two-server split and the approvals block above.

## 6. Setup steps

1. **Telegram bot.** In @BotFather, send `/newbot` and copy the token. Get each staff member's numeric ID from @userinfobot. Create the branch loan-team group, add the bot, and either turn group privacy off or make the bot an admin. Then remove the bot and add it back.
2. **Env.** Copy `hermes-data/.env.example` to `hermes-data/.env` and fill in the OpenCode key, the Telegram token and allowlist, `MCP_TOKEN`, and the Twilio values.
3. **Model.** Uncomment the Zen or Go block in `config.yaml`, or run `docker compose run --rm hermes model` and pick OpenCode Zen or OpenCode Go.
4. **Start.** Run `docker compose up -d`, then message the bot to check it answers.
5. **Cron.** Run `./setup-cron.sh`. It creates the nightly import (script only), the 7am digest and the 2pm chaser list (posts only, never sends).
6. **SMS (optional for the demo).** Point the Twilio number's "A message comes in" webhook to `https://<public-host>/webhooks/twilio` (POST). Put TLS in front of port 8080.

## 7. Verify before December 3

- [ ] Whether Telegram shows the MCP approval prompt as buttons or asks for a typed yes / no (the docs disagree). Match the mockups to what you see.
- [ ] That a `trust: full` server and a `trust: untrusted` server can run side by side, with only `queue_borrower_sms` prompting.
- [ ] That `approvals.approvers` restricts who can answer in the group chat.
- [ ] How to block `/yolo` for non-admin staff.
- [ ] The Hermes session transcript format, for copying approver names into the audit trail.
- [ ] The toolset names `terminal`, `browser` and `code_execution`. Only `memory` and `web` are confirmed in the docs.
- [ ] That the container image has `curl`, and that cron scripts can read `MCP_TOKEN`. If not, call the import from the MCP server's own scheduler instead.
- [ ] The `platforms.telegram.extra` keys in config.yaml against the version you pin.
- [ ] Twilio sending to Philippine numbers. If it's restricted, show SMS as "planned" and use a local SMS provider later.
- [ ] Session transcripts can't be turned off, so `/opt/data` holds chat history. Use an encrypted disk and a retention policy.

## 8. Production path (after the demo)

Run the same containers on EKS. Hermes runs as a single replica (never run two gateways against one data directory) with an encrypted persistent volume. The MCP server can scale out. Put Postgres on RDS. A Kubernetes NetworkPolicy plus the Squid allowlist replace the Docker networks.
