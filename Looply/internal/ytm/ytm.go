// Package ytm is a small, dependency-free client for YouTube Music's
// internal (InnerTube) WEB_REMIX API. It needs no API key and no login.
package ytm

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
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	baseURL              = "https://music.youtube.com/youtubei/v1/"
	clientName           = "WEB_REMIX"
	defaultClientVersion = "1.20240701.01.00"
	sessionTTL           = 30 * time.Minute
	innerTubeUA          = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

var (
	reInnerTubeKey     = regexp.MustCompile(`"INNERTUBE_API_KEY":"([^"]+)"`)
	reInnerTubeVersion = regexp.MustCompile(`"INNERTUBE_CLIENT_VERSION":"([^"]+)"`)
	reVisitorData      = regexp.MustCompile(`"visitorData":"([^"]+)"`)
)

// Kinds of items returned by the API.
const (
	KindSong     = "song"
	KindAlbum    = "album"
	KindPlaylist = "playlist"
	KindArtist   = "artist"
)

type Item struct {
	Kind     string `json:"kind"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Artist   string `json:"artist,omitempty"`
	Album    string `json:"album,omitempty"`
	Duration string `json:"duration,omitempty"`
	Thumb    string `json:"thumb"`
	Plays    string `json:"plays,omitempty"`
	Meta     string `json:"meta,omitempty"`
	Author   string `json:"author,omitempty"`
	Explicit bool   `json:"explicit,omitempty"`
}

type Section struct {
	Title string `json:"title"`
	Items []Item `json:"items"`
}

type HomeResult struct {
	Sections []Section `json:"sections"`
}

type Collection struct {
	Kind        string `json:"kind"`
	ID          string `json:"id"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	Meta        string `json:"meta"`
	Thumb       string `json:"thumb"`
	Tracks      []Item `json:"tracks"`
}

type ArtistResult struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Subtitle string `json:"subtitle"`
	Thumb    string `json:"thumb"`
	Tracks   []Item `json:"tracks"`
	Albums   []Item `json:"albums"`
	Singles  []Item `json:"singles"`
}

type Client struct {
	http *http.Client
	hl   string
	gl   string

	sessionMu sync.Mutex
	session   *ytmSession

	cacheMu sync.Mutex
	cache   map[string]responseCacheEntry
}

type responseCacheEntry struct {
	raw     []byte
	expires time.Time
}

type ytmSession struct {
	apiKey     string
	version    string
	visitor    string
	cookie     string
	obtainedAt time.Time
}

