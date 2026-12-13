# Discover (Self-Hosted Personal Feed)

Official project home: https://github.com/luxzg/discover

Discover is a single-binary Go application that builds a personal, Discover-like feed by ingesting fresh search results from SearXNG instances, ranking/deduplicating them in SQLite, and serving a mobile-first web UI.

## Goals

- Replace Google Discover-style daily reading with a private self-hosted service
- Use SearXNG JSON endpoints (self-hosted/local by default, swappable instances)
- Keep deployment simple: one Go binary + one JSON config + SQLite file
- Provide `/admin` management for topic queries and negative rules

## Current Status

**2026-12-13:** v2.54 maintenance updates the Go dependency, login limits,
background polling, search warnings, date validation, archive consistency and
deployment readiness. See [maintenance checks](MAINTENANCE.md) and
[release instructions](INSTALL.md). The operator confirmed v2.54 login on
both pages and grouped coverage. Scheduled ingestion still needs checking.
The Grouped field trial remains open;
no matching rules changed. The closed November audit is in `REMEDIATION.md`.

This is a single-reader/shared-feed service, not a multi-user tenant system.
Feed and Admin credentials separate privileges, not personal libraries; actions
and rules affect the shared database. Automatic domain learning is not enabled.

### Development Continuation / Last Working Context (2026-11-13)

- **Last worked on:** October 5's v2.27-v2.31 freshness improvements: immutable
  first-seen/36-hour scoring window, reversible age archives, date enrichment and
  domain reports; then gentler searches, the SearXNG updater and Admin diagnostics.
- **Where we stopped:** Fresher cards/reports and v2.31 were operator-confirmed;
  some engines worked, others stayed blocked; scheduled-ingest feedback was pending.
  At this November 13 checkpoint the v2.48 remediation was locally complete,
  but deployment was not yet confirmed. See Current Status for newer evidence.
- **Intended next steps:** Confirm live version; review normal reading, scheduled
  ingest and date coverage; then consider engine backoff and bounded Google/Yahoo
  News trials. Fuzzy grouping/domain learning stay later ideas. See `TODO.md` and
  October 5's `CHANGELOG.md`; these experiments are not approved next builds.

## Features

- Standalone `net/http` server (no reverse proxy required)
- HTTPS via cert/key paths from config (or HTTP for local testing)
- Feed access protected by user login session (`user_name` + `user_secret`)
- SQLite persistence with `modernc.org/sqlite` (pure Go, no CGO)
- Embedded frontend assets in the binary
- Configurable scheduler:
  - interval mode (`ingest_interval_minutes`, default 120)
  - daily wall-clock mode (`daily_ingest_time`) when interval is disabled
- Manual ingest trigger in admin UI
- Admin next-run schedule and on-demand, paced search-engine diagnostic report
- Background retroactive unread dedupe in Admin with immediate acceptance and reconnect-safe status
- URL normalization + hash dedup
- Conservative story groups with one highest-score unread card and expandable other sources
- Optional Grouped view combines differently worded coverage of the same event before pagination; Standard keeps existing behavior
- Ingest-time title dedupe preserves handled history without letting automatic duplicate hides suppress the retained story
- Persistent dedupe counter:
  - stores cumulative hidden-duplicate total in DB and shows it in admin status
- Stable per-topic evidence scoring with reversible negative-rule effects; repeated identical results no longer inflate scores
- Background Hide This/Hide Domain actions with immediate acceptance and visible completion progress
- Publication dates recovered from search results or bounded publisher metadata fetches; unknown dates are clearly labeled First seen
- Immutable first-seen clocks and a 36-hour search-evidence scoring window
- Configurable feed age limit (30 days by default), reversible admin archiving and freshness-adjusted ordering
- On-demand admin reading report grouped by main domain (2+ positive reads, up to 200); deliberate hides override positive hints
- State model: `unread`, `seen`, `useful`, `hidden`, `read`
- Batch behavior: current batch can be marked `seen` when fetching next
- Optional auto-hide for low-score unread items via `auto_hide_below_score`
- Retention culling for old low-value items outside the reversible age archive

## Install

