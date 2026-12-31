package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"Looply/internal/lyrics"
	"Looply/internal/offline"
	"Looply/internal/spotify"
	"Looply/internal/store"
	"Looply/internal/stream"
	"Looply/internal/updater"
	"Looply/internal/ytm"
)

const (
	AppVersion = "0.3.1.1"
	SiteURL    = "https://looplybeta.gt.tc"
)

// App exposes the backend to the frontend through Wails bindings.
type App struct {
	ctx     context.Context
	store   *store.Store
	stream  *stream.Resolver
	ytm     *ytm.Client
	lyrics  *lyrics.Client
	offline *offline.Manager
	spotify *spotify.Client

	updater     *updater.Client
	updateMu    sync.Mutex
	updateState UpdateStatus

	mu sync.Mutex
}

func NewApp() *App {
	st := store.New()
	cfg := st.Load()
	stResolver := stream.New()
	stResolver.SetQualityKbps(cfg.AudioKbps)
	offDir := ""
	if dir, err := os.UserConfigDir(); err == nil {
		offDir = filepath.Join(dir, "Looply", "offline")
	} else {
		offDir = filepath.Join(os.TempDir(), "Looply", "offline")
	}
	app := &App{
		store:       st,
		stream:      stResolver,
		ytm:         ytm.New(cfg.Lang),
		lyrics:      lyrics.New(),
		spotify:     spotify.New(),
		updater:     updater.New(),
		updateState: UpdateStatus{State: "idle", Current: AppVersion},
	}
	app.offline = offline.New(offDir, stResolver.ResolveAt, func(status offline.Status) {
		if app.ctx != nil {
			runtime.EventsEmit(app.ctx, "download:status", status)
		}
	})
	return app
}

// OfflineAssetHandler is installed as the Wails asset-server middleware so
// the player can stream app-managed offline files from /offline-audio/...
// with full HTTP Range support.
func (a *App) OfflineAssetHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.offline.ServeAsset(w, r) {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cfg := a.store.Load()
	a.applyWindowTheme(cfg.Theme)
	// Check GitHub Releases after the window settles; newer installers are
	// downloaded and applied automatically.
	go func() {
		time.Sleep(3 * time.Second)
		a.autoCheckUpdates()
	}()
}

func (a *App) applyWindowTheme(theme string) {
	if a.ctx == nil {
		return
	}
	if theme == "light" {
		runtime.WindowSetLightTheme(a.ctx)
	} else {
		runtime.WindowSetDarkTheme(a.ctx)
	}
}

// --- Settings ---------------------------------------------------------

func (a *App) GetSettings() store.Settings {
	return a.store.Load()
}

func (a *App) SaveSettings(s store.Settings) (store.Settings, error) {
	s = a.sanitize(s)
	if err := a.store.Save(s); err != nil {
		return s, err
	}
	a.ytm.SetLanguage(s.Lang)
	a.stream.SetQualityKbps(s.AudioKbps)
	a.applyWindowTheme(s.Theme)
	return s, nil
}

