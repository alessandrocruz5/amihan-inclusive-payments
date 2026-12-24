---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "08c"
unit:
status: todo
model: opus
effort: medium
depends_on: ["08b"]
parallel_group: C2
files:
  create: []
  modify:
    - ruribot-hermes/hermes/customer/config.example.yaml
    - ruribot-hermes/hermes/teller/config.example.yaml
    - ruribot-hermes/hermes/plugins/ruri_guard/__init__.py
  delete: []
---
# 08c · Hermes configs and probe redaction for Gemini

## Task
Switch both Hermes agent templates from OpenCode Zen + Claude to the Gemini provider with `gemini-3.5-flash-lite`,
and make the spike probe plugin redact the Gemini key instead of the OpenCode key. Nothing else in these files
changes.

## Context
- Repo root: `git rev-parse --show-toplevel`. Branch `ruri-bot-proto`. Plan:
  `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md` (D17, D21, D25). These files are
  `## High-stakes paths` in the root `CLAUDE.md`.
- Hermes docs (guides/google-gemini): `model.provider: gemini` uses the native adapter when
  `base_url: https://generativelanguage.googleapis.com/v1beta`. Hermes reads the key as `GOOGLE_API_KEY` or
  `GEMINI_API_KEY`; compose passes `GEMINI_API_KEY` (prompt 08b).
- **`hermes/customer/config.example.yaml`:** replace the `model:` block (lines 14–16) with:
  ```yaml
  model:
    provider: gemini                  # D21; key from env GEMINI_API_KEY (SPIKE item 8)
    default: gemini-3.5-flash-lite    # D21; SPIKE item 13 checks Tagalog and tool calls
    base_url: https://generativelanguage.googleapis.com/v1beta   # native Gemini adapter
  ```
- **`hermes/teller/config.example.yaml`:** the same block (lines 12–14), same comments.
- Leave `plugins.enabled: [ruri_guard]` as it is. SPIKE item 13 decides whether `google` must be added, and prompt
  14 applies that.
- **`hermes/plugins/ruri_guard/__init__.py`:** in `_SECRET_ENV` (line 25), replace `"OPENCODE_ZEN_API_KEY",` with
  `"GEMINI_API_KEY",` and `"GOOGLE_API_KEY",` (Hermes may set either). `_redact` (line 34) already masks every
  listed value of length ≥ 8. Change nothing else in the probe: it stays marked `SPIKE PROBE` for prompt 13 to replace.
- The user has git-ignored local copies (`hermes/*/config.yaml`). Don't read, edit or create them. The Report
  tells the user to copy the templates again.

## Do not
- Touch files outside the `files` list, or any other key: `approvals`, toolsets, `mcp_servers`, `platforms`,
  `plugins` and `skills` stay exactly as they are (D12, D17).
- Add a fallback provider, an OpenRouter route or an API key value.
- Create or switch branches, commit, or push.

## Done when
```bash
cd "$(git rev-parse --show-toplevel)"
for f in ruribot-hermes/hermes/customer/config.example.yaml ruribot-hermes/hermes/teller/config.example.yaml; do ruby -ryaml -e "m=YAML.load_file('$f')['model']; exit(m['provider']=='gemini' && m['default']=='gemini-3.5-flash-lite' && m['base_url']=='https://generativelanguage.googleapis.com/v1beta' ? 0 : 1)" || exit 1; done
! grep -niE 'opencode|claude-(haiku|sonnet)' ruribot-hermes/hermes/customer/config.example.yaml ruribot-hermes/hermes/teller/config.example.yaml ruribot-hermes/hermes/plugins/ruri_guard/__init__.py
grep -q '"GEMINI_API_KEY"' ruribot-hermes/hermes/plugins/ruri_guard/__init__.py && grep -q '"GOOGLE_API_KEY"' ruribot-hermes/hermes/plugins/ruri_guard/__init__.py
python3 -I -c "import ast,sys; ast.parse(open('ruribot-hermes/hermes/plugins/ruri_guard/__init__.py').read())"
grep -q 'mode: manual' ruribot-hermes/hermes/customer/config.example.yaml && grep -q 'give_consent' ruribot-hermes/hermes/customer/config.example.yaml && ! grep -q 'mcp:ruribot' ruribot-hermes/hermes/*/config.example.yaml
test ! -f ruribot-hermes/hermes/plugins/ruri_guard/test_ruri_guard.py || python3 -I -m unittest discover -s ruribot-hermes/hermes/plugins/ruri_guard -p 'test_*.py'
```
- Report: "Copy both templates over your local `config.yaml` files again (the teller copy still names `opencode-zen`), then put the teller ID back in `approvals.approvers`."
