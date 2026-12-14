# Usage

## Feed UI

- Open `/` in browser
- Sign in with `user_name` and `user_secret`
- While signed in, feed header/auth row shows current app version next to `Sign Out`
- Feed shows eligible unread stories ordered by freshness-adjusted relevance (stored score is unchanged).
- One card represents a conservative normalized-title story; expand `Other sources` for up to 20 alternate URLs. Reading an alternate also handles that story.
- **Feed view** defaults to **Standard**. Choose **Grouped (trial)** to combine
  eligible stories about the same event before choosing a page. The preference
  stays in this browser. Switching or reloading never advances a batch.
  Expand **Related coverage** to see why the headlines matched and up to 20
  ranked headline/domain links; the count includes all eligible related stories.
  **Other sources** still means the existing normalized-title match.
- To check whether grouping is doing anything without paging through cards, open
  **Admin → Feed Grouping → Generate / Refresh Report**. It compares current
  Standard cards with remaining Grouped cards, separating stories folded into a
  visible group from stories skipped because an event was already advanced.
  Retained matches can include read, hidden, or archived stories; they are not
  necessarily visible now. Examples give the current card/page position and
  a headline pair for up to three eligible events. This is a read-only snapshot
  for the default page size, not a lifetime counter or a record of prior pages.
- Grouped **Load Next** marks the displayed leads seen as usual and remembers
  the offered events, even if you didn't expand them. Later matching coverage
  of those events stays off subsequent grouped pages. Related stories aren't
  marked read/seen/hidden, don't get votes, and remain available in Standard
  subject to its usual filters. Opening a related link credits the actual
  article. Event progress is shared by this single-reader service; the view
  preference is per browser. An exhausted Grouped page does not start ingestion.
- The trial uses headline words/model numbers, known event phrases or a closely
  matching distinctive claim. It compares publication time (otherwise first
  seen) within 36 hours of a fixed anchor; ambiguous matches stay separate.
  Differently worded reports can match on a distinctive claim or measured
  specification. Shared platforms alone are not enough: a CPU going on sale
  and a partner launching racks based on it are different developments.
  A broader group must still make sense if another member becomes its lead.
  Recent eligible history from the last 45 days is indexed on upgrade.
  No topic dictionary, AI model, new service or extra searches are needed.
- Card metadata is `domain | score | Published today` or `First seen 3 days ago` when publication is unknown. A database discovery date is never presented as publication.
- Tap/click or middle-click a card/source link to open it (marks that source as `read`). Native new-tab behavior is retained. Browser context-menu opens may not emit a trackable click, so read history is not guaranteed complete.
- Card menu actions:
  - `👍 Useful` -> `useful`
  - `👎 Hide` -> `hidden`
  - `🚫 Hide This` -> prompts for pattern + editable penalty, creates/updates negative rule, retroactively adjusts unread, hides card
  - `🌐 Hide Domain` -> extracts domain from article URL, prompts editable penalty, creates/updates negative rule, retroactively adjusts unread, hides card
- Positive actions (`👍 Useful`, click/read) keep the card visible in the current batch until reload/next batch
- Read/Useful still records your action if ingestion has automatically score-hidden that already displayed card. Stale tabs cannot undo deliberate or legacy hides.
- `👍 Useful` closes the opened per-card menu automatically after action
- The `Article actions` button exposes its open/closed state to assistive tools. Use Enter/Space to open, Tab through actions, and Escape to close and return focus to the button.
- Negative actions remove card(s) from the current view after the server confirms completion
- `Load Next` marks current batch as `seen`, loads next top unread batch, and scrolls to top
- In Standard, if `Load Next` finds zero cards, feed triggers manual ingest refresh automatically (subject to scheduler cooldown/running guards)
- User session uses long-lived cookie/session refresh behavior to reduce surprise sign-outs during normal use
- `Load Next` is disabled while its request/refresh is active. Refresh ingestion returns immediately and is polled; network errors never masquerade as empty results or trigger refresh. Cooldown messages remain visible.

### Background Hide Actions

