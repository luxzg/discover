#!/usr/bin/env bash
set -euo pipefail
# Privileged orchestrator: execute ONLY from an administrator-controlled copy.
# The SSH wrapper sends its local reviewed copy, not the service user's checkout.
APP_DIR=${APP_DIR:-/home/discover/apps/discover}
SERVICE_USER=${SERVICE_USER:-discover}
SERVICE_NAME=${SERVICE_NAME:-discover}
release=
case ${1:-} in
  '') [[ $# == 0 ]] || exit 2 ;;
  --release)
    if [[ $# != 2 || ! $2 =~ ^v[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then
      echo 'Usage: bash scripts/deploy.sh [--release vMAJOR.MINOR[.PATCH]]' >&2
      exit 2
    fi
    release=$2
    ;;
  *) echo 'Usage: bash scripts/deploy.sh [--release vMAJOR.MINOR[.PATCH]]' >&2; exit 2 ;;
esac
[[ $(id -u) == 0 ]] || { echo 'Run this script with sudo.' >&2; exit 1; }
service_uid=$(id -u -- "$SERVICE_USER")
[[ $service_uid =~ ^[1-9][0-9]*$ ]] || { echo 'Discover must run as an unprivileged service user.' >&2; exit 1; }
[[ "$APP_DIR" == /* ]] || { echo 'APP_DIR must be absolute.' >&2; exit 1; }
cd "$APP_DIR"
exec 9>/run/lock/discover-deploy.lock
flock -n 9 || { echo 'Another deployment is running.' >&2; exit 1; }
service() { runuser -u "$SERVICE_USER" -- "$@"; }
command -v ss >/dev/null || { echo 'Install iproute2 (ss) before deploying.' >&2; exit 1; }
wait_ready() {
  # Type=simple reports active before database preparation or TCP bind. Discover
  # has one TCP listener. Verify both the process image and its listening socket.
  local pid previous='' sockets attempt
  for ((attempt=0; attempt<180; attempt++)); do
    systemctl is-active --quiet "$SERVICE_NAME" || return 1
    pid=$(systemctl show --property=MainPID --value "$SERVICE_NAME") || return 1
    if [[ $pid =~ ^[1-9][0-9]*$ && /proc/$pid/exe -ef "$APP_DIR/discover" ]]; then
      sockets=$(ss -H -ltnp) || return 1
      if [[ $sockets == *"pid=$pid,"* ]]; then
        if [[ $previous == "$pid" ]]; then return 0; fi
        previous=$pid
      else
        previous=''
      fi
    else
      previous=''
    fi
    sleep 1
  done
  return 1
}
install_binary() {
  # Never copy through predictable service-owned candidate/recovery aliases.
  local staged
  staged=$(service mktemp "$APP_DIR/.discover-install.XXXXXXXX")
  if ! service cp -- "$1" "$staged"; then
    service rm -f -- "$staged"
    return 1
  fi
  if ! service chmod 0755 "$staged"; then
    service rm -f -- "$staged"
    return 1
  fi
  if ! service mv -fT -- "$staged" "$APP_DIR/discover"; then
    service rm -f -- "$staged"
    return 1
  fi
}
remove_staged() {
  # Never remove a different build left by another staging operation.
  [[ -f ./discover.next && ! -L ./discover.next ]] || return 1
  local digest
  digest=$(service sha256sum -- ./discover.next) || return 1
  [[ ${digest%% *} == "${actual%% *}" ]] || return 1
  [[ $(service stat -c '%d:%i' -- ./discover.next) == "$staged_id" ]] || return 1
  service rm -- ./discover.next
}

# Only recognize the exact layout produced here. Unexpected files (including
# hidden files), links, or changed content disqualify a snapshot from removal.
snapshot_digest() (
  local file digest
  local -a entries
  trusted_backup_dir "$1" || exit 1
  cd -- "$1" || exit 1
  trusted_backup_dir data || exit 1
  shopt -s dotglob nullglob
  entries=(*)
  (( ${#entries[@]} == 4 )) || exit 1
  entries=(data/*)
  (( ${#entries[@]} == 1 )) || exit 1
  set -- candidate discover.previous config.json data/discover.sqlite3
  for file in "$@"; do
    [[ -f "$file" && -s "$file" && ! -L "$file" && $(stat -c %h -- "$file") == 1 ]] || exit 1
  done
  digest=$(sha256sum -- "$@" | sha256sum) || exit 1
  printf '%s\n' "${digest%% *}"
)

rotate_snapshots() {
  # The deployment lock serializes this two-entry, newest-first history. Never
  # infer success or age by scanning directory names or modification times.
  local scope ledger temp entry name digest prior='' old='' current=${snapshot##*/}
  local -a history=() keep
  scope=$(printf '%s\0' "$APP_DIR" "$SERVICE_NAME" "$SERVICE_USER" | sha256sum) || return 1
  ledger="$backup_root/.discover-history-${scope%% *}"
  if [[ -e "$ledger" || -L "$ledger" ]]; then
    [[ -f "$ledger" && ! -L "$ledger" && $(stat -c %u -- "$ledger") == 0 ]] || return 1
    [[ $(stat -c '%a:%h' -- "$ledger") == 600:1 ]] || return 1
    mapfile -t history < "$ledger" || return 1
    (( ${#history[@]} == 1 || ${#history[@]} == 2 )) || return 1
  fi
  [[ -d "$snapshot/data" && ! -L "$snapshot/data" ]] || return 1
  chown -h root -- "$snapshot/data" || return 1
  digest=$(snapshot_digest "$snapshot") || return 1
  keep=("$current $digest")
  for entry in "${history[@]}"; do
    [[ "$entry" =~ ^release-[a-zA-Z0-9]{8}\ [a-f0-9]{64}$ ]] || return 1
    name=${entry%% *}
    [[ "$name" != "$current" && "$name" != "$prior" ]] || return 1
    prior=$name
    if ! digest=$(snapshot_digest "$backup_root/$name") || [[ "$digest" != "${entry#* }" ]]; then
      echo "Warning: snapshot $name missing or changed; leaving it for manual review." >&2
      continue
    fi
    if (( ${#keep[@]} < 2 )); then keep+=("$entry"); else old="$backup_root/$name"; fi
  done
  # Publish the two recovery points first. An interruption can leave an extra
  # snapshot, never a history that directs a later run to delete its own backup.
  temp=$(mktemp "$ledger.XXXXXXXX") || return 1
  if ! printf '%s\n' "${keep[@]}" > "$temp" || ! mv -fT -- "$temp" "$ledger"; then
    rm -f -- "$temp"
    return 1
  fi
  if [[ -n "$old" ]]; then
    rm -- "$old/data/discover.sqlite3" "$old/config.json" "$old/discover.previous" "$old/candidate" || return 1
    rmdir -- "$old/data" "$old" || return 1
    echo "==> Retired verified snapshot ${old##*/}; kept the latest two"
  fi
}

echo
if [[ -n "$release" ]]; then
  echo "==> Downloading and verifying $release as service user; service stays running"
  # The tagged installer is never interpreted by root and does not need a Git checkout.
  expected=$(service bash -s -- "$release" <<'STAGE'
    set -euo pipefail
    umask 077
    work=$(mktemp -d .discover-download.XXXXXXXX)
    trap 'rm -rf -- "$work"' EXIT
    curl -q --proto "=https" --proto-redir "=https" --fail --silent --show-error --location \
      --connect-timeout 10 --max-time 60 --max-filesize 65536 --output "$work/install.sh" \
      "https://raw.githubusercontent.com/luxzg/discover/$1/install.sh"
    bash "$work/install.sh" --stage "$1"
STAGE
  )
  [[ $expected =~ ^[a-f0-9]{64}$ ]] || { echo 'No verified release checksum received.' >&2; exit 1; }
else
  echo '==> Building and checking candidate as service user; service stays running'
  service git -C "$APP_DIR" pull --ff-only
  service env APP_DIR="$APP_DIR" bash "$APP_DIR/scripts/update_remote.sh"
fi
echo
echo '==> Retaining candidate, previous binary and config in a root-owned snapshot'
backup_root=${BACKUP_ROOT:-/var/backups/discover}
[[ "$backup_root" == /* && "$backup_root" != *"'"* && "$backup_root" != *$'\n'* && "$backup_root" != *$'\r'* ]] || { echo 'Invalid backup root.' >&2; exit 1; }
# Inspect the original components: realpath would conceal symlink traversal.
IFS=/ read -r -a backup_parts <<< "$backup_root"
backup_root=''
for part in "${backup_parts[@]}"; do
  [[ -n "$part" ]] || continue
  [[ "$part" != . && "$part" != .. ]] || { echo 'Backup path must use trusted explicit directory names.' >&2; exit 1; }
  backup_root+="/$part"
done
[[ -n "$backup_root" ]] || { echo 'Backup root cannot be the filesystem root.' >&2; exit 1; }
trusted_backup_dir() {
  local mode uid
  [[ -d "$1" && ! -L "$1" ]] || { echo 'Backup ancestry must be trusted directories, not symlinks.' >&2; return 1; }
  uid=$(stat -c %u -- "$1")
  mode=$(stat -c %a -- "$1")
  if [[ "$uid" != 0 || ! "$mode" =~ ^[0-7]{3,4}$ ]] || (( (8#$mode & 0022) != 0 )); then
    echo 'Backup ancestry must be root-owned without group/other write access.' >&2; return 1
  fi
}
trusted_backup_dir /
prefix=''
for part in "${backup_parts[@]}"; do
  [[ -n "$part" ]] || continue
  prefix+="/$part"
  [[ ! -L "$prefix" ]] || { echo 'Backup ancestry must not contain symlinks.' >&2; exit 1; }
  if [[ -e "$prefix" ]]; then trusted_backup_dir "$prefix"; fi
done
umask 077
prefix=''
for part in "${backup_parts[@]}"; do
  [[ -n "$part" ]] || continue
  prefix+="/$part"
  # New parents need traversal for candidate checks, never directory listing.
  # Do not widen any pre-existing ancestor's permissions.
  if [[ ! -e "$prefix" ]]; then mkdir -m 0711 -- "$prefix"; fi
  trusted_backup_dir "$prefix"
done
# Never relax an existing backup directory, even temporarily.
service test -x "$backup_root" || { echo 'Backup root is not traversable by the service; choose a dedicated path.' >&2; exit 1; }
snapshot=$(mktemp -d "$backup_root/release-XXXXXXXX")
trap 'chmod 0700 "$snapshot"' EXIT
chmod 0711 "$snapshot"
[[ -f ./discover.next && ! -L ./discover.next ]] || { echo 'Expected a regular staged binary.' >&2; exit 1; }
staged_id=$(service stat -c '%d:%i' -- ./discover.next)
service cat ./discover.next > "$snapshot/candidate"
actual=$(sha256sum -- "$snapshot/candidate")
if [[ -n "$release" ]]; then
  [[ ${actual%% *} == "$expected" ]] || { echo 'Candidate changed after verification; live service unchanged.' >&2; exit 1; }
fi
service cat ./discover > "$snapshot/discover.previous"
service cat ./config.json > "$snapshot/config.json"
chmod 0755 "$snapshot/candidate" "$snapshot/discover.previous"
service "$snapshot/candidate" --check-config -config "$APP_DIR/config.json"
database=$(service "$snapshot/candidate" --database-path -config "$APP_DIR/config.json")
[[ "$database" == /* ]] || database="$APP_DIR/$database"
command -v sqlite3 >/dev/null || { echo 'Install sqlite3 before deploying.' >&2; exit 1; }
[[ -f "$database" ]] || { echo 'Configured database does not exist; use first-install instructions.' >&2; exit 1; }
mkdir "$snapshot/data"
chown "$SERVICE_USER" "$snapshot/data"
was_active=0
if systemctl is-active --quiet "$SERVICE_NAME"; then was_active=1; fi
stopped=0
swapped=0
recover() {
  code=$?
  trap - EXIT
  if [[ $code != 0 && $stopped == 1 ]]; then
    echo
    echo '==> Deployment failed; recovering previous binary (database is NOT restored)' >&2
    if [[ $swapped == 1 ]]; then
      systemctl stop "$SERVICE_NAME" || true
      install_binary "$snapshot/discover.previous"
    fi
    if [[ $was_active == 1 ]]; then systemctl start "$SERVICE_NAME" || true; fi
  fi
  chmod 0700 "$snapshot"
  exit "$code"
}
trap recover EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
echo
echo '==> Stopping service for consistent backup and atomic binary replacement'
stopped=1
systemctl stop "$SERVICE_NAME"
echo
echo '==> Backing up SQLite, including committed WAL data'
service sqlite3 -batch -bail -readonly "$database" '.timeout 10000' ".backup '$snapshot/data/discover.sqlite3'"
# Only the completed, standalone backup is immutable, never the live database.
# Avoid creating SQLite WAL/SHM sidecars in the recovery directory.
integrity=$(cd -- "$snapshot/data" && service sqlite3 -batch -bail -readonly 'file:discover.sqlite3?immutable=1' 'PRAGMA quick_check;')
[[ "$integrity" == ok ]] || { echo 'Backup integrity check failed; snapshot retained.' >&2; exit 1; }
echo
echo '==> Installing candidate and starting service'
install_binary "$snapshot/candidate"
swapped=1
systemctl start "$SERVICE_NAME"
echo '==> Waiting for the installed service to listen (up to 180 checks)'
wait_ready || { echo 'Service readiness check failed.' >&2; exit 1; }
stopped=0
chmod 0700 "$snapshot"
trap - EXIT
echo
echo '==> Cleaning up staged binary and retaining two verified deployments'
remove_staged || echo 'Warning: discover.next changed or could not be removed; check staging.' >&2
rotate_snapshots || echo 'Warning: snapshot rotation incomplete; review the backup directory.' >&2
echo
echo '==> Installed version and service status'
service ./discover --version || echo 'Warning: version display failed.' >&2
systemctl status "$SERVICE_NAME" --no-pager -n 25 || echo 'Warning: status display failed.' >&2
journalctl -u "$SERVICE_NAME" -n 50 --no-pager || echo 'Warning: journal display failed.' >&2
echo
echo "==> Deployment complete; recovery files retained at $snapshot"