func (a *App) sanitize(s store.Settings) store.Settings {
	if s.Theme != "light" {
		s.Theme = "dark"
	}
	if s.Accent != "mono" {
		s.Accent = "bordo"
	}
	if s.Lang == "" {
		s.Lang = "tr"
	}
	if len(s.TermsVersion) > 32 {
		s.TermsVersion = s.TermsVersion[:32]
	}
	if len(s.TermsAcceptedAt) > 64 {
		s.TermsAcceptedAt = s.TermsAcceptedAt[:64]
	}
	if s.Volume < 0 {
		s.Volume = 0
	}
	if s.Volume > 1 {
		s.Volume = 1
	}
	s.AudioKbps = store.NormalizeAudioKbps(s.AudioKbps)
	s.DownloadKbps = store.NormalizeDownloadKbps(s.DownloadKbps)
	if len(s.Liked) > 500 {
		s.Liked = s.Liked[:500]
	}
	if len(s.Recent) > 60 {
		s.Recent = s.Recent[:60]
	}
	if len(s.Playlists) > 100 {
		s.Playlists = s.Playlists[:100]
	}
	if len(s.CustomPlaylists) > 100 {
		s.CustomPlaylists = s.CustomPlaylists[:100]
	}
	if s.NewYearOffset < 0 {
		s.NewYearOffset = 0
	}
	if s.NewYearOffset > 3599 {
		s.NewYearOffset = 3599
	}
	if len(s.NewYearNotice) > 32 {
		s.NewYearNotice = s.NewYearNotice[:32]
	}
	if s.NewYearSong != nil {
		s.NewYearSong.ID = strings.TrimSpace(s.NewYearSong.ID)
		if len(s.NewYearSong.ID) == 0 {
			s.NewYearSong = nil
		} else if len(s.NewYearSong.ID) > 32 {
			s.NewYearSong.ID = s.NewYearSong.ID[:32]
		}
	}
	for i := range s.CustomPlaylists {
		pl := &s.CustomPlaylists[i]
		pl.ID = strings.TrimSpace(pl.ID)
		if len(pl.ID) > 64 {
			pl.ID = pl.ID[:64]
		}
		pl.Title = strings.TrimSpace(pl.Title)
		if len([]rune(pl.Title)) > 80 {
			pl.Title = string([]rune(pl.Title)[:80])
		}
		if len(pl.Tracks) > 500 {
			pl.Tracks = pl.Tracks[:500]
		}
		if pl.Tracks == nil {
			pl.Tracks = []ytm.Item{}
		}
	}
	if s.Liked == nil {
		s.Liked = []ytm.Item{}
	}
	if s.Recent == nil {
		s.Recent = []ytm.Item{}
	}
	if s.Playlists == nil {
		s.Playlists = []ytm.Item{}
	}
	if s.CustomPlaylists == nil {
		s.CustomPlaylists = []store.CustomPlaylist{}
	}
	return s
}

// --- Catalog ----------------------------------------------------------

func (a *App) Home() (*ytm.HomeResult, error) {
	ctx := a.reqCtx()
	return a.ytm.Home(ctx)
}

func (a *App) Search(query, filter string) ([]ytm.Item, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []ytm.Item{}, nil
	}
	ctx := a.reqCtx()
	return a.ytm.Search(ctx, query, filter)
}

func (a *App) Suggestions(query string) ([]string, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []string{}, nil
	}
	ctx := a.reqCtx()
	return a.ytm.Suggestions(ctx, query)
}

func (a *App) Collection(kind, id string) (*ytm.Collection, error) {
	if id == "" || (kind != ytm.KindPlaylist && kind != ytm.KindAlbum) {
		return nil, errors.New("geçersiz koleksiyon")
	}
	ctx := a.reqCtx()
	return a.ytm.Collection(ctx, kind, id)
}

func (a *App) Artist(id string) (*ytm.ArtistResult, error) {
	if id == "" {
		return nil, errors.New("geçersiz sanatçı")
	}
	ctx := a.reqCtx()
	return a.ytm.Artist(ctx, id)
}

// Next returns YouTube Music's "up next" suggestions for a track.
func (a *App) Next(videoID string) ([]ytm.Item, error) {
	if videoID == "" {
		return []ytm.Item{}, nil
	}
	ctx := a.reqCtx()
	return a.ytm.Next(ctx, videoID)
}

// Lyrics looks up time-synced lyrics for a track from LRCLIB.
// durationSeconds is the track length in seconds (0 when unknown).
func (a *App) Lyrics(title, artist string, durationSeconds float64) (*lyrics.Result, error) {
	ctx := a.reqCtx()
	return a.lyrics.Lookup(ctx, title, artist, durationSeconds)
}

// --- Playback ---------------------------------------------------------

// Resolve turns a video id into a direct audio URL the player can stream.
// Finished offline downloads are served from the app's private offline folder
// so playback keeps working without a network connection.
func (a *App) Resolve(videoID string) (string, error) {
	if len(videoID) != 11 {
		return "", errors.New("geçersiz parça kimliği")
	}
	if local := a.offline.LocalURL(videoID); local != "" {
		return local, nil
	}
	return a.stream.Resolve(videoID)
}

