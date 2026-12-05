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
  };

  const el = {};
  ['q','type','zone','sort','filter','limit','page','health','authBtn','authModal',
   'authStatus','loginForm','loginUser','loginPass','loginUse','accountList','checkAuth',
   'drawer','drawerTitle','drawerBody','backBtn','overlay',
   'searchResults','discoverResults','libraryResults',
   'browseZone','browseTag','browseYear','browseMonth','browseSort',
   'rankKind','rankPeriod','topYear','topZone',
   'browseControls','rankingsControls','top250Controls','libraryHint',
   'taskList','refreshTasks','clearDoneTasks','taskDelay'
  ].forEach(id => el[id] = $(id));
  let taskPollTimer = null;

  // Request delay is user-tunable, but the server enforces a hard 5s floor.
  // We mirror that minimum here so the UI never suggests a smaller value.
  const DELAY_MIN_SEC = 5;
  const DELAY_KEY = 'javdb_task_delay_sec';
  function currentDelayMs() {
    let v = parseInt(el.taskDelay && el.taskDelay.value, 10);
    if (!isFinite(v) || v < DELAY_MIN_SEC) v = DELAY_MIN_SEC;
    return String(v * 1000);
  }
  function initDelay() {
    if (!el.taskDelay) return;
    let saved = parseInt(localStorage.getItem(DELAY_KEY), 10);
    if (!isFinite(saved) || saved < DELAY_MIN_SEC) saved = DELAY_MIN_SEC;
    el.taskDelay.value = saved;
    el.taskDelay.addEventListener('change', () => {
      let v = parseInt(el.taskDelay.value, 10);
      if (!isFinite(v) || v < DELAY_MIN_SEC) v = DELAY_MIN_SEC;
      el.taskDelay.value = v;
      localStorage.setItem(DELAY_KEY, String(v));
    });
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
    if (view === 'discover') ensureBrowse();
    if (view === 'rankings') ensureRankings();
    if (view === 'library') loadLibrary(document.querySelector('.subtab[data-library].active')?.dataset.library || 'watched');
    if (view === 'tasks') { loadTasks(); startTaskPolling(); }
    else stopTaskPolling();
  }
  $('homeBtn').addEventListener('click', () => switchView('search'));

  // ---------- Search ----------
  $('searchBtn').addEventListener('click', () => doSearch(1));
  el.q.addEventListener('keydown', e => { if (e.key === 'Enter') doSearch(1); });

  async function doSearch(page) {
    const q = el.q.value.trim();
    if (!q) { toast('请输入关键词'); el.q.focus(); return; }
    el.page.value = page;
    const params = new URLSearchParams({ q, page:String(page), limit:String(parseInt(el.limit.value,10)||30) });
    [['type','type'],['zone','zone'],['sort','sort'],['filter','filter_by']].forEach(([ui,api]) => {
      if (el[ui].value) params.set(api, el[ui].value);
    });
    try {
      const data = await api('/api/search?' + params);
      state.results = data.items || [];
      state.resultLabel = '搜索：' + q;
      const ctx = { source:'search', isMovie: data.key === 'movies', params:{
        q, type: el.type.value, zone: el.zone.value, sort: el.sort.value, filter_by: el.filter.value
      }};
      renderResults(el.searchResults, state.results, state.resultLabel, ctx.isMovie, page, ctx);
    } catch (e) { toast('搜索失败：' + e.message, true); }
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
    head.innerHTML = '<div><h2>' + esc(label) + '</h2><p class="muted">共 ' + items.length + ' 条' +
      (page ? ' · 第 ' + page + ' 页' : '') + '</p></div>';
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
    if (page && page > 1) actions.appendChild(makeBtn('上一页', () => retryPage(page-1)));
    if (items.length) actions.appendChild(makeBtn('下一页', () => retryPage(page+1)));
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

    if (displayMode() === 'wall') renderWall(card, items, isMovie);
    else renderTable(card, items, isMovie);
    slot.appendChild(card);
  }

  // Poster wall: responsive grid of cover cards. Items without artwork (lists,
  // actors, series…) fall back to a compact text card instead of an empty 3:4 box.
  function renderWall(card, items, isMovie) {
    const grid = document.createElement('div');
    grid.className = 'poster-wall';
    items.forEach(item => {
      const name = text(item.title || item.name || item.name_zht || item.number || item.code || '');
      const number = text(item.number || item.code || '');
      const kind = detectKind(item);
      const cover = coverOf(item);
      const count = item.movies_count || item.videos_count;
      const tile = document.createElement('div');
      tile.className = 'poster-tile';
      if (cover) {
        const magnet = item.magnets_count ? '<span class="poster-magnet">磁力 '+esc(String(item.magnets_count))+'</span>' : '';
        tile.innerHTML = '<div class="poster-img"><img src="'+esc(imgUrl(cover))+'" alt="" loading="lazy" referrerpolicy="no-referrer" onerror="this.parentElement.classList.add(\'img-failed\')"><div class="poster-fallback">无封面</div></div>' +
          '<div class="poster-info">'+
            '<div class="poster-title" title="'+esc(name)+'">'+esc(name)+'</div>'+
            '<div class="poster-meta">'+(number ? '<span class="poster-number">'+esc(number)+'</span>' : '')+magnet+'</div>'+
          '</div>';
      } else {
        tile.classList.add('text-only');
        tile.innerHTML = '<div class="poster-text">'+
            '<span class="poster-kind">'+esc(kindLabel(kind))+'</span>'+
            '<span class="poster-text-title" title="'+esc(name)+'">'+esc(name)+'</span>'+
            '<span class="poster-meta">'+
              (number ? '<span class="poster-number">'+esc(number)+'</span>' : '')+
              (count ? '<span class="poster-magnet">'+esc(String(count))+' 部</span>' : '')+
            '</span>'+
          '</div>';
      }
      tile.addEventListener('click', () => openEntityFromItem(item, kind));
      grid.appendChild(tile);
    });
    card.appendChild(grid);
  }

  function renderTable(card, items, isMovie) {
    const wrap = document.createElement('div');
    wrap.className = 'table-wrap';
    const table = document.createElement('table');
    table.innerHTML = '<thead><tr><th>封面</th><th>名称</th><th>番号</th><th>ID</th><th>类型</th><th>发行日期</th><th>磁力</th><th>操作</th></tr></thead>';
    const tbody = document.createElement('tbody');
    items.forEach(item => {
      const tr = document.createElement('tr');
      const name = text(item.title || item.name || item.name_zht || item.number || item.code || '');
      const number = text(item.number || item.code || '');
      const kind = detectKind(item);
      const cover = coverOf(item);
      tr.innerHTML = '<td class="col-cover">' + (cover ? '<img class="thumb" src="'+esc(imgUrl(cover))+'" alt="" loading="lazy" referrerpolicy="no-referrer" onerror="this.style.display=\'none\'">' : '') + '</td>' +
        '<td><a class="row-link">' + esc(name) + '</a></td>' +
        '<td class="col-number">' + esc(number) + '</td>' +
        '<td>' + esc(idOf(item)) + '</td>' +
        '<td>' + esc(kindLabel(kind)) + '</td>' +
        '<td>' + esc(text(item.release_date).slice(0,10)) + '</td>' +
        '<td>' + esc(String(item.magnets_count || '-')) + '</td><td></td>';
      tr.querySelector('.row-link').addEventListener('click', () => openEntityFromItem(item, kind));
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
    if (state.current) renderViewer(); else closeViewer();
  }
  function closeViewer() {
    el.drawer.classList.add('hidden'); el.overlay.classList.add('hidden');
    state.current = null; state.stack = [];
  }
  $('closeDrawer').addEventListener('click', closeViewer);
  el.overlay.addEventListener('click', closeViewer);
  el.backBtn.addEventListener('click', back);
  document.addEventListener('keydown', e => { if (e.key === 'Escape') { if (!el.drawer.classList.contains('hidden')) closeViewer(); else $('authModal').classList.add('hidden'); } });

  function renderViewer() {
    const cur = state.current;
    if (!cur) return;
    el.drawer.classList.remove('hidden'); el.overlay.classList.remove('hidden');
    el.backBtn.disabled = state.stack.length <= 1;
    el.drawerTitle.textContent = cur.title || kindLabel(cur.kind);
    el.drawerBody.innerHTML = '<p class="muted">加载中…</p>';
    if (cur.kind === 'movie') loadMovie(cur);
    else if (cur.kind === 'list') loadList(cur);
    else loadEntity(cur);
  }

  function openEntityFromItem(item, kind, tab) {
    const id = idOf(item);
    const title = text(item.title || item.name || item.name_zht || item.number || item.code || '');
    if (kind === 'list' && id) openEntity('list', id, title);
    else if (kind === 'movie' && id) openEntity('movie', id, title, tab);
    else if (id) openEntity(kind, id, title);
    else toast('该条目没有可用 ID', true);
  }

  async function loadMovie(cur) {
    try {
      const detail = await api('/api/detail?id=' + encodeURIComponent(cur.id));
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
      loadMovieSections(cur.id);
    } catch (e) { el.drawerBody.innerHTML = '<p class="status">加载失败：'+esc(e.message)+'</p>'; }
  }

  function fmt(v) {
    if (v === null || v === undefined) return '-';
    if (Array.isArray(v)) return v.map(x => (x && typeof x === 'object') ? text(x.name||x.title||x.id) : text(x)).join(', ');
    if (typeof v === 'object') return text(v.name||v.title||v.id||JSON.stringify(v));
    return text(v);
  }

  async function loadMovieSections(id) {
    loadRelated(id);
    loadMagnets(id);
    loadComments(id);
    loadAssets(id);
    loadLinked(id);
    loadRelatedMovies(id);
  }

  async function loadRelatedMovies(id) {
    const box = $('vRelatedMovies'); if (!box) return;
    try {
      const d = await api('/api/detail?id='+encodeURIComponent(id));
      const movies = d.relative_movies || d.actor_movies || [];
      if (!movies.length) { box.innerHTML='<p class="muted">暂无相关影片</p>'; return; }
      box.innerHTML = '';
      movies.forEach(m => {
        const name = text(m.number||m.title||m.id);
        const chip = document.createElement('span'); chip.className='linked-chip';
        chip.textContent = name;
        chip.addEventListener('click', () => openEntity('movie', text(m.id), name));
        box.appendChild(chip);
      });
    } catch (e) { box.innerHTML='<p class="muted">加载失败</p>'; }
  }

  async function loadRelated(id) {
    const box = $('vRelated'); if (!box) return;
    try {
      const data = await api('/api/related-lists?id='+encodeURIComponent(id)+'&limit=30');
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

  async function loadLinked(id) {
    const box = $('vLinked'); if (!box) return;
    try {
      const detail = await api('/api/detail?id='+encodeURIComponent(id));
      const chips = [];
      (detail.actors||[]).forEach(a => chips.push(['actor', text(a.id), text(a.name||a.name_zht||a.id)]));
      if (detail.series_id) chips.push(['series', text(detail.series_id), text(detail.series_name||detail.series_id)]);
      if (detail.maker_id) chips.push(['maker', text(detail.maker_id), text(detail.maker_name||detail.maker_id)]);
      if (detail.director_id) chips.push(['director', text(detail.director_id), text(detail.director_name||detail.director_id)]);
      if (detail.publisher_id) chips.push(['maker', text(detail.publisher_id), text(detail.publisher_name||detail.publisher_id)]);
      if (detail.number_letter) chips.push(['code', text(detail.number_letter), text(detail.number_letter)]);
      box.innerHTML = chips.map(([kind,eid,name]) =>
        '<span class="linked-chip" data-kind="'+kind+'" data-id="'+esc(eid)+'">'+esc(kindLabel(kind))+'：'+esc(name)+'</span>').join('') || '<p class="muted">暂无关联实体</p>';
      box.querySelectorAll('.linked-chip').forEach(c => c.addEventListener('click', () =>
        openEntity(c.dataset.kind, c.dataset.id, c.textContent)));
    } catch (e) { box.innerHTML = '<p class="muted">加载失败</p>'; }
  }

  async function loadMagnets(id) {
    const box = $('vMagnets'); if (!box) return;
    try {
      const data = await api('/api/magnets?id='+encodeURIComponent(id));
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

  async function loadAssets(id) {
    const box = $('vAssets'); if (!box) return;
    try {
      const data = await api('/api/assets?id='+encodeURIComponent(id));
      const items = data.items||[];
      if (!items.length) { box.innerHTML='<p class="muted">暂无资源</p>'; return; }
      box.innerHTML = items.map(a => '<div class="comment">'+esc(a.type)+' · <a class="row-link" href="'+esc(a.url)+'" target="_blank">打开</a></div>').join('');
    } catch (e) { box.innerHTML='<p class="muted">加载失败</p>'; }
  }

  async function loadComments(id) {
    const box = $('vComments'); if (!box) return;
    try {
      const data = await api('/api/comments?id='+encodeURIComponent(id));
      const items = data.items||[];
      if (!items.length) { box.innerHTML='<p class="muted">暂无评论</p>'; return; }
      box.innerHTML = items.map(c => '<div class="comment"><strong>'+esc(text(c.user||c.username||'匿名'))+'</strong> '+esc(text(c.content||c.comment||c.body||''))+'</div>').join('');
    } catch (e) { box.innerHTML='<p class="muted">加载失败</p>'; }
  }

  async function loadList(cur) {
    try {
      const info = await api('/api/list-info?id='+encodeURIComponent(cur.id));
      const list = info.list || info;
      let html = '<dl class="detail-grid">';
      [['名称',list.name||list.title||list.name_zht],['描述',list.description],['影片数',list.movies_count],['浏览数',list.views_count],['收藏数',list.collections_count||list.collects_count]].forEach(([k,v]) => {
        html += '<dt>'+esc(k)+'</dt><dd>'+esc(fmt(v))+'</dd>';
      });
      html += '<dt>清单 ID</dt><dd>'+esc(cur.id)+'</dd></dl>';
      html += '<div class="actions" id="listExportBar"></div><div id="vListMovies">加载中…</div>';
      el.drawerBody.innerHTML = html;
      $('listExportBar').appendChild(makeBtn('导出清单全部影片 Excel', () => exportListAll(cur)));
      $('listExportBar').appendChild(makeBtn('导出清单磁力 Excel', () => exportMagnetsReport(cur)));
      const res = await api('/api/list-movies?id='+encodeURIComponent(cur.id)+'&page=1&limit=50');
      state.results = res.items||[]; state.resultLabel = '清单：'+cur.title;
      const ctx = { source:'list-movies', isMovie:true, params:{id:cur.id, kind:'list'} };
      $('vListMovies').innerHTML = '<h3 class="section-title">清单内影片</h3>';
      renderResults($('vListMovies'), state.results, state.resultLabel, true, 1, ctx);
    } catch (e) { el.drawerBody.innerHTML = '<p class="status">加载失败：'+esc(e.message)+'</p>'; }
  }

  async function loadEntity(cur) {
    try {
      const data = await api('/api/entity?kind='+encodeURIComponent(cur.kind)+'&ref='+encodeURIComponent(cur.id)+'&page=1&limit=30');
      const d = data.detail||{};
      let html = '<dl class="detail-grid">';
      [['名称',d.name||d.name_zht||d.title],['ID',data.id],['简介',d.description||d.intro],['影片数',d.movies_count||d.videos_count]].forEach(([k,v]) => {
        html += '<dt>'+esc(k)+'</dt><dd>'+esc(fmt(v))+'</dd>';
      });
      html += '</dl><div id="vEntityMovies"></div>';
      el.drawerBody.innerHTML = html;
      state.results = data.items||[]; state.resultLabel = kindLabel(cur.kind)+'：'+cur.title;
      const ctx = { source:'entity', isMovie:true, params:{id:cur.id, kind:cur.kind} };
      renderResults($('vEntityMovies'), state.results, state.resultLabel, true, 1, ctx);
    } catch (e) { el.drawerBody.innerHTML = '<p class="status">加载失败：'+esc(e.message)+'</p>'; }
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
  // 每个子页只在首次进入时拉一次数据，之后切回来直接复用已渲染的结果。
  const loadedTabs = { browse:false, rankings:false, top250:false };
  function activateDiscoverTab(v) {
    document.querySelectorAll('.subtab[data-discover]').forEach(b => b.classList.toggle('active', b.dataset.discover === v));
    el.browseControls.classList.toggle('hidden', v !== 'browse');
    el.rankingsControls.classList.toggle('hidden', v !== 'rankings');
    el.top250Controls.classList.toggle('hidden', v !== 'top250');
  }
  document.querySelectorAll('.subtab[data-discover]').forEach(btn => btn.addEventListener('click', () => {
    const v = btn.dataset.discover;
    activateDiscoverTab(v);
    // 切到子页时自动加载一次，避免出现空白页
    if (v === 'rankings') ensureRankings();
    if (v === 'top250') ensureTop250();
  }));
  $('browseBtn').addEventListener('click', () => doBrowse(1));
  $('rankBtn').addEventListener('click', () => doRankings());
  $('topBtn').addEventListener('click', () => doTop250());

  function ensureBrowse() { if (!loadedTabs.browse) { loadedTabs.browse = true; doBrowse(1); } }
  function ensureRankings() { if (!loadedTabs.rankings) { loadedTabs.rankings = true; doRankings(); } }
  function ensureTop250() { if (!loadedTabs.top250) { loadedTabs.top250 = true; doTop250(); } }

  async function doBrowse(page) {
    const params = new URLSearchParams({page:String(page), limit:'30', zone:el.browseZone.value, sort:el.browseSort.value});
    if (el.browseTag.value) params.set('tag', el.browseTag.value);
    if (el.browseYear.value) params.set('year', el.browseYear.value);
    if (el.browseMonth.value) params.set('month', el.browseMonth.value);
    try {
      const data = await api('/api/browse?'+params);
      state.results=data.items||[]; state.resultLabel='浏览结果';
      const ctx = { source:'browse', isMovie:true, params:{zone:el.browseZone.value, tag:el.browseTag.value, year:el.browseYear.value, month:el.browseMonth.value, sort:el.browseSort.value} };
      renderResults(el.discoverResults, state.results, state.resultLabel, true, page, ctx);
    } catch(e) {
      loadedTabs.browse = false;
      toast('浏览失败：'+e.message,true);
    }
  }
  async function doRankings() {
    const params = new URLSearchParams({kind:el.rankKind.value, period:el.rankPeriod.value});
    try {
      const data = await api('/api/rankings?'+params);
      const isMovie = data.kind==='movies';
      state.results=data.items||[]; state.resultLabel='排行榜 · '+(isMovie?'影片':kindLabel(data.kind));
      const ctx = { source:'rankings', isMovie, params:{kind:el.rankKind.value, period:el.rankPeriod.value} };
      renderResults(el.discoverResults, state.results, state.resultLabel, isMovie, 1, ctx);
    } catch(e) {
      loadedTabs.rankings = false;
      toast('加载失败：'+e.message,true);
    }
  }
  async function doTop250() {
    const params = new URLSearchParams({year:el.topYear.value, zone:el.topZone.value});
    try {
      const data = await api('/api/top250?'+params);
      state.results=data.items||[]; state.resultLabel='TOP250';
      const ctx = { source:'top250', isMovie:true, params:{zone:el.topZone.value, year:el.topYear.value} };
      renderResults(el.discoverResults, state.results, state.resultLabel, true, 1, ctx);
    } catch(e) {
      loadedTabs.top250 = false;
      toast('加载失败：'+e.message,true);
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
    el.libraryHint.textContent = '加载中…';
    try {
      if (kind === 'lists') {
        const data = await api('/api/my-lists?page=1&limit=50');
        state.results=data.items||[]; state.resultLabel='我的清单';
        el.libraryResults.innerHTML='';
        renderResults(el.libraryResults, state.results, state.resultLabel, false, 1, {source:'my-lists', isMovie:false, params:{}});
      } else {
        const data = await api('/api/user?kind='+encodeURIComponent(kind));
        const isMovie = ['watched','want','recent'].includes(kind);
        state.results=data.items||[]; state.resultLabel='我的库 · '+(LIB_LABELS[kind]||kind);
        el.libraryResults.innerHTML='';
        renderResults(el.libraryResults, state.results, state.resultLabel, isMovie, 1, {source:'user', isMovie, params:{kind}});
      }
      el.libraryHint.textContent = '';
    } catch(e) { el.libraryHint.textContent = '加载失败：'+e.message; }
  }

  // ---------- Auth ----------
  el.authBtn.addEventListener('click', () => { $('authModal').classList.remove('hidden'); refreshAuth(); });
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
      // Always attach the user-tunable delay. The server clamps it to its
      // safe floor, so even a crafted small value cannot bypass the limit.
      const p = Object.assign({}, params||{}, { delay_ms: currentDelayMs() });
      const t = await post('/api/tasks', { type, title, params: p });
      const sec = parseInt(currentDelayMs(),10)/1000;
      toast('已创建任务：'+title+'（间隔 '+sec+' 秒，在「任务」页查看进度）');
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

  function exportMagnetsReport(cur) {
    createTask('list-magnets', '清单磁力 · '+cur.title, {id:cur.id, kind:'list', title:cur.title});
  }

  // ---------- Tasks page ----------
  async function loadTasks() {
    try {
      const data = await api('/api/tasks');
      renderTasks(data.tasks||[]);
    } catch (e) { el.taskList.innerHTML = '<p class="status">加载失败：'+esc(e.message)+'</p>'; }
  }
  function renderTasks(tasks) {
    if (!tasks.length) { el.taskList.innerHTML = '<p class="muted">暂无任务</p>'; return; }
    const active = tasks.some(t => t.status==='running'||t.status==='queued');
    el.taskList.innerHTML = '';
    tasks.forEach(t => {
      const card = document.createElement('div');
      card.className = 'task-card';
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
      if (t.status === 'running' || t.status === 'queued') acts.appendChild(makeBtn('取消', async () => { await post('/api/tasks/'+encodeURIComponent(t.id)+'/cancel', {}); loadTasks(); }, 'btn ghost small'));
      el.taskList.appendChild(card);
    });
    if (active && !taskPollTimer) startTaskPolling();
    if (!active) stopTaskPolling();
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
      // No bulk-delete API; leave history visible. Just refresh for now.
      toast('已完成 '+done.length+' 个任务（历史记录保留）');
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

  // ---------- Boot ----------
  initDelay();
  state.displayMode = localStorage.getItem('javdb_display_mode') === 'list' ? 'list' : 'wall';
  loadOptions().then(() => {
    // Support shareable search links: ?q=keyword auto-runs a search once.
    const q = new URLSearchParams(location.search).get('q');
    if (q) { el.q.value = q; doSearch(1); }
  });
  refreshAuth();
})();
