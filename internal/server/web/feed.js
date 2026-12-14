let currentIds = [];
let currentEvents = {};
let feedView = 'standard';
try { if (localStorage.getItem('discover.feedView') === 'grouped') feedView = 'grouped'; } catch (_) {}
let authenticated = false;
let csrfToken = '';
let defaultHidePenalty = 10;
let buildVersion = '';
let nextInFlight = false;
let sessionGeneration = 0;
let hideInFlight = 0;
let authInFlight = false;
const sessionRequests = new Set();

function staleSessionError() {
  const err = new Error('Session changed; ignoring an old response.');
  err.staleSession = true;
  return err;
}

function advanceSession() {
  sessionGeneration++;
  for (const controller of sessionRequests) controller.abort();
  nextInFlight = false;
  hideInFlight = 0;
}

async function sessionFetch(url, opts) {
  const generation = sessionGeneration;
  const controller = new AbortController();
  const abort = () => controller.abort();
  if (opts.signal?.aborted) abort();
  else opts.signal?.addEventListener('abort', abort, {once:true});
  sessionRequests.add(controller);
  try {
    const response = await fetch(url, {...opts, signal:controller.signal});
    if (generation !== sessionGeneration) throw staleSessionError();
    return response;
  } catch (err) {
    if (generation !== sessionGeneration) throw staleSessionError();
    throw err;
  } finally {
    sessionRequests.delete(controller);
    opts.signal?.removeEventListener('abort', abort);
  }
}

const feed = document.getElementById('feed');
const nextBtn = document.getElementById('nextBtn');
const statusEl = document.getElementById('status');
const userAuthTitle = document.getElementById('userAuthTitle');
const userNameEl = document.getElementById('userName');
const userSecretEl = document.getElementById('userSecret');
const userLoginBtn = document.getElementById('userLoginBtn');
const userLogoutBtn = document.getElementById('userLogoutBtn');
const userVersionSpacer = document.getElementById('userVersionSpacer');
const userBuildVersionEl = document.getElementById('userBuildVersion');

async function api(url, opts = {}) {
  const generation = sessionGeneration;
  const headers = { ...(opts.headers || {}) };
  const method = String(opts.method || 'GET').toUpperCase();
  const hasBody = typeof opts.body !== 'undefined';
  if (hasBody && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }
  if (csrfToken && method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
    headers['X-CSRF-Token'] = csrfToken;
  }
  const res = await sessionFetch(url, { ...opts, headers });
  let j = {}, bodyError;
  try { j = await res.json(); } catch (err) { bodyError = err; }
  if (generation !== sessionGeneration) {
    throw staleSessionError();
  }
  if (!res.ok) {
    if (res.status === 401) {
      authenticated = false;
      csrfToken = '';
      advanceSession();
      setAuthUI();
      statusEl.textContent = 'Session expired; sign in again.';
    }
    const err = new Error(j?.error || res.statusText || `HTTP ${res.status}`);
    err.status = res.status;
    throw err;
  }
  if (bodyError) throw bodyError;
  if (!j || typeof j !== 'object' || Array.isArray(j)) throw new Error('Invalid server response; expected an object.');
  if (['/api/login','/api/session'].includes(url) && (typeof j.csrf_token !== 'string' || !j.csrf_token.trim())) {
    throw new Error('Invalid session response; reload before retrying sign-in.');
  }
  return j;
}

