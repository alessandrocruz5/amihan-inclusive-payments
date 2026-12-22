#!/bin/sh
# Placeholder: calls the MCP server's core import once the Go server exists.
# VERIFY the image has curl and that cron scripts can read MCP_TOKEN (setup doc §7).
curl -fsS -X POST -H "Authorization: Bearer ${MCP_TOKEN}" http://mcp-server:8080/admin/core-import
