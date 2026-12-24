"""SPIKE PROBE: unsigned, logs hook payloads; never deploy beyond the spike.

ruri_guard probe for ruribot-hermes/SPIKE.md (gate G1). It logs what each Hermes
hook receives and stamps an UNSIGNED `_caller` onto `ruribot` tool calls, so the
spike can see whether identity reaches the MCP server. Prompt 13 replaces this
file with the signed, fail-closed plugin (plan S5).

Stdlib only.
"""

import json
import os
import re
import sys

# session_id -> Telegram sender_id, learned from pre_llm_call.
SESS = {}

_TOOL_RE = re.compile(r"^mcp_{1,2}ruribot_{1,2}(.+)$")

# Objects whose repr is noise (or could carry config); log only their type.
_OPAQUE = {"gateway", "session_store", "ctx"}

# Env keys whose values must never reach the log. Read only to redact them.
_SECRET_ENV = (
    "TELEGRAM_BOT_TOKEN",
    "OPENCODE_ZEN_API_KEY",
    "RURI_STAMP_KEY",
    "MCP_CUSTOMER_TOKEN",
    "MCP_TELLER_TOKEN",
)


def _redact(text):
    for key in _SECRET_ENV:
        val = os.environ.get(key)
        if val and len(val) >= 8:
            text = text.replace(val, "***")
    return text


def _sample(k, v):
    if k in _OPAQUE:
        return "<%s>" % type(v).__name__
    try:
        return _redact(repr(v))[:300]
    except Exception as e:  # a repr that raises must not break the hook
        return "<repr failed: %s>" % type(e).__name__


def _log(hook, kw):
    try:
        line = {
            "ruri_probe": hook,
            "keys": sorted(kw),
            "sample": {k: _sample(k, v) for k, v in kw.items()},
        }
        sys.stderr.write(json.dumps(line) + "\n")
        sys.stderr.flush()
    except Exception as e:
        sys.stderr.write(json.dumps({"ruri_probe": hook, "log_error": type(e).__name__}) + "\n")


def on_pre_llm_call(**kw):
    _log("pre_llm_call", kw)
    session_id = kw.get("session_id")
    sender_id = kw.get("sender_id")
    if session_id and sender_id:
        SESS[session_id] = sender_id
    return None


def on_post_gateway_admission(**kw):
    _log("post_gateway_admission", kw)
    return None


def on_pre_gateway_dispatch(**kw):
    _log("pre_gateway_dispatch", kw)
    return None


def on_pre_tool_call(**kw):
    _log("pre_tool_call", kw)
    m = _TOOL_RE.match(str(kw.get("tool_name") or ""))
    if not m:
        return None
    session_id = kw.get("session_id")
    # UNVERIFIED return format: SPIKE item 1 records what actually merges the
    # args (this dict, or e.g. an ("modify", args) tuple).
    return {
        "action": "modify",
        "args": {
            "_caller": {
                "probe": True,
                "tg": SESS.get(session_id),
                "tool": m.group(1),
                "session_id": session_id,
            }
        },
    }


_HOOKS = (
    ("pre_llm_call", on_pre_llm_call),
    ("post_gateway_admission", on_post_gateway_admission),
    ("pre_gateway_dispatch", on_pre_gateway_dispatch),
    ("pre_tool_call", on_pre_tool_call),
)


def register(ctx):
    sys.stderr.write(json.dumps({"ruri_probe": "register", "ctx": type(ctx).__name__}) + "\n")
    for name, fn in _HOOKS:
        try:
            ctx.register_hook(name, fn)
        except Exception as e:  # one wrong hook name must not stop the others
            sys.stderr.write(
                json.dumps({"ruri_probe": "register_failed", "hook": name, "error": repr(e)[:300]}) + "\n"
            )
