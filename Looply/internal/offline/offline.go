// Package offline stores app-managed audio downloads for offline listening.
// Files live under %AppData%\Looply\offline with opaque names (<videoID>.<ext>)
// and are indexed in index.json next to them, so they stay inside the app's
// own data folder instead of the user's Music library.
package offline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"Looply/internal/ytm"
)

// Entry is a finished offline download as stored in the index.
type Entry struct {
	ID        string   `json:"id"`
	Item      ytm.Item `json:"item"`
	Quality   int      `json:"quality"`
	Size      int64    `json:"size"`
	Ext       string   `json:"ext"`
	UpdatedAt int64    `json:"updatedAt"`
}

// Status is the progress event sent to the frontend as "download:status".
type Status struct {
	ID       string `json:"id"`
	State    string `json:"state"`
	Progress int    `json:"progress,omitempty"`
	Received int64  `json:"received,omitempty"`
	Total    int64  `json:"total,omitempty"`
	Message  string `json:"message,omitempty"`
	Entry    *Entry `json:"entry,omitempty"`
}

type active struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	stopped bool
}

func (a *active) stop() {
	a.mu.Lock()
	a.stopped = true
	if a.cancel != nil {
		a.cancel()
	}
	a.mu.Unlock()
}

func (a *active) isStopped() bool {
	a.mu.Lock()
	stopped := a.stopped
	a.mu.Unlock()
	return stopped
}

func (a *active) setCancel(c context.CancelFunc) {
	a.mu.Lock()
	a.cancel = c
	stopped := a.stopped
	a.mu.Unlock()
	if stopped {
		c()
	}
}

// Manager owns the offline folder and its background downloads.
type Manager struct {
	dir       string
	indexFile string
	resolve   func(videoID string, quality int) (string, error)
	emitFn    func(Status)

	mu      sync.Mutex
	entries map[string]Entry
	active  map[string]*active
	sem     chan struct{}
}

// New prepares an offline manager for dir. resolve must return a direct audio
// stream URL for the requested quality (0 = automatic).
func New(dir string, resolve func(videoID string, quality int) (string, error), emit func(Status)) *Manager {
	m := &Manager{
		dir:       dir,
		indexFile: filepath.Join(dir, "index.json"),
		resolve:   resolve,
		emitFn:    emit,
		entries:   map[string]Entry{},
		active:    map[string]*active{},
		sem:       make(chan struct{}, 2),
	}
	m.loadIndex()
	return m
}

// Dir returns the folder that holds the offline files.
func (m *Manager) Dir() string { return m.dir }

// NormalizeKbps maps a download quality preference to one of the offered
// targets, falling back to automatic (0) for unknown values.
func NormalizeKbps(kbps int) int {
	switch kbps {
	case 48, 64, 128, 160:
		return kbps
	default:
		return 0
	}
}

func validID(id string) bool { return len(id) == 11 }

// List returns finished downloads newest first.
func (m *Manager) List() []Entry {
	m.mu.Lock()
	out := make([]Entry, 0, len(m.entries))
	for _, e := range m.entries {
		out = append(out, e)
	}
	m.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt > out[j].UpdatedAt })
	return out
}

// LocalURL returns the asset-server route for a finished offline track, or ""
// when no offline copy exists.
func (m *Manager) LocalURL(videoID string) string {
	if !validID(videoID) {
		return ""
	}
	m.mu.Lock()
	e, ok := m.entries[videoID]
	m.mu.Unlock()
	if !ok {
		return ""
	}
	if _, err := os.Stat(filepath.Join(m.dir, videoID+"."+e.Ext)); err != nil {
		return ""
	}
	return "/offline-audio/" + videoID + "." + e.Ext
}

// Start queues a background download of item at the given quality target.
func (m *Manager) Start(item ytm.Item, quality int) error {
	if !validID(item.ID) {
		return errors.New("geçersiz parça kimliği")
	}
	if item.Kind == "" {
		item.Kind = "song"
	}
	quality = NormalizeKbps(quality)

	act := &active{}
	m.mu.Lock()
	if _, busy := m.active[item.ID]; busy {
		m.mu.Unlock()
		return nil
	}
	if e, ok := m.entries[item.ID]; ok {
		if _, err := os.Stat(filepath.Join(m.dir, item.ID+"."+e.Ext)); err == nil {
			m.mu.Unlock()
			return nil
		}
	}
	m.active[item.ID] = act
	m.mu.Unlock()

	m.emit(Status{ID: item.ID, State: "queued"})
	go func() {
		defer func() {
			m.mu.Lock()
			if m.active[item.ID] == act {
				delete(m.active, item.ID)
			}
			m.mu.Unlock()
		}()
		// At most two tracks download at once; the rest wait their turn so a
		// "download all" on a long playlist does not open hundreds of sockets.
		m.sem <- struct{}{}
		defer func() { <-m.sem }()
		m.download(item, quality, act)
	}()
	return nil
}

