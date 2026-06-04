#!/usr/bin/env bash
# Build the toggl CLI for this skill. Idempotent; safe to re-run after a git pull.
set -euo pipefail

cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
  echo "error: Go is not installed. Install Go 1.26+ from https://go.dev/dl/" >&2
  exit 1
fi

echo "Building bin/toggl ..."
go build -o bin/toggl ./cmd/toggl
echo "Built $(pwd)/bin/toggl"

if [ -z "${TOGGL_API_KEY:-}" ]; then
  cat >&2 <<'EOF'

note: TOGGL_API_KEY is not set in this shell.
  Add it to your Claude settings.json "env" block, or `export TOGGL_API_KEY=...`.
  Get a token at https://track.toggl.com/profile (API Token, page bottom).
  Then verify with: ./bin/toggl whoami
EOF
else
  echo "Verifying credentials ..."
  ./bin/toggl whoami >/dev/null && echo "OK — authenticated with Toggl."
fi