function esc(s) {
  return String(s || '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}

function publishedLabel(v) {
  if (!v) return '';
  const d = new Date(v);
  if (!Number.isFinite(d.getTime()) || d.getUTCFullYear() < 2000) return '';
  const now = new Date();
  const dayMs = 24 * 60 * 60 * 1000;
  if (d.getTime() > now.getTime() + dayMs) return '';
  const days = Math.round((Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()) - Date.UTC(d.getFullYear(), d.getMonth(), d.getDate())) / dayMs);
  if (days <= 0) return 'today';
  if (days === 1) return 'yesterday';
  if (days < 14) return `${days} days ago`;
  if (days < 60) return `${Math.floor(days / 7)} weeks ago`;
  if (days < 365) { const n = Math.floor(days / 30); return `${n} month${n === 1 ? '' : 's'} ago`; }
  const n = Math.floor(days / 365); return `${n} year${n === 1 ? '' : 's'} ago`;
}

function safeLink(raw) {
  try { const u = new URL(raw); return ['http:', 'https:'].includes(u.protocol) && !u.username && !u.password ? u.href : ''; }
  catch (_) { return ''; }
}

function setAuthUI() {
  userAuthTitle.hidden = authenticated;
  userNameEl.hidden = authenticated;
  userSecretEl.hidden = authenticated;
  userLoginBtn.hidden = authenticated;
  userLogoutBtn.hidden = !authenticated;
  userVersionSpacer.hidden = !authenticated || !buildVersion;
  userBuildVersionEl.hidden = !authenticated || !buildVersion;
  userBuildVersionEl.textContent = buildVersion || '';
  userNameEl.disabled = authenticated || authInFlight;
  userSecretEl.disabled = authenticated || authInFlight;
  userLoginBtn.disabled = authenticated || authInFlight;
  userLogoutBtn.disabled = !authenticated || authInFlight;
  nextBtn.disabled = !authenticated || authInFlight || nextInFlight || hideInFlight > 0;
  document.getElementById('feedViewLabel').hidden = !authenticated;
  const selector = document.getElementById('feedView');
  selector.value = feedView;
  selector.disabled = nextBtn.disabled;
  if (!authenticated) {
    feed.innerHTML = '';
    currentIds = [];
    currentEvents = {};
  }
}

function card(item) {
  const img = item.thumbnail_url ? `<img class="thumb" src="${esc(item.thumbnail_url)}" alt="" loading="lazy" referrerpolicy="no-referrer">` : '';
  const pub = publishedLabel(item.published_at);
  const firstSeen = pub ? '' : publishedLabel(item.first_seen_at);
  const pubPart = pub ? ` | Published ${esc(pub)}` : firstSeen ? ` | First seen ${esc(firstSeen)}` : '';
  const sources = (item.sources || []).filter(s => safeLink(s.url));
  const otherSources = sources.length ? `<details class="story-sources"><summary>Other sources (${sources.length})</summary><ul>${sources.map(s => `<li><a href="${esc(safeLink(s.url))}" target="_blank" rel="noopener noreferrer" data-click="1" data-source-id="${s.id}">${esc(s.source_domain || s.title)}</a></li>`).join('')}</ul></details>` : '';
  const links = (item.related || []).filter(s => safeLink(s.url));
  const related = links.length ? `<details class="story-sources"><summary>Related coverage (${Number(item.related_count)})</summary><p>Matched: ${esc(item.event_reason)}</p><ul>${links.map(s => `<li><a href="${esc(safeLink(s.url))}" target="_blank" rel="noopener noreferrer" data-click="1" data-source-id="${Number(s.id)}">${esc(s.title)}</a> · ${esc(s.domain)}</li>`).join('')}</ul>${item.related_count > links.length ? '<small>Showing the highest-ranked available links.</small>' : ''}</details>` : '';
  return `<article class="card" data-id="${item.id}">
    ${img}
    <div class="card-body"><a class="card-link" href="${esc(safeLink(item.url))}" target="_blank" rel="noopener noreferrer" data-click="1">
      <div class="card-main">
        <h3 class="card-title">${esc(item.title)}</h3>
        <div class="card-source">${esc(item.source_domain || 'unknown')} | score ${Number(item.score).toFixed(2)}${pubPart}</div>
      </div>
    </a>${otherSources}${related}<p class="card-action-status" role="status" hidden></p></div>
    <div class="menu"><button type="button" data-menu="1" aria-label="Article actions" aria-expanded="false" aria-controls="card-menu-${item.id}">⋯</button><div class="menu-panel" id="card-menu-${item.id}">
      <button data-action="up">👍 Useful</button>
      <button data-action="down">👎 Hide</button>
      <button data-action="dont" class="danger">🚫 Hide This</button>
      <button data-action="domain" class="danger">🌐 Hide Domain</button>
    </div></div>
  </article>`;
}

function setMenuOpen(menu, open, restoreFocus = false) {
  if (!menu) return;
  if (open) menu.classList.add('open');
  else menu.classList.remove('open');
  const trigger = menu.querySelector?.('[data-menu]');
  trigger?.setAttribute('aria-expanded', String(open));
  if (!open && restoreFocus) trigger?.focus();
}

async function loadFeed(view = feedView) {
  if (!authenticated) throw new Error('sign in required');
  const generation = sessionGeneration;
  try {
    const data = await api(view === 'grouped' ? '/api/feed?view=grouped' : '/api/feed');
    if (!authenticated || generation !== sessionGeneration) throw staleSessionError();
    const items = data.items || [];
    currentIds = items.map(i => i.id);
    currentEvents = Object.fromEntries(items.filter(i => i.event_id).map(i => [i.id, i.event_id]));
    feed.innerHTML = items.map(card).join('');
    statusEl.textContent = `${new Date().toISOString()} loaded ${items.length} cards`;
    if (view === 'grouped') {
      const total = items.reduce((n,i) => n + 1 + (Number(i.related_count) || 0), 0);
      statusEl.textContent = `Grouped: ${total} eligible stories on ${items.length} cards.`;
    }
    return items.length;
  } catch (e) {
    if (e.staleSession) throw e;
    if (e.status === 401) {
      authenticated = false;
      setAuthUI();
      statusEl.textContent = `${new Date().toISOString()} sign in required`;
      throw e;
    }
    statusEl.textContent = `${new Date().toISOString()} feed load failed: ${e.message}`;
    throw e;
  }
}

document.getElementById('feedView').addEventListener('change', async e => {
  if (!authenticated || authInFlight || nextInFlight || hideInFlight) return;
  const view = e.target.value === 'grouped' ? 'grouped' : 'standard';
  const generation = sessionGeneration;
  nextInFlight = true;
  setAuthUI();
  try {
    await loadFeed(view);
    feedView = view;
    try { localStorage.setItem('discover.feedView', view); } catch (_) {}
  } catch (err) {
    if (!err.staleSession && authenticated) statusEl.textContent = `Could not switch view: ${err.message}`;
  } finally {
    if (generation === sessionGeneration) { nextInFlight = false; setAuthUI(); }
  }
});

function cardActionStatus(cardEl, message) {
  const local = cardEl?.querySelector('.card-action-status');
  if (local) { local.textContent = message; local.hidden = false; }
  statusEl.textContent = message;
}

async function hideAPI(url, opts = {}) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 10000);
  try { return await api(url, { ...opts, signal: controller.signal }); }
  finally { clearTimeout(timer); }
}

