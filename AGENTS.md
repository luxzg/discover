# Discover Agent Instructions

Project-specific instructions for AI coding agents working in this repository.

These rules are derived from the global skill rulebook and the current project
workflow documented in `README.md`, `INSTALL.md`, `USAGE.md`, and
`CHANGELOG.md`.

## Rule Precedence

1. Direct user instructions in the current chat.
2. This file (`AGENTS.md`).
3. Project docs (`README.md`, `INSTALL.md`, `USAGE.md`, `TODO.md`, latest `CHANGELOG.md`).
4. Global skill/reference rules (including `AGENT_RULES.md` from the skill).

## Read First (Every New Session)

Read the installed `codex-coding-rules/SKILL.md`, its full
`references/AGENT_RULES.md` and applicable operations guidance before this list.
Revision `2026-11-08.2` was reread on 2026-11-13; resolve the installed revision
again rather than treating this dated record as a permanent pin. System/developer
constraints remain binding above the local rule precedence listed earlier.

Read these before substantial work:

1. `AGENTS.md` (this file)
2. `README.md`
3. Latest entries in `CHANGELOG.md`
4. `INSTALL.md`
5. `USAGE.md`
6. `TODO.md` (active ideas only)
7. `SQLITE_DEBUG.md` when debugging DB/data behavior
8. `SEARXNG.md` when touching SearXNG setup assumptions
9. `DEVELOPMENT.md` and `MAINTENANCE.md` for tooling, dependency or validation work

For a chat-free handover, start with README's Current Status and Documentation
Authority sections, then the architecture/decision notes in DEVELOPMENT.md.
REMEDIATION.md is the closed November audit ledger, not an active backlog.

Historical context docs (read-only unless explicitly requested):

- `INITIAL_PROMPT.md`
- `IDEA.md`
- `JSON_SAMPLES.md`
- `GITHUB.md`

## Scope / Safety

- Do not change app code when the user asks for docs-only work.
- Preserve unrelated working tree changes.
- Never print or commit real secrets, cookies, tokens, or private paths that
  identify user machines/services.
- Treat production logs and DB contents as sensitive; summarize when possible.
- Use destructive commands only with explicit user approval.
- Account/session migration does not authorize exporting credentials, private
  logs/DBs, changing SSH/keyring/Codex settings, or assuming saved helper approvals
  carry over. Preserve project decisions in docs, not account-specific chat state.

## Project Versioning And Changelog

- Version scheme in this repo is app versions like `v2.12` in `CHANGELOG.md`.
- Code/runtime/UI behavior changes: bump to next version and add changelog entry.
- Docs-only changes: no app version bump required, but add a docs changelog entry.
- This later policy supersedes INITIAL_PROMPT.md's original bump-every-prompt
  instruction; preserve the original file rather than editing it to match.
- Changelog entries must include date/time and timezone (for example
  `2026-02-22 09:47 CET`).
- Append entries; do not rewrite previous history unless user asks.

## Build / Validation Defaults

- Full validation: `./scripts/check.sh --race` (vet, tests, scripts, build artifact).
- Vulnerability scan: `bash scripts/security-check.sh`.
- Browser validation: `bash scripts/test-browser.sh --all` after the one-time
  `bash scripts/setup-browser.sh` (availability check, no installs).
- Release security check: `bash scripts/security-check.sh --binary` after build.
- Build deployable artifact: `./scripts/build.sh`, then `./discover --version`.
- Formatting: `./scripts/format.sh`.
- If sandbox blocks Go cache writes, use the documented helper with scoped
  approval. Keep any needed cache setup/cleanup inside that reviewed helper;
  never bypass the shared-SDK selector with an inline ENV-prefixed build.
- For docs-only changes, skip build unless user requests build/test.

## Periodic Tooling Maintenance

- Follow `MAINTENANCE.md`; when its last dated review is about a month old during
  normal work, remind the user and propose checking tools/dependencies. This does
  not authorize unattended upgrades, OS installation or production deployment.
