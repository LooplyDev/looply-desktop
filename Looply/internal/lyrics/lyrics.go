// Package lyrics looks up time-synced song lyrics from LRCLIB (lrclib.net)
// and lrc.red.
//
// LRCLIB is a free, key-less community lyrics database. It exposes /api/get
// for a single exact match and /api/search for a list of candidates. lrc.red
// offers a key-less search index with word-level timing files. This package
// normalises noisy YouTube Music titles, queries both sources concurrently,
// prefers word-synced results, and parses timestamps into {time, text} lines
// the player can follow in real time.
package lyrics

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

const (
	apiBase    = "https://lrclib.net/api"
	lrcRedBase = "https://lrc.red"
	biniBase   = "https://lyrics-api.binimum.org"
	userAgent  = "Looply/0.3.1.1 (https://looplybeta.gt.tc)"
)

// Word is one timed word inside a lyric line. Text keeps its original
// trailing spacing so lines can be rebuilt exactly when rendered.
type Word struct {
	Time float64 `json:"time"`
	Text string  `json:"text"`
}

// Line is one lyric line with its start time in seconds. Lines from
// word-synced sources also carry End and Words; other lines leave them empty.
type Line struct {
	Time  float64 `json:"time"`
	Text  string  `json:"text"`
	End   float64 `json:"end,omitempty"`
	Words []Word  `json:"words,omitempty"`
}

// Result is the payload handed to the frontend.
type Result struct {
	Found        bool   `json:"found"`
	Synced       bool   `json:"synced"`
	Instrumental bool   `json:"instrumental"`
	Lines        []Line `json:"lines"`
	Plain        string `json:"plain,omitempty"`
	TrackName    string `json:"trackName,omitempty"`
	ArtistName   string `json:"artistName,omitempty"`
	Source       string `json:"source,omitempty"`
	SourceURL    string `json:"sourceUrl,omitempty"`
}

// record mirrors the JSON LRCLIB returns from /api/get and /api/search.
type record struct {
	ID           int     `json:"id"`
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	PlainLyrics  string  `json:"plainLyrics"`
	SyncedLyrics string  `json:"syncedLyrics"`
	HasWordSync  bool    `json:"hasWordSync"`
	LyricsFile   string  `json:"lyricsfile"`
	TTML         string  `json:"-"`

	source    string
	sourceURL string
}

type cacheEntry struct {
	res     *Result
	expires time.Time
}

// Client is a small, cached lyrics client. It is safe for concurrent use.
type Client struct {
	http  *http.Client
	mu    sync.Mutex
	cache map[string]cacheEntry
}

// New returns a Client ready to use.
func New() *Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 64
	tr.MaxIdleConnsPerHost = 16
	tr.IdleConnTimeout = 90 * time.Second
	return &Client{
		http:  &http.Client{Timeout: 12 * time.Second, Transport: tr},
		cache: make(map[string]cacheEntry),
	}
}

// Clear drops every cached lookup.
func (c *Client) Clear() {
	c.mu.Lock()
	c.cache = make(map[string]cacheEntry)
	c.mu.Unlock()
}

