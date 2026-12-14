# Changelog

## 2026-12-14 16:27 CET - v2.55

- Separate successful runs with publisher or engine warnings from partial and
  failed ingestion. Show the previous result and enrichment counts in Admin;
  keep detailed diagnostics out of reader refresh responses.
- Use freshness ranking and favor untried articles within the existing metadata
  budgets. Defer a rate-limited publisher for the rest of the batch.
- Read more explicit publication formats, Open Graph image variants and
  article JSON-LD images without extra searches or larger downloads.
  No config, database schema or SearXNG changes.

## 2026-12-13 17:46 CET - Tooling / Deployment cleanup

- After readiness, remove the unchanged staged binary and retain the two newest
  verified Discover deployment snapshots per installation. Preserve untracked,
  failed and modified snapshots. Applies to both release and source deployments.
- Added isolated cleanup, failure and WAL backup tests. No app version change.

## 2026-12-13 17:11 CET - Docs / Release verification

- Recorded the v2.54 release scans, native tests and public download checks
  in MAINTENANCE.md. Operator deployment and scheduled ingestion are pending.

## 2026-12-13 17:04 CET - v2.54

- Updated x/net to v0.64.0 for the Go 1.27.5 build without raising the module minimum.
- Bound login/session state per role and stopped idle Admin polling extending sessions.
- Count provider warnings and recovered searches separately, omit queries from logs,
  and apply the same publication date bounds to search results and metadata.
- Apply the saved age limit and archive changes in one transaction with one
  story-clock calculation. Retain reversible archives and document retention checks.
- Preserve existing backup permissions and check the installed process is listening
  before accepting a deployment. Diagnostic display failures no longer cause rollback.

## 2026-12-13 16:29 CET - Tooling / Scan tagged release artifacts

- Prefer the shared scanner matching the selected Go SDK. Added a local
  two-architecture release scan with manifest checks and regression tests.
  See MAINTENANCE.md for the v2.53 findings. No application or release change.

## 2026-12-05 16:17 CET - v2.53

- Added static Linux amd64 and arm64 GitHub Release binaries, a SHA-256
  manifest and a versioned installer. The backed-up SSH updater can deploy a
  tagged binary without Git, Go or module downloads on the server.
- Preserved source builds as a fallback and kept service config, SQLite
  data, ranking behavior and SearXNG unchanged.

## 2026-12-05 15:03 CET - Docs / Publish after each commit

- Recorded the standing instruction to push every successful commit to GitHub
  unless asked not to or blocked by connectivity or access.

## 2026-12-05 14:08 CET - v2.52

- Updated the bundled SQLite driver to v1.64.0 (SQLite 3.54.1), paired with
  its required libc v1.80.1. Updated Go's networking/HTML module to v0.63.0.
  The Go minimum stays 1.26.8; no application schema or config changes.
- Validated with shared Go 1.27.4 and added shared Node/npm selection
  for development checks. Added an opt-in installer for the Go 1.27-compatible
  shared scanner. SearXNG is unchanged.

## 2026-11-22 20:14 CET - v2.51

- Grouped (trial) can now recognize differently worded reports of a shared
  development. Product/model conflicts and component availability versus
  rack-system launches stay separate. Broader groups require direct matches
  between members, not chains of loosely related headlines.
- Recent event assignments are revisited in resumable batches at startup.
  Standard feed, scoring, read states and automatic duplicate hides are unchanged.

## 2026-11-22 20:02 CET - Tooling / Distinguish products in coverage review

- Strict offline matching now checks for differing launch subjects, reviewed
  model codes, variant letters and coverage scope before accepting a pair.
  Equivalent MHz/GHz clocks with matching variants can support a spec match;
  a boost clock is not itself evidence of a performance gain.
- Synthetic regressions and calibration replay passed. A different-week field
  check is pending; the live feed, schema and binary are unchanged.

## 2026-11-22 19:55 CET - Tooling / Offline event matching trial

- Added a stricter headline comparison and private label replay to the
  reading-history helper. A verified holdout excludes previously reviewed
  articles for independent inspection. No change to live grouping or feed data.

## 2026-11-22 19:39 CET - Tooling / Reading-history coverage review

- Added a read-only server helper to look for possible missed groups in the
  past week's opens and exposures, including pairs of unclicked cards. Includes
  synthetic WAL/history tests and usage in SQLITE_DEBUG.md. No Discover binary,
  production matcher, schema or Admin change.

## 2026-11-22 19:24 CET - v2.50

- Added an on-demand, read-only Admin Feed Grouping report. Compare exact
  Other sources, retained fuzzy matches and their actual impact on the eligible
  feed/next page, with ranked example headline pairs. No matcher changes.

## 2026-11-22 18:23 CET - v2.49

- Added the opt-in Grouped feed: match distinctive headline claims to a fixed
  event anchor before pagination, show ranked related headlines and a match
  explanation, and remember advanced events separately from reads and votes.
- Standard remains the default. No AI, provider traffic or config changes are
  required. The additive SQLite index covers recent existing candidates on
  upgrade and is maintained on ingest and publication-date correction.

## 2026-11-20 08:50 CET - Toolchain / Go 1.26.11

- Rebuilt and validated Discover v2.48 with the existing shared Go 1.26.11 SDK.
  Updated install guidance and recorded full local checks and dated advisory
  results in MAINTENANCE.md. Application code, module minimum and dependency
  locks are unchanged. The server needs its own patched compiler and rebuild.

## 2026-11-13 12:51 CET - Documentation / Development Continuation

- Added a short README reminder of the last feature-development thread, its
  outstanding field feedback and intended follow-up, separate from later audit
  and migration work. Documentation only; no build, test, commit or push.

## 2026-11-13 11:32 CET - Documentation / Knowledge Preservation

- Reconciled all project Markdown with accessible conversation/reviewer history
  for chat-free continuation, using coding skill revision 2026-11-08.2. Added a
  current-status/authority map, state/flow rationale and superseded-decision notes.
- Distinguished locally prepared v2.48 from unconfirmed later deployment; retained
  dated validation limits, restored two intentionally dropped thumbnail ideas to
  the task archive and recorded conditional scheduling/fairness questions. Scoped
  README's historical migration warning to the originating upgrade versions.
- No application, config, dependency or shared-skill changes; no builds/tests,
  installations, deployments, staging, commits or pushes. App remains v2.48.

## 2026-11-06 20:41 CET - Documentation

- Close all sixteen audit findings with per-commit evidence in REMEDIATION.md;
  archive completed scope and record post-reboot checks, dated security scans,
  SQLite compatibility and 40k scale results. Link the ledger and document v2.48
  deployment/field checks. Clarify helper download boundaries and interrupted-task
  recovery. Documentation-only closeout; application remains v2.48.

## 2026-11-06 19:56 CET - v2.48

- F16: explicitly label Topic/Rule fields and expose card action trigger names,
  controlled panels and expanded state. Synchronize all close paths; Escape closes
  and restores focus, as does Useful completion. Add keyboard/state/label browser
  checks. Reconcile helper/cache guidance and document SQLite-generated UTC
  timestamp formats identified in the final documentation review.

## 2026-11-06 19:51 CET - v2.47