function waitForHidePoll() { return new Promise(resolve => setTimeout(resolve, 1000)); }

async function waitForHide(state, cardEl) {
  const generation = sessionGeneration;
  for (;;) {
    if (!state || typeof state.id !== 'string' || !state.id || !['running', 'completed', 'failed'].includes(state.status)) {
      throw new Error('Could not confirm hide status; retry the same action to check.');
    }
    if (state.status === 'completed') return state.matched_ids || [];
    if (state.status === 'failed') {
      if (cardEl) delete cardEl.hideRequest;
      throw new Error(state.error || 'Hide was not completed; please retry.');
    }
    cardActionStatus(cardEl, 'Hide accepted. Applying hide in the background; you can keep reading or close this page.');
    await waitForHidePoll();
    if (!authenticated || generation !== sessionGeneration) throw staleSessionError();
    state = await hideAPI(`/api/articles/dontshow/status?id=${encodeURIComponent(state.id)}`);
  }
}

async function applyHideRequest(cardEl, id, pattern, penalty) {
  if (nextInFlight || hideInFlight > 0) throw new Error('Wait for the current batch or hide update to finish.');
  const generation = sessionGeneration;
  // Keep the same request ID on an uncertain network failure. A manual retry
  // checks/reuses the accepted job rather than applying another mutation.
  if (!cardEl.hideRequest || cardEl.hideRequest.pattern !== pattern || cardEl.hideRequest.penalty !== penalty) {
    const bytes = crypto.getRandomValues(new Uint8Array(16));
    const requestID = Array.from(bytes, b => b.toString(16).padStart(2, '0')).join('');
    cardEl.hideRequest = { id, pattern, penalty, request_id: requestID, visible_ids: currentIds.slice(0, 100) };
  }
  setMenuOpen(cardEl.querySelector('.menu'), false);
  cardActionStatus(cardEl, 'Submitting hide...');
  hideInFlight++;
  setAuthUI();
  try {
    const state = await hideAPI('/api/articles/dontshow', { method: 'POST', body: JSON.stringify(cardEl.hideRequest) });
    return await waitForHide(state, cardEl);
  } catch (err) {
    if (err.status === 404) delete cardEl.hideRequest;
    if (!err.status && ['TypeError', 'AbortError', 'SyntaxError'].includes(err.name)) {
      throw new Error('Could not confirm hide completion; it may still be running. Retry the same action to check.');
    }
    throw err;
  } finally {
    if (generation === sessionGeneration) { hideInFlight--; setAuthUI(); }
  }
}