// Lookup finds lyrics for a track. A missing song is not an error: the
// Result simply has Found == false. Bini Lyrics, LRCLIB and lrc.red are
// queried in parallel. A Bini result is used only when it carries
// word-by-word timings; otherwise lrc.red and LRCLIB compete as before.
func (c *Client) Lookup(ctx context.Context, title, artist string, duration float64) (*Result, error) {
	title = strings.TrimSpace(title)
	artist = strings.TrimSpace(artist)
	if title == "" {
		return emptyResult(), nil
	}
	key := cacheKey(title, artist, duration)
	if r, ok := c.fromCache(key); ok {
		return r, nil
	}

	cleanTitle, cleanArtist := normalize(title), normalize(artist)

	var reachable atomic.Bool
	tctx := context.WithValue(ctx, reachKey{}, &reachable)

	type lookupResult struct {
		rec  *record
		bini bool
	}
	results := make(chan lookupResult, 3)
	go func() {
		results <- lookupResult{rec: c.lookupLRCLIB(tctx, title, artist, cleanTitle, cleanArtist, duration)}
	}()
	go func() {
		lctx, cancel := context.WithTimeout(tctx, 5*time.Second)
		defer cancel()
		results <- lookupResult{rec: c.lookupLrcRed(lctx, cleanTitle, cleanArtist, title, artist, duration)}
	}()
	go func() {
		bctx, cancel := context.WithTimeout(tctx, 5*time.Second)
		defer cancel()
		results <- lookupResult{rec: c.lookupBini(bctx, cleanTitle, cleanArtist, duration), bini: true}
	}()

	var best *record
	bestScore := math.Inf(-1)
	consider := func(rec *record) {
		if rec == nil {
			return
		}
		sc := candidateScore(rec, cleanTitle, cleanArtist, duration)
		if sc > bestScore || (sc == bestScore && rec.source == "lrc.red" && best != nil && best.source != "lrc.red") {
			best, bestScore = rec, sc
		}
	}
	useBini := func(rec *record) (*Result, bool) {
		if rec == nil || rec.source != "bini" || wordSyncBonus(rec) == 0 {
			return nil, false
		}
		res := build(rec)
		c.store(key, res, 30*time.Minute)
		return res, true
	}

	// Give Bini a priority window to return a word-timed track while the
	// fallback sources run in parallel. A word-synced Bini result is used
	// immediately; if Bini misses or only has line timing, LRCLIB and lrc.red
	// get a short grace period and compete as before.
	biniPending := true
	pendingFallback := 2
	answered := 0
	biniTimer := time.NewTimer(2500 * time.Millisecond)
	defer biniTimer.Stop()
	for biniPending {
		select {
		case rr := <-results:
			answered++
			if rr.bini {
				biniPending = false
				if res, ok := useBini(rr.rec); ok {
					return res, nil
				}
				consider(rr.rec)
			} else {
				pendingFallback--
				consider(rr.rec)
			}
		case <-biniTimer.C:
			biniPending = false
		case <-ctx.Done():
			biniPending = false
			pendingFallback = 0
		}
	}
	if pendingFallback > 0 {
		grace := 900 * time.Millisecond
		if best != nil && wordSyncBonus(best) > 0 {
			grace = 500 * time.Millisecond
		}
		timer := time.NewTimer(grace)
		defer timer.Stop()
		for pendingFallback > 0 {
			select {
			case rr := <-results:
				answered++
				if rr.bini {
					if res, ok := useBini(rr.rec); ok {
						return res, nil
					}
					continue
				}
				pendingFallback--
				consider(rr.rec)
			case <-timer.C:
				pendingFallback = 0
			case <-ctx.Done():
				pendingFallback = 0
			}
		}
	}
	if best == nil {
		res := emptyResult()
		// A network failure or an unanswered source is not "no lyrics": only
		// cache a miss when every source actually answered, so coming back
		// online or a slow source finishing later retries.
		if reachable.Load() && answered == 3 {
			c.store(key, res, 10*time.Minute)
		}
		return res, nil
	}
	res := build(best)
	c.store(key, res, 30*time.Minute)
	return res, nil
}

func candidateScore(rec *record, cleanTitle, cleanArtist string, duration float64) float64 {
	return score(rec, cleanTitle, cleanArtist, duration) + wordSyncBonus(rec)
}

// lookupLRCLIB runs the LRCLIB exact lookup and search fallback.
func (c *Client) lookupLRCLIB(ctx context.Context, rawTitle, rawArtist, cleanTitle, cleanArtist string, duration float64) *record {
	var rec *record
	lowerTitle, lowerArtist := strings.ToLower(rawTitle), strings.ToLower(rawArtist)
	if cleanTitle != "" && (cleanTitle != lowerTitle || cleanArtist != lowerArtist) {
		// Run the raw and cleaned exact lookups concurrently; the raw title is
		// still preferred when both hit.
		ch := make(chan *record, 2)
		go func() { ch <- c.get(ctx, rawTitle, rawArtist, duration) }()
		go func() { ch <- c.get(ctx, cleanTitle, cleanArtist, duration) }()
		raw := <-ch
		clean := <-ch
		if usable(raw) {
			rec = raw
		} else if usable(clean) {
			rec = clean
		}
	} else {
		rec = c.get(ctx, rawTitle, rawArtist, duration)
	}

	// Search fallback when the exact lookup missed, or matched only unsynced
	// lyrics while a synced variant may still exist.
	if rec == nil || !usable(rec) {
		if alt, _ := c.search(ctx, cleanTitle, cleanArtist, rawTitle, rawArtist, duration); alt != nil {
			rec = alt
		}
	} else if rec.SyncedLyrics == "" && rec.LyricsFile == "" && !rec.Instrumental {
		if alt, sc := c.search(ctx, cleanTitle, cleanArtist, rawTitle, rawArtist, duration); alt != nil && alt.SyncedLyrics != "" && sc >= 105 {
			rec = alt
		}
	}
	if rec != nil {
		rec.source = "lrclib"
		rec.sourceURL = "https://lrclib.net"
	}
	return rec
}

// lookupLrcRed searches lrc.red by title and artist, then downloads the
// word-timed YAML lyricsfile (falling back to enhanced LRC).
func (c *Client) lookupLrcRed(ctx context.Context, cleanTitle, cleanArtist, rawTitle, rawArtist string, duration float64) *record {
	var queries []string
	addQ := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		for _, old := range queries {
			if strings.EqualFold(old, s) {
				return
			}
		}
		queries = append(queries, s)
	}
	addQ(cleanTitle + " " + cleanArtist)
	if strings.ToLower(rawTitle) != cleanTitle || strings.ToLower(rawArtist) != cleanArtist {
		addQ(rawTitle + " " + rawArtist)
	}
	addQ(cleanTitle)

	for _, q := range queries {
		hits := c.lrcRedSearch(ctx, q)
		if len(hits) == 0 {
			continue
		}
		sort.SliceStable(hits, func(i, j int) bool {
			return lrcHitScore(hits[i], cleanTitle, cleanArtist, duration) > lrcHitScore(hits[j], cleanTitle, cleanArtist, duration)
		})
		for _, hit := range hits {
			if !lrcHitConfident(hit, cleanTitle, cleanArtist) {
				continue
			}
			if rec := c.lrcRedFetch(ctx, hit); rec != nil {
				return rec
			}
			// Only try the next hit when the best one had no usable file.
			break
		}
	}
	return nil
}