- F15: preserve recorded Shown history after later hides. Positive actions now
  retain exposure timestamps, and existing read timestamps count as exposure
  regardless of current status. Explicit hides still override positive interest;
  automatic filters and hide-only rows do not invent impressions. Added read,
  useful and legacy-history report regressions; no schema migration.

## 2026-11-06 19:45 CET - v2.46

- F14: record middle-click article opens as Read, including alternate sources,
  without preventing native new-tab navigation or removing cards. Normal clicks
  share the same tracking path; other auxiliary buttons are ignored. Added unit
  event cases and actual synthetic publisher-tab browser interactions.

## 2026-11-06 19:41 CET - v2.45

- F11: rank narrow feed candidates before loading article payloads; batch Other
  sources with indexed story lookups and the same ordering/20-source cap. Load
  rule effects once per article, skip unchanged effects/evidence, avoid repeated
  group reconciliation and no-op duplicate updates. Historical clocks, scores,
  eligibility and manual actions are preserved. Added synthetic benchmarks,
  query-plan and counter/source regressions; measurements in DEVELOPMENT.md.

## 2026-11-06 19:24 CET - v2.44

- F10: run retroactive dedupe as one bounded service-owned job, with immediate
  Admin acceptance, reconnect-safe memory-only progress and scheduler exclusion.
  Due ingestion waits; shutdown cancels and awaits work. Preserve the synchronous
  API, joining concurrent requests to the active job. Capture dedupe totals inside
  the mutation transaction. Added lifecycle, auth, rollback and browser regressions.

## 2026-11-06 19:16 CET - v2.43

- F09: record Read/Useful on displayed cards that became automatically score-hidden
  in the meantime. Keep deliberate, legacy and unknown-origin hides authoritative;
  repeated votes remain idempotent. Added regressions for both action types and
  all hide origins; no schema or configuration change.

## 2026-11-06 16:13 CET - v2.42

- F08: save Topic/Rule snapshots with editor revisions, preserving later typing,
  enabled changes, Edit selections and Clear/New drafts. Serialize submissions
  per editor; clear only unchanged drafts. A confirmed save followed by a failed
  list refresh is reported separately. Added controlled and rendered-editor races.

## 2026-11-06 16:03 CET - v2.41

- F07: reject unreadable/non-object successful API replies instead of converting
  them into empty success. Feed/Admin login restoration requires a CSRF token.
  HTTP 401/error status handling remains intact even with non-JSON error bodies.
- Preserve drafts and prior lists on uncertain mutation replies; do not retry
  automatically. Added response-shape, status, draft and auth-token regressions.

## 2026-11-06 15:59 CET - v2.40

- F06: exclude negative card actions during batch replacement and exclude Load
  Next during rule hides or startup recovery. Guard the hide helper as well as
  buttons, before prompts or request IDs are created. Busy clicks are not queued.
- Added controlled seen/feed-response races plus reverse exclusion and startup
  recovery checks; positive card behavior and background job contracts unchanged.

## 2026-11-06 15:54 CET - v2.39

- F05: fence feed/Admin requests by authentication generation and serialize
  sign-in/sign-out. Abort obsolete requests at transitions, ignore stale success,
  error and cleanup callbacks, and preserve authenticated UI after failed logout.
  Buttons cannot submit mutations during an authentication transition.
- Added eight deterministic startup-response races and real-browser stale-cookie
  regressions for both roles. Backend session lifetimes and APIs unchanged.

## 2026-11-06 15:47 CET - v2.38

- Operator-requested shared SDK selection: all Go helpers, including formatting,
  prefer the newest installed stable version in HOME/sdk and avoid automatic
  toolchain downloads when it is selected. No installs/profile edits or module
  minimum changes. Legacy server PATH installations remain usable without SDKs.
- Added ordering/prerelease/fallback regressions and isolated synthetic compiler
  tests from the real SDK. Updated install/developer/agent maintenance guidance.

## 2026-11-06 15:39 CET - v2.37

- F04: scope publication dates to agreeing page-head tags or unambiguous article
  markup/JSON-LD, ignoring sidebar/comment/unscoped dates. Detect oversized HTML;
  retain useful early thumbnails but never infer publication from a partial page.
  Existing publication values, scores and immutable discovery clocks are retained.
- Patch x/net to v0.62.0 with required x/sys v0.49.0 before adopting HTML-tree
  parsing; Go minimum and SQLite/libc pair unchanged. Added scope and body-limit
  regressions and a bounded dependency maintenance helper.

## 2026-11-06 15:16 CET - v2.36

- Operator-requested shared browser tooling: use the central Playwright package
  and its Chromium via PLAYWRIGHT_MODULE, defaulting to ~/dev/playwright-tools.
  Removed the duplicate project pin; setup now checks only, never downloads or
  changes shared tools. Security checks also audit the shared lockfile.
- Shared Playwright 1.64.1 passed production/development desktop/mobile browser
  checks with isolated data. Added selection/missing-browser/path regressions.
  Runtime APIs/config/schema remain unchanged; no production deployment.

## 2026-11-06 15:12 CET - v2.35

- F13: SearXNG inventory refuses any UID-zero service owner before Git/Python
  execution, including aliases of root. Revision inspection bypasses pagers and
  signature checks. Synthetic root/alias rejection and non-root control pass;
  no production service or settings were changed.

## 2026-11-06 15:10 CET - Repository Privacy [F12]

- Ignore WAL/SHM/journal sidecars for .sqlite/.sqlite3, plus temporary binary
  installation files. Added a read-only synthetic-name Git ignore regression;
  example configuration remains trackable. No runtime/schema/version change.

## 2026-11-06 15:07 CET - v2.34

- F03: privileged deployment validates the original backup path and every
  existing ancestor before creating/chmodding snapshots. Rejects symlinks,
  non-root owners, writable ancestry, dot components and filesystem-root targets;
  normal absolute destinations and missing suffixes remain supported. Tests
  reproduce unsafe ownership/modes/symlinks without root or production files.

## 2026-11-06 15:05 CET - v2.33

- F02: select the operator's existing patched Go 1.26.10 SDK in a narrow local
  audit helper; update installation examples without raising the Go module
  minimum or changing server PATH. Rebuild/redeployment still required remotely.
- Separate scale-correctness testing from wall-clock performance: the 40k-row
  race fixture now uses Go's test deadline instead of a shared two-minute budget
  for unrelated phases. Non-race baseline passed in 3.57s; no application timeout
  or correctness assertions were relaxed. Full race/build/smoke revalidation
  passed; source/binary scans found no reachable vulnerabilities, but seven
  uncalled x/net advisories remain for the metadata-parser dependency pass.

## 2026-11-06 14:56 CET - v2.32

- F01: refuse build output symlinks/hard links before canonicalization and use
  fresh service-user temporary files for deployment/recovery. Stale predictable
  recovery paths cannot redirect copies; the live binary remains untouched until
  atomic installation. Added synthetic alias and failed-start rollback tests.

## 2026-11-06 14:48 CET - Documentation / Audit Remediation Plan

- Recorded the sixteen read-only audit findings and development-only execution
  constraints in REMEDIATION.md, including per-finding validation, compatibility,
  commit/push tracking and the outstanding operator compiler update.
- No production changes or deployment authorized; existing data/config remain
  outside test fixtures. App version unchanged for this planning entry.