// Cancel stops an in-flight download. Already finished files stay untouched.
func (m *Manager) Cancel(id string) ([]Entry, error) {
	if !validID(id) {
		return nil, errors.New("geçersiz parça kimliği")
	}
	m.mu.Lock()
	act := m.active[id]
	m.mu.Unlock()
	if act != nil {
		act.stop()
	}
	m.emit(Status{ID: id, State: "idle"})
	return m.List(), nil
}

// Remove deletes an offline copy (and stops a download in progress).
func (m *Manager) Remove(id string) ([]Entry, error) {
	if !validID(id) {
		return nil, errors.New("geçersiz parça kimliği")
	}
	m.mu.Lock()
	act := m.active[id]
	delete(m.active, id)
	old, had := m.entries[id]
	delete(m.entries, id)
	if had {
		m.saveIndexLocked()
	}
	m.mu.Unlock()
	if act != nil {
		act.stop()
	}
	if had {
		if err := os.Remove(filepath.Join(m.dir, id+"."+old.Ext)); err != nil && !os.IsNotExist(err) {
			// The file is probably still held open by the player; put the
			// index entry back so the UI keeps showing it as downloaded.
			m.mu.Lock()
			m.entries[id] = old
			m.saveIndexLocked()
			m.mu.Unlock()
			return m.List(), errors.New("indirme silinemedi")
		}
	}
	_ = os.Remove(filepath.Join(m.dir, "."+id+".part"))
	m.emit(Status{ID: id, State: "removed"})
	return m.List(), nil
}

// Clear cancels every download and deletes the whole offline folder.
func (m *Manager) Clear() {
	m.mu.Lock()
	acts := make([]*active, 0, len(m.active))
	for _, a := range m.active {
		acts = append(acts, a)
	}
	ids := make([]string, 0, len(m.entries))
	for id := range m.entries {
		ids = append(ids, id)
	}
	m.active = map[string]*active{}
	m.entries = map[string]Entry{}
	m.mu.Unlock()
	for _, a := range acts {
		a.stop()
	}
	_ = os.RemoveAll(m.dir)
	for _, id := range ids {
		m.emit(Status{ID: id, State: "removed"})
	}
}

func (m *Manager) download(item ytm.Item, quality int, act *active) {
	id := item.ID
	part := filepath.Join(m.dir, "."+id+".part")
	cleanup := func() {
		_ = os.Remove(part)
	}

	if act.isStopped() {
		m.emit(Status{ID: id, State: "idle"})
		return
	}
	m.emit(Status{ID: id, State: "resolving"})
	streamURL, err := m.resolve(id, quality)
	if err != nil {
		if act.isStopped() {
			m.emit(Status{ID: id, State: "idle"})
			return
		}
		m.emit(Status{ID: id, State: "error", Message: err.Error()})
		return
	}
	if act.isStopped() {
		m.emit(Status{ID: id, State: "idle"})
		return
	}
	ext := extFromURL(streamURL)
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		m.emit(Status{ID: id, State: "error", Message: "indirme klasörü oluşturulamadı"})
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	act.setCancel(cancel)

	if err := os.Remove(part); err != nil && !os.IsNotExist(err) {
		m.emit(Status{ID: id, State: "error", Message: "geçici dosya oluşturulamadı"})
		return
	}

	// Googlevideo throttles a single connection hard (~30 KB/s), so whenever
	// the server supports byte ranges the file is fetched as several parallel
	// chunks. This turns a multi-minute song into a few seconds.
	var received int64
	total, rangesOK := probeRangeSize(ctx, streamURL)
	if rangesOK && total >= 64*1024 {
		received, err = m.downloadParallel(ctx, streamURL, part, total, id, act)
	} else {
		received, err = m.downloadSingle(ctx, streamURL, part, item.Duration, quality, id, act)
	}
	if err != nil {
		cleanup()
		if act.isStopped() || errors.Is(err, context.Canceled) {
			m.emit(Status{ID: id, State: "idle"})
			return
		}
		m.emit(Status{ID: id, State: "error", Message: err.Error()})
		return
	}
	if received == 0 {
		cleanup()
		m.emit(Status{ID: id, State: "error", Message: "boş ses akışı"})
		return
	}

	final := filepath.Join(m.dir, id+"."+ext)
	_ = os.Remove(final)
	if err := os.Rename(part, final); err != nil {
		cleanup()
		m.emit(Status{ID: id, State: "error", Message: "indirme kaydedilemedi"})
		return
	}
	entry := Entry{ID: id, Item: item, Quality: quality, Size: received, Ext: ext, UpdatedAt: time.Now().UnixMilli()}
	m.mu.Lock()
	if act.isStopped() {
		m.mu.Unlock()
		_ = os.Remove(final)
		m.emit(Status{ID: id, State: "idle"})
		return
	}
	m.entries[id] = entry
	m.saveIndexLocked()
	m.mu.Unlock()
	e := entry
	m.emit(Status{ID: id, State: "done", Progress: 100, Entry: &e})
}