After confirming Hide This/Hide Domain, the menu closes and the card shows
submission progress, followed by an acknowledgement that the backend is applying
the hide. You can keep reading other cards or close the page: an accepted hide
does not depend on keeping the browser connection alive. The card and matching
visible cards disappear once completion is confirmed. `Load Next` waits while
the page is tracking this update so the current batch is not marked seen midway
through it. Only one rule-based hide runs at a time.
Conversely, while a batch is loading, negative actions show a wait message without
opening prompts or submitting a hide. Startup recovery/loading has the same guard.
There is no queued click to replay unexpectedly after the batch changes.

If the connection fails, the UI does not falsely claim the hide failed or
completed. Retrying the same action on that card reuses its request ID and checks
the accepted job. On reload/sign-in, the page checks for an active hide before
loading the feed. Recent completion results are cached for the last 32 jobs in
memory, not permanently; restarting the service cancels unfinished work and
rolls back its transaction. After a restart or an unavailable result, reload and
verify the rule/card state before retrying. This is not an offline action queue:
the backend must first receive and accept the request.

## Admin UI

Unreadable successful responses are reported as unconfirmed completion, not
silently treated as success. Existing drafts/lists are retained. Reload and verify
the server state before repeating a mutation whose response was interrupted.

- Open `/admin` and sign in using the Admin Secret field
- Admin routes can be CIDR-restricted by config
- Manage topics (query, weight, enabled)
- Manage negative rules (pattern, penalty, enabled)
- `Edit` retains the existing row ID, so correcting text updates rather than inserts. `Clear / New` leaves edit mode. Weight `0` is valid; negative-rule penalties must be positive.
- A pending save disables that editor's save button, not its fields or Edit/New controls. Later drafts are retained when the earlier save finishes; only the unchanged submitted draft is cleared.
- Run ingestion manually from UI
- Run retroactive title dedupe manually from UI (`Run Retroactive Dedupe`)
  - across all current `unread` items:
    - if the same key has `seen`, `read`, `useful`, manually hidden or legacy-hidden history, unread matches are hidden
    - otherwise highest-score unread is kept and remaining unread duplicates are hidden
- Automatically duplicate-hidden and score-hidden copies do not count as handled history, preventing successive dedupe runs from hiding the winner.
- Article Status Counts includes `dedupe_hidden_total` as cumulative all-time hidden-by-dedupe count
- Ingestion status includes build metadata (`version`, `commit`, `built_at`) and a **Last run** summary. It remains visible during the next run and resets on service restart. Use the journal for older runs.
- Ingestion status panel now shows the last two progress messages (`last_messages`) plus `last_message_at`
- Ingestion shows the next scheduled run in your browser's local timezone and
  the interval/daily mode. Interval timing begins at service startup; after a
  scheduled run, the next interval starts from completion. Manual ingestion
  does not shift that timer. Restarting resets the interval; repeated deployments
  can postpone the first automatic run. During an automatic run the next time is
  set when it finishes; a run due during a search check waits for that check.
- Admin session now uses sliding refresh behavior and tolerates client IP drift (similar to feed session) to reduce surprise sign-outs

### Background Retroactive Dedupe

`Run Retroactive Dedupe` acknowledges acceptance immediately, then shows completion
and counts in its own status line. Closing/reloading Admin does not cancel it;
on sign-in the page checks the in-memory job before loading database-backed panels.
Ingestion and engine checks cannot overlap this operation. Due scheduled ingestion
waits without losing its due time. Other database requests may wait while the
transaction owns SQLite; Admin avoids polling those panels until dedupe completes.

Only one dedupe runs at a time; simultaneous requests join it. The last 32 results
are retained in memory, including the latest result after completion. Lost replies
are reconciled by status checks, never an automatic resubmission. A service restart
cancels unfinished work and rolls back its transaction; verify database state
before manually retrying. Ten minutes is a safety bound, not expected latency.

The Admin UI uses POST `/admin/api/dedupe/jobs` (202) and GET on that path, optionally
with `?id=...`. The original POST `/admin/api/dedupe` remains synchronous with its
existing 200 payload for API compatibility, but also joins service-owned work.
All endpoints require Admin auth/CIDR checks and CSRF on mutations; feed credentials
do not grant dedupe access. Counters and hides commit together.

