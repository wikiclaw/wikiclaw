#!/usr/bin/env bash
# Thin wrapper: unwrap fixed-width hard-wrapped markdown so each paragraph, list item,
# and blockquote becomes a single physical line (rendered reading-mode then soft-wraps).
#
#   scripts/reflow-md.sh [file|dir ...]      # default target: wiki/
#
# Paths are resolved against the caller's CWD, then handed to the Go command, which runs
# from the scripts/ module dir (where its go.mod lives).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# Default to the whole wiki when called with no arguments.
if [[ $# -eq 0 ]]; then
  set -- "$ROOT/wiki"
fi

# Resolve existing path args to absolute so they survive go's `-C scripts` dir change.
args=()
for a in "$@"; do
  if [[ -e "$a" ]]; then args+=("$(realpath "$a")"); else args+=("$a"); fi
done

exec go -C "$ROOT/scripts" run ./reflow-md "${args[@]}"
