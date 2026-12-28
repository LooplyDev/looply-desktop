package main

import (
	"testing"

	"Looply/internal/spotify"
	"Looply/internal/ytm"
)

func TestSpotifyMatchScorePrefersExactMatch(t *testing.T) {
	tr := spotify.Track{Title: "Flower In A Hurricane", Artist: "Justice, Tame Impala"}
	exact := ytm.Item{Kind: ytm.KindSong, ID: "abcdefghijk", Title: "Flower In A Hurricane", Artist: "Justice", Subtitle: "Justice, Tame Impala"}
	remix := ytm.Item{Kind: ytm.KindSong, ID: "zzzzzzzzzzz", Title: "Flower In A Hurricane (Remix)", Artist: "Someone Else", Subtitle: "Someone Else"}
	other := ytm.Item{Kind: ytm.KindSong, ID: "yyyyyyyyyyy", Title: "Completely Different", Artist: "Nobody", Subtitle: "Nobody"}

	gotExact := spotifyMatchScore(tr, exact)
	gotRemix := spotifyMatchScore(tr, remix)
	gotOther := spotifyMatchScore(tr, other)
	if gotExact <= gotRemix || gotExact <= gotOther {
		t.Fatalf("scores exact=%d remix=%d other=%d; want exact highest", gotExact, gotRemix, gotOther)
	}
	if gotRemix <= gotOther {
		t.Fatalf("scores remix=%d other=%d; want remix above unrelated", gotRemix, gotOther)
	}
}

func TestNormalizeMatchText(t *testing.T) {
	cases := map[string]string{
		"  Hello, World!  ":     "hello world",
		"ADÉLA":                 "adéla",
		"Sevdanın Son Vuruşu":   "sevdanın son vuruşu",
		"Track (feat. Artist)":  "track feat artist",
		"Multiple   Spaces\t\n": "multiple spaces",
	}
	for in, want := range cases {
		if got := normalizeMatchText(in); got != want {
			t.Fatalf("normalizeMatchText(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestFirstSpotifyArtist(t *testing.T) {
	cases := map[string]string{
		"Justice, Tame Impala, SZA": "Justice",
		"Artist One & Artist Two":   "Artist One",
		"  Solo Artist  ":           "Solo Artist",
		"":                          "",
	}
	for in, want := range cases {
		if got := firstSpotifyArtist(in); got != want {
			t.Fatalf("firstSpotifyArtist(%q) = %q; want %q", in, got, want)
		}
	}
}