### Search Engine Check

Click **Check Search Engines** in **Search Engines**. This is an explicit active
test, not passive monitoring: it submits the fixed sample `intel cpu` once to
news and once to general, with `time_range=day`, page 1, on the first three
configured instances at most (instance numbers match config order). It uses
the normal search transport and rejects redirects. It never adds articles or
changes scores/rules. No extra config keys are required.

Acceptance is immediate; status polling shows the background result. Searches
are sequential, separated by at least five seconds plus configured jitter;
larger configured request delays are honored. The job has a three-minute bound
and a five-minute cooldown starting at acceptance. It cannot overlap ingestion;
manual/feed refresh returns a conflict while checking, and a due automatic run
waits. Closing Admin does not cancel an accepted check, but service shutdown does.
Latest results/cooldown live in memory and reset on restart; opening/polling the
panel never automatically submits searches or retries a failed sample.

The table distinguishes clean empty results, returned results, engine warnings
and transport/JSON failures. Engine names that contributed results are marked
**Returned results**; warnings have fixed classes such as CAPTCHA, Rate limited,
Access denied or Timeout. Raw upstream error strings and instance URLs are not
returned. Engine observations are capped at 50 per sample; absent engines have
unknown status, not proven availability. An engine can return results and still
report a warning; that warning takes precedence. Existing HTTP-429 instance
cooldowns are respected, not bypassed. Results reflect only these sample searches
at this time and do not establish reliable behavior for all topics/categories.

### Article Age And Archive

The default feed age limit is 30 days. In **Article Age**, enter whole days
(for example 90), click **Preview**, then **Apply Limit And Archive** and confirm.
The action saves that ongoing feed limit in SQLite and archives older unhandled
rows; it does not delete rows or modify reading/voting status. Increasing the
limit restores qualifying age-archived rows, not deliberately hidden articles.
`0` disables age filtering and restores age-archived rows. The saved Admin limit
takes precedence over `feed_max_age_days` in JSON and persists across restarts.

Every feed query enforces the active limit, even before running archive or ingest.
Ingest reads the saved limit and updates archive marks in one transaction
after enrichment. Publication dates before 2000 UTC or over 24 hours ahead
are treated as missing, including for metadata retries; a valid replacement
can fill the gap. Admin counts show archived rows
separately from unread/hidden counts. Preview counts both rows that would newly
archive and rows whose age archive would be restored at the proposed limit.
Counts include automatic duplicate/score-hidden alternatives, not distinct stories.
Read/seen/useful and deliberate/legacy hides are not archived by this action.

Age uses the earliest immutable first-seen timestamp across the conservative
story group, or an earlier known publication date. Neither a new syndicated
copy nor an updated publisher date resets the age clock. Existing rows recover
`first_seen_at` from `created_at`; only malformed creation dates fall back to
the timestamp still available in `ingested_at`. Already deleted history cannot
be reconstructed. Increasing the age limit does not guarantee previously
handled stories will reappear: existing handled-history rules still apply.
Restoring removes only the age archive. Minimum-score, duplicate and handled
filters still apply, and freshness-adjusted ordering can put a restored article
on a later page even when its displayed raw score is higher than the first card.
For example, with 7-day decay, a 60-day-old article scored 150 ranks around 15.7,
below a fresh article scored 85. Reload the feed to fetch the new eligible batch;
restoring does not change its scores, dates or deliberately recorded actions.

### Reading By Domain