type lrcHit struct {
	ISRC     string  `json:"isrc"`
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Album    string  `json:"album"`
	Year     int     `json:"year"`
	Duration float64 `json:"duration"`
}

func (c *Client) lrcRedSearch(ctx context.Context, q string) []lrcHit {
	var out struct {
		Hits []lrcHit `json:"hits"`
	}
	code, err := c.fetch(ctx, lrcRedBase+"/search.json?q="+url.QueryEscape(q), &out)
	if err != nil || code != http.StatusOK {
		return nil
	}
	hits := out.Hits
	if len(hits) > 12 {
		hits = hits[:12]
	}
	return hits
}

func lrcHitScore(hit lrcHit, cleanTitle, cleanArtist string, duration float64) float64 {
	s := 0.0
	if duration > 0 && hit.Duration > 0 {
		if d := math.Abs(hit.Duration - duration); d < 30 {
			s += 30 - d
		}
	}
	s += 40 * textSim(cleanTitle, normalize(hit.Title))
	s += 30 * textSim(cleanArtist, normalize(hit.Artist))
	return s
}

func lrcHitConfident(hit lrcHit, cleanTitle, cleanArtist string) bool {
	if strings.TrimSpace(hit.ISRC) == "" {
		return false
	}
	titleSim := textSim(cleanTitle, normalize(hit.Title))
	if titleSim < 0.6 {
		return false
	}
	if cleanArtist != "" && textSim(cleanArtist, normalize(hit.Artist)) < 0.35 {
		return false
	}
	return true
}

func (c *Client) lrcRedFetch(ctx context.Context, hit lrcHit) *record {
	isrc := strings.TrimSpace(hit.ISRC)
	base := lrcRedBase + "/s/" + url.PathEscape(isrc)
	rec := &record{
		TrackName:  hit.Title,
		ArtistName: hit.Artist,
		Duration:   hit.Duration,
		source:     "lrc.red",
		sourceURL:  base,
	}
	if code, text, err := c.fetchText(ctx, base+".lyricsfile.yaml"); err == nil && code == http.StatusOK && strings.TrimSpace(text) != "" {
		if lines := ParseLyricsFile(text); len(lines) > 0 {
			rec.LyricsFile = text
			rec.HasWordSync = hasWordTiming(lines)
			return rec
		}
	}
	if code, text, err := c.fetchText(ctx, base+".lrc"); err == nil && code == http.StatusOK && strings.TrimSpace(text) != "" {
		if lines := ParseLRC(text); len(lines) > 0 {
			rec.SyncedLyrics = text
			return rec
		}
	}
	return nil
}

type biniHit struct {
	TrackName  string  `json:"track_name"`
	ArtistName string  `json:"artist_name"`
	AlbumName  string  `json:"album_name"`
	Duration   float64 `json:"duration"`
	ISRC       string  `json:"isrc"`
	LyricsURL  string  `json:"lyricsUrl"`
	TimingType string  `json:"timing_type"`
}

type biniResponse struct {
	Results []biniHit `json:"results"`
}

// lookupBini queries the Bini Lyrics API and downloads the TTML lyrics for
// the best confident match. It returns nil unless the TTML contains real
// word-by-word timings, so line-level or missing Bini data falls through to
// LRCLIB and lrc.red.
func (c *Client) lookupBini(ctx context.Context, cleanTitle, cleanArtist string, duration float64) *record {
	if cleanTitle == "" {
		return nil
	}
	q := url.Values{}
	q.Set("track", cleanTitle)
	if cleanArtist != "" {
		q.Set("artist", cleanArtist)
	}
	if duration > 0 {
		q.Set("duration", strconv.Itoa(int(math.Round(duration))))
	}
	var out biniResponse
	code, err := c.fetch(ctx, biniBase+"/?"+q.Encode(), &out)
	if err != nil || code != http.StatusOK || len(out.Results) == 0 {
		return nil
	}
	hits := make([]biniHit, 0, len(out.Results))
	for _, hit := range out.Results {
		hit.LyricsURL = strings.TrimSpace(hit.LyricsURL)
		if hit.LyricsURL == "" {
			continue
		}
		tt := strings.ToLower(strings.TrimSpace(hit.TimingType))
		if tt != "" && tt != "word" {
			continue
		}
		hits = append(hits, hit)
	}
	sort.SliceStable(hits, func(i, j int) bool {
		return biniHitScore(hits[i], cleanTitle, cleanArtist, duration) > biniHitScore(hits[j], cleanTitle, cleanArtist, duration)
	})
	tried := 0
	for _, hit := range hits {
		if !biniHitConfident(hit, cleanTitle, cleanArtist, duration) {
			continue
		}
		if tried >= 3 {
			break
		}
		tried++
		code, text, err := c.fetchText(ctx, hit.LyricsURL)
		if err != nil || code != http.StatusOK || strings.TrimSpace(text) == "" {
			continue
		}
		lines := ParseTTML(text)
		if !hasWordTiming(lines) {
			continue
		}
		srcURL := hit.LyricsURL
		if strings.HasSuffix(strings.ToLower(srcURL), ".ttml") {
			srcURL = srcURL[:len(srcURL)-len(".ttml")]
		}
		return &record{
			TrackName:   hit.TrackName,
			ArtistName:  hit.ArtistName,
			Duration:    hit.Duration,
			HasWordSync: true,
			TTML:        text,
			source:      "bini",
			sourceURL:   srcURL,
		}
	}
	return nil
}

