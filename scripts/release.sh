#!/usr/bin/env bash
# Build, verify and publish official Linux assets from a clean commit.
set -euo pipefail
ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
usage() { echo 'Usage: ./scripts/release.sh [--build|--publish|--check-public]'; }
die() { echo "Discover release: $*" >&2; exit 1; }
case ${1:-} in ''|-h|--help) usage; exit 0 ;; --build|--publish|--check-public) ;; *) usage >&2; exit 2 ;; esac
[[ $# == 1 ]] || { usage >&2; exit 2; }
source "$ROOT/scripts/tool-env.sh"
version=$(sed -nE 's/^[[:space:]]*Version = "(v[0-9]+\.[0-9]+(\.[0-9]+)?)"$/\1/p' internal/buildinfo/buildinfo.go)
[[ $version =~ ^v[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] || die 'no valid buildinfo version'
[[ -z $(git status --porcelain) ]] || die 'commit the intended source before making a release'
commit=$(git rev-parse --verify HEAD)
repo=luxzg/discover
out="$ROOT/dist/$version"
assets=(discover-linux-amd64 discover-linux-arm64)
verify() {
  local dir=$1
  cmp -s "$dir/SHA256SUMS" <(cd "$dir" && sha256sum -- "${assets[@]}") ||
    die 'bundled checksums do not match the release assets'
  local asset metadata headers
  for asset in "${assets[@]}"; do
    metadata=$(go version -m "$dir/$asset")
    [[ $metadata == *"vcs.revision=$commit"* && $metadata == *"vcs.modified=false"* &&
       $metadata == *"GOOS=linux"* && $metadata == *"GOARCH=${asset##*-}"* &&
       $metadata == *"CGO_ENABLED=0"* ]] || die "unexpected build metadata for $asset"
    headers=$(readelf -l -- "$dir/$asset")
    [[ $headers != *INTERP* ]] || die "$asset needs a dynamic loader"
  done
}
case $(uname -m) in x86_64) native=amd64 ;; aarch64|arm64) native=arm64 ;; *) native= ;; esac
case $1 in
  --build)
    [[ ! -e "$out" && ! -L "$out" && ! -L "$ROOT/dist" ]] || die 'release output already exists or is a symlink; never overwrite it'
    mkdir -p -- "$ROOT/dist"
    work=$(mktemp -d "$ROOT/.discover-release.XXXXXXXX")
    trap 'rm -rf -- "$work"' EXIT
    trap 'exit 130' INT
    trap 'exit 143' TERM
    export GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 GOOS=linux GOAMD64=v1 GOARM64=v8.0
    unset GOROOT GOFLAGS GOEXPERIMENT
    go version
    built_at=$(date -u +%Y-%m-%dT%H:%M:%SZ)
    for asset in "${assets[@]}"; do
      GOARCH=${asset##*-} go build -mod=readonly -trimpath \
        -ldflags "-X discover/internal/buildinfo.Commit=$commit -X discover/internal/buildinfo.BuildTime=$built_at" \
        -o "$work/$asset" ./cmd/discover
    done
    (cd "$work" && sha256sum -- "${assets[@]}" > SHA256SUMS)
    verify "$work"
    if [[ $(uname -s) == Linux && -n "$native" ]]; then
      DISCOVER_TEST_BINARY="$work/discover-linux-$native" node --test tests/cli.smoke.cjs
    else
      die 'release validation requires a supported Linux host for native smoke checks'
    fi
    # Test the exact native artifact, not a separately compiled binary.
    DISCOVER_TEST_BINARY="$work/discover-linux-$native" bash scripts/test-browser.sh --artifact
    mv -nT -- "$work" "$out"
    [[ ! -d "$work" ]] || die 'another build already produced this release'
    printf 'Release %s built from %s in %s\n' "$version" "$commit" "$out"
    ;;
  --publish)
    verify "$out"
    case $(git remote get-url origin) in
      git@github.com:luxzg/discover.git|https://github.com/luxzg/discover.git) ;;
      *) die 'origin is not the official Discover GitHub repository' ;;
    esac
    remote=$(git ls-remote --exit-code origin refs/heads/main)
    [[ ${remote%%$'\t'*} == "$commit" ]] || die 'push this exact commit to origin/main first'
    command -v gh >/dev/null || die 'install and authenticate GitHub CLI first'
    export GH_PROMPT_DISABLED=1
    git push origin "$commit:refs/tags/$version"
    gh release create "$version" "$out/${assets[0]}" "$out/${assets[1]}" "$out/SHA256SUMS" \
      --repo "$repo" --verify-tag --title "Discover $version" --generate-notes
    ;;
  --check-public)
    [[ $(uname -s) == Linux && -n "$native" ]] || die 'public install check requires supported Linux'
    verify "$out"
    work=$(mktemp -d)
    trap 'rm -rf -- "$work"' EXIT
    trap 'exit 130' INT
    trap 'exit 143' TERM
    curl -q --proto '=https' --proto-redir '=https' -fsSL --connect-timeout 10 \
      --max-time 60 --max-filesize 65536 -o "$work/install.sh" \
      "https://raw.githubusercontent.com/$repo/$version/install.sh"
    cmp -s install.sh "$work/install.sh" || die 'public installer differs from the checked-out release'
    mkdir "$work/assets"
    for asset in "${assets[@]}" SHA256SUMS; do
      curl -q --proto '=https' --proto-redir '=https' -fsSL --connect-timeout 10 \
        --max-time 180 --max-filesize 67108864 -o "$work/assets/$asset" \
        "https://github.com/$repo/releases/download/$version/$asset"
      cmp -s "$work/assets/$asset" "$out/$asset" || die "public asset differs: $asset"
    done
    mkdir "$work/app"
    (
      cd "$work/app"
      bash "$work/install.sh" "$version"
      cmp -s discover "$out/discover-linux-$native" || die 'public first install differs from local release'
      bash "$work/install.sh" --stage "$version"
      cmp -s discover.next discover || die 'update candidate differs from the first install'
      ./discover --version
    )
    ;;
esac