For Linux x86-64 or ARM64, use a tagged binary from
[GitHub Releases](https://github.com/luxzg/discover/releases). Follow
`INSTALL.md` for the reviewed installer, config, and systemd service. No Go,
Git, Node, or npm is needed on the server for binary installs and updates.

## Build from Source

Requires Git, Bash, standard Linux utilities and Go 1.26.8 or newer. That is the
module minimum, not the deployment recommendation: build with a current
security-patched Go release (see `MAINTENANCE.md`). The Go command can download
the module-required toolchain when `GOTOOLCHAIN=auto`; see `INSTALL.md` to install
a newer patch and `DEVELOPMENT.md` for tests and dependencies.

Helpers prefer the newest installed stable Go under `$HOME/sdk`, with no automatic
compiler download when that SDK is selected. Legacy PATH installations still work
when the SDK directory is absent. Developer browser tests use the operator-managed
shared Playwright installation; see `DEVELOPMENT.md` for selection and checks.

```bash
git clone https://github.com/luxzg/discover.git
cd discover
./scripts/build.sh
./discover --version
```

## First Run

```bash
./discover -config config.json
```

If `config.json` does not exist, the app creates it and exits.
If `config.json` exists, it is never overwritten; startup warns if expected keys are missing.
Missing keys use in-memory defaults. Unknown keys, null values, invalid CIDRs,
and insecure default credentials fail validation instead of being silently ignored.

Edit at least:
- `admin_secret`
- `user_name`
- `user_secret`
- `enable_tls`
- `tls_cert_path` and `tls_key_path` when TLS is enabled
- `listen_address` and `searxng_instances`
- `ingest_interval_minutes` (default `120`; set `0` to use `daily_ingest_time`)
- `feed_min_score` (recommended `1` to avoid low-score cards in feed)
- `feed_max_age_days` (default `30`; `0` disables; Admin can persist an override)
- `feed_freshness_decay_days` (default `7`; `0` disables freshness adjustment without changing stored scores)
- `score_evidence_window_hours` (default `36`; new/stronger search evidence stops adding points afterward)
- `date_refresh_max_per_run` (default `40`; date-only metadata candidates per ingest, even with existing images)
- `search_request_delay_seconds` (default `5`; pause between individual SearXNG requests)
- `search_request_jitter_seconds` (default `2`; additional random 0..2-second request pause)
- `auto_hide_below_score` (recommended `1` to suppress low-value unread entries)
- `dedupe_title_key_chars` (default `50`; title-key prefix length used by ingest duplicate hiding)
- `thumbnail_refresh_min_score` (default `60`; only unread items at/above this score are considered for thumbnail enrichment)
- `thumbnail_refresh_max_per_run` (default `40`; max high-score empty-thumbnail rows processed per ingest run)
- `hide_rule_default_penalty` (default penalty prefill used by feed menu hide actions)

Then run again.

Check configuration first with `./discover --check-config -config config.json`.

Feed users sign in on `/` with `user_name` and `user_secret`.  
Admin sign-in is separate on `/admin` using `admin_secret`.
For topic/rule examples (`site:domain`, multi-word rule matching), see `USAGE.md`.

## Update Existing Install

If you run Discover via `systemd`, use this update flow:

```bash
git status --short
git pull --ff-only
# Review local scripts/deploy.sh before it is sent to the server with sudo.
./scripts/run_remote_update.sh --release v2.54
```

Or pass host/user as arguments:

```bash
./scripts/run_remote_update.sh --release v2.54 -ip 10.10.10.10 -user myusername
```

For remote/server-side and manual fallback options, see `INSTALL.md` section `7`.

Use your intended published tag. The wrapper downloads and verifies the binary
before stopping the service, backs up SQLite/config/binary, then replaces the
binary and restarts. After readiness it removes the unchanged staged binary
and keeps two verified deployment snapshots (see INSTALL.md section 7.2 for
exceptions). It never automatically restores a database. Without
`--release`, it still supports the old server-side source build.
When upgrading from before v2.23, the first upgraded start migrates derived story
identities and date storage; see INSTALL.md section 7.4 for version-specific
migrations. Existing scores and deliberate/legacy hide decisions are preserved. See `USAGE.md`
for scoring and history limitations before changing thresholds.

## Project Docs

- `AGENTS.md` for project-specific AI agent workflow/rules
- `README.md` (this file)
- `INSTALL.md` for deployment and systemd setup
- `DEVELOPMENT.md` for validation scripts, architecture, and review checks
- `MAINTENANCE.md` for monthly tool/dependency checks, browser setup and dated scans
- `REMEDIATION.md` for the November 2026 audit findings, fixes and validation limits
- `USAGE.md` for feed/admin usage
- `CHANGELOG.md` for versioned changes
- `TODO.md` for active open work
- `FINISHED_TASKS.md` for completed/deferred task archive
- `SEARXNG.md` for SearXNG install and uninstall

SearXNG has a separate, operator-run updater: see `SEARXNG.md`. Discover now
paces individual searches as well as topics; local hosting does not bypass
upstream engine rate limits. Existing configs inherit the new pacing defaults
without edits. A 32-topic run has 256 searches and roughly 25 minutes of request
pauses with defaults, plus search/metadata work and your existing topic delays.

### Documentation Authority

`AGENTS.md` defines agent workflow; README/current `USAGE.md`, `INSTALL.md` and
`DEVELOPMENT.md` describe the current product, operations and architecture.
`TODO.md` contains open ideas/validation work, not completed audit findings.
`CHANGELOG.md`, `FINISHED_TASKS.md`, dated maintenance results and `REMEDIATION.md`
preserve history/evidence; old entries are not present-day instructions or scans.
`SQLITE_DEBUG.md` provides read-only diagnostic examples, not the exact feed query.

`INITIAL_PROMPT.md`, `IDEA.md` and `JSON_SAMPLES.md` are immutable historical inputs.
`GITHUB.md` is a historical first-publication checklist, not an instruction to
initialize this existing repository again. Superseded assumptions are summarized
in DEVELOPMENT.md. Normal continuation must not require old chats, model memories,
session archives or account-specific settings. Keep private operator settings
local; examples and recorded observations do not replace the live configuration.

## Privacy Boundary

Feed and admin data require separate authentication; admin CIDRs are enforced
independently. Static HTML/JS/CSS contain no credentials. Thumbnail enrichment
fetches only public HTTP(S) destinations using a dedicated DNS/redirect-checked
client; the configured local SearXNG instance uses a separate client.
Displayed thumbnails still load directly in the browser, so image hosts receive
the reader's IP/browser request metadata and may receive their own cookies
according to browser policy. They do not receive Discover's authentication cookies.
Use HTTPS when the service is accessible beyond a trusted test environment.

For log checks and diagnostics commands, see `INSTALL.md` section `6.1 Diagnostics (journalctl)`.
For service uninstall/removal steps, see `INSTALL.md` section `8. Uninstall`.