func biniHitScore(hit biniHit, cleanTitle, cleanArtist string, duration float64) float64 {
	s := 0.0
	if duration > 0 && hit.Duration > 0 {
		if d := math.Abs(hit.Duration - duration); d < 30 {
			s += 30 - d
		}
	}
	s += 40 * textSim(cleanTitle, normalize(hit.TrackName))
	s += 30 * textSim(cleanArtist, normalize(hit.ArtistName))
	return s
}

func biniHitConfident(hit biniHit, cleanTitle, cleanArtist string, duration float64) bool {
	if strings.TrimSpace(hit.LyricsURL) == "" {
		return false
	}
	if textSim(cleanTitle, normalize(hit.TrackName)) < 0.6 {
		return false
	}
	if cleanArtist != "" && textSim(cleanArtist, normalize(hit.ArtistName)) < 0.35 {
		return false
	}
	// Sped-up/slowed or otherwise different versions often share the same
	// normalized title. Refuse large duration mismatches so word timings do
	// not drift against the track that is actually playing.
	if duration > 0 && hit.Duration > 0 && math.Abs(hit.Duration-duration) > 12 {
		return false
	}
	return true
}

// wordSyncBonus rewards candidates that provide per-word timings so the
// player can render the karaoke effects.
func wordSyncBonus(rec *record) float64 {
	if rec == nil {
		return 0
	}
	if rec.HasWordSync {
		return 12
	}
	if strings.Contains(rec.LyricsFile, "words:") {
		return 12
	}
	if wordTsRe.MatchString(rec.SyncedLyrics) {
		return 12
	}
	return 0
}

// get performs the exact /api/get lookup. It returns nil on any miss.
func (c *Client) get(ctx context.Context, track, artist string, duration float64) *record {
	track, artist = strings.TrimSpace(track), strings.TrimSpace(artist)
	if track == "" || artist == "" {
		return nil
	}
	q := url.Values{}
	q.Set("track_name", track)
	q.Set("artist_name", artist)
	if duration > 0 {
		q.Set("duration", strconv.Itoa(int(math.Round(duration))))
	}
	var rec record
	code, err := c.fetch(ctx, apiBase+"/get?"+q.Encode(), &rec)
	if err != nil || code != http.StatusOK || !usable(&rec) {
		return nil
	}
	return &rec
}

// search queries /api/search and returns the best-scoring candidate.
func (c *Client) search(ctx context.Context, cleanTitle, cleanArtist, rawTitle, rawArtist string, duration float64) (*record, float64) {
	var queries []url.Values
	add := func(kv [][2]string) {
		q := url.Values{}
		for _, kvp := range kv {
			if strings.TrimSpace(kvp[1]) != "" {
				q.Set(kvp[0], kvp[1])
			}
		}
		if len(q) > 0 {
			queries = append(queries, q)
		}
	}
	if cleanTitle != "" {
		add([][2]string{{"track_name", cleanTitle}, {"artist_name", cleanArtist}})
	}
	if rawTitle != "" && strings.ToLower(strings.TrimSpace(rawTitle)) != cleanTitle {
		add([][2]string{{"track_name", rawTitle}, {"artist_name", rawArtist}})
	}
	if q := strings.TrimSpace(cleanTitle + " " + cleanArtist); q != "" {
		add([][2]string{{"q", q}})
	}

	type hit struct {
		rec   *record
		score float64
	}
	var best *record
	bestScore := math.Inf(-1)
	ch := make(chan hit, len(queries))
	for _, q := range queries {
		go func(q url.Values) {
			var list []record
			code, err := c.fetch(ctx, apiBase+"/search?"+q.Encode(), &list)
			if err != nil || code != http.StatusOK {
				ch <- hit{}
				return
			}
			var local *record
			localScore := math.Inf(-1)
			for j := range list {
				rec := &list[j]
				if !usable(rec) {
					continue
				}
				sc := score(rec, cleanTitle, cleanArtist, duration)
				if sc > localScore {
					localScore = sc
					local = rec
				}
			}
			ch <- hit{rec: local, score: localScore}
		}(q)
	}
	for range queries {
		h := <-ch
		if h.rec != nil && h.score > bestScore {
			bestScore = h.score
			best = h.rec
		}
	}
	return best, bestScore
}

