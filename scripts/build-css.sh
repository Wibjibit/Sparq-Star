#!/usr/bin/env bash
# build-css.sh — rebuild assets/css/dist/sparq.css from input.css.
#
# Sparq ships its CSS pre-built because the Go binary embeds
# assets/ via `go:embed` (see Plans/repo-layout.md). CI must run this
# script whenever input.css, the daisyUI theme blocks, or the glob of
# templates under assets/templates/ changes, and commit the result.
#
# Contract:
#   - INPUT  : assets/css/input.css
#   - OUTPUT : assets/css/dist/sparq.css   (minified, committed)
#   - FONTS  : assets/fonts/*.woff2        (fetched if missing)
#
# Dependencies:
#   - node  >= 20       (nvm / apt / official installer)
#   - npx               (ships with npm)
#   - curl              (for font fetch fallback)
#
# Usage:
#   scripts/build-css.sh           # full build (minified)
#   scripts/build-css.sh --dev     # non-minified, faster, unoptimised
#   scripts/build-css.sh --watch   # rebuild on change (dev only)
#
# See scripts/build-css-README.md for detail.

set -euo pipefail

# Resolve repo root regardless of invocation directory.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

INPUT="${REPO_ROOT}/assets/css/input.css"
OUTPUT="${REPO_ROOT}/assets/css/dist/sparq.css"
FONT_DIR="${REPO_ROOT}/assets/fonts"

MODE="prod"
for arg in "$@"; do
  case "$arg" in
    --dev)   MODE="dev" ;;
    --watch) MODE="watch" ;;
    -h|--help)
      sed -n '2,22p' "$0"
      exit 0
      ;;
    *)
      echo "build-css.sh: unknown argument: $arg" >&2
      exit 2
      ;;
  esac
done

# ---- font fetch (idempotent) ------------------------------------------------
# Sparq is self-hosted; we do not fetch at install/boot. But the build
# machine may need them on a clean checkout. These URLs are OFL 1.1 sources.

fetch_if_missing() {
  local url="$1"
  local dest="$2"
  if [[ ! -s "$dest" ]]; then
    echo "fetching $(basename "$dest") ..."
    curl --fail --silent --show-error --location --output "$dest" "$url"
  fi
}

mkdir -p "$FONT_DIR"
fetch_if_missing "https://rsms.me/inter/font-files/InterVariable.woff2" \
  "${FONT_DIR}/InterVariable.woff2"
fetch_if_missing "https://rsms.me/inter/font-files/InterVariable-Italic.woff2" \
  "${FONT_DIR}/InterVariable-Italic.woff2"
fetch_if_missing "https://github.com/JetBrains/JetBrainsMono/raw/master/fonts/variable/JetBrainsMono%5Bwght%5D.woff2" \
  "${FONT_DIR}/JetBrainsMono-VariableFont.woff2"
fetch_if_missing "https://github.com/JetBrains/JetBrainsMono/raw/master/fonts/variable/JetBrainsMono-Italic%5Bwght%5D.woff2" \
  "${FONT_DIR}/JetBrainsMono-Italic-VariableFont.woff2"

# ---- check node -------------------------------------------------------------
if ! command -v npm >/dev/null 2>&1; then
  echo "build-css.sh: npm not found. Install Node >= 20." >&2
  exit 1
fi

mkdir -p "$(dirname "$OUTPUT")"

# ---- install build deps once into the repo root -----------------------------
# Tailwind v4 resolves `@import "tailwindcss"` by walking up from input.css,
# so the `node_modules/` that hosts tailwindcss + daisyUI MUST live at the
# repo root (not in a subdirectory). `package.json` and `package-lock.json`
# at the root pin the exact versions.

cd "$REPO_ROOT"
if [[ ! -d "node_modules/tailwindcss" ]] || [[ ! -d "node_modules/daisyui" ]]; then
  if [[ -f "package-lock.json" ]]; then
    echo "installing CSS build deps (npm ci)..."
    npm ci --no-audit --no-fund --silent
  else
    echo "installing CSS build deps (npm install)..."
    npm install --no-audit --no-fund --silent
  fi
fi

# ---- invoke Tailwind v4 CLI -------------------------------------------------
# The local tailwindcss binary exposes the same CLI that
# `@tailwindcss/cli` provides. daisyUI is loaded via `@plugin "daisyui"`
# in input.css; module resolution finds it in node_modules/daisyui.

CLI=(./node_modules/.bin/tailwindcss --input "$INPUT" --output "$OUTPUT")

case "$MODE" in
  prod)  CLI+=(--minify) ;;
  dev)   : ;; # no --minify
  watch) CLI+=(--watch) ;;
esac

echo "building CSS -> $OUTPUT (mode: $MODE)"
"${CLI[@]}"

if [[ "$MODE" != "watch" ]]; then
  size=$(wc -c < "$OUTPUT")
  printf 'ok: sparq.css is %s bytes (%s KiB)\n' \
    "$size" "$(awk -v s="$size" 'BEGIN{printf "%.1f", s/1024}')"

  if command -v gzip >/dev/null 2>&1; then
    gz_size=$(gzip -9 -c "$OUTPUT" | wc -c)
    printf '   gzipped: %s bytes (%s KiB)\n' \
      "$gz_size" "$(awk -v s="$gz_size" 'BEGIN{printf "%.1f", s/1024}')"
  fi
fi
