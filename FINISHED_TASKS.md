# Finished Tasks

Archive of completed (or intentionally closed) TODO items.  
`TODO.md` should contain only active open work.

## 2026-12-14 - Ingestion outcomes

- Scheduled v2.54 runs confirmed that engine warnings coexist with usable
  results. Optional publisher errors still marked whole runs incomplete.
- v2.55 separates those warnings, clean empty topics and genuine errors in
  Admin and logs. Field measurement and adaptive search backoff stay in TODO.

## 2026-12-13 - Server cleanup

- Operator verified v2.54 feed and Admin access and cleaned obsolete server
  build files, retaining the live installation and two legacy recovery points.
  Future successful updates manage their own snapshots and staged binary.

## 2026-11-22 - v2.49

- Implemented the first optional event-grouping trial as a presentation layer,
  not fuzzy duplicate hiding. Field accuracy and future tuning stay in TODO.

## 2026-11-13 11:32 CET

- **Chat-Free Documentation Handover**: reconciled current docs, immutable inputs,
  accessible conversation outcomes and prior reviewer reports. Added authoritative
  status/decision guidance and preserved remaining scheduling questions as ideas.
  Current v2.48 local closure is distinct from the last recorded live confirmation.
  Documentation-only; no runtime validation, source/config/system changes,
  staging, commits or pushes.
- **Recovered Field Confirmations**: on September 10 the operator confirmed v2.24
  Hide/Hide Domain acknowledgement and completion in 1-2 seconds, visible dates and
  Other sources. On September 12 v2.26 ran with retained articles/groups/topics/
  rules. These historical confirmations do not validate the November release.
- **Previously Closed Thumbnail Follow-Ups (May 25)**: no separate on-demand
  thumbnail endpoint because normal/manual ingest already enriches images, and no
  per-domain thumbnail cooldown/cache because no observed problem justified it
  beyond existing caps. Restored the rationale to this archive, not active TODO.
  This is separate from future search-engine cooldown/backoff work.

## 2026-11-06 20:41 CET

- **November Application Audit Remediation (v2.32-v2.48)**: completed all sixteen
  findings, covering deployment path safety, patched compiler/parser dependencies,
  publication extraction, session/action/editor races, background dedupe lifecycle,
  scoring/query efficiency, exposure tracking and accessible controls. Individual
  commits and regression evidence are in REMEDIATION.md, not pending TODO items.
- **Shared Development Tools**: helpers select the newest installed stable shared
  Go SDK and operator-managed Playwright. No shared tools were installed/updated.
- **Post-Restart Release Validation**: full race/vet/script/build/smoke, 28 browser
  checks, old/new SQLite compatibility and 40k scale passed. Source/binary and
  project/shared npm scans were clean at the recorded date. Production deployment,
  publisher date coverage and everyday field behavior remain operator checks;
  advanced fuzzy/RSS/domain-learning ideas remain active in TODO.

## 2026-10-05 13:23 CEST

- **Incremental SearXNG Settings And Engine Startup Cleanup**: operator applied
  inheritance, conservative cooldowns and the Yahoo News override, then made
  obsolete/unused Tor engine entries inactive. Confirmed active service and a
  clean stop/start without engine registration failures. Remaining language
  deprecations and the optional limiter warning do not block startup. Full
  compact-settings migration, engine metadata and scheduled upstream outcomes
  are not yet verified; no additional searches were requested for closeout.

## 2026-10-05 12:57 CEST

- **Redacted SearXNG Settings Review**: compared the complete supplied config
  with installed revision d48c4b5, checked credentials/placeholders and documented
  intentional engine enables, privacy/compatibility overrides and longer
  provider cooldowns with rationale. Added incremental edits and an optional
  compact inheritance template. No live config edits or searches; applying and
  field-validating the recommendations remains operator follow-up in TODO.

## 2026-10-05 12:07 CEST

