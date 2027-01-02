/* Looply — frontend application. Vanilla JS, no build step. */
(function () {
  'use strict';

  /* ---------- tiny helpers ---------- */
  const ICONS = window.MD_ICONS || {};
  const icon = (name, size = 24) => `<svg class="ic" viewBox="0 -960 960 960" width="${size}" height="${size}" fill="currentColor" aria-hidden="true" focusable="false"><path d="${ICONS[name] || ''}"></path></svg>`;
  const esc = (v) => String(v == null ? '' : v).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const $ = (s, r = document) => r.querySelector(s);
  const $$ = (s, r = document) => Array.from(r.querySelectorAll(s));
  const api = () => (window.go && window.go.main && window.go.main.App) || null;
  const clamp01 = (v) => Math.min(1, Math.max(0, Number(v) || 0));
  const kindIcon = (k) => (k === 'album' ? 'album' : k === 'playlist' || k === 'custom' ? 'playlist_play' : k === 'artist' ? 'person' : 'music_note');

  async function waitForApi() {
    for (let i = 0; i < 60 && !api(); i++) await new Promise((r) => setTimeout(r, 50));
    return api();
  }

  /* ---------- i18n ---------- */
  const DICT = {
    tr: {
      'nav.aria': 'Ana gezinme', 'nav.home': 'Ana sayfa', 'nav.search': 'Ara', 'nav.library': 'Kitaplık', 'nav.settings': 'Ayarlar',
      'ob.title': "Looply'e hoş geldin", 'ob.sub': 'Birkaç küçük tercihle başlayalım. Sonrasında her şeyi ayarlardan değiştirebilirsin.',
      'ob.theme': 'Görünüm', 'theme.dark': 'Koyu', 'theme.light': 'Açık',
      'ob.lang': 'Dil', 'ob.langHint': 'Menüler ve içerik dili',
      'ob.snow': 'Kar efekti', 'ob.snowHint': 'Arka planda hafif kar taneleri',
      'ob.start': 'Başla', 'ob.note': 'Bu tercihler yalnızca bu cihazda saklanır.',
      'home.night': 'İyi geceler', 'home.morning': 'Günaydın', 'home.afternoon': 'İyi günler', 'home.evening': 'İyi akşamlar',
      'home.title': 'Ne dinlemek istersin?', 'home.searchPlaceholder': 'Şarkı, albüm ya da sanatçı ara',
      'home.empty': 'Ana sayfa şu an boş görünüyor', 'home.emptyHint': 'Aramaya başlayarak müzik keşfedebilirsin.',
      'action.search': 'Ara', 'action.play': 'Oynat', 'action.shuffle': 'Karıştır', 'action.retry': 'Tekrar dene', 'action.clear': 'Temizle', 'action.back': 'Geri', 'action.close': 'Kapat',
      'search.placeholder': 'Şarkı, albüm ya da sanatçı ara', 'search.songs': 'Şarkılar', 'search.albums': 'Albümler', 'search.artists': 'Sanatçılar', 'search.playlists': 'Çalma listeleri',
      'search.hintTitle': 'Müzik ara', 'search.hintText': 'Şarkı, albüm, sanatçı veya çalma listesi ara.',
      'search.none': 'Sonuç bulunamadı', 'search.noneText': '"{q}" için bir şey bulamadık. Farklı bir kelime dene.',
      'kind.song': 'Şarkı', 'kind.album': 'Albüm', 'kind.playlist': 'Çalma listesi', 'kind.artist': 'Sanatçı', 'kind.liked': 'Çalma listesi',
      'col.play': 'Oynat', 'col.shuffle': 'Karıştır', 'col.save': 'Listeyi kaydet', 'col.saved': 'Kaydedildi',
      'artist.popular': 'Popüler', 'artist.albums': 'Albümler', 'artist.singles': "Tekliler ve EP'ler",
      'lib.liked': 'Beğendiklerim', 'lib.likedSub': '{n} şarkı', 'lib.likedEmpty': 'Beğendiğin şarkılar burada birikir.',
      'lib.downloads': 'İndirilenler', 'lib.downloadsEmpty': 'Çevrimdışı dinlemek için indirdiğin şarkılar burada görünür.',
      'lib.recent': 'Son çalınanlar', 'lib.recentEmpty': 'Henüz bir şey dinlemedin. Aramaya başlayarak müzik keşfedebilirsin.', 'lib.clearRecent': 'Geçmişi temizle',
      'lib.playlists': 'Kaydedilen çalma listeleri', 'lib.playlistsEmpty': 'Kaydettiğin çalma listeleri burada görünür.',
      'lib.myPlaylists': 'Çalma listelerim', 'lib.myPlaylistsEmpty': 'Henüz kendi çalma listen yok. Yeni bir liste oluşturup şarkı ekleyebilirsin.', 'lib.newPlaylist': 'Yeni liste', 'lib.addFromSpotify': "Spotify'dan ekle",
      'sp.title': 'Spotify listesini içe aktar', 'sp.hint': 'Bir Spotify çalma listesi bağlantısını yapıştır. Parçalar YouTube Music üzerinden aranıp yeni bir listeye eklenir.', 'sp.placeholder': 'https://open.spotify.com/playlist/...', 'sp.confirm': 'İçe aktar',
      'sp.importing': 'Spotify listesi içe aktarılıyor…', 'sp.imported': '"{title}" eklendi · {n} parça', 'sp.importedPartial': '"{title}" eklendi · {n} parça ({skipped} atlandı)',
      'sp.invalid': 'Geçerli bir Spotify çalma listesi bağlantısı yapıştır.', 'sp.error': 'Spotify listesi içe aktarılamadı',
      'pl.add': 'Çalma listesine ekle', 'pl.addTitle': 'Çalma listesine ekle', 'pl.remove': 'Listeden çıkar',
      'pl.new': 'Yeni çalma listesi', 'pl.newHint': 'Listen için bir ad yaz.', 'pl.newPlaceholder': 'Liste adı', 'pl.create': 'Oluştur', 'pl.untitled': 'Yeni liste',
      'pl.added': 'Çalma listesine eklendi', 'pl.exists': 'Bu şarkı listede zaten var', 'pl.removed': 'Listeden çıkarıldı', 'pl.created': 'Çalma listesi oluşturuldu', 'pl.deleted': 'Çalma listesi silindi',
      'pl.delete': 'Listeyi sil', 'pl.deleteTitle': 'Çalma listesi silinsin mi?', 'pl.deleteText': 'Bu liste kalıcı olarak silinecek. Şarkılar beğendiklerinden kaldırılmaz.',
      'pl.emptyTitle': 'Bu liste boş', 'pl.emptyHint': 'Şarkı eklemek için şarkıların yanındaki liste simgesini kullan.', 'pl.notFound': 'Liste bulunamadı',
      'set.appearance': 'Görünüm', 'set.theme': 'Tema', 'set.themeHint': 'Açık veya koyu arayüz', 'set.snow': 'Kar efekti', 'set.snowHint': 'Arka planda hafif kar taneleri',
      'set.language': 'Dil', 'set.languageHint': 'Menüler ve içerik dili', 'set.playback': 'Oynatma', 'set.volume': 'Ses düzeyi', 'set.volumeHint': 'Oynatıcının varsayılan sesi',
      'set.audioQuality': 'Ses kalitesi', 'set.audioQualityHint': 'Yeni parçalar için hedef bit hızı', 'quality.auto': 'Otomatik',
      'set.downloadQuality': 'İndirme kalitesi', 'set.downloadQualityHint': 'Çevrimdışı indirilen parçalar için bit hızı',
      'set.about': 'Hakkında', 'set.site': 'Web sitesi', 'set.siteHint': 'looplybeta.gt.tc', 'set.version': 'Sürüm',
      'set.checkUpdates': 'Güncellemeleri kontrol et', 'set.checkUpdatesHint': 'Sürüm {v} · Yeni sürümler otomatik indirilir ve kurulur',
      'upd.checking': 'Kontrol ediliyor…', 'upd.uptodate': 'Güncel', 'upd.downloading': 'İndiriliyor %{p}', 'upd.ready': 'Hazır', 'upd.installing': 'Kuruluyor…', 'upd.error': 'Hata',
      'upd.checkingToast': 'Güncellemeler kontrol ediliyor…', 'upd.upToDate': 'Uygulama güncel (v{v})', 'upd.found': 'Yeni sürüm bulundu: v{v}', 'upd.downloaded': 'Güncelleme indirildi, kuruluyor…', 'upd.checkError': 'Güncellemeler kontrol edilemedi',
      'player.seek': 'İlerleme', 'player.volume': 'Ses', 'player.queue': 'Sıra', 'player.like': 'Beğen', 'player.prev': 'Önceki', 'player.next': 'Sonraki', 'player.play': 'Oynat', 'player.pause': 'Duraklat', 'player.shuffle': 'Karıştır', 'player.repeat': 'Tekrar',
      'player.nothing': 'Bir şarkı seç ve dinlemeye başla', 'player.hint': 'Looply',
      'queue.title': 'Sıra', 'queue.now': 'Şimdi çalıyor', 'queue.next': 'Sırada', 'queue.empty': 'Sıra boş', 'queue.radio': 'Liste başına dönülecek…',
      'player.lyrics': 'Şarkı sözleri', 'lyrics.title': 'Şarkı sözleri', 'lyrics.loading': 'Şarkı sözleri aranıyor…',
      'lyrics.empty': 'Bu şarkı için söz bulunamadı', 'lyrics.emptyHint': 'LRCLIB ve lrc.red veritabanlarında bu parçaya ait bir kayıt yok.', 'lyrics.source': 'Söz kaynağı',
      'lyrics.instrumental': 'Enstrümantal parça', 'lyrics.instrumentalHint': 'Bu şarkının sözleri yok.',
      'lyrics.plain': 'Zamanlanmış söz yok — bu satırlar şarkıyla birlikte kaymaz.',
      'lyrics.error': 'Şarkı sözleri yüklenemedi', 'lyrics.errorHint': 'Bağlantını kontrol edip tekrar dene.',
      'lyrics.idle': 'Şarkı sözleri için bir parça başlat', 'lyrics.idleHint': 'Çalan şarkının sözleri burada gerçek zamanlı olarak akar.',
      'toast.playError': 'Bu parça şu an oynatılamadı.', 'toast.liked': 'Beğendiklerine eklendi', 'toast.unliked': 'Beğendiklerinden çıkarıldı',
      'toast.saved': 'Çalma listesi kaydedildi', 'toast.unsaved': 'Çalma listesi kaldırıldı', 'toast.recentCleared': 'Geçmiş temizlendi', 'toast.saveError': 'Ayar kaydedilemedi',
      'dl.download': 'Çevrimdışı indir', 'dl.downloading': 'İndiriliyor %{p}', 'dl.downloaded': 'İndirildi · kaldırmak için tıkla', 'dl.failed': 'İndirilemedi',
      'dl.done': 'Çevrimdışı için indirildi', 'dl.removed': 'İndirme kaldırıldı', 'dl.failToast': 'Şarkı indirilemedi', 'dl.removeError': 'İndirme kaldırılamadı',
      'dl.shelfHint': 'Yalnızca bu uygulamada saklanır', 'dl.shelfActive': '{n} indiriliyor',
      'col.downloadAll': 'Tümünü indir', 'col.downloadingAll': 'İndiriliyor %{p}', 'col.allDownloaded': 'Tümü indirildi',
      'dl.removeTitle': 'İndirme kaldırılsın mı?', 'dl.removeText': 'Bu şarkının çevrimdışı kopyası bilgisayardan silinecek. Çevrimiçiyken dinlemeye devam edebilirsin.', 'dl.removeConfirm': 'Kaldır',
      'welcome.title': 'Hoş geldin', 'welcome.continue': 'Devam et',
      'terms.eyebrow': 'TERMS OF CONDITIONS', 'terms.title': 'Kullanım Koşulları',
      'terms.updated': 'Son güncelleme: 20 Aralık 2026 · Sürüm 1.0',
      'terms.intro': "Looply Desktop'ı kullanmadan önce lütfen aşağıdaki koşulları okuyun. Uygulamayı kullanmaya devam ederek bu koşulları kabul etmiş olursun.",
      'terms.acceptHint': "Kabul ederek Kullanım Koşulları'nı okuduğunu ve onayladığını beyan edersin.",
      'terms.accept': 'Kabul Et', 'terms.decline': 'Kabul etmiyorum, çık',
      'terms.s1.title': '1. Kabul ve kapsam',
      'terms.s1.body': "Looply Desktop'ı indirerek, kurarak veya kullanarak bu Kullanım Koşulları'nı okuduğunu ve kabul ettiğini onaylarsın. Koşulların herhangi bir bölümünü kabul etmiyorsan uygulamayı kullanmamalısın. Bu koşullar, Looply Desktop'ın kullanımına ilişkin Looply ile kullanıcı arasındaki anlaşmayı oluşturur.",
      'terms.s2.title': '2. Hizmetin niteliği',
      'terms.s2.body': 'Looply Desktop, müzik aramak, keşfetmek ve dinlemek için sunulan bağımsız bir masaüstü uygulamasıdır. Arama, akış, meta veri ve şarkı sözleri gibi içerikler üçüncü taraf hizmetlerden (ör. YouTube Music, LRCLIB ve lrc.red) yararlanılarak sağlanır. Looply, Google, YouTube veya diğer üçüncü taraf sağlayıcıların resmi bir ürünü değildir ve onlarla bağlantılı değildir.',
      'terms.s3.title': '3. Hesap ve uygunluk',
      'terms.s3.body': "Looply ayrı bir kullanıcı hesabı oluşturmaz; ancak kullandığın üçüncü taraf hizmetlerin kendi hesap, üyelik ve kullanım koşulları geçerli olabilir. Uygulamayı kullanırken bulunduğun ülkenin yasalarına ve ilgili üçüncü taraf koşullarına uymak senin sorumluluğundadır. Uygulamayı kullanabilmek için gerekli yasal ehliyete sahip olmalısın.",
      'terms.s4.title': '4. Kabul edilebilir kullanım',
      'terms.s4.body': "Looply Desktop'ı yalnızca kişisel ve yasal amaçlarla kullanmalısın. Uygulamanın güvenliğini veya çalışmasını bozmak, erişimi izinsiz biçimde otomatikleştirmek, hizmetleri kötüye kullanmak ya da üçüncü tarafların telif ve diğer haklarını ihlal etmek yasaktır. İçerikleri izinsiz indirmek, çoğaltmak veya dağıtmak için uygulamayı kullanmamalısın.",
      'terms.s5.title': '5. Fikri mülkiyet',
      'terms.s5.body': 'Looply adı, logosu, arayüz tasarımı ve uygulama kodu Looply projesine aittir. Uygulama üzerinden erişilen müzik, kapak görselleri, şarkı sözleri ve diğer içerikler ilgili hak sahiplerine aittir. Bu koşullar sana uygulamayı yalnızca kişisel, devredilemez ve münhasır olmayan bir şekilde kullanma hakkı verir.',
      'terms.s6.title': '6. Kullanılabilirlik ve değişiklikler',
      'terms.s6.body': "Uygulama 'olduğu gibi' ve 'mevcut olduğu ölçüde' sunulur; kesintisiz, hatasız veya her içeriğe erişilebilir olacağı garanti edilmez. Üçüncü taraf hizmetlerindeki değişiklikler, bölgesel kısıtlamalar, ağ sorunları veya bakım çalışmaları nedeniyle bazı özellikler geçici olarak kullanılamayabilir. Looply, uygulamayı ve bu koşulları önceden bildirimde bulunmadan güncelleme hakkını saklı tutar.",
      'terms.s7.title': '7. Veri ve gizlilik',
      'terms.s7.body': 'Tercihlerin, beğendiğin şarkılar ve çalma listelerin bu cihazda yerel olarak saklanır. Arama, akış ve şarkı sözleri gibi özelliklerin çalışabilmesi için gerekli sorgular ilgili üçüncü taraf hizmetlere iletilir. Uygulamayı kullanırken üçüncü taraf hizmetlerin gizlilik politikalarını da dikkate almalısın.',
      'terms.s8.title': '8. Sorumluluğun sınırlandırılması',
      'terms.s8.body': 'Yasaların izin verdiği azami ölçüde Looply; uygulamanın kullanımından, kullanılamamasından veya üçüncü taraf içerik ve hizmetlerinden kaynaklanan dolaylı, arızi ya da sonuç niteliğindeki zararlardan sorumlu tutulamaz. Uygulamayı kullanmandan doğan riskler sana aittir.',
      'terms.s9.title': '9. Değişiklikler ve fesih',
      'terms.s9.body': 'Bu koşullarda yapılan güncellemeler uygulama içinde yayımlandığı anda yürürlüğe girer. Koşulları ihlal etmen hâlinde uygulamaya erişimin kısıtlanabilir veya sonlandırılabilir. Dilediğin zaman uygulamayı kullanmayı bırakabilir ve cihazından kaldırabilirsin.',
      'terms.s10.title': '10. İletişim',
      'terms.s10.body': 'Bu koşullarla ilgili soru, görüş veya bildirimlerin için looplybeta.gt.tc adresini ziyaret edebilirsin.',
      'terms.siteLink': 'Web sitesini aç',
      'ob.accent': 'Tema rengi', 'ob.accentHint': 'Vurgu rengi: bordo ya da gri tonlar', 'accent.bordo': 'Bordo', 'accent.mono': 'Gri',
      'set.accent': 'Tema rengi', 'set.accentHint': 'Bordo ya da gri / siyah tonlar',
      'set.backup': 'Yedekleme', 'set.export': 'Durumu kaydet', 'set.exportHint': 'Tüm ayarlarını ve beğendiğin şarkıları bir metin dosyasına kaydeder',
      'set.import': 'Durumu içeri aktar', 'set.importHint': 'Kayıtlı bir durum dosyasından ayarları ve şarkıları geri yükle',
      'dlg.importTitle': 'Emin misin?', 'dlg.importText': 'Mevcut ayarların ve kitaplığın dosyadaki verilerle değiştirilecek.', 'dlg.importConfirm': 'İçeri aktar',
      'toast.exported': 'Durum kaydedildi', 'toast.exportError': 'Durum kaydedilemedi', 'toast.imported': 'Durum içeri aktarıldı', 'toast.importError': 'Dosya içeri aktarılamadı',
      'set.storage': 'Depolama', 'set.clearCache': 'Önbelleği sil', 'set.clearCacheHint': 'Ayarları, kitaplığı ve geçici dosyaları siler; uygulama ilk açılış gibi yeniden başlar',
      'dlg.clearTitle': 'Emin misin?', 'dlg.clearText': 'Önbellek, ayarlar ve kitaplık silinecek. Uygulama ilk kez açılıyormuş gibi yeniden başlayacak.', 'dlg.cancel': 'Vazgeç', 'dlg.clearConfirm': 'Sil ve yeniden başlat',
      'toast.cacheClearing': 'Önbellek siliniyor, uygulama yeniden başlatılıyor…',
      'err.title': 'Bir şeyler ters gitti', 'err.network': 'Bağlantı kurulamadı. İnternetini kontrol edip tekrar dene.'
    },
    en: {
      'nav.aria': 'Primary navigation', 'nav.home': 'Home', 'nav.search': 'Search', 'nav.library': 'Library', 'nav.settings': 'Settings',
      'ob.title': 'Welcome to Looply', 'ob.sub': "Let's start with a few small preferences. You can change everything later in settings.",
      'ob.theme': 'Appearance', 'theme.dark': 'Dark', 'theme.light': 'Light',
      'ob.lang': 'Language', 'ob.langHint': 'Menus and content language',
      'ob.snow': 'Snow effect', 'ob.snowHint': 'Soft snowflakes drifting in the background',
      'ob.start': 'Get started', 'ob.note': 'These preferences are stored on this device only.',
      'home.night': 'Good night', 'home.morning': 'Good morning', 'home.afternoon': 'Good afternoon', 'home.evening': 'Good evening',
      'home.title': 'What do you want to listen to?', 'home.searchPlaceholder': 'Search songs, albums or artists',
      'home.empty': 'Home looks empty right now', 'home.emptyHint': 'Start searching to discover music.',
      'action.search': 'Search', 'action.play': 'Play', 'action.shuffle': 'Shuffle', 'action.retry': 'Try again', 'action.clear': 'Clear', 'action.back': 'Back', 'action.close': 'Close',
      'search.placeholder': 'Search songs, albums or artists', 'search.songs': 'Songs', 'search.albums': 'Albums', 'search.artists': 'Artists', 'search.playlists': 'Playlists',
      'search.hintTitle': 'Search music', 'search.hintText': 'Look up songs, albums, artists or playlists.',
      'search.none': 'No results', 'search.noneText': 'We could not find anything for "{q}". Try a different word.',
      'kind.song': 'Song', 'kind.album': 'Album', 'kind.playlist': 'Playlist', 'kind.artist': 'Artist', 'kind.liked': 'Playlist',
      'col.play': 'Play', 'col.shuffle': 'Shuffle', 'col.save': 'Save playlist', 'col.saved': 'Saved',
      'artist.popular': 'Popular', 'artist.albums': 'Albums', 'artist.singles': 'Singles and EPs',
      'lib.liked': 'Liked songs', 'lib.likedSub': '{n} songs', 'lib.likedEmpty': 'Songs you like will show up here.',
      'lib.downloads': 'Downloads', 'lib.downloadsEmpty': 'Songs you download for offline listening show up here.',
      'lib.recent': 'Recently played', 'lib.recentEmpty': 'Nothing played yet. Start searching to discover music.', 'lib.clearRecent': 'Clear history',
      'lib.playlists': 'Saved playlists', 'lib.playlistsEmpty': 'Playlists you save will show up here.',
      'lib.myPlaylists': 'My playlists', 'lib.myPlaylistsEmpty': 'You have no playlists yet. Create one and add songs.', 'lib.newPlaylist': 'New playlist', 'lib.addFromSpotify': 'Add from Spotify',
      'sp.title': 'Import Spotify playlist', 'sp.hint': 'Paste a public Spotify playlist link. Tracks are matched on YouTube Music and added to a new playlist.', 'sp.placeholder': 'https://open.spotify.com/playlist/...', 'sp.confirm': 'Import',
      'sp.importing': 'Importing Spotify playlist…', 'sp.imported': '"{title}" added · {n} tracks', 'sp.importedPartial': '"{title}" added · {n} tracks ({skipped} skipped)',
      'sp.invalid': 'Paste a valid Spotify playlist link.', 'sp.error': 'Could not import the Spotify playlist',
      'pl.add': 'Add to playlist', 'pl.addTitle': 'Add to playlist', 'pl.remove': 'Remove from playlist',
      'pl.new': 'New playlist', 'pl.newHint': 'Give your playlist a name.', 'pl.newPlaceholder': 'Playlist name', 'pl.create': 'Create', 'pl.untitled': 'New playlist',
      'pl.added': 'Added to playlist', 'pl.exists': 'This song is already in the playlist', 'pl.removed': 'Removed from playlist', 'pl.created': 'Playlist created', 'pl.deleted': 'Playlist deleted',
      'pl.delete': 'Delete playlist', 'pl.deleteTitle': 'Delete playlist?', 'pl.deleteText': 'This playlist will be removed permanently. Your liked songs stay untouched.',
      'pl.emptyTitle': 'This playlist is empty', 'pl.emptyHint': 'Use the playlist icon next to a song to add it here.', 'pl.notFound': 'Playlist not found',
      'set.appearance': 'Appearance', 'set.theme': 'Theme', 'set.themeHint': 'Light or dark interface', 'set.snow': 'Snow effect', 'set.snowHint': 'Soft snowflakes drifting in the background',
      'set.language': 'Language', 'set.languageHint': 'Menus and content language', 'set.playback': 'Playback', 'set.volume': 'Volume', 'set.volumeHint': 'Default player volume',
      'set.audioQuality': 'Audio quality', 'set.audioQualityHint': 'Target bitrate for new tracks', 'quality.auto': 'Auto',
      'set.downloadQuality': 'Download quality', 'set.downloadQualityHint': 'Bitrate for offline downloads',
      'set.about': 'About', 'set.site': 'Website', 'set.siteHint': 'looplybeta.gt.tc', 'set.version': 'Version',
      'set.checkUpdates': 'Check for updates', 'set.checkUpdatesHint': 'Version {v} · New versions are downloaded and installed automatically',
      'upd.checking': 'Checking…', 'upd.uptodate': 'Up to date', 'upd.downloading': 'Downloading {p}%', 'upd.ready': 'Ready', 'upd.installing': 'Installing…', 'upd.error': 'Error',
      'upd.checkingToast': 'Checking for updates…', 'upd.upToDate': 'The app is up to date (v{v})', 'upd.found': 'New version found: v{v}', 'upd.downloaded': 'Update downloaded, installing…', 'upd.checkError': 'Could not check for updates',
      'player.seek': 'Seek', 'player.volume': 'Volume', 'player.queue': 'Queue', 'player.like': 'Like', 'player.prev': 'Previous', 'player.next': 'Next', 'player.play': 'Play', 'player.pause': 'Pause', 'player.shuffle': 'Shuffle', 'player.repeat': 'Repeat',
      'player.nothing': 'Pick a song to start listening', 'player.hint': 'Looply',
      'queue.title': 'Queue', 'queue.now': 'Now playing', 'queue.next': 'Up next', 'queue.empty': 'Queue is empty', 'queue.radio': 'Loops back to the start…',
      'player.lyrics': 'Lyrics', 'lyrics.title': 'Lyrics', 'lyrics.loading': 'Looking up lyrics…',
      'lyrics.empty': 'No lyrics found for this song', 'lyrics.emptyHint': 'Neither LRCLIB nor lrc.red has an entry for this track.', 'lyrics.source': 'Lyrics source',
      'lyrics.instrumental': 'Instrumental track', 'lyrics.instrumentalHint': 'This song has no lyrics.',
      'lyrics.plain': 'No time-synced lyrics — these lines will not follow playback.',
      'lyrics.error': "Couldn't load lyrics", 'lyrics.errorHint': 'Check your connection and try again.',
      'lyrics.idle': 'Play a song to see its lyrics', 'lyrics.idleHint': 'Lyrics for the playing track scroll here in real time.',
      'toast.playError': 'This track could not be played right now.', 'toast.liked': 'Added to liked songs', 'toast.unliked': 'Removed from liked songs',
      'toast.saved': 'Playlist saved', 'toast.unsaved': 'Playlist removed', 'toast.recentCleared': 'History cleared', 'toast.saveError': 'Could not save settings',
      'dl.download': 'Download offline', 'dl.downloading': 'Downloading {p}%', 'dl.downloaded': 'Downloaded · click to remove', 'dl.failed': 'Download failed',
      'dl.done': 'Downloaded for offline listening', 'dl.removed': 'Download removed', 'dl.failToast': 'Could not download the song', 'dl.removeError': 'Could not remove the download',
      'dl.shelfHint': 'Stored inside this app only', 'dl.shelfActive': '{n} downloading',
      'col.downloadAll': 'Download all', 'col.downloadingAll': 'Downloading {p}%', 'col.allDownloaded': 'All downloaded',
      'dl.removeTitle': 'Remove download?', 'dl.removeText': 'The offline copy of this song will be deleted from the computer. You can still stream it while online.', 'dl.removeConfirm': 'Remove',
      'welcome.title': 'Welcome', 'welcome.continue': 'Continue',
      'terms.eyebrow': 'TERMS OF CONDITIONS', 'terms.title': 'Terms of Conditions',
      'terms.updated': 'Last updated: 20 December 2026 · Version 1.0',
      'terms.intro': 'Please read the terms below before using Looply Desktop. By continuing to use the application, you agree to these terms.',
      'terms.acceptHint': 'By accepting, you confirm that you have read and agree to these Terms of Conditions.',
      'terms.accept': 'Accept', 'terms.decline': 'Do not accept, exit',
      'terms.s1.title': '1. Acceptance and scope',
      'terms.s1.body': 'By downloading, installing or using Looply Desktop, you confirm that you have read and agree to these Terms of Conditions. If you do not accept any part of these terms, you must not use the application. These terms form the agreement between Looply and you regarding your use of Looply Desktop.',
      'terms.s2.title': '2. Nature of the service',
      'terms.s2.body': 'Looply Desktop is an independent desktop application for searching, discovering and listening to music. Content such as search results, streams, metadata and lyrics is provided through third-party services (e.g. YouTube Music, LRCLIB and lrc.red). Looply is not an official product of, and is not affiliated with, Google, YouTube or any other third-party provider.',
      'terms.s3.title': '3. Accounts and eligibility',
      'terms.s3.body': 'Looply does not create a separate user account; however, the account, membership and usage terms of any third-party services you use may apply. You are responsible for complying with the laws of your country and the terms of the relevant third parties while using the application. You must have the legal capacity required to use the application.',
      'terms.s4.title': '4. Acceptable use',
      'terms.s4.body': 'You must use Looply Desktop only for personal and lawful purposes. It is prohibited to disrupt the security or operation of the application, automate access without permission, misuse the services, or infringe the copyright or other rights of third parties. You must not use the application to download, reproduce or distribute content without authorisation.',
      'terms.s5.title': '5. Intellectual property',
      'terms.s5.body': 'The Looply name, logo, interface design and application code belong to the Looply project. Music, cover art, lyrics and other content accessed through the application belong to their respective rights holders. These terms grant you only a personal, non-transferable and non-exclusive right to use the application.',
      'terms.s6.title': '6. Availability and changes',
      'terms.s6.body': "The application is provided 'as is' and 'as available'; it is not guaranteed to be uninterrupted, error-free or to provide access to every piece of content. Some features may be temporarily unavailable due to changes in third-party services, regional restrictions, network issues or maintenance. Looply reserves the right to update the application and these terms without prior notice.",
      'terms.s7.title': '7. Data and privacy',
      'terms.s7.body': 'Your preferences, liked songs and playlists are stored locally on this device. Necessary requests are sent to the relevant third-party services so that features such as search, streaming and lyrics can work. You should also consider the privacy policies of third-party services when using the application.',
      'terms.s8.title': '8. Limitation of liability',
      'terms.s8.body': 'To the maximum extent permitted by law, Looply is not liable for any indirect, incidental or consequential damages arising from the use of, inability to use, or third-party content and services accessed through the application. You use the application at your own risk.',
      'terms.s9.title': '9. Changes and termination',
      'terms.s9.body': 'Updates to these terms take effect when published in the application. If you breach these terms, your access to the application may be restricted or terminated. You may stop using the application and uninstall it from your device at any time.',
      'terms.s10.title': '10. Contact',
      'terms.s10.body': 'For questions, feedback or notices regarding these terms, you can visit looplybeta.gt.tc.',
      'terms.siteLink': 'Open website',
      'ob.accent': 'Theme color', 'ob.accentHint': 'Accent color: burgundy or neutral grays', 'accent.bordo': 'Burgundy', 'accent.mono': 'Gray',
      'set.accent': 'Theme color', 'set.accentHint': 'Burgundy or gray / black tones',
      'set.backup': 'Backup', 'set.export': 'Save state', 'set.exportHint': 'Writes every preference and all of your liked songs to a text file',
      'set.import': 'Import state', 'set.importHint': 'Restore settings and songs from a saved state file',
      'dlg.importTitle': 'Are you sure?', 'dlg.importText': 'Your current settings and library will be replaced by the data in the file.', 'dlg.importConfirm': 'Import',
      'toast.exported': 'State saved', 'toast.exportError': 'Could not save the state', 'toast.imported': 'State imported', 'toast.importError': 'Could not import the file',
      'set.storage': 'Storage', 'set.clearCache': 'Clear cache', 'set.clearCacheHint': 'Erases settings, library and temporary files; the app restarts like a first launch',
      'dlg.clearTitle': 'Are you sure?', 'dlg.clearText': 'Cache, settings and your library will be deleted. The app will restart as if opened for the first time.', 'dlg.cancel': 'Cancel', 'dlg.clearConfirm': 'Delete and restart',
      'toast.cacheClearing': 'Clearing cache and restarting…',
      'err.title': 'Something went wrong', 'err.network': 'Could not connect. Check your internet and try again.'
    }
  };
  let lang = 'tr';
  function t(key, vars) {
    const d = DICT[lang] || DICT.tr;
    let s = key in d ? d[key] : key in DICT.tr ? DICT.tr[key] : key;
    if (vars) for (const k in vars) s = s.replace(new RegExp('\\{' + k + '\\}', 'g'), vars[k]);
    return s;
  }

  /* ---------- state ---------- */
  const TERMS_VERSION = '1.0';
  const DEFAULTS = { onboarded: false, termsAccepted: false, termsVersion: '', termsAcceptedAt: '', theme: 'dark', accent: 'bordo', lang: 'tr', snow: true, volume: 0.8, audioKbps: 0, downloadKbps: 0, liked: [], recent: [], playlists: [], customPlaylists: [], newYearEnabled: false, newYearSong: null, newYearOffset: 0, newYearNotice: '' };
  const state = {
    settings: Object.assign({}, DEFAULTS),
    version: '0.3.2',
    updateStatus: null,
    downloads: {},
    dlItems: {},
    offline: {},
    offlineList: [],
    route: { name: 'home', params: {} },
    stack: [],
    queue: [], index: -1, current: null,
    playing: false, loading: false, extending: false,
    shuffle: false, repeat: 'off',
    time: 0, duration: 0,
    lyrics: { status: 'idle', synced: false, instrumental: false, lines: [], plain: '', active: -1, trackId: '' }
  };

  function normalizeQuality(v) {
    const n = Number(v);
    return [0, 48, 64, 128, 160].includes(n) ? n : 0;
  }

  function normalize(s) {
    const d = Object.assign({}, DEFAULTS);
    if (s && typeof s === 'object') {
      d.onboarded = !!s.onboarded;
      d.termsAccepted = !!s.termsAccepted;
      d.termsVersion = typeof s.termsVersion === 'string' ? s.termsVersion : '';
      d.termsAcceptedAt = typeof s.termsAcceptedAt === 'string' ? s.termsAcceptedAt : '';
      d.theme = s.theme === 'light' ? 'light' : 'dark';
      d.accent = s.accent === 'mono' ? 'mono' : 'bordo';
      d.lang = s.lang === 'en' ? 'en' : 'tr';
      d.snow = s.snow === undefined ? true : !!s.snow;
      d.volume = typeof s.volume === 'number' ? clamp01(s.volume) : 0.8;
      d.audioKbps = normalizeQuality(s.audioKbps);
      d.downloadKbps = normalizeQuality(s.downloadKbps);
      d.liked = Array.isArray(s.liked) ? s.liked : [];
      d.recent = Array.isArray(s.recent) ? s.recent : [];
      d.playlists = Array.isArray(s.playlists) ? s.playlists : [];
      d.customPlaylists = Array.isArray(s.customPlaylists) ? s.customPlaylists.map((p) => ({
        id: String((p && p.id) || ''),
        title: String((p && p.title) || '').trim().slice(0, 80),
        tracks: Array.isArray(p && p.tracks) ? p.tracks.filter((x) => x && x.kind === 'song' && x.id).slice(0, 500) : []
      })).filter((p) => p.id) : [];
      d.newYearEnabled = !!s.newYearEnabled;
      d.newYearSong = s.newYearSong && typeof s.newYearSong === 'object' && s.newYearSong.id ? {
        kind: 'song', id: String(s.newYearSong.id), title: String(s.newYearSong.title || ''),
        artist: String(s.newYearSong.artist || ''), subtitle: String(s.newYearSong.subtitle || ''),
        duration: String(s.newYearSong.duration || ''), thumb: String(s.newYearSong.thumb || '')
      } : null;
      d.newYearOffset = Math.max(0, Math.min(3599, Math.floor(Number(s.newYearOffset) || 0)));
      d.newYearNotice = typeof s.newYearNotice === 'string' ? s.newYearNotice.slice(0, 32) : '';
    }
    return d;
  }

  /* ---------- tiny DOM utils ---------- */
  function applyIcons() {
    $$('[data-icon]').forEach((el) => { el.innerHTML = icon(el.dataset.icon, +(el.dataset.iconSize || 24)); });
  }

  let toastTimer = 0;
  function toast(msg) {
    const el = $('#toast');
    if (!el) return;
    el.textContent = msg;
    el.classList.add('is-open');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove('is-open'), 2400);
  }

  /* ---------- snow ---------- */
  let snowFx = null;
  function setupSnow() {
    const c = $('#snow');
    const ctx = c.getContext('2d');
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)');
    let w = 0, h = 0, flakes = [], raf = 0, on = false, rgb = '255,240,240';

    function seed() {
      const n = Math.max(26, Math.min(78, Math.round((w * h) / 25000)));
      flakes = [];
      for (let i = 0; i < n; i++) {
        flakes.push({ x: Math.random() * w, y: Math.random() * h, r: 0.7 + Math.random() * 1.9, vy: 0.2 + Math.random() * 0.5, p: Math.random() * 6.28, sp: 0.004 + Math.random() * 0.009, o: 0.16 + Math.random() * 0.36 });
      }
    }
    function resize() {
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      w = window.innerWidth; h = window.innerHeight;
      c.width = Math.floor(w * dpr); c.height = Math.floor(h * dpr);
      c.style.width = w + 'px'; c.style.height = h + 'px';
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      seed();
    }
    function frame(ts) {
      if (!on) return;
      ctx.clearRect(0, 0, w, h);
      for (const f of flakes) {
        f.y += f.vy;
        f.p += f.sp;
        f.x += Math.sin(f.p) * 0.32;
        if (f.y - f.r > h) { f.y = -f.r * 2; f.x = Math.random() * w; }
        if (f.x < -4) f.x = w + 3; else if (f.x > w + 4) f.x = -3;
        ctx.globalAlpha = f.o;
        ctx.fillStyle = 'rgb(' + rgb + ')';
        ctx.beginPath();
        ctx.arc(f.x, f.y, f.r, 0, 6.2832);
        ctx.fill();
      }
      ctx.globalAlpha = 1;
      raf = requestAnimationFrame(frame);
    }
    function update() {
      const light = state.settings.theme === 'light', mono = state.settings.accent === 'mono';
      rgb = mono ? (light ? '58,58,62' : '232,232,236') : (light ? '190,0,54' : '255,240,240');
      const want = !!state.settings.snow && !reduce.matches;
      if (want && !on) { on = true; resize(); raf = requestAnimationFrame(frame); }
      else if (!want && on) { on = false; cancelAnimationFrame(raf); ctx.clearRect(0, 0, w, h); }
    }
    window.addEventListener('resize', () => { if (on) resize(); });
    if (reduce.addEventListener) reduce.addEventListener('change', update);
    snowFx = { update };
    update();
  }

  /* ---------- theme / language ---------- */
  function applyTheme() {
    const root = document.documentElement;
    root.dataset.theme = state.settings.theme === 'light' ? 'light' : 'dark';
    root.dataset.accent = state.settings.accent === 'mono' ? 'mono' : 'bordo';
    if (snowFx) snowFx.update();
  }
  function applyI18n() {
    document.documentElement.lang = lang;
    $$('[data-i18n]').forEach((el) => { const v = t(el.dataset.i18n); if (v && v !== el.dataset.i18n) el.textContent = v; });
    $$('[data-i18n-aria]').forEach((el) => el.setAttribute('aria-label', t(el.dataset.i18nAria)));
    const st = $('#sheetTitle');
    if (st) st.textContent = t(sheetMode === 'lyrics' ? 'lyrics.title' : sheetMode === 'playlist' ? 'pl.addTitle' : 'queue.title');
    if (sheetOpen && sheetMode === 'lyrics') renderLyrics();
  }

  /* ---------- settings persistence ---------- */
  let saveTimer = 0;
  function saveSettings() {
    clearTimeout(saveTimer);
    saveTimer = setTimeout(async () => {
      const A = api(); if (!A) return;
      try {
        const res = await A.SaveSettings(state.settings);
        if (res) ['theme', 'accent', 'lang', 'snow', 'volume', 'audioKbps', 'downloadKbps', 'onboarded', 'termsAccepted', 'termsVersion', 'termsAcceptedAt', 'newYearEnabled', 'newYearSong', 'newYearOffset', 'newYearNotice'].forEach((k) => { if (res[k] !== undefined) state.settings[k] = res[k]; });
      } catch (e) { toast(t('toast.saveError')); }
    }, 140);
  }

  /* ---------- item context registry ---------- */
  const ctxs = new Map();
  const byId = new Map();
  let ctxSeq = 0;
  function reg(items) {
    const k = 'c' + (++ctxSeq);
    ctxs.set(k, items);
    for (const it of items) if (it && it.id) byId.set(it.id, it);
    if (ctxs.size > 240) { const first = ctxs.keys().next().value; ctxs.delete(first); }
    return k;
  }
  function isLiked(id) { return (state.settings.liked || []).some((x) => x && x.id === id); }
  function isSaved(id) { return (state.settings.playlists || []).some((x) => x && x.id === id); }

  /* ---------- offline downloads ---------- */
  function findOffline(id) {
    return (state.offlineList || []).find((e) => e && e.id === id) || null;
  }
  function offlineItems() {
    return (state.offlineList || []).map((e) => e && e.item).filter((it) => it && it.id);
  }
  function downloadBusy(id) {
    const tr = state.downloads && state.downloads[id];
    return !!(tr && (tr.state === 'queued' || tr.state === 'resolving' || tr.state === 'downloading'));
  }
  function dlPercent(id) {
    if (findOffline(id)) return 100;
    const tr = state.downloads && state.downloads[id];
    if (!tr) return 0;
    return Math.max(0, Math.min(99, Math.round(Number(tr.progress) || 0)));
  }
  function activeDownloads() {
    const map = state.downloads || {};
    const items = state.dlItems || {};
    return Object.keys(map).filter((id) => downloadBusy(id) && items[id]).map((id) => items[id]);
  }
  function dlMeta(id) {
    const tr = state.downloads && state.downloads[id];
    if (findOffline(id)) return { cls: ' is-done', ic: 'check_circle', title: t('dl.downloaded'), state: 'done', pct: 100 };
    if (tr && tr.state === 'downloading') {
      const p = Math.max(0, Math.min(99, Math.round(Number(tr.progress) || 0)));
      return { cls: ' is-busy', ic: 'progress_activity', title: t('dl.downloading', { p: p }), state: 'downloading', pct: p };
    }
    if (tr && (tr.state === 'queued' || tr.state === 'resolving')) return { cls: ' is-busy', ic: 'progress_activity', title: t('dl.downloading', { p: 0 }), state: tr.state, pct: 0 };
    if (tr && tr.state === 'error') return { cls: ' is-error', ic: 'error', title: t('dl.failed'), state: 'error', pct: -1 };
    return { cls: '', ic: 'download', title: t('dl.download'), state: 'idle', pct: -1 };
  }
  function dlButtonBody(m) {
    return m.cls.indexOf('is-busy') >= 0 ? `<span class="dl-pct">${m.pct || 0}%</span>` : icon(m.ic, 20);
  }
  function dlButtonHTML(id) {
    const m = dlMeta(id);
    return `<button class="icon-btn row-dl${m.cls}" type="button" data-download="${esc(id)}" data-dl-state="${m.state}" aria-label="${esc(m.title)}" title="${esc(m.title)}">${dlButtonBody(m)}</button>`;
  }
  function setOfflineList(list) {
    const arr = Array.isArray(list) ? list.filter((e) => e && e.id) : [];
    state.offlineList = arr;
    state.offline = {};
    for (const e of arr) state.offline[e.id] = e;
    syncDownloads();
  }
  function syncDownloads() {
    $$('[data-download]').forEach((b) => {
      const m = dlMeta(b.dataset.download);
      b.className = 'icon-btn row-dl' + m.cls;
      b.dataset.dlState = m.state;
      b.setAttribute('aria-label', m.title);
      b.title = m.title;
      b.innerHTML = dlButtonBody(m);
    });
    syncDownloadAll();
  }
  function dlAllHTML(key) {
    return `<button class="btn-tonal dl-all-btn" type="button" data-act="download-all" data-ctx="${key}" aria-label="${esc(t('col.downloadAll'))}" title="${esc(t('col.downloadAll'))}">${icon('download', 20)}<span>${esc(t('col.downloadAll'))}</span></button>`;
  }
  function syncDownloadAll() {
    $$('.dl-all-btn[data-ctx]').forEach((b) => {
      const items = ctxs.get(b.dataset.ctx) || [];
      const ids = [];
      for (const it of items) if (it && it.kind === 'song' && it.id && ids.indexOf(it.id) < 0) ids.push(it.id);
      if (!ids.length) { b.disabled = true; b.className = 'btn-tonal dl-all-btn'; return; }
      let done = 0, busy = 0, sum = 0;
      for (const id of ids) {
        if (findOffline(id)) { done++; sum += 100; continue; }
        if (downloadBusy(id)) { busy++; sum += dlPercent(id); }
      }
      let ic = 'download', label = t('col.downloadAll'), cls = '', disabled = false;
      if (done >= ids.length) { ic = 'check_circle'; label = t('col.allDownloaded'); disabled = true; }
      else if (busy > 0) { ic = 'progress_activity'; label = t('col.downloadingAll', { p: Math.floor(sum / ids.length) }); cls = ' is-busy'; }
      b.className = 'btn-tonal dl-all-btn' + cls;
      b.disabled = disabled;
      b.innerHTML = icon(ic, 20) + `<span>${esc(label)}</span>`;
      b.setAttribute('aria-label', label);
      b.title = label;
    });
  }
  function downloadAll(key) {
    const items = ctxs.get(key) || [];
    const seen = {};
    let started = 0;
    for (const it of items) {
      if (!it || it.kind !== 'song' || !it.id || seen[it.id]) continue;
      seen[it.id] = true;
      if (!byId.has(it.id)) byId.set(it.id, it);
      if (findOffline(it.id) || downloadBusy(it.id)) continue;
      state.dlItems[it.id] = it;
      startDownload(it.id);
      started++;
    }
    if (!started) {
      const ids = Object.keys(seen);
      if (ids.length && ids.every((id) => findOffline(id))) toast(t('col.allDownloaded'));
    }
    syncDownloads();
  }
  function onDownloadEvent(st) {
    if (!st || !st.id) return;
    const id = st.id;
    const map = state.downloads || (state.downloads = {});
    if (st.state === 'done') {
      if (st.entry && st.entry.id) {
        const list = (state.offlineList || []).filter((e) => e && e.id !== id);
        list.unshift(st.entry);
        setOfflineList(list);
      }
      delete map[id];
      if (state.dlItems) delete state.dlItems[id];
      toast(t('dl.done'));
      if (state.route.name === 'library') renderRoute(true);
    } else if (st.state === 'removed') {
      const list = (state.offlineList || []).filter((e) => e && e.id !== id);
      if (list.length !== (state.offlineList || []).length) setOfflineList(list);
      delete map[id];
      if (state.dlItems) delete state.dlItems[id];
      if (state.route.name === 'library') renderRoute(true);
    } else if (st.state === 'idle') {
      delete map[id];
      if (state.dlItems) delete state.dlItems[id];
    } else if (st.state === 'error') {
      map[id] = { state: 'error', message: st.message || '' };
      if (state.dlItems) delete state.dlItems[id];
      toast(t('dl.failToast'));
    } else if (st.state === 'downloading' || st.state === 'queued' || st.state === 'resolving') {
      map[id] = { state: st.state, progress: Number(st.progress) || 0 };
    }
    syncDownloads();
  }
  async function startDownload(id) {
    const it = byId.get(id);
    const A = api();
    if (!it || !A || !A.DownloadTrack) return;
    if (!state.dlItems) state.dlItems = {};
    state.dlItems[id] = it;
    state.downloads[id] = { state: 'queued', progress: 0 };
    syncDownloads();
    try {
      const list = await A.DownloadTrack(it);
      setOfflineList(list);
    } catch (e) {
      delete state.downloads[id];
      if (state.dlItems) delete state.dlItems[id];
      toast(t('dl.failToast'));
      syncDownloads();
    }
  }
  async function cancelDownload(id) {
    const A = api();
    if (!A || !A.CancelDownload) return;
    try {
      const list = await A.CancelDownload(id);
      delete state.downloads[id];
      if (state.dlItems) delete state.dlItems[id];
      setOfflineList(list);
    } catch (e) { /* ignore */ }
    syncDownloads();
  }
  async function removeDownload(id) {
    const A = api();
    if (!A || !A.RemoveDownload) return;
    try {
      const list = await A.RemoveDownload(id);
      delete state.downloads[id];
      if (state.dlItems) delete state.dlItems[id];
      setOfflineList(list);
      toast(t('dl.removed'));
      if (state.route.name === 'library') renderRoute(true);
    } catch (e) { toast(t('dl.removeError')); }
  }
  function customPlaylists() { return Array.isArray(state.settings.customPlaylists) ? state.settings.customPlaylists : []; }
  function findCustomPlaylist(id) { return customPlaylists().find((p) => p && p.id === id) || null; }
  function newPlaylistId() { return 'cp' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6); }
  function createCustomPlaylist(title, addItem, tracks) {
    const name = String(title || '').trim().slice(0, 80) || t('pl.untitled');
    const pl = { id: newPlaylistId(), title: name, tracks: [] };
    if (addItem && addItem.kind === 'song' && addItem.id) pl.tracks.push(addItem);
    if (Array.isArray(tracks)) {
      const seen = new Set(pl.tracks.map((x) => x.id));
      for (const it of tracks) {
        if (!it || it.kind !== 'song' || !it.id || seen.has(it.id)) continue;
        seen.add(it.id);
        pl.tracks.push(it);
        if (pl.tracks.length >= 500) break;
      }
    }
    state.settings.customPlaylists = [pl].concat(customPlaylists());
    saveSettings();
    return pl;
  }
  function addToCustomPlaylist(plId, item) {
    const pl = findCustomPlaylist(plId);
    if (!pl || !item || !item.id) return 'missing';
    if (pl.tracks.some((x) => x && x.id === item.id)) return 'exists';
    pl.tracks.push(item);
    saveSettings();
    return 'added';
  }
  function removeFromCustomPlaylist(plId, songId) {
    const pl = findCustomPlaylist(plId);
    if (!pl) return;
    pl.tracks = pl.tracks.filter((x) => x && x.id !== songId);
    saveSettings();
    if (state.route.name === 'collection' && state.route.params.kind === 'custom' && state.route.params.id === plId) renderRoute(true);
  }
  function deleteCustomPlaylist(plId) {
    state.settings.customPlaylists = customPlaylists().filter((p) => p && p.id !== plId);
    saveSettings();
    if (state.route.name === 'collection' && state.route.params.kind === 'custom' && state.route.params.id === plId) goRoot('library');
    else if (state.route.name === 'library') renderRoute(true);
  }

  /* ---------- markup helpers ---------- */
  function art(it, cls, ic, size) {
    const img = it && it.thumb ? `<img src="${esc(it.thumb)}" alt="" loading="lazy" decoding="async" referrerpolicy="no-referrer" onerror="this.remove()">` : '';
    return `<span class="${cls} art"><span class="ph">${icon(ic || kindIcon(it && it.kind), size || 28)}</span>${img}</span>`;
  }
  function cardHTML(it, key, idx) {
    const isSong = it.kind === 'song';
    return `<button class="card${it.kind === 'artist' ? ' card-round' : ''}${it.kind === 'custom' ? ' card-pl' : ''}" type="button" data-card data-ctx="${key}" data-idx="${idx}"${isSong ? ` data-song-id="${esc(it.id)}"` : ''}>
      <span class="card-art art"><span class="ph">${icon(kindIcon(it.kind), 40)}</span>${it.thumb ? `<img src="${esc(it.thumb)}" alt="" loading="lazy" decoding="async" referrerpolicy="no-referrer" onerror="this.remove()">` : ''}${isSong ? `<span class="card-play">${icon('play_arrow', 22)}${icon('graphic_eq', 22)}</span>` : ''}</span>
      <span class="card-title">${esc(it.title)}</span>
      <span class="card-sub">${esc(it.subtitle || '')}</span>
    </button>`;
  }
  function rowHTML(it, key, idx, opts) {
    const liked = isLiked(it.id);
    const removePl = opts && opts.removePl;
    const action = removePl
      ? `<button class="icon-btn row-add" type="button" data-remove-pl="${esc(removePl)}" data-song-id="${esc(it.id)}" aria-label="${esc(t('pl.remove'))}" title="${esc(t('pl.remove'))}">${icon('close', 20)}</button>`
      : `<button class="icon-btn row-add" type="button" data-add-pl="${esc(it.id)}" aria-label="${esc(t('pl.add'))}" title="${esc(t('pl.add'))}">${icon('playlist_add', 20)}</button>`;
    return `<div class="row" role="button" tabindex="0" data-row data-ctx="${key}" data-idx="${idx}" data-id="${esc(it.id)}">
      <span class="row-index"><i>${idx + 1}</i><span class="bars" aria-hidden="true"><i></i><i></i><i></i></span></span>
      ${art(it, 'row-art', 'music_note', 20)}
      <span class="row-main"><span class="row-title">${esc(it.title)}${it.explicit ? '<span class="tag-ex">E</span>' : ''}</span><span class="row-sub">${esc(it.subtitle || it.artist || '')}</span></span>
      <span class="row-dur">${esc(it.duration || '')}</span>
      ${dlButtonHTML(it.id)}
      <button class="icon-btn row-like${liked ? ' is-liked' : ''}" type="button" data-like="${esc(it.id)}" aria-label="${esc(t('player.like'))}" aria-pressed="${liked}">${icon(liked ? 'favorite_filled' : 'favorite', 20)}</button>
      ${action}
    </div>`;
  }
  function stateHTML(ic, title, text, btn) {
    return `<div class="state"><span class="state-icon">${icon(ic, 28)}</span><div class="state-title">${esc(title)}</div>${text ? `<p class="state-text">${esc(text)}</p>` : ''}${btn ? `<button class="btn-tonal" type="button" data-act="${btn.act}">${icon(btn.icon || 'refresh', 20)}<span>${esc(btn.label)}</span></button>` : ''}</div>`;
  }
  function shelfHTML(title, inner, extra) {
    return `<section class="shelf"><div class="shelf-head"><h3 class="shelf-title">${esc(title)}</h3>${extra || ''}</div>${inner}</section>`;
  }
  function stripHTML(items) {
    const key = reg(items);
    return `<div class="strip">${items.map((it, i) => cardHTML(it, key, i)).join('')}</div>`;
  }
  function gridHTML(items) {
    const key = reg(items);
    return `<div class="grid">${items.map((it, i) => cardHTML(it, key, i)).join('')}</div>`;
  }
  function rowsHTML(items, opts) {
    const key = reg(items);
    return `<div class="rows numbered">${items.map((it, i) => rowHTML(it, key, i, opts)).join('')}</div>`;
  }
  function skeletonShelves(n) {
    let out = '';
    for (let i = 0; i < n; i++) {
      out += `<div class="sk-title skel"></div><div class="sk-strip">${'<div class="sk-card"><div class="sk-card-art skel"></div><div class="sk-line skel"></div><div class="sk-line skel" style="width:60%"></div></div>'.repeat(5)}</div>`;
    }
    return out;
  }
  function skeletonRows(n) {
    let out = '';
    for (let i = 0; i < n; i++) out += '<div class="sk-row"><div class="sk-art skel"></div><div class="sk-lines"><div class="sk-line skel"></div><div class="sk-line skel"></div></div></div>';
    return out;
  }

  /* ---------- router ---------- */
  const views = {};
  let navSeq = 0, lastNavDepth = 0;

  function go(name, params = {}, replace) {
    const cur = state.route;
    if (!replace && (cur.name !== name || JSON.stringify(cur.params) !== JSON.stringify(params))) {
      state.stack.push({ name: cur.name, params: cur.params });
      if (state.stack.length > 40) state.stack.shift();
    }
    state.route = { name, params };
    renderRoute();
  }
  function goRoot(name) {
    if (state.route.name === name) { state.stack = []; syncChrome(); return; }
    state.stack = [];
    state.route = { name, params: {} };
    renderRoute();
  }
  function back() {
    const prev = state.stack.pop();
    if (!prev) return;
    state.route = prev;
    renderRoute();
  }
  async function renderRoute(keepScroll) {
    const seq = ++navSeq;
    const view = $('#view');
    const name = state.route.name;
    const depth = state.stack.length;
    const dir = depth > lastNavDepth ? 'forward' : depth < lastNavDepth ? 'back' : 'flat';
    lastNavDepth = depth;
    syncChrome();
    if (!keepScroll) {
      view.scrollTop = 0;
      view.classList.remove('view-enter', 'view-enter-forward', 'view-enter-back');
      void view.offsetWidth;
      view.classList.add('view-enter');
      if (dir === 'forward') view.classList.add('view-enter-forward');
      else if (dir === 'back') view.classList.add('view-enter-back');
    }
    const fn = views[name] || views.home;
    try { await fn(view, state.route.params, seq); } catch (e) { if (seq === navSeq) view.innerHTML = stateHTML('cloud_off', t('err.title'), t('err.network'), { act: 'reload', label: t('action.retry') }); }
  }
  function syncChrome() {
    const r = state.route;
    let title = t('nav.' + r.name);
    if (r.name === 'collection') title = r.params.title || t('kind.' + (r.params.kind || 'playlist'));
    if (r.name === 'artist') title = r.params.name || t('kind.artist');
    const el = $('#viewTitle');
    if (el && el.textContent !== title) {
      el.textContent = title;
      el.classList.remove('title-enter');
      void el.offsetWidth;
      el.classList.add('title-enter');
    }
    const bb = $('#backBtn');
    if (bb) bb.hidden = state.stack.length === 0;
    $$('.rail-dest').forEach((b) => { if (b.dataset.nav === r.name) b.setAttribute('aria-current', 'page'); else b.removeAttribute('aria-current'); });
  }

  /* ---------- audio player ---------- */
  const audio = new Audio();
  audio.preload = 'auto';
  let loadSeq = 0, retryTimer = 0, loadWatchdog = 0, retryStep = 0, attemptDead = false, lastVol = 0.8;
  /* Recovery plan when a resolved stream fails to start: re-resolve with a
     fresh URL, try again, then fall back to the automatic-quality stream.
     Short backoff gives transient network errors a moment to clear before
     the user ever sees a playback error. */
  const PLAY_RETRY_PLAN = [
    { delay: 400, fallback: false },
    { delay: 1000, fallback: false },
    { delay: 650, fallback: true },
    { delay: 1500, fallback: true },
  ];
  const LOAD_WATCHDOG_MS = 16000;
  function clearLoadTimers() {
    if (retryTimer) { clearTimeout(retryTimer); retryTimer = 0; }
    if (loadWatchdog) { clearTimeout(loadWatchdog); loadWatchdog = 0; }
  }

  function parseDur(s) {
    const p = String(s || '').split(':').map(Number);
    if (!p.length || p.some((n) => isNaN(n))) return 0;
    return p.reduce((a, n) => a * 60 + n, 0);
  }
  function fmtTime(sec) {
    sec = !isFinite(sec) || sec < 0 ? 0 : Math.floor(sec);
    const m = Math.floor(sec / 60), s = sec % 60;
    return m + ':' + (s < 10 ? '0' : '') + s;
  }

  function playFrom(items, idx) {
    const clicked = items && items[idx];
    if (!clicked) return;
    const list = items.filter((it) => it && it.kind === 'song' && it.id);
    const at = list.indexOf(clicked);
    if (at < 0) return;
    state.queue = list.slice();
    state.index = at;
    loadCurrent();
  }
  function playList(items) {
    const list = (items || []).filter((it) => it && it.kind === 'song' && it.id);
    if (!list.length) return;
    state.queue = list.slice();
    state.index = 0;
    loadCurrent();
  }
  function shuffleList(items) {
    const list = (items || []).filter((it) => it && it.kind === 'song' && it.id);
    if (!list.length) return;
    state.shuffle = true;
    state.queue = list.slice();
    state.index = Math.floor(Math.random() * list.length);
    loadCurrent();
  }

  function loadCurrent(fresh) {
    clearLoadTimers();
    retryStep = 0;
    attemptDead = false;
    return startLoad(!!fresh);
  }
  /* fresh=true throws away the cached stream URL and asks the backend to
     resolve the track again. fallback=true requests the automatic-quality
     stream, used when the user's selected bitrate cannot be decoded. */
  async function startLoad(fresh, fallback) {
    clearLoadTimers();
    const item = state.queue[state.index];
    if (!item) return;
    state.current = item;
    state.time = 0;
    state.duration = parseDur(item.duration);
    state.loading = true;
    attemptDead = false;
    loadLyrics(item);
    syncPlayer(); syncRows(); renderQueue();
    const seq = ++loadSeq;
    const A = api();
    if (!A) { state.loading = false; syncPlayer(); return; }
    try {
      const url = fallback && A.ResolveFallback ? await A.ResolveFallback(item.id)
        : (fresh && A.ResolveFresh ? await A.ResolveFresh(item.id) : await A.Resolve(item.id));
      if (seq !== loadSeq) return;
      if (!url) throw new Error('no url');
      if (fresh || fallback) { try { audio.pause(); } catch (err) {} }
      audio.src = url;
      audio.volume = clamp01(state.settings.volume);
      loadWatchdog = setTimeout(() => {
        loadWatchdog = 0;
        if (seq === loadSeq) handleLoadFailure(seq);
      }, LOAD_WATCHDOG_MS);
      await audio.play();
      if (seq !== loadSeq) return;
      clearLoadTimers();
      state.loading = false; state.playing = true;
      state.time = 0;
      retryStep = 0;
      syncPlayer(); syncRows();
      markRecent(item);
      ensureQueue();
    } catch (e) {
      if (seq !== loadSeq) return;
      handleLoadFailure(seq);
    }
  }
  /* Wait until the current audio source exposes metadata so a seek sticks.
     Mobile's bridged audio element has no numeric readyState, so it resolves
     immediately there and the post-play alignment handles the position. */
  function waitAudioSeekable(ms) {
    return new Promise((resolve) => {
      if (typeof audio.readyState !== 'number' || audio.readyState >= 1) { resolve(); return; }
      let done = false;
      const finish = () => {
        if (done) return;
        done = true;
        clearTimeout(timer);
        audio.removeEventListener('loadedmetadata', finish);
        audio.removeEventListener('canplay', finish);
        resolve();
      };
      const timer = setTimeout(finish, ms);
      audio.addEventListener('loadedmetadata', finish);
      audio.addEventListener('canplay', finish);
    });
  }
  /* Races a promise against a timeout so a stalled network call can be retried
     instead of leaving the New Year start hanging indefinitely. */
  function specialTimeout(promise, ms, label) {
    return new Promise((resolve, reject) => {
      let done = false;
      const timer = setTimeout(() => {
        if (done) return;
        done = true;
        reject(new Error(label || 'timeout'));
      }, ms);
      Promise.resolve(promise).then((v) => {
        if (done) return;
        done = true;
        clearTimeout(timer);
        resolve(v);
      }, (e) => {
        if (done) return;
        done = true;
        clearTimeout(timer);
        reject(e);
      });
    });
  }
  function specialSleep(ms) { return new Promise((r) => setTimeout(r, Math.max(0, ms))); }
  function specialDuration(item) {
    const a = Number(audio.duration);
    if (isFinite(a) && a > 0) return a;
    return parseDur(item && item.duration);
  }
  /* Plays a single track so its position tracks the New Year timeline: at
     startAtMs the song is at 0s and at midnight it reaches offsetSec. Loading
     starts early; if the stream starts late for any reason (slow internet,
     buffering, failed attempt) the position is advanced by the exact lateness
     so the chosen second still lands on midnight and playback never drifts
     behind schedule. Failed/slow attempts are retried until 90s after midnight. */
  async function playSpecial(item, startAtMs, offsetSec) {
    if (!item || !item.id) return false;
    const A = api();
    if (!A) return false;
    clearLoadTimers();
    retryStep = 0; attemptDead = false;
    const seq = ++loadSeq;
    state.queue = [item];
    state.index = 0;
    state.shuffle = false;
    state.repeat = 'off';
    state.current = item;
    state.time = 0;
    state.duration = parseDur(item.duration);
    state.loading = true;
    state.playing = false;
    loadLyrics(item);
    syncPlayer(); syncRows(); renderQueue();
    const offset = Math.max(0, Number(offsetSec) || 0);
    const midnight = startAtMs + offset * 1000;
    const deadline = midnight + 90000;
    const posAt = () => {
      const p = (Date.now() - startAtMs) / 1000;
      if (p <= 0) return 0;
      const dur = specialDuration(item);
      if (dur > 0.5) return Math.max(0, Math.min(p, dur - 0.5));
      return p;
    };
    const resolveSpecial = async () => {
      let url = null;
      try { url = await specialTimeout(A.Resolve(item.id), 6000, 'resolve timeout'); } catch (e1) { /* fallbacks below */ }
      if (!url && A.ResolveFresh) { try { url = await specialTimeout(A.ResolveFresh(item.id), 6000, 'resolve fresh timeout'); } catch (e2) { /* ignore */ } }
      if (!url && A.ResolveFallback) { try { url = await specialTimeout(A.ResolveFallback(item.id), 6000, 'resolve fallback timeout'); } catch (e3) { /* ignore */ } }
      return url;
    };
    let attempt = 0;
    while (seq === loadSeq && Date.now() <= deadline) {
      attempt++;
      try {
        if (attempt > 1) {
          state.loading = true; state.playing = false;
          syncPlayer(); syncRows();
        }
        const url = await resolveSpecial();
        if (seq !== loadSeq) return false;
        if (!url) throw new Error('no url');
        try { audio.pause(); } catch (e) { /* ignore */ }
        audio.src = url;
        audio.volume = clamp01(state.settings.volume);
        await waitAudioSeekable(5000);
        if (seq !== loadSeq) return false;
        const wait = startAtMs - Date.now();
        if (wait > 0) await specialSleep(wait);
        if (seq !== loadSeq) return false;
        /* Wall-clock position: before midnight this comes out of the leading
           part of the song (reaching offsetSec at 00:00); after midnight it
           adds the lateness so the song catches up to the timeline. */
        try { audio.currentTime = posAt(); } catch (e) { /* seek after play */ }
        await specialTimeout(audio.play(), 30000, 'play timeout');
        if (seq !== loadSeq) return false;
        const align = () => {
          if (seq !== loadSeq) return;
          const want = posAt();
          const cur = Number(audio.currentTime) || 0;
          if (Math.abs(cur - want) > 0.2) {
            try { audio.currentTime = want; } catch (e) { /* ignore */ }
          }
        };
        align();
        setTimeout(align, 350);
        setTimeout(align, 1200);
        clearLoadTimers();
        state.loading = false; state.playing = true;
        state.time = posAt();
        retryStep = 0;
        syncPlayer(); syncRows();
        markRecent(item);
        ensureQueue();
        return true;
      } catch (e) {
        if (seq !== loadSeq) return false;
        if (Date.now() > deadline) break;
        try { audio.pause(); } catch (e2) { /* ignore */ }
        await specialSleep(Math.min(2500, 600 * attempt));
      }
    }
    if (seq === loadSeq) {
      try { audio.pause(); } catch (e) { /* ignore */ }
      state.loading = false; state.playing = false;
      syncPlayer(); syncRows();
    }
    return false;
  }
  function handleLoadFailure(seq) {
    if (seq !== loadSeq || attemptDead) return;
    attemptDead = true;
    clearLoadTimers();
    if (!state.current) return;
    try { audio.pause(); } catch (e) {}
    schedulePlayRetry();
  }
  function schedulePlayRetry() {
    const A = api();
    if (!A || !state.current || retryStep >= PLAY_RETRY_PLAN.length) { failPlayback(); return; }
    const step = PLAY_RETRY_PLAN[retryStep++];
    const useFallback = !!step.fallback && typeof A.ResolveFallback === 'function';
    const seq = loadSeq;
    state.loading = true;
    state.playing = false;
    syncPlayer(); syncRows();
    clearLoadTimers();
    retryTimer = setTimeout(() => {
      retryTimer = 0;
      if (seq !== loadSeq) return;
      startLoad(true, useFallback);
    }, step.delay);
  }
  function failPlayback() {
    clearLoadTimers();
    state.loading = false; state.playing = false;
    syncPlayer(); syncRows();
    toast(t('toast.playError'));
  }
  async function markRecent(item) {
    const A = api(); if (!A) return;
    try {
      const res = await A.AddRecent(item);
      if (Array.isArray(res)) { state.settings.recent = res; saveSettings(); if (state.route.name === 'library') renderRoute(true); }
    } catch (e) { /* non-critical */ }
  }
  async function ensureQueue() {
    /* The queue is the list the user started: when the last track ends we
       loop back to the first one instead of appending radio suggestions. */
  }
  async function extendAndPlay() {
    const cur = state.current;
    if (!cur) return;
    const A = api(); if (!A) { state.playing = false; syncPlayer(); return; }
    state.extending = true;
    try {
      const res = await A.Next(cur.id);
      const have = new Set(state.queue.map((x) => x.id));
      const add = (res || []).filter((it) => it && it.kind === 'song' && it.id && !have.has(it.id));
      if (add.length) state.queue = state.queue.concat(add);
      state.extending = false;
      if (state.index + 1 < state.queue.length) { state.index++; loadCurrent(); renderQueue(); }
      else { state.playing = false; syncPlayer(); }
    } catch (e) { state.extending = false; state.playing = false; syncPlayer(); }
  }
  function next(auto) {
    if (!state.queue.length) return;
    if (state.shuffle && state.queue.length > 1) {
      let i = state.index;
      for (let n = 0; n < 10 && i === state.index; n++) i = Math.floor(Math.random() * state.queue.length);
      state.index = i;
      loadCurrent();
      return;
    }
    if (state.index + 1 < state.queue.length) { state.index++; loadCurrent(); return; }
    state.index = 0;
    loadCurrent();
  }
  function prev() {
    if (!state.queue.length) return;
    if (audio.currentTime > 3 || state.index <= 0) { audio.currentTime = 0; return; }
    state.index--;
    loadCurrent();
  }
  function togglePlay() {
    if (!state.current || state.loading) return;
    if (audio.error || attemptDead) { loadCurrent(true); return; }
    if (!audio.src) { loadCurrent(); return; }
    if (audio.paused) audio.play().catch(() => { if (audio.error) handleLoadFailure(loadSeq); }); else audio.pause();
  }
  function cycleRepeat() {
    state.repeat = state.repeat === 'off' ? 'all' : state.repeat === 'all' ? 'one' : 'off';
    syncPlayer();
  }

  audio.addEventListener('play', () => { state.playing = true; syncPlayer(); syncRows(); lyricsKick(); });
  audio.addEventListener('pause', () => { state.playing = false; syncPlayer(); syncRows(); });
  audio.addEventListener('timeupdate', () => { if (!seekSlider.dragging) { state.time = audio.currentTime || 0; syncSeek(); } syncLyrics(); });
  audio.addEventListener('seeked', () => syncLyrics(null, true));
  audio.addEventListener('durationchange', () => { state.duration = isFinite(audio.duration) && audio.duration > 0 ? audio.duration : parseDur(state.current && state.current.duration); syncSeek(); });
  audio.addEventListener('ended', () => {
    if (state.repeat === 'one') { audio.currentTime = 0; audio.play().catch(() => {}); return; }
    next(true);
  });
  audio.addEventListener('error', () => {
    if (!state.current || !audio.error) return;
    handleLoadFailure(loadSeq);
  });

  /* ---------- player UI ---------- */
  let seekSlider = null, volSlider = null;

  function setSlider(el, ratio) {
    const r = clamp01(ratio);
    el.style.setProperty('--val', (r * 100).toFixed(2) + '%');
    el.setAttribute('aria-valuenow', String(Math.round(r * 100)));
  }
  function bindSlider(el, onChange, onCommit) {
    let dragging = false;
    const ratioOf = (e) => { const r = el.getBoundingClientRect(); return clamp01((e.clientX - r.left) / Math.max(1, r.width)); };
    el.addEventListener('pointerdown', (e) => {
      if (e.button !== 0) return;
      dragging = true; el.classList.add('is-dragging');
      try { el.setPointerCapture(e.pointerId); } catch (err) {}
      const v = ratioOf(e); setSlider(el, v); onChange(v);
    });
    el.addEventListener('pointermove', (e) => { if (!dragging) return; const v = ratioOf(e); setSlider(el, v); onChange(v); });
    const end = (e) => {
      if (!dragging) return;
      dragging = false; el.classList.remove('is-dragging');
      const v = ratioOf(e); setSlider(el, v); onChange(v);
      if (onCommit) onCommit(v);
    };
    el.addEventListener('pointerup', end);
    el.addEventListener('pointercancel', () => { dragging = false; el.classList.remove('is-dragging'); });
    el.addEventListener('keydown', (e) => {
      const cur = parseFloat(el.getAttribute('aria-valuenow') || '0') / 100;
      let v = cur;
      if (e.key === 'ArrowRight' || e.key === 'ArrowUp') v = Math.min(1, cur + 0.05);
      else if (e.key === 'ArrowLeft' || e.key === 'ArrowDown') v = Math.max(0, cur - 0.05);
      else if (e.key === 'Home') v = 0;
      else if (e.key === 'End') v = 1;
      else return;
      e.preventDefault(); setSlider(el, v); onChange(v); if (onCommit) onCommit(v);
    });
    return { get dragging() { return dragging; } };
  }

  function syncSeek() {
    const d = state.duration || 0;
    setSlider($('#plSeek'), d > 0 ? state.time / d : 0);
    $('#plCur').textContent = fmtTime(state.time);
    $('#plDur').textContent = d > 0 ? fmtTime(d) : (state.current && state.current.duration) || '0:00';
  }
  function syncVolumeUi() {
    const v = clamp01(state.settings.volume);
    if (volSlider) setSlider($('#plVol'), v);
    const sv = $('#setVol'); if (sv) setSlider(sv, v);
    const btn = $('#plVolBtn');
    if (btn) btn.innerHTML = icon(v === 0 ? 'volume_off' : v < 0.5 ? 'volume_down' : 'volume_up', 22);
  }
  let playerArtKey = null;
  function syncPlayer() {
    const c = state.current;
    const art = $('#plArt');
    const artKey = c ? ((c.id || '') + '|' + (c.thumb || '')) : '';
    if (artKey !== playerArtKey) {
      playerArtKey = artKey;
      if (c) {
        art.innerHTML = `<span class="ph">${icon('music_note', 24)}</span>` + (c.thumb ? `<img src="${esc(c.thumb)}" alt="" referrerpolicy="no-referrer" onerror="this.remove()">` : '');
      } else {
        art.innerHTML = `<span class="ph">${icon('music_note', 24)}</span>`;
      }
      const meta = $('.pl-meta');
      if (meta) { meta.classList.remove('is-switching'); void meta.offsetWidth; meta.classList.add('is-switching'); }
    }
    if (c) {
      $('#plTitle').textContent = c.title || '';
      $('#plSub').textContent = c.artist || c.subtitle || '';
    } else {
      $('#plTitle').textContent = t('player.nothing');
      $('#plSub').textContent = t('player.hint');
    }
    const like = $('#plLike');
    const liked = !!(c && isLiked(c.id));
    like.innerHTML = icon(liked ? 'favorite_filled' : 'favorite', 22);
    like.classList.toggle('is-active', liked);
    like.setAttribute('aria-pressed', String(liked));
    like.disabled = !c;

    const play = $('#plPlay');
    play.innerHTML = state.loading ? icon('progress_activity', 26) : icon(state.playing ? 'pause' : 'play_arrow', 26);
    play.classList.toggle('is-loading', state.loading);
    play.setAttribute('aria-label', state.playing ? t('player.pause') : t('player.play'));
    play.disabled = !c;

    $('#plPrev').disabled = !c;
    $('#plNext').disabled = !c && !state.queue.length;
    $('#plShuffle').classList.toggle('is-active', state.shuffle);
    $('#plShuffle').setAttribute('aria-pressed', String(state.shuffle));
    const rep = $('#plRepeat');
    rep.innerHTML = icon(state.repeat === 'one' ? 'repeat_one' : 'repeat', 22);
    rep.classList.toggle('is-active', state.repeat !== 'off');
    rep.setAttribute('aria-pressed', String(state.repeat !== 'off'));
    document.body.classList.toggle('is-paused', !state.playing);
    syncSeek();
    syncVolumeUi();
  }
  function syncRows() {
    const cur = state.current;
    $$('.row[data-id]').forEach((r) => r.classList.toggle('is-playing', !!cur && r.dataset.id === cur.id));
    $$('.card[data-song-id]').forEach((c) => c.classList.toggle('is-playing', !!cur && c.dataset.songId === cur.id));
  }
  function syncLikes() {
    $$('[data-like]').forEach((b) => {
      const on = isLiked(b.dataset.like);
      b.classList.toggle('is-liked', on);
      b.setAttribute('aria-pressed', String(on));
      b.innerHTML = icon(on ? 'favorite_filled' : 'favorite', 20);
    });
  }
  function syncSaved() {
    $$('[data-save-pl]').forEach((b) => {
      const on = isSaved(b.dataset.savePl);
      b.classList.toggle('is-saved', on);
      b.setAttribute('aria-pressed', String(on));
      b.innerHTML = icon(on ? 'bookmark' : 'bookmark_border', 22);
      const label = on ? t('col.saved') : t('col.save');
      b.setAttribute('aria-label', label); b.title = label;
    });
  }
  function toggleLike(item) {
    const A = api(); if (!A || !item) return;
    A.ToggleLike(item).then((res) => {
      state.settings.liked = Array.isArray(res) ? res : [];
      toast(isLiked(item.id) ? t('toast.liked') : t('toast.unliked'));
      syncLikes(); syncPlayer(); saveSettings();
    }).catch(() => toast(t('toast.saveError')));
  }
  function toggleSaved(item) {
    const A = api(); if (!A || !item) return;
    A.ToggleSavedPlaylist(item).then((res) => {
      state.settings.playlists = Array.isArray(res) ? res : [];
      toast(isSaved(item.id) ? t('toast.saved') : t('toast.unsaved'));
      syncSaved(); saveSettings();
      if (state.route.name === 'library') renderRoute(true);
    }).catch(() => toast(t('toast.saveError')));
  }
  function clearRecent() {
    const A = api(); if (!A) return;
    A.ClearRecent().then((res) => {
      state.settings.recent = Array.isArray(res) ? res : [];
      toast(t('toast.recentCleared'));
      saveSettings();
      renderRoute(true);
    }).catch(() => toast(t('toast.saveError')));
  }

  /* ---------- side sheet (queue | lyrics | add to playlist) ---------- */
  let sheetOpen = false, sheetMode = 'queue', pickerSong = null;
  function qRow(it, idx, current) {
    return `<button class="q-row${current ? ' is-current' : ''}" type="button" data-qidx="${idx}">
      ${art(it, 'q-art', 'music_note', 18)}
      <span class="q-main"><span class="q-title">${esc(it.title || '')}</span><span class="q-sub">${esc(it.artist || it.subtitle || '')}</span></span>
      ${current ? '<span class="bars" aria-hidden="true"><i></i><i></i><i></i></span>' : `<span class="q-dur">${esc(it.duration || '')}</span>`}
    </button>`;
  }
  function renderQueue() {
    if (!sheetOpen || sheetMode !== 'queue') return;
    const body = $('#sheetBody');
    const cur = state.current;
    let html = '';
    if (cur) html += `<div class="q-label">${esc(t('queue.now'))}</div>` + qRow(cur, state.index, true);
    const up = state.queue.slice(state.index + 1);
    if (up.length) html += `<div class="q-label">${esc(t('queue.next'))}</div>` + up.map((it, i) => qRow(it, state.index + 1 + i, false)).join('');
    else if (cur) html += `<div class="q-label">${esc(t('queue.next'))}</div><p class="q-empty">${esc(t('queue.radio'))}</p>`;
    body.innerHTML = html || `<p class="q-empty">${esc(t('queue.empty'))}</p>`;
  }
  function syncSheetButtons() {
    const q = $('#plQueueBtn'), l = $('#plLyrics');
    const qOn = sheetOpen && sheetMode === 'queue', lOn = sheetOpen && sheetMode === 'lyrics';
    if (q) { q.classList.toggle('is-active', qOn); q.setAttribute('aria-pressed', String(qOn)); }
    if (l) { l.classList.toggle('is-active', lOn); l.setAttribute('aria-pressed', String(lOn)); }
  }
  function renderPlaylistPicker() {
    if (!sheetOpen || sheetMode !== 'playlist') return;
    const body = $('#sheetBody');
    const song = pickerSong;
    const pls = customPlaylists();
    let html = `<button class="q-row pl-pick-new" type="button" data-act="new-playlist">
      <span class="q-art pl-pick-art">${icon('add', 20)}</span>
      <span class="q-main"><span class="q-title">${esc(t('pl.new'))}</span></span>
    </button>`;
    if (pls.length) {
      html += `<div class="q-label">${esc(t('lib.myPlaylists'))}</div>`;
      html += pls.map((pl) => {
        const has = !!(song && pl.tracks.some((x) => x && x.id === song.id));
        return `<button class="q-row pl-pick" type="button" data-pick-pl="${esc(pl.id)}">
          <span class="q-art pl-pick-art">${icon('playlist_play', 20)}</span>
          <span class="q-main"><span class="q-title">${esc(pl.title)}</span><span class="q-sub">${esc(t('lib.likedSub', { n: pl.tracks.length }))}</span></span>
          <span class="${has ? 'pl-pick-check' : 'pl-pick-add'}">${icon(has ? 'check' : 'add', 20)}</span>
        </button>`;
      }).join('');
    } else {
      html += `<p class="q-empty">${esc(t('lib.myPlaylistsEmpty'))}</p>`;
    }
    body.innerHTML = html;
  }
  function openSheet(mode) {
    mode = mode === 'lyrics' ? 'lyrics' : mode === 'playlist' ? 'playlist' : 'queue';
    const wasOpen = sheetOpen;
    sheetMode = mode;
    sheetOpen = true;
    const sc = $('#scrim'), sh = $('#sheet');
    const title = $('#sheetTitle');
    if (title) title.textContent = t(mode === 'lyrics' ? 'lyrics.title' : mode === 'playlist' ? 'pl.addTitle' : 'queue.title');
    syncSheetButtons();
    if (!wasOpen) {
      sc.hidden = false; sh.hidden = false;
      requestAnimationFrame(() => { sc.classList.add('is-open'); sh.classList.add('is-open'); });
    }
    if (mode === 'lyrics') { renderLyrics(); lyricsKick(); refreshLyricsIfMissing(); }
    else if (mode === 'playlist') renderPlaylistPicker();
    else renderQueue();
  }
  function closeSheet() {
    if (!sheetOpen) return;
    sheetOpen = false;
    const sc = $('#scrim'), sh = $('#sheet');
    sc.classList.remove('is-open'); sh.classList.remove('is-open');
    syncSheetButtons();
    setTimeout(() => { if (!sheetOpen) { sc.hidden = true; sh.hidden = true; } }, 340);
  }

  /* ---------- lyrics (LRCLIB, time-synced) ---------- */
  const lyricsCache = new Map();
  let lyricsToken = 0, lyricsRaf = 0, lyricsScrollHold = 0, lyricsScrollTimer = 0;

  function artistOf(it) {
    if (!it) return '';
    if (it.artist) return it.artist;
    return String(it.subtitle || '').split(' \u2022 ')[0].trim();
  }

  function lyricsReset(item) {
    const L = state.lyrics;
    L.status = 'idle'; L.synced = false; L.instrumental = false;
    L.lines = []; L.plain = ''; L.active = -1; L.source = ''; L.sourceUrl = '';
    L.trackId = item ? item.id : '';
    lyricsScrollHold = 0;
    clearTimeout(lyricsScrollTimer);
  }

  function lyricsApply(res, item) {
    const L = state.lyrics;
    L.trackId = item ? item.id : '';
    L.active = -1;
    L.synced = false; L.instrumental = false; L.lines = []; L.plain = '';
    L.source = res && typeof res.source === 'string' ? res.source : '';
    L.sourceUrl = res && typeof res.sourceUrl === 'string' ? res.sourceUrl : '';
    if (res && res.found && res.synced && Array.isArray(res.lines) && res.lines.length) {
      L.status = 'synced'; L.synced = true;
      L.lines = res.lines.map((l) => {
        const line = { time: Number(l && l.time) || 0, text: String(l && l.text != null ? l.text : '') };
        if (l && Number(l.end) > 0) line.end = Number(l.end);
        if (l && Array.isArray(l.words) && l.words.length) {
          const words = l.words
            .map((w) => ({ time: Number(w && w.time) || 0, text: String(w && w.text != null ? w.text : '') }))
            .filter((w) => w.text.length);
          if (words.length) line.words = words;
        }
        return line;
      });
    } else if (res && res.found && res.instrumental) {
      L.status = 'instrumental'; L.instrumental = true;
    } else if (res && res.found && res.plain) {
      L.status = 'plain'; L.plain = String(res.plain);
    } else {
      L.status = 'none';
    }
    renderLyrics();
    lyricsKick();
  }

  async function loadLyrics(item) {
    const token = ++lyricsToken;
    lyricsReset(item);
    if (!item) { renderLyrics(); return; }
    const hit = lyricsCache.get(item.id);
    if (hit) { lyricsApply(hit, item); return; }
    state.lyrics.status = 'loading';
    renderLyrics();
    const A = api();
    if (!A || !A.Lyrics) { if (token === lyricsToken) { state.lyrics.status = 'none'; renderLyrics(); } return; }
    let res = null;
    try {
      res = await A.Lyrics(item.title || '', artistOf(item), parseDur(item.duration));
    } catch (e) {
      if (token !== lyricsToken || state.current !== item) return;
      state.lyrics.status = 'error';
      renderLyrics();
      return;
    }
    if (token !== lyricsToken || state.current !== item) return;
    /* Only cache real hits: a miss while offline must be retried once the
       connection is back, even when the track itself is downloaded. */
    if (res && typeof res === 'object' && res.found) lyricsCache.set(item.id, res);
    lyricsApply(res, item);
  }

  let lyricsRetryAt = 0;
  function refreshLyricsIfMissing(force) {
    const cur = state.current;
    if (!cur) return;
    if (navigator.onLine === false) return;
    const st = state.lyrics.status;
    if (st === 'loading' || st === 'synced' || st === 'plain' || st === 'instrumental') return;
    if (!force && st !== 'none' && st !== 'error') return;
    const now = Date.now();
    if (!force && now - lyricsRetryAt < 4000) return;
    lyricsRetryAt = now;
    lyricsCache.delete(cur.id);
    loadLyrics(cur);
  }

  function lyricsStateHTML(ic, title, text, btn) {
    return `<div class="lyrics-state"><span class="lyrics-state-icon">${icon(ic, 28)}</span><div class="lyrics-state-title">${esc(title)}</div>${text ? `<p class="lyrics-state-text">${esc(text)}</p>` : ''}${btn ? `<button class="btn-tonal" type="button" data-act="${btn.act}"><span>${esc(btn.label)}</span></button>` : ''}</div>`;
  }

  function lyricLineHTML(ln, cls) {
    const hasWords = !!(ln && Array.isArray(ln.words) && ln.words.length);
    const inner = hasWords
      ? ln.words.map((w) => `<span class="ly-word">${esc(w.text)}</span>`).join('')
      : esc(ln.text);
    return `<button class="${cls}${hasWords ? ' has-words' : ''}" type="button" data-ly-time="${ln.time}">${inner}</button>`;
  }

  function lyricsCreditHTML() {
    const L = state.lyrics;
    let label = '', href = '';
    if (L.source === 'lrc.red') {
      label = 'lrc.red';
      href = /^https?:\/\/(www\.)?lrc\.red(\/|$)/i.test(L.sourceUrl || '') ? L.sourceUrl : 'https://lrc.red';
    } else if (L.source === 'bini') {
      const url = L.sourceUrl || '';
      if (/^https?:\/\/(www\.)?lrc\.red(\/|$)/i.test(url)) { label = 'lrc.red'; href = url; }
      else { label = 'Bini'; href = /^https?:\/\//i.test(url) ? url : 'https://binimum.org'; }
    } else {
      return '';
    }
    return `<div class="lyrics-credit"><span>${esc(t('lyrics.source'))}</span><button class="lyrics-credit-link" type="button" data-open-url="${esc(href)}">${esc(label)}</button></div>`;
  }

  function renderLyrics() {
    if (!sheetOpen || sheetMode !== 'lyrics') return;
    const body = $('#sheetBody');
    if (!body) return;
    const L = state.lyrics, it = state.current;
    let html = '';
    if (it) html += `<div class="lyrics-head"><div class="lyrics-track">${esc(it.title || '')}</div><div class="lyrics-artist">${esc(artistOf(it))}</div></div>`;
    switch (L.status) {
      case 'loading':
        html += `<div class="lyrics-loading" role="status"><span class="lyrics-spin">${icon('progress_activity', 18)}</span><span>${esc(t('lyrics.loading'))}</span></div>`;
        html += `<div class="lyrics-skel" aria-hidden="true">${[78, 56, 86, 64, 72, 50, 82].map((w) => `<div class="skel sk-line" style="width:${w}%"></div>`).join('')}</div>`;
        break;
      case 'synced':
        html += `<div class="lyrics-list" id="lyricsList">${L.lines.map((ln) => lyricLineHTML(ln, 'ly-line')).join('')}</div>${lyricsCreditHTML()}`;
        break;
      case 'plain':
        html += `<p class="lyrics-note">${icon('info', 16)}<span>${esc(t('lyrics.plain'))}</span></p><div class="lyrics-plain">${L.plain.split(/\n\s*\n/).map((st) => `<p>${st.split('\n').map((l) => esc(l)).join('<br>')}</p>`).join('')}</div>${lyricsCreditHTML()}`;
        break;
      case 'instrumental': html += lyricsStateHTML('graphic_eq', t('lyrics.instrumental'), t('lyrics.instrumentalHint')); break;
      case 'error': html += lyricsStateHTML('cloud_off', t('lyrics.error'), t('lyrics.errorHint'), { act: 'retry-lyrics', label: t('action.retry') }); break;
      case 'none': html += lyricsStateHTML('lyrics', t('lyrics.empty'), t('lyrics.emptyHint'), { act: 'retry-lyrics', label: t('action.retry') }); break;
      default: html += lyricsStateHTML('lyrics', t('lyrics.idle'), t('lyrics.idleHint')); break;
    }
    body.innerHTML = html;
    body.scrollTop = 0;
    if (L.status === 'synced') syncLyrics(null, true);
  }

  function lyricsIndexAt(t) {
    const lines = state.lyrics.lines;
    let lo = 0, hi = lines.length - 1, ans = -1;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1;
      if (lines[mid].time <= t + 0.08) { ans = mid; lo = mid + 1; } else hi = mid - 1;
    }
    return ans;
  }

  function lyricsWordIndexAt(ln, t) {
    const words = ln && ln.words;
    if (!words || !words.length) return -1;
    let lo = 0, hi = words.length - 1, ans = -1;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1;
      if (words[mid].time <= t + 0.06) { ans = mid; lo = mid + 1; } else hi = mid - 1;
    }
    return ans;
  }

  function paintLyricWords(el, ln, t) {
    if (!el || !ln || !ln.words || !ln.words.length) return;
    const wi = lyricsWordIndexAt(ln, t);
    const spans = el.children;
    if (el._wordIdx !== wi) {
      el._wordIdx = wi;
      for (let k = 0; k < spans.length; k++) {
        const sung = k <= wi, current = k === wi;
        spans[k].classList.toggle('is-sung', sung);
        spans[k].classList.toggle('is-current', current);
        spans[k].style.setProperty('--wp', sung && !current ? '1' : '0');
      }
    }
    /* Sweep the word being sung (--wp 0..1) so it fills with the vocal. */
    if (wi >= 0 && wi < spans.length) {
      const words = ln.words;
      const w0 = Number(words[wi].time) || 0;
      let w1 = wi + 1 < words.length ? Number(words[wi + 1].time) || 0 : (Number(ln.end) > 0 ? Number(ln.end) : w0 + 0.7);
      if (!(w1 > w0)) w1 = w0 + 0.45;
      const p = Math.max(0, Math.min(1, (t - w0) / (w1 - w0)));
      spans[wi].style.setProperty('--wp', p.toFixed(3));
    }
  }

  function resetLyricWords(el) {
    if (!el || !el.classList || !el.classList.contains('has-words')) return;
    if (el._wordIdx === -1) return;
    el._wordIdx = -1;
    const spans = el.children;
    for (let k = 0; k < spans.length; k++) spans[k].classList.remove('is-sung', 'is-current');
  }

  function syncLyrics(atTime, force) {
    if (!sheetOpen || sheetMode !== 'lyrics' || state.lyrics.status !== 'synced') return;
    const list = $('#lyricsList');
    if (!list) return;
    const tNow = typeof atTime === 'number' && isFinite(atTime) ? atTime : (audio.src ? (audio.currentTime || 0) : (state.time || 0));
    const idx = lyricsIndexAt(tNow);
    const changed = idx !== state.lyrics.active || !!force;
    if (changed) state.lyrics.active = idx;
    const els = list.children;
    if (changed) {
      for (let i = 0; i < els.length; i++) {
        const active = i === idx;
        els[i].classList.toggle('is-active', active);
        els[i].classList.toggle('is-past', i < idx);
        if (!active) resetLyricWords(els[i]);
      }
    }
    if (idx >= 0 && idx < els.length) {
      const activeEl = els[idx];
      paintLyricWords(activeEl, state.lyrics.lines[idx], tNow);
      /* Line-level sweep for lyrics without word timings (--lp 0..1). */
      const lines = state.lyrics.lines;
      const ln = lines[idx];
      const t0 = Number(ln && ln.time) || 0;
      let t1 = idx + 1 < lines.length ? Number(lines[idx + 1].time) || 0 : (Number(ln && ln.end) > 0 ? Number(ln.end) : t0 + 3);
      if (!(t1 > t0)) t1 = t0 + 1.5;
      const lp = Math.max(0, Math.min(1, (tNow - t0) / (t1 - t0)));
      activeEl.style.setProperty('--lp', lp.toFixed(3));
      if (changed && !lyricsScrollHold) lyricsScrollTo(activeEl, force);
    }
  }

  function lyricsScrollTo(el, instant) {
    const body = $('#sheetBody');
    if (!body || !el) return;
    const br = body.getBoundingClientRect(), er = el.getBoundingClientRect();
    const top = body.scrollTop + (er.top - br.top) - (body.clientHeight - er.height) / 2;
    body.scrollTo({ top: Math.max(0, top), behavior: instant ? 'auto' : 'smooth' });
  }

  function lyricsHoldScroll() {
    lyricsScrollHold = 1;
    clearTimeout(lyricsScrollTimer);
    lyricsScrollTimer = setTimeout(() => { lyricsScrollHold = 0; syncLyrics(null, true); }, 3500);
  }

  function lyricsKick() {
    if (lyricsRaf) return;
    if (!sheetOpen || sheetMode !== 'lyrics' || state.lyrics.status !== 'synced' || !state.playing) return;
    lyricsRaf = requestAnimationFrame(lyricsTick);
  }
  function lyricsTick() {
    lyricsRaf = 0;
    if (!sheetOpen || sheetMode !== 'lyrics' || state.lyrics.status !== 'synced' || !state.playing) return;
    syncLyrics();
    lyricsRaf = requestAnimationFrame(lyricsTick);
  }

  function seekLyric(time) {
    if (!isFinite(time)) return;
    if (audio.src && isFinite(audio.duration) && audio.duration > 0) {
      try { audio.currentTime = Math.max(0, Math.min(audio.duration - 0.05, time)); } catch (e) { /* not seekable yet */ }
    }
    state.time = Math.max(0, time);
    syncSeek();
    lyricsScrollHold = 0;
    clearTimeout(lyricsScrollTimer);
    syncLyrics(state.time, true);
  }

  /* ---------- view: home ---------- */
  views.home = async function (root, params, seq) {
    root.innerHTML = `<section class="hero"><p class="hero-eyebrow">&nbsp;</p><h2 class="hero-title skel sk-line" style="height:34px;width:min(340px,70%)"></h2><div class="hero-search skel" style="border:0"></div></section>` + skeletonShelves(3);
    const A = api();
    try {
      const res = await A.Home();
      if (seq !== navSeq) return;
      const sections = ((res && res.sections) || []).filter((s) => s && Array.isArray(s.items) && s.items.length);
      const h = new Date().getHours();
      const greet = h < 6 ? t('home.night') : h < 12 ? t('home.morning') : h < 18 ? t('home.afternoon') : t('home.evening');
      let html = `<section class="hero">
        <p class="hero-eyebrow">${esc(greet)}</p>
        <h2 class="hero-title">${esc(t('home.title'))}</h2>
        <button class="hero-search" type="button" data-act="goto-search">${icon('search', 22)}<span>${esc(t('home.searchPlaceholder'))}</span></button>
      </section>`;
      if (!sections.length) html += stateHTML('search_off', t('home.empty'), t('home.emptyHint'), { act: 'reload', label: t('action.retry') });
      for (const sec of sections) html += shelfHTML(sec.title || '', stripHTML(sec.items.filter(Boolean)));
      root.innerHTML = html;
      syncRows();
    } catch (e) {
      if (seq !== navSeq) return;
      root.innerHTML = stateHTML('cloud_off', t('err.title'), t('err.network'), { act: 'reload', label: t('action.retry') });
    }
  };

  /* ---------- view: search ---------- */
  const srch = { q: '', filter: 'songs', timer: 0, seq: 0, sugSeq: 0 };
  views.search = async function (root, params, seq) {
    const filters = ['songs', 'albums', 'artists', 'playlists'];
    if (params && typeof params.q === 'string' && params.q !== srch.q && params.q !== '') { srch.q = params.q; srch.filter = params.filter || srch.filter; }
    root.innerHTML = `<div class="search-view">
      <div class="search-head">
        <div class="search-bar">${icon('search', 22)}<input id="searchInput" type="text" autocomplete="off" spellcheck="false" placeholder="${esc(t('search.placeholder'))}" aria-label="${esc(t('search.placeholder'))}"><button class="icon-btn search-clear" id="searchClear" type="button" aria-label="${esc(t('action.clear'))}" hidden>${icon('close', 20)}</button></div>
        <div class="suggestions" id="suggestions" role="listbox" hidden></div>
      </div>
      <div class="chips" role="tablist">${filters.map((f) => `<button class="chip" type="button" role="tab" data-filter="${f}" aria-selected="${f === srch.filter}">${esc(t('search.' + f))}</button>`).join('')}</div>
      <div class="linear" id="searchLinear" hidden></div>
      <div class="search-body" id="searchBody"></div>
    </div>`;
    const input = $('#searchInput', root), clear = $('#searchClear', root), body = $('#searchBody', root);
    const linear = $('#searchLinear', root), sugBox = $('#suggestions', root);
    input.value = srch.q;
    const updateClear = () => { clear.hidden = !input.value; };
    updateClear();

    const hideSuggest = () => { clearTimeout(srch.timer); srch.sugSeq++; sugBox.hidden = true; sugBox.innerHTML = ''; };
    const showSuggest = (list) => {
      if (!list.length) { sugBox.hidden = true; sugBox.innerHTML = ''; return; }
      sugBox.innerHTML = list.slice(0, 8).map((s) => `<button class="sug" type="button" role="option" data-sug="${esc(s)}">${icon('search', 20)}<span>${esc(s)}</span></button>`).join('');
      sugBox.hidden = false;
    };
    const renderResults = (items) => {
      if (!items.length) { body.innerHTML = stateHTML('search_off', t('search.none'), t('search.noneText', { q: srch.q.trim() })); return; }
      if (srch.filter === 'songs') {
        const songs = items.filter((i) => i && i.kind === 'song');
        body.innerHTML = songs.length ? rowsHTML(songs) : stateHTML('search_off', t('search.none'), t('search.noneText', { q: srch.q.trim() }));
      } else { const key = reg(items); body.innerHTML = `<div class="grid">${items.map((it, i) => cardHTML(it, key, i)).join('')}</div>`; }
      syncRows(); syncLikes();
    };
    const doSearch = async () => {
      const q = srch.q.trim();
      hideSuggest();
      if (!q) { srch.seq++; linear.hidden = true; body.innerHTML = stateHTML('search', t('search.hintTitle'), t('search.hintText')); return; }
      const my = ++srch.seq;
      linear.hidden = false;
      try {
        const items = (await api().Search(q, srch.filter)) || [];
        if (my !== srch.seq || seq !== navSeq) return;
        linear.hidden = true;
        renderResults(items);
      } catch (e) {
        if (my !== srch.seq || seq !== navSeq) return;
        linear.hidden = true;
        body.innerHTML = stateHTML('cloud_off', t('err.title'), t('err.network'), { act: 'retry', label: t('action.retry') });
      }
    };

    input.addEventListener('input', () => {
      srch.q = input.value;
      updateClear();
      clearTimeout(srch.timer);
      const q = srch.q.trim();
      if (!q) { hideSuggest(); return; }
      srch.timer = setTimeout(async () => {
        const my = ++srch.sugSeq;
        try { const res = (await api().Suggestions(q)) || []; if (my === srch.sugSeq && seq === navSeq) showSuggest(res); } catch (e) { /* ignore */ }
      }, 170);
    });
    input.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') {
        e.preventDefault();
        const active = sugBox.querySelector('.sug.is-active');
        if (active) { input.value = active.dataset.sug; srch.q = input.value; updateClear(); }
        doSearch();
      } else if (e.key === 'Escape') { hideSuggest(); }
      else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        const els = $$('.sug', sugBox);
        if (!els.length) return;
        e.preventDefault();
        let i = els.findIndex((x) => x.classList.contains('is-active'));
        i = e.key === 'ArrowDown' ? (i + 1) % els.length : (i - 1 + els.length) % els.length;
        els.forEach((x, n) => x.classList.toggle('is-active', n === i));
        els[i].scrollIntoView({ block: 'nearest' });
      }
    });
    sugBox.addEventListener('click', (e) => {
      const b = e.target.closest('.sug');
      if (!b) return;
      input.value = b.dataset.sug; srch.q = input.value; updateClear();
      doSearch();
    });
    clear.addEventListener('click', () => {
      input.value = ''; srch.q = ''; updateClear(); hideSuggest(); srch.seq++; linear.hidden = true;
      body.innerHTML = stateHTML('search', t('search.hintTitle'), t('search.hintText'));
      input.focus();
    });
    $$('.chip', root).forEach((chip) => chip.addEventListener('click', () => {
      srch.filter = chip.dataset.filter;
      $$('.chip', root).forEach((c) => c.setAttribute('aria-selected', String(c === chip)));
      if (srch.q.trim()) doSearch(); else input.focus();
    }));

    if (srch.q.trim()) doSearch(); else body.innerHTML = stateHTML('search', t('search.hintTitle'), t('search.hintText'));
    setTimeout(() => { if (seq === navSeq) input.focus(); }, 30);
  };

  /* ---------- view: collection (playlist / album / liked) ---------- */
  views.collection = async function (root, params, seq) {
    if (params.kind === 'liked') { renderLiked(root); return; }
    if (params.kind === 'custom') { renderCustomPlaylist(root, params); return; }
    root.innerHTML = `<div class="detail-head"><span class="detail-art skel"></span><div class="detail-info"><div class="sk-line skel" style="width:70px;margin-bottom:12px"></div><div class="skel sk-line" style="height:32px;width:min(360px,80%);margin-bottom:12px"></div><div class="sk-line skel" style="width:180px;margin-bottom:20px"></div><div class="skel" style="height:40px;width:150px;border-radius:20px"></div></div></div>` + skeletonRows(8);
    try {
      const c = await api().Collection(params.kind, params.id);
      if (seq !== navSeq) return;
      const kind = c.kind || params.kind;
      const tracks = (c.tracks || []).filter((x) => x && x.kind === 'song');
      const key = reg(tracks);
      if (!params.title && c.title) { params.title = c.title; syncChrome(); }
      const plItem = { kind: 'playlist', id: c.id || params.id, title: c.title || params.title || '', subtitle: c.subtitle || params.subtitle || '', thumb: c.thumb || params.thumb || '' };
      const saved = isSaved(plItem.id);
      const saveLabel = saved ? t('col.saved') : t('col.save');
      root.innerHTML = `<section class="detail-head">
        ${art(c, 'detail-art', kindIcon(kind), 56)}
        <div class="detail-info">
          <div class="detail-kind">${esc(t('kind.' + kind))}</div>
          <h2 class="detail-title">${esc(c.title || params.title || '')}</h2>
          ${c.subtitle ? `<p class="detail-sub">${esc(c.subtitle)}</p>` : ''}
          ${c.meta ? `<div class="detail-meta">${esc(c.meta)}</div>` : ''}
          ${c.description ? `<p class="detail-desc">${esc(c.description)}</p>` : ''}
          <div class="detail-actions">
            <button class="btn-filled" type="button" data-act="play-ctx" data-ctx="${key}" ${tracks.length ? '' : 'disabled'}>${icon('play_arrow', 20)}<span>${esc(t('col.play'))}</span></button>
            <button class="btn-tonal" type="button" data-act="shuffle-ctx" data-ctx="${key}" ${tracks.length ? '' : 'disabled'}>${icon('shuffle', 20)}<span>${esc(t('col.shuffle'))}</span></button>
            ${tracks.length ? dlAllHTML(key) : ''}
            ${kind === 'playlist' ? `<button class="icon-btn btn-toggle${saved ? ' is-saved' : ''}" type="button" data-save-pl="${esc(plItem.id)}" data-item-ctx="${reg([plItem])}" aria-pressed="${saved}" aria-label="${esc(saveLabel)}" title="${esc(saveLabel)}">${icon(saved ? 'bookmark' : 'bookmark_border', 22)}</button>` : ''}
          </div>
        </div>
      </section>
      ${tracks.length ? rowsHTML(tracks) : stateHTML('music_note', t('search.none'), '')}`;
      syncRows(); syncLikes(); syncDownloads();
    } catch (e) {
      if (seq !== navSeq) return;
      root.innerHTML = stateHTML('cloud_off', t('err.title'), t('err.network'), { act: 'reload', label: t('action.retry') });
    }
  };

  function renderCustomPlaylist(root, params) {
    const pl = findCustomPlaylist(params.id);
    if (!pl) {
      root.innerHTML = stateHTML('playlist_play', t('pl.notFound'), '', { act: 'goto-library', label: t('nav.library') });
      return;
    }
    if (params.title !== pl.title) { params.title = pl.title; syncChrome(); }
    const tracks = (pl.tracks || []).filter((x) => x && x.kind === 'song' && x.id);
    const key = reg(tracks);
    root.innerHTML = `<section class="detail-head">
      <span class="detail-art liked-art">${icon('playlist_play', 72)}</span>
      <div class="detail-info">
        <div class="detail-kind">${esc(t('kind.playlist'))}</div>
        <h2 class="detail-title">${esc(pl.title)}</h2>
        <p class="detail-sub">${esc(t('lib.likedSub', { n: tracks.length }))}</p>
        <div class="detail-actions">
          <button class="btn-filled" type="button" data-act="play-ctx" data-ctx="${key}" ${tracks.length ? '' : 'disabled'}>${icon('play_arrow', 20)}<span>${esc(t('col.play'))}</span></button>
          <button class="btn-tonal" type="button" data-act="shuffle-ctx" data-ctx="${key}" ${tracks.length ? '' : 'disabled'}>${icon('shuffle', 20)}<span>${esc(t('col.shuffle'))}</span></button>
          ${tracks.length ? dlAllHTML(key) : ''}
          <button class="icon-btn btn-toggle" type="button" data-act="delete-custom-playlist" data-id="${esc(pl.id)}" aria-label="${esc(t('pl.delete'))}" title="${esc(t('pl.delete'))}">${icon('delete', 22)}</button>
        </div>
      </div>
    </section>
    ${tracks.length ? rowsHTML(tracks, { removePl: pl.id }) : stateHTML('playlist_add', t('pl.emptyTitle'), t('pl.emptyHint'))}`;
    syncRows(); syncLikes(); syncDownloads();
  }

  function renderLiked(root) {
    const list = (state.settings.liked || []).filter((x) => x && x.kind === 'song' && x.id);
    const key = reg(list);
    root.innerHTML = `<section class="detail-head">
      <span class="detail-art liked-art">${icon('favorite_filled', 72)}</span>
      <div class="detail-info">
        <div class="detail-kind">${esc(t('kind.liked'))}</div>
        <h2 class="detail-title">${esc(t('lib.liked'))}</h2>
        <p class="detail-sub">${esc(t('lib.likedSub', { n: list.length }))}</p>
        <div class="detail-actions">
          <button class="btn-filled" type="button" data-act="play-ctx" data-ctx="${key}" ${list.length ? '' : 'disabled'}>${icon('play_arrow', 20)}<span>${esc(t('col.play'))}</span></button>
          <button class="btn-tonal" type="button" data-act="shuffle-ctx" data-ctx="${key}" ${list.length ? '' : 'disabled'}>${icon('shuffle', 20)}<span>${esc(t('col.shuffle'))}</span></button>
          ${list.length ? dlAllHTML(key) : ''}
        </div>
      </div>
    </section>
    ${list.length ? rowsHTML(list) : stateHTML('favorite', t('lib.liked'), t('lib.likedEmpty'))}`;
    syncRows(); syncLikes(); syncDownloads();
  }

  /* ---------- view: artist ---------- */
  views.artist = async function (root, params, seq) {
    root.innerHTML = `<div class="artist-head"><span class="artist-art skel"></span><div class="skel sk-line" style="height:30px;width:220px"></div><div class="sk-line skel" style="width:140px"></div></div>` + skeletonRows(6);
    try {
      const a = await api().Artist(params.id);
      if (seq !== navSeq) return;
      if (!params.name && a.name) { params.name = a.name; syncChrome(); }
      const tracks = (a.tracks || []).filter((x) => x && x.kind === 'song');
      const albums = (a.albums || []).filter(Boolean);
      const singles = (a.singles || []).filter(Boolean);
      const tk = reg(tracks);
      let html = `<section class="artist-head">
        ${art(a, 'artist-art', 'person', 56)}
        <div class="artist-info">
          <div class="detail-kind">${esc(t('kind.artist'))}</div>
          <h2 class="artist-name">${esc(a.name || params.name || '')}</h2>
          ${a.subtitle ? `<p class="detail-sub">${esc(a.subtitle)}</p>` : ''}
          ${tracks.length ? `<div class="detail-actions"><button class="btn-filled" type="button" data-act="play-ctx" data-ctx="${tk}">${icon('play_arrow', 20)}<span>${esc(t('col.play'))}</span></button><button class="btn-tonal" type="button" data-act="shuffle-ctx" data-ctx="${tk}">${icon('shuffle', 20)}<span>${esc(t('col.shuffle'))}</span></button>${dlAllHTML(tk)}</div>` : ''}
        </div>
      </section>`;
      if (tracks.length) html += shelfHTML(t('artist.popular'), rowsHTML(tracks));
      if (albums.length) html += shelfHTML(t('artist.albums'), gridHTML(albums));
      if (singles.length) html += shelfHTML(t('artist.singles'), gridHTML(singles));
      if (!tracks.length && !albums.length && !singles.length) html += stateHTML('search_off', t('search.none'), '');
      root.innerHTML = html;
      syncRows(); syncLikes(); syncDownloads();
    } catch (e) {
      if (seq !== navSeq) return;
      root.innerHTML = stateHTML('cloud_off', t('err.title'), t('err.network'), { act: 'reload', label: t('action.retry') });
    }
  };

  /* ---------- view: library ---------- */
  views.library = async function (root, params, seq) {
    const liked = (state.settings.liked || []).filter(Boolean);
    const recent = (state.settings.recent || []).filter(Boolean);
    const pls = (state.settings.playlists || []).filter(Boolean);
    const offline = offlineItems();
    const active = activeDownloads();
    const shelfItems = active.concat(offline.filter((it) => !active.some((a) => a.id === it.id)));
    const shelfNote = active.length ? t('dl.shelfActive', { n: active.length }) : t('dl.shelfHint');
    const myPls = customPlaylists().map((p) => ({ kind: 'custom', id: p.id, title: p.title, subtitle: t('lib.likedSub', { n: (p.tracks || []).length }), thumb: '' }));
    root.innerHTML = `<div class="library">
      <button class="liked-card" type="button" data-act="open-liked">
        <span class="liked-art">${icon('favorite_filled', 30)}</span>
        <span class="liked-text"><span class="liked-title">${esc(t('lib.liked'))}</span><span class="liked-sub">${esc(t('lib.likedSub', { n: liked.length }))}</span></span>
        ${icon('chevron_right', 24)}
      </button>
      ${shelfHTML(t('lib.myPlaylists'), myPls.length ? gridHTML(myPls) : `<p class="empty-line">${esc(t('lib.myPlaylistsEmpty'))}</p>`, `<div class="shelf-actions"><button class="btn-text" type="button" data-act="new-playlist">${icon('add', 18)}<span>${esc(t('lib.newPlaylist'))}</span></button><button class="btn-text" type="button" data-act="import-spotify">${icon('playlist_add', 18)}<span>${esc(t('lib.addFromSpotify'))}</span></button></div>`)}
      ${shelfHTML(t('lib.downloads'), shelfItems.length ? rowsHTML(shelfItems) : `<p class="empty-line">${esc(t('lib.downloadsEmpty'))}</p>`, shelfItems.length ? `<span class="shelf-note">${esc(shelfNote)}</span>` : '')}
      ${shelfHTML(t('lib.recent'), recent.length ? rowsHTML(recent) : `<p class="empty-line">${esc(t('lib.recentEmpty'))}</p>`, recent.length ? `<button class="btn-text" type="button" data-act="clear-recent">${icon('delete', 18)}<span>${esc(t('lib.clearRecent'))}</span></button>` : '')}
      ${shelfHTML(t('lib.playlists'), pls.length ? gridHTML(pls) : `<p class="empty-line">${esc(t('lib.playlistsEmpty'))}</p>`)}
    </div>`;
    syncRows(); syncLikes(); syncDownloads();
  };

  /* ---------- view: settings ---------- */
  const swatchesHTML = (val, label) => `<div class="swatches" role="radiogroup" aria-label="${esc(label)}">${[['bordo', 'accent.bordo'], ['mono', 'accent.mono']].map(([v, k]) => `<button class="swatch" type="button" role="radio" data-accent="${v}" aria-checked="${val === v}"><span class="swatch-dot" data-swatch="${v}" aria-hidden="true"><span class="swatch-check">${icon('check', 16)}</span></span><span>${esc(t(k))}</span></button>`).join('')}</div>`;

  views.settings = async function (root, params, seq) {
    const s = state.settings;
    const seg = (kind, val, opts, label) => `<div class="segmented${kind === 'quality' || kind === 'dlquality' ? ' quality-seg' : ''}" role="radiogroup" aria-label="${esc(label)}" data-seg="${kind}">${opts.map(([v, text]) => `<button type="button" role="radio" data-${kind}="${v}" aria-checked="${val === v}"><span class="seg-check">${icon('check', 18)}</span>${esc(text)}</button>`).join('')}</div>`;
    root.innerHTML = `<div class="settings">
      <h3 class="set-group-title">${esc(t('set.appearance'))}</h3>
      <div class="set-card">
        <div class="set-row">
          <span class="set-row-icon" id="setThemeIcon">${icon(s.theme === 'dark' ? 'dark_mode' : 'light_mode', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.theme'))}</div><div class="set-hint">${esc(t('set.themeHint'))}</div></div>
          ${seg('theme', s.theme, [['dark', t('theme.dark')], ['light', t('theme.light')]], t('set.theme'))}
        </div>
        <div class="set-row">
          <span class="set-row-icon">${icon('palette', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.accent'))}</div><div class="set-hint">${esc(t('set.accentHint'))}</div></div>
          ${swatchesHTML(s.accent, t('set.accent'))}
        </div>
        <div class="set-row">
          <span class="set-row-icon">${icon('ac_unit', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.snow'))}</div><div class="set-hint">${esc(t('set.snowHint'))}</div></div>
          <button class="switch" type="button" role="switch" data-switch="snow" aria-checked="${!!s.snow}" aria-label="${esc(t('set.snow'))}"><span class="switch-thumb"></span></button>
        </div>
      </div>
      <h3 class="set-group-title">${esc(t('set.language'))}</h3>
      <div class="set-card">
        <div class="set-row">
          <span class="set-row-icon">${icon('translate', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('ob.lang'))}</div><div class="set-hint">${esc(t('set.languageHint'))}</div></div>
          ${seg('lang', s.lang, [['tr', 'Türkçe'], ['en', 'English']], t('ob.lang'))}
        </div>
      </div>
      <h3 class="set-group-title">${esc(t('set.playback'))}</h3>
      <div class="set-card">
        <div class="set-row">
          <span class="set-row-icon">${icon('graphic_eq', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.audioQuality'))}</div><div class="set-hint">${esc(t('set.audioQualityHint'))}</div></div>
          ${seg('quality', normalizeQuality(s.audioKbps), [[0, t('quality.auto')], [48, '48 kbps'], [64, '64 kbps'], [128, '128 kbps'], [160, '160 kbps']], t('set.audioQuality'))}
        </div>
        <div class="set-row">
          <span class="set-row-icon">${icon('download', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.downloadQuality'))}</div><div class="set-hint">${esc(t('set.downloadQualityHint'))}</div></div>
          ${seg('dlquality', normalizeQuality(s.downloadKbps), [[0, t('quality.auto')], [48, '48 kbps'], [64, '64 kbps'], [128, '128 kbps'], [160, '160 kbps']], t('set.downloadQuality'))}
        </div>
        <div class="set-row">
          <span class="set-row-icon">${icon('volume_up', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.volume'))}</div><div class="set-hint">${esc(t('set.volumeHint'))}</div></div>
          <div class="slider set-vol" id="setVol" role="slider" tabindex="0" aria-label="${esc(t('set.volume'))}" aria-valuemin="0" aria-valuemax="100" aria-valuenow="0"><div class="slider-track"><div class="slider-fill"></div><div class="slider-thumb"></div></div></div>
        </div>
      </div>
      <h3 class="set-group-title">${esc(t('set.backup'))}</h3>
      <div class="set-card">
        <button class="set-row" type="button" data-act="export-state">
          <span class="set-row-icon">${icon('download', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.export'))}</div><div class="set-hint">${esc(t('set.exportHint'))}</div></div>
          ${icon('chevron_right', 22)}
        </button>
        <button class="set-row" type="button" data-act="import-state">
          <span class="set-row-icon">${icon('upload', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.import'))}</div><div class="set-hint">${esc(t('set.importHint'))}</div></div>
          ${icon('chevron_right', 22)}
        </button>
      </div>
      <h3 class="set-group-title">${esc(t('set.storage'))}</h3>
      <div class="set-card">
        <button class="set-row" type="button" data-act="clear-cache">
          <span class="set-row-icon is-danger">${icon('delete_forever', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.clearCache'))}</div><div class="set-hint">${esc(t('set.clearCacheHint'))}</div></div>
          ${icon('chevron_right', 22)}
        </button>
      </div>
      <h3 class="set-group-title">${esc(t('set.about'))}</h3>
      <div class="set-card">
        <button class="set-row clickable" type="button" data-act="open-site">
          <span class="set-row-icon">${icon('open_in_new', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.site'))}</div><div class="set-hint">${esc(t('set.siteHint'))}</div></div>
          ${icon('chevron_right', 22)}
        </button>
        <button class="set-row" type="button" data-act="check-updates">
          <span class="set-row-icon">${icon('refresh', 22)}</span>
          <div class="set-row-text"><div class="set-label">${esc(t('set.checkUpdates'))}</div><div class="set-hint">${esc(t('set.checkUpdatesHint', { v: state.version }))}</div></div>
          <span class="set-value" id="setUpdateStatus">${esc(updateStatusText())}</span>
        </button>
      </div>
    </div>`;
    const vol = $('#setVol', root);
    setSlider(vol, state.settings.volume);
    bindSlider(vol, (v) => { state.settings.volume = v; audio.volume = v; syncVolumeUi(); }, () => saveSettings());
  };

  /* ---------- onboarding (first-run preference setup) ---------- */
  let onboardingOpen = false, finishingOb = false, entered = false, enterTimer = 0;

  function syncObControls() {
    const s = state.settings;
    $$('#onboarding [data-theme-opt]').forEach((b) => b.setAttribute('aria-checked', String(b.dataset.themeOpt === s.theme)));
    $$('#onboarding [data-lang]').forEach((b) => b.setAttribute('aria-checked', String(b.dataset.lang === s.lang)));
    $$('#onboarding button[data-accent]').forEach((b) => b.setAttribute('aria-checked', String(b.dataset.accent === s.accent)));
    $$('[data-switch="snow"]').forEach((b) => b.setAttribute('aria-checked', String(!!s.snow)));
  }

  function mountHome() {
    if (entered) return;
    entered = true;
    state.route = { name: 'home', params: {} };
    state.stack = [];
    renderRoute();
  }

  function enterApp() {
    const shell = $('#shell');
    shell.hidden = false;
    shell.classList.remove('is-entering');
    void shell.offsetWidth;
    shell.classList.add('is-entering');
    clearTimeout(enterTimer);
    enterTimer = setTimeout(() => shell.classList.remove('is-entering'), 900);
    mountHome();
    syncPlayer();
  }

  function showOnboarding() {
    onboardingOpen = true;
    const root = $('#onboarding');
    const shell = $('#shell');
    shell.hidden = false;           /* the real app sits blurred behind the scrim */
    mountHome();                    /* home loads in the background while the sheet animates in */
    syncObControls();
    root.hidden = false;
    requestAnimationFrame(() => requestAnimationFrame(() => root.classList.add('is-open')));
  }

  async function finishOnboarding() {
    if (finishingOb) return;
    finishingOb = true;
    const root = $('#onboarding');
    state.settings.onboarded = true;
    const A = api();
    if (A) {
      try {
        const res = await A.SaveSettings(state.settings);
        if (res) ['theme', 'accent', 'lang', 'snow', 'volume', 'audioKbps', 'downloadKbps', 'onboarded', 'termsAccepted', 'termsVersion', 'termsAcceptedAt', 'newYearEnabled', 'newYearSong', 'newYearOffset', 'newYearNotice'].forEach((k) => { if (res[k] !== undefined) state.settings[k] = res[k]; });
      } catch (e) { /* the choice still lives in memory for this session */ }
    }
    root.classList.remove('is-open');
    root.classList.add('is-leaving');
    setTimeout(() => {
      root.hidden = true;
      root.classList.remove('is-leaving');
      onboardingOpen = false;
      finishingOb = false;
      enterApp();
    }, 440);
  }

  /* ---------- appearance / language setters (onboarding + settings) ---------- */
  function setTheme(v) {
    state.settings.theme = v === 'light' ? 'light' : 'dark';
    applyTheme();
    $$('#onboarding [data-theme-opt]').forEach((b) => b.setAttribute('aria-checked', String(b.dataset.themeOpt === state.settings.theme)));
    $$('[data-seg="theme"] button[data-theme]').forEach((b) => b.setAttribute('aria-checked', String(b.dataset.theme === state.settings.theme)));
    const ic = $('#setThemeIcon');
    if (ic) ic.innerHTML = icon(state.settings.theme === 'dark' ? 'dark_mode' : 'light_mode', 22);
    saveSettings();
  }
  function setLang(code) {
    const next = code === 'en' ? 'en' : 'tr';
    state.settings.lang = next;
    lang = next;
    applyI18n();
    syncObControls();
    if (!onboardingOpen && state.route.name === 'settings') renderRoute(true);
    saveSettings();
  }
  function toggleSnow() {
    state.settings.snow = !state.settings.snow;
    $$('[data-switch="snow"]').forEach((b) => b.setAttribute('aria-checked', String(!!state.settings.snow)));
    applyTheme();                   /* applyTheme() also pushes the change into the snow canvas */
    saveSettings();
  }
  function setAccent(v) {
    state.settings.accent = v === 'mono' ? 'mono' : 'bordo';
    applyTheme();
    $$('button[data-accent]').forEach((b) => b.setAttribute('aria-checked', String(b.dataset.accent === state.settings.accent)));
    saveSettings();
  }
  function setAudioQuality(v) {
    const q = normalizeQuality(v);
    state.settings.audioKbps = q;
    $$('button[data-quality]').forEach((b) => b.setAttribute('aria-checked', String(normalizeQuality(b.dataset.quality) === q)));
    saveSettings();
  }
  function setDownloadQuality(v) {
    const q = normalizeQuality(v);
    state.settings.downloadKbps = q;
    $$('button[data-dlquality]').forEach((b) => b.setAttribute('aria-checked', String(normalizeQuality(b.dataset.dlquality) === q)));
    saveSettings();
  }

  /* ---------- welcome (greeting before the first-run setup) ---------- */
  let welcomeOpen = false, welcomeLeaving = false;

  function showWelcome() {
    const w = $('#welcome');
    if (!w) { showOnboarding(); return; }
    welcomeOpen = true;
    w.hidden = false;
    requestAnimationFrame(() => requestAnimationFrame(() => w.classList.add('is-open')));
  }

  function continueFromWelcome() {
    if (!welcomeOpen || welcomeLeaving) return;
    welcomeLeaving = true;
    const w = $('#welcome');
    w.classList.remove('is-open');
    w.classList.add('is-leaving');
    setTimeout(() => {
      w.hidden = true;
      w.classList.remove('is-leaving');
      welcomeOpen = false; welcomeLeaving = false;
      showTerms();
    }, 470);
  }

  /* ---------- terms of conditions (consent after the welcome greeting) ---------- */
  let termsOpen = false, termsLeaving = false;

  function hasAcceptedTerms() {
    return !!(state.settings.termsAccepted && state.settings.termsVersion === TERMS_VERSION);
  }

  function showTerms() {
    const root = $('#terms');
    if (!root) {
      if (state.settings.onboarded) enterApp(); else showOnboarding();
      return;
    }
    termsOpen = true;
    const shell = $('#shell');
    if (shell && shell.hidden) {
      shell.hidden = false;         /* the real app sits blurred behind the scrim */
      mountHome();                  /* home loads in the background while the page animates in */
    }
    const body = $('#termsBody', root);
    if (body) body.scrollTop = 0;
    root.hidden = false;
    requestAnimationFrame(() => requestAnimationFrame(() => root.classList.add('is-open')));
    setTimeout(() => { const ok = $('#termsAccept', root); if (termsOpen && ok) ok.focus(); }, 560);
  }

  async function acceptTerms() {
    if (!termsOpen || termsLeaving) return;
    termsLeaving = true;
    const root = $('#terms');
    state.settings.termsAccepted = true;
    state.settings.termsVersion = TERMS_VERSION;
    state.settings.termsAcceptedAt = new Date().toISOString();
    const A = api();
    if (A) {
      try {
        const res = await A.SaveSettings(state.settings);
        if (res) ['termsAccepted', 'termsVersion', 'termsAcceptedAt', 'newYearEnabled', 'newYearSong', 'newYearOffset', 'newYearNotice'].forEach((k) => { if (res[k] !== undefined) state.settings[k] = res[k]; });
      } catch (e) { /* the consent still lives in memory for this session */ }
    }
    root.classList.remove('is-open');
    root.classList.add('is-leaving');
    setTimeout(() => {
      root.hidden = true;
      root.classList.remove('is-leaving');
      termsOpen = false;
      termsLeaving = false;
      if (state.settings.onboarded) enterApp(); else showOnboarding();
    }, 430);
  }

  function declineTerms() {
    if (!termsOpen || termsLeaving) return;
    const A = api();
    if (A && A.Quit) { try { A.Quit(); return; } catch (e) { /* fall through */ } }
    try { window.close(); } catch (e) { /* nothing else to close in a browser */ }
  }

  /* ---------- confirm dialog + cache reset + state backup ---------- */
  let dialogOpen = false, clearing = false, dialogTimer = 0, dialogKind = '', importing = false;
  let dialogTargetId = '', pendingAddSongId = null;

  /* Every destructive or far-reaching action borrows the same M3 basic dialog;
     this table only swaps its words, icon and emphasis. */
  const DIALOGS = {
    'clear-cache': { title: 'dlg.clearTitle', text: 'dlg.clearText', confirm: 'dlg.clearConfirm', icon: 'delete_forever', danger: true },
    'import': { title: 'dlg.importTitle', text: 'dlg.importText', confirm: 'dlg.importConfirm', icon: 'upload', danger: false },
    'new-playlist': { title: 'pl.new', text: 'pl.newHint', confirm: 'pl.create', icon: 'playlist_add', danger: false, input: true, placeholder: 'pl.newPlaceholder' },
    'spotify-import': { title: 'sp.title', text: 'sp.hint', confirm: 'sp.confirm', icon: 'playlist_add', danger: false, input: true, placeholder: 'sp.placeholder', maxlength: 500 },
    'delete-playlist': { title: 'pl.deleteTitle', text: 'pl.deleteText', confirm: 'pl.delete', icon: 'delete', danger: true },
    'remove-download': { title: 'dl.removeTitle', text: 'dl.removeText', confirm: 'dl.removeConfirm', icon: 'delete', danger: true }
  };

  function openDialog(kind, targetId) {
    if (dialogOpen) return;
    const d = $('#dialog');
    if (!d) return;
    dialogKind = kind in DIALOGS ? kind : 'clear-cache';
    dialogTargetId = targetId || '';
    const spec = DIALOGS[dialogKind];
    dialogOpen = true;
    const title = $('#dlgTitle', d), text = $('#dlgText', d), ok = $('#dlgConfirm', d), ic = $('.dialog-icon', d);
    const field = $('#dlgField', d), input = $('#dlgInput', d);
    if (title) { title.dataset.i18n = spec.title; title.textContent = t(spec.title); }
    if (text) { text.dataset.i18n = spec.text; text.textContent = t(spec.text); }
    if (field) field.hidden = !spec.input;
    if (input) {
      input.value = '';
      input.maxLength = spec.maxlength || 80;
      if (spec.input) input.placeholder = t(spec.placeholder || '');
    }
    if (ok) {
      ok.dataset.i18n = spec.confirm;
      ok.textContent = t(spec.confirm);
      ok.disabled = false;
      ok.classList.toggle('btn-danger', !!spec.danger);
    }
    if (ic) { ic.dataset.icon = spec.icon; ic.innerHTML = icon(spec.icon, 24); ic.classList.toggle('is-neutral', !spec.danger); }
    clearTimeout(dialogTimer);
    d.hidden = false;
    requestAnimationFrame(() => requestAnimationFrame(() => d.classList.add('is-open')));
    if (spec.input && input) setTimeout(() => { if (dialogOpen) input.focus(); }, 80);
    else if (ok) setTimeout(() => { if (dialogOpen) ok.focus(); }, 80);
  }

  function closeDialog() {
    if (!dialogOpen || clearing) return;
    dialogOpen = false;
    const d = $('#dialog');
    if (!d) return;
    d.classList.remove('is-open');
    clearTimeout(dialogTimer);
    dialogTimer = setTimeout(() => { d.hidden = true; }, 240);
  }

  async function exportState() {
    const A = api();
    if (!A || !A.ExportState) return;
    try {
      const path = await A.ExportState();
      if (path) toast(t('toast.exported'));   /* empty path: the user cancelled the save dialog */
    } catch (e) { toast(t('toast.exportError')); }
  }

  async function confirmImportState() {
    if (importing) return;
    importing = true;
    const A = api();
    try {
      const res = A && A.ImportState ? await A.ImportState() : null;
      if (res && typeof res === 'object') {
        state.settings = normalize(res);
        lang = state.settings.lang;
        applyTheme();
        applyI18n();
        audio.volume = clamp01(state.settings.volume);
        syncObControls();
        syncPlayer();
        if (state.route.name === 'settings') renderRoute(true);
        toast(t('toast.imported'));
      }
    } catch (e) {
      toast(t('toast.importError'));
    } finally {
      importing = false;
    }
  }

  let spotifyImporting = false;
  async function importSpotifyPlaylist(rawUrl) {
    if (spotifyImporting) return;
    const url = String(rawUrl || '').trim();
    if (!url) { toast(t('sp.invalid')); return; }
    const A = api();
    if (!A || !A.ImportSpotifyPlaylist) { toast(t('sp.error')); return; }
    spotifyImporting = true;
    toast(t('sp.importing'));
    try {
      const res = await A.ImportSpotifyPlaylist(url);
      const tracks = res && Array.isArray(res.tracks) ? res.tracks : [];
      if (!tracks.length) { toast(t('sp.error')); return; }
      const title = String((res && res.title) || '').trim() || t('pl.untitled');
      const pl = createCustomPlaylist(title, null, tracks);
      const n = pl.tracks.length;
      const skipped = Math.max(0, Number(res && res.skipped) || 0);
      toast(skipped > 0
        ? t('sp.importedPartial', { title: pl.title, n, skipped })
        : t('sp.imported', { title: pl.title, n }));
      if (state.route.name === 'library') renderRoute(true);
    } catch (e) {
      const msg = e && e.message ? String(e.message) : '';
      toast(msg && !/^(failed to fetch|networkerror)/i.test(msg) ? msg : t('sp.error'));
    } finally {
      spotifyImporting = false;
    }
  }

  async function confirmClearCache() {
    if (clearing) return;
    clearing = true;
    const ok = $('#dlgConfirm');
    if (ok) ok.disabled = true;
    toast(t('toast.cacheClearing'));
    const A = api();
    if (A && A.ClearCache) { try { await A.ClearCache(); } catch (e) { /* fall through to reload */ } }
    /* The backend restarts the process. If that did not happen, a reload
       still brings the app back in its first-run state. */
    setTimeout(() => { try { location.reload(); } catch (e) {} }, 700);
  }
  /* ---------- updates ---------- */
  let updateLastToast = '';
  function updateStatusText() {
    const st = state.updateStatus;
    if (!st || !st.state || st.state === 'idle') return '';
    switch (st.state) {
      case 'checking': return t('upd.checking');
      case 'uptodate': return t('upd.uptodate');
      case 'downloading': return t('upd.downloading', { p: st.progress || 0 });
      case 'ready': return t('upd.ready');
      case 'installing': return t('upd.installing');
      case 'error': return t('upd.error');
      case 'available': return 'v' + (st.latest || '');
      default: return '';
    }
  }
  function applyUpdateStatus(st) {
    if (!st || !st.state) return;
    state.updateStatus = st;
    const el = $('#setUpdateStatus');
    if (el) el.textContent = updateStatusText();
    const latest = st.latest || '';
    if (st.state === 'downloading') {
      if (updateLastToast !== 'downloading:' + latest) {
        updateLastToast = 'downloading:' + latest;
        toast(t('upd.found', { v: latest }));
      }
    } else if (st.state === 'ready' || st.state === 'installing') {
      if (updateLastToast !== 'install:' + latest) {
        updateLastToast = 'install:' + latest;
        toast(t('upd.downloaded'));
      }
    } else if (st.state === 'error') {
      if (updateLastToast !== 'error:' + latest) {
        updateLastToast = 'error:' + latest;
        toast(t('upd.checkError'));
      }
    }
  }
  async function checkUpdates() {
    const A = api();
    if (!A || !A.CheckForUpdates) return;
    const cur = state.updateStatus && state.updateStatus.state;
    if (cur === 'downloading' || cur === 'ready' || cur === 'installing') return;
    toast(t('upd.checkingToast'));
    state.updateStatus = { state: 'checking' };
    const el = $('#setUpdateStatus');
    if (el) el.textContent = updateStatusText();
    try {
      const st = await A.CheckForUpdates();
      applyUpdateStatus(st);
      if (st && st.state === 'uptodate') toast(t('upd.upToDate', { v: st.current || state.version }));
    } catch (e) {
      state.updateStatus = { state: 'error' };
      const el2 = $('#setUpdateStatus');
      if (el2) el2.textContent = updateStatusText();
      toast(t('upd.checkError'));
    }
  }
  /* ---------- actions ---------- */
  function handleAct(name, el) {
    switch (name) {
      case 'ob-start': finishOnboarding(); break;
      case 'terms-accept': acceptTerms(); break;
      case 'terms-decline': declineTerms(); break;
      case 'reload': renderRoute(); break;
      case 'retry': {
        const chip = $('.chip[aria-selected="true"]');
        if (state.route.name === 'search' && chip) chip.click(); else renderRoute();
        break;
      }
      case 'goto-search': goRoot('search'); break;
      case 'goto-library': goRoot('library'); break;
      case 'open-liked': go('collection', { kind: 'liked', title: t('lib.liked') }); break;
      case 'new-playlist': pendingAddSongId = (sheetOpen && sheetMode === 'playlist' && pickerSong) ? pickerSong.id : null; openDialog('new-playlist'); break;
      case 'import-spotify': openDialog('spotify-import'); break;
      case 'delete-custom-playlist': openDialog('delete-playlist', el.dataset.id); break;
      case 'clear-recent': clearRecent(); break;
      case 'open-site': { const A = api(); if (A) { try { A.OpenSite(); } catch (e) {} } break; }
      case 'play-ctx': playList(ctxs.get(el.dataset.ctx) || []); break;
      case 'shuffle-ctx': shuffleList(ctxs.get(el.dataset.ctx) || []); break;
      case 'download-all': downloadAll(el.dataset.ctx); break;
      case 'close-sheet': closeSheet(); break;
      case 'retry-lyrics': { const cur = state.current; if (cur) { lyricsCache.delete(cur.id); loadLyrics(cur); } break; }
      case 'welcome-continue': continueFromWelcome(); break;
      case 'export-state': exportState(); break;
      case 'import-state': openDialog('import'); break;
      case 'clear-cache': openDialog('clear-cache'); break;
      case 'check-updates': checkUpdates(); break;
      case 'dialog-cancel': closeDialog(); break;
      case 'dialog-confirm': {
        const kind = dialogKind;
        const target = dialogTargetId;
        const songId = pendingAddSongId;
        const input = $('#dlgInput');
        const titleValue = input ? input.value : '';
        if ((kind === 'new-playlist' || kind === 'spotify-import') && !String(titleValue || '').trim()) {
          if (input) input.focus();
          break;
        }
        dialogTargetId = ''; pendingAddSongId = null;
        closeDialog();
        if (kind === 'import') confirmImportState();
        else if (kind === 'clear-cache') confirmClearCache();
        else if (kind === 'spotify-import') importSpotifyPlaylist(titleValue);
        else if (kind === 'new-playlist') {
          const song = songId ? (byId.get(songId) || (pickerSong && pickerSong.id === songId ? pickerSong : null)) : null;
          createCustomPlaylist(titleValue, song);
          toast(song ? t('pl.added') : t('pl.created'));
          if (sheetOpen) closeSheet();
          if (state.route.name === 'library') renderRoute(true);
        } else if (kind === 'delete-playlist') {
          deleteCustomPlaylist(target);
          toast(t('pl.deleted'));
        } else if (kind === 'remove-download') {
          removeDownload(target);
        }
        break;
      }
      default: break;
    }
  }

  function openCard(card) {
    const items = ctxs.get(card.dataset.ctx) || [];
    const idx = +card.dataset.idx;
    const it = items[idx];
    if (!it) return;
    if (it.kind === 'song') { playFrom(items, idx); return; }
    if (it.kind === 'artist') { go('artist', { id: it.id, name: it.title, thumb: it.thumb }); return; }
    go('collection', { kind: it.kind === 'album' ? 'album' : it.kind === 'custom' ? 'custom' : 'playlist', id: it.id, title: it.title, subtitle: it.subtitle, thumb: it.thumb });
  }

  document.addEventListener('click', (e) => {
    const t = e.target instanceof Element ? e.target : null;
    if (!t) return;

    /* external links (e.g. lrc.red credit in the lyrics sheet) */
    const extLink = t.closest('[data-open-url]');
    if (extLink) {
      e.preventDefault();
      const A = api();
      if (A && A.OpenURL) { try { A.OpenURL(extLink.dataset.openUrl); } catch (err) {} }
      return;
    }
    const addPl = t.closest('[data-add-pl]');
    if (addPl) {
      e.stopPropagation();
      const it = byId.get(addPl.dataset.addPl);
      if (it) { pickerSong = it; openSheet('playlist'); }
      return;
    }
    const remPl = t.closest('[data-remove-pl]');
    if (remPl) {
      e.stopPropagation();
      removeFromCustomPlaylist(remPl.dataset.removePl, remPl.dataset.songId);
      toast(t('pl.removed'));
      return;
    }
    const pickPl = t.closest('[data-pick-pl]');
    if (pickPl) {
      const res = addToCustomPlaylist(pickPl.dataset.pickPl, pickerSong);
      if (res === 'added') { toast(t('pl.added')); closeSheet(); }
      else if (res === 'exists') toast(t('pl.exists'));
      else toast(t('toast.saveError'));
      return;
    }

    /* offline download buttons (inside rows) */
    const dlBtn = t.closest('[data-download]');
    if (dlBtn) {
      e.stopPropagation();
      const id = dlBtn.dataset.download;
      if (findOffline(id)) { openDialog('remove-download', id); return; }
      if (downloadBusy(id)) { cancelDownload(id); return; }
      startDownload(id);
      return;
    }

    /* like hearts (inside rows) */
    const like = t.closest('[data-like]');
    if (like) { e.stopPropagation(); const it = byId.get(like.dataset.like); if (it) toggleLike(it); return; }

    /* save playlist bookmark */
    const save = t.closest('[data-save-pl]');
    if (save) { const it = (ctxs.get(save.dataset.itemCtx) || [])[0]; if (it) toggleSaved(it); return; }

    /* lyric lines seek to their timestamp */
    const ly = t.closest('.ly-line[data-ly-time]');
    if (ly) { seekLyric(parseFloat(ly.dataset.lyTime)); return; }

    /* explicit buttons */
    const act = t.closest('[data-act]');
    if (act) { handleAct(act.dataset.act, act); return; }

    /* onboarding theme cards */
    const th = t.closest('[data-theme-opt]');
    if (th) { setTheme(th.dataset.themeOpt); return; }

    /* segmented controls (onboarding + settings) */
    const langBtn = t.closest('button[data-lang]');
    if (langBtn) { setLang(langBtn.dataset.lang); return; }
    const themeBtn = t.closest('button[data-theme]');
    if (themeBtn) { setTheme(themeBtn.dataset.theme); return; }
    const sw = t.closest('[data-switch="snow"]');
    if (sw) { pulseSwitch(sw); toggleSnow(); return; }
    const acc = t.closest('button[data-accent]');
    if (acc) { setAccent(acc.dataset.accent); return; }
    const qual = t.closest('button[data-quality]');
    if (qual) { setAudioQuality(qual.dataset.quality); return; }
    const dlq = t.closest('button[data-dlquality]');
    if (dlq) { setDownloadQuality(dlq.dataset.dlquality); return; }

    /* rail destinations */
    const rail = t.closest('.rail-dest');
    if (rail) { goRoot(rail.dataset.nav); return; }

    /* queue rows */
    const q = t.closest('.q-row[data-qidx]');
    if (q) { state.index = +q.dataset.qidx; loadCurrent(); return; }

    /* cards (home shelves, grids, search results) */
    const card = t.closest('.card[data-ctx]');
    if (card) { openCard(card); return; }

    /* track rows */
    const row = t.closest('.row[data-ctx]');
    if (row) { playFrom(ctxs.get(row.dataset.ctx) || [], +row.dataset.idx); return; }
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') { if (dialogOpen) { e.preventDefault(); closeDialog(); return; } if (sheetOpen) { e.preventDefault(); closeSheet(); } return; }
    if (e.key === 'Enter' && dialogOpen && (dialogKind === 'new-playlist' || dialogKind === 'spotify-import')) {
      const inp = e.target instanceof Element && e.target.id === 'dlgInput' ? e.target : null;
      if (inp) { e.preventDefault(); const ok = $('#dlgConfirm'); if (ok) ok.click(); return; }
    }
    if (e.key !== 'Enter' && e.key !== ' ') return;
    const t = e.target instanceof Element ? e.target : null;
    if (!t || !t.matches('.row[data-ctx]')) return;
    e.preventDefault();
    playFrom(ctxs.get(t.dataset.ctx) || [], +t.dataset.idx);
  });
  /* ---------- player chrome bindings ---------- */
  function seekTo(v, commit) {
    const d = state.duration || (isFinite(audio.duration) && audio.duration > 0 ? audio.duration : parseDur(state.current && state.current.duration)) || 0;
    state.time = v * d;
    const sl = $('#plSeek');
    if (sl) setSlider(sl, v);
    const cur = $('#plCur');
    if (cur) cur.textContent = fmtTime(state.time);
    if (commit && audio.src && isFinite(audio.duration) && audio.duration > 0) {
      try { audio.currentTime = v * audio.duration; } catch (e) { /* not seekable yet */ }
    }
    syncLyrics(state.time, !!commit);
  }

  function bindPlayer() {
    const on = (id, fn) => { const el = $(id); if (el) el.addEventListener('click', fn); };
    on('#plPlay', togglePlay);
    on('#plPrev', prev);
    on('#plNext', () => next(false));
    on('#plShuffle', () => { state.shuffle = !state.shuffle; syncPlayer(); });
    on('#plRepeat', cycleRepeat);
    on('#plQueueBtn', () => { if (sheetOpen && sheetMode === 'queue') closeSheet(); else openSheet('queue'); });
    on('#plLyrics', () => { if (sheetOpen && sheetMode === 'lyrics') closeSheet(); else openSheet('lyrics'); });
    const sbody = $('#sheetBody');
    if (sbody) ['wheel', 'pointerdown', 'touchstart'].forEach((ev) => sbody.addEventListener(ev, () => { if (sheetOpen && sheetMode === 'lyrics' && state.lyrics.status === 'synced') lyricsHoldScroll(); }, { passive: true }));
    on('#plLike', () => { if (state.current) toggleLike(state.current); });
    on('#plVolBtn', () => {
      if (state.settings.volume > 0) { lastVol = state.settings.volume; state.settings.volume = 0; }
      else { state.settings.volume = lastVol > 0 ? lastVol : 0.8; }
      audio.volume = clamp01(state.settings.volume);
      syncVolumeUi();
      const sv = $('#setVol'); if (sv) setSlider(sv, state.settings.volume);
      saveSettings();
    });
    on('#scrim', closeSheet);
    on('#backBtn', back);
    $$('.rail-dest').forEach((b) => b.addEventListener('click', () => goRoot(b.dataset.nav)));

    seekSlider = bindSlider($('#plSeek'), (v) => seekTo(v, false), (v) => seekTo(v, true));
    volSlider = bindSlider($('#plVol'), (v) => {
      state.settings.volume = v;
      audio.volume = clamp01(v);
      if (v > 0) lastVol = v;
      syncVolumeUi();
      const sv = $('#setVol'); if (sv) setSlider(sv, v);
    }, () => saveSettings());
  }

  /* Re-trigger the toggle squash keyframes on the switch that was pressed. */
  function pulseSwitch(el) {
    if (!el) return;
    el.classList.remove('is-toggling');
    void el.offsetWidth;
    el.classList.add('is-toggling');
    clearTimeout(el._sqT);
    el._sqT = setTimeout(() => el.classList.remove('is-toggling'), 460);
  }

  /* ---------- material pointer ripple ---------- */
  function setupRipple() {
    if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const hostSel = '.btn-filled, .btn-tonal, .btn-text, .icon-btn, .play-btn, .card-play, .segmented button, .chip, .swatch, .card, .row, .q-row, .sug, .liked-card, button.set-row, .rail-dest';
    document.addEventListener('pointerdown', (e) => {
      if (e.button !== undefined && e.button !== 0) return;
      const t = e.target instanceof Element ? e.target : null;
      const host = t && t.closest(hostSel);
      if (!host || host.disabled) return;
      host.classList.add('m3-ripple-host');
      const r = host.getBoundingClientRect();
      if (!r.width || !r.height) return;
      const size = Math.max(r.width, r.height) * 2;
      const rip = document.createElement('span');
      rip.className = 'm3-ripple';
      rip.style.width = rip.style.height = size + 'px';
      rip.style.left = (e.clientX - r.left) + 'px';
      rip.style.top = (e.clientY - r.top) + 'px';
      host.appendChild(rip);
      setTimeout(() => { if (rip.parentNode) rip.parentNode.removeChild(rip); }, 600);
    }, { passive: true });
  }

  /* Bridge used by newyear.js (settings group, countdown, midnight scheduler). */
  window.__looplyCore = {
    state, audio, api, saveSettings, toast, icon, esc, goRoot,
    getLang: () => lang,
    playSpecial
  };

  /* ---------- boot ---------- */
  async function boot() {
    const A = await waitForApi();
    if (A) {
      try { state.settings = normalize(await A.GetSettings()); } catch (e) { /* fall back to defaults */ }
      try { const v = await A.Version(); if (v) state.version = String(v); } catch (e) {}
      try { if (A.GetUpdateStatus) { const us = await A.GetUpdateStatus(); if (us) state.updateStatus = us; } } catch (e) {}
      if (window.runtime && window.runtime.EventsOn) {
        try { window.runtime.EventsOn('update:status', applyUpdateStatus); } catch (e) {}
      }
      try { if (A.GetDownloads) setOfflineList(await A.GetDownloads()); } catch (e) {}
      if (window.runtime && window.runtime.EventsOn) {
        try { window.runtime.EventsOn('download:status', onDownloadEvent); } catch (e) {}
      }
    }
    lang = state.settings.lang;
    applyIcons();
    applyTheme();
    applyI18n();
    setupSnow();
    applyTheme();
    audio.volume = clamp01(state.settings.volume);
    bindPlayer();
    setupRipple();
    syncPlayer();
    syncObControls();
    window.__looplyReady = true;
    try { window.dispatchEvent(new Event('looply:ready')); } catch (e) { /* ignore */ }

    const bootEl = $('#boot');
    const returning = !!(state.settings.onboarded && hasAcceptedTerms());
    if (returning) {
      /* Prepare the main screen behind the opaque splash so the launch wave
         can morph the splash straight into the real home screen. */
      const shell = $('#shell');
      if (shell) {
        shell.hidden = false;
        mountHome();
        syncPlayer();
      }
    }
    setTimeout(() => {
      const reduced = !!(window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches);
      const DW = window.DistortionWave;
      if (returning && DW && typeof DW.distortionWave === 'function' && !reduced) {
        const target = $('#app');
        let revealed = false;
        const reveal = () => {
          if (revealed) return;
          revealed = true;
          bootEl.classList.add('is-done');
          bootEl.hidden = true;
          const shell = $('#shell');
          if (shell) {
            shell.hidden = false;
            shell.classList.remove('is-entering', 'is-revealing');
          }
          const view = $('#view');
          if (view) view.classList.remove('view-enter', 'view-enter-forward', 'view-enter-back');
          if (!entered) mountHome();
          syncPlayer();
        };
        if (target && bootEl) {
          const palette = state.settings.accent === 'mono'
            ? ['#ffffff', '#c9c7c8', '#8a888c', '#4a4a4e']
            : ['#ff4d7a', '#ff004c', '#ffb3c6', '#be0036', '#ffdada'];
          try {
            DW.distortionWave(target, reveal, {
              duration: 1700,
              palette,
              source: bootEl.querySelector('.boot-logo') || bootEl,
              intensity: 0.85,
              particles: true
            });
          } catch (e) { reveal(); }
          /* Safety net: never leave the splash covering the app. */
          setTimeout(reveal, 3400);
        } else {
          reveal();
        }
      } else {
        bootEl.classList.add('is-done');
        setTimeout(() => { bootEl.hidden = true; }, 560);
        if (state.settings.onboarded) { if (hasAcceptedTerms()) enterApp(); else showTerms(); } else { showWelcome(); }
      }
    }, 600);

    /* Compile the wave shaders while the app sits idle, so the first launch
       wave (or the next one) starts without a hitch. */
    const warm = () => {
      if (window.DistortionWave && typeof window.DistortionWave.warmupWave === 'function') {
        try { window.DistortionWave.warmupWave(); } catch (e) { /* no WebGL2: waves fall back to instant updates */ }
      }
    };
    if ('requestIdleCallback' in window) requestIdleCallback(warm, { timeout: 2600 });
    else setTimeout(warm, 1800);
  }

  window.addEventListener('online', () => refreshLyricsIfMissing(true));
  document.addEventListener('visibilitychange', () => { if (!document.hidden) refreshLyricsIfMissing(); });

  window.addEventListener('error', (e) => {
    if (window.console && console.error) console.error('[looply]', e.message || e);
  });

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', boot);
  else boot();

})();