## 2026-10-05 13:23 CEST - Documentation / SearXNG Startup Closeout

- Recorded operator-applied inheritance/cooldown/Yahoo News edits and subsequent
  removal of engine registration errors by making obsolete and unused Tor engine
  entries inactive. Documented remaining language deprecations, accepted optional
  limiter warning and the preflight's engine-initialization coverage limit.
- Added no-Tor overrides to the proposed compact settings so a future migration
  does not reintroduce those startup errors. Updated TODO/archive to distinguish
  completed startup cleanup from pending compaction, metadata and scheduled
  upstream-result validation.
- Clarified the accepted future Google/Yahoo News time-filter exceptions: small
  approved trials, date/age/unknown-result policy, bounded traffic, regression
  tests and opt-in rollout first. Bing News already uses the time-limited path.
  Docs-only; no app version bump, build, server changes or live search by agent.

## 2026-10-05 12:57 CEST - Documentation / SearXNG Settings Comparison

- Reviewed the full redacted operator settings against pinned upstream revision
  d48c4b5, including privacy checks, intentional Yahoo general/News enables,
  stale full-template overrides and changed engine defaults. Recorded relevant
  differences and proposed compact inheritance without publishing the attachment.
- Preserved the accepted 24-hour CAPTCHA/access-denial policy and proposed a
  three-hour rate-limit cooldown, with secret-preserving edit instructions,
  no-search preflight and metadata-only verification. Server application remains
  operator follow-up; no live settings edits, restarts or provider probes occurred.
- Expanded the opt-in news-harvest TODO to Google/Yahoo News and Bing News
  coverage evaluation, retaining mandatory time filters in existing ingestion.
  Docs-only change; app remains v2.31, with no build or version bump.

## 2026-10-05 12:35 CEST - Documentation / Google News Follow-up

- Recorded the requested future Google-News-specific harvest as an opt-in idea
  with bounded traffic and explicit publication/unknown-date policy. Operator
  inventory confirms the enabled engine lacks time filtering and is skipped by
  current day/week requests; a news category alone does not guarantee freshness.
- Reviewed operator-supplied non-secret engine/settings summaries for the planned
  defaults-based SearXNG config and Yahoo trial. No server configuration changes,
  unfiltered searches, app code changes or version bump in this pass.

## 2026-10-05 12:13 CEST - Documentation / Selective Engine Backoff Idea

- Extended the existing adaptive-backoff TODO with per-engine exclusions based
  on warnings, bounded persistent cooldowns, sparse recovery probes and Admin
  visibility. Prefer actual ingest evidence/recent checks over extra probes at
  every startup; unknown/empty engines are not automatically treated as failed.
- Checked upstream engine selection and suspension behavior: SearXNG already
  skips suspended engines, and explicit engine lists require care to avoid
  category/empty-list fallback re-enabling blocked providers. Recorded parser
  verification and synthetic tests before future implementation. No runtime
  changes, live probes, configuration edits or app version bump.

## 2026-10-05 12:07 CEST - Documentation / Field Closeout

- Recorded operator-confirmed v2.31 service/Admin/feed deployment, next scheduled
  interval and the completed Admin engine diagnostic/cooldown. Two engines
  returned usable category results while others remained blocked or failing;
  partial observed availability is not full recovery. First scheduled ingestion
  after deployment and sustained upstream behavior remain unverified.
- Added safe missing-key insertion instructions with current defaults, saved
  Admin age-limit precedence and restart/check steps. Clarified interval reset
  after service restarts and the risk of postponing automatic runs with updates.
- Updated TODO, task archive and operational evidence without publishing private
  settings/logs. No runtime/dependency changes or version bump; no additional
  live probes, scans or deployment actions in this closeout.

## 2026-10-05 11:45 CEST - v2.31

- Added an admin-only Search Engines check with immediate acceptance, background
  completion, category result counts and bounded engine observations. It samples
  news/general with a fixed query, day/page 1, across at most three configured
  instances; individual requests are spaced by at least five seconds, respect
  existing 429 cooldowns and have a three-minute job deadline. Five-minute check
  cooldown, CIDR/session/CSRF enforcement and scheduler exclusion prevent overlap
  or repeated-click bursts. No results are ingested, scored or stored as articles.
- Added the actual next scheduled ingestion time and schedule mode to Admin.
  A due scheduled run waits for a search check instead of skipping the interval;
  manual runs do not reset the timer. Checks keep ingestion history/progress
  separate, survive browser cancellation and stop on service shutdown.
- Reports distinguish contributed results, clean empty responses, rate limiting,
  CAPTCHA, access denial, timeouts and other failures without raw upstream error
  text/URLs. They are observations, not proof that absent engines are healthy.
  Updated usage/operations and added backend, scheduler, UI and browser regressions.
- Recorded operator-confirmed v2.30 deployment and successful SearXNG source/venv
  upgrade with local JSON health; actual upstream recovery remains unverified.
- Validation passed: full vet/race/Go/script/JS/binary smoke, ShellCheck and
  desktop/mobile production/development browser checks with reviewed synthetic
  screenshots. Dated source/binary vulnerability scans and npm audit reported no
  vulnerabilities; no real engine probes were performed by the agent.

## 2026-10-05 11:14 CEST - v2.30

- Made SearXNG updater revision reporting noninteractive: bypass Git pagers,
  disable log signature verification and credential prompts. The operator's
  preflight passed settings checks then terminated after a delay; an interactive
  Git wait is a suspected cause, not yet confirmed on the server.
- Added explicit revision-report progress and phase-specific timeout/failure
  messages while retaining the existing safety deadlines and recovery behavior.
  Legacy-settings warnings remain nonfatal; preflight never stops the service.
- Added synthetic timeout and real-Git pseudo-terminal pager regressions and
  updated operational guidance. Local script/Go validation and a fresh build
  passed; successful real-server preflight still needs operator confirmation.

## 2026-10-05 10:47 CEST - v2.29

- Added configurable per-request search pacing (5 seconds plus 0..2 seconds
  jitter by default), including pages/categories/time ranges and failover.
  Existing topic delays remain separate; missing keys inherit defaults without
  rewriting config. Topic logs separate active work and pauses; run totals include
  waiting. Both manual and scheduled runs have a cancellable two-hour safety bound.
- Added an administrator-controlled SearXNG updater for the inventoried pyenv/
  source layout. It checks launch/settings contracts, prepares separate candidate
  source/environment as the service user, retains secret-restricted snapshots and
  previous paths, then switches/restarts with local JSON health and source/venv
  recovery. Existing settings, unit and base Python are never replaced; manual
  rollback and optional two-query checks are documented. No production update
  or private settings access was performed by the agent.
- Added synthetic update/preflight/failure/rollback, secret-safe settings and
  request-pacing/cancellation regressions. Updated usage, deployment and safety
  instructions; archived updater implementation and recorded v2.28 field evidence.
  Adaptive engine backoff, clearer partial-failure summaries and application-server/
  legacy-settings modernization remain separate TODO items. Local health/pacing
  does not imply upstream blocks recovered.
- Validation passed: vet/race/Go/script/JS/binary smoke, ShellCheck, standard-library
  Python checker tests and all four desktop/mobile production/development browser
  runs. Dated Go source/binary scans and npm audit reported no vulnerabilities;
  scope and remaining real-server checks are recorded in MAINTENANCE.md.