async function resumeHide() {
  const generation = sessionGeneration;
  const state = await hideAPI('/api/articles/dontshow/status');
  if (state.status !== 'running') return;
  hideInFlight++;
  setAuthUI();
  try { await waitForHide(state, null); }
  finally { if (generation === sessionGeneration) { hideInFlight--; setAuthUI(); } }
}

async function initializeFeed() {
  if (nextInFlight) throw new Error('A batch is already loading.');
  const generation = sessionGeneration;
  nextInFlight = true;
  setAuthUI();
  try {
    await resumeHide();
    await loadFeed();
  } finally {
    if (generation === sessionGeneration) { nextInFlight = false; setAuthUI(); }
  }
}

userLoginBtn.addEventListener('click', async () => {
  if (authInFlight || authenticated) return;
  const username = userNameEl.value.trim();
  const secret = userSecretEl.value.trim();
  if (!username || !secret) {
    statusEl.textContent = `${new Date().toISOString()} enter username and secret`;
    return;
  }
  authInFlight = true;
  advanceSession();
  setAuthUI();
  try {
    const j = await api('/api/login', { method: 'POST', body: JSON.stringify({ username, secret }) });
    csrfToken = j.csrf_token || '';
    defaultHidePenalty = Number(j.hide_rule_default_penalty || 10);
    buildVersion = String(j.build_version || '');
    authenticated = true;
    userSecretEl.value = '';
    setAuthUI();
    statusEl.textContent = `${new Date().toISOString()} signed in`;
    await initializeFeed();
  } catch (e) {
    if (e.staleSession) return;
    statusEl.textContent = `${new Date().toISOString()} ${authenticated ? 'feed load failed' : 'sign in failed'}: ${e.message}`;
  } finally {
    authInFlight = false;
    setAuthUI();
  }
});

userLogoutBtn.addEventListener('click', async () => {
  if (authInFlight || !authenticated) return;
  authInFlight = true;
  advanceSession();
  setAuthUI();
  try {
    await api('/api/logout', { method: 'POST', body: JSON.stringify({}) });
  } catch (e) {
    if (e.staleSession) return;
    if (e.status !== 401) { statusEl.textContent = `Sign out failed: ${e.message}. Please retry.`; return; }
  } finally {
    authInFlight = false;
    setAuthUI();
  }
  authenticated = false;
  csrfToken = '';
  buildVersion = '';
  setAuthUI();
  statusEl.textContent = `${new Date().toISOString()} signed out`;
});

