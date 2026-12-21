package lyrics

import (
	"math"
	"testing"
)

func TestParseLRC(t *testing.T) {
	src := "[ar:Test Artist]\n[ti:Test Song]\n[00:12.34] First line\n[00:15.00][01:02.50] Repeated line\n[00:20]No fraction\n[00:25.123]Milliseconds\n\n[00:30.00]<00:30.00>Word <00:31.00>timed\n"
	lines := ParseLRC(src)
	if len(lines) != 6 {
		t.Fatalf("want 6 lines, got %d: %+v", len(lines), lines)
	}
	want := []struct {
		time float64
		text string
	}{
		{12.34, "First line"},
		{15.00, "Repeated line"},
		{20.00, "No fraction"},
		{25.123, "Milliseconds"},
		{30.00, "Word timed"},
		{62.50, "Repeated line"},
	}
	for i, w := range want {
		if lines[i].Text != w.text {
			t.Errorf("line %d text = %q, want %q", i, lines[i].Text, w.text)
		}
		if math.Abs(lines[i].Time-w.time) > 0.001 {
			t.Errorf("line %d time = %v, want %v", i, lines[i].Time, w.time)
		}
	}
}

func TestParseLRCOffsetAndEmpty(t *testing.T) {
	if got := ParseLRC(""); got != nil {
		t.Fatalf("empty input should return nil, got %v", got)
	}
	lines := ParseLRC("[offset:500]\n[00:10.00]Late\n")
	if len(lines) != 1 || math.Abs(lines[0].Time-9.5) > 0.001 {
		t.Fatalf("offset not applied: %+v", lines)
	}
}

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Blinding Lights (Official Video)":     "blinding lights",
		"Blinding Lights [Lyric Video]":        "blinding lights",
		"Hello (feat. Adele)":                  "hello",
		"Blinding Lights - Remastered 2011":    "blinding lights",
		"(I Can't Get No) Satisfaction":        "i can t get no satisfaction",
		"Save Your Tears (Remix) ft. Ariana":   "save your tears remix",
		"  Şımarık  (Official Audio)  ":        "şımarık",
		"Die With A Smile":                     "die with a smile",
	}
	for in, want := range cases {
		if got := normalize(in); got != want {
			t.Errorf("normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestScorePrefersSyncedAndCloseDuration(t *testing.T) {
	synced := &record{TrackName: "Blinding Lights", ArtistName: "The Weeknd", Duration: 200, SyncedLyrics: "[00:01.00]hi"}
	plain := &record{TrackName: "Blinding Lights", ArtistName: "The Weeknd", Duration: 200, PlainLyrics: "hi"}
	if score(synced, "blinding lights", "the weeknd", 200) <= score(plain, "blinding lights", "the weeknd", 200) {
		t.Fatal("synced candidate should score higher than plain")
	}
	other := &record{TrackName: "Blinding Lights", ArtistName: "The Weeknd", Duration: 263, SyncedLyrics: "[00:01.00]hi"}
	if score(synced, "blinding lights", "the weeknd", 200) <= score(other, "blinding lights", "the weeknd", 200) {
		t.Fatal("duration match should score higher")
	}
}