## 2026-10-05 09:40 CEST - v2.28

- Archive Preview now shows both newly archived and restorable row counts using
  the same eligibility predicates as Apply. Added restoration regressions that
  preserve duplicate/manual-hide states and prove restored high raw scores can
  rank below fresher cards without being lost. Clarified this in Admin and docs.
- Reading By Domain now merges subdomains with the existing bundled public
  suffix list before filtering to two or more positive reads and limiting to
  200 groups. Stored sources and domain rules remain unchanged. Simplified
  column labels to Hidden and Shown, documented exposure versus scroll tracking,
  and added empty-state, aggregation/cap, escaping and browser checks.
- Recorded operator-confirmed v2.27 deployment, First seen display, fresher
  ordering and domain report, plus the completed read-only SearXNG inventory.
  SearXNG itself was not updated; its installation-specific updater remains TODO.
- Validation passed: vet/race/Go/script/JS and binary smoke, production/development
  desktop/mobile browser checks with screenshot inspection, and dated source/
  binary govulncheck plus npm audit (no reported vulnerabilities). No dependency
  versions or private production data were changed.

## 2026-10-05 08:58 CEST - v2.27

- Added immutable first-seen timestamps, recovered from existing row creation on
  upgrade. Last ingestion and user seen/read remain separate. New/stronger search
  evidence stops adding points after the initial configurable story window
  (36 hours by default), including later syndicated copies; historical score
  baselines and explicit topic/rule/vote edits remain intact.
- Default feed age is now 30 days, using the earliest story discovery or earlier
  publication evidence. Freshness-adjusted ranking favors newer eligible stories
  without rewriting scores or bypassing minimum-score gates. Admin can preview
  and apply another day limit, such as 90; age archives are separate, retained,
  reversible state and do not count as dislikes or handled stories.
- Added bounded publication-date enrichment, sharing secure publisher fetches
  with thumbnails and including date-only candidates. Persisted retry timing
  limits repeated failures. Parse explicit publication metadata, reject ambiguous
  structured dates, and label unknown publication as First seen on cards.
- Added an authenticated on-demand Reading By Domain report. Positive article
  hints combine read/useful without double counting; deliberate hides override
  prior clicks. Automatic filters are not dislikes. Fixed read timestamps being
  manufactured by non-read actions, and keep archived rows out of active counts.
- Added a read-only SearXNG inventory helper and documented server confirmation
  before an installation-specific updater. Recorded layered fuzzy dedupe,
  coverage-fatigue suppression and bounded domain preferences as future work.
  Existing private config/data were not accessed or overwritten.
- Added migration/window/age/rank/metadata/report/auth/CSRF/UI regressions and
  expanded synthetic 40,000-row checks. Race/vet/script/browser validation and
  dated source/binary vulnerability scans are recorded in MAINTENANCE.md;
  production deployment and publisher/SearXNG behavior remain operator checks.

## 2026-09-12 16:16 CEST - v2.26

- Upgraded modernc.org/sqlite v1.39.1 to v1.58.0, embedding SQLite 3.53.4 instead
  of 3.50.4, with the exact required libc v1.75.6 and related module updates.
  The Go minimum remains 1.26.8; existing config and database schema are unchanged.
- Added a repeatable synthetic old/new engine file-compatibility test covering
  persisted scoring/rule/date/hide data, counters, WAL, foreign keys, transaction
  rollback and integrity. Existing databases need no manual conversion or import.
- Rewrote the backup path permission conditional explicitly after Shellcheck
  0.11.0 flagged its chained form; security checks and behavior are unchanged.
- Documented bundled-engine versus system CLI versions and the unchanged remote
  deployment procedure. Archived the declined CI/restore-drill suggestions and
  recorded operator-managed TLS and successful v2.25 remote deployment.
- Validation passed: vet/race/unit tests, Shellcheck, script/binary smoke tests,
  cross-driver compatibility and production/development desktop/mobile browsers.
  Synthetic full-hide latency was about 204 ms versus 221 ms before the upgrade;
  source/binary govulncheck and npm audit reported no vulnerabilities on this date.

## 2026-09-12 15:53 CEST - v2.25

- Added locked, developer-only Playwright/Chromium validation for actual production
  and development binaries on desktop/mobile, using isolated synthetic data and
  fake SearXNG. Covers auth, assets, console/layout, dates, story groups, upvotes,
  background domain hides, pagination and screenshots; no production state is used.
- Added repeatable browser setup/testing and offline/online tool inventory helpers.
  Build/check scripts now respect the operator's PATH before older Go fallbacks.
  Kept the existing Go 1.26.8 minimum and runtime dependency versions unchanged.
- Extended security checks with versions/timestamps, verbose source advisory
  details, optional built-binary scanning and npm audit including dev dependencies.
  Added regression tests for compiler selection and failed scan/update reporting.
- Documented monthly maintenance, official release checks, lockfile reproduction,
  browser download/OS prerequisites, scan limitations and remote rebuild/health
  verification. Recorded SQLite upgrade candidates for separate compatibility review.
- Validation: Go vet/tests/race, script and binary smoke checks; production and
  development desktop/mobile browser tests; source/binary govulncheck and npm audit.
  Dated scans reported no vulnerabilities, not a guarantee of permanent safety.

## 2026-09-10 20:31 CEST - v2.24

- Fixed slow Hide This/Hide Domain actions that canceled during retroactive
  scoring on larger databases. Rule edits now evaluate only the changed rule,
  update changed effects, and reconsider affected duplicate groups. Topic edits
  reuse the existing rule ledger instead of rematching every rule.
- Hide requests return an immediate authenticated, CSRF-protected acceptance;
  a bounded service-owned job completes the transaction independently of the
  browser connection. Status polling remains available while SQLite is busy.
  Repeated request IDs reuse the same job, with a bounded in-memory result cache.
- Added card-local progress, immediate menu closing, explicit acceptance and
  uncertain-network-result messages. Cards are removed after confirmed completion;
  readers can continue reading or close the page while the backend works.
- Added cancellation, authentication, retry, shutdown, completion-cache and UI
  regression tests, plus a reusable 40,000-article/80-rule scale test. On the
  development machine, a full hide affecting 400 matches took about 235 ms without
  race instrumentation; this is a synthetic measurement, not a server guarantee.
- Recompute affected fractional scores from their evidence ledger, avoiding
  cumulative rounding drift when large penalties are removed at feed thresholds.
- Preserve retry IDs after interrupted/malformed hide responses and ignore old
  session responses so delayed polling cannot clear a newer login.
- Documented background-hide behavior and diagnostics. Field testing of v2.23
  confirmed publication dates display when present and thumbnail enrichment works;
  missing upstream dates remain omitted rather than invented.

## 2026-09-10 19:10 CEST - v2.23

- Completed the review follow-up with transactional, baseline-preserving scoring:
  repeated identical search hits no longer inflate scores; current topic weights
  and negative-rule effects are reversible on unread candidates. Rule counts are
  distinct matches going forward, and hide actions no longer double-apply penalties.
