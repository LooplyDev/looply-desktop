/* Looply — New Year midnight song scheduler.
   Shared by Looply Desktop and Looply Mobile. Talks to the host app through
   window.__looplyCore, which app.js exposes after defining its internals. */
(function () {
  'use strict';

  const NOTICE_KEY = '0.3.1.1';
  const FEATURE_YEAR = 2026;       /* New Year 2027 edition; purged after Jan 1 */
  const PRELOAD_LEAD = 8000;       /* begin resolving the stream 8s before start */
  const MAX_OFFSET = 3599;         /* 59:59 */

  let armedFor = 0;
  let pickerOpen = false;
  let pickerItems = [];
  let styleInjected = false;
  let started = false;

  function core() { return window.__looplyCore || null; }

  /* The New Year feature belongs to the 2026 -> 2027 New Year only. Once local
     midnight passes into Jan 1 it is treated as if it never existed: settings
     are cleared and persisted without the new-year fields, and the UI is removed. */
  function isNewYearSeason(ms) {
    const t = ms == null ? Date.now() : ms;
    return t >= new Date(FEATURE_YEAR, 11, 1, 0, 0, 0, 0).getTime() &&
      t < new Date(FEATURE_YEAR + 1, 0, 1, 0, 0, 0, 0).getTime();
  }
  function hasNewYearData(s) {
    return !!(s && (s.newYearEnabled || (s.newYearSong && s.newYearSong.id) ||
      Number(s.newYearOffset) > 0 || s.newYearNotice));
  }
  function removeGroup() {
    const el = document.getElementById('nyGroup');
    if (el && el.parentNode) el.parentNode.removeChild(el);
  }
  function purgeExpired() {
    removeGroup();
    if (document.getElementById('nyPicker')) closePicker();
    if (document.getElementById('nyNotice')) closeNotice(false);
    const c = core();
    if (!c) return;
    const s = c.state.settings;
    if (!hasNewYearData(s)) return;
    s.newYearEnabled = false;
    s.newYearSong = null;
    s.newYearOffset = 0;
    s.newYearNotice = '';
    try { c.saveSettings(); } catch (e) { /* ignore */ }
  }

  const STR = {
    tr: {
      group: 'Yılbaşı Gecesi',
      title: 'Yılbaşında özel şarkı',
      hint: 'Tam 00:00’da seçtiğin ana senkronize başlar',
      noSong: 'Henüz şarkı seçilmedi',
      noSongHint: 'Yılbaşı gecesi otomatik çalacak şarkıyı seç',
      pick: 'Şarkı seç',
      change: 'Değiştir',
      remove: 'Şarkıyı kaldır',
      offsetLabel: '00:00’da çalacak an',
      offsetHint: 'Şarkının {pos} anı tam 00:00’a denk gelir · Başlangıç: {clock}',
      offsetEmpty: 'Bir dakika:saniye değeri gir (örn. 2:00)',
      toMidnight: 'Yeni yıla kalan',
      toStart: 'Çalmaya başlamasına',
      baseMeta: 'Başlangıç: {clock} · Şarkının {pos} anı tam 00:00’a denk gelir.',
      offHint: 'Açtığında seçtiğin şarkı yılbaşı gecesi otomatik başlar.',
      needSong: 'Bir şarkı seç, gerisini Looply halleder.',
      nowPlaying: 'Şimdi çalıyor · 00:00’a {s} sn',
      startedToast: 'Yılbaşı şarkısı başladı 🎉',
      errorToast: 'Yılbaşı şarkısı başlatılamadı',
      saved: 'Yılbaşı şarkısı seçildi 🎉',
      removedToast: 'Yılbaşı şarkısı kaldırıldı',
      pickerTitle: 'Yılbaşı şarkısı seç',
      searchPlaceholder: 'Şarkı ara…',
      searchHint: 'Başlamak için bir şarkı ara',
      noResults: 'Şarkı bulunamadı',
      searchError: 'Arama yapılamadı',
      pickDropTitle: 'Anı seç',
      dropHint: 'Sağa sola kaydır · durunca o kısmı dinle',
      dropListening: 'Dinleniyor…',
      dropSave: 'Bu anı seç',
      dropBack: 'Şarkı listesine dön',
      dropMeta: '00:00’da şarkının {pos} anı çalacak · Başlangıç: {clock}',
      dropLoading: 'Şarkı hazırlanıyor…',
      dropError: 'Şarkı önizlemesi açılamadı',
      close: 'Kapat',
      noticeTitle: 'Yılbaşı sürprizi 🎉',
      noticeText: 'Artık yılbaşı gecesi için özel şarkını seçebilirsin. Seçtiğin şarkının istediğin saniyesi tam 00:00’a denk gelir; Looply çalmaya otomatik başlar ve geri sayımı gösterir.',
      noticeSettings: 'Ayarlarda seç',
      noticeLater: 'Daha sonra',
      noticeHint: 'Ayarlar → Yılbaşı Gecesi'
    },
    en: {
      group: 'New Year’s Eve',
      title: 'New Year special song',
      hint: 'Syncs to the exact second you pick at 00:00',
      noSong: 'No song selected yet',
      noSongHint: 'Pick the song that plays automatically on New Year’s Eve',
      pick: 'Choose song',
      change: 'Change',
      remove: 'Remove song',
      offsetLabel: 'Moment that lands on 00:00',
      offsetHint: 'The song’s {pos} mark lands exactly at 00:00 · Starts at {clock}',
      offsetEmpty: 'Enter minutes:seconds (e.g. 2:00)',
      toMidnight: 'Until New Year',
      toStart: 'Until it starts',
      baseMeta: 'Starts at {clock} · The song’s {pos} mark lands exactly at 00:00.',
      offHint: 'When enabled, your chosen song starts automatically on New Year’s Eve.',
      needSong: 'Choose a song and Looply handles the rest.',
      nowPlaying: 'Playing now · {s}s to 00:00',
      startedToast: 'New Year song started 🎉',
      errorToast: 'Could not start the New Year song',
      saved: 'New Year song selected 🎉',
      removedToast: 'New Year song removed',
      pickerTitle: 'Choose a New Year song',
      searchPlaceholder: 'Search songs…',
      searchHint: 'Search for a song to get started',
      noResults: 'No songs found',
      searchError: 'Search failed',
      pickDropTitle: 'Pick the moment',
      dropHint: 'Slide left and right · stop to preview that part',
      dropListening: 'Listening…',
      dropSave: 'Choose this moment',
      dropBack: 'Back to song list',
      dropMeta: 'The song’s {pos} mark lands at 00:00 · Starts at: {clock}',
      dropLoading: 'Preparing song…',
      dropError: 'Could not preview the song',
      close: 'Close',
      noticeTitle: 'New Year surprise 🎉',
      noticeText: 'You can now pick a special song for New Year’s Eve. Your chosen second of the song lands exactly at 00:00; Looply starts playback automatically and shows a countdown.',
      noticeSettings: 'Choose in settings',
      noticeLater: 'Later',
      noticeHint: 'Settings → New Year’s Eve'
    }
  };

  function tr(key, vars) {
    const c = core();
    const lang = c && c.getLang ? c.getLang() : 'tr';
    let s = (STR[lang] && STR[lang][key]) || STR.tr[key] || key;
    if (vars) for (const k in vars) s = s.replace(new RegExp('\\{' + k + '\\}', 'g'), vars[k]);
    return s;
  }
  function esc(v) {
    return String(v == null ? '' : v).replace(/[&<>"']/g, (ch) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]));
  }
  function icon(name, size) {
    const c = core();
    if (c && c.icon) return c.icon(name, size || 22);
    const IC = window.MD_ICONS || {};
    return '<svg class="ic" viewBox="0 -960 960 960" width="' + (size || 22) + '" height="' + (size || 22) + '" fill="currentColor" aria-hidden="true" focusable="false"><path d="' + (IC[name] || '') + '"></path></svg>';
  }
  function pad2(n) { return n < 10 ? '0' + n : '' + n; }
  function formatOffset(sec) {
    sec = Math.max(0, Math.min(MAX_OFFSET, Math.floor(Number(sec) || 0)));
    return Math.floor(sec / 60) + ':' + pad2(sec % 60);
  }
  function clampOffset(v) {
    const n = Math.floor(Number(v) || 0);
    return Math.max(0, Math.min(MAX_OFFSET, n));
  }
  function parseOffset(raw) {
    const s = String(raw == null ? '' : raw).trim().replace(',', ':');
    if (!s) return null;
    if (/^\d+$/.test(s)) return clampOffset(parseInt(s, 10));
    const m = s.match(/^(\d{1,3}):([0-5]?\d)$/);
    if (!m) return null;
    return clampOffset(parseInt(m[1], 10) * 60 + parseInt(m[2], 10));
  }
  function nextMidnight(now) {
    const d = new Date(now);
    return new Date(d.getFullYear(), d.getMonth(), d.getDate() + 1, 0, 0, 0, 0).getTime();
  }
  function formatClock(ms) {
    const d = new Date(ms);
    return pad2(d.getHours()) + ':' + pad2(d.getMinutes()) + ':' + pad2(d.getSeconds());
  }
  function formatSpan(ms) {
    ms = Math.max(0, Math.floor(ms / 1000));
    const h = Math.floor(ms / 3600), m = Math.floor((ms % 3600) / 60), s = ms % 60;
    return pad2(h) + ':' + pad2(m) + ':' + pad2(s);
  }

  /* ---------- styles (uses the app's Material tokens) ---------- */
  function injectStyles() {
    if (styleInjected) return;
    styleInjected = true;
    const css = `
.ny-card .set-row { flex-wrap: wrap; }
.ny-art { width: 44px; height: 44px; flex: 0 0 44px; border-radius: 12px; overflow: hidden; display: grid; place-items: center; background: var(--md-surface-container-highest, rgba(128,128,128,.18)); color: var(--md-on-surface-variant, inherit); }
.ny-art img { width: 100%; height: 100%; object-fit: cover; display: block; }
.ny-art-empty { opacity: .8; }
.ny-ellipsis { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 100%; }
.ny-song-row .set-row-text { min-width: 0; flex: 1 1 120px; }
.ny-small-btn { height: 36px; padding: 0 16px; font-size: 13px; flex: 0 0 auto; }
.ny-offset-row .set-row-text { min-width: 0; flex: 1 1 180px; }
.ny-time { width: 84px; height: 44px; flex: 0 0 auto; text-align: center; font: inherit; font-weight: 600; font-size: 16px; color: var(--md-on-surface, inherit); background: var(--md-surface-container-highest, rgba(128,128,128,.18)); border: 1.5px solid var(--md-outline, rgba(128,128,128,.45)); border-radius: 14px; outline: none; padding: 0 8px; }
.ny-time:focus-visible { border-color: var(--md-primary, #ffb4ab); box-shadow: 0 0 0 2px color-mix(in srgb, var(--md-primary, #ffb4ab) 35%, transparent); }
.ny-cd-wrap { padding: 16px 18px 18px; display: flex; flex-direction: column; gap: 12px; }
.ny-cd-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.ny-cd-cell { display: flex; flex-direction: column; gap: 4px; padding: 12px 14px; border-radius: 16px; background: var(--md-surface-container-highest, rgba(128,128,128,.14)); }
.ny-cd-cap { font-size: 12px; letter-spacing: .02em; opacity: .78; }
.ny-cd-val { font-size: 26px; font-weight: 700; line-height: 1.15; font-variant-numeric: tabular-nums; letter-spacing: .01em; }
.ny-cd-val.ny-cd-accent { color: var(--md-primary, #ffb4ab); }
.ny-cd-meta { font-size: 12.5px; line-height: 1.45; opacity: .82; }
.ny-cd-meta b { font-weight: 700; }
.ny-cd-status { font-size: 13px; font-weight: 600; color: var(--md-primary, #ffb4ab); }
.ny-cd-status:empty { display: none; }
.ny-cd-note { font-size: 13px; line-height: 1.45; opacity: .82; }
@media (max-width: 520px) {
  .ny-cd-grid { grid-template-columns: 1fr; }
  .ny-cd-val { font-size: 23px; }
  .ny-small-btn { padding: 0 12px; }
}
.ny-overlay { position: fixed; inset: 0; z-index: 10050; display: flex; align-items: center; justify-content: center; padding: 20px; background: rgba(0,0,0,.5); opacity: 0; transition: opacity 180ms ease; }
.ny-overlay.is-open { opacity: 1; }
.ny-card-modal { position: relative; z-index: 1; width: min(440px, 100%); background: var(--md-surface-container-high, #2c2020); color: var(--md-on-surface, #f2dede); border-radius: 28px; padding: 26px 24px 22px; box-shadow: 0 24px 64px rgba(0,0,0,.45); transform: translateY(10px) scale(.97); transition: transform 220ms cubic-bezier(.2,0,0,1); }
.ny-overlay.is-open .ny-card-modal { transform: none; }
.ny-modal-icon { width: 52px; height: 52px; border-radius: 18px; display: grid; place-items: center; background: color-mix(in srgb, var(--md-primary, #ffb4ab) 22%, transparent); color: var(--md-primary, #ffb4ab); margin-bottom: 14px; }
.ny-modal-title { margin: 0 0 8px; font-size: 21px; line-height: 1.25; font-weight: 700; }
.ny-modal-text { margin: 0 0 10px; font-size: 14px; line-height: 1.55; opacity: .88; }
.ny-modal-hint { margin: 0 0 20px; font-size: 12.5px; opacity: .68; }
.ny-modal-actions { display: flex; justify-content: flex-end; flex-wrap: wrap; gap: 8px; }
.ny-picker { position: relative; z-index: 1; width: min(560px, 100%); max-height: min(78vh, 680px); display: flex; flex-direction: column; background: var(--md-surface-container-high, #2c2020); color: var(--md-on-surface, #f2dede); border-radius: 28px; overflow: hidden; box-shadow: 0 24px 64px rgba(0,0,0,.45); transform: translateY(14px) scale(.97); transition: transform 220ms cubic-bezier(.2,0,0,1); }
.ny-overlay.is-open .ny-picker { transform: none; }
.ny-picker-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 18px 18px 10px 22px; }
.ny-picker-head h2 { margin: 0; font-size: 19px; font-weight: 700; }
.ny-picker-search { display: flex; align-items: center; gap: 10px; margin: 4px 18px 10px; padding: 0 14px; height: 48px; border-radius: 24px; background: var(--md-surface-container-highest, rgba(128,128,128,.18)); }
.ny-picker-search input { flex: 1; min-width: 0; border: 0; outline: none; background: transparent; color: inherit; font: inherit; font-size: 15px; }
.ny-picker [hidden] { display: none !important; }
.ny-picker-list { flex: 1 1 auto; overflow-y: auto; overscroll-behavior: contain; padding: 4px 10px 14px; min-height: 0; display: flex; flex-direction: column; gap: 2px; }
.ny-search-pane { display: flex; flex-direction: column; min-height: 0; flex: 1; }
.ny-pick-row { display: flex; align-items: center; gap: 12px; width: 100%; border: 0; background: transparent; color: inherit; text-align: left; padding: 9px 10px; border-radius: 16px; cursor: pointer; font: inherit; }
.ny-pick-row:hover { background: color-mix(in srgb, var(--md-on-surface, #fff) 8%, transparent); }
.ny-pick-row:focus-visible { outline: 2px solid var(--md-primary, #ffb4ab); outline-offset: -2px; }
.ny-pick-text { display: flex; flex-direction: column; min-width: 0; flex: 1; gap: 2px; }
.ny-pick-title { font-size: 14.5px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ny-pick-sub { font-size: 12.5px; opacity: .72; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ny-pick-dur { font-size: 12px; opacity: .65; flex: 0 0 auto; }
.ny-picker-empty { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; padding: 36px 16px; font-size: 13.5px; opacity: .75; text-align: center; }
.ny-picker-empty .ic { animation: nySpin 1s linear infinite; }
@keyframes nySpin { to { transform: rotate(360deg); } }
.ny-drop-pane { display: flex; flex-direction: column; min-height: 0; flex: 1; }
.ny-drop-head { display: flex; align-items: center; gap: 8px; padding: 14px 14px 6px 12px; }
.ny-drop-head h2 { margin: 0; font-size: 18px; font-weight: 700; flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ny-drop-song { display: flex; align-items: center; gap: 12px; padding: 8px 22px 16px; min-width: 0; }
.ny-drop-song .ny-art { width: 52px; height: 52px; flex-basis: 52px; border-radius: 14px; }
.ny-drop-song-text { min-width: 0; flex: 1; display: flex; flex-direction: column; gap: 2px; }
.ny-drop-song-title { font-size: 15px; font-weight: 700; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ny-drop-song-sub { font-size: 12.5px; opacity: .72; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ny-drop-stage { padding: 6px 20px 4px; touch-action: none; user-select: none; -webkit-user-select: none; cursor: ew-resize; outline: none; }
.ny-drop-stage:focus-visible .ny-drop-wave { box-shadow: 0 0 0 2px var(--md-primary, #ffb4ab); }
.ny-drop-big { display: flex; align-items: baseline; justify-content: center; gap: 8px; margin: 2px 0 14px; }
.ny-drop-big-time { font-size: 44px; font-weight: 800; line-height: 1; letter-spacing: -.01em; font-variant-numeric: tabular-nums; color: var(--md-primary, #ffb4ab); }
.ny-drop-big-cap { font-size: 12px; opacity: .65; }
.ny-drop-wave { position: relative; height: 112px; border-radius: 20px; background: var(--md-surface-container-highest, rgba(128,128,128,.16)); overflow: hidden; padding: 0 14px; display: flex; align-items: center; transition: box-shadow 150ms ease; }
.ny-drop-bars { position: absolute; left: 14px; right: 14px; top: 14px; bottom: 14px; display: flex; align-items: center; justify-content: space-between; gap: 3px; pointer-events: none; }
.ny-drop-bars i { display: block; flex: 1 1 0; min-width: 2px; border-radius: 999px; background: color-mix(in srgb, var(--md-on-surface, #fff) 26%, transparent); }
.ny-drop-bars.ny-drop-active i { background: var(--md-primary, #ffb4ab); }
.ny-drop-bars.ny-drop-active { clip-path: inset(0 100% 0 0); }
.ny-drop-thumb { position: absolute; top: 0; bottom: 0; left: 0; width: 3px; margin-left: -1px; background: var(--md-primary, #ffb4ab); border-radius: 999px; box-shadow: 0 0 0 1px color-mix(in srgb, var(--md-primary, #ffb4ab) 45%, transparent); pointer-events: none; }
.ny-drop-thumb::after { content: ''; position: absolute; left: 50%; top: 50%; width: 26px; height: 26px; border-radius: 50%; transform: translate(-50%, -50%); background: var(--md-primary, #ffb4ab); border: 4px solid var(--md-surface-container-high, #2c2020); box-shadow: 0 2px 8px rgba(0,0,0,.35); }
.ny-drop-times { display: flex; justify-content: space-between; padding: 10px 2px 0; font-size: 12px; opacity: .66; font-variant-numeric: tabular-nums; }
.ny-drop-hint { text-align: center; font-size: 13px; line-height: 1.45; padding: 14px 22px 0; opacity: .85; }
.ny-drop-hint b { color: var(--md-primary, #ffb4ab); font-weight: 700; }
.ny-drop-status { text-align: center; font-size: 12px; min-height: 18px; padding-top: 4px; opacity: .72; }
.ny-drop-actions { display: flex; justify-content: flex-end; align-items: center; gap: 8px; padding: 12px 18px 18px; flex-wrap: wrap; }
.ny-drop-actions .ny-drop-preview-note { flex: 1; min-width: 140px; font-size: 12px; opacity: .65; }
@media (max-width: 520px) {
  .ny-drop-big-time { font-size: 38px; }
  .ny-drop-wave { height: 96px; }
  .ny-drop-stage { padding-left: 14px; padding-right: 14px; }
}
@media (prefers-reduced-motion: reduce) {
  .ny-overlay, .ny-card-modal, .ny-picker { transition: none; }
  .ny-picker-empty .ic { animation: none; }
}
`;
    const style = document.createElement('style');
    style.id = 'nyStyles';
    style.textContent = css;
    document.head.appendChild(style);
  }

  /* ---------- settings group ---------- */
  function groupHTML() {
    const c = core();
    const s = c.state.settings;
    const song = s.newYearSong && s.newYearSong.id ? s.newYearSong : null;
    const offset = clampOffset(s.newYearOffset);
    const now = Date.now();
    const target = nextMidnight(now);
    const start = target - offset * 1000;
    const offsetHint = song
      ? tr('offsetHint', { pos: formatOffset(offset), clock: formatClock(start) })
      : tr('offsetEmpty');
    const art = song && song.thumb
      ? '<span class="ny-art"><img src="' + esc(song.thumb) + '" alt="" referrerpolicy="no-referrer" onerror="this.remove()"></span>'
      : '<span class="ny-art ny-art-empty">' + icon('music_note', 22) + '</span>';
    const songRow = song
      ? art + '<div class="set-row-text"><div class="set-label ny-ellipsis">' + esc(song.title || '') + '</div><div class="set-hint ny-ellipsis">' + esc(song.artist || song.subtitle || '') + '</div></div>' +
        '<button class="btn-tonal ny-small-btn" type="button" data-ny="pick">' + esc(tr('change')) + '</button>' +
        '<button class="icon-btn" type="button" data-ny="remove" aria-label="' + esc(tr('remove')) + '" title="' + esc(tr('remove')) + '">' + icon('delete', 20) + '</button>'
      : '<span class="ny-art ny-art-empty">' + icon('music_note', 22) + '</span>' +
        '<div class="set-row-text"><div class="set-label">' + esc(tr('noSong')) + '</div><div class="set-hint">' + esc(tr('noSongHint')) + '</div></div>' +
        '<button class="btn-filled ny-small-btn" type="button" data-ny="pick">' + esc(tr('pick')) + '</button>';

    return '<section class="ny-group" id="nyGroup">' +
      '<h3 class="set-group-title">' + esc(tr('group')) + '</h3>' +
      '<div class="set-card ny-card">' +
        '<div class="set-row">' +
          '<span class="set-row-icon">' + icon('auto_awesome', 22) + '</span>' +
          '<div class="set-row-text"><div class="set-label">' + esc(tr('title')) + '</div><div class="set-hint">' + esc(tr('hint')) + '</div></div>' +
          '<button class="switch" type="button" role="switch" data-ny="toggle" aria-checked="' + (!!s.newYearEnabled) + '" aria-label="' + esc(tr('title')) + '"><span class="switch-thumb"></span></button>' +
        '</div>' +
        '<div class="set-row ny-song-row">' + songRow + '</div>' +
        '<div class="set-row ny-offset-row">' +
          '<span class="set-row-icon">' + icon('music_note', 22) + '</span>' +
          '<div class="set-row-text"><div class="set-label">' + esc(tr('offsetLabel')) + '</div><div class="set-hint" id="nyOffsetHint">' + esc(offsetHint) + '</div></div>' +
          '<input class="ny-time" id="nyOffset" type="text" inputmode="numeric" autocomplete="off" spellcheck="false" value="' + esc(formatOffset(offset)) + '" aria-label="' + esc(tr('offsetLabel')) + '">' +
        '</div>' +
        '<div class="ny-cd-wrap" id="nyCountdown" aria-live="off"></div>' +
      '</div>' +
    '</section>';
  }

  function mountSettingsGroup() {
    if (!isNewYearSeason()) { removeGroup(); return; }
    const view = document.getElementById('view');
    if (!view) return;
    const settings = view.querySelector('.settings');
    if (!settings) return;
    if (settings.querySelector('#nyGroup')) { updateCountdown(); return; }
    const cards = Array.prototype.slice.call(settings.children).filter((el) => el.classList && el.classList.contains('set-card'));
    const anchor = cards[2] || cards[cards.length - 1];
    if (anchor) anchor.insertAdjacentHTML('afterend', groupHTML());
    else settings.insertAdjacentHTML('beforeend', groupHTML());
    updateCountdown();
  }

  function refreshGroup() {
    if (!isNewYearSeason()) { removeGroup(); return; }
    const group = document.getElementById('nyGroup');
    if (!group || !group.parentNode) return;
    const temp = document.createElement('div');
    temp.innerHTML = groupHTML();
    const next = temp.firstElementChild;
    if (next) {
      try { group.parentNode.replaceChild(next, group); }
      catch (e) { return; }
    }
    updateCountdown();
  }

  function updateCountdown() {
    const box = document.getElementById('nyCountdown');
    if (!box) return;
    const c = core();
    if (!c) return;
    const s = c.state.settings;
    if (!s.newYearEnabled) {
      box.innerHTML = '<div class="ny-cd-note">' + esc(tr('offHint')) + '</div>';
      return;
    }
    const song = s.newYearSong && s.newYearSong.id ? s.newYearSong : null;
    if (!song) {
      box.innerHTML = '<div class="ny-cd-note">' + esc(tr('needSong')) + '</div>';
      return;
    }
    if (!box.querySelector('#nyCdMid')) {
      box.innerHTML = '<div class="ny-cd-grid">' +
        '<div class="ny-cd-cell"><span class="ny-cd-cap">' + esc(tr('toMidnight')) + '</span><span class="ny-cd-val" id="nyCdMid">00:00:00</span></div>' +
        '<div class="ny-cd-cell"><span class="ny-cd-cap">' + esc(tr('toStart')) + '</span><span class="ny-cd-val ny-cd-accent" id="nyCdStart">00:00:00</span></div>' +
        '</div>' +
        '<div class="ny-cd-status" id="nyCdStatus"></div>' +
        '<div class="ny-cd-meta" id="nyCdMeta"></div>';
    }
    const now = Date.now();
    const target = nextMidnight(now);
    const offset = clampOffset(s.newYearOffset);
    const start = target - offset * 1000;
    const midEl = box.querySelector('#nyCdMid');
    const startEl = box.querySelector('#nyCdStart');
    const statusEl = box.querySelector('#nyCdStatus');
    const metaEl = box.querySelector('#nyCdMeta');
    if (midEl) midEl.textContent = formatSpan(target - now);
    if (startEl) startEl.textContent = formatSpan(start - now);
    if (statusEl) {
      if (now >= start && now < target) {
        statusEl.textContent = tr('nowPlaying', { s: Math.max(0, Math.ceil((target - now) / 1000)) });
      } else {
        statusEl.textContent = '';
      }
    }
    if (metaEl) {
      metaEl.innerHTML = esc(tr('baseMeta', { clock: formatClock(start), pos: formatOffset(offset) }));
    }
  }

  function saveAndRefresh() {
    const c = core();
    if (!c) return;
    if (!isNewYearSeason()) { purgeExpired(); return; }
    try { c.saveSettings(); } catch (e) { /* ignore */ }
    refreshGroup();
  }

  /* ---------- song picker + drop moment scrubber ---------- */
  let previewAudio = null;
  let previewItemId = '';
  let previewLoaded = false;
  let previewReadySeq = 0;
  let drop = null;

  function parseTrackDuration(v) {
    const parts = String(v || '').split(':').map(Number);
    if (!parts.length || parts.some((n) => isNaN(n))) return 0;
    return parts.reduce((a, n) => a * 60 + n, 0);
  }
  function getPreviewAudio() {
    if (!previewAudio) {
      try {
        /* A real HTMLAudioElement (not window.Audio) so the preview never
           reuses the app's main player: on mobile window.Audio is the singleton
           ExoPlayer bridge, while the WebView's own element is independent. */
        previewAudio = document.createElement('audio');
        previewAudio.preload = 'auto';
        previewAudio.volume = 0.85;
      } catch (e) { previewAudio = null; }
    }
    return previewAudio;
  }
  function waitPreviewReady(a) {
    return new Promise((resolve) => {
      if (typeof a.readyState !== 'number' || a.readyState >= 1) { resolve(); return; }
      let done = false;
      const finish = () => {
        if (done) return;
        done = true;
        clearTimeout(timer);
        try { a.removeEventListener('loadedmetadata', finish); a.removeEventListener('canplay', finish); } catch (e) { /* ignore */ }
        resolve();
      };
      const timer = setTimeout(finish, 4500);
      a.addEventListener('loadedmetadata', finish);
      a.addEventListener('canplay', finish);
    });
  }
  async function preparePreview(item) {
    const c = core();
    const a = getPreviewAudio();
    if (!c || !a || !item || !item.id) return null;
    if (previewLoaded && previewItemId === item.id) return a;
    previewItemId = item.id;
    previewLoaded = false;
    const my = ++previewReadySeq;
    try {
      const url = await c.api().Resolve(item.id);
      if (my !== previewReadySeq) return null;
      if (!url) throw new Error('no url');
      try { a.pause(); } catch (e) { /* ignore */ }
      a.src = url;
      await waitPreviewReady(a);
      if (my !== previewReadySeq) return null;
      previewLoaded = true;
      return a;
    } catch (e) {
      if (my === previewReadySeq) { previewLoaded = false; previewItemId = ''; }
      return null;
    }
  }
  function stopPreview() {
    if (drop) {
      if (drop.timer) { clearTimeout(drop.timer); drop.timer = 0; }
      drop.seq++;
    }
    if (previewAudio) { try { previewAudio.pause(); } catch (e) { /* ignore */ } }
    const status = document.getElementById('nyDropStatus');
    if (status) status.textContent = '';
  }
  function previewAt(sec) {
    const d = drop;
    if (!d || !d.item) return;
    const c = core();
    const a = getPreviewAudio();
    if (!c || !a) return;
    stopPreview();
    const my = ++d.seq;
    const status = document.getElementById('nyDropStatus');
    try { c.audio.pause(); } catch (e) { /* pause main track so preview is clear */ }
    if (status) status.textContent = tr('dropLoading');
    const ready = (previewLoaded && previewItemId === d.item.id) ? Promise.resolve(a) : preparePreview(d.item);
    Promise.resolve(ready).then((audio) => {
      if (!audio || !drop || drop !== d || my !== d.seq) return;
      const start = Math.max(0, Math.min(Math.max(0, d.duration - 0.1), Number(sec) || 0));
      try { audio.currentTime = start; } catch (e) { /* ignore */ }
      let played;
      try { played = audio.play(); } catch (e) { played = null; }
      const doneOk = () => {
        if (my !== d.seq || !drop || drop !== d) return;
        if (status) status.textContent = tr('dropListening');
        d.timer = setTimeout(() => { if (drop === d && my === d.seq) stopPreview(); }, 5200);
      };
      if (played && typeof played.then === 'function') {
        played.then(doneOk).catch(() => {
          if (my === d.seq && status) status.textContent = tr('dropError');
        });
      } else doneOk();
    });
  }
  function barsHTML() {
    let html = '';
    for (let i = 0; i < 56; i++) {
      const v = 30 + Math.abs(Math.sin(i * 0.9) * 40) + Math.abs(Math.cos(i * 0.31) * 24);
      const h = Math.max(14, Math.min(94, Math.round(v)));
      html += '<i style="height:' + h + '%"></i>';
    }
    return html;
  }
  function updateDropUI() {
    const d = drop;
    if (!d) return;
    const dur = Math.max(1, d.duration || 1);
    const pct = Math.max(0, Math.min(1, d.sec / dur));
    const active = document.getElementById('nyDropBarsActive');
    if (active) active.style.clipPath = 'inset(0 ' + ((100 - pct * 100).toFixed(2)) + '% 0 0)';
    const thumb = document.getElementById('nyDropThumb');
    if (thumb) thumb.style.left = 'calc(14px + (100% - 28px) * ' + pct.toFixed(5) + ')';
    const cur = document.getElementById('nyDropCur');
    if (cur) cur.textContent = formatOffset(d.sec);
    const big = document.getElementById('nyDropBig');
    if (big) big.textContent = formatOffset(d.sec);
    const stage = document.getElementById('nyDropStage');
    if (stage) stage.setAttribute('aria-valuenow', String(Math.round(d.sec)));
    const hint = document.getElementById('nyDropHint');
    if (hint) {
      const target = nextMidnight(Date.now());
      const start = target - Math.round(d.sec) * 1000;
      hint.innerHTML = esc(tr('dropMeta', { pos: formatOffset(Math.round(d.sec)), clock: formatClock(start) }));
    }
  }
  function openDrop(item) {
    if (!item || !item.id || !isNewYearSeason()) return;
    const el = document.getElementById('nyPicker');
    if (!el) return;
    stopPreview();
    const c = core();
    const parsed = parseTrackDuration(item.duration);
    const duration = parsed > 0 ? parsed : 180;
    const saved = c && c.state.settings.newYearSong && c.state.settings.newYearSong.id === item.id
      ? clampOffset(c.state.settings.newYearOffset) : 0;
    drop = {
      item, duration,
      sec: Math.max(0, Math.min(duration - 0.1, saved)),
      dragging: false, seq: 0, timer: 0
    };
    const searchPane = el.querySelector('#nySearchPane');
    const dropPane = el.querySelector('#nyDropPane');
    if (!dropPane || !searchPane) return;
    const art = item.thumb
      ? '<span class="ny-art"><img src="' + esc(item.thumb) + '" alt="" referrerpolicy="no-referrer" onerror="this.remove()"></span>'
      : '<span class="ny-art ny-art-empty">' + icon('music_note', 22) + '</span>';
    dropPane.innerHTML =
      '<header class="ny-drop-head">' +
        '<button class="icon-btn" type="button" data-ny="drop-back" aria-label="' + esc(tr('dropBack')) + '" title="' + esc(tr('dropBack')) + '">' + icon('arrow_back', 22) + '</button>' +
        '<h2>' + esc(tr('pickDropTitle')) + '</h2>' +
        '<button class="icon-btn" type="button" data-ny="picker-close" aria-label="' + esc(tr('close')) + '">' + icon('close', 22) + '</button>' +
      '</header>' +
      '<div class="ny-drop-song">' + art +
        '<div class="ny-drop-song-text"><span class="ny-drop-song-title">' + esc(item.title || '') + '</span>' +
        '<span class="ny-drop-song-sub">' + esc(item.artist || item.subtitle || '') + '</span></div>' +
      '</div>' +
      '<div class="ny-drop-big"><span class="ny-drop-big-time" id="nyDropBig">' + esc(formatOffset(drop.sec)) + '</span>' +
        '<span class="ny-drop-big-cap">/ ' + esc(formatOffset(duration)) + '</span></div>' +
      '<div class="ny-drop-stage" id="nyDropStage" role="slider" tabindex="0" aria-label="' + esc(tr('pickDropTitle')) + '" aria-valuemin="0" aria-valuemax="' + Math.round(duration) + '" aria-valuenow="' + Math.round(drop.sec) + '">' +
        '<div class="ny-drop-wave" id="nyDropWave">' +
          '<div class="ny-drop-bars" id="nyDropBarsBase">' + barsHTML() + '</div>' +
          '<div class="ny-drop-bars ny-drop-active" id="nyDropBarsActive">' + barsHTML() + '</div>' +
          '<div class="ny-drop-thumb" id="nyDropThumb"></div>' +
        '</div>' +
        '<div class="ny-drop-times"><span id="nyDropCur">' + esc(formatOffset(drop.sec)) + '</span><span>' + esc(formatOffset(duration)) + '</span></div>' +
      '</div>' +
      '<div class="ny-drop-hint" id="nyDropHint"></div>' +
      '<div class="ny-drop-status" id="nyDropStatus"></div>' +
      '<div class="ny-drop-actions">' +
        '<span class="ny-drop-preview-note">' + esc(tr('dropHint')) + '</span>' +
        '<button class="btn-text" type="button" data-ny="drop-back">' + esc(tr('dropBack')) + '</button>' +
        '<button class="btn-filled" type="button" data-ny="drop-save">' + esc(tr('dropSave')) + '</button>' +
      '</div>';
    searchPane.hidden = true;
    dropPane.hidden = false;
    updateDropUI();
    const stage = dropPane.querySelector('#nyDropStage');
    const wave = dropPane.querySelector('#nyDropWave');
    const d = drop;
    const xToSec = (clientX) => {
      const r = wave.getBoundingClientRect();
      const inner = Math.max(1, r.width - 28);
      const ratio = Math.max(0, Math.min(1, (clientX - r.left - 14) / inner));
      return Math.round(ratio * d.duration * 10) / 10;
    };
    const schedulePreview = (delay) => {
      if (d.timer) { clearTimeout(d.timer); d.timer = 0; }
      d.timer = setTimeout(() => { if (drop === d) previewAt(d.sec); }, delay);
    };
    stage.addEventListener('pointerdown', (e) => {
      if (e.button !== undefined && e.button !== 0) return;
      e.preventDefault();
      d.dragging = true;
      try { stage.setPointerCapture(e.pointerId); } catch (err) { /* ignore */ }
      d.sec = xToSec(e.clientX);
      updateDropUI();
      stopPreview();
      schedulePreview(550);
      try { stage.focus({ preventScroll: true }); } catch (err) { /* ignore */ }
    });
    stage.addEventListener('pointermove', (e) => {
      if (!d.dragging) return;
      e.preventDefault();
      const next = xToSec(e.clientX);
      if (Math.abs(next - d.sec) < 0.05) return;
      d.sec = next;
      updateDropUI();
      stopPreview();
      schedulePreview(550);
    });
    const endDrag = (e) => {
      if (!d.dragging) return;
      d.dragging = false;
      if (e && e.type !== 'pointercancel' && e.clientX !== undefined) {
        d.sec = xToSec(e.clientX);
        updateDropUI();
      }
      stopPreview();
      schedulePreview(120);
    };
    stage.addEventListener('pointerup', endDrag);
    stage.addEventListener('pointercancel', endDrag);
    stage.addEventListener('keydown', (e) => {
      if (drop !== d) return;
      let next = null;
      if (e.key === 'ArrowRight' || e.key === 'ArrowUp') next = Math.min(d.duration - 0.1, d.sec + 1);
      else if (e.key === 'ArrowLeft' || e.key === 'ArrowDown') next = Math.max(0, d.sec - 1);
      else if (e.key === 'Home') next = 0;
      else if (e.key === 'End') next = Math.max(0, d.duration - 0.1);
      else if (e.key === 'PageUp') next = Math.min(d.duration - 0.1, d.sec + 10);
      else if (e.key === 'PageDown') next = Math.max(0, d.sec - 10);
      if (next === null) return;
      e.preventDefault();
      e.stopPropagation();
      d.sec = Math.round(next * 10) / 10;
      updateDropUI();
      stopPreview();
      schedulePreview(280);
    });
    preparePreview(item);
    setTimeout(() => { try { stage.focus({ preventScroll: true }); } catch (err) { /* ignore */ } }, 80);
  }
  function backToSearch() {
    stopPreview();
    drop = null;
    const el = document.getElementById('nyPicker');
    if (!el) return;
    const searchPane = el.querySelector('#nySearchPane');
    const dropPane = el.querySelector('#nyDropPane');
    if (searchPane) searchPane.hidden = false;
    if (dropPane) { dropPane.hidden = true; dropPane.innerHTML = ''; }
    const input = el.querySelector('#nyPickerInput');
    if (input) setTimeout(() => { try { input.focus(); } catch (e) { /* ignore */ } }, 40);
  }
  function openPicker() {
    if (pickerOpen) return;
    if (!isNewYearSeason()) { purgeExpired(); return; }
    const c = core();
    if (!c || !c.api()) return;
    pickerOpen = true;
    pickerItems = [];
    const el = document.createElement('div');
    el.className = 'ny-overlay';
    el.id = 'nyPicker';
    el.innerHTML =
      '<div class="ny-picker-scrim" data-ny="picker-close" style="position:absolute;inset:0"></div>' +
      '<section class="ny-picker" role="dialog" aria-modal="true" aria-label="' + esc(tr('pickerTitle')) + '">' +
        '<div class="ny-search-pane" id="nySearchPane" style="display:flex;flex-direction:column;min-height:0;flex:1">' +
          '<header class="ny-picker-head"><h2>' + esc(tr('pickerTitle')) + '</h2>' +
            '<button class="icon-btn" type="button" data-ny="picker-close" aria-label="' + esc(tr('close')) + '">' + icon('close', 22) + '</button></header>' +
          '<div class="ny-picker-search">' + icon('search', 20) +
            '<input id="nyPickerInput" type="text" autocomplete="off" spellcheck="false" placeholder="' + esc(tr('searchPlaceholder')) + '" aria-label="' + esc(tr('searchPlaceholder')) + '"></div>' +
          '<div class="ny-picker-list" id="nyPickerList"><div class="ny-picker-empty">' + esc(tr('searchHint')) + '</div></div>' +
        '</div>' +
        '<div class="ny-drop-pane" id="nyDropPane" hidden></div>' +
      '</section>';
    document.body.appendChild(el);
    requestAnimationFrame(() => el.classList.add('is-open'));

    const input = el.querySelector('#nyPickerInput');
    const list = el.querySelector('#nyPickerList');
    let timer = 0, seq = 0;
    async function run() {
      const q = input.value.trim();
      if (!q) {
        seq++;
        list.innerHTML = '<div class="ny-picker-empty">' + esc(tr('searchHint')) + '</div>';
        return;
      }
      const my = ++seq;
      list.innerHTML = '<div class="ny-picker-empty">' + icon('progress_activity', 22) + '</div>';
      try {
        const items = (await c.api().Search(q, 'songs')) || [];
        if (my !== seq || !document.body.contains(el)) return;
        const songs = items.filter((it) => it && it.kind === 'song' && it.id).slice(0, 30);
        pickerItems = songs;
        if (!songs.length) {
          list.innerHTML = '<div class="ny-picker-empty">' + esc(tr('noResults')) + '</div>';
          return;
        }
        list.innerHTML = songs.map((it, i) =>
          '<button class="ny-pick-row" type="button" data-ny="pick-song" data-ny-idx="' + i + '">' +
            (it.thumb ? '<span class="ny-art"><img src="' + esc(it.thumb) + '" alt="" referrerpolicy="no-referrer" onerror="this.remove()"></span>' : '<span class="ny-art ny-art-empty">' + icon('music_note', 18) + '</span>') +
            '<span class="ny-pick-text"><span class="ny-pick-title">' + esc(it.title || '') + '</span><span class="ny-pick-sub">' + esc(it.artist || it.subtitle || '') + '</span></span>' +
            '<span class="ny-pick-dur">' + esc(it.duration || '') + '</span>' +
          '</button>'
        ).join('');
      } catch (e) {
        if (my === seq) list.innerHTML = '<div class="ny-picker-empty">' + esc(tr('searchError')) + '</div>';
      }
    }
    input.addEventListener('input', () => {
      clearTimeout(timer);
      timer = setTimeout(run, 260);
    });
    input.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') { e.preventDefault(); clearTimeout(timer); run(); }
    });
    setTimeout(() => { try { input.focus(); } catch (e) { /* ignore */ } }, 80);
  }

  function closePicker() {
    stopPreview();
    drop = null;
    const el = document.getElementById('nyPicker');
    if (!el) { pickerOpen = false; return; }
    pickerOpen = false;
    el.classList.remove('is-open');
    setTimeout(() => { try { el.remove(); } catch (e) { /* ignore */ } }, 200);
  }

  /* ---------- one-time update notice ---------- */
  function maybeShowNotice() {
    const c = core();
    if (!c) return;
    if (!isNewYearSeason()) return;
    const s = c.state.settings;
    if (!s.onboarded || !s.termsAccepted) return;
    if (s.newYearNotice === NOTICE_KEY) return;
    if (document.getElementById('nyNotice')) return;
    const shell = document.getElementById('shell');
    if (!shell || shell.hidden) return;
    const blockIds = ['boot', 'welcome', 'terms', 'onboarding'];
    for (const id of blockIds) {
      const el = document.getElementById(id);
      if (el && !el.hidden) return;
    }
    if (document.getElementById('nyPicker')) return;

    s.newYearNotice = NOTICE_KEY;
    try { c.saveSettings(); } catch (e) { /* ignore */ }

    const el = document.createElement('div');
    el.className = 'ny-overlay';
    el.id = 'nyNotice';
    el.innerHTML =
      '<section class="ny-card-modal" role="alertdialog" aria-modal="true" aria-labelledby="nyNoticeTitle" aria-describedby="nyNoticeText">' +
        '<span class="ny-modal-icon">' + icon('auto_awesome', 26) + '</span>' +
        '<h2 class="ny-modal-title" id="nyNoticeTitle">' + esc(tr('noticeTitle')) + '</h2>' +
        '<p class="ny-modal-text" id="nyNoticeText">' + esc(tr('noticeText')) + '</p>' +
        '<p class="ny-modal-hint">' + esc(tr('noticeHint')) + '</p>' +
        '<div class="ny-modal-actions">' +
          '<button class="btn-text" type="button" data-ny="notice-close">' + esc(tr('noticeLater')) + '</button>' +
          '<button class="btn-filled" type="button" data-ny="notice-settings">' + esc(tr('noticeSettings')) + '</button>' +
        '</div>' +
      '</section>';
    document.body.appendChild(el);
    requestAnimationFrame(() => el.classList.add('is-open'));
    const btn = el.querySelector('[data-ny="notice-settings"]');
    if (btn) setTimeout(() => { try { btn.focus(); } catch (e) { /* ignore */ } }, 120);
  }

  function closeNotice(goSettings) {
    const el = document.getElementById('nyNotice');
    if (el) {
      el.classList.remove('is-open');
      setTimeout(() => { try { el.remove(); } catch (e) { /* ignore */ } }, 200);
    }
    if (goSettings) {
      const c = core();
      if (c && c.goRoot) {
        try { c.goRoot('settings'); } catch (e) { /* ignore */ }
      } else {
        const nav = document.querySelector('[data-nav="settings"]');
        if (nav) nav.click();
      }
      setTimeout(refreshGroup, 60);
    }
  }

  /* ---------- scheduler ---------- */
  function tick() {
    const now = Date.now();
    if (!isNewYearSeason(now)) { purgeExpired(); return; }
    updateCountdown();
    const c = core();
    if (!c) return;
    const s = c.state.settings;
    if (!s.newYearEnabled || !s.newYearSong || !s.newYearSong.id) return;
    const target = nextMidnight(now);
    if (armedFor === target) return;
    const offset = clampOffset(s.newYearOffset);
    const start = target - offset * 1000;
    if (now >= start - PRELOAD_LEAD && now <= target + 1000) {
      armedFor = target;
      const song = s.newYearSong;
      Promise.resolve(c.playSpecial(song, start, offset)).then((ok) => {
        if (ok) { try { c.toast(tr('startedToast')); } catch (e) { /* ignore */ } }
        else { try { c.toast(tr('errorToast')); } catch (e) { /* ignore */ } }
      }).catch(() => { try { c.toast(tr('errorToast')); } catch (e) { /* ignore */ } });
    }
  }

  /* ---------- events ---------- */
  function onClick(e) {
    const target = e.target instanceof Element ? e.target : null;
    if (!target) return;
    const btn = target.closest('[data-ny]');
    if (!btn) return;
    const action = btn.dataset.ny;
    const c = core();
    if (!c) return;
    if (!isNewYearSeason()) { purgeExpired(); return; }
    if (action === 'toggle') {
      e.preventDefault();
      c.state.settings.newYearEnabled = !c.state.settings.newYearEnabled;
      saveAndRefresh();
      if (c.state.settings.newYearEnabled && !(c.state.settings.newYearSong && c.state.settings.newYearSong.id)) openPicker();
      return;
    }
    if (action === 'pick') {
      e.preventDefault();
      openPicker();
      return;
    }
    if (action === 'remove') {
      e.preventDefault();
      c.state.settings.newYearSong = null;
      c.state.settings.newYearEnabled = false;
      saveAndRefresh();
      try { c.toast(tr('removedToast')); } catch (err) { /* ignore */ }
      return;
    }
    if (action === 'picker-close') {
      e.preventDefault();
      closePicker();
      return;
    }
    if (action === 'pick-song') {
      e.preventDefault();
      const idx = Number(btn.dataset.nyIdx);
      const it = pickerItems[idx];
      if (!it) return;
      openDrop(it);
      return;
    }
    if (action === 'drop-back') {
      e.preventDefault();
      backToSearch();
      return;
    }
    if (action === 'drop-save') {
      e.preventDefault();
      if (!drop || !drop.item) return;
      const it = drop.item;
      c.state.settings.newYearSong = {
        kind: 'song',
        id: it.id,
        title: it.title || '',
        artist: it.artist || '',
        subtitle: it.subtitle || '',
        duration: it.duration || '',
        thumb: it.thumb || ''
      };
      c.state.settings.newYearEnabled = true;
      c.state.settings.newYearOffset = clampOffset(Math.round(drop.sec));
      closePicker();
      saveAndRefresh();
      try { c.toast(tr('saved')); } catch (err) { /* ignore */ }
      return;
    }
    if (action === 'notice-close') {
      e.preventDefault();
      closeNotice(false);
      return;
    }
    if (action === 'notice-settings') {
      e.preventDefault();
      closeNotice(true);
      return;
    }
  }

  function onChange(e) {
    const target = e.target;
    if (!target || target.id !== 'nyOffset') return;
    const c = core();
    if (!c) return;
    const parsed = parseOffset(target.value);
    if (parsed === null) {
      target.value = formatOffset(c.state.settings.newYearOffset);
      return;
    }
    c.state.settings.newYearOffset = parsed;
    target.value = formatOffset(parsed);
    saveAndRefresh();
  }

  function onKey(e) {
    if (e.key !== 'Escape') return;
    if (document.getElementById('nyNotice')) { e.preventDefault(); closeNotice(false); return; }
    if (document.getElementById('nyPicker')) { e.preventDefault(); closePicker(); return; }
    const off = document.activeElement;
    if (off && off.id === 'nyOffset') { off.blur(); }
  }

  function init() {
    if (started) return;
    const c = core();
    if (!c) return;
    started = true;
    injectStyles();
    document.addEventListener('click', onClick);
    document.addEventListener('change', onChange);
    document.addEventListener('keydown', onKey);

    try {
      const mo = new MutationObserver(() => {
        /* Only mount when missing; updateCountdown itself mutates text nodes,
           so calling mount unconditionally here would spin the observer. */
        const settings = document.querySelector('#view .settings');
        if (settings && isNewYearSeason() && !settings.querySelector('#nyGroup')) mountSettingsGroup();
        maybeShowNotice();
      });
      const view = document.getElementById('view');
      if (view) mo.observe(view, { childList: true, subtree: true });
      const shell = document.getElementById('shell');
      if (shell) mo.observe(shell, { attributes: true, attributeFilter: ['hidden'] });
      ['boot', 'welcome', 'terms', 'onboarding'].forEach((id) => {
        const el = document.getElementById(id);
        if (el) mo.observe(el, { attributes: true, attributeFilter: ['hidden'] });
      });
    } catch (e) { /* ignore */ }

    if (!isNewYearSeason()) purgeExpired();
    else { mountSettingsGroup(); updateCountdown(); }
    setInterval(tick, 500);
    setInterval(maybeShowNotice, 700);
    maybeShowNotice();
  }

  if (window.__looplyReady) init();
  else window.addEventListener('looply:ready', init, { once: true });
})();