// probeRangeSize asks the stream for its length and whether byte ranges are
// supported. Returns (0, false) when the server does not cooperate.
func probeRangeSize(ctx context.Context, streamURL string) (int64, bool) {
	pctx, pcancel := context.WithTimeout(ctx, 8*time.Second)
	defer pcancel()
	req, err := http.NewRequestWithContext(pctx, http.MethodHead, streamURL, nil)
	if err != nil {
		return 0, false
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Encoding", "identity")
	res, err := downloadClient.Do(req)
	if err != nil {
		return 0, false
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 || res.ContentLength <= 0 {
		return 0, false
	}
	ar := strings.ToLower(res.Header.Get("Accept-Ranges"))
	if strings.Contains(ar, "bytes") {
		return res.ContentLength, true
	}
	// Some servers omit Accept-Ranges on HEAD; a one-byte range request is
	// the definitive check.
	rq, err := http.NewRequestWithContext(pctx, http.MethodGet, streamURL, nil)
	if err != nil {
		return 0, false
	}
	rq.Header.Set("User-Agent", userAgent)
	rq.Header.Set("Accept-Encoding", "identity")
	rq.Header.Set("Range", "bytes=0-0")
	rs, err := downloadClient.Do(rq)
	if err != nil {
		return 0, false
	}
	defer rs.Body.Close()
	if rs.StatusCode == http.StatusPartialContent {
		if cr := rs.Header.Get("Content-Range"); cr != "" {
			if i := strings.LastIndex(cr, "/"); i >= 0 {
				var n int64
				if _, err := fmt.Sscanf(cr[i+1:], "%d", &n); err == nil && n > 0 {
					return n, true
				}
			}
		}
	}
	return 0, false
}

// downloadParallel downloads total bytes as parallel HTTP range requests and
// reports aggregate progress.
func (m *Manager) downloadParallel(ctx context.Context, streamURL, part string, total int64, id string, act *active) (int64, error) {
	out, err := os.Create(part)
	if err != nil {
		return 0, errors.New("geçici dosya oluşturulamadı")
	}
	if err := out.Truncate(total); err != nil {
		_ = out.Close()
		return 0, errors.New("geçici dosya oluşturulamadı")
	}

	const workers = 6
	chunk := (total + workers - 1) / workers
	if chunk < 1 {
		chunk = 1
	}
	cctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var received atomic.Int64
	stopProgress := make(chan struct{})
	progressDone := make(chan struct{})
	go func() {
		defer close(progressDone)
		ticker := time.NewTicker(160 * time.Millisecond)
		defer ticker.Stop()
		last := -1
		for {
			select {
			case <-stopProgress:
				return
			case <-cctx.Done():
				return
			case <-ticker.C:
				rec := received.Load()
				p := int(rec * 100 / total)
				if p > 99 {
					p = 99
				}
				if p < 0 {
					p = 0
				}
				if p != last {
					last = p
					m.emit(Status{ID: id, State: "downloading", Progress: p, Received: rec, Total: total})
				}
			}
		}
	}()

	m.emit(Status{ID: id, State: "downloading", Progress: 0, Received: 0, Total: total})

	var wg sync.WaitGroup
	var errMu sync.Mutex
	var firstErr error
	setErr := func(e error) {
		errMu.Lock()
		if firstErr == nil {
			firstErr = e
		}
		errMu.Unlock()
		cancel()
	}

	for i := 0; i < workers; i++ {
		start := int64(i) * chunk
		if start >= total {
			break
		}
		end := start + chunk - 1
		if end >= total {
			end = total - 1
		}
		wg.Add(1)
		go func(start, end int64) {
			defer wg.Done()
			for attempt := 0; attempt < 2; attempt++ {
				if cctx.Err() != nil {
					return
				}
				rq, err := http.NewRequestWithContext(cctx, http.MethodGet, streamURL, nil)
				if err != nil {
					setErr(errors.New("ses akışına ulaşılamadı"))
					return
				}
				rq.Header.Set("User-Agent", userAgent)
				rq.Header.Set("Accept", "*/*")
				rq.Header.Set("Accept-Encoding", "identity")
				rq.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
				rs, err := downloadClient.Do(rq)
				if err != nil {
					if cctx.Err() != nil || act.isStopped() {
						return
					}
					continue
				}
				if rs.StatusCode != http.StatusPartialContent && rs.StatusCode != http.StatusOK {
					rs.Body.Close()
					setErr(fmt.Errorf("HTTP %d", rs.StatusCode))
					return
				}
				if rs.StatusCode == http.StatusOK && end-start+1 != total {
					rs.Body.Close()
					setErr(errors.New("sunucu parçalı indirmeyi desteklemiyor"))
					return
				}
				buf := make([]byte, 64*1024)
				pos := start
				var written int64
				var rerr error
				for {
					if act.isStopped() || cctx.Err() != nil {
						rerr = context.Canceled
						break
					}
					n, e := rs.Body.Read(buf)
					if n > 0 {
						if _, we := out.WriteAt(buf[:n], pos); we != nil {
							rerr = errors.New("diske yazılamadı")
							break
						}
						pos += int64(n)
						written += int64(n)
						received.Add(int64(n))
						if pos > end {
							break
						}
					}
					if e == io.EOF {
						break
					}
					if e != nil {
						rerr = e
						break
					}
				}
				rs.Body.Close()
				if rerr == nil && pos == end+1 {
					return
				}
				// Roll back the partial chunk before retrying.
				received.Add(-written)
				if rerr != nil {
					if cctx.Err() != nil || act.isStopped() {
						return
					}
					if attempt == 1 {
						setErr(errors.New("indirme yarıda kesildi"))
						return
					}
				} else if attempt == 1 {
					setErr(errors.New("indirme yarıda kesildi"))
					return
				}
			}
		}(start, end)
	}
	wg.Wait()
	close(stopProgress)
	<-progressDone

	if firstErr != nil {
		_ = out.Close()
		return 0, firstErr
	}
	if act.isStopped() {
		_ = out.Close()
		return 0, context.Canceled
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return 0, errors.New("diske yazılamadı")
	}
	if err := out.Close(); err != nil {
		return 0, errors.New("diske yazılamadı")
	}
	rec := received.Load()
	if rec != total {
		return 0, errors.New("indirme yarıda kesildi")
	}
	return rec, nil
}

// downloadSingle streams a download over one connection for servers that do
// not support range requests.
func (m *Manager) downloadSingle(ctx context.Context, streamURL, part, duration string, quality int, id string, act *active) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, streamURL, nil)
	if err != nil {
		return 0, errors.New("ses akışına ulaşılamadı")
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "*/*")
	// Ask for the raw body so googlevideo sends a Content-Length instead of a
	// chunked stream; without it progress cannot be measured.
	req.Header.Set("Accept-Encoding", "identity")

	resp, err := downloadClient.Do(req)
	if err != nil {
		if act.isStopped() {
			return 0, context.Canceled
		}
		return 0, errors.New("ses akışına ulaşılamadı")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	total := resp.ContentLength
	if total <= 0 {
		// Fall back to an estimate from the track duration and target bitrate
		// so the UI can still show a percentage on chunked responses.
		total = estimateSize(duration, quality)
	}
	out, err := os.Create(part)
	if err != nil {
		return 0, errors.New("geçici dosya oluşturulamadı")
	}
	m.emit(Status{ID: id, State: "downloading", Progress: 0, Received: 0, Total: total})

	buf := make([]byte, 64*1024)
	var received int64
	lastEmit := time.Time{}
	lastProgress := -1
	for {
		if act.isStopped() {
			_ = out.Close()
			return 0, context.Canceled
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				_ = out.Close()
				return 0, errors.New("diske yazılamadı")
			}
			received += int64(n)
			if time.Since(lastEmit) >= 220*time.Millisecond {
				p := 0
				if total > 0 {
					p = int(received * 100 / total)
					if p > 99 {
						p = 99
					}
					if p < 0 {
						p = 0
					}
				}
				if p != lastProgress || total <= 0 {
					lastProgress = p
					lastEmit = time.Now()
					m.emit(Status{ID: id, State: "downloading", Progress: p, Received: received, Total: total})
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = out.Close()
			if act.isStopped() {
				return 0, context.Canceled
			}
			return 0, errors.New("indirme yarıda kesildi")
		}
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return 0, errors.New("diske yazılamadı")
	}
	if err := out.Close(); err != nil {
		return 0, errors.New("diske yazılamadı")
	}
	return received, nil
}

func (m *Manager) emit(st Status) {
	if m.emitFn != nil {
		m.emitFn(st)
	}
}

func (m *Manager) loadIndex() {
	raw, err := os.ReadFile(m.indexFile)
	if err != nil {
		return
	}
	var list []Entry
	if err := json.Unmarshal(raw, &list); err != nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range list {
		if !validID(e.ID) {
			continue
		}
		if e.Item.ID != e.ID {
			continue
		}
		if e.Item.Kind == "" {
			e.Item.Kind = "song"
		}
		if e.Ext == "" {
			e.Ext = "m4a"
		}
		if _, err := os.Stat(filepath.Join(m.dir, e.ID+"."+e.Ext)); err != nil {
			continue
		}
		e.Quality = NormalizeKbps(e.Quality)
		m.entries[e.ID] = e
	}
}

func (m *Manager) saveIndexLocked() {
	list := make([]Entry, 0, len(m.entries))
	for _, e := range m.entries {
		list = append(list, e)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].UpdatedAt > list[j].UpdatedAt })
	raw, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return
	}
	tmp := m.indexFile + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, m.indexFile)
}

