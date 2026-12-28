package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode"

	"Looply/internal/spotify"
	"Looply/internal/ytm"
)

// SpotifyImportResult is returned to the frontend after matching a Spotify
// playlist against YouTube Music. The frontend stores it as a custom playlist.
type SpotifyImportResult struct {
	Title   string     `json:"title"`
	Tracks  []ytm.Item `json:"tracks"`
	Total   int        `json:"total"`
	Skipped int        `json:"skipped"`
}

const (
	spotifyMaxTracks   = 500
	spotifyWorkers     = 6
	spotifyMatchWindow = 3 * time.Minute
	spotifyGoodMatch   = 70
)

// ImportSpotifyPlaylist reads a public Spotify playlist link, searches YouTube
// Music for every track and returns the best matches in playlist order.
func (a *App) ImportSpotifyPlaylist(rawURL string) (*SpotifyImportResult, error) {
	lang := a.store.Load().Lang
	invalidMsg, emptyMsg, fetchMsg, noneMsg := spotifyErrorTexts(lang)
	id, err := spotify.ParsePlaylistID(rawURL)
	if err != nil {
		return nil, errors.New(invalidMsg)
	}
	ctx, cancel := context.WithTimeout(a.reqCtx(), spotifyMatchWindow)
	defer cancel()
	pl, err := a.spotify.Playlist(ctx, id)
	if err != nil {
		if errors.Is(err, spotify.ErrInvalidLink) {
			return nil, errors.New(invalidMsg)
		}
		return nil, errors.New(fetchMsg)
	}
	if len(pl.Tracks) == 0 {
		return nil, errors.New(emptyMsg)
	}
	total := len(pl.Tracks)
	tracks := pl.Tracks
	if len(tracks) > spotifyMaxTracks {
		tracks = tracks[:spotifyMaxTracks]
	}
	matched := matchSpotifyTracks(ctx, a.ytm, tracks, spotifyWorkers)
	if len(matched) == 0 {
		return nil, errors.New(noneMsg)
	}
	skipped := total - len(matched)
	if skipped < 0 {
		skipped = 0
	}
	title := strings.TrimSpace(pl.Title)
	if title == "" {
		title = "Spotify Playlist"
	}
	return &SpotifyImportResult{
		Title:   title,
		Tracks:  matched,
		Total:   total,
		Skipped: skipped,
	}, nil
}

func spotifyErrorTexts(lang string) (invalid, empty, fetch, none string) {
	if lang == "en" {
		return "Invalid Spotify playlist link",
			"This playlist has no tracks",
			"Could not fetch the Spotify playlist",
			"No tracks could be matched on YouTube Music"
	}
	return "Geçersiz Spotify çalma listesi bağlantısı",
		"Bu çalma listesinde parça yok",
		"Spotify çalma listesi alınamadı",
		"Hiçbir parça YouTube Music'te bulunamadı"
}

func matchSpotifyTracks(ctx context.Context, c *ytm.Client, tracks []spotify.Track, workers int) []ytm.Item {
	if len(tracks) == 0 {
		return []ytm.Item{}
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(tracks) {
		workers = len(tracks)
	}
	results := make([]*ytm.Item, len(tracks))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				if it := matchSpotifyTrack(ctx, c, tracks[i]); it != nil {
					results[i] = it
				}
			}
		}()
	}
	for i := range tracks {
		if ctx.Err() != nil {
			break
		}
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	out := make([]ytm.Item, 0, len(tracks))
	seen := make(map[string]bool, len(tracks))
	for _, it := range results {
		if it == nil || it.ID == "" || seen[it.ID] {
			continue
		}
		seen[it.ID] = true
		out = append(out, *it)
	}
	return out
}

func matchSpotifyTrack(ctx context.Context, c *ytm.Client, tr spotify.Track) *ytm.Item {
	title := strings.TrimSpace(tr.Title)
	if title == "" {
		return nil
	}
	artist := firstSpotifyArtist(tr.Artist)
	queries := make([]string, 0, 2)
	if artist != "" {
		queries = append(queries, strings.TrimSpace(title+" "+artist))
	}
	queries = append(queries, title)
	var best *ytm.Item
	bestScore := -1
	for _, q := range queries {
		if q == "" {
			continue
		}
		items, err := c.Search(ctx, q, "songs")
		if err != nil {
			continue
		}
		for i := range items {
			it := items[i]
			if it.Kind != ytm.KindSong || len(it.ID) != 11 {
				continue
			}
			sc := spotifyMatchScore(tr, it)
			if sc > bestScore {
				copy := it
				best = &copy
				bestScore = sc
			}
		}
		if best != nil && bestScore >= spotifyGoodMatch {
			break
		}
	}
	return best
}

func firstSpotifyArtist(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if i := strings.IndexAny(s, ",&"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func spotifyMatchScore(tr spotify.Track, it ytm.Item) int {
	score := 0
	wantTitle := normalizeMatchText(tr.Title)
	gotTitle := normalizeMatchText(it.Title)
	if wantTitle != "" && gotTitle != "" {
		switch {
		case wantTitle == gotTitle:
			score += 60
		case strings.Contains(gotTitle, wantTitle) || strings.Contains(wantTitle, gotTitle):
			score += 42
		default:
			score += int(35 * tokenOverlap(wantTitle, gotTitle))
		}
	}
	wantArtist := normalizeMatchText(tr.Artist)
	gotArtist := normalizeMatchText(it.Artist + " " + it.Subtitle)
	if wantArtist != "" && gotArtist != "" {
		score += int(40 * tokenOverlap(wantArtist, gotArtist))
	} else if wantArtist == "" {
		score += 10
	}
	return score
}

func tokenOverlap(a, b string) float64 {
	at := strings.Fields(normalizeMatchText(a))
	bt := strings.Fields(normalizeMatchText(b))
	if len(at) == 0 || len(bt) == 0 {
		return 0
	}
	set := make(map[string]bool, len(bt))
	for _, tok := range bt {
		set[tok] = true
	}
	hits := 0
	for _, tok := range at {
		if set[tok] {
			hits++
			continue
		}
		if len([]rune(tok)) >= 4 {
			for _, other := range bt {
				if strings.Contains(other, tok) || strings.Contains(tok, other) {
					hits++
					break
				}
			}
		}
	}
	return float64(hits) / float64(len(at))
}

func normalizeMatchText(s string) string {
	var b strings.Builder
	lastSpace := true
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}
