#!/usr/bin/env bash
set -euo pipefail

die(){ echo "ERROR: $*" >&2; exit 1; }

need_dir(){ [[ -d "$1" ]] || mkdir -p "$1"; }
need_file(){ [[ -f "$1" ]] || : > "$1"; }

# Minimal slugify (ASCII-safe). Keeps letters/digits, converts spaces to '-'.
slugify() {
  local s="$*"
  s="$(echo "$s" | tr '[:upper:]' '[:lower:]')"
  s="$(echo "$s" | sed -E 's/[[:space:]]+/-/g; s/[^a-z0-9._-]+//g; s/^-+//; s/-+$//')"
  echo "$s"
}

# Find next numeric id for pattern PREFIX-XXX.md in a directory.
next_seq_3() {
  local dir="$1" prefix="$2"
  need_dir "$dir"
  local max=0 f base n
  while IFS= read -r f; do
    base="$(basename "$f")"
    # prefix-123*.md
    n="$(echo "$base" | sed -nE "s/^${prefix}-([0-9]{3}).*\\.md$/\\1/p")"
    [[ -z "$n" ]] && continue
    n=$((10#$n))
    (( n > max )) && max="$n"
  done < <(find "$dir" -maxdepth 1 -type f -name "${prefix}-*.md" 2>/dev/null | sort)
  printf "%03d" $((max+1))
}

utc_now() {
  date -u +"%Y-%m-%dT%H:%M:%SZ"
}

ensure_index_table() {
  local idx="$1" title="$2"
  if [[ ! -f "$idx" ]] || [[ ! -s "$idx" ]]; then
    cat > "$idx" <<EOT
# ${title}

| ID | Title | Status | Date (UTC) | Link |
|---:|---|---|---|---|
EOT
  fi
}

append_index_row_if_missing() {
  local idx="$1" id="$2" row="$3"
  grep -qE "\\|[[:space:]]*${id}[[:space:]]*\\|" "$idx" 2>/dev/null && return 0
  echo "$row" >> "$idx"
}