// ResolveFresh resolves a track again after the player reported that the
// stream URL it received earlier failed to load.
func (a *App) ResolveFresh(videoID string) (string, error) {
	if len(videoID) != 11 {
		return "", errors.New("geçersiz parça kimliği")
	}
	if local := a.offline.LocalURL(videoID); local != "" {
		return local, nil
	}
	return a.stream.ResolveFresh(videoID)
}

// ResolveFallback resolves a track at the automatic quality when the stream
// chosen for the user's selected bitrate cannot be played.
func (a *App) ResolveFallback(videoID string) (string, error) {
	if len(videoID) != 11 {
		return "", errors.New("geçersiz parça kimliği")
	}
	return a.stream.ResolveFallback(videoID)
}

// --- Offline downloads ------------------------------------------------

// DownloadTrack starts an app-managed offline download for item at the
// download-quality setting (independent from playback quality).
func (a *App) DownloadTrack(item ytm.Item) ([]offline.Entry, error) {
	if len(item.ID) != 11 {
		return nil, errors.New("geçersiz parça kimliği")
	}
	cfg := a.store.Load()
	if err := a.offline.Start(item, cfg.DownloadKbps); err != nil {
		return nil, err
	}
	return a.offline.List(), nil
}

// GetDownloads returns the finished offline downloads, newest first.
func (a *App) GetDownloads() []offline.Entry {
	return a.offline.List()
}

// CancelDownload stops an in-flight download.
func (a *App) CancelDownload(videoID string) ([]offline.Entry, error) {
	return a.offline.Cancel(videoID)
}

// RemoveDownload deletes an offline copy from the app's private folder.
func (a *App) RemoveDownload(videoID string) ([]offline.Entry, error) {
	return a.offline.Remove(videoID)
}

// --- Library ----------------------------------------------------------

func (a *App) ToggleLike(item ytm.Item) ([]ytm.Item, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.store.Load()
	found := -1
	for i, it := range cfg.Liked {
		if it.ID == item.ID {
			found = i
			break
		}
	}
	if found >= 0 {
		cfg.Liked = append(cfg.Liked[:found], cfg.Liked[found+1:]...)
	} else {
		cfg.Liked = append([]ytm.Item{item}, cfg.Liked...)
	}
	if err := a.store.Save(a.sanitize(cfg)); err != nil {
		return cfg.Liked, err
	}
	return cfg.Liked, nil
}

func (a *App) AddRecent(item ytm.Item) ([]ytm.Item, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.store.Load()
	out := []ytm.Item{item}
	for _, it := range cfg.Recent {
		if it.ID != item.ID {
			out = append(out, it)
		}
	}
	cfg.Recent = out
	if err := a.store.Save(a.sanitize(cfg)); err != nil {
		return cfg.Recent, err
	}
	return cfg.Recent, nil
}

func (a *App) ClearRecent() ([]ytm.Item, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.store.Load()
	cfg.Recent = []ytm.Item{}
	if err := a.store.Save(cfg); err != nil {
		return nil, err
	}
	return cfg.Recent, nil
}

func (a *App) ToggleSavedPlaylist(item ytm.Item) ([]ytm.Item, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.store.Load()
	found := -1
	for i, it := range cfg.Playlists {
		if it.ID == item.ID {
			found = i
			break
		}
	}
	if found >= 0 {
		cfg.Playlists = append(cfg.Playlists[:found], cfg.Playlists[found+1:]...)
	} else {
		cfg.Playlists = append([]ytm.Item{item}, cfg.Playlists...)
	}
	if err := a.store.Save(a.sanitize(cfg)); err != nil {
		return cfg.Playlists, err
	}
	return cfg.Playlists, nil
}

// --- Backup -----------------------------------------------------------

func (a *App) stateDialogTexts() (title, filename, filter string) {
	if a.store.Load().Lang == "en" {
		return "Save Looply state", "looply-state.txt", "Text file (*.txt)"
	}
	return "Looply durumunu kaydet", "looply-durum.txt", "Metin dosyası (*.txt)"
}

