const fs = require('fs');
const path = require('path').join(__dirname, 'Looply', 'frontend', 'dist', 'js', 'icons.js');
const want = {
  settings: 'settings/default', translate: 'translate/default', arrow_back: 'arrow_back/default',
  close: 'close/default', favorite: 'favorite/default', favorite_filled: 'favorite/fill1',
  check_circle: 'check_circle/fill1', arrow_outward: 'arrow_outward/default', trending_up: 'trending_up/default',
  queue_play_next: 'queue_play_next/default', star: 'star/fill1', bolt: 'bolt/fill1',
  expand_more: 'expand_more/default', playlist_add_check: 'playlist_add_check/default',
  graphic_eq: 'graphic_eq/default', replay: 'replay/default', shuffle: 'shuffle/default', repeat: 'repeat/default', repeat_one: 'repeat_one/default',
  skip_next: 'skip_next/fill1', skip_previous: 'skip_previous/fill1', play_arrow: 'play_arrow/fill1', pause: 'pause/fill1',
  volume_up: 'volume_up/default', volume_down: 'volume_down/default', volume_off: 'volume_off/default',
  library_music: 'library_music/default', home: 'home/default', search: 'search/default', ac_unit: 'ac_unit/default',
  dark_mode: 'dark_mode/default', light_mode: 'light_mode/default', queue_music: 'queue_music/default',
  history: 'history/default', delete: 'delete/default', refresh: 'refresh/default', error: 'error/default',
  info: 'info/default', wifi_off: 'wifi_off/default', cloud_off: 'cloud_off/default', search_off: 'search_off/default',
  bookmark: 'bookmark/fill1', bookmark_border: 'bookmark/default', album: 'album/default', person: 'person/default',
  artist: 'artist/default', music_note: 'music_note/default', headphones: 'headphones/default', add: 'add/default', check: 'check/default',
  chevron_left: 'chevron_left/default', chevron_right: 'chevron_right/default', arrow_forward: 'arrow_forward/default',
  more_vert: 'more_vert/default', open_in_new: 'open_in_new/default', download: 'download/default', tune: 'tune/default',
  progress_activity: 'progress_activity/default', pending: 'pending/default', playlist_play: 'playlist_play/fill1',
  radio: 'radio/default', podcasts: 'podcasts/default', mic: 'mic/default', lyrics: 'lyrics/default', stop: 'stop/fill1',
};
(async () => {
  const out = {};
  const names = Object.keys(want);
  for (const n of names) {
    const [icon, variant] = want[n].split('/');
    const url = `https://fonts.gstatic.com/s/i/short-term/release/materialsymbolsoutlined/${icon}/${variant}/24px.svg`;
    try {
      const r = await fetch(url);
      if (!r.ok) { console.log('MISS', n, r.status); continue; }
      const t = await r.text();
      const m = t.match(/ d="([^"]+)"/);
      if (m) out[n] = m[1]; else console.log('NOPATH', n);
    } catch (e) { console.log('ERR', n, e.message); }
  }
  console.log('fetched', Object.keys(out).length, 'of', names.length);
  const block = '\n/* Filled / extra icons (Material Symbols Outlined, Apache-2.0) */\nObject.assign(window.MD_ICONS, ' + JSON.stringify(out) + ');\n';
  let cur = fs.readFileSync(path, 'utf8');
  cur = cur.replace(/\n\/\* Filled \/ extra icons[\s\S]*$/, '');
  fs.writeFileSync(path, cur.trimEnd() + block);
  console.log('written', fs.statSync(path).size);
})();