// score ranks a candidate: synced lyrics first, then duration, then names.
func score(rec *record, cleanTitle, cleanArtist string, duration float64) float64 {
	s := 0.0
	switch {
	case strings.TrimSpace(rec.SyncedLyrics) != "", strings.TrimSpace(rec.LyricsFile) != "":
		s += 100
	case rec.Instrumental:
		s += 40
	default:
		s += 15
	}
	if duration > 0 && rec.Duration > 0 {
		if d := math.Abs(rec.Duration - duration); d < 30 {
			s += 30 - d
		}
	}
	s += 40 * textSim(cleanTitle, normalize(rec.TrackName))
	s += 30 * textSim(cleanArtist, normalize(rec.ArtistName))
	return s
}

// textSim returns a similarity in [0, 1] for two normalised strings.
func textSim(a, b string) float64 {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == "" || b == "" {
		return 0
	}
	if a == b {
		return 1
	}
	if strings.Contains(a, b) || strings.Contains(b, a) {
		return 0.75
	}
	ta, tb := strings.Fields(a), strings.Fields(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	set := make(map[string]bool, len(ta))
	for _, w := range ta {
		set[w] = true
	}
	n := 0
	for _, w := range tb {
		if set[w] {
			n++
		}
	}
	if n == 0 {
		return 0
	}
	m := len(ta)
	if len(tb) > m {
		m = len(tb)
	}
	return float64(n) / float64(m) * 0.9
}

func usable(rec *record) bool {
	return rec != nil && (rec.Instrumental ||
		strings.TrimSpace(rec.SyncedLyrics) != "" ||
		strings.TrimSpace(rec.LyricsFile) != "" ||
		strings.TrimSpace(rec.PlainLyrics) != "")
}

func build(rec *record) *Result {
	res := &Result{
		Found:        true,
		Instrumental: rec.Instrumental,
		TrackName:    rec.TrackName,
		ArtistName:   rec.ArtistName,
		Source:       rec.source,
		SourceURL:    rec.sourceURL,
		Lines:        []Line{},
	}
	if rec.Instrumental {
		return res
	}
	// Bini Lyrics TTML is accepted only when it carries word-level timings.
	if lines := ParseTTML(rec.TTML); hasWordTiming(lines) {
		res.Synced = true
		res.Lines = lines
		return res
	}
	// LRCLIB's YAML "lyricsfile" carries word-level timings when available.
	if lines := ParseLyricsFile(rec.LyricsFile); hasWordTiming(lines) {
		res.Synced = true
		res.Lines = lines
		return res
	}
	if lines := ParseLRC(rec.SyncedLyrics); len(lines) > 0 {
		res.Synced = true
		res.Lines = lines
		return res
	}
	if lines := ParseLyricsFile(rec.LyricsFile); len(lines) > 0 {
		res.Synced = true
		res.Lines = lines
		return res
	}
	res.Plain = strings.TrimSpace(rec.PlainLyrics)
	return res
}

func hasWordTiming(lines []Line) bool {
	for i := range lines {
		if len(lines[i].Words) > 0 {
			return true
		}
	}
	return false
}

func emptyResult() *Result { return &Result{Lines: []Line{}} }

func cacheKey(title, artist string, duration float64) string {
	return strings.ToLower(strings.TrimSpace(title)) + "\x00" +
		strings.ToLower(strings.TrimSpace(artist)) + "\x00" +
		strconv.Itoa(int(math.Round(duration)))
}

func (c *Client) fromCache(key string) (*Result, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(e.expires) {
		delete(c.cache, key)
		return nil, false
	}
	return e.res, true
}

func (c *Client) store(key string, res *Result, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.cache) >= 240 {
		now := time.Now()
		for k, e := range c.cache {
			if now.After(e.expires) {
				delete(c.cache, k)
			}
		}
		if len(c.cache) >= 240 {
			c.cache = make(map[string]cacheEntry)
		}
	}
	c.cache[key] = cacheEntry{res: res, expires: time.Now().Add(ttl)}
}

type reachKey struct{}

func markReachable(ctx context.Context) {
	if p, ok := ctx.Value(reachKey{}).(*atomic.Bool); ok && p != nil {
		p.Store(true)
	}
}

// fetch performs one GET request and decodes the JSON body into out.
func (c *Client) fetch(ctx context.Context, u string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	markReachable(ctx)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return resp.StatusCode, nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return resp.StatusCode, err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return resp.StatusCode, err
	}
	return resp.StatusCode, nil
}

// fetchText performs one GET request and returns the raw body.
func (c *Client) fetchText(ctx context.Context, u string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, "", err
	}
	markReachable(ctx)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return resp.StatusCode, "", nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return resp.StatusCode, "", err
	}
	return resp.StatusCode, string(body), nil
}

/* ---------- title normalisation ---------- */

var (
	bracketRe = regexp.MustCompile(`[\(\[\{]([^\)\]\}]*)[\)\]\}]`)
	featRe    = regexp.MustCompile(`(?i)\b(feat\.?|ft\.?|featuring)\b.*$`)
)

