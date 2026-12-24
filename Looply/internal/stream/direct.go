package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Direct stream resolution talks to YouTube's own web player endpoints
// instead of spawning yt-dlp and a JavaScript runtime. A short visit to the
// watch page supplies the visitor data and cookies the player call needs;
// the visionOS client then returns audio-only streams without a PO token.
// yt-dlp remains the fallback when the direct path fails.

const (
	youtubeWatchURL   = "https://www.youtube.com/watch?v="
	youtubePlayerURL  = "https://www.youtube.com/youtubei/v1/player?prettyPrint=false"
	chromeUA          = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/156.0.0.0 Safari/537.36"
	safariVisionOSUA  = "Mozilla/5.0 (Macintosh; Intel Mac OS X 15_7_3) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.0 Safari/605.1.15"
	directSessionTTL  = 15 * time.Minute
	directProbeUA     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/156.0.0.0 Safari/537.36"
	directReadLimit   = 6 << 20
	directPlayerLimit = 4 << 20
)

var (
	visitorPatterns = []*regexp.Regexp{
		regexp.MustCompile(`"visitorData":"([^"]+)"`),
		regexp.MustCompile(`visitorData\\":\\"([^\\"]+)`),
	}
)

type ytSession struct {
	visitor    string
	jar        map[string]string
	obtainedAt time.Time
}

type playerClient struct {
	name         string
	version      string
	clientNumber string
	userAgent    string
	extra        map[string]any
}

var playerClients = []playerClient{
	{
		name: "VISIONOS", version: "1.02", clientNumber: "101", userAgent: safariVisionOSUA,
		extra: map[string]any{
			"deviceMake": "Apple", "deviceModel": "RealityDevice17,1",
			"userAgent": safariVisionOSUA, "osName": "visionOS",
			"osVersion": "26.5.23O471", "timeZone": "UTC", "utcOffsetMinutes": 0,
		},
	},
	{
		name: "ANDROID_VR", version: "1.60.19", clientNumber: "28", userAgent: chromeUA,
		extra: map[string]any{
			"androidSdkVersion": 32, "osName": "Android", "osVersion": "12L",
			"deviceMake": "Oculus", "deviceModel": "Quest 3",
		},
	},
}

var directHTTP = &http.Client{
	Timeout:   20 * time.Second,
	Transport: newHTTPTransport(),
}

var directProbeHTTP = &http.Client{
	Timeout:   12 * time.Second,
	Transport: newHTTPTransport(),
}

func newHTTPTransport() *http.Transport {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 64
	tr.MaxIdleConnsPerHost = 16
	tr.IdleConnTimeout = 90 * time.Second
	return tr
}

func cookieHeader(jar map[string]string) string {
	keys := make([]string, 0, len(jar))
	for k := range jar {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+jar[k])
	}
	return strings.Join(parts, "; ")
}

// directSession returns a cached watch-page session or visits the watch page.
func (r *Resolver) directSession(ctx context.Context, videoID string, force bool) *ytSession {
	r.sessMu.Lock()
	if !force && r.sess != nil && time.Since(r.sess.obtainedAt) < directSessionTTL {
		s := r.sess
		r.sessMu.Unlock()
		return s
	}
	r.sessMu.Unlock()

	sess := fetchWatchSession(ctx, videoID)
	r.sessMu.Lock()
	r.sess = sess
	r.sessMu.Unlock()
	return sess
}

func fetchWatchSession(ctx context.Context, videoID string) *ytSession {
	jar := map[string]string{
		"PREF": "hl=en&tz=UTC",
		"SOCS": "CAI",
	}
	sess := &ytSession{jar: jar, obtainedAt: time.Now()}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		youtubeWatchURL+videoID+"&bpctr=9999999999&has_verified=1", nil)
	if err != nil {
		return sess
	}
	req.Header.Set("User-Agent", chromeUA)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-us,en;q=0.5")
	req.Header.Set("Cookie", cookieHeader(jar))
	resp, err := directHTTP.Do(req)
	if err != nil {
		return sess
	}
	defer resp.Body.Close()
	for _, ck := range resp.Cookies() {
		if ck.Name != "" && ck.Value != "" && !strings.HasPrefix(ck.Name, "__Secure-ROLLOUT") {
			jar[ck.Name] = ck.Value
		}
	}
	if resp.StatusCode == http.StatusOK {
		raw, err := io.ReadAll(io.LimitReader(resp.Body, directReadLimit))
		if err == nil {
			page := string(raw)
			for _, re := range visitorPatterns {
				if m := re.FindStringSubmatch(page); len(m) > 1 && m[1] != "" {
					sess.visitor = m[1]
					break
				}
			}
		}
	}
	return sess
}

func (c playerClient) contextMap() map[string]any {
	client := map[string]any{
		"clientName":    c.name,
		"clientVersion": c.version,
		"hl":            "en",
		"gl":            "US",
	}
	for k, v := range c.extra {
		client[k] = v
	}
	return client
}