- Added conservative normalized-title story groups with expandable Other sources.
  Automatic duplicate hides no longer suppress their own winner; representatives
  are reconsidered after rule/headline/key changes, handled history is preserved,
  and the permanent counter counts each article only once.
- Fixed publication-date parsing/display, including legacy SQLite Go timestamps,
  timezone-bearing upstream dates and unknown-date handling. Empty newer results
  do not erase known dates. Unknown publication dates are never invented.
- Preserved identity-bearing URL query parameters while removing known tracking
  parameters; upgraded derived identities without deleting legacy rows.
- Hardened article metadata requests against SSRF with DNS-pinned public-only
  connections and redirect checks. All SearXNG redirects are rejected;
  local SearXNG remains supported. Replaced fragile metadata parsing with an HTML
  tokenizer and corrected split Brave thumbnail URL decoding.
- Made manual ingestion asynchronous and service-owned, with authenticated,
  CSRF-protected feed refresh/status polling, cooldown handling and orderly shutdown.
  Empty results differ from failed requests; partial results survive later failures
  and bounded diagnostics expose request/engine/storage/maintenance failures.
- Enforced valid CIDRs/config values, exclusive config creation, strict bounded
  request JSON, foreign keys, stable editor IDs, idempotent positive actions,
  rolling session cookies, safer logout/error UI and restrictive browser headers.
- Added version/config-check CLI modes and nonzero exit on listener failure.
  Deployment now builds/checks before stopping, retains SQLite/config/binary
  snapshots, swaps atomically and attempts binary recovery without restoring data.
  Privileged orchestration is administrator-controlled; service code runs unprivileged.
  The standalone backup helper refuses ownership transfers and unsafe root destinations.
- Added reusable format/test/check/build/security/backup/smoke scripts and regression
  coverage for legacy upgrades, scoring, story reconciliation, dates, SSRF,
  authentication, scheduling, browser actions and deployment failure recovery.
- Updated Go minimum to 1.26.8 and added `golang.org/x/net/html` v0.59.0.
  Aligned install/update/recovery, usage, SQL diagnostics and SearXNG documentation;
  documented the eight-request day/week news/general matrix without unsupported
  page-size claims. Added RSS/Atom to future ideas; fuzzy matching stays deferred.

## 2026-09-10 18:18 CEST - Docs Note (no version change)

- Documented native patch editing, effective session permission checks, and
  scoped approvals in `AGENTS.md` after diagnosing read-only versus
  workspace-write session differences.
- Established a single-writer default for agent collaboration and reusable
  validation commands to avoid unnecessary per-file and interpreter prompts.

## 2026-05-26 11:57 CEST - Docs Note (no version change)

- Cleaned active task list:
  - removed thumbnail enrichment runtime-budget cap from `TODO.md`
  - archived it in `FINISHED_TASKS.md` as intentionally closed because existing score/per-run caps are sufficient in field use
- Agent workflow docs:
  - clarified that completed, skipped, dropped, or intentionally closed TODO items belong in `FINISHED_TASKS.md`

## 2026-05-26 11:45 CEST - v2.22

- Feed header version label formatting:
  - removed extra `v:` prefix in user-page version text
  - now displays cleanly as `v2.22`

## 2026-05-26 11:42 CEST - v2.21

- Fixed feed-version visibility on user page:
  - `/api/login` and `/api/session` now both return `build_version`
  - ensures version label next to `Sign Out` renders for both fresh login and restored sessions

## 2026-05-26 11:26 CEST - v2.20

- Feed card action UX:
  - after `👍 Useful`, the card remains visible (unchanged behavior) and the per-card menu now closes automatically
- Feed header session/build visibility:
  - user API responses now include `build_version`
  - main `/` page now shows app version next to `Sign Out` while signed in

## 2026-05-25 20:18 CEST - Docs Note (no version change)

- Documented local wrapper update-script arguments:
  - `./scripts/run_remote_update.sh -ip <host_or_ip> -user <ssh_user>`
  - examples added in both `README.md` and `INSTALL.md`
- Cleaned `TODO.md` thumbnail follow-up scope:
  - removed on-demand thumbnail-refresh endpoint item
  - removed per-domain thumbnail cooldown/cache item
  - kept runtime-budget cap item as optional future tuning

## 2026-05-25 20:10 CEST - v2.19

- Fixed runtime version consistency:
  - updated `internal/buildinfo/buildinfo.go` version string to `v2.19` so startup/admin build output matches changelog release
- Remote update helper usability:
  - `scripts/run_remote_update.sh` now supports optional arguments:
    - `-ip <host_or_ip>`
    - `-user <ssh_user>`
  - interactive prompts remain as fallback when args are omitted
- Docs update:
  - updated `README.md` and `INSTALL.md` examples for argument-based remote update usage

## 2026-05-25 20:02 CEST - v2.18

- Admin session stability hardening:
  - admin session validation no longer hard-fails on client IP drift (IPv4/IPv6/WiFi changes)
  - admin session now uses sliding TTL refresh on valid activity
  - `/admin/api/session` now refreshes admin cookie expiry to keep browser/session state aligned
- Admin ingestion status visibility:
  - status API now returns `last_messages` (last two progress lines)
  - admin UI ingestion panel now renders `last_messages` while keeping `last_message_at`
- Docs/task alignment:
  - updated `USAGE.md` for admin session and `last_messages`
  - cleaned `TODO.md` (removed completed admin-session follow-up)
  - moved completed tasks into `FINISHED_TASKS.md`

## 2026-05-25 19:42 CEST - v2.17

- Ingest error semantics improved for zero-result topics:
  - when all configured instances are reachable but return no results for a query, ingest now treats that as `results=0` (non-error) instead of logging `no searx instance available`
  - real fetch/rate-limit failures remain logged as errors
- Admin version visibility improvement:
  - `build_version` is now shown in admin `Article Status Counts` panel
  - existing build metadata remains visible in ingestion status

## 2026-05-25 19:11 CEST - v2.16

- Added high-score thumbnail enrichment for empty-thumbnail unread rows:
  - new config key `thumbnail_refresh_min_score` (default `60`)
  - new config key `thumbnail_refresh_max_per_run` (default `40`)
  - during ingest, selected unread rows are scanned for article-page metadata images (`og:image`, `twitter:image`, `twitter:image:src`, `link rel=image_src`)
  - thumbnail updates use set-if-empty semantics to avoid overwriting existing thumbnails
- Config/docs updates:
  - added new keys to defaults, validation, missing-key warnings, and `config.example.json`
  - updated `README.md`, `INSTALL.md`, and `USAGE.md` with thumbnail enrichment behavior/settings
- Task tracking updates:
  - moved completed thumbnail refresh task from `TODO.md` to `FINISHED_TASKS.md`
  - added follow-up TODO for optional manual/admin thumbnail enrichment controls

## 2026-05-25 18:28 CEST - v2.15

- Runtime build/version visibility:
  - startup log now includes build info (`version`, `commit`, `built_at`)
  - admin status API now exposes build metadata under `build`
  - admin UI ingestion panel now shows current running build line for quick deployment verification
- Update script output cleanup:
  - removed nested/mixed step counters from `scripts/update_remote.sh` and `scripts/run_remote_update.sh`
  - kept clear section markers with blank-line separation while making sequence linear and easier to follow