func New(lang string) *Client {
	hl := "tr"
	gl := "TR"
	switch strings.ToLower(lang) {
	case "en":
		hl, gl = "en", "US"
	case "de":
		hl, gl = "de", "DE"
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 100
	tr.MaxIdleConnsPerHost = 32
	tr.IdleConnTimeout = 90 * time.Second
	return &Client{
		http:  &http.Client{Timeout: 20 * time.Second, Transport: tr},
		hl:    hl,
		gl:    gl,
		cache: make(map[string]responseCacheEntry),
	}
}

// ClearCache drops cached InnerTube responses so the next call is fresh.
func (c *Client) ClearCache() {
	c.cacheMu.Lock()
	c.cache = make(map[string]responseCacheEntry)
	c.cacheMu.Unlock()
}

func responseTTL(endpoint string) time.Duration {
	switch endpoint {
	case "browse":
		return 10 * time.Minute
	case "search", "music/get_search_suggestions":
		return 5 * time.Minute
	case "next":
		return 3 * time.Minute
	}
	return 0
}

// SetLanguage switches the content language (hl/gl) used for API responses.
func (c *Client) SetLanguage(lang string) {
	switch strings.ToLower(lang) {
	case "en":
		c.hl, c.gl = "en", "US"
	case "de":
		c.hl, c.gl = "de", "DE"
	default:
		c.hl, c.gl = "tr", "TR"
	}
	c.ClearCache()
}

func (c *Client) acceptLanguage() string {
	switch c.hl {
	case "en":
		return "en-US,en;q=0.9"
	case "de":
		return "de-DE,de;q=0.9,en;q=0.8"
	default:
		return "tr-TR,tr;q=0.9,en;q=0.8"
	}
}

// The music.youtube.com page advertises the current WEB_REMIX client version,
// API key and visitor/consent cookies. Hardcoding these goes stale quickly and
// YouTube answers with HTTP 403, so they are read from the page (and refreshed
// when a request is rejected).
func (c *Client) currentSession(ctx context.Context, forceRefresh bool) *ytmSession {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	if !forceRefresh && c.session != nil && time.Since(c.session.obtainedAt) < sessionTTL {
		return c.session
	}
	c.session = c.fetchSession(ctx)
	return c.session
}

func (c *Client) fetchSession(ctx context.Context) *ytmSession {
	jar := map[string]string{
		"PREF": "hl=en&tz=UTC",
		"SOCS": "CAI",
	}
	cookieHeader := func() string {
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

	apiKey := ""
	version := defaultClientVersion
	visitor := ""
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://music.youtube.com/", nil)
	if err == nil {
		req.Header.Set("User-Agent", innerTubeUA)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("Accept-Language", c.acceptLanguage())
		req.Header.Set("Cookie", cookieHeader())
		resp, err := c.http.Do(req)
		if err == nil {
			defer resp.Body.Close()
			for _, ck := range resp.Cookies() {
				if ck.Name != "" && ck.Value != "" {
					jar[ck.Name] = ck.Value
				}
			}
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				raw, err := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
				if err == nil {
					html := string(raw)
					if m := reInnerTubeKey.FindStringSubmatch(html); len(m) > 1 {
						apiKey = m[1]
					}
					if m := reInnerTubeVersion.FindStringSubmatch(html); len(m) > 1 && m[1] != "" {
						version = m[1]
					}
					if m := reVisitorData.FindStringSubmatch(html); len(m) > 1 {
						visitor = m[1]
					}
				}
			}
		}
	}
	return &ytmSession{
		apiKey:     apiKey,
		version:    version,
		visitor:    visitor,
		cookie:     cookieHeader(),
		obtainedAt: time.Now(),
	}
}

func (c *Client) ctxMap(s *ytmSession) map[string]any {
	client := map[string]any{
		"clientName":    clientName,
		"clientVersion": s.version,
		"hl":            c.hl,
		"gl":            c.gl,
	}
	if s.visitor != "" {
		client["visitorData"] = s.visitor
	}
	return map[string]any{"client": client}
}

func sleepCtx(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// post sends an InnerTube request. A rejected session is refreshed once, and
// transient network failures / 429 / 5xx responses get one short retry.
func (c *Client) post(ctx context.Context, endpoint string, body map[string]any) (map[string]any, error) {
	cacheKey := ""
	if ttl := responseTTL(endpoint); ttl > 0 {
		if keyRaw, err := json.Marshal(body); err == nil {
			cacheKey = endpoint + "\x00" + c.hl + "|" + c.gl + "\x00" + string(keyRaw)
			c.cacheMu.Lock()
			if e, ok := c.cache[cacheKey]; ok {
				if time.Now().Before(e.expires) {
					raw := e.raw
					c.cacheMu.Unlock()
					var cached map[string]any
					if json.Unmarshal(raw, &cached) == nil {
						return cached, nil
					}
				} else {
					delete(c.cache, cacheKey)
				}
			}
			c.cacheMu.Unlock()
		}
	}
	refreshed := false
	transientRetries := 0
	attemptsLeft := 3
	var lastErr error
	for attemptsLeft > 0 {
		attemptsLeft--
		s := c.currentSession(ctx, false)
		body["context"] = c.ctxMap(s)
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		url := baseURL + endpoint + "?prettyPrint=false"
		if s.apiKey != "" {
			url += "&key=" + s.apiKey
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Accept-Language", c.acceptLanguage())
		req.Header.Set("User-Agent", innerTubeUA)
		req.Header.Set("Origin", "https://music.youtube.com")
		req.Header.Set("Referer", "https://music.youtube.com/")
		req.Header.Set("X-Youtube-Client-Name", "67")
		req.Header.Set("X-Youtube-Client-Version", s.version)
		if s.visitor != "" {
			req.Header.Set("X-Goog-Visitor-Id", s.visitor)
		}
		if s.cookie != "" {
			req.Header.Set("Cookie", s.cookie)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			if transientRetries < 1 {
				transientRetries++
				attemptsLeft++
				sleepCtx(ctx, 350*time.Millisecond)
				continue
			}
			break
		}
		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		if refreshed == false && (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden) {
			refreshed = true
			c.currentSession(ctx, true)
			attemptsLeft++
			continue
		}
		if (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) && transientRetries < 1 {
			transientRetries++
			attemptsLeft++
			sleepCtx(ctx, 450*time.Millisecond)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("müzik servisi %d döndürdü", resp.StatusCode)
		}
		if readErr != nil {
			return nil, readErr
		}
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, errors.New("müzik servisi beklenmeyen bir yanıt döndürdü")
		}
		if cacheKey != "" && len(raw) <= 2<<20 {
			if ttl := responseTTL(endpoint); ttl > 0 {
				now := time.Now()
				c.cacheMu.Lock()
				if len(c.cache) >= 300 {
					for k, e := range c.cache {
						if now.After(e.expires) {
							delete(c.cache, k)
						}
					}
					if len(c.cache) >= 300 {
						c.cache = make(map[string]responseCacheEntry)
					}
				}
				c.cache[cacheKey] = responseCacheEntry{raw: raw, expires: now.Add(ttl)}
				c.cacheMu.Unlock()
			}
		}
		return out, nil
	}
	if lastErr != nil {
		return nil, fmt.Errorf("müzik servisine ulaşılamadı: %w", lastErr)
	}
	return nil, errors.New("müzik servisine ulaşılamadı")
}

// ---------------------------------------------------------------- helpers

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func asSlice(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func dig(v any, path ...string) any {
	cur := v
	for _, k := range path {
		m := asMap(cur)
		if m == nil {
			return nil
		}
		cur = m[k]
	}
	return cur
}

func text(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	m := asMap(v)
	if m == nil {
		return ""
	}
	if s, ok := m["simpleText"].(string); ok {
		return s
	}
	if runs := asSlice(m["runs"]); len(runs) > 0 {
		var b strings.Builder
		for _, r := range runs {
			b.WriteString(str(r.(map[string]any)["text"]))
		}
		return b.String()
	}
	return ""
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func findAll(v any, key string) []map[string]any {
	var out []map[string]any
	var walk func(any)
	walk = func(x any) {
		switch t := x.(type) {
		case map[string]any:
			if sub, ok := t[key]; ok {
				if m := asMap(sub); m != nil {
					out = append(out, m)
				} else if arr := asSlice(sub); arr != nil {
					for _, e := range arr {
						if m := asMap(e); m != nil {
							out = append(out, m)
						}
					}
				}
			}
			for _, vv := range t {
				walk(vv)
			}
		case []any:
			for _, e := range t {
				walk(e)
			}
		}
	}
	walk(v)
	return out
}

func findFirst(v any, key string) map[string]any {
	all := findAll(v, key)
	if len(all) == 0 {
		return nil
	}
	return all[0]
}

func thumbFrom(v any) string {
	if v == nil {
		return ""
	}
	m := asMap(v)
	if m == nil {
		return ""
	}
	for _, candidate := range []any{
		dig(m, "musicThumbnailRenderer", "thumbnail", "thumbnails"),
		dig(m, "thumbnailRenderer", "musicThumbnailRenderer", "thumbnail", "thumbnails"),
		dig(m, "croppedSquareThumbnailRenderer", "thumbnail", "thumbnails"),
		m["thumbnails"],
	} {
		arr := asSlice(candidate)
		if len(arr) == 0 {
			continue
		}
		last := asMap(arr[len(arr)-1])
		if u := str(last["url"]); u != "" {
			return upscaleThumb(u)
		}
	}
	return ""
}

// upscaleThumb asks Google's image CDN for a larger rendition where possible.
func upscaleThumb(u string) string {
	if strings.Contains(u, "googleusercontent.com") {
		re := regexp.MustCompile(`=w\d+-h\d+`)
		if re.MatchString(u) {
			return re.ReplaceAllString(u, "=w544-h544-l90-rj")
		}
	}
	if strings.Contains(u, "ytimg.com/vi/") {
		return strings.Replace(u, "hqdefault", "hqdefault", 1)
	}
	return u
}

func joinRuns(v any, sep string) string {
	var parts []string
	for _, r := range asSlice(dig(v, "runs")) {
		rm := asMap(r)
		if t := str(rm["text"]); strings.TrimSpace(t) != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, sep)
}

var durRe = regexp.MustCompile(`^\d{1,2}:\d{2}(:\d{2})?$`)

func isDuration(s string) bool { return durRe.MatchString(strings.TrimSpace(s)) }

func durationSeconds(s string) int {
	parts := strings.Split(strings.TrimSpace(s), ":")
	total := 0
	for _, p := range parts {
		n, _ := strconv.Atoi(p)
		total = total*60 + n
	}
	return total
}

// ---------------------------------------------------------------- parsing

func kindFromRefs(watchID, watchPlaylistID, browseID, pageType string) (string, string) {
	switch {
	case strings.HasPrefix(browseID, "MPREb_"):
		return KindAlbum, browseID
	case pageType == "MUSIC_PAGE_TYPE_ALBUM" && strings.HasPrefix(browseID, "MPREb_"):
		return KindAlbum, browseID
	case strings.HasPrefix(browseID, "VL"):
		return KindPlaylist, strings.TrimPrefix(browseID, "VL")
	case strings.HasPrefix(browseID, "MPLA"):
		return KindPlaylist, browseID
	case strings.HasPrefix(browseID, "UC") || strings.HasPrefix(browseID, "HC"):
		return KindArtist, browseID
	case pageType == "MUSIC_PAGE_TYPE_PLAYLIST" && watchPlaylistID != "":
		return KindPlaylist, watchPlaylistID
	case watchID != "":
		return KindSong, watchID
	case watchPlaylistID != "":
		return KindPlaylist, watchPlaylistID
	}
	return "", ""
}

func pageTypeOfRun(rm map[string]any) string {
	if b := asMap(dig(rm, "navigationEndpoint", "browseEndpoint")); b != nil {
		return str(dig(b, "browseEndpointContextSupportedConfigs", "browseEndpointContextMusicConfig", "pageType"))
	}
	return ""
}

// parseSubtitle turns the second flex column into clean, human-readable text.
// YouTube returns runs such as ["Gesaffelstein", " ve ", "The Weeknd", " • ",
// "Hyperion", " • ", "3:23"]; we join them back into full phrases, then split
// on the bullet so artists stay grouped ("A, B ve C") and metadata is lifted
// into structured fields (artist, album, duration, plays).
func parseSubtitle(txt map[string]any, it *Item) string {
	runs := asSlice(txt["runs"])
	var segs []struct {
		text string
		page string
	}
	cur := 0
	segs = append(segs, struct {
		text string
		page string
	}{})
	for _, r := range runs {
		rm := asMap(r)
		raw := str(rm["text"])
		pieces := strings.Split(raw, "\u2022")
		for i, piece := range pieces {
			if i > 0 {
				segs = append(segs, struct {
					text string
					page string
				}{})
				cur++
			}
			segs[cur].text += piece
			if pt := pageTypeOfRun(rm); pt != "" && segs[cur].page == "" {
				segs[cur].page = pt
			}
		}
	}
	if len(runs) == 0 {
		if t := strings.TrimSpace(str(txt["simpleText"])); t != "" {
			return t
		}
	}

	var parts []string
	for _, sg := range segs {
		t := strings.Join(strings.Fields(sg.text), " ")
		if t == "" {
			continue
		}
		if isDuration(t) {
			if it.Duration == "" {
				it.Duration = t
			}
			continue
		}
		if looksLikePlays(t) {
			if it.Plays == "" {
				it.Plays = t
			}
			continue
		}
		switch sg.page {
		case "MUSIC_PAGE_TYPE_ALBUM":
			if it.Album == "" {
				it.Album = t
			}
		case "MUSIC_PAGE_TYPE_ARTIST":
			if it.Artist == "" {
				it.Artist = t
			}
		case "MUSIC_PAGE_TYPE_USER_CHANNEL":
			if it.Author == "" {
				it.Author = t
			}
		case "MUSIC_PAGE_TYPE_PLAYLIST":
			// "Çalma listesi" style label, keep as-is.
		}
		parts = append(parts, t)
	}
	sub := strings.Join(parts, " \u2022 ")
	if it.Plays != "" {
		if sub != "" {
			sub += " \u2022 " + it.Plays
		} else {
			sub = it.Plays
		}
	}
	return sub
}

func parseResponsiveListItem(m map[string]any) (Item, bool) {
	it := Item{Thumb: thumbFrom(m["thumbnail"])}
	cols := asSlice(m["flexColumns"])
	if len(cols) == 0 {
		return it, false
	}
	col0 := dig(cols[0], "musicResponsiveListItemFlexColumnRenderer", "text")
	it.Title = text(col0)
	var watchID, watchPl, browseID, pageType string
	for _, r := range asSlice(asMap(col0)["runs"]) {
		rm := asMap(r)
		if w := asMap(dig(rm, "navigationEndpoint", "watchEndpoint")); w != nil {
			if watchID == "" {
				watchID = str(w["videoId"])
			}
			if watchPl == "" {
				watchPl = str(w["playlistId"])
			}
		}
		if b := asMap(dig(rm, "navigationEndpoint", "browseEndpoint")); b != nil {
			browseID = str(b["browseId"])
			pageType = str(dig(b, "browseEndpointContextSupportedConfigs", "browseEndpointContextMusicConfig", "pageType"))
		}
	}
	if it.Title == "" {
		return it, false
	}
	// Album / artist / playlist rows carry their target on the item itself,
	// songs carry it on the title run.
	if browseID == "" {
		if b := asMap(dig(m, "navigationEndpoint", "browseEndpoint")); b != nil {
			browseID = str(b["browseId"])
			pageType = str(dig(b, "browseEndpointContextSupportedConfigs", "browseEndpointContextMusicConfig", "pageType"))
		}
	}
	if watchID == "" {
		if w := asMap(dig(m, "navigationEndpoint", "watchEndpoint")); w != nil {
			watchID = str(w["videoId"])
			if watchPl == "" {
				watchPl = str(w["playlistId"])
			}
		}
	}

	if len(cols) > 1 {
		txt := asMap(dig(cols[1], "musicResponsiveListItemFlexColumnRenderer", "text"))
		it.Subtitle = parseSubtitle(txt, &it)
	}
	// Fixed column carries the duration in album/playlist track lists.
	if fixed := findFirst(m, "musicResponsiveListItemFixedColumnRenderer"); fixed != nil && it.Duration == "" {
		if t := text(fixed["text"]); isDuration(t) {
			it.Duration = t
		}
	}

	kind, id := kindFromRefs(watchID, watchPl, browseID, pageType)
	if kind == "" {
		if vid := str(dig(m, "playlistItemData", "videoId")); vid != "" {
			kind, id = KindSong, vid
		}
	}
	if kind == "" || id == "" {
		return it, false
	}
	it.Kind, it.ID = kind, id
	if it.Kind == KindSong && it.Artist == "" && it.Subtitle != "" {
		it.Artist = strings.Split(it.Subtitle, " \u2022 ")[0]
	}
	return it, true
}

func looksLikePlays(s string) bool {
	l := strings.ToLower(s)
	for _, k := range []string{"dinlenme", "görüntüleme", "play", "view", "abone", "subscriber", "aylık kitle", "aylık dinleyici", "monthly", "listener"} {
		if strings.Contains(l, k) {
			return true
		}
	}
	return false
}

func parseTwoRowItem(m map[string]any) (Item, bool) {
	it := Item{}
	it.Title = text(m["title"])
	if it.Title == "" {
		return it, false
	}
	it.Subtitle = joinRuns(m["subtitle"], "")
	it.Thumb = thumbFrom(m["thumbnailRenderer"])
	var watchID, watchPl, browseID, pageType string
	if w := asMap(dig(m, "navigationEndpoint", "watchEndpoint")); w != nil {
		watchID = str(w["videoId"])
		watchPl = str(w["playlistId"])
	}
	if b := asMap(dig(m, "navigationEndpoint", "browseEndpoint")); b != nil {
		browseID = str(b["browseId"])
		pageType = str(dig(b, "browseEndpointContextSupportedConfigs", "browseEndpointContextMusicConfig", "pageType"))
	}
	kind, id := kindFromRefs(watchID, watchPl, browseID, pageType)
	if kind == "" || id == "" {
		return it, false
	}
	it.Kind, it.ID = kind, id
	return it, true
}

// ---------------------------------------------------------------- API calls

var filterKinds = map[string]string{
	"songs":     KindSong,
	"albums":    KindAlbum,
	"artists":   KindArtist,
	"playlists": KindPlaylist,
}

var filterParams = map[string]string{
	"songs":     "EgWKAQIIAWoKEAkQBRAKEAMQBA%3D%3D",
	"albums":    "EgWKAQIYAWoKEAkQChAFEAMQBA%3D%3D",
	"artists":   "EgWKAQIgAWoKEAkQChAFEAMQBA%3D%3D",
	"playlists": "EgWKAQIoAWoKEAkQChAFEAMQBA%3D%3D",
	"videos":    "EgWKAQIQAWoKEAkQChAFEAMQBA%3D%3D",
}

// Search queries YouTube Music. filter may be "", "songs", "albums",
// "artists", "playlists" or "videos".
func (c *Client) Search(ctx context.Context, query, filter string) ([]Item, error) {
	body := map[string]any{"query": query}
	if p, ok := filterParams[filter]; ok {
		body["params"] = p
	}
	raw, err := c.post(ctx, "search", body)
	if err != nil {
		return nil, err
	}
	var out []Item
	for _, m := range findAll(raw, "musicResponsiveListItemRenderer") {
		if it, ok := parseResponsiveListItem(m); ok {
			if want, ok := filterKinds[filter]; ok && it.Kind != want {
				continue
			}
			out = append(out, it)
		}
	}
	return out, nil
}

// Suggestions returns search autocomplete strings.
func (c *Client) Suggestions(ctx context.Context, query string) ([]string, error) {
	raw, err := c.post(ctx, "music/get_search_suggestions", map[string]any{"input": query})
	if err != nil {
		return nil, err
	}
	var out []string
	seen := map[string]bool{}
	for _, s := range findAll(raw, "searchSuggestionRenderer") {
		t := text(s["suggestion"])
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
		if len(out) >= 8 {
			break
		}
	}
	return out, nil
}

// Home returns the shelves shown on the home screen. YouTube Music's own
// mixes, editorial lists and album auto-playlists are deliberately left out:
// the feed only recommends playlists created and shared by the community.
func (c *Client) Home(ctx context.Context) (*HomeResult, error) {
	shelves := communityShelves(c.hl)
	topics := songShelfQueries(c.hl)

	var (
		wg       sync.WaitGroup
		homeSecs []Section
		results  = make([][]Item, len(shelves))
		songHits = make([][]Item, len(topics))
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		if raw, err := c.post(ctx, "browse", map[string]any{"browseId": "FEmusic_home"}); err == nil {
			homeSecs = homeSections(raw)
		}
	}()
	for i, sh := range shelves {
		wg.Add(1)
		go func(i int, q string) {
			defer wg.Done()
			if items, err := c.Search(ctx, q, "playlists"); err == nil {
				results[i] = items
			}
		}(i, sh.query)
	}
	for i, q := range topics {
		wg.Add(1)
		go func(i int, q string) {
			defer wg.Done()
			if items, err := c.Search(ctx, q, "songs"); err == nil {
				songHits[i] = items
			}
		}(i, q)
	}
	wg.Wait()

	res := &HomeResult{}
	seen := map[string]bool{}
	seenSongs := map[string]bool{}

	// The very first shelf holds individual tracks rather than playlists. The
	// hits of every topic are interleaved so one query cannot dominate the row.
	maxLen := 0
	for _, hits := range songHits {
		if len(hits) > maxLen {
			maxLen = len(hits)
		}
	}
	var top []Item
	for n := 0; n < maxLen && len(top) < songShelfSize; n++ {
		for _, hits := range songHits {
			if n >= len(hits) {
				continue
			}
			it := hits[n]
			if it.Kind != KindSong || it.ID == "" || seenSongs[it.ID] {
				continue
			}
			seenSongs[it.ID] = true
			top = append(top, it)
			if len(top) >= songShelfSize {
				break
			}
		}
	}
	if len(top) > 0 {
		res.Sections = append(res.Sections, Section{Title: songShelfTitle(c.hl), Items: top})
	}
	// The home feed occasionally carries a community shelf of its own; keep
	// it when it is big enough to stand on its own.
	for _, sec := range homeSecs {
		var keep []Item
		for _, it := range sec.Items {
			if isCommunityPlaylist(it) && !seen[it.ID] {
				seen[it.ID] = true
				keep = append(keep, it)
			}
		}
		if len(keep) >= 4 {
			res.Sections = append(res.Sections, Section{Title: sec.Title, Items: keep})
		}
	}
	for i, sh := range shelves {
		var items []Item
		for _, it := range results[i] {
			if !isCommunityPlaylist(it) || seen[it.ID] {
				continue
			}
			seen[it.ID] = true
			items = append(items, it)
			if len(items) >= 12 {
				break
			}
		}
		if len(items) > 0 {
			res.Sections = append(res.Sections, Section{Title: sh.title, Items: items})
		}
	}
	if len(res.Sections) == 0 {
		return nil, errors.New("müzik servisine ulaşılamadı")
	}
	return res, nil
}

// songShelfSize caps how many single tracks the home screen's first row holds.
const songShelfSize = 16

// songShelfTitle is the localised heading of the single-track shelf.
func songShelfTitle(hl string) string {
	switch strings.ToLower(hl) {
	case "en":
		return "Songs for you"
	case "de":
		return "Lieder für dich"
	}
	return "Şarkı önerileri"
}

// songShelfQueries lists the searches whose song results feed the first row.
func songShelfQueries(hl string) []string {
	switch strings.ToLower(hl) {
	case "en":
		return []string{"popular songs", "pop hits", "hip hop songs", "rock songs", "acoustic songs", "lofi songs"}
	case "de":
		return []string{"beliebte Lieder", "pop hits", "deutschrap", "rock songs", "akustik", "lofi"}
	}
	return []string{"popüler şarkılar", "türkçe pop", "türkçe rap", "rock şarkıları", "akustik", "lofi"}
}

type communityShelf struct{ title, query string }

// communityShelves lists the topic shelves of the home screen for a language.
func communityShelves(hl string) []communityShelf {
	switch strings.ToLower(hl) {
	case "en":
		return []communityShelf{
			{"Community pop picks", "pop"},
			{"Hip-hop & rap", "hip hop"},
			{"Rock", "rock"},
			{"Lo-fi & focus", "lo-fi"},
			{"Late night", "late night"},
			{"90s & 2000s", "90s"},
			{"Acoustic", "acoustic"},
			{"Jazz", "jazz"},
		}
	case "de":
		return []communityShelf{
			{"Pop aus der Community", "pop"},
			{"Hip-Hop & Rap", "hip hop"},
			{"Rock", "rock"},
			{"Lo-fi & Fokus", "lo-fi"},
			{"Späte Stunden", "late night"},
			{"90er & 2000er", "90er"},
			{"Akustik", "akustik"},
			{"Jazz", "jazz"},
		}
	}
	return []communityShelf{
		{"Türkçe pop", "türkçe pop"},
		{"Türkçe rap", "türkçe rap"},
		{"Rock", "rock"},
		{"Arabesk", "arabesk"},
		{"Lo-fi & odaklanma", "lofi"},
		{"Gece listeleri", "gece"},
		{"90'lar", "90lar"},
		{"Akustik", "akustik"},
	}
}

// isCommunityPlaylist reports whether an item is a playlist a regular user
// put together. YouTube Music's own mixes ("RD…") and album auto-playlists
// ("OLAK…") are never plain "PL…" ids and carry no view count, so both are
// used as the tell-tale signs here.
func isCommunityPlaylist(it Item) bool {
	if it.Kind != KindPlaylist || it.Title == "" || !strings.HasPrefix(it.ID, "PL") {
		return false
	}
	lsub := strings.ToLower(it.Subtitle + " " + it.Plays)
	views := false
	for _, k := range []string{"görüntüleme", "izlenme", "views", "aufrufe", "vues", "visualizzazioni"} {
		if strings.Contains(lsub, k) {
			views = true
			break
		}
	}
	if !views {
		return false
	}
	lead := strings.ToLower(strings.TrimSpace(strings.SplitN(it.Subtitle, "\u2022", 2)[0]))
	author := strings.ToLower(strings.TrimSpace(it.Author))
	for _, name := range []string{lead, author} {
		if strings.HasPrefix(name, "youtube music") || name == "youtube" || strings.HasPrefix(name, "youtube ") {
			return false
		}
	}
	return true
}

// homeSections parses the section list of the FEmusic_home browse response.
func homeSections(raw map[string]any) []Section {
	var out []Section
	tabs := asSlice(dig(raw, "contents", "singleColumnBrowseResultsRenderer", "tabs"))
	if len(tabs) == 0 {
		return out
	}
	for _, s := range asSlice(dig(tabs[0], "tabRenderer", "content", "sectionListRenderer", "contents")) {
		sm := asMap(s)
		if car := asMap(sm["musicCarouselShelfRenderer"]); car != nil {
			title := text(dig(car, "header", "musicCarouselShelfBasicHeaderRenderer", "title"))
			if items := carouselItems(car); len(items) > 0 {
				out = append(out, Section{Title: title, Items: items})
			}
		} else if shelf := asMap(sm["musicShelfRenderer"]); shelf != nil {
			title := text(dig(shelf, "title"))
			var items []Item
			for _, m := range findAll(shelf["contents"], "musicResponsiveListItemRenderer") {
				if it, ok := parseResponsiveListItem(m); ok {
					items = append(items, it)
				}
			}
			if len(items) > 0 {
				out = append(out, Section{Title: title, Items: items})
			}
		}
	}
	return out
}
func carouselItems(car map[string]any) []Item {
	var items []Item
	for _, c := range asSlice(car["contents"]) {
		cm := asMap(c)
		if tr := asMap(cm["musicTwoRowItemRenderer"]); tr != nil {
			if it, ok := parseTwoRowItem(tr); ok {
				items = append(items, it)
			}
		} else if rl := asMap(cm["musicResponsiveListItemRenderer"]); rl != nil {
			if it, ok := parseResponsiveListItem(rl); ok {
				items = append(items, it)
			}
		}
	}
	return items
}

// Collection loads a playlist or an album.
func (c *Client) Collection(ctx context.Context, kind, id string) (*Collection, error) {
	browseID := id
	if kind == KindPlaylist && !strings.HasPrefix(id, "VL") && !strings.HasPrefix(id, "RD") && !strings.HasPrefix(id, "MPLA") {
		browseID = "VL" + id
	}
	raw, err := c.post(ctx, "browse", map[string]any{"browseId": browseID})
	if err != nil {
		return nil, err
	}
	res := &Collection{Kind: kind, ID: id}
	if hdr := findFirst(raw, "musicResponsiveHeaderRenderer"); hdr != nil {
		res.Title = text(hdr["title"])
		res.Subtitle = joinRuns(hdr["subtitle"], "")
		res.Meta = joinRuns(hdr["secondSubtitle"], "")
		res.Thumb = thumbFrom(hdr["thumbnail"])
	}
	if res.Title == "" {
		if md := findFirst(raw, "musicDetailHeaderRenderer"); md != nil {
			res.Title = text(md["title"])
			res.Subtitle = joinRuns(md["subtitle"], "")
			res.Meta = joinRuns(md["secondSubtitle"], "")
			res.Thumb = thumbFrom(md["thumbnail"])
		}
	}
	if d := findFirst(raw, "musicDescriptionShelfRenderer"); d != nil {
		res.Description = text(d["description"])
	}

	var tracks []Item
	if shelf := findFirst(raw, "musicPlaylistShelfRenderer"); shelf != nil {
		for _, m := range findAll(shelf["contents"], "musicResponsiveListItemRenderer") {
			if it, ok := parseResponsiveListItem(m); ok {
				tracks = append(tracks, it)
			}
		}
	} else {
		// Albums expose their track list through musicShelfRenderer.
		best := -1
		for _, sh := range findAll(raw, "musicShelfRenderer") {
			n := len(findAll(sh["contents"], "musicResponsiveListItemRenderer"))
			if n > best {
				best = n
				tracks = nil
				for _, m := range findAll(sh["contents"], "musicResponsiveListItemRenderer") {
					if it, ok := parseResponsiveListItem(m); ok {
						tracks = append(tracks, it)
					}
				}
			}
		}
	}
	res.Tracks = tracks
	return res, nil
}

// Artist loads an artist overview: top songs, albums and singles.
func (c *Client) Artist(ctx context.Context, id string) (*ArtistResult, error) {
	raw, err := c.post(ctx, "browse", map[string]any{"browseId": id})
	if err != nil {
		return nil, err
	}
	res := &ArtistResult{ID: id}
	if hdr := findFirst(raw, "musicImmersiveHeaderRenderer"); hdr != nil {
		res.Name = text(hdr["title"])
		res.Subtitle = joinRuns(hdr["subtitle"], "")
		res.Thumb = thumbFrom(hdr["thumbnail"])
	}
	if res.Name == "" {
		if hdr := findFirst(raw, "musicVisualHeaderRenderer"); hdr != nil {
			res.Name = text(hdr["title"])
			res.Thumb = thumbFrom(hdr["thumbnail"])
		}
	}
	for _, sh := range findAll(raw, "musicShelfRenderer") {
		for _, m := range findAll(sh["contents"], "musicResponsiveListItemRenderer") {
			if it, ok := parseResponsiveListItem(m); ok && it.Kind == KindSong {
				res.Tracks = append(res.Tracks, it)
			}
		}
	}
	for _, car := range findAll(raw, "musicCarouselShelfRenderer") {
		title := strings.ToLower(text(dig(car, "header", "musicCarouselShelfBasicHeaderRenderer", "title")))
		for _, it := range carouselItems(car) {
			if it.Kind != KindAlbum {
				continue
			}
			if strings.Contains(title, "single") || strings.Contains(title, "tek") {
				res.Singles = append(res.Singles, it)
			} else {
				res.Albums = append(res.Albums, it)
			}
		}
	}
	return res, nil
}

// Next returns the "up next" queue YouTube Music suggests for a track.
func (c *Client) Next(ctx context.Context, videoID string) ([]Item, error) {
	raw, err := c.post(ctx, "next", map[string]any{
		"videoId":    videoID,
		"playlistId": "RDAMVM" + videoID,
	})
	if err != nil {
		return nil, err
	}
	var out []Item
	seen := map[string]bool{}
	for _, p := range findAll(raw, "playlistPanelVideoRenderer") {
		id := str(p["videoId"])
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		it := Item{
			Kind:     KindSong,
			ID:       id,
			Title:    text(p["title"]),
			Subtitle: joinRuns(p["longBylineText"], ""),
			Thumb:    thumbFrom(p["thumbnail"]),
			Duration: text(p["lengthText"]),
		}
		for _, r := range asSlice(dig(p, "longBylineText", "runs")) {
			rm := asMap(r)
			if b := asMap(dig(rm, "navigationEndpoint", "browseEndpoint")); b != nil {
				pt := str(dig(b, "browseEndpointContextSupportedConfigs", "browseEndpointContextMusicConfig", "pageType"))
				if pt == "MUSIC_PAGE_TYPE_ARTIST" && it.Artist == "" {
					it.Artist = str(rm["text"])
				}
			}
		}
		if it.Artist == "" {
			it.Artist = it.Subtitle
		}
		if it.Title != "" {
			out = append(out, it)
		}
	}
	return out, nil
}