- **v2.31 Deployment And Admin Diagnostics Field Confirmation**: operator
  confirmed v2.31 in service/Admin/feed, displayed three-hour interval schedule
  and a completed engine check with readable counts/warnings and cooldown.
  One configured instance returned usable news/general results; some engines
  remained blocked or failing. Diagnostic UI and partial upstream availability
  are confirmed, not all-engine recovery or scheduled ingestion completion.
- **Explicit Config Defaults And Session Closeout**: operator added the six
  previously missing config keys and restarted. The displayed schedule reflects
  the configured interval; no further manual ingestion/probes were requested.
  Documented safe insertion, saved age-limit precedence and restart timing.
  Adaptive outcomes/backoff, settings modernization and other advanced ideas
  remain active in TODO; no runtime change or new app version in this closeout.

## 2026-10-05 11:45 CEST

- **SearXNG Updater Field Validation**: operator completed preflight and candidate
  install/switch/local JSON health on the inventoried server with Python 3.12.12.
  Original settings/unit and recovery paths retained. This closes updater launch/
  compatibility validation for that installation, not upstream engine recovery,
  settings modernization or alternative server layouts.
- **v2.30 Deployment Confirmation**: operator confirmed service/Admin/feed version,
  idle ingestion at observation. New v2.31 diagnostics/schedule UI still need field
  confirmation after deployment.

## 2026-10-05 10:47 CEST

### Completed Locally In v2.29

- **Repeatable SearXNG Upgrade**: reviewed administrator-side orchestration for
  the inventoried source/pyenv layout, separate candidate source/venv, strict
  service/settings checks, retained previous paths and explicit rollback. No
  settings/unit/OS/Python upgrade and no live server operation by the agent.
  Synthetic ordering/recovery checks cover local behavior; actual server
  compatibility and engine recovery remain operator validation.
- **Gentler Individual Searches**: added default 5-second delay plus 0..2-second
  jitter, cancellable waits, separate active/pause timing and two-hour bounded
  manual/scheduled runs. Adaptive upstream backoff and outcome wording remain TODO.
- **v2.28 Field Confirmation**: operator confirmed deployed version in service
  and both UIs, archive/restore previews, a saved 45-day limit and shortened
  main-domain reports. Ingestion populated thumbnails/publication dates; supplied
  diagnostics identify upstream suspension/errors, not database failures. No
  private report/log samples were committed.

## 2026-10-05 09:40 CEST

### Field Confirmation And Follow-up

- Operator deployed v2.27 through the remote helper and confirmed version in both
  UIs, First seen labels, fresher first-page ordering, archive preview and domain
  report. Restoration counts were observed; exact production-row visibility is
  not proven by those counts. v2.28 adds matching previews and synthetic checks
  for restoration beneath fresh higher-ranked cards.
- SearXNG inventory completed without modification: February 15 source revision,
  Python 3.12.12, expected dedicated service/source/venv and settings presence.
  Updater compatibility, launch preflight and implementation remain in TODO.

## 2026-10-05 08:26 CEST

### Completed Locally In v2.27

- **Freshness And Reversible Age Archives**: immutable first discovery,
  default 36-hour evidence window, 30-day ongoing feed age limit with editable
  Admin preview/apply and freshness ordering without rewriting historical scores.
- **Publication Date Enrichment**: capped secure publisher metadata fetches,
  shared with images, date-only candidates and explicitly labeled First seen
  fallback. Actual publisher coverage still requires field testing.
- **Reading By Domain Baseline**: on-demand authenticated Admin report with
  deliberate hides overriding read/useful hints. Adaptive ranking remains TODO.
- **SearXNG Inventory Helper**: read-only installation diagnostics without
  settings/secret contents. Real-server inventory/update remains pending.

## 2026-09-12 16:16 CEST

### Completed

- **SQLite Dependency Review And Upgrade**: v2.26 updates the embedded engine
  and matching libc; added an isolated old/new driver compatibility test. Existing
  remote data is reused without conversion. Field deployment remains operator-run.
- **Optional Shell Linting**: the operator installed Shellcheck 0.11.0; validation
  now includes it rather than skipping the lint pass.

### Intentionally Closed

