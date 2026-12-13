#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
source "$ROOT/scripts/tool-env.sh"
cd "$ROOT"
usage() { echo 'Usage: ./scripts/security-check.sh [--binary|--npm-only|--release vMAJOR.MINOR[.PATCH]]' >&2; exit 2; }
case "${1:-}" in
  '') [[ $# == 0 ]] || usage ;;
  --binary|--npm-only) [[ $# == 1 ]] || usage ;;
  --release) [[ $# == 2 && $2 =~ ^v[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] || usage ;;
  *) usage ;;
esac
echo '==> Dated security check (requires external vulnerability/registry access)'
date '+%Y-%m-%d %H:%M %Z'
if [[ ${1:-} != --npm-only ]]; then
  shared_scanner="$HOME/sdk/govulncheck/bin/govulncheck"
  scanner=${GOVULNCHECK:-}
  if [[ -z "$scanner" ]]; then
    sdk=$(go env GOVERSION)
    [[ $sdk =~ ^go[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] || { echo 'Expected a stable Go SDK.' >&2; exit 1; }
    matched="$HOME/sdk/go-tools/$sdk/govulncheck"
    scanner=govulncheck
    if [[ -x "$shared_scanner" ]]; then scanner=$shared_scanner; fi
    if [[ -x "$matched" ]]; then scanner=$matched; fi
  fi
  command -v "$scanner" >/dev/null || {
    echo 'Install: ./scripts/install-govulncheck.sh --install' >&2
    exit 1
  }
  go version
  echo "Scanner path: $(command -v "$scanner")"
  if [[ ${1:-} == --release ]]; then
    dir="dist/$2"
    assets=(discover-linux-amd64 discover-linux-arm64)
    for file in dist "$dir" "$dir/SHA256SUMS" "$dir/${assets[0]}" "$dir/${assets[1]}"; do
      [[ ! -L "$file" ]] || { echo 'Refusing symlinked release inputs.' >&2; exit 1; }
    done
    cd "$dir"
    for file in SHA256SUMS "${assets[@]}"; do
      [[ -f "$file" ]] || { echo "Missing release file: $file" >&2; exit 1; }
    done
    # Hash only the fixed asset names, never paths provided by a manifest.
    sha256sum -- "${assets[@]}" | cmp - SHA256SUMS
    "$scanner" -version
    result=0
    for asset in "${assets[@]}"; do
      echo "==> $2: $asset"
      go version -m "$asset"
      "$scanner" -mode binary -show verbose "./$asset" || result=$?
    done
    exit "$result"
  fi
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