// noiseWords are tokens that mark a bracketed or dashed suffix as
// distribution noise rather than part of the song title.
var noiseWords = map[string]bool{
	"official": true, "video": true, "videoclip": true, "audio": true,
	"lyric": true, "lyrics": true, "visualizer": true, "visualiser": true,
	"remaster": true, "remastered": true, "hd": true, "hq": true, "4k": true,
	"mv": true, "clip": true, "music": true, "explicit": true, "clean": true,
	"stereo": true, "mono": true, "version": true, "edit": true, "radio": true,
	"extended": true, "mix": true, "slowed": true, "reverb": true,
	"nightcore": true, "sped": true, "8d": true, "boosted": true, "live": true,
	"acoustic": true, "instrumental": true, "karaoke": true, "cover": true,
	"feat": true, "ft": true, "featuring": true, "prod": true, "bonus": true,
	"track": true,
}

// normalize turns a noisy YouTube Music title into a plain searchable form:
// "Blinding Lights (Official Video)" -> "blinding lights".
func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	s = bracketRe.ReplaceAllStringFunc(s, func(m string) string {
		inner := strings.TrimSpace(m[1 : len(m)-1])
		if inner == "" || hasNoise(inner) {
			return " "
		}
		return " " + inner + " "
	})
	s = featRe.ReplaceAllString(s, " ")
	// "Song - Remastered 2011" / "Song - Artist": keep the leading title.
	if i := strings.Index(s, " - "); i >= 0 {
		s = s[:i]
	}
	var b strings.Builder
	gap := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			gap = false
		} else if !gap {
			b.WriteRune(' ')
			gap = true
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func hasNoise(s string) bool {
	tokens := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, w := range tokens {
		if noiseWords[w] {
			return true
		}
	}
	return false
}

/* ---------- LRC parsing ---------- */

var (
	tsRe     = regexp.MustCompile(`^\[(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?\]`)
	offsetRe = regexp.MustCompile(`^\s*\[offset:\s*([+-]?\d+)\s*\]\s*$`)
	wordTsRe = regexp.MustCompile(`<(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?>`)
)

func clockSeconds(mins, secs int, frac string) float64 {
	f := 0.0
	if frac != "" {
		n, _ := strconv.Atoi(frac)
		switch len(frac) {
		case 1:
			f = float64(n) / 10
		case 2:
			f = float64(n) / 100
		default:
			f = float64(n) / 1000
		}
	}
	return float64(mins*60+secs) + f
}

// inlineWords extracts per-word timings from enhanced LRC such as
// "<00:12.34>Hello <00:12.90>world". Returns nil when no word tags are present.
func inlineWords(s string, offset, lineRaw float64) []Word {
	locs := wordTsRe.FindAllStringSubmatchIndex(s, -1)
	if len(locs) == 0 {
		return nil
	}
	words := make([]Word, 0, len(locs))
	add := func(rawTime float64, text string) {
		if strings.TrimSpace(text) == "" {
			return
		}
		t := rawTime - offset
		if t < 0 {
			t = 0
		}
		words = append(words, Word{Time: t, Text: text})
	}
	if prefix := s[:locs[0][0]]; strings.TrimSpace(prefix) != "" {
		add(lineRaw, prefix)
	}
	for i, loc := range locs {
		m := wordTsRe.FindStringSubmatch(s[loc[0]:loc[1]])
		if m == nil {
			continue
		}
		mins, _ := strconv.Atoi(m[1])
		secs, _ := strconv.Atoi(m[2])
		end := len(s)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		add(clockSeconds(mins, secs, m[3]), s[loc[1]:end])
	}
	if len(words) == 0 {
		return nil
	}
	return words
}

// ParseLRC turns an LRC document into timestamped lines sorted by time.
// It understands [mm:ss], [mm:ss.xx], [mm:ss.xxx], several timestamps on a
// single line, [offset:ms] and inline <mm:ss.xx> word timings.
func ParseLRC(src string) []Line {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	rows := strings.Split(src, "\n")

	offset := 0.0
	for _, raw := range rows {
		if m := offsetRe.FindStringSubmatch(raw); m != nil {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				offset = v / 1000
			}
			break
		}
	}

	out := make([]Line, 0, 64)
	for _, raw := range rows {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		var times []float64
		for {
			m := tsRe.FindStringSubmatch(s)
			if m == nil {
				break
			}
			mins, _ := strconv.Atoi(m[1])
			secs, _ := strconv.Atoi(m[2])
			times = append(times, clockSeconds(mins, secs, m[3]))
			s = strings.TrimLeft(s[len(m[0]):], " \t")
		}
		if len(times) == 0 {
			continue
		}
		words := inlineWords(s, offset, times[0])
		text := strings.TrimSpace(wordTsRe.ReplaceAllString(s, ""))
		if len(words) > 0 {
			var b strings.Builder
			for _, w := range words {
				b.WriteString(w.Text)
			}
			if joined := strings.TrimSpace(b.String()); joined != "" {
				text = joined
			}
		}
		if text == "" {
			continue
		}
		for _, v := range times {
			v -= offset
			if v < 0 {
				v = 0
			}
			ln := Line{Time: v, Text: text}
			if len(words) > 0 && len(times) == 1 {
				ln.Words = words
			}
			out = append(out, ln)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time < out[j].Time })
	return out
}

