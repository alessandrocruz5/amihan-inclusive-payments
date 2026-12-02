"""Stub of the RuriBot MCP server (stdlib only). Same tool names as the Go server, canned synthetic data.
Two endpoints: /case/mcp (reads + drafts) and /outbound/mcp (queue_borrower_sms). Bearer auth via MCP_TOKEN.
Speaks MCP JSON-RPC over plain POST (streamable HTTP, JSON responses). Logs every call. No approve/decline tool."""
import json, os, hmac
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

TOKEN = os.environ["MCP_TOKEN"]
OBJ = {"type": "object", "properties": {"case_id": {"type": "string"}}}
RO = {"readOnlyHint": True}
CASE_TOOLS = {
    "get_case": "Case engine lookup", "list_open_cases": "List open cases",
    "get_customer": "Customer record", "get_loan_history": "Loans and arrears with as-of date",
    "get_deposit_summary": "Deposit behavior", "search_policy": "Policy RAG with citations",
    "check_completeness": "Applies the product checklist", "extract_document": "Extract fields, no save",
}
DRAFT_TOOLS = {"attach_document": "Save document draft", "draft_loan_packet": "Draft packet"}
OUTBOUND = {"queue_borrower_sms": "Queue one templated SMS to the customer-record number"}
sent_today = set()

def tools(endpoint):
    if endpoint == "case":
        return ([{"name": n, "description": d, "inputSchema": OBJ, "annotations": RO} for n, d in CASE_TOOLS.items()]
                + [{"name": n, "description": d, "inputSchema": OBJ} for n, d in DRAFT_TOOLS.items()])
    return [{"name": n, "description": d,
             "inputSchema": {"type": "object", "properties": {"case_id": {"type": "string"},
                             "template": {"type": "string", "enum": ["missing_document_en", "missing_document_tl"]}},
                             "required": ["case_id", "template"]}} for n, d in OUTBOUND.items()]

def call(endpoint, name, args):
    cid = args.get("case_id", "C-001")
    if name == "queue_borrower_sms":
        if cid in sent_today:
            return "REFUSED: one SMS per case per day"
        sent_today.add(cid)
        return f"STUB: SMS queued for case {cid} (not actually sent)"
    return f"STUB {name} for case {cid}: synthetic data. Missing: barangay clearance."

class H(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def reply(self, code, body=None):
        self.send_response(code)
        if body is not None:
            b = json.dumps(body).encode()
            self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(b)))
            self.end_headers(); self.wfile.write(b)
        else:
            self.send_header("Content-Length", "0"); self.end_headers()
    def do_POST(self):
        endpoint = self.path.split("/")[1] if self.path.count("/") >= 2 else ""
        if endpoint not in ("case", "outbound"): return self.reply(404)
        if not hmac.compare_digest(self.headers.get("Authorization", ""), f"Bearer {TOKEN}"): return self.reply(401)
        msg = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))) or b"{}")
        m, i = msg.get("method"), msg.get("id")
        if i is None: return self.reply(202)          # notification
        if m == "initialize":
            r = {"protocolVersion": msg["params"].get("protocolVersion", "2025-03-26"),
                 "capabilities": {"tools": {}}, "serverInfo": {"name": f"ruribot-{endpoint}-stub", "version": "0"}}
        elif m == "tools/list": r = {"tools": tools(endpoint)}
        elif m == "tools/call":
            p = msg["params"]; print("AUDIT", endpoint, p["name"], json.dumps(p.get("arguments", {})), flush=True)
            if p["name"] not in {t["name"] for t in tools(endpoint)}:
                return self.reply(200, {"jsonrpc": "2.0", "id": i, "error": {"code": -32602, "message": "unknown tool"}})
            r = {"content": [{"type": "text", "text": call(endpoint, p["name"], p.get("arguments", {}))}]}
        elif m == "ping": r = {}
        else: return self.reply(200, {"jsonrpc": "2.0", "id": i, "error": {"code": -32601, "message": "no such method"}})
        self.reply(200, {"jsonrpc": "2.0", "id": i, "result": r})

ThreadingHTTPServer(("0.0.0.0", int(os.environ.get("PORT", "8080"))), H).serve_forever()
