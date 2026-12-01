(function () {
  'use strict';

  var STORAGE_KEY = 'sodax-scan-theme';
  var DARK_QUERY = '(prefers-color-scheme: dark)';
  var REDUCED_MOTION = '(prefers-reduced-motion: reduce)';
  var COLORS = { light: '#F8F3F3', dark: '#1A1212' };
  var PREFS = ['light', 'dark', 'system'];
  var root = document.documentElement;

  function normalize(p) { return p === 'light' || p === 'dark' ? p : 'system'; }

  function readPref() {
    try { return normalize(localStorage.getItem(STORAGE_KEY)); } catch (e) { return 'system'; }
  }

  function applyTheme(pref) {
    var p = normalize(pref);
    var dark = p === 'dark' || (p === 'system' && window.matchMedia(DARK_QUERY).matches);
    root.classList.toggle('dark', dark);
    root.dataset.themePref = p;
    root.style.colorScheme = dark ? 'dark' : 'light';
    var meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute('content', dark ? COLORS.dark : COLORS.light);
  }

  try { applyTheme(readPref()); } catch (e) {}

  function animatedApply(pref) {
    if (window.matchMedia(REDUCED_MOTION).matches) return applyTheme(pref);
    root.classList.add('theme-switching');
    requestAnimationFrame(function () { applyTheme(pref); });
    clearTimeout(animatedApply.timer);
    animatedApply.timer = setTimeout(function () { root.classList.remove('theme-switching'); }, 220);
  }

  function initThemePicker() {
    var picker = document.querySelector('[data-theme-picker]');
    if (!picker) return;
    var buttons = picker.querySelectorAll('.tp-seg');
    function sync(pref) {
      buttons.forEach(function (b) {
        var on = b.dataset.value === pref;
        b.setAttribute('aria-checked', on ? 'true' : 'false');
        b.tabIndex = on ? 0 : -1;
      });
    }
    function choose(pref, focus) {
      var p = normalize(pref);
      try {
        if (p === 'system') localStorage.removeItem(STORAGE_KEY);
        else localStorage.setItem(STORAGE_KEY, p);
      } catch (e) {}
      animatedApply(p);
      sync(p);
      if (focus) picker.querySelector('[data-value="' + p + '"]').focus();
    }
    sync(readPref());
    picker.addEventListener('click', function (e) {
      var b = e.target.closest('.tp-seg');
      if (b) choose(b.dataset.value);
    });
    picker.addEventListener('keydown', function (e) {
      if (e.altKey || e.ctrlKey || e.metaKey) return;
      var i = PREFS.indexOf(normalize(root.dataset.themePref));
      var next = null;
      if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') next = PREFS[(i + 2) % 3];
      else if (e.key === 'ArrowRight' || e.key === 'ArrowDown') next = PREFS[(i + 1) % 3];
      else if (e.key === 'Home') next = PREFS[0];
      else if (e.key === 'End') next = PREFS[2];
      if (!next) return;
      e.preventDefault();
      choose(next, true);
    });
    window.matchMedia(DARK_QUERY).addEventListener('change', function () {
      if (normalize(root.dataset.themePref) === 'system') animatedApply('system');
    });
    window.addEventListener('storage', function (e) {
      if (e.key !== null && e.key !== STORAGE_KEY) return;
      var p = readPref();
      applyTheme(p);
      sync(p);
    });
  }

  function initMenus() {
    var menus = document.querySelectorAll('details[data-menu]');
    menus.forEach(function (d) {
      d.addEventListener('toggle', function () {
        if (!d.open) return;
        menus.forEach(function (o) { if (o !== d && !o.contains(d)) o.open = false; });
        var input = d.querySelector('[data-menu-filter]');
        if (input) input.focus();
      });
    });
    document.addEventListener('click', function (e) {
      menus.forEach(function (d) { if (d.open && !d.contains(e.target)) d.open = false; });
    });
    document.addEventListener('keydown', function (e) {
      if (e.key !== 'Escape') return;
      menus.forEach(function (d) {
        if (!d.open) return;
        d.open = false;
        d.querySelector('summary').focus();
      });
    });
    document.querySelectorAll('[data-menu-filter]').forEach(function (input) {
      input.addEventListener('input', function () {
        var q = input.value.trim().toLowerCase();
        input.closest('details').querySelectorAll('li[data-search]').forEach(function (li) {
          li.hidden = q !== '' && li.dataset.search.indexOf(q) === -1;
        });
      });
    });
  }

  function initAutosubmit() {
    document.addEventListener('change', function (e) {
      if (e.target.matches('select[data-autosubmit]')) e.target.form.submit();
    });
  }

  function initCopy() {
    document.addEventListener('click', function (e) {
      var btn = e.target.closest('[data-copy]');
      if (!btn || !navigator.clipboard) return;
      e.preventDefault();
      navigator.clipboard.writeText(btn.dataset.copy).then(function () {
        var wrap = btn.parentElement;
        var tip = wrap.querySelector('[data-copied-tip]');
        var live = wrap.querySelector('[data-copied-live]');
        btn.querySelector('[data-copy-icon]').classList.add('hidden');
        btn.querySelector('[data-copied-icon]').classList.remove('hidden');
        tip.classList.replace('opacity-0', 'opacity-100');
        live.textContent = 'Copied';
        clearTimeout(btn.copyTimer);
        btn.copyTimer = setTimeout(function () {
          btn.querySelector('[data-copy-icon]').classList.remove('hidden');
          btn.querySelector('[data-copied-icon]').classList.add('hidden');
          tip.classList.replace('opacity-100', 'opacity-0');
          live.textContent = '';
        }, 1500);
      }, function () {});
    });
  }

  function rowIds(el) {
    var ids = {};
    el.querySelectorAll('[data-row-id]').forEach(function (r) { ids[r.dataset.rowId] = true; });
    return ids;
  }

  function initLive() {
    var live = document.getElementById('live');
    if (!live || !live.dataset.liveUrl) return;
    var busy = false;
    function tick() {
      if (busy || document.hidden) return;
      busy = true;
      fetch(live.dataset.liveUrl, { cache: 'no-store', headers: { Accept: 'text/html' } })
        .then(function (res) {
          if (!res.ok) throw new Error(res.status);
          var total = res.headers.get('X-Total-Messages');
          if (total) document.querySelectorAll('[data-total]').forEach(function (t) { t.textContent = total; });
          return res.text();
        })
        .then(function (html) {
          if (html === live.lastHTML) return;
          var before = rowIds(live);
          var hadRows = Object.keys(before).length > 0;
          live.innerHTML = html;
          live.lastHTML = html;
          if (!hadRows) return;
          live.querySelectorAll('[data-row-id]').forEach(function (r) {
            if (before[r.dataset.rowId]) return;
            r.classList.add(r.tagName === 'LI' ? 'card-enter' : 'row-enter');
          });
        })
        .catch(function () {})
        .then(function () { busy = false; });
    }
    setInterval(tick, 2000);
    document.addEventListener('visibilitychange', tick);
  }

  function initSiblings() {
    var box = document.querySelector('[data-siblings-url]');
    if (!box) return;
    var status = document.querySelector('[data-siblings-status]');
    var until = Number(box.dataset.youngUntil);
    var lastChecked = null;
    var nextAt = Date.now() + 30000;
    function render() {
      if (!status) return;
      var now = Date.now();
      if (now >= until) { status.remove(); status = null; return; }
      var text = lastChecked ? 'Last checked ' + Math.floor((now - lastChecked) / 1000) + 's ago' : 'Watching for new siblings';
      text += ' • next check in ' + Math.max(0, Math.ceil((nextAt - now) / 1000)) + 's';
      status.textContent = text;
    }
    function poll() {
      if (Date.now() >= until) return;
      fetch(box.dataset.siblingsUrl, { cache: 'no-store' })
        .then(function (res) { return res.ok ? res.text() : null; })
        .then(function (html) {
          if (html !== null) { box.innerHTML = html; lastChecked = Date.now(); }
        })
        .catch(function () {})
        .then(function () {
          nextAt = Date.now() + 30000;
          if (nextAt < until) setTimeout(poll, 30000);
        });
    }
    setTimeout(poll, 30000);
    var t = setInterval(function () { render(); if (!status) clearInterval(t); }, 1000);
    render();
  }

  function initHashHighlight() {
    var active = [];
    function clear() {
      active.forEach(function (e) {
        e.style.backgroundColor = '';
        e.style.color = '';
        e.style.borderRadius = '';
        e.style.boxShadow = '';
      });
      active = [];
    }
    document.addEventListener('mouseover', function (ev) {
      var target = ev.target.closest && ev.target.closest('[data-hash-scope] [data-hash]');
      if (!target) return;
      var hash = target.getAttribute('data-hash');
      var matches = document.querySelectorAll('[data-hash-scope] [data-hash="' + CSS.escape(hash) + '"]');
      if (matches.length < 2) return;
      clear();
      matches.forEach(function (m) {
        m.style.backgroundColor = 'rgb(var(--hash-hl-bg))';
        m.style.color = 'rgb(var(--hash-hl-fg))';
        m.style.borderRadius = '2px';
        m.style.boxShadow = '0 0 0 2px rgb(var(--hash-hl-bg))';
        active.push(m);
      });
    });
    document.addEventListener('mouseout', function (ev) {
      var target = ev.target.closest && ev.target.closest('[data-hash]');
      if (!target) return;
      var related = ev.relatedTarget && ev.relatedTarget.closest && ev.relatedTarget.closest('[data-hash-scope] [data-hash]');
      if (related) return;
      clear();
    });
  }

  document.addEventListener('DOMContentLoaded', function () {
    initThemePicker();
    initMenus();
    initAutosubmit();
    initCopy();
    initLive();
    initSiblings();
    initHashHighlight();
  });
})();
