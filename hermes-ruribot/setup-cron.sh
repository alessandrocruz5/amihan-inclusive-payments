#!/bin/sh
# Creates the 3 cron jobs inside the running hermes container.
# VERIFY flags with `docker compose exec hermes hermes cron create --help`; --script/--deliver were not confirmed in the docs.
set -e
H="docker compose exec -T hermes hermes cron create"
$H "0 2 * * *" --name nightly-import "Run /opt/data/scripts/nightly-core-import.sh and report only failures."
$H "0 7 * * 1-5" --timezone Asia/Manila --name morning-digest --model claude-haiku-5-5 \
  "Post the digest of open cases and their gaps. Read-only."
$H "0 14 * * 1-5" --timezone Asia/Manila --name chaser-list --model claude-haiku-5-5 \
  "Post a list of cases that need a borrower chaser. Do NOT send SMS; the field officer replies 'send' and approves each one."
