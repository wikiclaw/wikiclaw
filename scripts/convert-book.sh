#!/usr/bin/env bash
# Thin wrapper: ensure the markitdown venv exists, then run the Go converter (which shells
# out to the venv's markitdown CLI for the actual document -> markdown conversion).
#
#   scripts/convert-book.sh --source <path> --slug <slug> [--kind book|article|video|paper] [--single]
#
# --kind routes the output: book -> raw/books/<slug>/, article -> raw/articles/<slug>/article.md,
# video -> raw/videos/<slug>/transcript.md, paper -> raw/papers/<slug>/. Already-markdown/text
# sources (.md/.txt) are copied through verbatim (no markitdown, no chapter split).
#
# --source may be absolute or relative to the repo root (e.g. "inbox/clip.md"); a relative
# path is resolved against the repo root even though the Go converter runs from scripts/.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VENV="$ROOT/.venv"

if [[ ! -x "$VENV/bin/markitdown" ]]; then
  echo "==> venv/markitdown missing; running setup.sh first"
  bash "$ROOT/scripts/setup.sh"
fi

# Run the Go program from its module dir; pass the repo root explicitly.
exec go -C "$ROOT/scripts" run . --repo-root "$ROOT" "$@"
