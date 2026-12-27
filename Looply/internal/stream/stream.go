// Package stream resolves playable audio URLs with an embedded yt-dlp binary.
// Keeping yt-dlp inside the executable lets Looply ship as a single .exe.
package stream

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed bin/yt-dlp.exe
var ytdlpBinary []byte

type cacheEntry struct {
	url    string
	expiry time.Time
}

type Resolver struct {
	mu      sync.Mutex
	binPath string
	cache   map[string]cacheEntry
	quality int // target audio bitrate in kbps; 0 = automatic

	sessMu sync.Mutex
	sess   *ytSession

	rtOnce sync.Once
	rt     jsRuntime
}

// New prepares the embedded yt-dlp binary (extracting it on first use).
func New() *Resolver {
	return &Resolver{cache: map[string]cacheEntry{}}
}

// NormalizeQualityKbps returns a supported audio quality target, with 0
// meaning automatic selection.
func NormalizeQualityKbps(kbps int) int {
	switch kbps {
	case 48, 64, 128, 160:
		return kbps
	default:
		return 0
	}
}

// SetQualityKbps changes the target audio bitrate. Cached stream URLs were
// resolved for the previous quality and are dropped when the target changes.
func (r *Resolver) SetQualityKbps(kbps int) {
	kbps = NormalizeQualityKbps(kbps)
	r.mu.Lock()
	if r.quality != kbps {
		r.quality = kbps
		r.cache = map[string]cacheEntry{}
	}
	r.mu.Unlock()
}

func (r *Resolver) currentQuality() int {
	r.mu.Lock()
	q := r.quality
	r.mu.Unlock()
	return q
}

func (r *Resolver) ensureBinary() (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.binPath != "" {
		if _, err := os.Stat(r.binPath); err == nil {
			return r.binPath, nil
		}
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "Looply", "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	sum := sha256.Sum256(ytdlpBinary)
	tag := hex.EncodeToString(sum[:6])
	path := filepath.Join(dir, "yt-dlp-"+tag+".exe")
	if _, err := os.Stat(path); err == nil {
		r.binPath = path
		return path, nil
	}
	tmp := path + ".part"
	if err := os.WriteFile(tmp, ytdlpBinary, 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	// Best effort: drop older extracted copies.
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "yt-dlp-") && filepath.Join(dir, e.Name()) != path {
				_ = os.Remove(filepath.Join(dir, e.Name()))
			}
		}
	}
	r.binPath = path
	return path, nil
}

// Resolve returns a direct, time-limited audio URL for a YouTube video id.
func (r *Resolver) Resolve(videoID string) (string, error) {
	r.mu.Lock()
	if e, ok := r.cache[videoID]; ok && time.Now().Before(e.expiry) {
		r.mu.Unlock()
		return e.url, nil
	}
	r.mu.Unlock()
	return r.resolve(videoID)
}

// ResolveFresh drops any cached URL for the track and resolves it again. The
// player calls this when a stream fails to load, because a URL that was
// handed out earlier may have gone stale or been signed for the wrong client.
func (r *Resolver) ResolveFresh(videoID string) (string, error) {
	r.Forget(videoID)
	// Also drop the cached watch session so a retry starts from a clean
	// visitor cookie instead of repeating a request the server just rejected.
	r.sessMu.Lock()
	r.sess = nil
	r.sessMu.Unlock()
	return r.Resolve(videoID)
}

// Forget removes a single cached URL.
func (r *Resolver) Forget(videoID string) {
	r.mu.Lock()
	delete(r.cache, videoID)
	r.mu.Unlock()
}

// clientCandidates is the order in which YouTube player clients are tried.
// yt-dlp's own default order starts with tv_samsung, which now hands out
// googlevideo URLs that answer 403, while the web clients refuse to list
// audio formats without a PO token. The visionOS and embedded clients still
// return working audio-only streams without any token, so they come first.
// Every URL is probed once before it is handed to the audio player.
var clientCandidates = []string{"visionos", "web_embedded", "tv_simply", "web_safari"}

var errNoStream = errors.New("bu parça için oynatılabilir bir ses akışı bulunamadı")

func (r *Resolver) resolve(videoID string) (string, error) {
	url, err := r.resolveAt(videoID, r.currentQuality())
	if err != nil || url == "" {
		return "", err
	}
	r.mu.Lock()
	r.cache[videoID] = cacheEntry{url: url, expiry: time.Now().Add(25 * time.Minute)}
	r.mu.Unlock()
	return url, nil
}

// ResolveFallback resolves the track at the automatic quality regardless of
// the user's quality choice. The player calls it as a last resort when the
// stream picked for the selected bitrate cannot be decoded.
func (r *Resolver) ResolveFallback(videoID string) (string, error) {
	return r.resolveAt(videoID, 0)
}

// ResolveAt resolves a stream at an explicit bitrate target (0 = automatic)
// without touching the playback cache. Offline downloads use it so their
// quality stays independent from the playback quality setting.
func (r *Resolver) ResolveAt(videoID string, quality int) (string, error) {
	return r.resolveAt(videoID, NormalizeQualityKbps(quality))
}

