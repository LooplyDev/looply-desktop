package spotify

import (
	"strings"
	"testing"
)

func TestParsePlaylistID(t *testing.T) {
	const id = "37i9dQZF1DXcBWIGoYBM5M"
	cases := []string{
		"https://open.spotify.com/playlist/" + id,
		"https://open.spotify.com/playlist/" + id + "?si=abc123&utm_source=copy-link",
		"https://open.spotify.com/intl-tr/playlist/" + id,
		"https://open.spotify.com/embed/playlist/" + id,
		"https://play.spotify.com/playlist/" + id,
		"spotify:playlist:" + id,
		"spotify:user:looply:playlist:" + id,
		"  " + id + "  ",
	}
	for _, raw := range cases {
		got, err := ParsePlaylistID(raw)
		if err != nil || got != id {
			t.Fatalf("ParsePlaylistID(%q) = %q, %v; want %q", raw, got, err, id)
		}
	}
	bad := []string{
		"",
		"https://open.spotify.com/album/4aawyAB9vmqN3uQ7FjRGTy",
		"https://open.spotify.com/artist/1dfeR4HaWDbWqFHLkxsg1d",
		"not a link",
		"spotify:track:4cOdK2wGLETKBW3PvgPWqT",
	}
	for _, raw := range bad {
		if got, err := ParsePlaylistID(raw); err == nil {
			t.Fatalf("ParsePlaylistID(%q) = %q; want error", raw, got)
		}
	}
}

func TestParseEmbedHTML(t *testing.T) {
	html := `<!doctype html><html><head></head><body>
		<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"state":{"data":{"entity":{"name":"Gece Listesi","trackList":[{"title":"First Song","subtitle":"Artist One, Artist Two","duration":181000},{"title":"  Second\u00a0Song  ","subtitle":"Solo\u00a0Artist","duration":205000},{"title":"","subtitle":"Skip Me"}]}}}}}}</script>
	</body></html>`
	pl, err := ParseEmbedHTML("abc123", []byte(html))
	if err != nil {
		t.Fatalf("ParseEmbedHTML: %v", err)
	}
	if pl.ID != "abc123" || pl.Title != "Gece Listesi" {
		t.Fatalf("playlist = %+v", pl)
	}
	if len(pl.Tracks) != 2 {
		t.Fatalf("tracks = %d; want 2", len(pl.Tracks))
	}
	if pl.Tracks[0].Title != "First Song" || pl.Tracks[0].Artist != "Artist One, Artist Two" || pl.Tracks[0].DurationMS != 181000 {
		t.Fatalf("track[0] = %+v", pl.Tracks[0])
	}
	if pl.Tracks[1].Title != "Second Song" || pl.Tracks[1].Artist != "Solo Artist" {
		t.Fatalf("track[1] = %+v", pl.Tracks[1])
	}
}

func TestParseEmbedHTMLMissingData(t *testing.T) {
	if _, err := ParseEmbedHTML("id", []byte("<html><body>nope</body></html>")); err == nil {
		t.Fatalf("expected error for missing __NEXT_DATA__")
	}
	if _, err := ParseEmbedHTML("id", []byte(`<script id="__NEXT_DATA__" type="application/json">{"props":{}}</script>`)); err == nil {
		t.Fatalf("expected error for empty entity")
	}
	if _, err := ParseNextData([]byte(strings.Repeat("{", 10))); err == nil {
		t.Fatalf("expected error for malformed JSON")
	}
}
