#!/usr/bin/env bash
# Create the local, git-ignored virtualenv (.venv/) and install markitdown into it.
# Idempotent: re-running with an existing .venv is a no-op unless --force is passed.
#
# markitdown (https://github.com/microsoft/markitdown) is the HTML/epub/pdf -> markdown
# engine; scripts/convert-book.go shells out to the venv's markitdown CLI.
set -euo pipefail

# Resolve repo root (this script lives in <root>/scripts/).
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VENV="$ROOT/.venv"

FORCE=0
[[ "${1:-}" == "--force" ]] && FORCE=1

if [[ $FORCE -eq 1 && -d "$VENV" ]]; then
  echo "==> --force: removing existing $VENV"
  rm -rf "$VENV"
fi

# Pick the best available interpreter. markitdown needs Python >=3.10. The system
# python here is very new (3.14), where some optional deps may lack wheels, so prefer
# a slightly older interpreter if one is on PATH.
PY=""
for cand in python3.12 python3.11 python3.10 python3; do
  if command -v "$cand" >/dev/null 2>&1; then PY="$cand"; break; fi
done
if [[ -z "$PY" ]]; then
  echo "ERROR: no suitable python3 found on PATH." >&2
  exit 1
fi

if [[ ! -d "$VENV" ]]; then
  echo "==> Creating virtualenv at $VENV using $PY ($($PY --version 2>&1))"
  "$PY" -m venv "$VENV"
else
  echo "==> Reusing existing virtualenv at $VENV"
fi

PIP="$VENV/bin/pip"
"$PIP" install --quiet --upgrade pip

# Pin >=0.1.6 so pip never backtracks to the ancient 0.0.2 (different API) when an
# extra's transitive dep lacks a wheel for this interpreter. Try [pdf] first (core
# markitdown already covers HTML/.htmlz via BeautifulSoup); fall back to core-only.
# Note: [all] currently fails to resolve on Python 3.14 — a transitive dep has no 3.14
# wheel — so we deliberately target [pdf] rather than [all].
MD='markitdown>=0.1.6'
echo "==> Installing markitdown[pdf] (>=0.1.6)"
if ! "$PIP" install --quiet "markitdown[pdf]>=0.1.6"; then
  echo "==> [pdf] extra failed; installing core '$MD' (HTML/htmlz still supported)"
  "$PIP" install --quiet "$MD"
fi

echo "==> Done. Verifying import:"
"$VENV/bin/python" -c "import markitdown; print('markitdown', getattr(markitdown, '__version__', '?'))"