Expand **Reading By Domain** and click **Generate / Refresh Report**. It queries
retained database history on demand, with up to 200 main domains ordered by
positive article count. Subdomain counts merge before filtering: for example
`www.pcmag.com` and `au.pcmag.com` become `pcmag.com`. Only merged domains with
at least two positive reads appear. Grouping uses the bundled
[public suffix list](https://pkg.go.dev/golang.org/x/net/publicsuffix), preserving
multi-label suffixes such as `co.uk` and separate hosted sites such as distinct
`blogspot.com` tenants. Stored sources and Hide Domain rules are not changed.
Read means opened; Useful and Read can overlap, but Positive
counts an article once. A current explicit hide wins over an earlier read/useful
hint. Automatic score/duplicate/age filtering is not a dislike. Unknown-origin
legacy hides are not counted as proven explicit downvotes.

Hidden counts deliberate hides, not automatic filters. Shown is recorded
exposure through read/useful or batch advancement with Load Next, not literal
scroll tracking or every rendered impression. The API's `seen` key is unchanged.
Recorded exposure remains counted after a later hide; that hide still removes
the positive-interest contribution. Existing `read_at` timestamps also preserve
exposure. Older Useful-then-hidden rows with no remaining exposure/read timestamp
cannot be reconstructed reliably and are not guessed.
Total includes
all retained rows, including duplicates and archived entries. These are article
counts, not click-event counts or guaranteed complete yearly history. Legacy
read timestamps have limited provenance; no ranking/search preferences are
automatically changed by this report yet.

## Sessions

Login fields only authenticate; change boot-time credentials deliberately in the
local config and restart to apply them. Feed/Admin are separate roles on one shared
feed, not separate per-user datasets. Client IP drift tolerance does not bypass
the Admin CIDR allowlist. Do not use historical URL-secret/header fallback flows.

Admin idle lifetime is 24 hours; feed idle lifetime is 90 days. Valid API activity
renews server state and browser cookie expiry, except that automatic Admin
status and dedupe polling do not count as activity. Leaving the tab open
does not keep Admin signed in indefinitely. Each role tracks up to 256 sessions
(soonest expiry evicted first) and 4,096 failed-login addresses. Five failures
in five minutes block an address for ten minutes. At capacity, untracked
addresses must wait for expired entries to be removed. Cookies are HttpOnly, SameSite
Strict and Secure when TLS is enabled. Credentials/tokens are not stored in
browser local storage. Server restarts invalidate in-memory sessions, so signing
in again after deployment is expected. Failed logout requests show a retry message
rather than falsely claiming the server session was removed.

## Ingestion Behavior

Feed and Admin ignore responses from older login generations. Auth transitions
abort obsolete in-flight requests and serialize login/logout, so a slow startup
probe cannot undo a fresh login or replace its CSRF state. This does not make
actions offline-capable: accepted background work remains server-owned, while an
uncertain submission still needs its existing status/retry flow.

- Scheduling modes:
  - interval mode via `ingest_interval_minutes` (default every 2 hours)
  - daily mode via `daily_ingest_time` when interval mode is disabled (`ingest_interval_minutes=0`)
- Queries are run sequentially with configurable delay+jitter
- Topic delay/jitter remains `per_query_delay_seconds`/`per_query_jitter_seconds`.
  Individual HTTP searches, including page/category/time-range changes and
  failover, additionally pause `search_request_delay_seconds` (default 5) plus
  random `0..search_request_jitter_seconds` (default 2). The first search of a run
  starts immediately; set both request keys to 0 only for intentional unpaced use.
  Missing keys inherit defaults without rewriting config. Publisher metadata
  requests use the existing separate caps/retry rules, not the search pause.
- Request pauses are logged separately; topic `took` excludes those pauses and
  `paused` reports them. Total run time includes all waiting. Manual and scheduled
  runs have a two-hour safety deadline, cancel promptly on shutdown, and cannot
  overlap. A 32-topic default run can take around half an hour; this is expected
  background pacing, not a stalled browser request.
- Query scope uses both `time_range=day` and `time_range=week`
- Ingest explicitly pulls both `categories=news` and `categories=general`
- Each query pulls pages 1 and 2: eight requests per instance/topic. There is no supported SearXNG `count` override; result volume, paging and time-filter support depend on enabled engines.
- If one SearXNG instance fails, the next is tried
- SearXNG redirects are rejected, including same-origin redirects. Configure the
  actual JSON-serving base URL, not a redirecting alias.
- A clean empty result array is success. Valid pages with provider warnings
  count toward `engine_warning_pages`, not failures. They do not trigger another
  harvest just because one engine was unavailable. If every page warned and
  none produced a usable URL, Discover tries failover or reports
  `all_pages_degraded_empty`. The Admin engine check still shows individual providers.
- Partial results are retained. The `recovered` count records previous request
  errors or cooldowns overcome by a successful harvest on another instance.
  Progress uses topic IDs, not raw search text. Fetched entries are not a
  count of newly inserted articles. Clean empty topics are counted separately
  from topics where every instance returned only degraded empty pages.
- **Completed** means no reported errors or warnings. **Completed with warnings**
  includes provider warnings, recovered searches and optional publisher fetch
  problems (such as HTTP 403, 429, timeout or oversized HTML). These alone do
  not set `last_error`. Admin separates publisher warnings from search pages;
  image and date fills may refer to the same article.
- **Partial** means an unrecovered error such as a missed topic, database write
  or maintenance failure, but other work could complete. **Failed** indicates
  cancellation, inability to list topics, or no hits saved when every topic
  failed or article writes failed. Both set `last_error`. **Skipped** means
  there were no enabled topics. A partial or interrupted run does not undo
  articles already saved.
- Failure `instance` numbers refer to the one-based position in `searxng_instances`; `topic_id` maps to Admin topics. Raw upstream response bodies and URLs are not included in failure summaries.
- Dedup is two-pass:
  - URL-based hash dedupe at ingest strips only recognized trackers/fragments, preserving identity query parameters such as `?id=123` and raw query ordering/encoding
  - ingest-time title dedupe for newly ingested unread:
    - title normalization uses lowercase alphanumeric-only key
    - first `dedupe_title_key_chars` (default `50`) are used as key prefix
    - within same ingest run, highest-score item is kept, others are hidden
    - handled history suppresses new unread copies; automatic duplicate/score hides do not
  - the same normalized key groups feed cards; this is not fuzzy/semantic matching
- Thumbnail handling in feed:
  - Startpage proxy thumbnails are normalized to direct `piurl` targets when valid
  - Brave proxy thumbnails are normalized by decoding their base64 payload when valid
  - inline `data:image/...` thumbnails are kept as-is
  - if an image fails to load in browser, card falls back to no-image rendering automatically
- High-score thumbnail enrichment:
  - during ingest, unread rows with empty thumbnails can be enriched from Open Graph and Twitter image tags, `link rel=image_src`, or a single article's JSON-LD `image` or `thumbnailUrl` (including image arrays and objects)
  - controlled by `thumbnail_refresh_min_score` and `thumbnail_refresh_max_per_run`
  - public destinations only; private/LAN/loopback/link-local addresses, unsafe redirects and environment proxy bypasses are rejected
  - metadata is parsed as HTML, including entities and relative URLs; stored original search thumbnail URLs remain unchanged by display decoding
- Date enrichment shares the secure publisher fetch with thumbnails. An additional
  `date_refresh_max_per_run` batch (default 40, 0 disables date-only candidates)
  targets missing publication dates even if images already exist. It reads
  article JSON-LD `datePublished` (including TechArticle and selected news
  subtypes), publication meta tags such as `parsely-pub-date` and `dcterms.issued`
  and explicitly marked datePublished time elements, never dateModified.
  Page-head publication tags take precedence only when they agree. Body meta/time
  dates must belong to one unambiguous article scope; sidebar/navigation/footer,
  nested comment articles and unscoped time tags are not publication evidence.
  Conflicting structured/article dates are left unknown, not guessed. Oversized
  pages are reported as response_too_large: an early complete image tag can still
  fill a thumbnail, but dates are never extracted from truncated HTML. Existing
  stored dates are not mass-repaired or reset by this change.
  The union makes at most thumbnail cap + date cap requests; shared candidates
  are fetched once and either batch can fill both missing fields. Each budget
  favors untried articles, then retries, with freshness-adjusted ranking inside
  each tier. A backlog can postpone retries. Failed/empty attempts wait at least
  a day before retry. After HTTP 429 the same publisher host is deferred for the
  rest of that run, including redirects. Deferred articles do not start a new
  retry timer. No extra lookups are made to replace deferred slots. Publication extraction
  can still fail or be inaccurate on misleading publisher markup; no full-text
  article content is stored by this enrichment.

## Query And Rule Tips

- Topic query can be plain words: `first person shooter`
- `intel+gpu` and `intel gpu` are normalized to the same search text. This convenience also means `+` is not treated as a literal character.
- Domain-focused topic query: `site:wccftech.com gpu`
- Negative rule matching is token-based (no regex):
  - `get+off` is the same as `get off`
  - `get off` is the same as `off get` (token order does not matter)
  - each token is a case-insensitive substring, not a whole-word or regex match; all tokens must exist somewhere in title/content/domain/url
- Domain block rule example: `theinformation.com`
- Negative rules apply immediately and retroactively to current `unread` entries
- Updating an existing rule penalty re-applies by delta to unread entries (for example changing `1` -> `100` applies an extra `99`)
- Rule edits evaluate only the changed rule against eligible entries; unrelated rules are not rematched. Topic edits reuse recorded rule effects.
- Disabling, renaming or deleting a rule recomputes its current effect on unread entries and known duplicate alternatives transactionally. Read/seen/useful and manual/legacy/score-hidden history is not rescored or unhidden. A duplicate alternative can become the representative when it has the highest current score.
- `applied_count` records distinct article matches per rule going forward, not each re-ingestion. Legacy counts are retained as a historical baseline.

## Scoring And Migration

New articles start with a zero baseline. For each associated enabled topic, the
score uses its current weight plus the strongest observed relevance for that
topic: `1 + max(engine_count, 1)*0.25 + searx_score*0.25 + term boosts`.
Term boosts are `0.35` for each query term found in the title and `0.1` in content
(terms shorter than three characters are ignored). Repeated identical evidence
does not accumulate. A newly matching topic or stronger evidence can increase
the score only within `score_evidence_window_hours` (default 36) of the earliest
first-seen occurrence of that story. Afterward associations, hit counts,
metadata and last-ingested diagnostics can still update, but additional search
evidence cannot add points. Topic/rule edits and explicit votes still work.
Current enabled negative rules subtract their penalty once. Useful
adds one point once; reading preserves Useful status.

Existing scores are preserved at migration, with a derived baseline that allows
future topic/rule edits without resetting feed order. Legacy scores can therefore
remain much higher than newly ingested scores. Existing high feed/enrichment
thresholds may need operator adjustment after observing the new distribution;
the app never changes your config for you.

`auto_hide_below_score` applies to all unread entries at the end of ingestion.
`feed_min_score` is checked on every feed selection. Retention deletes old rows
at/below `cull_max_score` only when unread or automatically score-hidden
and **not age-archived**. The reversible archive runs first. With an active
age limit at or below `cull_unread_days`, most old rows will therefore be
retained, not deleted. These settings are not a disk usage cap. Restored
rows can become eligible for culling on a subsequent ingestion. As before,
handled history and duplicate history are retained. Dedupe counts survive restarts
and increment only once per newly duplicate-marked article, in the same transaction.

The upgrade reindexes stored original URLs and title keys, preserving all rows.
Already lost URLs cannot be recovered. Old hidden rows become `legacy` hides
because the previous schema did not record why they were hidden; they are not
automatically resurrected. Changing `dedupe_title_key_chars` on restart reindexes
groups and reconsiders only known duplicate hides, not deliberate/legacy hides.
Re-ingested headline changes also reconcile story membership. Handled articles retain their
original title/story identity so a publisher's later headline edit cannot revive
the already handled story. Tied scores within
a story prefer the oldest article ID consistently; feed-wide sorting uses
`score / (1 + age_days / feed_freshness_decay_days)` for positive scores,
then effective date/ID. `0` decay days disables that adjustment. Minimum score
filtering and displayed score still use the stored score. Previously counted duplicates are
not counted again if the representative changes.

Known publication dates survive empty later results and are emitted as RFC3339.
Legacy Go-formatted SQLite timestamps are converted. Old publication timestamps
exactly equal to ingestion timestamps are treated as the former unknown-date
fallback; other historical fallback values cannot be identified with certainty.
No publication date is invented when neither search nor publisher metadata
supplies one; First seen remains only a discovery-date fallback. Time-filter
parameters are always sent, but engines can still return stale or undated stories.
