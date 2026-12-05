#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
source "$ROOT/scripts/tool-env.sh"
cd "$ROOT"
case "${1:-}" in
  ''|--binary|--npm-only) ;;
  *) echo 'Usage: bash scripts/security-check.sh [--binary|--npm-only]' >&2; exit 2 ;;
esac
[[ $# -le 1 ]] || exit 2
echo '==> Dated security check (requires external vulnerability/registry access)'
date '+%Y-%m-%d %H:%M %Z'
if [[ ${1:-} != --npm-only ]]; then
  shared_scanner="$HOME/sdk/govulncheck/bin/govulncheck"
  scanner=${GOVULNCHECK:-}
  if [[ -z "$scanner" ]]; then
    scanner=govulncheck
    if [[ -x "$shared_scanner" ]]; then scanner=$shared_scanner; fi
  fi
  command -v "$scanner" >/dev/null || {
    echo 'Install: ./scripts/install-govulncheck.sh --install' >&2
    exit 1
  }
  go version
  "$scanner" -version
  echo '==> Go source reachability, including uncalled advisory details'
  "$scanner" -show verbose ./...
  if [[ ${1:-} == --binary ]]; then
    [[ -x ./discover ]] || { echo 'Build discover before a binary scan.' >&2; exit 1; }
    echo '==> Built binary metadata and vulnerability scan'
    go version -m ./discover
    "$scanner" -mode binary -show verbose ./discover
  fi
fi
node --version
npm --version
echo '==> npm audit, including development dependencies'
npm audit --include=dev
echo '==> Shared Playwright installation audit (read-only; managed by operator)'
playwright_module=${PLAYWRIGHT_MODULE:-$HOME/dev/playwright-tools/node_modules/playwright}
tool_root=$(dirname -- "$(dirname -- "$playwright_module")")
[[ -f "$tool_root/package-lock.json" ]] || { echo 'Shared tooling lockfile unavailable; audit not completed.' >&2; exit 1; }
npm --prefix "$tool_root" audit --include=dev
