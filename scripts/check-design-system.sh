#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PATTERN='bg-white|neutral-|red-|emerald-|amber-|rounded-md|rounded-lg|window\.(confirm|alert|prompt)'

MATCHES=$(grep -rnE --exclude='*.test.ts' --exclude='*.test.tsx' \
  "$PATTERN" \
  "$ROOT_DIR/desktop/frontend/src/features" \
  "$ROOT_DIR/desktop/frontend/src/components" || true)

if [ -n "$MATCHES" ]; then
  echo "❌ Se detectaron clases o APIs prohibidas por DESIGN_SYSTEM.md:"
  echo "$MATCHES"
  exit 1
fi

echo "✅ Design System limpio (0 clases o diálogos prohibidos)."
