#!/usr/bin/env bash
# Sign in to task-ui and write a curl cookie jar for the other scripts.
#
#   scripts/login.sh <jar> <user> <password> [base]
#
# A page of a signed in instance is read with -b <jar>; a screenshot
# takes the cookie out of it as TASK_UI_COOKIE. Target another instance
# with TASK_UI_BASE, which [base] overrides. Exits 1 when the sign in
# answers no session cookie.
set -euo pipefail

jar="${1:?usage: login.sh <jar> <user> <password> [base]}"
user="${2:?usage: login.sh <jar> <user> <password> [base]}"
password="${3:?usage: login.sh <jar> <user> <password> [base]}"
base="${4:-${TASK_UI_BASE:-http://localhost:3000}}"

rm -f -- "$jar"
curl -sS -o /dev/null -c "$jar" -H "Origin: ${base}" \
  --data-urlencode "username=${user}" \
  --data-urlencode "password=${password}" \
  --data-urlencode "back=/" \
  "${base}/login"
if ! grep -q "task_ui_session" "$jar"; then
  echo "signing in as ${user} on ${base} wrote no session" >&2
  exit 1
fi
