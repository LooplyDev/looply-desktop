package store

import (
	"strings"
	"testing"
	"time"

	"Looply/internal/ytm"
)

func TestStateRoundTrip(t *testing.T) {
	in := Default()
	in.Onboarded = true
	in.Theme = "light"
	in.Accent = "mono"
	in.Lang = "en"
	in.Snow = false
	in.Volume = 0.42
	in.AudioKbps = 128
	in.DownloadKbps = 64
	in.Liked = []ytm.Item{{Kind: "song", ID: "abcdefghijk", Title: "Şarkı", Artist: "Sanatçı"}}
	in.Recent = []ytm.Item{{Kind: "song", ID: "abcdefghijk", Title: "Şarkı"}}
	in.Playlists = []ytm.Item{{Kind: "playlist", ID: "PL123", Title: "Liste"}}

	text := FormatState(in, "0.2.1", time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC))
	if !strings.HasPrefix(text, "# Looply") {
		t.Fatalf("missing header: %q", text[:20])
	}
	out, err := ParseState([]byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if out.Theme != "light" || out.Accent != "mono" || out.Lang != "en" || out.Snow || out.Volume != 0.42 || out.AudioKbps != 128 || out.DownloadKbps != 64 || !out.Onboarded {
		t.Fatalf("settings mismatch: %+v", out)
	}
	if len(out.Liked) != 1 || out.Liked[0].ID != "abcdefghijk" || out.Liked[0].Title != "Şarkı" {
		t.Fatalf("liked mismatch: %+v", out.Liked)
	}
	if len(out.Recent) != 1 || len(out.Playlists) != 1 {
		t.Fatalf("library mismatch: %+v", out)
	}
}

func TestParseStateRejectsNoise(t *testing.T) {
	for _, in := range []string{"", "merhaba", "{", "{\"foo\":1}", "[1,2,3]", "{\"theme\": nope}"} {
		if _, err := ParseState([]byte(in)); err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
	// Plain JSON without the header is accepted too.
	if _, err := ParseState([]byte("{\"theme\":\"dark\"}")); err != nil {
		t.Fatalf("plain json: %v", err)
	}
}
