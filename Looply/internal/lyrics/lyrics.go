// Package lyrics looks up time-synced song lyrics from LRCLIB (lrclib.net).
//
// LRCLIB is a free, key-less community lyrics database. It exposes /api/get
// for a single exact match and /api/search for a list of candidates. This
// package normalises noisy YouTube Music titles, tries the exact lookup
// first, falls back to search, and parses LRC timestamps into plain
// {time, text} lines the player can follow in real time.
package lyrics

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	apiBase   = "https://lrclib.net/api"
	userAgent = "Looply/0.2.3 (https://looplybeta.gt.tc)"
)

// Line is one lyric line with its start time in seconds.
type Line struct {
	Time float64 `json:"time"`
	Text string  `json:"text"`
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
}

type cacheEntry struct {
	res     *Result
	expires time.Time
}

// Client is a small, cached LRCLIB client. It is safe for concurrent use.
type Client struct {
	http  *http.Client
	mu    sync.Mutex
	cache map[string]cacheEntry
}

// New returns a Client ready to use.
func New() *Client {
	return &Client{
		http:  &http.Client{Timeout: 12 * time.Second},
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
// Result simply has Found == false.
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

	// 1) Exact lookup. LRCLIB matches names literally, so try the raw title
	//    first and then the cleaned one.
	rec := c.get(ctx, title, artist, duration)
	if rec == nil && cleanTitle != "" && (cleanTitle != strings.ToLower(title) || cleanArtist != strings.ToLower(artist)) {
		rec = c.get(ctx, cleanTitle, cleanArtist, duration)
	}

	// 2) Search fallback when the exact lookup missed, or matched only
	//    unsynced lyrics while a synced variant may still exist.
	if rec == nil || !usable(rec) {
		if alt, _ := c.search(ctx, cleanTitle, cleanArtist, title, artist, duration); alt != nil {
			rec = alt
		}
	} else if rec.SyncedLyrics == "" && !rec.Instrumental {
		if alt, sc := c.search(ctx, cleanTitle, cleanArtist, title, artist, duration); alt != nil && alt.SyncedLyrics != "" && sc >= 105 {
			rec = alt
		}
	}

	if rec == nil {
		res := emptyResult()
		c.store(key, res, 10*time.Minute)
		return res, nil
	}
	res := build(rec)
	c.store(key, res, 30*time.Minute)
	return res, nil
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

	var best *record
	bestScore := math.Inf(-1)
	for i, q := range queries {
		var list []record
		code, err := c.fetch(ctx, apiBase+"/search?"+q.Encode(), &list)
		if err != nil || code != http.StatusOK {
			continue
		}
		for j := range list {
			rec := &list[j]
			if !usable(rec) {
				continue
			}
			sc := score(rec, cleanTitle, cleanArtist, duration)
			if sc > bestScore {
				bestScore = sc
				best = rec
			}
		}
		// The first query is the most specific; stop early on a confident hit.
		if i == 0 && best != nil && bestScore >= 105 {
			break
		}
	}
	return best, bestScore
}

// score ranks a candidate: synced lyrics first, then duration, then names.
func score(rec *record, cleanTitle, cleanArtist string, duration float64) float64 {
	s := 0.0
	switch {
	case strings.TrimSpace(rec.SyncedLyrics) != "":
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
		strings.TrimSpace(rec.PlainLyrics) != "")
}

func build(rec *record) *Result {
	res := &Result{
		Found:        true,
		Instrumental: rec.Instrumental,
		TrackName:    rec.TrackName,
		ArtistName:   rec.ArtistName,
		Lines:        []Line{},
	}
	if rec.Instrumental {
		return res
	}
	if lines := ParseLRC(rec.SyncedLyrics); len(lines) > 0 {
		res.Synced = true
		res.Lines = lines
		return res
	}
	res.Plain = strings.TrimSpace(rec.PlainLyrics)
	return res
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
	wordTsRe = regexp.MustCompile(`<\d{1,3}:\d{1,2}(?:[.:]\d{1,3})?>`)
)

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
			frac := 0.0
			if f := m[3]; f != "" {
				n, _ := strconv.Atoi(f)
				switch len(f) {
				case 1:
					frac = float64(n) / 10
				case 2:
					frac = float64(n) / 100
				default:
					frac = float64(n) / 1000
				}
			}
			times = append(times, float64(mins*60+secs)+frac)
			s = strings.TrimLeft(s[len(m[0]):], " \t")
		}
		if len(times) == 0 {
			continue
		}
		text := strings.TrimSpace(wordTsRe.ReplaceAllString(s, ""))
		if text == "" {
			continue
		}
		for _, v := range times {
			v -= offset
			if v < 0 {
				v = 0
			}
			out = append(out, Line{Time: v, Text: text})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time < out[j].Time })
	return out
}