var (
	assetNameRe    = regexp.MustCompile(`^[A-Za-z0-9_-]{11}\.[a-z0-9]{2,5}$`)
	downloadClient = &http.Client{
		Transport: func() http.RoundTripper {
			tr := http.DefaultTransport.(*http.Transport).Clone()
			tr.ResponseHeaderTimeout = 30 * time.Second
			tr.DisableCompression = true
			return tr
		}(),
	}
)

// estimateSize guesses the audio file size in bytes from a "m:ss" / "h:mm:ss"
// duration and the target bitrate (0 = automatic, assumed 128 kbps). It is
// only used when the server does not send Content-Length.
func estimateSize(duration string, quality int) int64 {
	secs := parseDuration(duration)
	if secs <= 0 {
		return 0
	}
	kbps := quality
	if kbps <= 0 {
		kbps = 128
	}
	return secs * int64(kbps) * 1000 / 8
}

func parseDuration(raw string) int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	parts := strings.Split(raw, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0
	}
	var total int64
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return 0
		}
		var n int64
		for _, ch := range p {
			if ch < '0' || ch > '9' {
				return 0
			}
			n = n*10 + int64(ch-'0')
		}
		total = total*60 + n
	}
	return total
}

const (
	assetPrefix = "/offline-audio/"
	userAgent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

// ServeAsset serves an offline audio file when the request targets
// /offline-audio/<videoID>.<ext>. It reports true when it handled the request
// and false when the request belongs to the normal asset server.
func (m *Manager) ServeAsset(w http.ResponseWriter, r *http.Request) bool {
	path := r.URL.Path
	if !strings.HasPrefix(path, assetPrefix) {
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return true
	}
	name := strings.TrimPrefix(path, assetPrefix)
	if !assetNameRe.MatchString(name) {
		http.NotFound(w, r)
		return true
	}
	id := name[:11]
	ext := name[12:]
	m.mu.Lock()
	e, ok := m.entries[id]
	m.mu.Unlock()
	if !ok || e.Ext != ext {
		http.NotFound(w, r)
		return true
	}
	f, err := os.Open(filepath.Join(m.dir, name))
	if err != nil {
		http.NotFound(w, r)
		return true
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return true
	}
	w.Header().Set("Content-Type", contentTypeFor(ext))
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, name, info.ModTime(), f)
	return true
}

func contentTypeFor(ext string) string {
	switch ext {
	case "webm":
		return "audio/webm"
	default:
		return "audio/mp4"
	}
}

func extFromURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "m4a"
	}
	q := u.Query()
	mime := strings.ToLower(q.Get("mime"))
	if strings.Contains(mime, "webm") {
		return "webm"
	}
	if strings.Contains(mime, "mp4") {
		return "m4a"
	}
	itag := q.Get("itag")
	if itag == "249" || itag == "250" || itag == "251" {
		return "webm"
	}
	return "m4a"
}
