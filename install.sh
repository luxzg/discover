#!/usr/bin/env bash
# Install a tagged Discover binary as the account that will run it.
set -euo pipefail
usage() { echo 'Usage: bash install.sh [--stage] vMAJOR.MINOR[.PATCH]'; }
die() { echo "Discover install: $*" >&2; exit 1; }
case ${1:-} in ''|-h|--help) usage; exit 0 ;; esac
target=discover
if [[ $1 == --stage ]]; then target=discover.next; shift; fi
[[ $# == 1 && $1 =~ ^v[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] || { usage >&2; exit 2; }
tag=$1
[[ $(id -u) != 0 ]] || die 'run as the unprivileged service user, not root'
case "$(uname -s):$(uname -m)" in
  Linux:x86_64) asset=discover-linux-amd64 ;;
  Linux:aarch64|Linux:arm64) asset=discover-linux-arm64 ;;
  *) die 'release binaries are available for Linux x86-64 and ARM64' ;;
esac
[[ ! -L "$target" ]] || die "refusing symlink target $target"
if [[ -e "$target" ]]; then
  [[ $target == discover.next && -f "$target" && $(stat -c %h -- "$target") == 1 ]] ||
    die "$target already exists; use the backed-up updater for an installed service"
fi

umask 077
work=$(mktemp -d .discover-download.XXXXXXXX)
trap 'rm -rf -- "$work"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
base="https://github.com/luxzg/discover/releases/download/$tag"
fetch() {
  curl -q --proto '=https' --proto-redir '=https' --fail --silent --show-error --location \
    --connect-timeout 10 --max-time 180 --max-filesize "$3" --output "$2" "$base/$1"
}
echo "==> Downloading $tag for $asset" >&2
fetch SHA256SUMS "$work/SHA256SUMS" 65536
if ! expected=$(awk -v asset="$asset" '$2 == asset { print $1; ++n } END { if (n != 1) exit 1 }' "$work/SHA256SUMS"); then
  die 'checksum manifest must contain exactly one entry for this platform'
fi
[[ $expected =~ ^[a-f0-9]{64}$ ]] || die 'invalid SHA-256 in manifest'
fetch "$asset" "$work/discover" 67108864
actual=$(sha256sum -- "$work/discover")
[[ ${actual%% *} == "$expected" ]] || die 'binary checksum does not match; nothing installed'
chmod 0755 "$work/discover"
version=$(timeout 10 "$work/discover" --version)
[[ $version == "$tag (commit="* ]] || die "binary did not report $tag; nothing installed"
if [[ $target == discover.next ]]; then
  mv -fT -- "$work/discover" "$target"
  # Bind the privileged updater's protected snapshot to these verified bytes.
  printf '%s\n' "$expected"
else
  # Atomic, no clobber even if another first install races us.
  ln -T -- "$work/discover" "$target"
  printf 'Installed %s in %s\n' "$version" "$PWD"
fi