func (r *Resolver) resolveAt(videoID string, quality int) (string, error) {
	// Fast path: talk to YouTube's player endpoints directly (no process
	// spawn, no JS runtime). yt-dlp remains the fallback.
	if url, err := r.directResolve(videoID, quality); err == nil && url != "" {
		return url, nil
	}

	bin, err := r.ensureBinary()
	if err != nil {
		return "", fmt.Errorf("ses motoru hazırlanamadı: %w", err)
	}

	rt := r.runtime()
	var firstErr error
	for _, client := range clientCandidates {
		url, err := runYtdlp(bin, videoID, rt, client, quality)
		if err == nil && url == "" {
			err = errNoStream
		}
		if err == nil {
			// A URL that looks fine can still be rejected by googlevideo
			// (HTTP 403). Probing costs two bytes and keeps a dead URL from
			// ever reaching the player, where it would only show a spinner.
			err = probe(url)
		}
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		return url, nil
	}
	if firstErr != nil {
		return "", firstErr
	}
	return "", errNoStream
}

// probeClient asks googlevideo for the first bytes of a stream. Working URLs
// answer 206 (partial content) or 200; dead ones answer 403.
var probeClient = &http.Client{Timeout: 12 * time.Second}

func probe(url string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Range", "bytes=0-1")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	res, err := probeClient.Do(req)
	if err != nil {
		return errors.New("ses akışına ulaşılamadı")
	}
	defer res.Body.Close()
	_, _ = io.CopyN(io.Discard, res.Body, 2)
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("ses akışı reddedildi (HTTP %d)", res.StatusCode)
	}
	return nil
}

// Clear drops every cached stream URL.
func (r *Resolver) Clear() {
	r.mu.Lock()
	r.cache = map[string]cacheEntry{}
	r.mu.Unlock()
	r.sessMu.Lock()
	r.sess = nil
	r.sessMu.Unlock()
}

func (r *Resolver) runtime() jsRuntime {
	r.rtOnce.Do(func() { r.rt = findJSRuntime() })
	return r.rt
}

type jsRuntime struct {
	name string
	path string
}

func (j jsRuntime) arg() string {
	if j.name == "" {
		return ""
	}
	if j.path != "" {
		return j.name + ":" + j.path
	}
	return j.name
}

// findJSRuntime looks for a JavaScript engine yt-dlp can use. PATH is checked
// first; the usual install folders come next because a GUI app started from
// Explorer does not always inherit the PATH entries of a developer shell.
func findJSRuntime() jsRuntime {
	for _, name := range []string{"node", "deno", "bun", "quickjs"} {
		if p, err := exec.LookPath(name); err == nil {
			return jsRuntime{name: name, path: p}
		}
	}
	for _, c := range runtimeCandidates() {
		if fi, err := os.Stat(c.path); err == nil && !fi.IsDir() {
			return c
		}
	}
	return jsRuntime{}
}

func runtimeCandidates() []jsRuntime {
	var out []jsRuntime
	add := func(name, path string) {
		if path != "" {
			out = append(out, jsRuntime{name: name, path: path})
		}
	}
	if pf := os.Getenv("ProgramFiles"); pf != "" {
		add("node", filepath.Join(pf, "nodejs", "node.exe"))
		add("deno", filepath.Join(pf, "deno", "deno.exe"))
	}
	if pf := os.Getenv("ProgramFiles(x86)"); pf != "" {
		add("node", filepath.Join(pf, "nodejs", "node.exe"))
	}
	if lad := os.Getenv("LOCALAPPDATA"); lad != "" {
		add("node", filepath.Join(lad, "Programs", "nodejs", "node.exe"))
		add("deno", filepath.Join(lad, "Microsoft", "WinGet", "Links", "deno.exe"))
	}
	if ad := os.Getenv("APPDATA"); ad != "" {
		add("node", filepath.Join(ad, "nvm", "current", "node.exe"))
		add("node", filepath.Join(ad, "npm", "node.exe"))
	}
	if pd := os.Getenv("ProgramData"); pd != "" {
		add("node", filepath.Join(pd, "chocolatey", "bin", "node.exe"))
	}
	return out
}

func ytdlpFormat(targetKbps int) string {
	const autoFormat = "bestaudio[ext=m4a]/bestaudio/best"
	targetKbps = NormalizeQualityKbps(targetKbps)
	if targetKbps == 0 {
		return autoFormat
	}
	// Allow a little headroom because nominal bitrates (e.g. 128 kbps AAC)
	// are often reported slightly above their label.
	return fmt.Sprintf("bestaudio[abr<=%d]/bestaudio/best", targetKbps+15)
}

func runYtdlp(bin, videoID string, rt jsRuntime, client string, targetKbps int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	args := make([]string, 0, 14)
	if a := rt.arg(); a != "" {
		args = append(args, "--js-runtimes", a)
	}
	args = append(args,
		"--no-playlist", "--no-warnings", "--no-progress", "--no-config",
		"--extractor-args", "youtube:player_client="+client,
		"-f", ytdlpFormat(targetKbps),
		"-g", "https://music.youtube.com/watch?v="+videoID,
	)
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	hideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", errors.New("ses akışı zaman aşımına uğradı")
		}
		detail := lastLine(stderr.String())
		if detail == "" {
			detail = "bilinmeyen hata"
		}
		return "", fmt.Errorf("parça açılamadı: %s", detail)
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "http://") || strings.HasPrefix(line, "https://") {
			return line, nil
		}
	}
	return "", nil
}

// lastLine returns the last non-empty line of yt-dlp's stderr so errors carry
// a useful reason (geo block, age gate, removed video, ...).
func lastLine(s string) string {
	lines := strings.Split(s, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if l == "" {
			continue
		}
		if len(l) > 180 {
			l = l[:180] + "…"
		}
		return l
	}
	return ""
}
