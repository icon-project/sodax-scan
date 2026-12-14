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

  try { takeThemeParam(); applyTheme(readPref()); } catch (e) {}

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
    var buttons = picker.querySelectorAll('.tp-seg[data-value]');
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
      var b = e.target.closest('.tp-seg[data-value]');
      if (b) choose(b.dataset.value);
    });
    picker.addEventListener('keydown', function (e) {
      if (e.altKey || e.ctrlKey || e.metaKey || !e.target.closest('[data-value]')) return;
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

  function initMenuForms() {
    document.querySelectorAll('form[data-menu-form]').forEach(function (form) {
      var apply = form.querySelector('[data-apply]');
      var inputs = Array.prototype.slice.call(form.querySelectorAll('.menu-input'));
      form.addEventListener('submit', function (e) {
        e.preventDefault();
        var params = new URLSearchParams();
        new FormData(form).forEach(function (v, k) { if (v !== '') params.append(k, v); });
        var qs = params.toString();
        location.href = form.getAttribute('action') + (qs ? '?' + qs : '');
      });
      if (!form.hasAttribute('data-multi')) {
        apply.hidden = true;
        form.addEventListener('change', function () { form.requestSubmit(); });
        return;
      }
      var picked = form.querySelector('[data-picked]');
      var max = Number(form.dataset.max) || inputs.length;
      var initial = selection();
      function selection() {
        return inputs.filter(function (i) { return i.checked; }).map(function (i) { return i.value; }).join(',');
      }
      function render() {
        var checked = inputs.filter(function (i) { return i.checked; });
        picked.textContent = '';
        checked.forEach(function (i) {
          var chip = document.createElement('button');
          chip.type = 'button';
          chip.className = 'picked-chip';
          chip.dataset.value = i.value;
          chip.setAttribute('aria-label', 'Remove ' + i.dataset.label);
          chip.textContent = i.dataset.label + ' ';
          var x = document.createElement('span');
          x.setAttribute('aria-hidden', 'true');
          x.textContent = '×';
          chip.appendChild(x);
          picked.appendChild(chip);
        });
        picked.hidden = checked.length === 0;
        inputs.forEach(function (i) { i.disabled = !i.checked && checked.length >= max; });
        apply.hidden = selection() === initial;
      }
      picked.addEventListener('click', function (e) {
        e.stopPropagation();
        var chip = e.target.closest('.picked-chip');
        if (!chip) return;
        inputs.forEach(function (i) { if (i.value === chip.dataset.value) i.checked = false; });
        render();
      });
      form.addEventListener('change', render);
      render();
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
        btn.querySelector('[data-copy-icon]').hidden = true;
        btn.querySelector('[data-copied-icon]').hidden = false;
        tip.classList.add('is-shown');
        live.textContent = 'Copied';
        clearTimeout(btn.copyTimer);
        btn.copyTimer = setTimeout(function () {
          btn.querySelector('[data-copy-icon]').hidden = false;
          btn.querySelector('[data-copied-icon]').hidden = true;
          tip.classList.remove('is-shown');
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
      active.forEach(function (e) { e.classList.remove('hash-hl'); });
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
        m.classList.add('hash-hl');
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

  var PILL_STATUSES = ['executed', 'failed', 'rollbacked', 'delivered', 'attested', 'pending'];
  var RECHECK_SECONDS = 20;
  var MAX_RECHECKS = 6;

  function renderPill(holder, status) {
    var s = String(status || '').toLowerCase();
    var variant = PILL_STATUSES.indexOf(s) >= 0 ? s : 'fallback';
    var label = s || 'unknown';
    var pill = document.createElement('span');
    pill.className = 'pill pill-' + variant;
    var dot = document.createElement('span');
    dot.className = 'pill-dot';
    dot.setAttribute('aria-hidden', 'true');
    pill.appendChild(dot);
    pill.appendChild(document.createTextNode(label.charAt(0).toUpperCase() + label.slice(1)));
    holder.replaceChildren(pill);
  }

  function initResubmit() {
    var root = document.querySelector('[data-resubmit]');
    var form = root && root.querySelector('[data-resubmit-form]');
    if (!form) return;
    var button = form.querySelector('[data-resubmit-button]');
    var hint = form.querySelector('[data-resubmit-hint]');
    var error = form.querySelector('[data-resubmit-error]');
    var feedback = root.querySelector('[data-resubmit-feedback]');
    var pill = root.querySelector('[data-status-pill]');
    var attempts = 0;

    function idle(message) {
      button.disabled = false;
      button.textContent = 'Re-submit to relay';
      feedback.textContent = '';
      if (message) hint.textContent = message;
    }

    function showError(message) {
      error.textContent = message;
      error.hidden = false;
      idle();
    }

    function check() {
      feedback.textContent = 'Checking on-chain status…';
      fetch('/api/messages/' + encodeURIComponent(root.dataset.messageId), { cache: 'no-store' })
        .then(function (res) { return res.json(); })
        .then(function (json) { return json && json.data && json.data[0] && json.data[0].status; })
        .catch(function () { return null; })
        .then(function (status) {
          if (status) renderPill(pill, status);
          if (status && status.toLowerCase() !== 'pending') {
            feedback.textContent = '';
            form.remove();
            return;
          }
          if (attempts >= MAX_RECHECKS) {
            idle('Still pending after several checks, you can re-submit again.');
            return;
          }
          countdown();
        });
    }

    function countdown() {
      attempts += 1;
      var left = RECHECK_SECONDS;
      function step() {
        if (left <= 0) return check();
        feedback.textContent = 'Re-checking on-chain status in ' + left + 's…';
        left -= 1;
        setTimeout(step, 1000);
      }
      step();
    }

    form.addEventListener('submit', function (ev) {
      ev.preventDefault();
      error.hidden = true;
      button.disabled = true;
      button.textContent = 'Working…';
      feedback.textContent = 'Submitting to relay…';
      fetch(form.action, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ chain_id: form.elements.chain_id.value, tx_hash: form.elements.tx_hash.value })
      })
        .then(function (res) {
          if (!res.ok) {
            showError(res.status === 401 ? 'Session expired. Re-enter debug mode.' : 'Re-submit failed. Try again.');
            return;
          }
          attempts = 0;
          countdown();
        })
        .catch(function () { showError('Re-submit failed. Try again.'); });
    });
  }

  document.addEventListener('DOMContentLoaded', function () {
    initThemePicker();
    initMenus();
    initMenuForms();
    initAutosubmit();
    initCopy();
    initLive();
    initSiblings();
    initHashHighlight();
    initResubmit();
    initTycoon();
  });

  /* Tycoon mode (seasonal) */

  function takeThemeParam() {
    function isTheme(p) { return /^theme(=|$)/.test(p); }
    var parts = location.search.slice(1).split('&');
    var first = parts.find(isTheme);
    if (first === undefined) return;
    var kept = parts.filter(function (p) { return !isTheme(p); });
    var t = first.slice(6);
    if (PREFS.indexOf(t) >= 0) {
      try {
        if (t === 'system') localStorage.removeItem(STORAGE_KEY);
        else localStorage.setItem(STORAGE_KEY, t);
      } catch (e) {}
    }
    var q = kept.filter(Boolean).join('&');
    history.replaceState(history.state, '', location.pathname + (q ? '?' + q : '') + location.hash);
  }

  function initTycoon() {
    var links = document.querySelectorAll('[data-tycoon]');
    if (!links.length) return;
    links.forEach(function (a) { a.dataset.tycoon = a.getAttribute('href'); });
    function refresh() {
      var p = normalize(root.dataset.themePref);
      links.forEach(function (a) { a.href = a.dataset.tycoon + '?theme=' + p; });
    }
    refresh();
    new MutationObserver(refresh).observe(root, { attributes: true, attributeFilter: ['data-theme-pref'] });

    var picker = document.querySelector('[data-theme-picker]');
    var link = picker && picker.querySelector('.tp-link');
    if (!link) return;
    var timers = [];
    function reset() {
      timers.forEach(clearTimeout);
      timers = [];
      picker.classList.remove('tp-going');
    }
    link.addEventListener('click', function (e) {
      if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
      if (picker.classList.contains('tp-going') || window.matchMedia(REDUCED_MOTION).matches) return;
      e.preventDefault();
      picker.classList.add('tp-going');
      timers.push(setTimeout(function () {
        location.assign(link.href);
        timers.push(setTimeout(reset, 2000));
      }, 250));
    });
    picker.addEventListener('click', function (e) { if (e.target.closest('[data-value]')) reset(); });
    window.addEventListener('pagehide', reset);
    window.addEventListener('pageshow', reset);
  }
})();
