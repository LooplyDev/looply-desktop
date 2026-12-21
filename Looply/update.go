package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"Looply/internal/updater"
)

// UpdateStatus is sent to the frontend through the "update:status" event and
// returned by CheckForUpdates / GetUpdateStatus.
type UpdateStatus struct {
	State      string `json:"state"` // idle | checking | uptodate | available | downloading | ready | installing | error
	Current    string `json:"current"`
	Latest     string `json:"latest"`
	Progress   int    `json:"progress"`
	Message    string `json:"message"`
	ReleaseURL string `json:"releaseUrl"`
}

const updateEvent = "update:status"

func (a *App) updateText(tr, en string) string {
	if a.store.Load().Lang == "en" {
		return en
	}
	return tr
}

// emitUpdate stores the status and tells the frontend about it.
func (a *App) emitUpdate(st UpdateStatus) UpdateStatus {
	st.Current = AppVersion
	a.updateMu.Lock()
	a.updateState = st
	a.updateMu.Unlock()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, updateEvent, st)
	}
	return st
}

// GetUpdateStatus returns the current updater state without touching the network.
func (a *App) GetUpdateStatus() UpdateStatus {
	a.updateMu.Lock()
	defer a.updateMu.Unlock()
	st := a.updateState
	if st.Current == "" {
		st.Current = AppVersion
	}
	return st
}

// CheckForUpdates asks GitHub Releases for the latest version. When a newer
// release exists the installer is downloaded and applied automatically.
func (a *App) CheckForUpdates() (UpdateStatus, error) {
	a.updateMu.Lock()
	busy := a.updateState.State == "downloading" || a.updateState.State == "ready" || a.updateState.State == "installing"
	current := a.updateState
	a.updateMu.Unlock()
	if busy {
		return current, nil
	}

	a.emitUpdate(UpdateStatus{State: "checking"})
	rel, err := a.latestRelease()
	if err != nil {
		msg := a.updateText("Güncellemeler kontrol edilemedi", "Could not check for updates")
		st := a.emitUpdate(UpdateStatus{State: "error", Message: msg})
		return st, errors.New(msg)
	}
	if rel == nil || rel.Version == "" || updater.CompareVersions(rel.Version, AppVersion) <= 0 {
		return a.emitUpdate(UpdateStatus{
			State:      "uptodate",
			Latest:     AppVersion,
			ReleaseURL: updater.ReleasesPage,
		}), nil
	}

	st := a.emitUpdate(UpdateStatus{
		State:      "downloading",
		Latest:     rel.Version,
		ReleaseURL: rel.HTMLURL,
		Message:    a.updateText("Yeni sürüm indiriliyor: v"+rel.Version, "Downloading new version: v"+rel.Version),
	})
	if rel.AssetURL == "" {
		st = a.emitUpdate(UpdateStatus{
			State:      "error",
			Latest:     rel.Version,
			ReleaseURL: rel.HTMLURL,
			Message:    a.updateText("Kurulum dosyası bulunamadı", "Installer asset not found"),
		})
		return st, errors.New(st.Message)
	}
	go a.downloadAndInstall(rel)
	return st, nil
}

// autoCheckUpdates runs after startup and silently installs newer releases.
func (a *App) autoCheckUpdates() {
	rel, err := a.latestRelease()
	if err != nil || rel == nil || rel.Version == "" {
		return
	}
	if updater.CompareVersions(rel.Version, AppVersion) <= 0 {
		return
	}
	a.updateMu.Lock()
	busy := a.updateState.State == "downloading" || a.updateState.State == "ready" || a.updateState.State == "installing"
	a.updateMu.Unlock()
	if busy {
		return
	}
	if rel.AssetURL == "" {
		a.emitUpdate(UpdateStatus{
			State:      "available",
			Latest:     rel.Version,
			ReleaseURL: rel.HTMLURL,
			Message:    a.updateText("Yeni sürüm var: v"+rel.Version, "New version available: v"+rel.Version),
		})
		return
	}
	a.emitUpdate(UpdateStatus{
		State:      "downloading",
		Latest:     rel.Version,
		ReleaseURL: rel.HTMLURL,
		Message:    a.updateText("Yeni sürüm indiriliyor: v"+rel.Version, "Downloading new version: v"+rel.Version),
	})
	a.downloadAndInstall(rel)
}