func playerRequest(ctx context.Context, videoID string, cl playerClient, sess *ytSession, targetKbps int) (string, string) {
	body := map[string]any{
		"context": map[string]any{"client": cl.contextMap()},
		"videoId": videoID,
		"playbackContext": map[string]any{
			"contentPlaybackContext": map[string]any{"html5Preference": "HTML5_PREF_WANTS"},
		},
		"contentCheckOk": true,
		"racyCheckOk":    true,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", err.Error()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, youtubePlayerURL, bytes.NewReader(payload))
	if err != nil {
		return "", err.Error()
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", cl.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-us,en;q=0.5")
	req.Header.Set("X-Youtube-Client-Name", cl.clientNumber)
	req.Header.Set("X-Youtube-Client-Version", cl.version)
	req.Header.Set("Origin", "https://www.youtube.com")
	if sess != nil {
		req.Header.Set("Cookie", cookieHeader(sess.jar))
		if sess.visitor != "" {
			req.Header.Set("X-Goog-Visitor-Id", sess.visitor)
		}
	}
	resp, err := directHTTP.Do(req)
	if err != nil {
		return "", err.Error()
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, directPlayerLimit))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", "beklenmeyen yanıt"
	}
	if ps := asObject(out["playabilityStatus"]); ps != nil {
		if status := asString(ps["status"]); status != "" && status != "OK" {
			if reason := asString(ps["reason"]); reason != "" {
				return "", reason
			}
			return "", status
		}
	}
	url := pickAudioURL(out, targetKbps)
	if url == "" {
		return "", "ses akışı bulunamadı"
	}
	return url, ""
}

func pickAudioURL(jsonBody map[string]any, targetKbps int) string {
	streaming := asObject(jsonBody["streamingData"])
	if streaming == nil {
		return ""
	}
	formats, _ := streaming["adaptiveFormats"].([]any)
	type fmtInfo struct {
		url     string
		itag    int
		mime    string
		bitrate int
	}
	var list []fmtInfo
	for _, f := range formats {
		m := asObject(f)
		if m == nil {
			continue
		}
		mime := asString(m["mimeType"])
		if !strings.HasPrefix(mime, "audio/") {
			continue
		}
		u := asString(m["url"])
		if u == "" {
			continue
		}
		itag, _ := m["itag"].(float64)
		br, _ := m["bitrate"].(float64)
		list = append(list, fmtInfo{url: u, itag: int(itag), mime: mime, bitrate: int(br)})
	}
	if len(list) == 0 {
		return ""
	}
	targetKbps = NormalizeQualityKbps(targetKbps)
	if targetKbps == 0 {
		// Automatic keeps the long-standing 128 kbps AAC default, which
		// plays reliably everywhere, and falls back to the best available.
		for _, f := range list {
			if f.itag == 140 {
				return f.url
			}
		}
		best := -1
		for i, f := range list {
			if strings.HasPrefix(f.mime, "audio/mp4") && (best < 0 || f.bitrate > list[best].bitrate) {
				best = i
			}
		}
		if best >= 0 {
			return list[best].url
		}
		for i, f := range list {
			if best < 0 || f.bitrate > list[best].bitrate {
				best = i
			}
		}
		return list[best].url
	}
	// Prefer YouTube's well-known audio itags for each offered target, then
	// fall back to whichever available stream sits closest to the request.
	var preferred []int
	switch targetKbps {
	case 48:
		preferred = []int{139, 249}
	case 64:
		preferred = []int{250, 249}
	case 128:
		preferred = []int{140, 251}
	case 160:
		preferred = []int{251, 140}
	}
	for _, want := range preferred {
		for _, f := range list {
			if f.itag == want {
				return f.url
			}
		}
	}
	wantBits := targetKbps * 1000
	best := 0
	bestDiff := absInt(list[0].bitrate - wantBits)
	for i := 1; i < len(list); i++ {
		diff := absInt(list[i].bitrate - wantBits)
		if diff < bestDiff || (diff == bestDiff &&
			strings.HasPrefix(list[i].mime, "audio/mp4") && !strings.HasPrefix(list[best].mime, "audio/mp4")) {
			best = i
			bestDiff = diff
		}
	}
	return list[best].url
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func asObject(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func directProbe(rawURL string) error {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Range", "bytes=0-1")
	req.Header.Set("User-Agent", directProbeUA)
	resp, err := directProbeHTTP.Do(req)
	if err != nil {
		return errors.New("ses akışına ulaşılamadı")
	}
	defer resp.Body.Close()
	_, _ = io.CopyN(io.Discard, resp.Body, 2)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("ses akışı reddedildi (HTTP %d)", resp.StatusCode)
	}
	return nil
}

// directResolve tries the direct player flow. The first pass reuses a cached
// watch session; on failure it refreshes the session once before giving up.
func (r *Resolver) directResolve(videoID string, targetKbps int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	var firstReason string
	for attempt := 0; attempt < 2; attempt++ {
		sess := r.directSession(ctx, videoID, attempt > 0)
		for _, cl := range playerClients {
			if ctx.Err() != nil {
				break
			}
			url, reason := playerRequest(ctx, videoID, cl, sess, targetKbps)
			if url != "" {
				if directProbe(url) == nil {
					return url, nil
				}
				if firstReason == "" {
					firstReason = "ses akışı reddedildi"
				}
				continue
			}
			if firstReason == "" && reason != "" {
				firstReason = reason
			}
		}
		if ctx.Err() != nil {
			break
		}
	}
	if firstReason == "" {
		firstReason = "bilinmeyen hata"
	}
	return "", errors.New(firstReason)
}
