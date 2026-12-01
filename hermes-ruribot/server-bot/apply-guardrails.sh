#!/bin/sh
# Guardrail settings applied to the EC2 Hermes bot on 2026-12-01.
# Run on the server (ssh ubuntu@<host>), after copying SOUL.md to ~/.hermes/SOUL.md.
# Restart the gateway afterwards if one is running.
set -e
H=~/.local/bin/hermes
$H config set agent.disabled_toolsets "[web, browser, terminal, file, code_execution, image_gen, tts, memory, session_search, connections, delegation, cronjob, computer_use, skills]"
$H config set memory.memory_enabled false
$H config set memory.user_profile_enabled false
$H config set approvals.mode manual
$H config set approvals.cron_mode deny
$H config set approvals.unattended_mode deny
# TODO before adding approval-gated tools: set approvals.approvers to staff Telegram IDs (default is '*').
