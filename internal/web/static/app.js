(function () {
  'use strict';

  const $ = (id) => document.getElementById(id);
  const state = {
    view: 'search',
    stack: [],           // entity viewer navigation history
    current: null,       // {kind, id, ...}
    results: [],         // current result list for export
    resultLabel: '',
    authed: false,
    accounts: [],
    displayMode: 'wall',
    // Generation counters: a slow response must never overwrite a newer one.
    searchSeq: 0,
    browseSeq: 0,
    librarySeq: 0,
    drawerSeq: 0,
  };

  const el = {};
  ['q','type','zone','sort','filter','limit','page','health','authBtn','authModal',
   'authStatus','loginForm','loginUser','loginPass','loginUse','accountList','checkAuth',
   'drawer','drawerTitle','drawerBody','backBtn','drawerWide','overlay',
   'searchResults','discoverResults','libraryResults',
   'browseZone','browseTag','browseTagSelect','browseYear','browseMonth','browseSort',
   'rankKind','rankZone','rankZoneWrap','rankPeriod','topYear','topZone',
   'browseControls','rankingsControls','top250Controls','libraryHint',
   'autoRelogin',
   'taskList','refreshTasks','clearDoneTasks','taskDelayMin','taskDelayMax',
   'listId','openListBtn','logPanel','logPause','logClear'
  ].forEach(id => el[id] = $(id));
  let taskPollTimer = null;

  // Request pacing is a random window chosen by the user, but the server
  // enforces a hard 4s floor and a 10-minute ceiling. We mirror both here so
  // the UI never promises a cadence the server will not honor.
  const DELAY_MIN_SEC = 4;
  const DELAY_MAX_SEC = 600;
  const DELAY_KEY = 'javdb_task_delay_range';
  function delayRangeSec() {
    let lo = parseInt(el.taskDelayMin && el.taskDelayMin.value, 10);
    let hi = parseInt(el.taskDelayMax && el.taskDelayMax.value, 10);
    if (!isFinite(lo) || lo < DELAY_MIN_SEC) lo = DELAY_MIN_SEC;
    if (!isFinite(hi) || hi < lo) hi = lo;
    if (lo > DELAY_MAX_SEC) lo = DELAY_MAX_SEC;
    if (hi > DELAY_MAX_SEC) hi = DELAY_MAX_SEC;
    if (hi < lo) hi = lo;
    return [lo, hi];
  }
  function currentDelayParams() {
    const [lo, hi] = delayRangeSec();
    return { delay_min_ms: String(lo * 1000), delay_max_ms: String(hi * 1000) };
  }
  function initDelay() {
    if (!el.taskDelayMin || !el.taskDelayMax) return;
    let lo = DELAY_MIN_SEC, hi = 8;
    try {
      const saved = JSON.parse(localStorage.getItem(DELAY_KEY) || 'null');
      if (Array.isArray(saved) && saved.length === 2) { lo = parseInt(saved[0], 10); hi = parseInt(saved[1], 10); }
    } catch (_) { /* ignore malformed storage */ }
    if (!isFinite(lo) || lo < DELAY_MIN_SEC) lo = DELAY_MIN_SEC;
    if (!isFinite(hi) || hi < lo) hi = lo;
    el.taskDelayMin.value = lo;
    el.taskDelayMax.value = hi;
    const commit = () => {
      const [a, b] = delayRangeSec();
      el.taskDelayMin.value = a;
      el.taskDelayMax.value = b;
      localStorage.setItem(DELAY_KEY, JSON.stringify([a, b]));
    };
    el.taskDelayMin.addEventListener('change', commit);
    el.taskDelayMax.addEventListener('change', commit);
  }

  function text(v) {
    if (v === null || v === undefined) return '';
    if (typeof v === 'string') return v;
    if (typeof v === 'number') return String(v);
    return JSON.stringify(v);
  }
  function esc(s) { return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;'); }
  function idOf(item) { return text(item.id); }
  function coverOf(item) {
    return text(item.thumb_url || item.cover_url || item.avatar_url || item.cover || item.image || item.thumb || '');
  }
  // Bump IMAGE_VER whenever the server-side image decoding changes, to bust
  // browser caches that may hold a previously broken payload for 24h.
  const IMAGE_VER = '2';
  function imgUrl(u) { return u ? '/api/image?url=' + encodeURIComponent(u) + '&v=' + IMAGE_VER : ''; }

  async function api(path, options) {
    const resp = await fetch(path, options);
    let data;
    try { data = await resp.json(); } catch (_) { throw new Error('服务返回了非 JSON 内容'); }
    if (!resp.ok) throw new Error(data.error || data.message || ('HTTP ' + resp.status));
    return data;
  }
  async function post(path, body) {
    return api(path, { method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(body||{}) });
  }
  function toast(msg, isError) {
    const box = document.createElement('div');
    box.className = 'status' + (isError ? '' : ' info');
    box.textContent = msg;
    const top = document.querySelector('.container');
    top.insertBefore(box, top.firstChild);
    setTimeout(() => box.remove(), 3500);
  }

  // ---------- Bootstrap ----------
  async function loadOptions() {
    try {
      const data = await api('/api/options');
      fill(el.type, data.types, 'movie');
      fill(el.zone, data.zones, '');
      fill(el.sort, data.sorts, '');
      fill(el.filter, data.filters || [], '');
      fill(el.browseZone, data.zones, 'censored');
      fill(el.topZone, data.zones, 'censored');
    } catch (e) { toast('加载选项失败：' + e.message, true); }
  }
  function fill(select, options, selected) {
    select.innerHTML = '';
    (options || []).forEach(o => {
      const opt = document.createElement('option');
      opt.value = o.value; opt.textContent = o.label;
      if (o.value === selected) opt.selected = true;
      select.appendChild(opt);
    });
  }

  async function refreshAuth() {
    try {
      const [health, accounts] = await Promise.all([api('/api/health'), api('/api/auth/accounts')]);
      state.authed = !!health.authenticated;
      state.accounts = accounts.accounts || [];
      el.health.className = 'health ' + (state.authed ? 'ok' : 'ok');
      el.health.innerHTML = '<span class="dot"></span>' + (state.authed ? '本地服务 · 已登录' : '本地服务 · 未登录');
      el.authBtn.textContent = state.authed ? '账号 (' + state.accounts.length + ')' : '登录';
      renderAccounts();
    } catch (e) {
      el.health.className = 'health error';
      el.health.innerHTML = '<span class="dot"></span>本地服务不可用';
    }
  }

  // ---------- View switching ----------
  document.querySelectorAll('.nav-btn').forEach(btn => {
    btn.addEventListener('click', () => switchView(btn.dataset.view));
  });
  function switchView(view) {
    state.view = view;
    // 排行榜复用「发现」页的控件与结果容器，避免维护两套重复的 DOM。
    const section = view === 'rankings' ? 'discover' : view;
    if (view === 'rankings') activateDiscoverTab('rankings');
    document.querySelectorAll('.nav-btn').forEach(b => b.classList.toggle('active', b.dataset.view === view));
    document.querySelectorAll('.view').forEach(v => v.classList.toggle('active', v.id === 'view-' + section));
    if (view === 'discover') loadDiscoverTab(activeDiscoverTab());
    if (view === 'rankings') ensureRankings();
    if (view === 'library') loadLibrary(document.querySelector('.subtab[data-library].active')?.dataset.library || 'watched');
    if (view === 'tasks') { loadTasks(); startTaskPolling(); }
    else stopTaskPolling();
    if (view === 'logs') startLogStream(); else stopLogStream();
  }
  $('homeBtn').addEventListener('click', () => switchView('search'));

  // ---------- Search ----------
  $('searchBtn').addEventListener('click', () => doSearch(1));
  el.q.addEventListener('keydown', e => { if (e.key === 'Enter') doSearch(1); });

  // ---------- Direct list access ----------
  // Accepts a bare list ID or a pasted JavDB list URL, so a known playlist can
  // be opened (and exported) without searching for it first.
  function parseListId(raw) {
    let s = String(raw || '').trim();
    if (!s) return '';
    const url = s.match(/\/(?:lists?|list)\/([A-Za-z0-9_-]+)/i);
    if (url) return url[1];
    s = s.split(/[?#]/)[0].replace(/\/+$/, '');
    const tail = s.split('/').pop() || '';
    return /^[A-Za-z0-9_-]{1,64}$/.test(tail) ? tail : '';
  }
  function openListById() {
    const id = parseListId(el.listId.value);
    if (!id) { toast('请输入有效的清单 ID 或清单链接', true); el.listId.focus(); return; }
    el.listId.value = id;
    openEntity('list', id, '清单 ' + id);
  }
  if (el.openListBtn) el.openListBtn.addEventListener('click', openListById);
  if (el.listId) el.listId.addEventListener('keydown', e => { if (e.key === 'Enter') openListById(); });

  async function doSearch(page, fixedParams) {
    let params;
    if (fixedParams) {
      // Re-run the exact query that produced the visible page, so pagination
      // and "export all" cannot drift when the user edits the filters meanwhile.
      params = new URLSearchParams(fixedParams);
      params.set('page', String(page));
    } else {
      const q = el.q.value.trim();
      if (!q) { toast('请输入关键词'); el.q.focus(); return; }
      params = new URLSearchParams({ q, page:String(page), limit:String(parseInt(el.limit.value,10)||30) });
      [['type','type'],['zone','zone'],['sort','sort'],['filter','filter_by']].forEach(([ui,api]) => {
        if (el[ui].value) params.set(api, el[ui].value);
      });
    }
    el.page.value = page;
    const seq = ++state.searchSeq;
    const query = params.get('q') || '';
    const exportParams = Object.fromEntries(params);
    delete exportParams.page;
    try {
      const data = await api('/api/search?' + params);
      if (seq !== state.searchSeq) return; // a newer search superseded this one
      state.results = data.items || [];
      state.resultLabel = '搜索：' + query;
      const ctx = {
        source:'search', isMovie: data.key === 'movies',
        itemKind: kindFromSearchKey(data.key),
        params: exportParams,
        pager: p => doSearch(p, exportParams),
      };
      renderResults(el.searchResults, state.results, state.resultLabel, ctx.isMovie, page, ctx);
    } catch (e) {
      if (seq === state.searchSeq) toast('搜索失败：' + e.message, true);
    }
  }

  function kindFromSearchKey(key) {
    return ({movies:'movie', lists:'list', actors:'actor', series:'series',
      makers:'maker', directors:'director', codes:'code'})[key] || 'movie';
  }

  // ---------- Generic result renderer (all views share it) ----------
  // Display mode: 'list' (table) or 'wall' (poster grid). Persisted across reloads.
  function displayMode() { return state.displayMode || 'wall'; }
  // Empty-state copy differs per data source, so an empty page explains itself
  // instead of looking like a rendering failure.
  function emptyHintFor(source) {
    switch (source) {
      case 'user': return '该分类暂无内容（新账号或尚未收藏时为空）';
      case 'my-lists': return '还没有创建或收藏任何清单';
      case 'browse': return '当前筛选条件下没有结果，可更换区域或标签后重试';
      case 'rankings': return '该排行榜暂无数据';
      case 'top250': return '该年份或区域暂无 TOP250 数据';
      case 'list-movies': return '该清单暂无影片';
      case 'entity': return '该人物或系列下暂无影片';
      default: return '暂无结果';
    }
  }

  function renderResults(slot, items, label, isMovie, page, exportCtx) {
    slot.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'card result-card';
    const head = document.createElement('div');
    head.className = 'result-head';
    // Built with DOM APIs instead of innerHTML: the label comes from upstream
    // data, so it must never be interpreted as markup.
    const headText = document.createElement('div');
    const title = document.createElement('h2');
    title.textContent = label;
    const meta = document.createElement('p');
    meta.className = 'muted';
    meta.textContent = '共 ' + items.length + ' 条' + (page ? ' · 第 ' + page + ' 页' : '');
    headText.appendChild(title);
    headText.appendChild(meta);
    head.appendChild(headText);
    const actions = document.createElement('div');
    actions.className = 'actions';
    // View mode toggle
    const modeWrap = document.createElement('div');
    modeWrap.className = 'view-toggle';
    [['wall','海报墙'],['list','列表']].forEach(([m, lbl]) => {
      const b = document.createElement('button');
      b.className = 'toggle-btn' + (displayMode() === m ? ' active' : '');
      b.textContent = lbl;
      b.addEventListener('click', () => {
        state.displayMode = m;
        localStorage.setItem('javdb_display_mode', m);
        renderResults(slot, items, label, isMovie, page, exportCtx);
      });
      modeWrap.appendChild(b);
    });
    actions.appendChild(modeWrap);
    // Pagination belongs to the data source that produced these results: each
    // caller supplies ctx.pager, so a drawer page never scrolls the search
    // results underneath it. Single-shot sources opt out entirely.
    const canPage = !(exportCtx && exportCtx.singlePage);
    if (canPage && page && page > 1) actions.appendChild(makeBtn('上一页', () => gotoPage(exportCtx, page-1)));
    if (canPage && items.length) actions.appendChild(makeBtn('下一页', () => gotoPage(exportCtx, page+1)));
    actions.appendChild(makeBtn('导出本页 Excel', () => exportItems(items, label, isMovie, 'excel')));
    actions.appendChild(makeBtn('导出本页 TXT', () => exportItems(items, label, isMovie, 'txt')));
    if (exportCtx && exportCtx.source) actions.appendChild(makeBtn('导出全部', () => exportAll(exportCtx, label)));
    head.appendChild(actions);
    card.appendChild(head);

    if (!items.length) {
      const empty = document.createElement('div');
      empty.className = 'empty';
      empty.textContent = emptyHintFor(exportCtx && exportCtx.source);
      card.appendChild(empty); slot.appendChild(card); return;
    }

    if (displayMode() === 'wall') renderWall(card, items, isMovie, exportCtx);
    else renderTable(card, items, isMovie, exportCtx);
    slot.appendChild(card);
  }

  function gotoPage(ctx, page) {
    if (ctx && typeof ctx.pager === 'function') { ctx.pager(page); return; }
    retryPage(page);
  }

  // Search results carry their own entity type; inferring it from fields alone
  // opened actors/codes as movies. Prefer the type the request asked for.
  function kindFor(item, ctx) {
    return (ctx && ctx.itemKind) || detectKind(item);
  }

  // Poster wall: responsive grid of cover cards. Items without artwork (lists,
  // actors, series…) fall back to a compact text card instead of an empty 3:4 box.
  function renderWall(card, items, isMovie, ctx) {
    const grid = document.createElement('div');
    grid.className = 'poster-wall';
    items.forEach(item => {
      const name = text(item.title || item.name || item.name_zht || item.number || item.code || '');
      const number = text(item.number || item.code || '');
      const kind = kindFor(item, ctx);
      const cover = coverOf(item);
      const count = item.movies_count || item.videos_count;
      const tile = document.createElement('div');
      tile.className = 'poster-tile';
      // All text goes through textContent: upstream titles are untrusted, so
      // building markup from them would be an XSS vector.
      const meta = document.createElement('div');
      meta.className = 'poster-meta';
      if (number) {
        const n = document.createElement('span'); n.className = 'poster-number'; n.textContent = number;
        meta.appendChild(n);
      }
      if (cover) {
        const imgWrap = document.createElement('div');
        imgWrap.className = 'poster-img';
        const img = document.createElement('img');
        img.src = imgUrl(cover); img.alt = ''; img.loading = 'lazy'; img.referrerPolicy = 'no-referrer';
        img.addEventListener('error', () => imgWrap.classList.add('img-failed'));
        const fallback = document.createElement('div');
        fallback.className = 'poster-fallback'; fallback.textContent = '无封面';
        imgWrap.appendChild(img); imgWrap.appendChild(fallback);
        tile.appendChild(imgWrap);

        const info = document.createElement('div');
        info.className = 'poster-info';
        const title = document.createElement('div');
        title.className = 'poster-title'; title.title = name; title.textContent = name;
        if (item.magnets_count) {
          const m = document.createElement('span'); m.className = 'poster-magnet';
          m.textContent = '磁力 ' + item.magnets_count;
          meta.appendChild(m);
        }
        info.appendChild(title); info.appendChild(meta);
        tile.appendChild(info);
      } else {
        tile.classList.add('text-only');
        const textWrap = document.createElement('div');
        textWrap.className = 'poster-text';
        const kindTag = document.createElement('span');
        kindTag.className = 'poster-kind'; kindTag.textContent = kindLabel(kind);
        const title = document.createElement('span');
        title.className = 'poster-text-title'; title.title = name; title.textContent = name;
        if (count) {
          const c = document.createElement('span'); c.className = 'poster-magnet';
          c.textContent = count + ' 部';
          meta.appendChild(c);
        }
        textWrap.appendChild(kindTag); textWrap.appendChild(title); textWrap.appendChild(meta);
        tile.appendChild(textWrap);
      }
      // Keyboard users need a real focus target, not a click-only div.
      tile.tabIndex = 0;
      tile.setAttribute('role', 'button');
      tile.addEventListener('click', () => openEntityFromItem(item, kind));
      tile.addEventListener('keydown', e => {
        if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); openEntityFromItem(item, kind); }
      });
      grid.appendChild(tile);
    });
    card.appendChild(grid);
  }

  function renderTable(card, items, isMovie, ctx) {
    const wrap = document.createElement('div');
    wrap.className = 'table-wrap';
    const table = document.createElement('table');
    table.innerHTML = '<thead><tr><th>封面</th><th>名称</th><th>番号</th><th>ID</th><th>类型</th><th>发行日期</th><th>磁力</th><th>操作</th></tr></thead>';
    const tbody = document.createElement('tbody');
    items.forEach(item => {
      const tr = document.createElement('tr');
      const name = text(item.title || item.name || item.name_zht || item.number || item.code || '');
      const number = text(item.number || item.code || '');
      const kind = kindFor(item, ctx);
      const cover = coverOf(item);
      tr.innerHTML = '<td class="col-cover">' + (cover ? '<img class="thumb" src="'+esc(imgUrl(cover))+'" alt="" loading="lazy" referrerpolicy="no-referrer" onerror="this.style.display=\'none\'">' : '') + '</td>' +
        '<td><a class="row-link" href="#">' + esc(name) + '</a></td>' +
        '<td class="col-number">' + esc(number) + '</td>' +
        '<td>' + esc(idOf(item)) + '</td>' +
        '<td>' + esc(kindLabel(kind)) + '</td>' +
        '<td>' + esc(text(item.release_date).slice(0,10)) + '</td>' +
        '<td>' + esc(String(item.magnets_count || '-')) + '</td><td></td>';
      tr.querySelector('.row-link').addEventListener('click', e => { e.preventDefault(); openEntityFromItem(item, kind); });
      const ops = tr.querySelector('td:last-child');
      ops.appendChild(makeBtn('详情', () => openEntityFromItem(item, kind), 'link-btn'));
      if (isMovie) ops.appendChild(makeBtn('磁力', () => openEntityFromItem(item, 'movie', 'magnets'), 'link-btn'));
      if (state.authed && isMovie && idOf(item)) {
        ops.appendChild(makeBtn('已看', () => markMovie(idOf(item), 'watched'), 'link-btn'));
        ops.appendChild(makeBtn('想看', () => markMovie(idOf(item), 'want_watch'), 'link-btn'));
      }
      tbody.appendChild(tr);
    });
    table.appendChild(tbody); wrap.appendChild(table); card.appendChild(wrap);
  }
  function makeBtn(label, fn, cls) {
    const b = document.createElement('button');
    b.className = cls || 'btn ghost small'; b.textContent = label; b.addEventListener('click', fn); return b;
  }
  function detectKind(item) {
    if (item.number) return 'movie';
    const t = text(item.type || '').toLowerCase();
    if (['actor','series','maker','director','code','list'].includes(t)) return t;
    if (item.movies_count !== undefined || item.description !== undefined) return 'list';
    return 'movie';
  }
  function kindLabel(k) {
    return ({movie:'影片',actor:'演员',series:'系列',maker:'片商',director:'导演',code:'番号',list:'清单'})[k] || k;
  }
  function retryPage(page) {
    if (state.view === 'search') doSearch(page);
    else if (state.view === 'discover' && el.browseControls.classList.contains('hidden') === false) doBrowse(page);
  }

  // ---------- Entity viewer with navigation stack ----------
  function openEntity(kind, id, title, tab) {
    state.stack.push({kind, id, title, tab});
    state.current = {kind, id, title, tab};
    renderViewer();
  }
  function back() {
    state.stack.pop();
    state.current = state.stack[state.stack.length-1] || null;
    state.drawerSeq++; // drop any in-flight response for the view we left
    if (state.current) renderViewer(); else closeViewer();
  }
  function closeViewer() {
    state.drawerSeq++;
    el.drawer.classList.add('hidden'); el.overlay.classList.add('hidden');
    state.current = null; state.stack = [];
  }
  $('closeDrawer').addEventListener('click', closeViewer);
  el.overlay.addEventListener('click', closeViewer);
  el.backBtn.addEventListener('click', back);

  // The viewer opens as a side panel but can expand to the whole window and
  // shrink back. The choice is remembered so reopening a detail keeps the same
  // reading mode instead of snapping back to the narrow column every time.
  const DRAWER_WIDE_KEY = 'javdb_drawer_full';
  function setDrawerWide(on) {
    el.drawer.classList.toggle('drawer-full', on);
    if (el.drawerWide) {
      el.drawerWide.textContent = on ? '⤡' : '⤢';
      el.drawerWide.title = on ? '缩回侧边' : '全屏';
      el.drawerWide.setAttribute('aria-pressed', on ? 'true' : 'false');
    }
    try { localStorage.setItem(DRAWER_WIDE_KEY, on ? '1' : '0'); } catch (_) { /* private mode */ }
  }
  if (el.drawerWide) {
    el.drawerWide.addEventListener('click', () => setDrawerWide(!el.drawer.classList.contains('drawer-full')));
  }
  try { if (localStorage.getItem(DRAWER_WIDE_KEY) === '1') setDrawerWide(true); } catch (_) { /* private mode */ }

  document.addEventListener('keydown', e => { if (e.key === 'Escape') { if (!el.drawer.classList.contains('hidden')) closeViewer(); else $('authModal').classList.add('hidden'); } });

  // Every drawer open/back/close bumps the generation; only the response that
  // belongs to the current generation may render content or bind actions.
  function drawerActive(seq, cur) {
    return seq === state.drawerSeq && state.current === cur;
  }

  function renderViewer() {
    const cur = state.current;
    if (!cur) return;
    el.drawer.classList.remove('hidden'); el.overlay.classList.remove('hidden');
    el.backBtn.disabled = state.stack.length <= 1;
    el.drawerTitle.textContent = cur.title || kindLabel(cur.kind);
    el.drawerBody.innerHTML = '<p class="muted">加载中…</p>';
    const seq = ++state.drawerSeq;
    if (cur.kind === 'movie') loadMovie(cur, seq);
    else if (cur.kind === 'list') loadList(cur, seq);
    else loadEntity(cur, seq);
  }

  function openEntityFromItem(item, kind, tab) {
    const id = idOf(item);
    const title = text(item.title || item.name || item.name_zht || item.number || item.code || '');
    if (kind === 'list' && id) openEntity('list', id, title);
    else if (kind === 'movie' && id) openEntity('movie', id, title, tab);
    else if (id) openEntity(kind, id, title);
    else toast('该条目没有可用 ID', true);
  }

  async function loadMovie(cur, seq) {
    try {
      const detail = await api('/api/detail?id=' + encodeURIComponent(cur.id));
      if (!drawerActive(seq, cur)) return;
      const cover = detail.cover_url || detail.thumb_url || detail.cover || detail.image;
      const fields = [['番号',detail.number],['标题',detail.title],['发行日期',detail.release_date],
        ['时长',detail.duration],['评分',detail.score],['磁力数',detail.magnets_count],
        ['片商',detail.maker_name],['系列',detail.series_name],['导演',detail.director_name],
        ['发行商',detail.publisher_name],['演员',detail.actors],['标签',detail.tags],['简介',detail.summary]];
      let html = cover ? '<img class="cover" src="'+esc(imgUrl(text(cover)))+'" alt="cover" referrerpolicy="no-referrer" onerror="this.style.display=\'none\'">' : '';
      // Preview images gallery (large_url preferred, fallback thumb_url).
      const previews = detail.preview_images || [];
      const previewUrls = previews.map(p => {
        if (typeof p === 'string') return p;
        return (p && (p.large_url || p.thumb_url || p.url)) || '';
      }).filter(Boolean);
      if (previewUrls.length) {
        html += '<h3 class="section-title">预览图</h3><div class="preview-gallery">';
        previewUrls.forEach(u => {
          html += '<img src="'+esc(imgUrl(u))+'" alt="preview" loading="lazy" referrerpolicy="no-referrer" onerror="this.style.display=\'none\'">';
        });
        html += '</div>';
      }
      html += '<div class="mark-actions">';
      if (state.authed) {
        html += '<button class="btn ghost small" data-mark="watched">标记已看</button>' +
                '<button class="btn ghost small" data-mark="want_watch">标记想看</button>' +
                '<button class="btn ghost small" data-mark="unmark">取消标记</button>';
      } else html += '<span class="muted">登录后可标记影片</span>';
      html += '</div><dl class="detail-grid">';
      fields.forEach(([k,v]) => { html += '<dt>'+esc(k)+'</dt><dd>'+esc(fmt(v))+'</dd>'; });
      html += '<dt>内部 ID</dt><dd>'+esc(cur.id)+'</dd></dl>';
      html += '<h3 class="section-title">相关清单</h3><div id="vRelated">加载中…</div>';
      html += '<h3 class="section-title">关联实体</h3><div id="vLinked">加载中…</div>';
      html += '<h3 class="section-title">相关影片</h3><div id="vRelatedMovies">加载中…</div>';
      html += '<h3 class="section-title">磁力链接</h3><div id="vMagnets">加载中…</div>';
      html += '<h3 class="section-title">资源</h3><div id="vAssets">加载中…</div>';
      html += '<h3 class="section-title">评论</h3><div id="vComments">加载中…</div>';
      el.drawerBody.innerHTML = html;
      el.drawerBody.querySelectorAll('[data-mark]').forEach(b => b.addEventListener('click', () => {
        const s = b.dataset.mark;
        if (s === 'unmark') unmarkMovie(cur.id); else markMovie(cur.id, s);
      }));
      loadMovieSections(cur.id, seq);
    } catch (e) {
      if (drawerActive(seq, cur)) el.drawerBody.innerHTML = '<p class="status">加载失败：'+esc(e.message)+'</p>';
    }
  }

  function fmt(v) {
    if (v === null || v === undefined) return '-';
    if (Array.isArray(v)) return v.map(x => (x && typeof x === 'object') ? text(x.name||x.title||x.id) : text(x)).join(', ');
    if (typeof v === 'object') return text(v.name||v.title||v.id||JSON.stringify(v));
    return text(v);
  }

  async function loadMovieSections(id, seq) {
    loadRelated(id, seq);
    loadMagnets(id, seq);
    loadComments(id, seq);
    loadAssets(id, seq);
    loadLinked(id, seq);
    loadRelatedMovies(id, seq);
  }

  async function loadRelatedMovies(id, seq) {
    const box = $('vRelatedMovies'); if (!box) return;
    try {
      const d = await api('/api/detail?id='+encodeURIComponent(id));
      if (seq !== state.drawerSeq) return;
      const movies = d.relative_movies || d.actor_movies || [];
      if (!movies.length) { box.innerHTML='<p class="muted">暂无相关影片</p>'; return; }
      box.innerHTML = '';
      movies.forEach(m => {
        const name = text(m.number||m.title||m.id);
        // A native button keeps these reachable by keyboard.
        const chip = document.createElement('button'); chip.className='linked-chip'; chip.type='button';
        chip.textContent = name;
        chip.addEventListener('click', () => openEntity('movie', text(m.id), name));
        box.appendChild(chip);
      });
    } catch (e) { box.innerHTML='<p class="muted">加载失败</p>'; }
  }

  async function loadRelated(id, seq) {
    const box = $('vRelated'); if (!box) return;
    try {
      const data = await api('/api/related-lists?id='+encodeURIComponent(id)+'&limit=30');
      if (seq !== state.drawerSeq) return;
      const items = data.items || [];
      if (!items.length) { box.innerHTML = '<p class="muted">暂无相关清单</p>'; return; }
      box.innerHTML = '';
      items.forEach(l => {
        const b = document.createElement('button'); b.className = 'list-card';
        b.innerHTML = '<span class="list-name">'+esc(text(l.name||l.title||l.name_zht||'清单'))+'</span><span class="list-meta">'+(l.movies_count||0)+' 部 →</span>';
        b.addEventListener('click', () => openEntity('list', text(l.id), text(l.name||l.title||l.name_zht||'清单')));
        box.appendChild(b);
      });
    } catch (e) { box.innerHTML = '<p class="muted">加载失败：'+esc(e.message)+'</p>'; }
  }

  async function loadLinked(id, seq) {
    const box = $('vLinked'); if (!box) return;
    try {
      const detail = await api('/api/detail?id='+encodeURIComponent(id));
      if (seq !== state.drawerSeq) return;
      const chips = [];
      (detail.actors||[]).forEach(a => chips.push(['actor', text(a.id), text(a.name||a.name_zht||a.id)]));
      if (detail.series_id) chips.push(['series', text(detail.series_id), text(detail.series_name||detail.series_id)]);
      if (detail.maker_id) chips.push(['maker', text(detail.maker_id), text(detail.maker_name||detail.maker_id)]);
      if (detail.director_id) chips.push(['director', text(detail.director_id), text(detail.director_name||detail.director_id)]);
      if (detail.publisher_id) chips.push(['maker', text(detail.publisher_id), text(detail.publisher_name||detail.publisher_id)]);
      if (detail.number_letter) chips.push(['code', text(detail.number_letter), text(detail.number_letter)]);
      box.innerHTML = chips.map(([kind,eid,name]) =>
        '<button type="button" class="linked-chip" data-kind="'+kind+'" data-id="'+esc(eid)+'">'+esc(kindLabel(kind))+'：'+esc(name)+'</button>').join('') || '<p class="muted">暂无关联实体</p>';
      box.querySelectorAll('.linked-chip').forEach(c => c.addEventListener('click', () =>
        openEntity(c.dataset.kind, c.dataset.id, c.textContent)));
    } catch (e) { box.innerHTML = '<p class="muted">加载失败</p>'; }
  }

  async function loadMagnets(id, seq) {
    const box = $('vMagnets'); if (!box) return;
    try {
      const data = await api('/api/magnets?id='+encodeURIComponent(id));
      if (seq !== state.drawerSeq) return;
      const items = data.items||[], uris = data.uris||[];
      if (!items.length) { box.innerHTML='<p class="muted">暂无磁力链接</p>'; return; }
      box.innerHTML = '';
      uris.forEach((uri,i) => {
        const m = items[i]||{}, size = Number(m.size||0);
        const div = document.createElement('div'); div.className='magnet';
        div.innerHTML = '<div class="m-name">'+esc(text(m.name||m.title||('磁力 '+(i+1))))+'</div>' +
          '<div class="m-meta">'+esc((size>=1024?(size/1024).toFixed(1)+' GB':size+' MB') + (m.cnsub?' · 中文字幕':'')+(m.hd?' · HD':''))+'</div>' +
          '<code>'+esc(uri)+'</code>';
        div.appendChild(makeBtn('复制', () => navigator.clipboard.writeText(uri).then(()=>toast('已复制')), 'link-btn'));
        box.appendChild(div);
      });
    } catch (e) { box.innerHTML='<p class="muted">加载失败：'+esc(e.message)+'</p>'; }
  }

  async function loadAssets(id, seq) {
    const box = $('vAssets'); if (!box) return;
    try {
      const data = await api('/api/assets?id='+encodeURIComponent(id));
      if (seq !== state.drawerSeq) return;
      const items = data.items||[];
      if (!items.length) { box.innerHTML='<p class="muted">暂无资源</p>'; return; }
      // Upstream asset URLs are untrusted: only http(s) may become a link, so a
      // javascript: payload cannot execute in this origin.
      box.innerHTML = items.map(a => {
        const href = safeHttpUrl(a.url);
        const open = href ? ' · <a class="row-link" href="'+esc(href)+'" target="_blank" rel="noopener noreferrer">打开</a>' : '';
        return '<div class="comment">'+esc(a.type)+open+'</div>';
      }).join('');
    } catch (e) { box.innerHTML='<p class="muted">加载失败</p>'; }
  }

  // Returns an absolute http(s) URL or '' when the input is not safe to link.
  function safeHttpUrl(raw) {
    const s = text(raw).trim();
    if (!s) return '';
    try {
      const u = new URL(s, location.origin);
      if (u.protocol === 'http:' || u.protocol === 'https:') return u.href;
    } catch (_) { /* not a URL */ }
    return '';
  }

  async function loadComments(id, seq) {
    const box = $('vComments'); if (!box) return;
    try {
      const data = await api('/api/comments?id='+encodeURIComponent(id));
      if (seq !== state.drawerSeq) return;
      const items = data.items||[];
      if (!items.length) { box.innerHTML='<p class="muted">暂无评论</p>'; return; }
      box.innerHTML = items.map(c => '<div class="comment"><strong>'+esc(text(c.user||c.username||'匿名'))+'</strong> '+esc(text(c.content||c.comment||c.body||''))+'</div>').join('');
    } catch (e) { box.innerHTML='<p class="muted">加载失败</p>'; }
  }

  async function loadList(cur, seq) {
    try {
      const info = await api('/api/list-info?id='+encodeURIComponent(cur.id));
      if (!drawerActive(seq, cur)) return;
      const list = info.list || info;
      // A list opened by ID starts with a placeholder title; adopt the real name
      // so the drawer header and export filenames stay readable.
      const realName = text(list.name||list.title||list.name_zht||'');
      if (realName && (!cur.title || cur.title === '清单 '+cur.id)) {
        cur.title = realName;
        el.drawerTitle.textContent = realName;
      }
      let html = '<dl class="detail-grid">';
      [['名称',list.name||list.title||list.name_zht],['描述',list.description],['影片数',list.movies_count],['浏览数',list.views_count],['收藏数',list.collections_count||list.collects_count]].forEach(([k,v]) => {
        html += '<dt>'+esc(k)+'</dt><dd>'+esc(fmt(v))+'</dd>';
      });
      html += '<dt>清单 ID</dt><dd>'+esc(cur.id)+'</dd></dl>';
      html += '<div class="actions" id="listExportBar"></div><div id="vListMovies">加载中…</div>';
      el.drawerBody.innerHTML = html;
      $('listExportBar').appendChild(makeBtn('导出清单全部影片 Excel', () => exportListAll(cur)));
      $('listExportBar').appendChild(makeBtn('导出清单磁力 Excel', () => exportMagnetsReport(cur)));
      $('listExportBar').appendChild(makeBtn('导出磁力 TXT（纯链接）', () => exportMagnetsReport(cur, true)));
      await loadListPage(cur, 1);
    } catch (e) {
      if (drawerActive(seq, cur)) el.drawerBody.innerHTML = '<p class="status">加载失败：'+esc(e.message)+'</p>';
    }
  }

  // One page of a list, with its own pager so the drawer's buttons never scroll
  // the search results behind it.
  async function loadListPage(cur, page) {
    const box = $('vListMovies'); if (!box) return;
    try {
      const res = await api('/api/list-movies?id='+encodeURIComponent(cur.id)+'&page='+page+'&limit=50');
      if (state.current !== cur) return;
      state.results = res.items||[]; state.resultLabel = '清单：'+cur.title;
      const ctx = {
        source:'list-movies', isMovie:true, itemKind:'movie',
        params:{id:cur.id, kind:'list'},
        pager: p => loadListPage(cur, p),
      };
      renderResults(box, state.results, state.resultLabel, true, page, ctx);
    } catch (e) { box.innerHTML = '<p class="status">加载失败：'+esc(e.message)+'</p>'; }
  }

  async function loadEntity(cur, seq) {
    try {
      const data = await api('/api/entity?kind='+encodeURIComponent(cur.kind)+'&ref='+encodeURIComponent(cur.id)+'&page=1&limit=30');
      if (!drawerActive(seq, cur)) return;
      const d = data.detail||{};
      let html = '<dl class="detail-grid">';
      [['名称',d.name||d.name_zht||d.title],['ID',data.id],['简介',d.description||d.intro],['影片数',d.movies_count||d.videos_count]].forEach(([k,v]) => {
        html += '<dt>'+esc(k)+'</dt><dd>'+esc(fmt(v))+'</dd>';
      });
      html += '</dl><div id="vEntityMovies"></div>';
      el.drawerBody.innerHTML = html;
      renderEntityPage(cur, data.items||[], 1);
    } catch (e) {
      if (drawerActive(seq, cur)) el.drawerBody.innerHTML = '<p class="status">加载失败：'+esc(e.message)+'</p>';
    }
  }

  async function loadEntityPage(cur, page) {
    try {
      const data = await api('/api/entity?kind='+encodeURIComponent(cur.kind)+'&ref='+encodeURIComponent(cur.id)+'&page='+page+'&limit=30');
      if (state.current !== cur) return;
      renderEntityPage(cur, data.items||[], page);
    } catch (e) { toast('加载失败：'+e.message, true); }
  }

  function renderEntityPage(cur, items, page) {
    const box = $('vEntityMovies'); if (!box) return;
    state.results = items; state.resultLabel = kindLabel(cur.kind)+'：'+cur.title;
    const ctx = {
      source:'entity', isMovie:true, itemKind:'movie',
      params:{id:cur.id, kind:cur.kind},
      pager: p => loadEntityPage(cur, p),
    };
    renderResults(box, state.results, state.resultLabel, true, page, ctx);
  }

  async function markMovie(id, status) {
    try { await post('/api/mark', {id, status}); toast(status==='watched'?'已标记为看过':'已标记为想看'); }
    catch (e) { toast('标记失败：'+e.message, true); }
  }
  async function unmarkMovie(id) {
    try { await post('/api/unmark', {id}); toast('已取消标记'); }
    catch (e) { toast('取消失败：'+e.message, true); }
  }

  // ---------- Discover ----------
  // Each sub-tab owns its own query and result, so switching back must reload
  // rather than leave the previous tab's rows (and export context) in place.
  function activateDiscoverTab(v) {
    document.querySelectorAll('.subtab[data-discover]').forEach(b => b.classList.toggle('active', b.dataset.discover === v));
    el.browseControls.classList.toggle('hidden', v !== 'browse');
    el.rankingsControls.classList.toggle('hidden', v !== 'rankings');
    el.top250Controls.classList.toggle('hidden', v !== 'top250');
  }
  function activeDiscoverTab() {
    return document.querySelector('.subtab[data-discover].active')?.dataset.discover || 'browse';
  }
  function loadDiscoverTab(v) {
    if (v === 'rankings') doRankings();
    else if (v === 'top250') doTop250();
    else { loadTagOptions(); doBrowse(1); }
  }
  document.querySelectorAll('.subtab[data-discover]').forEach(btn => btn.addEventListener('click', () => {
    const v = btn.dataset.discover;
    activateDiscoverTab(v);
    loadDiscoverTab(v);
  }));
  $('browseBtn').addEventListener('click', () => doBrowse(1));
  $('rankBtn').addEventListener('click', () => doRankings());
  $('topBtn').addEventListener('click', () => doTop250());

  // Tag discovery: the taxonomy endpoint already exists, so the browse form can
  // offer real tag names instead of requiring the user to know raw tag IDs.
  let tagsLoadedForZone = null;
  let tagsSeq = 0;
  async function loadTagOptions() {
    if (!el.browseTagSelect) return;
    const zone = el.browseZone.value || 'censored';
    if (tagsLoadedForZone === zone) return;
    // Tag options belong to one zone. A slower response for the previously
    // selected zone must not overwrite the selector now that another zone is
    // active, so every request carries a generation and only the newest wins.
    const seq = ++tagsSeq;
    tagsLoadedForZone = zone;
    try {
      const doc = await api('/api/tags?zone='+encodeURIComponent(zone));
      if (seq !== tagsSeq) return;
      const cats = doc.categories || [];
      const current = el.browseTag.value;
      el.browseTagSelect.innerHTML = '<option value="">全部标签</option>';
      cats.forEach(cat => {
        const group = document.createElement('optgroup');
        group.label = cat.name_zh || cat.name_en || cat.id;
        (cat.tags || []).forEach(t => {
          const opt = document.createElement('option');
          opt.value = t.id;
          opt.textContent = t.name_zh || t.name_en || t.id;
          if (t.id === current) opt.selected = true;
          group.appendChild(opt);
        });
        el.browseTagSelect.appendChild(group);
      });
    } catch (e) {
      if (seq === tagsSeq) tagsLoadedForZone = null; // retry on next attempt
    }
  }
  if (el.browseTagSelect) {
    el.browseTagSelect.addEventListener('change', () => {
      el.browseTag.value = el.browseTagSelect.value;
      doBrowse(1);
    });
  }
  if (el.browseZone) el.browseZone.addEventListener('change', () => { tagsLoadedForZone = null; loadTagOptions(); });

  function ensureBrowse() { activateDiscoverTab('browse'); loadTagOptions(); loadDiscoverTab('browse'); }
  function ensureRankings() { activateDiscoverTab('rankings'); loadDiscoverTab('rankings'); }

  async function doBrowse(page, fixed) {
    let params;
    if (fixed) {
      params = new URLSearchParams(fixed);
      params.set('page', String(page));
    } else {
      params = new URLSearchParams({page:String(page), limit:'30', zone:el.browseZone.value, sort:el.browseSort.value});
      if (el.browseTag.value) params.set('tag', el.browseTag.value);
      if (el.browseYear.value) params.set('year', el.browseYear.value);
      if (el.browseMonth.value) params.set('month', el.browseMonth.value);
    }
    const exportParams = Object.fromEntries(params);
    delete exportParams.page;
    delete exportParams.limit;
    const seq = ++state.browseSeq;
    try {
      const data = await api('/api/browse?'+params);
      if (seq !== state.browseSeq) return;
      state.results=data.items||[]; state.resultLabel='浏览结果';
      const ctx = {
        source:'browse', isMovie:true, itemKind:'movie', params:exportParams,
        pager: p => doBrowse(p, exportParams),
      };
      renderResults(el.discoverResults, state.results, state.resultLabel, true, page, ctx);
    } catch(e) {
      if (seq === state.browseSeq) toast('浏览失败：'+e.message,true);
    }
  }
  // Upstream refuses a ranking request without type/filter_by, so the zone is
  // part of the query rather than an optional extra. Actor rankings have no
  // zone at all, which is why the selector hides for that kind.
  function syncRankZoneVisibility() {
    if (el.rankZoneWrap) el.rankZoneWrap.classList.toggle('hidden', el.rankKind.value === 'actors');
  }
  function rankingQuery() {
    const kind = el.rankKind.value;
    const query = { kind, period: el.rankPeriod.value };
    if (kind !== 'actors') query.type = el.rankZone.value || 'censored';
    return query;
  }
  if (el.rankKind) el.rankKind.addEventListener('change', syncRankZoneVisibility);

  async function doRankings() {
    syncRankZoneVisibility();
    const query = rankingQuery();
    const params = new URLSearchParams(query);
    const seq = ++state.browseSeq;
    try {
      const data = await api('/api/rankings?'+params);
      if (seq !== state.browseSeq) return;
      const isMovie = data.kind==='movies';
      state.results=data.items||[]; state.resultLabel='排行榜 · '+(isMovie?'影片':kindLabel(data.kind));
      const ctx = { source:'rankings', isMovie, itemKind: isMovie?'movie':data.kind, params:query, singlePage:true };
      renderResults(el.discoverResults, state.results, state.resultLabel, isMovie, 1, ctx);
    } catch(e) {
      if (seq === state.browseSeq) toast('加载失败：'+e.message,true);
    }
  }
  async function doTop250(page, fixed) {
    page = page || 1;
    const query = fixed ? Object.assign({}, fixed) : {year:el.topYear.value, zone:el.topZone.value};
    const params = new URLSearchParams(query);
    params.set('page', String(page));
    const seq = ++state.browseSeq;
    try {
      const data = await api('/api/top250?'+params);
      if (seq !== state.browseSeq) return;
      state.results=data.items||[]; state.resultLabel='TOP250'+(page>1 ? ' · 第 '+page+' 页' : '');
      // TOP250 holds 250 entries behind a paged endpoint, so it needs the same
      // pager as search/browse instead of pretending one page is everything.
      const ctx = { source:'top250', isMovie:true, itemKind:'movie', params:query, pager:p => doTop250(p, query) };
      renderResults(el.discoverResults, state.results, state.resultLabel, true, page, ctx);
    } catch(e) {
      if (seq === state.browseSeq) toast('加载失败：'+e.message,true);
    }
  }

  // ---------- Library ----------
  document.querySelectorAll('.subtab[data-library]').forEach(btn => btn.addEventListener('click', () => {
    document.querySelectorAll('.subtab[data-library]').forEach(b => b.classList.toggle('active', b===btn));
    loadLibrary(btn.dataset.library);
  }));
  const LIB_LABELS = { watched:'已看', want:'想看', recent:'最近浏览', actors:'演员收藏', series:'系列收藏',
    makers:'片商收藏', directors:'导演收藏', codes:'番号收藏', lists:'我的清单' };
  async function loadLibrary(kind) {
    if (!state.authed) {
      el.libraryHint.textContent = '登录后可使用已看、想看、最近、收藏和我的清单。';
      el.libraryResults.innerHTML = ''; return;
    }
    const seq = ++state.librarySeq;
    el.libraryHint.textContent = '加载中…';
    try {
      if (kind === 'lists') {
        const data = await api('/api/my-lists?page=1&limit=50');
        if (seq !== state.librarySeq) return; // another tab was selected meanwhile
        state.results=data.items||[]; state.resultLabel='我的清单';
        el.libraryResults.innerHTML='';
        renderResults(el.libraryResults, state.results, state.resultLabel, false, 1,
          {source:'my-lists', isMovie:false, itemKind:'list', params:{}, singlePage:true});
      } else {
        const data = await api('/api/user?kind='+encodeURIComponent(kind));
        if (seq !== state.librarySeq) return;
        const isMovie = ['watched','want','recent'].includes(kind);
        state.results=data.items||[]; state.resultLabel='我的库 · '+(LIB_LABELS[kind]||kind);
        el.libraryResults.innerHTML='';
        const ctx = {source:'user', isMovie, itemKind: isMovie?'movie':kind, params:{kind}, singlePage:true};
        renderResults(el.libraryResults, state.results, state.resultLabel, isMovie, 1, ctx);
      }
      if (seq === state.librarySeq) el.libraryHint.textContent = '';
    } catch(e) { if (seq === state.librarySeq) el.libraryHint.textContent = '加载失败：'+e.message; }
  }

  // ---------- Auth ----------
  async function syncAutoRelogin() {
    if (!el.autoRelogin) return;
    try {
      const cfg = await api('/api/config');
      el.autoRelogin.checked = !!cfg.auto_relogin;
    } catch (_) { /* config unavailable; leave unchecked */ }
  }
  if (el.autoRelogin) {
    el.autoRelogin.addEventListener('change', async () => {
      // Remember the state this click intended and lock the control while the
      // write is in flight. Reverting with "!checked" would flip the wrong way
      // when a second toggle lands before the first response.
      const target = el.autoRelogin.checked;
      el.autoRelogin.disabled = true;
      try {
        await post('/api/config', {key:'auto_relogin', value: target ? 'true' : 'false'});
        toast(target ? '已开启自动重新登录' : '已关闭自动重新登录');
      } catch (e) {
        el.autoRelogin.checked = !target;
        toast('设置失败：'+e.message, true);
      } finally {
        el.autoRelogin.disabled = false;
      }
    });
  }
  el.authBtn.addEventListener('click', () => { $('authModal').classList.remove('hidden'); refreshAuth(); syncAutoRelogin(); });
  $('closeAuth').addEventListener('click', () => $('authModal').classList.add('hidden'));
  $('checkAuth').addEventListener('click', async () => {
    try { const d = await api('/api/auth/check'); toast(d.ok?'登录状态有效':('登录状态无效：'+(d.error||'')), !d.ok); }
    catch(e) { toast('检查失败：'+e.message,true); }
  });
  el.loginForm.addEventListener('submit', async e => {
    e.preventDefault();
    try {
      await post('/api/auth/login', {username:el.loginUser.value, password:el.loginPass.value, use:el.loginUse.checked});
      toast('登录成功'); el.loginPass.value='';
      await refreshAuth(); switchView('library'); loadLibrary('watched');
    } catch(err) { toast('登录失败：'+err.message,true); }
  });
  function renderAccounts() {
    el.accountList.innerHTML = '';
    state.accounts.forEach(a => {
      const div = document.createElement('div'); div.className='account-item';
      div.innerHTML = '<span>'+(a.is_default?'★ ':'')+esc(a.username||a.user_id)+(a.has_token?'':' (无令牌)')+'</span>';
      const ops = document.createElement('span');
      if (!a.is_default) ops.appendChild(makeBtn('设为默认', async () => { await post('/api/auth/use',{user_id:a.user_id}); refreshAuth(); }, 'link-btn'));
      ops.appendChild(makeBtn('删除', async () => { await post('/api/auth/remove',{user_id:a.user_id}); refreshAuth(); }, 'link-btn danger'));
      div.appendChild(ops); el.accountList.appendChild(div);
    });
    el.authStatus.textContent = state.authed ? '已登录 '+state.accounts.length+' 个账号' : '未登录。登录后可访问个人库与标记功能。';
  }

  // ---------- Export ----------
  function movieCols() {
    return [['番号',m=>text(m.number)],['标题',m=>text(m.title)],['ID',m=>text(m.id)],
      ['发行日期',m=>text(m.release_date).slice(0,10)],['时长',m=>text(m.duration)],
      ['评分',m=>text(m.score)],['磁力数',m=>text(m.magnets_count)],['封面',m=>text(m.cover_url||'')]];
  }
  function entityCols() {
    return [['名称',m=>text(m.name||m.title||m.name_zht||m.number)],['ID',m=>text(m.id)],
      ['番号',m=>text(m.number)],['类型',m=>kindLabel(detectKind(m))],['影片数',m=>text(m.movies_count||m.videos_count||'')]];
  }
  function rowsFromItems(items, isMovie) {
    const cols = isMovie ? movieCols() : entityCols();
    const rows = [cols.map(c=>c[0])];
    items.forEach(m => rows.push(cols.map(c=>c[1](m))));
    return rows;
  }
  function exportItems(items, label, isMovie, format) {
    const rows = rowsFromItems(items, isMovie);
    const name = 'javdb-'+safeName(label);
    if (format==='excel') downloadWorkbook([{name:'Results', rows}], name+'.xls');
    else download(new Blob(['\ufeff'+rows.map(r=>r.join('\t')).join('\r\n')],{type:'text/plain;charset=utf-8'}),name+'.txt');
  }

  // All long exports run as background tasks so the UI stays responsive and
  // shows live progress in the Tasks page.
  async function createTask(type, title, params) {
    try {
      // Always attach the user-tunable window. The server clamps both bounds to
      // its safe floor, so even a crafted small value cannot bypass the limit.
      const p = Object.assign({}, params||{}, currentDelayParams());
      const t = await post('/api/tasks', { type, title, params: p });
      const [lo, hi] = delayRangeSec();
      const span = (lo === hi) ? (lo + ' 秒') : (lo + '–' + hi + ' 秒随机');
      toast('已创建任务：'+title+'（间隔 '+span+'，在「任务」页查看进度）');
      switchView('tasks');
      loadTasks();
      return t;
    } catch (e) { toast('创建任务失败：'+e.message, true); }
  }

  function exportAll(ctx, label) {
    const p = Object.assign({}, ctx.params||{}, {source:ctx.source, is_movie:ctx.isMovie?'true':'false', title:label});
    createTask('export-all', '导出全部 · '+label, p);
  }

  function exportListAll(cur) {
    createTask('list-all', '清单全部影片 · '+cur.title, {id:cur.id, kind:'list', title:cur.title});
  }

  function exportMagnetsReport(cur, preferTxt) {
    createTask('list-magnets', '清单磁力 · '+cur.title, {id:cur.id, kind:'list', title:cur.title})
      .then(t => { if (preferTxt && t && t.id) downloadWhenReady(t.id, true); });
  }

  // The magnet task always builds both files; when the user asked for the plain
  // TXT we wait for it and hand it over directly instead of another click.
  function downloadWhenReady(id, wantTxt) {
    const stop = Date.now() + 3 * 60 * 60 * 1000;
    const tick = async () => {
      try {
        const t = await api('/api/tasks/'+encodeURIComponent(id));
        if (t.status === 'done') {
          if (wantTxt && !t.has_txt) { toast('该任务没有可用的 TXT 结果', true); return; }
          window.location.href = '/api/tasks/'+encodeURIComponent(id)+'/download'+(wantTxt?'?fmt=txt':'');
          return;
        }
        if (t.status === 'error' || t.status === 'canceled') {
          toast('任务未完成：'+(t.error||t.status), true);
          return;
        }
      } catch (_) { /* keep polling */ }
      if (Date.now() > stop) return;
      setTimeout(tick, 3000);
    };
    setTimeout(tick, 2000);
  }

  // ---------- Tasks page ----------
  async function loadTasks() {
    try {
      const data = await api('/api/tasks');
      renderTasks(data.tasks||[]);
    } catch (e) { el.taskList.innerHTML = '<p class="status">加载失败：'+esc(e.message)+'</p>'; }
  }
  // Detail panels are rebuilt on every poll, so keep the payload and the
  // "which tasks are expanded" state outside the DOM.
  const taskDetailCache = new Map();
  const openTaskDetails = new Set();

  function renderTasks(tasks) {
    if (!tasks.length) { el.taskList.innerHTML = '<p class="muted">暂无任务</p>'; return; }
    const active = tasks.some(t => t.status==='running'||t.status==='queued');
    // The list is rebuilt on every poll, so scroll offsets of open detail
    // tables have to be captured before the old nodes are discarded; otherwise
    // reading a long magnet table snaps back to the top every 1.5 seconds.
    const scrollState = new Map();
    el.taskList.querySelectorAll('.task-card').forEach(c => {
      const table = c.querySelector('.task-detail-table');
      if (table) scrollState.set(c.dataset.id, {top: table.scrollTop, left: table.scrollLeft});
    });
    el.taskList.innerHTML = '';
    tasks.forEach(t => {
      const card = document.createElement('div');
      card.className = 'task-card';
      card.dataset.id = t.id;
      const statusText = ({queued:'排队中',running:'进行中',done:'已完成',error:'失败',canceled:'已取消'})[t.status]||t.status;
      const pct = Math.max(0, Math.min(100, t.progress||0));
      let progressInner = '';
      if (t.status === 'done') progressInner = '<div class="task-progress done"><div class="task-progress-fill" style="width:100%"></div></div>';
      else if (t.status === 'error') progressInner = '<div class="task-progress error"><div class="task-progress-fill" style="width:100%"></div></div>';
      else progressInner = '<div class="task-progress"><div class="task-progress-fill" style="width:'+pct+'%"></div></div>';
      const countText = t.total ? (' · '+t.current+'/'+t.total) : '';
      card.innerHTML =
        '<div class="task-head"><div class="task-title">'+esc(t.title)+' <span class="task-status status-'+esc(t.status)+'">'+statusText+'</span></div>'+
        '<span class="task-time">'+esc((t.created_at||'').replace('T',' ').slice(0,19))+'</span></div>'+
        progressInner+
        '<div class="task-msg">'+esc(t.message||'')+countText+'</div>'+
        (t.error ? '<div class="task-error">'+esc(t.error)+'</div>' : '')+
        '<div class="task-actions"></div>';
      const acts = card.querySelector('.task-actions');
      if (t.status === 'done') acts.appendChild(makeBtn('下载 Excel', () => { window.location.href = '/api/tasks/'+encodeURIComponent(t.id)+'/download'; }, 'btn primary small'));
      if (t.status === 'done' && t.has_txt) acts.appendChild(makeBtn('下载 TXT（纯磁力）', () => { window.location.href = '/api/tasks/'+encodeURIComponent(t.id)+'/download?fmt=txt'; }, 'btn ghost small'));
      if (t.has_detail) acts.appendChild(makeBtn(openTaskDetails.has(t.id) ? '收起详情' : '查看详情', () => toggleTaskDetail(card, t), 'btn ghost small'));
      if (t.status === 'running' || t.status === 'queued') acts.appendChild(makeBtn('取消', async () => { await post('/api/tasks/'+encodeURIComponent(t.id)+'/cancel', {}); loadTasks(); }, 'btn ghost small'));
      if (t.status !== 'running' && t.status !== 'queued') acts.appendChild(makeBtn('删除', () => deleteTask(t.id, t.title), 'btn ghost small'));
      el.taskList.appendChild(card);
      if (openTaskDetails.has(t.id)) showTaskDetail(card, t, false, scrollState.get(t.id));
    });
    if (active && !taskPollTimer) startTaskPolling();
    if (!active) stopTaskPolling();
  }

  async function toggleTaskDetail(card, t) {
    if (openTaskDetails.has(t.id)) {
      openTaskDetails.delete(t.id);
      const box = card.querySelector('.task-detail');
      if (box) box.remove();
      // Re-label only the toggle button; other buttons keep their text.
      card.querySelectorAll('.task-actions button').forEach(b => { if (b.textContent === '收起详情') b.textContent = '查看详情'; });
      return;
    }
    openTaskDetails.add(t.id);
    showTaskDetail(card, t, true);
  }

  async function showTaskDetail(card, t, force, scroll) {
    let box = card.querySelector('.task-detail');
    if (box && !force) return;
    if (!box) {
      box = document.createElement('div');
      box.className = 'task-detail';
      card.appendChild(box);
    }
    card.querySelectorAll('.task-actions button').forEach(b => { if (b.textContent === '查看详情') b.textContent = '收起详情'; });
    let detail = taskDetailCache.get(t.id);
    if (!detail) {
      box.innerHTML = '<p class="muted">加载中…</p>';
      try {
        const data = await api('/api/tasks/'+encodeURIComponent(t.id)+'/detail');
        detail = data.detail;
        taskDetailCache.set(t.id, detail);
      } catch (e) { box.innerHTML = '<p class="task-error">加载失败：'+esc(e.message)+'</p>'; return; }
    }
    if (!detail) { box.innerHTML = '<p class="muted">该任务没有可查看的明细</p>'; return; }
    let html = '';
    if (detail.note) html += '<div class="task-detail-note">'+esc(detail.note)+'</div>';
    const cols = detail.columns || [];
    const rows = detail.rows || [];
    if (!rows.length) html += '<p class="muted">没有明细数据</p>';
    else {
      html += '<div class="task-detail-table"><table><thead><tr>'+
        cols.map(c => '<th>'+esc(c)+'</th>').join('')+'</tr></thead><tbody>'+
        rows.map(r => '<tr>'+cols.map((_,i) => '<td>'+esc(r[i] === undefined || r[i] === null ? '' : r[i])+'</td>').join('')+'</tr>').join('')+
        '</tbody></table></div>';
    }
    box.innerHTML = html;
    if (scroll) {
      const table = box.querySelector('.task-detail-table');
      if (table) { table.scrollTop = scroll.top; table.scrollLeft = scroll.left; }
    }
  }

  async function deleteTask(id, title) {
    try {
      await post('/api/tasks/'+encodeURIComponent(id)+'/delete', {});
      openTaskDetails.delete(id + '');
      taskDetailCache.delete(id);
      toast('已删除任务：'+title);
      loadTasks();
    } catch (e) { toast('删除失败：'+e.message, true); }
  }

  function startTaskPolling() {
    if (taskPollTimer) return;
    taskPollTimer = setInterval(() => { if (state.view === 'tasks') loadTasks(); else stopTaskPolling(); }, 1500);
  }
  function stopTaskPolling() {
    if (taskPollTimer) { clearInterval(taskPollTimer); taskPollTimer = null; }
  }

  $('refreshTasks').addEventListener('click', loadTasks);
  $('clearDoneTasks').addEventListener('click', async () => {
    try {
      const data = await api('/api/tasks');
      const done = (data.tasks||[]).filter(t => ['done','error','canceled'].includes(t.status));
      for (const t of done) {
        await post('/api/tasks/'+encodeURIComponent(t.id)+'/delete', {});
        openTaskDetails.delete(t.id);
        taskDetailCache.delete(t.id);
      }
      toast('已清除 '+done.length+' 个已结束的任务');
      loadTasks();
    } catch (e) { toast('操作失败：'+e.message, true); }
  });

  function chunkRows(rows, size, prefix) {
    if (rows.length <= size+1) return [{name:prefix, rows}];
    const header = rows[0], body = rows.slice(1), sheets = [];
    for (let i=0; i<body.length; i+=size) sheets.push({name:prefix+(sheets.length+1), rows:[header].concat(body.slice(i,i+size))});
    return sheets;
  }
  function downloadWorkbook(sheets, filename) {
    const x=s=>String(s===null||s===undefined?'':s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
    const worksheets = sheets.map(sh =>
      '<Worksheet ss:Name="'+x(sh.name)+'"><Table>\n'+
      sh.rows.map(r=>'<Row>'+r.map(c=>'<Cell><Data ss:Type="String">'+x(c)+'</Data></Cell>').join('')+'</Row>').join('\n')+
      '\n</Table></Worksheet>').join('\n');
    const xml='<?xml version="1.0" encoding="UTF-8"?>\n<?mso-application progid="Excel.Sheet"?>\n'+
      '<Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet">\n'+
      worksheets+'\n</Workbook>';
    download(new Blob(['\ufeff'+xml],{type:'application/vnd.ms-excel;charset=utf-8'}),filename);
  }
  function safeName(s){ return String(s||'export').replace(/[\\/:*?"<>|\s]/g,'_').slice(0,60); }
  function download(blob,filename){ const u=URL.createObjectURL(blob); const a=document.createElement('a'); a.href=u; a.download=filename; document.body.appendChild(a); a.click(); a.remove(); setTimeout(()=>URL.revokeObjectURL(u),1000); }

  // ---------- Live logs (Server-Sent Events) ----------
  let logSource = null;
  let logAutoScroll = true;
  // Highest seq already rendered. Every (re)connect replays the server's
  // backlog, so without this the same lines would be appended again — and push
  // older history out of the 800-line window.
  let logLastSeq = 0;
  const LOG_MAX_LINES = 800;

  function appendLogLine(e) {
    if (!el.logPanel) return;
    const empty = el.logPanel.querySelector('.log-empty');
    if (empty) empty.remove();
    const line = document.createElement('div');
    line.className = 'log-line' + (e.level === 'error' ? ' is-error' : '');
    line.innerHTML = '<span class="log-ts">'+esc(e.time)+'</span>'+
      '<span class="log-lv '+esc(e.level||'info')+'">'+esc(e.level||'info')+'</span>'+
      '<span class="log-msg">'+esc(e.msg)+'</span>';
    el.logPanel.appendChild(line);
    while (el.logPanel.childElementCount > LOG_MAX_LINES) el.logPanel.removeChild(el.logPanel.firstElementChild);
    if (logAutoScroll) el.logPanel.scrollTop = el.logPanel.scrollHeight;
  }

  function startLogStream() {
    if (logSource || !window.EventSource) return;
    logSource = new EventSource('/api/logs/stream?backlog=200');
    logSource.onmessage = ev => {
      let entry;
      try { entry = JSON.parse(ev.data); } catch (_) { return; /* ignore bad frame */ }
      // Skip anything already shown: a replayed backlog after reconnect, or a
      // second connection created by leaving and re-entering the Logs page.
      if (entry.seq && entry.seq <= logLastSeq) return;
      if (entry.seq) logLastSeq = entry.seq;
      appendLogLine(entry);
    };
    // EventSource reconnects on its own; the backlog replay is deduplicated above.
  }
  function stopLogStream() {
    if (logSource) { logSource.close(); logSource = null; }
  }

  if (el.logClear) el.logClear.addEventListener('click', () => {
    el.logPanel.innerHTML = '<div class="log-empty">暂无日志</div>';
  });
  if (el.logPause) el.logPause.addEventListener('click', () => {
    logAutoScroll = !logAutoScroll;
    el.logPause.textContent = logAutoScroll ? '暂停滚动' : '继续滚动';
    if (logAutoScroll) el.logPanel.scrollTop = el.logPanel.scrollHeight;
  });
  // Scrolling up pauses auto-follow so reading history is not yanked away.
  if (el.logPanel) el.logPanel.addEventListener('scroll', () => {
    const nearBottom = el.logPanel.scrollHeight - el.logPanel.scrollTop - el.logPanel.clientHeight < 40;
    if (!nearBottom && logAutoScroll) { logAutoScroll = false; el.logPause.textContent = '继续滚动'; }
  });

  // ---------- Boot ----------
  initDelay();
  state.displayMode = localStorage.getItem('javdb_display_mode') === 'list' ? 'list' : 'wall';
  loadOptions().then(() => {
    const params = new URLSearchParams(location.search);
    // Support shareable search links: ?q=keyword auto-runs a search once.
    const q = params.get('q');
    if (q) { el.q.value = q; doSearch(1); }
    // Support shareable list links: ?list=<id or full URL>.
    const listParam = params.get('list');
    if (listParam) {
      const id = parseListId(listParam);
      if (id) { el.listId.value = id; openEntity('list', id, '清单 ' + id); }
    }
  });
  refreshAuth();
})();
