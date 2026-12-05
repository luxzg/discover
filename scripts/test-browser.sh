#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
source "$ROOT/scripts/tool-env.sh"
cd "$ROOT"
case "${1:-}" in
  ''|--production) modes=(production) ;;
  --development) modes=(development) ;;
  --all) modes=(production development) ;;
  --artifact) modes=(artifact) ;;
  *) echo 'Usage: bash scripts/test-browser.sh [--production|--development|--all|--artifact]' >&2; exit 2 ;;
esac
[[ $# -le 1 ]] || exit 2
export PLAYWRIGHT_MODULE=${PLAYWRIGHT_MODULE:-$HOME/dev/playwright-tools/node_modules/playwright}
node scripts/browser-tools.cjs
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
for mode in "${modes[@]}"; do
  echo "==> Browser validation: $mode build, synthetic loopback services only"
  if [[ $mode == artifact ]]; then
    binary=${DISCOVER_TEST_BINARY:-}
    [[ $binary == /* && -x "$binary" ]] || { echo 'Release artifact must be an absolute executable path.' >&2; exit 1; }
  elif [[ $mode == production ]]; then
    bash scripts/build.sh
    binary="$ROOT/discover"
  else
    binary="$work/discover-dev"
    go build -mod=readonly -o "$binary" ./cmd/discover
  fi
  DISCOVER_TEST_BINARY="$binary" DISCOVER_BROWSER_MODE="$mode" node "$PLAYWRIGHT_MODULE/cli.js" test
done
