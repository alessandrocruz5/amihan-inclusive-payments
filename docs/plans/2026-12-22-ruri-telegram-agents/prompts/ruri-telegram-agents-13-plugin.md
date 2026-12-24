---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "13"
unit:
status: todo
model: opus
effort: high
depends_on: ["03", "08c"]
parallel_group: M
files:
  create:
    - ruribot-hermes/hermes/plugins/ruri_guard/test_ruri_guard.py
  modify:
    - ruribot-hermes/hermes/plugins/ruri_guard/plugin.yaml
    - ruribot-hermes/hermes/plugins/ruri_guard/__init__.py
  delete: []
---
# 13 · `ruri_guard` plugin (final)

## Task
Replace the spike probe with the real `ruri_guard` Hermes plugin, which runs inside both Hermes containers. It must:
1. learn the Telegram sender of each session;
2. stamp every `ruribot` MCP tool call with an HMAC-signed `_caller` (S5) that the model can't forge;
3. allow a `file_ref` only if that path arrived in the same chat;
4. rate-limit inbound messages per sender on the customer bot.

It **fails closed** whenever it can't do its job. Stdlib only, with unit tests that share the S5 vectors with the Go server.

**Gate:** run this only after G1 has recorded SPIKE.md items 1, 2, 6 and 7. If any of them is blank or NO-GO, stop and report.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. The plugin dir is `ruribot-hermes/hermes/plugins/ruri_guard/`, mounted read-only at `/opt/data/plugins/ruri_guard` in `hermes-customer` and `hermes-teller` (compose, P02).
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. **S5 is the contract**: stamp fields, the MAC string, the block rules, the rate limit, the tool-name regex and the test vectors. Also read **D3, D7, D8** and the Fallbacks.
- **Read `ruribot-hermes/SPIKE.md` first and use what it records,** not the docs, for:
  - the manifest keys and plugin enabling (item 1);
  - which hook carries `sender_id` with `session_id`, and the exact `pre_tool_call` return format that blocks and that modifies args (item 1);
  - the marker text and path prefix the agent sees for a photo (item 2);
  - the `pre_gateway_dispatch` kwargs, how the sender appears in `event.source`, and the value that skips a message (item 6);
  - the tool-name format (item 7).
- Env (from compose): `RURI_AGENT` (`customer`/`teller`), `RURI_STAMP_KEY` (≥32 chars), `RURI_MEDIA_PREFIX` (customer), `RURI_RATE_PER_HOUR` (default 40, customer).
- The probe in `__init__.py` (P03) shows the `register(ctx)` / `ctx.register_hook(...)` shape that worked in the spike. Keep that shape.

