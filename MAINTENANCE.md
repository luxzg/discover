# Tooling And Dependency Maintenance

## Monthly Review

During normal development, check this record about once a month and ask the
operator to review toolchain/dependency updates when it is stale. Last review:
**2026-12-05**; next suggested review: **2027-01-05**. This is a workflow reminder,
not an installed scheduler or unattended upgrade service. Review sooner after
a relevant vulnerability disclosure. Append dated results; preserve history.

1. Read `AGENTS.md` and `DEVELOPMENT.md`, inspect the working tree, manifests,
   lockfiles, build scripts and deployment path. Preserve unrelated changes.
2. Run `bash scripts/tooling-report.sh`, then
   `bash scripts/tooling-report.sh --online` for official Go releases and
   dependency update candidates. Failed/offline checks are not clean results.
3. Verify supported patches against [official Go downloads](https://go.dev/dl/)
   and [release history](https://go.dev/doc/devel/release). Ask the operator to
   install system tools; never assume sudo. Do not raise `go.mod`'s minimum merely
   because a newer compiler is installed. Check the server compiler separately.
4. Review dependency release notes/compatibility before updating. Keep manifests
   and lockfiles synchronized, and test database upgrades/workloads where relevant.
   Do not apply `npm audit fix --force` or bulk Go upgrades blindly.
5. Run deterministic checks, both browser build modes and external vulnerability
   checks below. Record tool versions, date, findings, failures and limitations.
6. Update docs/version/changelog, commit, rebuild the committed revision and deploy
   through the reviewed workflow. Verify version and authenticated functionality,
   not only an active process. Installing a compiler does not patch running code.

Future additions should state scope, operator action, prerequisites, external
downloads, recurring command, failure interpretation and verification steps.
Keep runtime requirements separate from developer-only tools.

## Developer Prerequisites And Downloads

Discover still deploys as a Go binary; Node/npm/Chromium are **not required on the
production server**. Development checks use Node.js 22+, npm and Bash. A native C
compiler is needed for Go's race detector, not ordinary pure-Go SQLite builds.
`curl` is used by the online report; shellcheck is an optional shell linter.
Ask the operator to install missing system packages or browser OS libraries;
do not install them with sudo automatically.

Install or rebuild the shared Go scanner only with operator approval:

```bash
./scripts/install-govulncheck.sh
./scripts/install-govulncheck.sh --install
```

The first command only prints the plan. The second may download modules and
writes the pinned scanner to `$HOME/sdk/govulncheck/bin` using the selected SDK;
it does not replace the legacy `$HOME/go/bin` copy or edit app locks. The
security helper first looks for the SDK-matched scanner at
`$HOME/sdk/go-tools/<go env GOVERSION>/govulncheck`, then that shared install,
then PATH. An explicit `GOVULNCHECK` override takes precedence.
Helpers select the newest installed
stable Go under `$HOME/sdk`, using GOTOOLCHAIN=local
so missing compilers require operator installation there. Without shared SDKs,
legacy PATH/fallback and toolchain policy remain supported. Helpers never install
a system compiler or raise the module minimum based on SDK selection alone.
Developer helpers also prefer the newest stable Node 22+ SDK with both Node
and npm under `$HOME/sdk/node-vX.Y.Z/bin`, falling back to PATH when absent.
The operator installs and verifies SDK archives; these helpers only select them.

Check the shared Playwright installation and matching Chromium:

```bash
bash scripts/setup-browser.sh
```

This check makes no installations or downloads. The operator requested one shared
toolchain on 2026-11-06: default `~/dev/playwright-tools/node_modules/playwright`,
or an absolute package directory via `PLAYWRIGHT_MODULE`. Project-local stale
dependencies cannot shadow it. Shared updates intentionally affect every project;
record actual Playwright/Node/browser versions per run rather than claiming the
repository alone pins the test environment. Matching browser binaries use the
normal Playwright cache. Never update shared tools without operator approval.

For initial operator setup or an approved shared update, separately:

```bash
mkdir -p ~/dev/playwright-tools
npm install --prefix ~/dev/playwright-tools playwright
~/dev/playwright-tools/node_modules/.bin/playwright install chromium
```

Retain the shared installation's package.json/package-lock.json. `npm ci --prefix
~/dev/playwright-tools` reproduces that lock but replaces shared node_modules;
it is an explicit operator action, not routine project setup. After an
intentional shared Playwright upgrade, install its matching browser revision again;
arbitrary system Chrome is not a reproducible substitute. See
[Playwright browser installation](https://playwright.dev/docs/browsers).

## Repeatable Validation

Run each command separately from the repository root:

```bash
./scripts/check.sh --race
bash scripts/test-browser.sh --all
bash scripts/security-check.sh --binary
```

`check.sh` covers formatting, vet, unit/regression tests, script doubles, build
metadata and isolated binary smoke tests. It does not implicitly run online
scans or download browsers. Initial Go builds may download locked dependencies
or a required toolchain; warmed-cache tests use synthetic local inputs.

Browser testing runs the actual release-script binary (`--production`, default)
and a plain Go development build (`--development`). `--all` runs both serially.
Each mode exercises desktop and mobile Chromium against temporary synthetic
SQLite/config, random credentials and a loopback fake SearXNG. Coverage includes
login, session restoration, asset URLs, version, dates, story groups, upvotes,
background domain hides, pagination/scroll, admin authentication and layout.
Unexpected browser network requests are blocked and fail the test. Test-owned
servers are stopped and temporary databases removed on ordinary failures too;
forced termination such as SIGKILL cannot run cleanup handlers.

Screenshots/failure artifacts go under ignored `.browser-artifacts/`. No private
config, production database, saved login state or browser profile is used.
Traces/video are disabled to avoid unnecessarily recording credentials. Review
desktop/mobile screenshots after UI changes, not only test assertions.

There is no frontend bundler, separate JS development server, WebGL canvas or web
worker in Discover, so those specific checks do not apply. Embedded URLs assume
deployment at `/` with `/assets/` and `/admin`; a reverse-proxy subpath is not
supported or validated. Chromium emulation is not physical-device, Firefox or
Safari coverage. Real TLS, systemd, publisher images and SearXNG quality remain
operator/opt-in checks, separate from deterministic fixtures.

## Interpreting Security Checks

Run `./scripts/security-check.sh --release v2.53` (substitute the local release
tag) to scan both Linux assets in `dist/<tag>/`. This checks the local
SHA256SUMS against the two expected files, prints embedded build metadata and
scans without executing or downloading the binaries. Compare the revisions
with the intended release; the local manifest is not independent proof of
origin or server state. Both scans are attempted after successful preflight
even if the first scanner invocation fails. Any nonzero result needs review.
This mode contacts the Go advisory database but skips source and npm checks;
run `./scripts/security-check.sh` separately for those.

The security helper prints date and versions, runs `govulncheck -show verbose ./...`,
optionally scans the already built binary, then runs `npm audit --include=dev`.
It also audits the shared tooling's lockfile read-only using npm's prefix option;
an unavailable shared lock is a failed check, not a clean result.
It fails on scanner/audit errors. It is fail-fast: resolve earlier failures and
rerun to ensure later checks execute. Failed/offline scans are never clean results.
Use `bash scripts/security-check.sh --npm-only` to audit both lockfiles
independently when the Go scanner is unavailable. Rebuild the shared scanner
with the selected Go release after a major toolchain change if it cannot load
the new compiler's standard-library sources.
Use `GOVULNCHECK` to select another installed scanner if necessary. Build first
for `--binary`; `go version -m ./discover` identifies the artifact's actual
compiler/dependencies, not just the current shell's compiler.

Distinguish reachable Go call paths from advisories on uncalled packages/modules.
Uncalled findings are not proven exploitable, but remain review/update candidates.
Binary scanning has less call-path detail than source analysis. See the
[govulncheck documentation](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck).
npm development-tool advisories can affect developers/CI even though npm is absent
from production. Neither advisory database guarantees detection of every issue,
including upstream SQLite engine vulnerabilities or local application logic flaws.

## Dated Review Results

### 2026-12-14 - v2.55 pre-release verification

- Go 1.27.5: vet, race tests, script tests, JS checks, build and CLI smoke
  passed. The source and local pre-commit binary scans with govulncheck 1.10.0
  (DB 2026-12-11 21:51 UTC) reported no known vulnerabilities. Both npm audits
  including development dependencies reported zero findings (Node 26.14.0,
  npm 11.21.3).
- Shared Playwright 1.64.1 / Chromium 156.0.8078.4: 20 desktop/mobile cases
  passed in each of production and development, including a partial-result UI
  fixture and a real local ingest with a simulated provider warning.
  No live publisher or search requests. Verify the tagged binaries separately;
  actual date/image yield needs scheduled runs after deployment.

### 2026-12-13 - v2.54 publication verification

The tagged commit `5f6d116` passed the local binary scan. Both static Linux
release files (amd64/arm64, Go 1.27.5) passed the manifest check and
`./scripts/security-check.sh --release v2.54` with no known vulnerabilities
reported against the same December 11 database. Native amd64 passed two CLI
tests and all 18 browser cases; arm64 was not executed. The public installer,
manifest and binaries matched the local files, and temporary amd64 first install
and staging passed. This does not confirm production deployment.

### 2026-12-13 - Post-deployment cleanup

The operator confirmed v2.54 login in both UIs. The subsequent updater-only
change passed ShellCheck and `./scripts/test-scripts.sh` (63 Node, 8 Python),
including real SQLite WAL backup with simulated deployment, readiness failure,
tampered snapshot and staging replacement. No production rotation was run.

### 2026-12-13 - v2.54 pre-release verification

- Go 1.27.5, x/net v0.64.0, unchanged Go minimum and SQLite driver.
  Shared govulncheck v1.10.0 (DB 2026-12-11 21:51 UTC) reported no source
  findings. Both npm audits including dev dependencies reported zero.
- Race-enabled checks passed after moving the event test timeline out of the
  future, keeping its original intervals. Synthetic 40k-row check: feed 342 ms,
  archive 136 ms, Hide Domain 181 ms on this workstation, not a server benchmark.
  Shared Playwright 1.64.1 with Chromium 156.0.8078.4 passed 18 desktop/mobile
  cases in each of development and production. Deployment tests use doubles;
  check actual listener, authenticated feed and scheduled ingest on the host.
- Before publishing, verify both committed release assets separately using
  `./scripts/security-check.sh --release v2.54`. A source scan alone is not
  evidence about an existing binary.

### 2026-12-13 16:29 CET - Targeted v2.53 Security Review

- Shared Go 1.27.5 and matched govulncheck v1.10.0, advisory DB 2026-12-11
  21:51:05 UTC: no source symbol/package matches; GO-2026-7051 and GO-2026-7052
  were module-only for x/net v0.63.0 (fixed in v0.64.0). Both npm audits
  including dev dependencies reported zero.
- Local Linux amd64 and arm64 release files at 828bda9 passed manifest checks.
  Both embed Go 1.27.4. Binary scans returned 3 with standard library symbol
  matches GO-2026-7038, GO-2026-7049, GO-2026-7051, GO-2026-7052 and package-only
  GO-2026-7037, GO-2026-7039. These matches do not establish exploitability.
  Use a new tag built with patched Go, rescan, and deploy separately. No app
  rebuild, dependency change or server inspection in this check.

### 2026-12-05 14:17 CET - v2.52 Toolchain And Dependencies

- Selected Go 1.27.4 and Node 26.14.0 / npm 11.21.3 from operator-verified
  shared SDKs. The [official Go release feed](https://go.dev/dl/) also listed
  Go 1.26.11; the application minimum remains 1.26.8, and Node remains
  development-only. No SearXNG or production service changes.
- Updated x/net to v0.63.0 and SQLite to driver v1.64.0 (engine 3.54.1), with
  libc pinned to its upstream requirement v1.80.1. Reviewed [driver changes
  and options](https://gitlab.com/cznic/sqlite/-/blob/v1.64.0/CHANGELOG.md);
  no new VFS, SQLite settings, application schema or config changes.
  No project npm package updates; no independent transitive Go upgrades.
- Vet, race, script, JS and CLI checks passed, as did the 40,000-article hide
  fixture. Synthetic SQLite 3.50.4 and 3.53.4 files both reopened with their
  old engines after 3.54.1 writes. These are isolated compatibility tests,
  not a production restore or remote validation.
- All 36 production/development desktop/mobile browser cases passed with
  shared Playwright 1.64.1 and Chromium 156.0.8078.4. The shared audit reported
  zero; a newer [Playwright 1.65.2](https://github.com/microsoft/playwright/releases/tag/v1.65.2)
  is available but the shared Playwright installation was not changed.
- The legacy govulncheck v1.8.0 could not parse Go 1.27 sources. Rebuilt v1.10.0
  with Go 1.27.4 in the shared SDK tree. Source and binary scans with it found
  no known vulnerabilities (DB 2026-12-04 21:12:45 UTC). Both npm audits
  including dev dependencies reported zero. Results are dated, not a safety guarantee.

### 2026-11-20 08:50 CET - Go 1.26.11 Patch Refresh

- The existing shared-SDK selector uses Go 1.26.11 (linux/amd64) with
  `GOTOOLCHAIN=local`. Verified Go 1.26.11 and 1.27.4 against
  [official release history](https://go.dev/doc/devel/release); both include
  security fixes. The module minimum remains 1.26.8 and dependency locks are
  unchanged. This is a targeted Go refresh, not a full monthly review.
- `./scripts/check.sh --race` passed, including vet, Go race tests, script/JS
  regressions and isolated CLI/listener smoke tests. Binary metadata confirms
  Discover v2.48 was built with Go 1.26.11. Browser tests were not rerun.
- Source and binary govulncheck 1.8.0 reported no known vulnerabilities with
  the 2026-11-11 02:51:11 UTC advisory database. Project and shared Playwright
  npm audits (npm 10.9.9) each reported zero. These are dated scan results.
- No server changes. Install a patched SDK for the server's service user if
  needed, then rebuild/restart via INSTALL.md section 7 and verify the installed
  binary's compiler, service status and login/feed. App version remains v2.48.

### 2026-11-13 11:32 CET - Documentation Handover Only

- Reconciled session evidence with the docs; no new tool/version inventory,
  vulnerability scan, test, build, server or data operation was authorized or run.
  The monthly review date remains November 6, next suggested December 6.
- The session records the final local artifact as v2.48, revision `0992900`, built
  2026-11-06T19:42:42Z with Go 1.26.10, with final source/binary scans and npm audits
  repeated afterward. This is recovered evidence, not fresh binary inspection.
  Re-resolve installed shared tools and current supported patches on the next
  authorized maintenance pass; no shared version is pinned by this note.
- Latest explicit live-version confirmation in recovered history is v2.31 on
  October 5. No v2.48 server deployment/compiler/field result was supplied before
  handover; ask the operator rather than assuming old or current code is running.
  New-account access and reusable approvals may differ from this account.

### 2026-11-06 20:41 CET - v2.48 Remediation Closeout

- All F01-F16 audit findings and shared-tooling requests are locally complete;
  see REMEDIATION.md for per-finding evidence and commits. After the laptop reboot,
  reran full checks: Go vet/race (unchanged packages reused valid Go test cache),
  ShellCheck, 41 Node script regressions, three Python checker tests, 57 JavaScript
  regressions, build metadata and two CLI/config/listener smoke tests passed.
- All 28 production/development desktop/mobile browser cases passed with shared
  Playwright 1.64.1, Node 22.23.4 and matching Chromium 156.0.8078.4. Reviewed
  synthetic menu/label screenshots at both sizes. Interrupted runs are not passes.
  Helpers stopped their test-owned services; no real browser profile was used.
- Go 1.26.10 / govulncheck 1.8.0 source and binary scans at 20:39 CET found no
  reachable or uncalled advisories. Database: 2026-11-05 23:49:57 UTC. Project
  and shared-tooling npm audits including development dependencies both reported
  zero. These are dated advisory checks, not a guarantee of application safety.
- Synthetic SQLite 3.50.4-create / 3.53.4-write / old-and-new-reopen checks passed.
  Its first attempt was blocked by sandbox Go-cache permissions, not a database
  failure; the reviewed helper passed after scoped approval. No SQLite dependency
  update, private file copy or production restore was performed in this closeout.
- Final non-race 40k-row fixture passed: feed 406ms, archive 136ms, report 57ms,
  rule edit 130ms and full domain hide 193ms. Local observations are not production
  latency guarantees; comparative benchmark methodology is in DEVELOPMENT.md.
- Existing configuration, scores, first-seen clocks and deliberate hides remain
  preserved. No new config/schema change is required for this remediation.
  Rebuild the final committed revision; deploy separately using INSTALL.md section
  7 with a supported patched server compiler, then verify service and both UIs.
  Real publisher date coverage, engine health, TLS/systemd and physical-browser
  middle-click behavior remain field checks. No server was contacted or deployed.

### 2026-11-06 - Audit Toolchain Follow-up

- F04 patched x/net 0.59.0 to 0.62.0 and required x/sys 0.48.0 to 0.49.0 before
  adopting HTML-tree parsing. Module minimum 1.26.8 and SQLite/libc pair unchanged.
  Full race/vet/script/build/smoke and legacy upgrade tests passed. Fresh source
  and binary scans now report no reachable or uncalled vulnerabilities; project
  and shared npm audits zero (DB 2026-11-05 23:49:57 UTC). Historical results below
  describe earlier intermediate states, not the final dependency set.

- Operator requested centrally maintained Playwright instead of per-repository
  pins. Shared 1.64.1 / Node 22.23.4 with matching Chromium passed all four
  production/development desktop/mobile runs. Helpers select the absolute shared
  package, check without installs and print versions. Both project and shared
  npm audits reported zero; future shared upgrades require revalidation.

- PATH selected 1.26.8, but the operator's existing SDK supplies Go 1.26.10.
  `scripts/audit-check.sh` explicitly selects that SDK locally; no system install
  or server change. Official patches checked: 1.26.10 and 1.27.3. Module minimum
  stays 1.26.8. Server compiler and deployment remain separate operator checks.
- Full race/vet/script/build/smoke passed on 1.26.10. The 40k correctness fixture
  now uses Go's overall test deadline, not a two-minute aggregate performance
  assertion; production deadlines unchanged. Non-race fixture 3.57s, race store
  suite 96.6s; not production benchmarks. Never edit a helper while it runs.
- Source/binary govulncheck 1.8.0, DB 2026-11-05 23:49:57 UTC: zero reachable
  findings, two uncalled x/net package and five module advisories (patch tracked
  in F04). npm audit including dev dependencies: zero. Not a clean all-advisory
  result or permanent safety claim. No private data or production probes used.

### 2026-09-12 - v2.25 Tooling Review

- Development tools: Go **1.26.8 linux/amd64**, Node **22.23.2**, npm **10.9.8**,
  govulncheck **1.8.0**. Existing `go.mod` minimum remains **1.26.8**.
- Official release checks returned **1.26.8** and **1.27.1** as latest supported
  Go patches. No system compiler installation was needed on the laptop.
- Added developer-only Playwright **1.63.0**, matching Chromium **153.0.8010.12**,
  revision **1243**. `npm ci` and browser installation succeeded without missing
  browser OS libraries or privileged installation.
- Source and built-binary govulncheck reported no vulnerabilities; npm audit
  including development dependencies reported **0**. The scanner's vulnerability
  database timestamp was **2026-09-10 14:48:42 UTC**. These are dated observations,
  not permanent safety claims.
- Production/development browser runs passed on desktop and mobile; synthetic
  screenshots were inspected. Full regression/race, vet, script and binary smoke
  checks passed. Shellcheck was unavailable; shell syntax and executable regression
  tests passed, but the optional shellcheck lint pass was not run.
- Online inventory found SQLite **v1.39.1 -> v1.58.0** and associated transitive
  update candidates. These were not automatically applied: a separate upgrade
  needs release review, migration/recovery tests and scoring/dedupe latency checks.
  No npm update candidates remained.
- Fixed scripts that could prioritize an old private Go installation over the
  compiler explicitly selected by the operator's PATH.
- No production server, config, database or backup was accessed. Deployment
  remains an operator action using `INSTALL.md` section 7.

### 2026-09-12 - v2.26 SQLite Upgrade

- Upgraded `modernc.org/sqlite` v1.39.1 to v1.58.0 (SQLite 3.50.4 to 3.53.4),
  with its required exact `modernc.org/libc` v1.75.6 and related module updates.
  The Go minimum remains 1.26.8. Do not update libc independently to its latest
  version; the driver's matching version requirement takes precedence.
- Reviewed [upstream release notes](https://gitlab.com/cznic/sqlite/-/blob/v1.58.0/CHANGELOG.md)
  and connection-parameter changes. Existing `_pragma` options remain supported;
  no optional OFD locking, custom page cache, virtual tables or time-conversion
  modes were enabled. No application schema/config changes are required.
- Added `bash scripts/test-sqlite-upgrade.sh`: an isolated file written by the old
  engine is verified/updated by the new engine, then reopened by both. Scores,
  dates, deliberate hides, rule evidence and counters persist; WAL, foreign keys,
  transaction rollback and integrity checks pass. This is synthetic engine
  compatibility validation, not an operational restore drill or production copy.
- Shellcheck 0.11.0 is now installed. Its first run flagged a conditional in the
  backup helper; changed it to explicit `if` logic without relaxing permissions.
- Validation passed with Go 1.26.8: full vet/race/unit/script/binary-smoke checks,
  Shellcheck 0.11.0, cross-driver file checks and all four production/development
  desktop/mobile browser runs. The 40,000-article/80-rule full-hide measurement
  was about 221 ms before and 204 ms after this upgrade on the development machine;
  single synthetic measurements are not a guaranteed production speedup.
- Source and binary govulncheck 1.8.0 reported no vulnerabilities at 16:20 CEST;
  the reported database timestamp remained 2026-09-10 14:48:42 UTC. npm audit,
  including dev dependencies, reported zero vulnerabilities. These dated results
  do not guarantee absence of undisclosed or application-specific issues.
- The operator confirmed v2.25 remote deployment succeeded. v2.26 remote
  deployment/health checks remain an operator action after local validation.

### 2026-10-05 08:58 CEST - v2.27 Freshness Validation

- Kept the Go minimum, runtime dependencies and npm lockfile unchanged. Used Go
  1.26.8 and govulncheck 1.8.0. This feature pass is not a full monthly online
  release inventory; the suggested tooling review remains October 12.
- Full vet/race/unit/script checks, ShellCheck 0.11.0 and binary smoke passed.
  Production and development browser modes passed on desktop/mobile; inspected
  synthetic feed/admin screenshots, including date labels, archive controls and
  the horizontally scrollable domain report. No private state or external
  publishers were used in those deterministic checks.
- On the synthetic 40,000-article fixture, feed selection took about 571 ms,
  archiving 136 ms, the domain report 59 ms and full hide 211 ms without race
  instrumentation. A follow-up measured first-seen backfill at about 864 ms
  with comparable feed/archive/report/hide timings. These individual measurements
  are not production guarantees.
- Source and built-binary govulncheck reported no vulnerabilities; npm audit
  including development dependencies reported zero. The scanner database
  timestamp was 2026-10-01 20:24:15 UTC. Dated scans do not prove permanent safety.
- New tests cover immutable legacy discovery dates, bounded scoring windows,
  syndicated clocks, reversible archives, raw-score preservation, shared date/
  image requests and retry timing, read/hide precedence, admin auth/CSRF and UI
  escaping. No production DB, server service or SearXNG installation was changed.
- Deployment remains an operator action. Verify v2.27, preview the chosen age
  limit, inspect retained domain history and run ingestion to evaluate publisher
  date coverage. SearXNG updating is pending read-only server inventory.

### 2026-10-05 09:46 CEST - v2.28 Follow-up Validation

- Operator confirmed v2.27 remote deployment and version in both UIs, First seen
  dates, fresher ordering and the domain report. No full deployment log was
  needed to record that scope; exact private-row restoration remains uninspected.
- v2.28 restoration tests verify preview/apply agreement, no preview mutations,
  disabling/increasing age limits, duplicate/manual-hide preservation and a
  restored high raw-score story remaining eligible below a fresher card.
- Domain tests verify merge-before-filter/cap, complete subdomain sums, 200-row
  stable ordering, multi-label suffixes, separate private hosted sites and no
  source rewriting. The existing x/net module supplies the bundled PSL; no
  dependency or toolchain upgrade was made.
- Full vet/race/Go/script/JS/binary-smoke checks passed. Production/development
  desktop/mobile browser tests passed; inspected updated Admin screenshots.
  Go source/binary govulncheck 1.8.0 with Go 1.26.8 reported no vulnerabilities;
  npm audit including dev dependencies reported zero. The database timestamp
  remained 2026-10-01 20:24:15 UTC. These are dated, limited observations.
- Recorded read-only SearXNG server inventory in SEARXNG.md. No production DB,
  service, settings or SearXNG packages were changed by the agent. v2.28 deployment
  and revised UI behavior remain operator checks using the existing update script.

### 2026-10-05 11:01 CEST - v2.29 Pacing And SearXNG Updater

- Kept Go/npm runtime and development dependency locks and the Go minimum
  unchanged. Full vet/race/Go/script/JS/binary smoke passed, including 25 Node
  script regressions, three standard-library Python checker tests and ShellCheck.
  Checker tests used local Python 3.14.7; they do not install SearXNG or prove
  package compatibility on the operator's Python 3.12.12 server.
- All four production/development desktop/mobile browser runs passed with
  synthetic services/data and explicit zero pacing in fixtures. Search tests
  separately verify default inheritance, request pauses across topic/failover
  boundaries, cancellation and run deadlines. No user config was rewritten.
- Source/binary govulncheck 1.8.0 with Go 1.26.8 at 10:58 CEST reported no
  vulnerabilities; npm audit including dev dependencies reported zero. Scanner
  DB timestamp remained 2026-10-01 20:24:15 UTC. These scans cover Discover,
  not SearXNG/Python packages, and do not imply permanent safety.
- Checked current upstream installation/package/settings/webapp sources before
  implementing the updater. Current package metadata permits Python 3.10+;
  actual candidate install/settings/startup health remains a server check.
  Webapp imports initialize caches/engine networking, so offline preflight
  deliberately checks settings/module syntax without starting that code.
- Operator-confirmed v2.28 deployment/archive/report and search diagnostics
  motivate pacing and upstream maintenance. No live SearXNG, service, DB,
  private settings or OS packages were accessed/changed by the agent. Use the
  administrator-owned updater in SEARXNG.md; validate preflight then apply.
  API health, usable search results and engine recovery are separate checks.
  Full monthly tool inventory remains due October 12, not performed in this pass.

### 2026-10-05 11:19 CEST - v2.30 Updater Follow-up

- Operator preflight passed Python/dependency/settings checks, then terminated
  after a wait. Git interactivity is suspected; real-server diagnosis remains
  pending. Do not treat the legacy-settings warning or those partial checks as
  completed preflight or proceed to activation on that evidence alone.
- Full local vet/race/Go/script/JS/binary smoke and ShellCheck passed, including
  27 Node script regressions and three Python checks. A disposable real-Git
  pseudo-terminal exercises a configured pager and verifies the helper bypasses
  it; a doubled deadline verifies clear phase reporting and no service mutation.
  No live service/config was accessed, dependencies changed or new security scan
  performed in this follow-up; earlier scan results retain their dated scope.

### 2026-10-05 11:52 CEST - v2.31 Admin Diagnostics And Scheduling

- Full vet/race/Go/script/JS/binary smoke and ShellCheck passed. New regressions
  cover diagnostic authentication/CSRF/CIDR, immediate acceptance independent of
  request cancellation, bounded/escaped reports, pacing/cancellation/429 handling,
  mutual exclusion, cooldown, visible interval/daily schedules and shutdown.
- All four production/development desktop/mobile browser runs passed. Synthetic
  checks sent exactly two extra sample searches and left article counts unchanged;
  reviewed desktop/mobile screenshots, including stacked mobile report rows.
  Test-owned servers/data were cleaned up; no production credentials or engines
  were used. Live SearXNG results remain an operator check after deployment.
- Source and binary govulncheck 1.8.0 with Go 1.26.8 reported no vulnerabilities,
  npm audit including dev dependencies reported zero. Scanner DB timestamp:
  2026-10-01 20:24:15 UTC. No dependency or module-minimum changes; scans cover
  Discover/developer tooling, not the remote SearXNG Python installation.
- Recorded operator confirmation of deployed v2.30 and the SearXNG upgrade/local
  health. These do not establish upstream engine availability. The new Admin
  action is explicit active sampling, not continuous engine monitoring.

### 2026-10-05 12:07 CEST - Operator Closeout

- Operator confirmed v2.31 deployment in service and both UIs, next-run display
  for the configured three-hour interval, and readable engine diagnostics with
  cooldown. Samples returned usable news/general results alongside engine
  warnings: partial availability only. Scheduled ingestion remains unverified.
- Operator explicitly added missing config defaults and restarted; documented
  safe edits, saved age-limit precedence and interval reset on service startup.
  No app/dependency/toolchain changes, new scans, builds or live agent probes
  were performed in this documentation-only pass. The full monthly inventory
  reminder remains October 12; earlier scans retain their dated scope.

## Maintenance Scope

CI and recurring restore drills were declined as unnecessary for this small
project. TLS renewal/monitoring remains the operator's responsibility through
existing server scripts. These suggestions are closed, not pending work.
See INSTALL.md section 7 for deployment snapshot retention and manual recovery.

## Follow-up Improvements

- Add Firefox/WebKit or physical-device checks if browser-specific usage problems
  justify the additional downloads and testing cost.
