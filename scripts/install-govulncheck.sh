#!/usr/bin/env bash
# Operator-approved development tool install; no project or server mutation.
set -euo pipefail
ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
source "$ROOT/scripts/tool-env.sh"
cd "$ROOT"
tool=golang.org/x/vuln/cmd/govulncheck@v1.10.0
target="$HOME/sdk/govulncheck/bin"
usage() { echo 'Usage: ./scripts/install-govulncheck.sh [--install]'; }
if [[ $# == 0 ]]; then
  usage
  echo "Plan only: build $tool with the selected Go and install it in $target"
  go version
  exit 0
fi
if [[ $# != 1 || $1 != --install ]]; then usage >&2; exit 2; fi
for p in "$HOME/sdk" "${target%/bin}" "$target" "$target/govulncheck"; do
  if [[ -L "$p" ]]; then echo "Refusing symlink target: $p" >&2; exit 1; fi
done
if [[ ! -d "$HOME/sdk" || ${GOTOOLCHAIN:-} != local ]]; then
  echo 'Install a shared Go SDK first; refusing a toolchain download or fallback.' >&2
  exit 1
fi
echo "==> Installing $tool in $target using the shared Go SDK"
go version
mkdir -p -- "$target"
GOBIN="$target" go install "$tool"
go version -m "$target/govulncheck"
