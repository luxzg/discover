# Install Guide

## 1. Prerequisites

- Debian/Ubuntu server
- `sudo` access
- Linux x86-64 or ARM64, Bash, curl, CA certificates, `sqlite3`, and standard
  coreutils/util-linux tools. The updater also requires `ss` (iproute2) and
  root visibility of service process sockets and `/proc` on the host.
  Git and Go are only needed for a source build.
- Existing TLS cert/key files (Let’s Encrypt) if running HTTPS directly

### 1.1 Create dedicated service user

```bash
sudo apt update
sudo apt install curl ca-certificates sqlite3 iproute2
sudo useradd -m -s /bin/bash discover
sudo su - discover
```

### 1.2 Create application directory

```bash
mkdir -p ~/apps/discover
cd ~/apps/discover
```

## 2. Install a tagged release

For a **new install**, choose a tag from [GitHub Releases](https://github.com/luxzg/discover/releases).
Use the same tag in the installer URL and argument. Download and review the
script before running it, rather than piping a moving branch into Bash.
Keep running commands as user `discover` in the application directory:

```bash
curl -fsSLo install.sh https://raw.githubusercontent.com/luxzg/discover/v2.55/install.sh
less install.sh
bash install.sh v2.55
./discover --version
```

The installer selects Linux x86-64 or ARM64, verifies the asset against the
tag's `SHA256SUMS`, and installs only the binary. Git, Go, Node, and npm are
not needed. Checksums are hosted by the same publisher, not an independent
signature. For an existing installation use section 7 instead: the first-install
command deliberately refuses to overwrite a binary.

### Source build fallback

If you prefer building from source, install Git and a current patched Go
release using [go.dev](https://go.dev/dl/) (verify the published checksum
before extracting). Go 1.26.8 remains the module minimum. A service-user
SDK under `$HOME/sdk/goVERSION` is supported without system or profile changes.
Use a fresh directory as `discover`, not the live installation path:

```bash
git clone https://github.com/luxzg/discover.git discover-source
cd discover-source
git status
./scripts/build.sh
./discover --version
```

For a source-based first install into the normal systemd path, copy the resulting
binary into your empty application directory before creating the config.

## 3. Create Config

```bash
./discover -config config.json
```

The binary writes a default `config.json` and exits. Edit it before next start.
On later runs existing config is not overwritten.
Missing keys use in-memory defaults with a startup warning. Unknown keys and
null values fail validation; fix typos explicitly. `admin_bind_cidrs: []` explicitly
allows admin login from any IP, but still requires the admin secret. Invalid CIDRs
abort startup rather than accidentally widening access.

Default admin networks are loopback (`127.0.0.1/32`, `::1/128`), `192.168.0.0/16`
and `10.0.0.0/8`. Add your actual administrator access network to
`admin_bind_cidrs` if different. Public addresses, `172.16.0.0/12` and non-loopback
IPv6 are not allowed by default, regardless of correct credentials. Prefer a
narrow allowlist rather than `[]` for an internet-accessible service.

```bash
nano config.json
```

## 4. Configure

Example important keys:

```json
{
  "listen_address": ":8443",
  "enable_tls": true,
  "tls_cert_path": "/etc/letsencrypt/live/example.com/fullchain.pem",
  "tls_key_path": "/etc/letsencrypt/live/example.com/privkey.pem",
  "user_name": "discover",
  "user_secret": "replace-with-strong-random-user-secret",
  "admin_secret": "replace-with-strong-random-secret",
  "database_path": "discover.db",
  "daily_ingest_time": "07:30",
  "ingest_interval_minutes": 120,
  "feed_min_score": 1,
  "feed_max_age_days": 30,
  "feed_freshness_decay_days": 7,
  "score_evidence_window_hours": 36,
  "date_refresh_max_per_run": 40,
  "auto_hide_below_score": 1,
  "dedupe_title_key_chars": 50,
  "thumbnail_refresh_min_score": 60,
  "thumbnail_refresh_max_per_run": 40,
  "hide_rule_default_penalty": 10,
  "searxng_instances": ["http://localhost:8888"]
}
```

For local testing you can set `"enable_tls": false` and use `http://localhost:<port>`.

Since v2.29, missing `search_request_delay_seconds` and
`search_request_jitter_seconds` use 5 and 2 respectively. You need not edit an
older config to enable pacing; existing between-topic settings stay unchanged.
Optional tuning is documented in `USAGE.md`. Expect longer background ingestions,
not bursts of eight searches. Existing config is still never overwritten.

### 4.1 Add Missing Keys To An Existing Config

Missing-key warnings do not prevent startup: defaults are already used in memory.
To make the newer settings explicit, add only keys reported as missing. These are
the defaults introduced in v2.27/v2.29:

```json
  "date_refresh_max_per_run": 40,
  "feed_freshness_decay_days": 7,
  "feed_max_age_days": 30,
  "score_evidence_window_hours": 36,
  "search_request_delay_seconds": 5,
  "search_request_jitter_seconds": 2,
```

Insert the applicable lines immediately after the opening `{`, before existing
settings; the trailing comma separates them from the next setting. Do not add
duplicate keys or replace existing credentials, TLS paths or custom settings.
JSON key order does not matter. A saved Admin age limit overrides
`feed_max_age_days`; adding the JSON default does not reset that saved limit.

Validate the edited file as `discover` with the command in section 5, then restart
the service from an administrator account with `sudo systemctl restart discover`.
Verify the version, absence of missing-key warnings and next scheduled time.
In interval mode, restarting starts a new interval from startup; frequent updates
can therefore postpone the first automatic ingestion. No manual ingest or engine
check is required just because the configuration was edited.

## 5. Run Manually and Test

```bash
./discover --check-config -config config.json
./discover -config config.json
```

`--check-config` validates values and TLS key/certificate access without opening
or modifying SQLite, generating config, or contacting external services. Run it
as the service user. TLS certificate directory permissions must permit that user
to read the configured files; do not make the private key world-readable.

Test by opening local IP like:
```
http://192.168.1.2:8443/admin
```
Sign in with your `admin_secret`, then set up a single topic (enabled), click Add/Update, and once it is there click `Run Now` in the `Ingestion` section.
If ingestion finishes without error, continue to front end, eg. `http://192.168.1.2:8443/`, and sign in with `user_name` + `user_secret`.
If it works proceed setting up TLS, and systemd service (as root).

## 6. systemd Service

Create `/etc/systemd/system/discover.service` (as root):
`nano /etc/systemd/system/discover.service`

```ini
[Unit]
Description=Discover Personal Feed
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=discover
Group=discover
WorkingDirectory=/home/discover/apps/discover
ExecStart=/home/discover/apps/discover/discover -config /home/discover/apps/discover/config.json
Restart=on-failure
RestartSec=3
TimeoutStopSec=30
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=full
ProtectHome=false
ReadWritePaths=/home/discover/apps/discover

[Install]
WantedBy=multi-user.target
```

Then enable and start:

```bash
systemctl daemon-reload
systemctl enable --now discover.service
systemctl status discover.service
```

If you've setup DNS and TLS you should be able to read it now by visiting public URL like:
`https://discover-feed.example.org:8443/`

### 6.1 Diagnostics (journalctl)

Useful log checks for the running service:

```bash
# today's logs (from midnight)
journalctl -u discover --since today --no-pager

# Scheduled or manual run summaries without individual requests and pauses
journalctl -u discover --since yesterday --no-pager --grep='ingest: (finished in|thumbnail refresh|publication date refresh|ingest incomplete)|scheduler: next ingestion'

# specific date/time range
journalctl -u discover --since "2026-02-22 00:00:00" --until "2026-02-22 23:59:59" --no-pager

# last N lines
journalctl -u discover -n 200 --no-pager

# follow live logs
journalctl -u discover --since today -f
```

Rule-based hide jobs log `hide: completed in ...` or `hide: failed after ...`.
To isolate these from ingestion logs:

```bash
journalctl -u discover --since today --no-pager | grep 'hide:'
```

The browser acknowledges accepted jobs immediately; completion no longer depends
on an open browser request. A service restart cancels unfinished jobs, so verify
the rule/card state after deployment before retrying an interrupted action.

Retroactive dedupe similarly logs `dedupe: completed in ...` or `dedupe: failed
after ...`. Its Admin status survives page reloads, not service restarts. Ingest,
engine checks and dedupe share exclusion; due ingestion waits for dedupe. Accepted
work is canceled and awaited at shutdown before SQLite closes. No durable queue
or automatic retry is enabled.

## 7. Update Existing Installation

The preferred path deploys a specific GitHub Release without a server Go SDK
or Git checkout. It downloads and checks the candidate while the live
service runs, then takes a SQLite/config/binary backup and atomically
replaces the binary. There is no automatic database restore.

### 7.1 Source build fallback (build-only, run on server)

Run as `discover` user on the remote server:

```bash
cd /home/discover/apps/discover
./scripts/update_remote.sh
```

Notes:
- refuses a dirty working tree, pulls fast-forward only, and uses pinned Go modules
- writes `discover.next`, verifies build metadata and checks existing config/TLS
- does not replace the live binary or stop/restart the service
- use the local wrapper below for full deployment; do not run a service-user-writable script as root

### 7.2 Local wrapper to run remote update over SSH

From your local PC:

```bash
cd ~/dev/discover
git status --short
git pull --ff-only
# Review scripts/deploy.sh before granting it remote sudo privileges.
./scripts/run_remote_update.sh --release v2.55
```

Or provide values non-interactively:

```bash
./scripts/run_remote_update.sh --release v2.55 -ip 10.10.10.10 -user myusername
```

If arguments are not provided, the script prompts for remote host/IP and SSH
user. SSH asks for its authentication and sudo prompts through the allocated TTY.
Update the administrator's local checkout first. Resolve any local changes
before pulling; do not discard them automatically.
It sends the local, reviewed privileged orchestration over SSH (rather than
executing service-user-writable scripts as root), then:

1. Downloads and verifies the tagged candidate as `discover` while the current
   service remains running.
2. Checks the candidate checksum again in the protected snapshot and validates
   config and TLS access as `discover`.
3. Retains the previous binary and config in an access-restricted backup directory.
4. Stops the service and creates a SQLite `.backup` snapshot, including committed WAL data, then checks snapshot integrity.
5. Atomically replaces the binary and starts the service.
6. Requires an active systemd MainPID running the installed executable with a
   listening TCP socket on two successive checks (up to 180, one second apart).
   The standard service runs Discover directly, not through a wrapper.
7. After readiness, removes `discover.next` as the service user only if it still
   has the staged file identity and checksum. Rotates verified recovery points
   as described below. Cleanup and status/journal display errors only warn.

Download, checksum and config failures leave the running binary alone. Failures after stopping
attempt to restart the prior service; failures between swapping and readiness attempt to restore
the previous binary first. **No database is ever restored automatically.**

**Retention (release and source updates):** The updated administrator-side
script keeps the last two successful deployment snapshots per installation
under `/var/backups/discover/` by default. It records their names and SHA-256
checksums in a private `.discover-history-*` file keyed by app directory,
service name and user. Do not edit that file. Only after SQLite verification
and service readiness can a third success retire the oldest verified snapshot.
The updater checks contents and layout before removal, not folder timestamps.

Older untracked snapshots, failed updates, changed or unexpected files, manual
backups and SearXNG are outside rotation. These may need separate manual review;
check warnings and free space. Copy important recovery points off-host before
they rotate. Allow space for a new snapshot while the previous two still exist.
No new binary or service restart is needed to enable this policy: use the updated
administrator checkout on your next deployment.

Custom `BACKUP_ROOT` paths must have root-owned directories and ancestors without
group/other write access. Symlinks, `.`/`..` components and `/` are refused before
snapshot writes; the updater does not repair untrusted ownership/permissions.
Repeated/trailing separators are normalized. The default remains unchanged.
New backup parents are created root-owned with traversal-only access for other
users (0711), so the service account can check retained candidates without listing
snapshots. Existing permissions, including the backup root itself, are preserved.
If the service cannot traverse the path, deployment stops before downtime.
Use a dedicated trusted backup path rather than opening a private directory.
Build outputs that are symlinks or have multiple hard links are rejected rather
than followed. Installation and binary recovery use unique service-user temporary
files, not predictable recovery paths. Resolve any rejected local alias deliberately;
the updater never removes arbitrary user links or restores a database for you.
An active process check is not a full application health test: verify login/feed
and the new version after deployment.

Use the tag you intend to run. The server downloads the same architecture-specific
asset published by the build machine, so it cannot silently pick a different
Go compiler. After the wrapper finishes, verify the tag and commit in the startup
log and sign in to the feed and Admin. Omitting `--release` retains the source
build fallback and requires the original server checkout, Git and Go.

Permission model:
- remote SSH user needs sudo permission to run the deployment orchestration, including `runuser`, service control and backup operations
- remote SSH user does not need direct write access to `/home/discover/apps/discover`; build step is executed as `discover`
- privileged orchestration comes from your local administrator-controlled checkout; review it before running. Server-side build scripts, candidate inspection and SQLite backup commands run as `discover`, never root

### 7.3 Server-Only Alternative

Use a separate checkout owned by the administrator, not by the service account.
For example, in the administrator's home (choose a directory not used already):

```bash
git clone https://github.com/luxzg/discover.git ~/discover-deployer
cd ~/discover-deployer
git log -1
# Review scripts/deploy.sh before granting it root privileges.
sudo bash ./scripts/deploy.sh --release v2.55
```

If you changed config keys in a new release, review and update `config.json` before starting the service.

Keep the old checkout and Go SDK until a release update and normal use are
confirmed. Then inventory what is safe to remove separately. Keep the binary,
config, SQLite file and any WAL/SHM sidecars, TLS files, systemd unit and recovery
snapshots; never delete the live application directory to remove Git.

### 7.4 Upgrade Checks And Recovery

v2.55 requires no new config keys, schema migration or SearXNG changes. After
the next scheduled run check **Admin > Ingestion > Last run**. Publisher-only
warnings no longer set `last_error`; check the search, metadata and failure
counts separately. Compare several normal runs, not repeated manual refreshes.

v2.52 bundles a new SQLite engine. Use the normal backed-up update; no
separate SQLite CLI upgrade or application schema/config change is required.
Confirm the service, signed-in feed, and Admin afterward. Node/npm are not
needed on the server. Installing a Go SDK alone does not update the service;
only the source-build fallback uses the server's selected compiler.

For v2.51 use the normal backed-up update. At first startup Discover reindexes
the last 45 days of candidate headlines before serving HTTP, in small resumable
batches. On a large database, follow `journalctl -u discover -f` and wait for
`coverage: recent headline index ready` and the usual version/listener log. No re-ingestion, config
edit, AI runtime or SearXNG change is required. After login, compare Standard
and Grouped before advancing. An empty Related coverage list is not a failed
migration: only confident matches are combined.

- v2.48 completes the November audit remediation (see REMEDIATION.md). No new
  config keys, schema migration, score reset or manual re-ingestion is required
  when upgrading from v2.31. Use a supported patched compiler on the server;
  1.26.10 was selected and validated locally on November 6, not installed remotely.
  After the normal wrapper finishes, verify v2.48 in service logs and both UIs,
  sign in again, try an editor save and a card action, and check that retroactive
  dedupe reports acceptance/progress/completion if you choose to run it. It shares
  exclusion with ingestion/engine checks. No extra live engine probe is required
  just to validate deployment. Existing dates/exposure history are not guessed or
  backfilled from unrelated metadata; future dates use stricter scope checks.
- v2.27 adds immutable `first_seen_at` recovered from existing `created_at`,
  separate archive/metadata timestamps, a default 36-hour evidence window and
  a 30-day feed age limit. Existing config is never rewritten; missing keys use
  defaults. Scores and deliberate actions are preserved. The normal deployment
  backup runs before the schema migration. No manual DB edits are needed.
- In Admin, Article Age accepts 90 (or another whole day count) for experiments;
  Preview before Apply Limit And Archive. This also saves the active feed age
  limit. Increasing it restores qualifying age archives. Read history and
  explicit hides are preserved. Date metadata enrichment runs during ingestion;
  inspect `publication date refresh` and `age archive` messages in the journal.
- Expand Reading By Domain and generate its report on demand. Confirm that a
  deliberately hidden article is not also counted as a positive hint.
- v2.28 Preview includes both archive and restore counts. Restoring removes age
  marks, not other filters or freshness ranking: a high raw-score restored item
  can appear on a later feed page. Reports merge main domains and show at most
  200 with two or more positive reads; Hidden and Shown use the documented
  deliberate-hide and recorded-exposure definitions, not automatic dislikes.
- v2.27 rollback to an older binary ignores the new age/archive fields and may
  show the old backlog again. It does not require restoring a database, but an
  old binary can resume its former scoring behavior. Older strict config parsers
  reject the new JSON keys: use a reviewed config compatible with that binary if
  rolling back. Never restore data merely to undo an age limit: increase the
  limit in Admin instead.
- v2.26 upgrades the SQLite engine bundled in Discover from 3.50.4 to 3.53.4.
  Use the same update script and existing `discover.db`; no export/import,
  database conversion, re-ingestion, config change or system SQLite upgrade is
  required. Existing deployment backups remain part of the normal update.
- When upgrading from before v2.23, the first start migrates derived URL/title keys, score baselines and timestamp representations. Large databases can take longer to start. Do not interrupt startup just because the feed is not immediately reachable.
- Existing scores remain the baseline; repeated identical results stop increasing them. Review your score thresholds only after observing new results.
- Old hidden decisions remain hidden; known automatic duplicate hides are tracked separately going forward.
- Restart invalidates in-memory sessions: log in again to feed/admin.
- Verify displayed version, publication dates where known, Other sources, rule edits and one manual ingestion.

```bash
journalctl -u discover --since today -n 100 --no-pager
```

Before any manual database restore, stop the service and retain a new snapshot
of its current state. A restore discards newer actions/articles and requires an
explicit operator decision; do not copy a database over a running service or
mix a restored DB with stale WAL/SHM sidecars. Keep the matching previous binary
and config alongside its backup. Diagnose failures before choosing a rollback.

For an independent live SQLite backup, use the administrator-owned checkout
from section 7.3, not scripts writable by the service account:

```bash
cd ~/discover-deployer
sudo bash ./scripts/backup-database.sh --database /home/discover/apps/discover/discover.db --backup-dir /var/backups/discover --owner root
```

Use the actual `database_path` if customized. Do not back up only the `.db` file
with ordinary `cp` while the service is running; committed data may be in WAL.
The standalone helper keeps snapshots owned by the executing user; it does not
transfer ownership. Root backups require a root-owned destination and ancestors
without group/other write access. Copying a backup to another account is a
separate deliberate administrator action.

### 7.5 Updating The Separate SearXNG Service

Discover deployment does not upgrade SearXNG. Use the administrator-owned
checkout from section 7.3, and follow `SEARXNG.md` section **Update The Existing
Source/Pyenv Installation**. Run `sudo bash scripts/searxng-update.sh --check`
first, then `--apply` only after reviewing its effects. Never run that sudo
script from the service-owned Discover checkout. Settings/unit/base Python stay
unchanged; candidate/previous source and environments are retained for recovery.
No upstream search probes are required by default. Updating engine adapters or
pacing Discover cannot guarantee removal of upstream CAPTCHA/rate limits.
After deployment, Admin shows the next scheduled ingestion. Its **Check Search
Engines** action performs a small explicit, paced diagnostic instead of requiring
SSH/jq; see `USAGE.md`. It does not ingest articles or run automatically on login.

## 8. Uninstall

If you want to remove Discover completely:

```bash
sudo systemctl stop discover
sudo systemctl disable discover
sudo rm -f /etc/systemd/system/discover.service
sudo systemctl daemon-reload
sudo systemctl reset-failed
```

Optional data cleanup (permanent):

```bash
sudo rm -rf /home/discover/apps/discover
sudo userdel -r discover
```

If you want to keep article/history data, use the backup command above and copy
the snapshot/config outside the app directory before cleanup. Deployment snapshots
under `/var/backups/discover` are retained separately. TLS material and SearXNG are separate;
see `SEARXNG.md` before removing that service.