/* ---------- LRCLIB YAML lyricsfile ---------- */

type yamlWord struct {
	time float64
	text string
	has  bool
}

// ParseLyricsFile extracts line and word timings from LRCLIB's YAML
// "lyricsfile" field. Only the lines/words subset of YAML is needed; any
// other top-level keys (metadata, plain) are ignored.
func ParseLyricsFile(src string) []Line {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	rows := strings.Split(src, "\n")

	start, baseIndent := -1, 0
	for i, raw := range rows {
		t := strings.TrimSpace(raw)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if t == "lines: []" {
			return nil
		}
		if t == "lines:" {
			start, baseIndent = i, leadingSpaces(raw)
			break
		}
	}
	if start < 0 {
		return nil
	}

	out := make([]Line, 0, 64)
	var cur *Line
	var words []yamlWord
	inWords := false
	itemIndent := -1

	flushLine := func() {
		if cur == nil {
			return
		}
		line := *cur
		for _, w := range words {
			if w.has && w.text != "" {
				line.Words = append(line.Words, Word{Time: w.time, Text: w.text})
			}
		}
		if line.Text == "" && len(line.Words) > 0 {
			var b strings.Builder
			for _, w := range line.Words {
				b.WriteString(w.Text)
			}
			line.Text = strings.TrimSpace(b.String())
		}
		if line.Text != "" {
			out = append(out, line)
		}
		cur = nil
		words = nil
		inWords = false
	}

	for j := start + 1; j < len(rows); j++ {
		raw := rows[j]
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := leadingSpaces(raw)
		isDash := trimmed == "-" || strings.HasPrefix(trimmed, "- ")
		if indent <= baseIndent && !isDash {
			break
		}
		if isDash {
			if itemIndent < 0 {
				itemIndent = indent
			}
			if indent == itemIndent {
				flushLine()
				cur = &Line{}
				rest := strings.TrimSpace(trimmed[1:])
				if rest != "" {
					applyLineField(cur, rest, &inWords)
				}
			} else if cur != nil {
				words = append(words, yamlWord{})
				rest := strings.TrimSpace(trimmed[1:])
				if rest != "" {
					applyWordField(&words[len(words)-1], rest)
				}
			}
			continue
		}
		if cur == nil {
			continue
		}
		if inWords && len(words) > 0 {
			applyWordField(&words[len(words)-1], trimmed)
		} else {
			applyLineField(cur, trimmed, &inWords)
		}
	}
	flushLine()
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time < out[j].Time })
	if len(out) == 0 {
		return nil
	}
	return out
}

func leadingSpaces(s string) int {
	n := 0
	for n < len(s) && (s[n] == ' ' || s[n] == '\t') {
		n++
	}
	return n
}

func splitYAMLKey(s string) (string, string) {
	if i := strings.IndexByte(s, ':'); i >= 0 {
		return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:])
	}
	return strings.TrimSpace(s), ""
}

func parseYAMLScalar(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || v == "~" || v == "null" {
		return ""
	}
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return strings.ReplaceAll(v[1:len(v)-1], "''", "'")
	}
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		if s, err := strconv.Unquote(v); err == nil {
			return s
		}
		return v[1 : len(v)-1]
	}
	return v
}

func applyLineField(l *Line, text string, inWords *bool) {
	k, v := splitYAMLKey(text)
	switch k {
	case "text":
		l.Text = parseYAMLScalar(v)
	case "start_ms":
		if n, err := strconv.ParseFloat(strings.TrimSpace(parseYAMLScalar(v)), 64); err == nil {
			l.Time = n / 1000
		}
	case "end_ms":
		if n, err := strconv.ParseFloat(strings.TrimSpace(parseYAMLScalar(v)), 64); err == nil {
			l.End = n / 1000
		}
	case "words":
		*inWords = strings.TrimSpace(v) == ""
	}
}

func applyWordField(w *yamlWord, text string) {
	k, v := splitYAMLKey(text)
	switch k {
	case "text":
		w.text = parseYAMLScalar(v)
	case "start_ms":
		if n, err := strconv.ParseFloat(strings.TrimSpace(parseYAMLScalar(v)), 64); err == nil {
			w.time = n / 1000
			w.has = true
		}
	}
}

/* ---------- TTML (Bini Lyrics / lrc.red word timing) ---------- */

type ttmlSpan struct {
	skip     bool
	word     bool
	beginSet bool
	begin    float64
	text     strings.Builder
}

type ttmlLineState struct {
	line         Line
	words        []Word
	plain        strings.Builder
	spans        []ttmlSpan
	pendingSpace bool
}