nextBtn.addEventListener('click', async () => {
  if (!authenticated || authInFlight || nextInFlight || hideInFlight > 0) return;
  nextInFlight = true;
  setAuthUI();
  const generation = sessionGeneration;
  try {
    if (currentIds.length) await api('/api/feed/seen', { method: 'POST', body: JSON.stringify({ ids: currentIds, ...(feedView === 'grouped' ? {events:currentEvents} : {}) }) });
    let count = await loadFeed();
    if (count === 0 && feedView === 'grouped') {
      statusEl.textContent = 'No more grouped cards. Switch to Standard for unread alternatives, or wait for scheduled ingestion.';
    } else if (count === 0) {
      statusEl.textContent = `${new Date().toISOString()} no cards left; trying ingest refresh...`;
      try {
        const accepted = await api('/api/feed/refresh', { method: 'POST', body: JSON.stringify({}) });
        statusEl.textContent = 'Ingestion running; waiting for new cards...';
        let state;
        do {
          await new Promise(resolve => setTimeout(resolve, 3000));
          if (!authenticated || generation !== sessionGeneration) return;
          state = await api('/api/feed/refresh/status');
        } while (state.running && state.run_id === accepted.state.run_id);
        count = await loadFeed();
        const outcome = ({warnings:'completed with warnings', partial:'partially completed', failed:'failed', skipped:'skipped'})[state.outcome];
        const message = state.run_id !== accepted.state.run_id ? 'Feed refreshed' :
          `Ingestion ${outcome || (state.failed ? 'failed' : 'completed')}`;
        statusEl.textContent = `${message}; loaded ${count} cards.`;
      } catch (refreshErr) {
        if (refreshErr.staleSession) return;
        statusEl.textContent = `${new Date().toISOString()} ingest refresh skipped: ${refreshErr.message}`;
      }
    }
    window.scrollTo({ top: 0, behavior: 'smooth' });
  } catch (e) {
    if (e.staleSession) return;
    statusEl.textContent = `${new Date().toISOString()} next batch failed: ${e.message}`;
  } finally {
    if (generation === sessionGeneration) { nextInFlight = false; setAuthUI(); }
  }
});

feed.addEventListener('error', e => { if (e.target.matches('img.thumb')) e.target.remove(); }, true);

async function trackArticleOpen(e) {
  if (!authenticated || authInFlight) return;
  const link = e.target.closest('[data-click]');
  const cardEl = e.target.closest('.card');
  if (!link || !cardEl) return;
  const id = Number(link.dataset.sourceId) || Number(cardEl.dataset.id);
  try {
    await api('/api/articles/click', { method:'POST', body:JSON.stringify({id}) });
  } catch (err) {
    if (!err.staleSession) statusEl.textContent = `${new Date().toISOString()} click tracking failed: ${err.message}`;
  }
}

feed.addEventListener('auxclick', async e => {
  if (e.button === 1) await trackArticleOpen(e);
});

