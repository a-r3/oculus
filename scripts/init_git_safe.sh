#!/usr/bin/env bash
set -euo pipefail

if [[ -d .git ]]; then
  echo "OK: git already initialized."
  exit 0
fi

if ! command -v git >/dev/null 2>&1; then
  echo "ERROR: git not installed."
  exit 2
fi

git init
echo "OK: git initialized. (No commits made.)"
echo "Next recommended:"
echo "  git add ."
echo "  git commit -m 'bootstrap: governance control-plane'"