// ParseTTML extracts timed lines and word timings from a TTML document such
// as the ones served by Bini Lyrics / lrc.red. Background-vocal spans
// (ttm:role="x-bg") are skipped so their interleaved timings do not corrupt
// the main lyric line. Lines without word spans are kept as line-synced only.
func ParseTTML(src string) []Line {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	dec := xml.NewDecoder(strings.NewReader(src))
	out := make([]Line, 0, 64)
	var st *ttmlLineState

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "p":
				if st == nil {
					st = &ttmlLineState{line: Line{
						Time: ttmlAttrTime(t.Attr, "begin"),
						End:  ttmlAttrTime(t.Attr, "end"),
					}}
				}
			case "span":
				if st == nil {
					continue
				}
				skip := false
				if len(st.spans) > 0 && st.spans[len(st.spans)-1].skip {
					skip = true
				}
				if ttmlHasRole(t.Attr, "x-bg") {
					skip = true
				}
				fr := ttmlSpan{skip: skip}
				if !skip {
					fr.word = true
					if v, ok := ttmlAttrValue(t.Attr, "begin"); ok {
						fr.begin = parseTTMLClock(v)
						fr.beginSet = true
					} else {
						fr.begin = st.line.Time
					}
				}
				st.spans = append(st.spans, fr)
			case "br":
				if st != nil {
					if len(st.words) > 0 {
						last := len(st.words) - 1
						if !strings.HasSuffix(st.words[last].Text, " ") {
							st.words[last].Text += " "
						}
					} else {
						st.plain.WriteByte(' ')
					}
				}
			}
		case xml.CharData:
			if st == nil {
				continue
			}
			if len(st.spans) > 0 {
				// Append to the innermost non-skipped word span.
				for i := len(st.spans) - 1; i >= 0; i-- {
					if st.spans[i].skip {
						break
					}
					if st.spans[i].word {
						st.spans[i].text.Write(t)
						break
					}
				}
				continue
			}
			s := string(t)
			if s == "" {
				continue
			}
			if len(st.words) > 0 {
				last := len(st.words) - 1
				if strings.TrimSpace(s) == "" {
					if !strings.HasSuffix(st.words[last].Text, " ") {
						st.words[last].Text += " "
					}
				} else {
					st.words[last].Text += s
				}
			} else if strings.TrimSpace(s) != "" || st.plain.Len() > 0 {
				st.plain.WriteString(s)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "span":
				if st == nil || len(st.spans) == 0 {
					continue
				}
				top := st.spans[len(st.spans)-1]
				st.spans = st.spans[:len(st.spans)-1]
				if top.skip || !top.word {
					continue
				}
				raw := top.text.String()
				trimmed := strings.TrimSpace(raw)
				if trimmed == "" {
					if raw != "" {
						st.pendingSpace = true
					}
					continue
				}
				leading := strings.TrimLeftFunc(raw, unicode.IsSpace) != raw
				trailing := strings.TrimRightFunc(raw, unicode.IsSpace) != raw
				if len(st.words) > 0 && (st.pendingSpace || leading) {
					last := len(st.words) - 1
					if !strings.HasSuffix(st.words[last].Text, " ") {
						st.words[last].Text += " "
					}
				}
				st.pendingSpace = false
				tm := top.begin
				if !top.beginSet && tm == 0 {
					tm = st.line.Time
				}
				st.words = append(st.words, Word{Time: tm, Text: trimmed})
				if trailing {
					st.pendingSpace = true
				}
			case "p":
				if st == nil {
					continue
				}
				if len(st.words) > 0 {
					last := len(st.words) - 1
					st.words[last].Text = strings.TrimRightFunc(st.words[last].Text, unicode.IsSpace)
					var b strings.Builder
					for _, w := range st.words {
						b.WriteString(w.Text)
					}
					text := strings.TrimSpace(b.String())
					if text != "" {
						tm := st.line.Time
						if tm == 0 && st.words[0].Time > 0 {
							tm = st.words[0].Time
						}
						out = append(out, Line{Time: tm, Text: text, End: st.line.End, Words: st.words})
					}
				} else {
					text := strings.TrimSpace(st.plain.String())
					if text != "" {
						out = append(out, Line{Time: st.line.Time, Text: text, End: st.line.End})
					}
				}
				st = nil
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time < out[j].Time })
	if len(out) == 0 {
		return nil
	}
	return out
}

func ttmlAttrValue(attrs []xml.Attr, local string) (string, bool) {
	for _, a := range attrs {
		if a.Name.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

func ttmlAttrTime(attrs []xml.Attr, local string) float64 {
	v, ok := ttmlAttrValue(attrs, local)
	if !ok {
		return 0
	}
	return parseTTMLClock(v)
}

func ttmlHasRole(attrs []xml.Attr, role string) bool {
	v, ok := ttmlAttrValue(attrs, "role")
	if !ok {
		return false
	}
	for _, part := range strings.FieldsFunc(v, func(r rune) bool {
		return r == ' ' || r == ',' || r == '\t'
	}) {
		if strings.EqualFold(part, role) {
			return true
		}
	}
	return false
}

// parseTTMLClock understands TTML clock values in seconds ("12.345"),
// minutes ("1:34.580") and hours ("00:01:34.580").
func parseTTMLClock(s string) float64 {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0
	}
	parts := strings.Split(s, ":")
	vals := make([]float64, len(parts))
	for i, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return 0
		}
		vals[i] = v
	}
	switch len(vals) {
	case 1:
		return vals[0]
	case 2:
		return vals[0]*60 + vals[1]
	case 3:
		return vals[0]*3600 + vals[1]*60 + vals[2]
	default:
		return 0
	}
}