- Docs update:
  - `USAGE.md` now mentions build metadata shown in admin ingestion status panel

## 2026-05-25 18:21 CEST - Workflow Note (no version change)

- Improved verbosity of remote update scripts:
  - added clear step-by-step section `echo` messages in `scripts/update_remote.sh` and `scripts/run_remote_update.sh`
  - added blank lines before each logical section to improve readability during interactive runs
  - remote wrapper output now clearly labels stop/build/start/status/log phases

## 2026-05-25 18:12 CEST - Workflow Note (no version change)

- Fixed remote update scripts for environments where `discover` is not in sudoers:
  - `scripts/update_remote.sh` is now build-only (`git pull`, `go mod tidy`, `go build`) and does not call `sudo`
  - `scripts/run_remote_update.sh` now handles service stop/start/status/logs with caller's sudo rights and runs build step as `discover`
- Updated `INSTALL.md` section `7` to document the corrected permission model and script responsibilities.

## 2026-05-25 18:05 CEST - Workflow Note (no version change)

- Hardened `scripts/run_remote_update.sh` to handle missing remote execute bit:
  - now runs remote `chmod +x /home/discover/apps/discover/scripts/update_remote.sh` before executing it
  - avoids `Permission denied` after pull when execute permissions are not preserved on remote checkout

## 2026-05-25 17:38 CEST - Workflow Note (no version change)

- Added remote-build update scripts:
  - `scripts/update_remote.sh` (run on server as `discover` user)
  - `scripts/run_remote_update.sh` (run locally to trigger remote script over SSH)
- Removed previous local-binary copy deploy helper and switched docs to script-first remote update flow.
- Updated `INSTALL.md` section `7` and `README.md` update section to use the new scripts and keep manual fallback documented.

## 2026-05-25 17:18 CEST - v2.14

- Thumbnail reliability improvements (no DB migration required):
  - feed-read normalization now decodes Startpage proxy thumbnails (`/av/proxy-image`) via `piurl` when valid
  - feed-read normalization now decodes Brave proxy thumbnails (`imgs.search.brave.com`) from base64 path payload when valid
  - inline `data:image/...` thumbnails are preserved as-is
- Rendering fallback for broken images:
  - feed cards now remove failed `<img>` elements on load error instead of showing broken placeholder icons
- Ingest thumbnail behavior adjustment:
  - ingest now keeps original thumbnail source URL shape in DB (validated/safe forms only) rather than rewriting proxy forms
- Docs/task updates:
  - updated `USAGE.md` thumbnail behavior notes
  - moved completed thumbnail fallback/diagnostics tasks from `TODO.md` to `FINISHED_TASKS.md`
  - added new active TODO for optional thumbnail refresh of currently empty-thumbnail rows

## 2026-05-25 11:03 CEST - Docs Note (no version change)

- Added `FINISHED_TASKS.md` and moved recently completed TODO items there
  (thumbnail backfill, feed action UX consistency, and user-session stability
  task closure details).
- Kept only active follow-up work in `TODO.md` per project workflow.

## 2026-05-25 10:58 CEST - v2.13

- Ingest URL-dedupe thumbnail backfill refinement:
  - when an existing article already has a thumbnail, ingest no longer overwrites it
  - thumbnail is now backfilled only when stored thumbnail is empty and new ingest hit provides one
- Feed action UX update:
  - positive actions (`👍 Useful`, click/read) no longer remove cards immediately from current batch view
  - negative actions continue removing cards immediately (`👎 Hide`, `🚫 Hide This`, `🌐 Hide Domain`)
- User session stability improvements:
  - user session TTL increased to 90 days
  - user session now uses sliding refresh on valid activity
  - user session validation/CSRF checks no longer hard-fail on remote IP drift (helps local WiFi/IPv4-IPv6 edge cases)
  - `/api/session` now refreshes user session cookie expiry on successful session restore
- Docs/task updates:
  - updated `USAGE.md` with action-visibility and session behavior notes
  - updated `TODO.md` by removing completed items and keeping admin-session follow-up as an active task

## 2026-05-25 09:52 CEST - Docs Note (no version change)

- Expanded `TODO.md` with newly requested backlog items:
  - thumbnail backfill on URL-dedup ingest hits
  - optional thumbnail-focused fallback fetch strategy
  - broken thumbnail rendering diagnostics task
  - feed action UX consistency for positive vs negative actions
  - session stability / long idle timeout investigation
  - optional deferred offline action queue idea
- Updated `AGENTS.md` git workflow wording to explicitly require multiline
  commit messages (summary + short details).

## 2026-05-25 09:27 CEST - Docs Note (no version change)

- Added project-specific `AGENTS.md` to align repository workflow with the
  coding skill rulebook and current Discover docs.
- Documented explicit read-first order, version/changelog policy, build/format
  defaults, git workflow, and Discover-specific doc-sync expectations for future
  agent sessions.
- Updated `README.md` project docs index to include `AGENTS.md`.

## 2026-02-22 09:47 CET - v2.12

- Admin UI cleanup for dense lists:
  - Topics and Negative Rules panels are now collapsible via arrow toggles
  - both sections are collapsed by default after sign-in to reduce visual clutter
  - expand only when you want to view/edit those lists

## 2026-02-22 09:29 CET - Docs Note (no version change)

- Added service diagnostics logging commands to install docs:
  - `journalctl -u discover --since today`
  - date-range filtering via `--since` / `--until`
  - tailing recent lines via `-n`
  - live follow mode via `-f`
- Added README pointer to `INSTALL.md` diagnostics section.

## 2026-02-22 09:23 CET - v2.11

- Added admin-triggered retroactive dedupe API and UI action:
  - new endpoint: `POST /admin/api/dedupe`
  - new admin button: `Run Retroactive Dedupe`
  - scans whole unread set and applies title-key duplicate suppression
- Retroactive dedupe behavior:
  - when non-unread history exists for a title key, all unread matches are hidden
  - when only unread duplicates exist for a title key, highest-score unread is kept and others are hidden
- Added persistent dedupe counter in DB settings:
  - cumulative all-time hidden duplicate count stored as `app_settings.dedupe_hidden_total`
  - counter increments on ingest-time dedupe and admin retroactive dedupe
  - exposed in `/admin/api/status` and shown in `Article Status Counts` as `dedupe_hidden_total`
- Docs updates:
  - updated `README.md` and `USAGE.md` with retroactive dedupe and persistent counter behavior

## 2026-02-22 09:15 CET - v2.10

- Added ingest-time title duplicate suppression for unread entries:
  - title key is normalized as lowercase alphanumeric-only text
  - key uses configurable prefix length via new `dedupe_title_key_chars` (default `50`)
  - within a single ingest run, the highest-score duplicate is kept unread and the rest are auto-marked `hidden`
  - if a matching title key already exists in non-unread history (`seen`, `read`, `useful`, `hidden`), newly ingested matches are auto-marked `hidden`
- Added ingest progress logging for title dedupe results:
  - reports same-run hidden count and historical-match hidden count
- Config/docs updates:
  - added new config key `dedupe_title_key_chars` to defaults and `config.example.json`
  - updated `README.md`, `USAGE.md`, and `INSTALL.md` with dedupe behavior and configuration details

## 2026-02-20 - v2.9