func (a *App) latestRelease() (*updater.Release, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return a.updater.Latest(ctx)
}

func (a *App) downloadAndInstall(rel *updater.Release) {
	defer func() {
		if r := recover(); r != nil {
			a.emitUpdate(UpdateStatus{State: "error", Latest: rel.Version, ReleaseURL: rel.HTMLURL,
				Message: a.updateText("Güncelleme kurulamadı", "Could not install the update")})
		}
	}()

	dir, err := updateDownloadDir()
	if err != nil {
		a.emitUpdate(UpdateStatus{State: "error", Latest: rel.Version, ReleaseURL: rel.HTMLURL, Message: err.Error()})
		return
	}
	lastPct := -1
	path, err := a.updater.Download(context.Background(), rel, dir, func(done, total int64) {
		if total <= 0 {
			return
		}
		pct := int(done * 100 / total)
		if pct/5 == lastPct/5 && pct != 100 {
			return
		}
		lastPct = pct
		a.emitUpdate(UpdateStatus{
			State:      "downloading",
			Latest:     rel.Version,
			Progress:   pct,
			ReleaseURL: rel.HTMLURL,
			Message:    a.updateText("Yeni sürüm indiriliyor: v"+rel.Version, "Downloading new version: v"+rel.Version),
		})
	})
	if err != nil {
		a.emitUpdate(UpdateStatus{
			State:      "error",
			Latest:     rel.Version,
			ReleaseURL: rel.HTMLURL,
			Message:    a.updateText("Güncelleme indirilemedi", "Could not download the update"),
		})
		return
	}

	a.emitUpdate(UpdateStatus{
		State:      "ready",
		Latest:     rel.Version,
		Progress:   100,
		ReleaseURL: rel.HTMLURL,
		Message:    a.updateText("Güncelleme hazır: v"+rel.Version, "Update ready: v"+rel.Version),
	})

	if err := stageInstall(path); err != nil {
		a.emitUpdate(UpdateStatus{
			State:      "error",
			Latest:     rel.Version,
			Progress:   100,
			ReleaseURL: rel.HTMLURL,
			Message:    a.updateText("Güncelleme başlatılamadı", "Could not start the update"),
		})
		return
	}

	a.emitUpdate(UpdateStatus{
		State:      "installing",
		Latest:     rel.Version,
		Progress:   100,
		ReleaseURL: rel.HTMLURL,
		Message:    a.updateText("Güncelleme kuruluyor, uygulama yeniden başlatılıyor…", "Installing update, restarting the app…"),
	})
	time.Sleep(900 * time.Millisecond)
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

func updateDownloadDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil || cache == "" {
		cache = os.TempDir()
	}
	return filepath.Join(cache, "Looply", "updates"), nil
}

// updateInstallTarget guesses where the installer will place Looply.exe.
func updateInstallTarget() string {
	if exe, err := os.Executable(); err == nil && exe != "" {
		lower := strings.ToLower(exe)
		if strings.Contains(lower, `\program files\`) || strings.Contains(lower, `\appdata\local\programs\`) {
			return exe
		}
	}
	if dir := os.Getenv("ProgramFiles"); dir != "" {
		return filepath.Join(dir, "Looply", "Looply", "Looply.exe")
	}
	return filepath.Join(`C:\Program Files`, "Looply", "Looply", "Looply.exe")
}

// OpenReleases opens the GitHub Releases page in the default browser.
func (a *App) OpenReleases() {
	if a.ctx != nil {
		runtime.BrowserOpenURL(a.ctx, updater.ReleasesPage)
	}
}