- Prefer the newest installed stable Go under `$HOME/sdk/go*/bin` (development:
  the operator's shared SDK directory), through `scripts/tool-env.sh`. With a
  shared SDK selected, use GOTOOLCHAIN=local, not automatic compiler downloads.
  Keep PATH/legacy fallback only when no shared SDK exists, preserving older
  server installs. Never raise the module minimum merely because the compiler
  changed. Verify supported patches and actual build metadata separately.
- Future shareable SDKs/tools belong in operator-managed common locations;
  document selection and actual versions here. Discovery is not authorization
  to install/update shared tools or change other projects (2026-11-06 decision).
- Browser tests use operator-managed shared Playwright via `PLAYWRIGHT_MODULE`,
  default `$HOME/dev/playwright-tools/node_modules/playwright`, never a shadowing
  local dependency. The operator updates shared tools/browsers for all projects;
  agents do not install/update that tree without approval. Record actual versions
  each run and audit its lockfile including development dependencies. Use that
  installation's matching Chromium. This overrides earlier project-local pinning
  preferences (operator decision 2026-11-06).
- Ask the user to install missing system tools/browser OS libraries. Do not assume
  sudo or run browser installation with automatic OS dependency installation.
- Separate reachable Go findings from uncalled advisories; record dated scan
  results and failures. Offline/failed scans are not clean results.
- Browser checks must use synthetic disposable data and test-owned servers, never
  private login state. Keep artifacts ignored, stop owned servers, review screenshots
  and distinguish local deterministic coverage from external-service checks.
- Rebuild committed artifacts after compiler/dependency changes. Deploy a tested
  tagged binary (or use the server-side build fallback) and verify version,
  login and feed before claiming the running service is updated.
- CI and recurring restore drills are intentionally out of scope for this small
  project. TLS renewal/monitoring stays with the operator's existing server scripts.
  Do not repeatedly propose these unless the user changes the requirement.
- Upgrade `modernc.org/sqlite` with the exact `modernc.org/libc` version required
  by its module, not an independently selected latest libc. Run the synthetic
  `bash scripts/test-sqlite-upgrade.sh` cross-driver test for SQLite upgrades,
  alongside application tests and the hide-scale check; never use private DBs.

## Git Workflow Defaults

- Review before commit: `git status --short` and `git diff`.
- Stage intended changes together (project preference has been `git add -A`
  unless user asks otherwise).
- Use concise multiline commit messages that describe the full change set:
  summary line first, then short detail lines when useful.
- Push to the configured GitHub remote after every successful commit unless the
  user explicitly says not to push or GitHub cannot be reached. Report push
  failures and retain the local commit; do not silently leave it unpublished.

## Command Execution Discipline

- Do not stack commands with shell chaining/operators for normal workflow
  steps (for example `&&`, `||`, `;`) when steps are logically sequential.
- Run sequential operations as separate commands and wait for each command
  result before running the next one.
- Never edit a helper while it is executing: shell read offsets can become
  invalid. Finish/cancel that owned run first, edit, then restart validation.
- Do not run steps in parallel when there is an order dependency between them
  (for example stage -> commit -> push, or stop service -> build -> start
  service).
- Prefer one command per tool call unless there is a clear, safe reason to
  combine independent read-only checks.

## Editing Tools And Permissions

- Use native `apply_patch` for ordinary file edits and creation. Through
  `functions.exec`, call `tools.apply_patch` with a patch string; call
  `tools.exec_command` with an argument object for reads and commands. Do not
  assume a shell executable named `apply_patch` exists.
- Use `rg`, `cat`, or `sed` for reading/searching. Do not use ad hoc `python3`
  commands, shell redirection, or escalated shell scripts for routine edits
  that native patches can handle. Group related edits into coherent patches.
- Check the effective session sandbox and writable roots, not just Linux file
  ownership or the UI permission label. In this project's September 2026
  troubleshooting, one session was read-only while another was workspace-write;
  the same native editing tool was subject to different approval requirements.
- A writable repository does not imply writable Git metadata or unrestricted
  network access. Use ordinary workspace permissions first and request scoped
  escalation only when the operation actually requires it under tool policy.
- If ordinary edits unexpectedly require repeated approvals, pause editing and
  agent writes, identify the exact tool result and effective permission profile,
  and report the blocker. Distinguish sandbox restrictions from filesystem
  permissions, invalid patch syntax, and unmatched patch context. Do not suggest
  `chmod`, `chown`, or Full Access without evidence that it is necessary.
- Do not bypass denied edits by switching to Python, shell writes, or another
  agent. Do not promise approval-free execution when the session policy still
  requires approval, or alter Codex permission settings without user direction.
- Keep one writer by default: the coordinating agent applies edits; subagents
  inspect, review, and propose changes read-only unless the user explicitly
  approves multiple writers. Pass these constraints to every subagent.
- Use reviewed helper scripts in `scripts/` for repeated tests/builds/checks.
  Where approval is necessary, prefer a narrowly scoped reusable command rule;
  never request blanket approval for an interpreter or arbitrary shell code.
- Verify edits with `git diff` and `git diff --check` before reporting success.

## Permanent Helpers And Reusable Approvals

- Keep elevated approval requests short and stable. Put complex commands in
  permanent reviewable scripts, normally under `scripts/`, never inline code.
- Require helpers for shell operators/pipelines/background work or `-lc`, explicit
  environment/PATH/SDK/cache setup, repeated curl/wget/ss, venv interpreter paths,
  interpreter flags/extra arguments and timeout/resource wrappers.
- Bare `python3 scripts/task.py`, `node scripts/task.mjs` or
  `bash scripts/task.sh` may be approved directly. Put flags/setup inside a helper
  or dedicated wrapper. Existing scoped helpers are preferred.
- New helpers need descriptive stable names, bounded validated inputs, internal
  options/environment/cleanup, documented side effects and safe no-argument
  behavior (usage or a documented check). First approval uses only the bare
  entry point and proposes that same prefix; supported modes may follow later.
- Never wrap an approved helper in ENV prefixes, shell wrappers, pipelines or
  external timeout commands. Separate independent operations. Explain materially
  changed side effects before extending approved helpers. No arbitrary-command
  or unrestricted environment passthrough helpers; approvals never bypass scope
  or a denied operation. This is the operator's 2026-11-06 cross-project policy.

## Commit Discipline

- During an authorized multi-pass task, progress questions or connectivity/restart
  updates do not silently cancel the remaining work. Resume from the ledger,
  check for unexpected changes, and rerun interrupted checks instead of counting
  them as passes. Stop only for completion, an explicit pause or a real blocker.
- Default behavior: after any code/runtime/UI change that includes version bump
  + changelog update, commit in the same turn automatically.
- Exception: do not commit only when user explicitly says `no commit`,
  `don't commit`, or equivalent.
- When the user says `commit`, perform the commit in that same turn unless a
  hard environment blocker prevents it.
- If commit fails, report the exact error and retry when user asks; do not
  claim completion until commit actually succeeds.
- After commit, always report the commit hash and what was included.

## Versioning Verification Discipline

- For any code/runtime change requiring version bump, update all version touch
  points in the same change:
  - `CHANGELOG.md` new version entry
  - `internal/buildinfo/buildinfo.go` `Version`
- Before marking task done, verify version consistency by checking both files.
- Never announce a new version complete if runtime/buildinfo version still
  points to previous release.

## Discover-Specific Operational Notes

- Existing `config.json` must never be overwritten on startup.
- Admin and user auth are separate:
  - feed uses `user_name` + `user_secret`
  - admin uses `admin_secret`
- Ingest and dedupe behavior are user-visible and should be reflected in docs
  whenever changed.
- Keep install/update/uninstall/diagnostics commands in `INSTALL.md` aligned
  with actual workflow.
- Keep SQL/debug tips aligned in `SQLITE_DEBUG.md` when schema/behavior changes.
- Automatic duplicate hides are derived state, not evidence that a story was
  handled. Rule/headline/key changes must reconsider the representative without
  resetting the all-time dedupe counter or undoing deliberate hides.
- Preserve legacy scores as a baseline; repeated identical results must not
  inflate scores. Never substitute ingestion time for an unknown publication date.
- First-seen is immutable; existing row `created_at` is the best recoverable
  initial discovery. Keep it distinct from last ingestion and user seen/read.
  Stop new search evidence after the initial configured story window (36 hours
  by default), without disabling explicit topic/rule/vote edits. Age archives
  are reversible derived state, not dislikes or handled-story evidence.
- Reading reports treat clicks/read as positive hints, not proof of finished
  reading. Current deliberate hides override positives. Automatic duplicate,
  score and age filtering must not train domain dislikes. Implement fuzzy/event
  layers separately and conservatively. v2.49's opt-in Grouped view is
  presentation, not duplicate hiding: never propagate read, vote, rule, or
  domain-learning evidence across fuzzy matches. Keep Standard behavior intact.
- Archive restoration clears age marks only; it must not bypass handled/score/
  duplicate gates or reset dates/scores to force first-page visibility. Preview
  and apply share predicates. Main-domain report grouping is display-only, uses
  bundled public-suffix rules and merges before the read threshold/result cap;
  never broaden Hide Domain rules or rewrite stored sources for that report.
- Field-tested databases have tens of thousands of unread articles. Validate
  interactive scoring changes with `bash scripts/test-hide-scale.sh`; do not
  rematch every rule when only one rule changed or hide slow logic behind a
  larger HTTP timeout. Long-running accepted mutations must be service-owned,
  bounded, observable and independent of browser request cancellation, with
  clear acceptance versus completion messages and transactional rollback.
  The user accepts cancellation on rare service restarts; do not add a durable
  hide-job queue without a new requirement.
- Retroactive dedupe shares scheduler exclusion/shutdown with ingestion and engine
  checks. Keep its new acceptance/status endpoint memory-only, preserve the legacy
  synchronous response contract, and snapshot counters inside the transaction.
  Polling must not clear another operation's pending flags; keep busy state in
  epoch-owned variables, not only a DOM button's disabled property.
- Privileged deployment orchestration must come from an administrator-controlled
  copy. Never run service-owned scripts or candidate binaries as root. Run build,
  candidate inspection and service-checkout file operations as the service user.
- Prefer deploying a specific published GitHub Release via the backed-up updater.
  Build and test the exact static assets before publishing; do not move a
  published tag or replace its assets. Keep source deployment as a fallback and
  never clean up the server checkout or SDK as part of deployment. Only remove
  the unchanged staged binary and rotate verified Discover deployment snapshots
  after readiness (last two successes per installation; INSTALL.md section 7.2).
  Preserve failed, untracked, changed, manual and SearXNG backups.
- SearXNG upgrades use `bash scripts/searxng-update.sh` from an administrator
  checkout with sudo, never the Discover service checkout. Keep existing settings,
  secret, listener, base Python and service unit untouched. Root only orchestrates;
  Git/pip/application checks and file swaps run as the dedicated service user.
  Source/venv rollback is not authorization to restore settings or Discover data.
  Preserve snapshots/releases; reject unsupported launch/environment contracts.
  Git revision reports must be noninteractive (no pager/signature verification
  or credential prompts). Name timed-out phases instead of raising deadlines
  to hide an interactive wait; settings warnings alone do not complete preflight.
- Search pacing belongs at the HTTP request boundary, including failover, not
  only between topics. Keep waits cancellable and excluded from topic active
  timing. Do not disable engine suspensions, introduce proxy/IP rotation, or
  increase traffic to work around upstream blocking. Pacing does not imply
  recovery; distinguish API health, usable results and engine errors.
- Admin engine checks are explicit active samples, never login/polling side
  effects. Keep them admin/CSRF/CIDR protected, service-owned, bounded, paced and
  excluded from ingestion. Do not declare unobserved engines healthy, expose raw
  upstream errors or change feed scores while diagnosing. Next-run UI must expose
  the scheduler's real timer, not independently estimate a different schedule.

## Documentation Alignment Rule

When workflow or behavior changes, update relevant docs in the same task:

- `README.md` for high-level behavior/features.
- `INSTALL.md` for deployment/ops/diagnostics.
- `DEVELOPMENT.md` and `MAINTENANCE.md` for validation, periodic checks and results.
- `USAGE.md` for feed/admin usage.
- `SQLITE_DEBUG.md` for DB debugging workflows.
- `TODO.md` for active future work only.
- `FINISHED_TASKS.md` for completed, skipped, dropped, or intentionally closed
  TODO items.
- `CHANGELOG.md` for timeline entries.

When the user closes a TODO item without implementation, remove it from
`TODO.md`, add a short rationale to `FINISHED_TASKS.md`, and record the docs
change in `CHANGELOG.md`.
