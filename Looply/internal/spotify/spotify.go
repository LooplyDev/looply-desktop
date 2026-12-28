// Package spotify reads public playlist metadata from Spotify's embed page.
// It needs no API key or account.
package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var (
	// ErrInvalidLink is returned when the given text is not a playlist link.
	ErrInvalidLink = errors.New("invalid spotify playlist link")
	// ErrUnavailable is returned when the embed page has no playlist data.
	ErrUnavailable = errors.New("spotify playlist unavailable")
)

const (
	embedBaseURL = "https://open.spotify.com/embed/playlist/"
	maxPageBytes = 12 << 20
	userAgent    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

var (
	rePlaylistURL = regexp.MustCompile(`(?i)(?:open\.spotify\.com|play\.spotify\.com)/(?:intl-[a-z-]+/)?(?:embed/)?playlist/([A-Za-z0-9]+)`)
	rePlaylistURI = regexp.MustCompile(`(?i)spotify:(?:user:[^:]+:)?playlist:([A-Za-z0-9]+)`)
	reBareID      = regexp.MustCompile(`^[A-Za-z0-9]{22}$`)
	reNextData    = regexp.MustCompile(`(?s)<script[^>]+id="__NEXT_DATA__"[^>]*>(.*?)</script>`)
)

// Track is one entry in a Spotify playlist.
type Track struct {
	Title      string
	Artist     string
	DurationMS int
}

// Playlist is the public metadata parsed from a Spotify embed page.
type Playlist struct {
	ID     string
	Title  string
	Tracks []Track
}

// Client fetches public Spotify playlist embed pages.
type Client struct {
	http *http.Client
}

// New returns a Spotify embed client with a bounded request timeout.
func New() *Client {
	return &Client{http: &http.Client{Timeout: 20 * time.Second}}
}

// ParsePlaylistID accepts playlist links, spotify: URIs and bare playlist IDs.
func ParsePlaylistID(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ErrInvalidLink
	}
	for _, re := range []*regexp.Regexp{rePlaylistURL, rePlaylistURI} {
		if m := re.FindStringSubmatch(s); len(m) == 2 {
			return m[1], nil
		}
	}
	if reBareID.MatchString(s) {
		return s, nil
	}
	return "", ErrInvalidLink
}

// Playlist fetches and parses the public embed page for playlist id.
func (c *Client) Playlist(ctx context.Context, id string) (*Playlist, error) {
	if id == "" || strings.ContainsAny(id, "/?#") {
		return nil, ErrInvalidLink
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, embedBaseURL+id, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "tr,en;q=0.9")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("spotify embed: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes))
	if err != nil {
		return nil, err
	}
	return ParseEmbedHTML(id, body)
}

// ParseEmbedHTML extracts playlist metadata from a Spotify embed page.
func ParseEmbedHTML(id string, body []byte) (*Playlist, error) {
	m := reNextData.FindSubmatch(body)
	if len(m) != 2 {
		return nil, ErrUnavailable
	}
	pl, err := ParseNextData(m[1])
	if err != nil {
		return nil, err
	}
	if pl.Title == "" && len(pl.Tracks) == 0 {
		return nil, ErrUnavailable
	}
	pl.ID = id
	return pl, nil
}

// ParseNextData parses the __NEXT_DATA__ JSON payload of an embed page.
func ParseNextData(raw []byte) (*Playlist, error) {
	var root struct {
		Props struct {
			PageProps struct {
				State struct {
					Data struct {
						Entity struct {
							Name      string `json:"name"`
							Title     string `json:"title"`
							TrackList []struct {
								Title    string `json:"title"`
								Subtitle string `json:"subtitle"`
								Duration int    `json:"duration"`
							} `json:"trackList"`
						} `json:"entity"`
					} `json:"data"`
				} `json:"state"`
			} `json:"pageProps"`
		} `json:"props"`
	}
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, ErrUnavailable
	}
	ent := root.Props.PageProps.State.Data.Entity
	title := cleanSpace(ent.Name)
	if title == "" {
		title = cleanSpace(ent.Title)
	}
	pl := &Playlist{Title: title}
	for _, tr := range ent.TrackList {
		name := cleanSpace(tr.Title)
		if name == "" {
			continue
		}
		pl.Tracks = append(pl.Tracks, Track{
			Title:      name,
			Artist:     cleanSpace(tr.Subtitle),
			DurationMS: tr.Duration,
		})
	}
	return pl, nil
}

func cleanSpace(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "\u202f", " ")
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}