// ExportState asks where to save a text file that holds every preference and
// the user's library. It returns the chosen path, or "" when cancelled.
func (a *App) ExportState() (string, error) {
	if a.ctx == nil {
		return "", errors.New("pencere hazır değil")
	}
	title, filename, filter := a.stateDialogTexts()
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: filename,
		Filters:         []runtime.FileFilter{{DisplayName: filter, Pattern: "*.txt"}},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	text := store.FormatState(a.sanitize(a.store.Load()), AppVersion, time.Now())
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return "", errors.New("durum dosyası yazılamadı")
	}
	return path, nil
}

// ImportState asks for a state file and restores the preferences and library
// stored in it. It returns nil settings when the dialog is cancelled.
func (a *App) ImportState() (*store.Settings, error) {
	if a.ctx == nil {
		return nil, errors.New("pencere hazır değil")
	}
	title, _, filter := a.stateDialogTexts()
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
		Filters: []runtime.FileFilter{
			{DisplayName: filter, Pattern: "*.txt"},
			{DisplayName: "JSON", Pattern: "*.json"},
		},
	})
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("dosya okunamadı")
	}
	s, err := store.ParseState(raw)
	if err != nil {
		return nil, err
	}
	s = a.sanitize(s)
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.store.Save(s); err != nil {
		return nil, err
	}
	a.ytm.SetLanguage(s.Lang)
	a.stream.SetQualityKbps(s.AudioKbps)
	a.applyWindowTheme(s.Theme)
	return &s, nil
}

// --- Misc -------------------------------------------------------------

func (a *App) OpenSite() {
	if a.ctx != nil {
		runtime.BrowserOpenURL(a.ctx, SiteURL)
	}
}

// OpenURL opens an allowlisted external link (for example the lrc.red credit
// shown alongside lyrics) in the user's default browser.
func (a *App) OpenURL(raw string) {
	if a.ctx == nil || raw == "" {
		return
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" {
		return
	}
	switch strings.ToLower(u.Hostname()) {
	case "lrc.red", "www.lrc.red", "lrclib.net", "www.lrclib.net", "looplybeta.gt.tc", "www.looplybeta.gt.tc", "github.com", "www.github.com":
		runtime.BrowserOpenURL(a.ctx, u.String())
	}
}

func (a *App) Version() string { return AppVersion }

// Quit closes the app. The terms screen calls this when the user declines.
func (a *App) Quit() {
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

// ClearCache wipes the user's settings, library and temporary files, then
// restarts Looply so it behaves exactly like a first launch.
func (a *App) ClearCache() error {
	a.mu.Lock()
	a.stream.Clear()
	a.lyrics.Clear()
	a.offline.Clear()
	err := a.store.Reset()
	a.mu.Unlock()
	if err != nil {
		return err
	}
	wipeLocalData()
	go func() {
		// Give the frontend a moment to settle, start a fresh process, then
		// let this one exit so the new window takes over.
		time.Sleep(200 * time.Millisecond)
		if err := relaunch(); err != nil {
			return
		}
		time.Sleep(350 * time.Millisecond)
		if a.ctx != nil {
			runtime.Quit(a.ctx)
		}
	}()
	return nil
}

// wipeLocalData removes downloaded helpers and, where the files are not
// locked, the WebView profile. Failures are expected while the app is
// still running and are ignored.
func wipeLocalData() {
	if dir, err := os.UserCacheDir(); err == nil {
		_ = os.RemoveAll(filepath.Join(dir, "Looply"))
	}
	if dir, err := os.UserConfigDir(); err == nil {
		_ = os.RemoveAll(filepath.Join(dir, "Looply", "offline"))
		_ = os.RemoveAll(filepath.Join(dir, "Looply.exe"))
	}
}

// reqCtx returns a context for outgoing API calls. Timeouts are enforced by
// the HTTP client inside the ytm package so the UI never hangs.
func (a *App) reqCtx() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}