feed.addEventListener('click', async (e) => {
  if (!authenticated || authInFlight) return;
  const cardEl = e.target.closest('.card');
  if (!cardEl) return;
  const id = Number(cardEl.dataset.id);

  if (e.target.matches('[data-menu]')) {
    e.preventDefault();
    const menu = cardEl.querySelector('.menu');
    document.querySelectorAll('.menu.open').forEach((m) => {
      if (m !== menu) setMenuOpen(m, false);
    });
    setMenuOpen(menu, !menu.classList.contains('open'));
    return;
  }

  if (e.target.matches('[data-action]')) {
    if (e.target.disabled) return;
    if (['down','hide','dont','domain'].includes(e.target.dataset.action) && (nextInFlight || hideInFlight > 0)) {
      cardActionStatus(cardEl, 'Wait for the current batch or hide update to finish.');
      return;
    }
    const actionButton = e.target;
    actionButton.disabled = true;
    const action = e.target.dataset.action;
    let matchedIds = [];
    const generation = sessionGeneration;
    const groupedDown = action === 'down' && feedView === 'grouped';
    if (groupedDown) { hideInFlight++; setAuthUI(); }
    try {
      if (action === 'dont') {
        const suggested = (cardEl.querySelector('.card-title')?.textContent || '').trim();
        const pattern = prompt('Pattern to hide (text/domain):', suggested);
        if (!pattern) return;
        const penaltyIn = prompt('Penalty weight:', String(defaultHidePenalty));
        const penalty = Number(penaltyIn);
        if (!Number.isFinite(penalty) || penalty <= 0) return;
        matchedIds = await applyHideRequest(cardEl, id, pattern, penalty);
      } else if (action === 'domain') {
        const link = cardEl.querySelector('.card-link');
        let suggestedDomain = '';
        try {
          suggestedDomain = new URL(link?.href || '').hostname || '';
        } catch (_) {
          suggestedDomain = '';
        }
        const pattern = prompt('Domain to hide:', suggestedDomain);
        if (!pattern) return;
        const penaltyIn = prompt('Penalty weight:', String(defaultHidePenalty));
        const penalty = Number(penaltyIn);
        if (!Number.isFinite(penalty) || penalty <= 0) return;
        matchedIds = await applyHideRequest(cardEl, id, pattern, penalty);
      } else {
        await api('/api/articles/action', { method: 'POST', body: JSON.stringify({ id, action }) });
      }
      if (action === 'up') {
        setMenuOpen(cardEl.querySelector('.menu'), false, true);
      }
      if (action === 'down' || action === 'dont' || action === 'domain' || action === 'hide') {
        cardEl.remove();
        currentIds = currentIds.filter(v => v !== id);
        const removed = new Set(matchedIds.map(Number));
        feed.querySelectorAll('.card').forEach(c => { if (removed.has(Number(c.dataset.id))) c.remove(); });
        currentIds = currentIds.filter(v => !removed.has(v));
        // A hidden lead need not be the only eligible member, and rules can
        // also remove nested links. Refresh without advancing this batch.
        if (feedView === 'grouped' && !nextInFlight) {
          nextInFlight = true;
          setAuthUI();
          try { await loadFeed(); }
          catch (err) {
            if (!err.staleSession && authenticated) statusEl.textContent = `Hide applied; could not reload grouped coverage: ${err.message}`;
            return;
          }
          finally { if (generation === sessionGeneration) { nextInFlight = false; setAuthUI(); } }
        }
      }
      statusEl.textContent = `${new Date().toISOString()} action applied`;
    } catch (err) {
      if (!err.staleSession) {
        const label = action === 'dont' || action === 'domain' ? 'Hide status' : 'Action failed';
        cardActionStatus(cardEl, `${label}: ${err.message}`);
      }
    } finally {
      actionButton.disabled = false;
      if (groupedDown && generation === sessionGeneration) { hideInFlight--; setAuthUI(); }
    }
    return;
  }

  await trackArticleOpen(e);
});

document.addEventListener('click', (e) => {
  if (!e.target.closest('.menu')) {
    document.querySelectorAll('.menu.open').forEach((m) => setMenuOpen(m, false));
  }
});

document.addEventListener('keydown', e => {
  if (e.key !== 'Escape') return;
  document.querySelectorAll('.menu.open').forEach(menu => {
    setMenuOpen(menu, false, true);
    e.preventDefault();
  });
});

setAuthUI();
statusEl.textContent = `${new Date().toISOString()} checking session...`;
(async () => {
  try {
    const j = await api('/api/session');
    csrfToken = j.csrf_token || '';
    defaultHidePenalty = Number(j.hide_rule_default_penalty || 10);
    buildVersion = String(j.build_version || '');
    authenticated = true;
    setAuthUI();
    await initializeFeed();
  } catch (err) {
    if (err.staleSession) return;
    if (err.status === 401 || err.status === 403) {
      authenticated = false;
      csrfToken = '';
    }
    setAuthUI();
    statusEl.textContent = authenticated ? `Feed load failed: ${err.message}. Try Load Next.` : 'Sign in to load your feed.';
  }
})();