- Feed card metadata update:
  - added human-friendly relative publish-time label (`today`, `yesterday`, `N days/weeks/months ago`) when publish date is available
  - if publish date is missing/invalid, date text is omitted entirely and card meta remains `domain | score`

## 2026-02-20 - v2.8

- Fixed feed hide-action penalty prefill source:
  - `/api/login` and `/api/session` (user auth endpoints) now return `hide_rule_default_penalty`
  - feed popup penalty defaults now correctly follow `config.json` value (fallback remains `10`)

## 2026-02-20 - v2.7

- Feed negative-action improvements:
  - renamed menu action to `Hide This`
  - added new `Hide Domain` action that extracts URL hostname automatically
  - both actions now prompt for editable penalty (prefilled from config default)
- Added config key `hide_rule_default_penalty` (default `10`) used by feed hide-action penalty prefill.
- User auth API enhancements:
  - `/api/login` and `/api/session` now return `hide_rule_default_penalty` for feed UI defaults
- Negative rule update behavior corrected:
  - updating an existing rule now reapplies penalty by delta for current unread entries
  - disabling a rule reverses its unread penalty effect by delta
  - retroactive `applied_count` increments only on positive-penalty applications

## 2026-02-17 - v2.6

- Feed selection hardening:
  - added `feed_min_score` config filter to exclude low-score unread items from user feed query
  - added second-pass feed dedupe by normalized subject/title to suppress repeated story headlines
- Scheduler frequency improvements:
  - added configurable interval mode via `ingest_interval_minutes` (default 120 minutes)
  - daily mode remains available via `daily_ingest_time` when interval mode is disabled (`ingest_interval_minutes=0`)
- Ingestion expansion for more coverage:
  - for each topic, ingest now requests both `categories=news` and general search
  - ingest now requests both `time_range=day` and `time_range=week`
  - ingest now requests page 1 and page 2 with larger page size (`count=50`)
- Feed empty-state refresh:
  - added user endpoint `/api/feed/refresh` to run manual ingest from feed UI
  - `Load Next` now triggers refresh when zero cards are returned, while honoring running/cooldown guards
- Scheduler/API consistency:
  - introduced explicit cooldown error sentinel handling for both admin/manual and feed-triggered refresh paths
- Docs/config updates:
  - added new keys to config/docs/examples: `ingest_interval_minutes`, `feed_min_score`
  - updated usage docs with new ingest scope and refresh behavior.

## 2026-02-16 - v2.5

- Ingest query fallback fix:
  - when `categories=news` returns HTTP 200 with zero results, ingest now falls back to general search instead of stopping early
  - improves coverage for `site:...` queries and other niche filters that may be missing from the news category

## 2026-02-16 - Docs Note (no version change)

- Clarified rule-token syntax in docs:
  - `get+off` is equivalent to `get off`
  - token order does not matter (`get off` == `off get`)

## 2026-02-16 - v2.4

- Admin auth/session improvements:
  - admin session cookie lifetime increased to 24 hours
  - added admin session restore endpoint (`/admin/api/session`)
  - admin UI now restores authenticated state after page reload when cookie is still valid
- Added admin statistics (Part A):
  - topics list now shows `unread` and `total` article counts per topic
  - negative rules list now shows lifetime `applied` count
- Added negative rule applied-count tracking:
  - new DB column `negative_rules.applied_count` with safe migration
  - counter increments during ingest when a rule penalty is matched
  - counter increments during retroactive apply for unread matches
- Added `TODO.md` with future roadmap item for automatic topic suggestions from reading history.

## 2026-02-16 - v2.3

- Config behavior hardening:
  - existing `config.json` is never overwritten
  - missing config keys now emit startup warnings
  - missing keys in older configs inherit defaults at runtime
- Added new config key `auto_hide_below_score` (default `1`):
  - after ingestion, unread items with score below threshold are auto-marked `hidden`
- Improved manual ingest stability:
  - manual ingest run no longer gets canceled by request/client disconnects
- Improved rule matching behavior:
  - negative rules now use token matching (space or `+` separated words)
  - matching now applies against title/content/domain/url
  - retroactive rule application on unread entries uses the same matcher
- Feed UX:
  - `Load Next` now scrolls to top automatically
- Admin UI:
  - added direct `Open Discover` link from `/admin` to `/`
  - added concise topic/rule examples with `Learn more` docs link
- Dedupe normalization:
  - URL normalization now strips query strings before hashing to reduce duplicate links with tracking parameters
- Docs updated:
  - `README.md`, `INSTALL.md`, `USAGE.md`, `config.example.json` aligned with new config key and query/rule guidance.

## 2026-02-15 - v2.2

- Added CSRF token validation for all mutating user and admin APIs.
- Added session CSRF token exposure on login and user session restore endpoint (`/api/session`) for UI usage.
- Updated feed/admin frontends to send `X-CSRF-Token` on mutating requests.
- Protected both logout endpoints with CSRF checks as well.

## 2026-02-15 - v2.1

- Updated Discover sign-in panel behavior after authentication:
  - hide panel title, username/password fields, and Sign In button
  - keep only Sign Out visible in the panel while signed in

## 2026-02-15 - Docs Consistency (no version change)

- Aligned `README.md` and `INSTALL.md` with current split-auth model:
  - feed sign-in uses `user_name` + `user_secret`
  - admin sign-in uses `admin_secret`
- Clarified manual test flow in `INSTALL.md` to include feed sign-in after successful ingestion.
- Added explicit uninstall/remove steps in `INSTALL.md` and linked them from `README.md`.

## 2026-02-15 - v2.0

- Added end-user access protection for feed service with `user_name` + `user_secret` from config.
- Added user sign-in/sign-out endpoints (`/api/login`, `/api/logout`) with 30-day session cookie (`HttpOnly`, `SameSite=Strict`, `Secure` when TLS enabled).
- Protected all feed APIs behind authenticated user session:
  - `/api/feed`
  - `/api/feed/seen`
  - `/api/articles/action`
  - `/api/articles/click`
  - `/api/articles/dontshow`
- Updated Discover web UI with user sign-in panel and session-aware behavior (including session resume on reload).
- Fixed admin stored-XSS risk by escaping visible topic/rule text before rendering list HTML.
- Hardened ingestion link safety by accepting only `http`/`https` URL schemes during normalization.
- Added required config keys and defaults:
  - `user_name`
  - `user_secret`
  and updated docs/examples accordingly.

## 2026-02-15 - v1.9

- Admin UI now hides operational panels until authentication succeeds.
- Visible before sign-in: Sign In/Out panel and Actions log panel.
- Hidden before sign-in: Topics, Negative Rules, Ingestion, and Article Status Counts panels.

## 2026-02-15 - v1.8

- Removed lingering admin-auth compatibility fallback on protected routes: admin APIs now require valid session cookie only.
- Restricted `/admin` HTML page itself with the same CIDR policy as admin APIs.
- Added `Cache-Control: no-store` on `/admin` response to reduce browser caching of admin page state.

## 2026-02-15 - v1.7

- Security hardening for admin authentication:
  - removed query-string admin auth flow from UI/docs (`?secret=` no longer used)
  - added cookie-based admin sessions (`/admin/api/login`, `/admin/api/logout`) with HttpOnly and SameSite=Strict
  - added auth brute-force protection with failed-attempt tracking and temporary blocking
