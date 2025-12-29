#!/usr/bin/env bash
set -euo pipefail

if ! command -v git >/dev/null 2>&1; then
  echo "ERROR: git not installed."
  exit 2
fi

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "ERROR: not a git repo. Run: ./scripts/init_git_safe.sh"
  exit 2
fi

git config core.hooksPath .githooks
echo "OK: git hooks enabled via core.hooksPath=.githooks"