### `__init__.py`
Python 3.11+, stdlib only. Keep the module-level logic testable without Hermes: pure functions plus a `Guard` class. `register(ctx)` only wires `Guard` methods to hooks.
- **`sign(key: bytes, agent, tg, tool, ts: int, ref) -> str`:** the hex HMAC-SHA256 of `f"v1|{agent}|{tg}|{tool}|{ts}|{ref}"`.
- **`bare_tool(name) -> str | None`:** `re.fullmatch(r"mcp_{1,2}ruribot_{1,2}(.+)", name)`.
- **`class Guard(agent, key, media_prefix, rate_per_hour, clock=time.time)`:**
  - **Bounded maps.** `sessions` (session_id → sender, capped at 10,000 entries, oldest evicted) and `media` (session_id → a deque of the last 50 paths).
  - **`on_llm(**kw)`**, or the hook SPIKE item 1 named:
    - if the platform is telegram and the sender is all digits, record `sessions[session_id] = sender`;
    - extract media paths from the user message with a regex built from the item 2 marker and `re.escape(media_prefix)`;
    - append each path to `media[session_id]`;
    - return `None` (observe only).
  - **`on_tool(tool_name, args, session_id, **kw)`:**
    - not a `ruribot` tool → `None` (no change);
    - otherwise, block with a plain message (in SPIKE's block format) when:
      - the key is missing or shorter than 32 characters → "Ruri is not set up correctly; please tell the bank.";
      - the sender is unknown for the session → "Ruri couldn't confirm who you are; send /new and try again.";
      - `args.get("file_ref")` is set and isn't in `media[session_id]` → "That photo wasn't sent in this chat. Please send the photo again.";
    - otherwise return SPIKE's modify format with `{"_caller": {"v":1, "agent", "tg", "tool", "ts", "ref", "sig"}}`. This always **overwrites** any `_caller` the model put in the args.
  - **`on_dispatch(**kw)`,** customer only. Keep a deque of timestamps per sender. When a sender has more than `rate_per_hour` messages in the last 3,600 s, return SPIKE's skip value and log one line (sender id and count, never the message text). The teller agent never rate-limits.
- **`register(ctx)`:**
  - read the env;
  - build one `Guard`;
  - register the hooks named in SPIKE (`on_dispatch` only when `RURI_AGENT == "customer"`);
  - log `ruri_guard: agent=<agent> key=<ok|MISSING> hooks=<names>`, never the key.
- **No other side effects.** No file writes, no network, no environment dumps.

### `plugin.yaml`
The final manifest keys as recorded in SPIKE item 1, with `version: 1.0.0` and `description: Ruri identity stamp, media allowlist and rate limit`.

### `test_ruri_guard.py` (`unittest`, stdlib)
Import the module by path with `importlib.util.spec_from_file_location`, so it runs with `python3 -I -m unittest discover -s <dir>`. Test names that use the vectors contain `vector`.
- **`test_vector_*`:** `sign` reproduces all three S5 vectors exactly.
- **Stamping.** After `on_llm(session_id="s1", platform="telegram", sender_id="123456789", user_message=…)`, `on_tool("mcp__ruribot__get_my_status", {}, "s1")` returns modify with `_caller.tg == "123456789"`, `tool == "get_my_status"`, `ref == ""`, and a valid sig (recomputed).
- **Overwrite.** Args that already contain `_caller: {"tg": "999"}` come back stamped with the real sender.
- **Media.**
  - A user message with the SPIKE marker for `/opt/data/cache/<x>.jpg`, followed by `submit_document` with that `file_ref` → stamped with `ref` = that path.
  - A different path → blocked.
  - A path seen in **another** session → blocked.
- **Unknown session** → blocked.
- **Missing or short key** → every `ruribot` tool blocked.
- **Other tools.** A non-`ruribot` tool (e.g. `mcp__other__x`, `clarify`) → `None`.
- **Both name forms.** `mcp_ruribot_get_case` is handled like `mcp__ruribot__get_case`.
- **Rate limit.** With an injected clock and `rate_per_hour=3`, the 4th message within an hour is skipped; after the clock moves 3,601 s it's allowed. The teller `Guard` never skips.
- **`register`.** With a fake `ctx` that records `register_hook` calls, customer registers 3 hooks and teller 2, using the SPIKE names.

## Do not
- Touch files outside the `files` list. No third-party packages.
- Log message text, file contents, the key or stamps.
- Add a bypass (an env flag that disables signing or the media check).
- Create or switch branches, commit, or push.

## Done when
```bash
python3 -I -m unittest discover -s ruribot-hermes/hermes/plugins/ruri_guard -p 'test_*.py' -v
python3 -I -m unittest discover -s ruribot-hermes/hermes/plugins/ruri_guard -p 'test_*.py' -k vector
! grep -nE '^\s*(import|from)\s+(requests|httpx|yaml|pydantic)' ruribot-hermes/hermes/plugins/ruri_guard/__init__.py
! grep -n 'SPIKE PROBE' ruribot-hermes/hermes/plugins/ruri_guard/__init__.py
```
- On the box: restart both Hermes containers, ask Customer Ruri "what's my status?" and the mcp-server log shows an audited `get_my_status` with actor `tg:<your id>` (no "caller could not be verified").