- Added `Referrer-Policy: no-referrer` for admin page and admin auth API responses.
- Updated admin UI to explicit Sign In/Sign Out flow and session-aware behavior.
- Updated docs (`USAGE.md`, `INSTALL.md`) to match the new admin sign-in flow.

## 2026-02-15 - v1.6

- Added unobtrusive “Powered by luxzg/discover” project link in both Discover and Admin page headers.
- Increased Discover card title font size by ~30% for better readability.

## 2026-02-15 - Docs Update (no version change)

- Reworked `INSTALL.md` to follow dedicated-user deployment flow:
  - create `discover` user first
  - install Go and PATH for that user
  - clone/build under user home directory
  - run systemd using the same user and home-based paths
- Kept install instructions focused on required steps only (no optional tooling additions).
- Updated Go install example in `INSTALL.md` to user-local install (`$HOME/go`) without `sudo` for tar extraction.
- Added update workflow documentation in `README.md` and `INSTALL.md` for existing `systemd` deployments (`stop -> pull -> tidy -> build -> start`).

## 2026-02-15 - v1.5

- Updated `README.md` with official project home link: `https://github.com/luxzg/discover`.
- Updated build instructions in `README.md` and `INSTALL.md` to include `git clone` + `cd discover` before build commands.
- Updated remaining install config example from public SearXNG URL to local self-hosted default (`http://localhost:8888`).

## 2026-02-15 - v1.4

- Updated default SearXNG config to local self-hosted instance:
  - `searxng_instances` default now `http://localhost:8888`
  - `per_query_delay_seconds` default now `5`
  - `per_query_jitter_seconds` default now `5`
- Applied the same defaults to `config.example.json`.

## 2026-02-15 - Pre-Push Hygiene (no version change)

- Added `.gitignore` to prevent committing local secrets/state/artifacts (`config.json`, DB/WAL/SHM, cookies, binaries, logs, IDE folders, build outputs).
- Sanitized `GITHUB.md` to replace machine/user-specific path and remote URL with placeholders for public sharing.

## 2026-02-14 - v1.3

- Updated feed card rendering so missing thumbnails no longer show a black placeholder block.
- Cards without images now allow text content to use full available width.

## 2026-02-14 - v1.2

- Added admin `edit` buttons for topics and negative rules next to delete actions.
- Edit action now prefills the Add/Update inputs (text, weight/penalty, enabled state) for quick correction/update.

## 2026-02-14 - v1.1

- Updated UI text wrapping for `<pre>` status blocks to keep long messages inside panel bounds.
- Added `pre-wrap` and aggressive word wrapping (`overflow-wrap:anywhere`, `word-break:break-word`) for admin/feed status readability.

## 2026-02-14 - v1.0

- Updated ingest run result semantics so complete fetch outage is treated as a run error.
- Ingestion now returns an error when all enabled topics fail to fetch, which populates scheduler/admin `last_error`.
- Final ingest summary message now includes `failed_topics` count.

## 2026-02-14 - v0.9

- Added ingest progress snapshot support to expose the latest ingestion progress message in admin status API.
- `/admin/api/status` now includes:
  - `ingest.state` (existing scheduler state)
  - `ingest.last_message` (latest ingest log line, e.g. topic done/all done)
  - `ingest.last_message_at` timestamp
- Updated admin UI ingestion panel to display `last_message` and `last_message_at` alongside running/source/error fields.

## 2026-02-14 - v0.8

- Improved admin manual-ingest button feedback:
  - clear disabled styling (`not-allowed` cursor, reduced opacity/saturation)
  - busy visual state and dynamic label (`Run Now (Running...)`)
- Improved manual-ingest status messaging:
  - duplicate clicks while running show explicit ignored message
  - cooldown responses are shown as `manual ingest cooldown` instead of generic failure
- Switched admin action status timestamps to local-time formatting for readability.

## 2026-02-14 - v0.7

- Added scheduler guard to reject immediate back-to-back ingestion runs for a short cooldown window after completion.
- Hardened admin manual-ingest UX against duplicate triggers:
  - disables `Run Now` while a manual request is in-flight
  - keeps button disabled while ingestion is currently running (from live status)
- Retained source-aware scheduler logs (`manual`/`scheduled`) to help diagnose run origin in repeated-run scenarios.

## 2026-02-14 - v0.6

- Improved ingestion progress logs to separate network/work duration from inter-topic delay.
- Added explicit CLI sleep log between topics: `ingest: sleeping ... before next topic`.
- Adjusted per-topic timing so `topic done ... took=...` reflects fetch/process time only (not delay).
- Updated admin UI layout so action/status messages are shown in a dedicated `Actions` panel, separate from article status counts.

## 2026-02-14 - v0.5

- Added clearer ingestion lifecycle visibility:
  - CLI logs now show ingest start, per-topic completion, and final completion with elapsed duration.
  - Scheduler logs now show run source (`manual`/`scheduled`) plus total run duration and errors.
- Added admin runtime status endpoint `/admin/api/status` with:
  - live ingest state (`running`, source, started_at, last_completed_at, last_duration_ms, last_error)
  - article status counters (`unread`, `seen`, `read`, `useful`, `hidden`)
- Updated admin UI:
  - shows live ingest state and status counters
  - polls status every 3 seconds
  - shows immediate “manual ingest requested (running...)” message when triggering manual ingestion
- Improved feed card UX:
  - card thumbnail moved to the left, title/content area on the right
  - only one action menu can be open at a time
  - tapping outside any menu closes open menus

## 2026-02-14 - v0.4

- Fixed feed retrieval robustness by parsing SQLite datetime fields from multiple storage formats in unread query results.
- Updated feed frontend to show explicit API/load/action errors instead of silently rendering empty list.
- Added feed status panel to display loaded card counts and operation outcomes.

## 2026-02-14 - v0.3

- Improved ingestion resilience against SearXNG `429` rate limits.
- Added per-instance temporary cooldown tracking using `Retry-After` (with safe defaults).
- Randomized instance order per topic to spread load.
- Added fallback query mode: try `categories=news` first, then retry without category filter.
- Improved 429 error reporting with actionable guidance when all instances are rate-limited.

## 2026-02-14 - v0.2

- Fixed admin UI auth flow for API calls by auto-using `?secret=` from page URL as request fallback.
- Prefilled admin secret input from URL secret when local saved secret is absent.
- Added explicit success/failure status messages for topic/rule add/delete and manual ingest actions.
- Clarified admin input label to indicate it is API authentication secret, not runtime credential mutation.

## 2026-02-14 - v0.1

- Initialized Go project structure for Discover service.
- Added static config bootstrap/validation, including refusal to start with default admin secret.
- Implemented SQLite migrations and persistence layer for topics, negative rules, and articles.
- Implemented SearXNG JSON ingestion with instance failover, URL normalization, dedup hash strategy, scoring, and penalties.
- Implemented fixed-time daily scheduler plus manual ingest locking.
- Implemented HTTP(S) server with feed/admin APIs and admin guard (secret + CIDR checks).
- Added embedded mobile-first feed UI and minimal admin UI.
- Added deployment and usage documentation (`README.md`, `INSTALL.md`, `USAGE.md`).
