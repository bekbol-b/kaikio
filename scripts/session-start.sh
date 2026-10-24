#!/usr/bin/env bash
# SessionStart hook for Claude Code cloud sessions: installs dependencies so
# `make lint`, `make test-unit` and the frontend build work right away.
set -euo pipefail
[ "${CLAUDE_CODE_REMOTE:-}" = "true" ] || exit 0

cd "$CLAUDE_PROJECT_DIR"
(cd backend && go mod download)
(cd frontend/web && npm ci --no-audit --no-fund --loglevel=error)