- **CI And Recurring Restore Drills**: declined as excessive for this project's
  size. Keep existing local tests and deployment backup/recovery safeguards.
- **Additional TLS Monitoring Work**: handled by the operator's existing server
  scripts; no additional project tooling requested.

## 2026-09-10 19:10 CEST

### Completed

- **Conservative Story Groups And Stable Scoring**: baseline-preserving evidence
  scoring and normalized-title Other sources groups implemented in v2.23.
  Fuzzy/semantic matching remains a separate future idea, not enabled implicitly.
- **Review Follow-Up And Publication Dates**: addressed ingestion, authorization,
  metadata-fetch, deployment, date, editor and story-history correctness issues
  with automated regression tests and documented upgrade/recovery procedures.
  Browser layout and live upstream quality still require operator field testing.

## 2026-05-25 11:06 CEST

### Completed

- **Thumbnail Backfill On URL Dedup Hits**
  - Implemented in `v2.13`:
    - on URL-dedupe ingest hits, thumbnail is backfilled only when existing row has no thumbnail and new hit has one
    - existing non-empty thumbnails are preserved (not overwritten)

- **Feed Action UX Consistency**
  - Implemented in `v2.13`:
    - positive actions (`upvote`, click/read) no longer remove cards immediately from current batch view
    - negative actions continue removing cards immediately (`downvote`, `hide this`, `hide domain`)

- **Session Stability / Idle Timeout**
  - Implemented in `v2.13` (user side):
    - user session TTL extended to 90 days
    - sliding session refresh on valid activity/session checks
    - user session validation no longer hard-fails on remote IP drift
    - `/api/session` refreshes cookie expiry
  - Follow-up kept active in `TODO.md`:
    - admin-session stability verification/tuning under long-running mixed-network use

## 2026-05-25 17:18 CEST

### Completed

- **Thumbnail-Focused Fallback Fetch (Optional)**
  - Implemented in `v2.14` via feed-display normalization without DB migration:
    - Startpage proxy thumbnails (`/av/proxy-image`) now decode embedded `piurl` and use direct URL when valid
    - Brave proxy thumbnails (`imgs.search.brave.com/...`) now decode base64 payload to direct URL when valid
    - `data:image/...` inline thumbnails are preserved as-is
  - Original stored thumbnail values remain unchanged in DB; normalization is applied when serving feed items.

- **Broken Thumbnail Rendering Diagnostics**
  - Sample analysis confirmed expiring/broken proxy URLs as a practical cause.
  - Implemented frontend fallback (`img onerror`) to remove failed images from card rendering instead of showing broken placeholders.

## 2026-05-25 19:11 CEST

### Completed

- **Thumbnail Refresh For Empty Rows (Optional)**
  - Implemented in `v2.16` as ingest-time high-score thumbnail enrichment:
    - new config gate `thumbnail_refresh_min_score` (default `60`)
    - new cap `thumbnail_refresh_max_per_run` (default `40`)
    - selects unread rows with empty thumbnails above threshold and attempts metadata extraction from article pages
    - extracts `og:image`, `twitter:image`, `twitter:image:src`, and `link rel=image_src` where available
  - Updates are applied only when thumbnail is still empty at write time (`set-if-empty` safety).

## 2026-05-25 20:02 CEST

### Completed

- **Admin Session Stability Follow-Up**
  - Implemented in `v2.18`:
    - admin session validation no longer hard-fails on IP drift
    - admin session uses sliding TTL refresh on valid requests
    - `/admin/api/session` now refreshes admin cookie expiry
- **Admin Ingestion Status Readability**
  - Implemented in `v2.18`:
    - admin status API now exposes `last_messages` (last two ingest progress lines)
    - admin UI displays `last_messages` while keeping `last_message_at`

## 2026-05-26 11:57 CEST

### Intentionally Closed

- **Thumbnail Enrichment Runtime-Budget Cap**
  - Closed without implementation:
    - current controls (`thumbnail_refresh_min_score` and `thumbnail_refresh_max_per_run`) are sufficient in field use
    - thumbnail enrichment is working well enough without another runtime-budget setting
