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
	// Inline <mm:ss.xx> tags should become word timings while keeping line text.
	wordLine := lines[4]
	if len(wordLine.Words) != 2 {
		t.Fatalf("want 2 inline words, got %+v", wordLine.Words)
	}
	if wordLine.Words[0].Text != "Word " || wordLine.Words[1].Text != "timed" {
		t.Errorf("inline word texts = %+v", wordLine.Words)
	}
	if math.Abs(wordLine.Words[0].Time-30) > 0.001 || math.Abs(wordLine.Words[1].Time-31) > 0.001 {
		t.Errorf("inline word times = %+v", wordLine.Words)
	}
	if len(lines[0].Words) != 0 {
		t.Errorf("plain line should not have words: %+v", lines[0])
	}
}

func TestParseLyricsFile(t *testing.T) {
	src := `version: '1.0'
metadata:
  title: Test
  instrumental: false
lines:
- text: It isn't over
  start_ms: 9850
  end_ms: 12010
  words:
  - text: 'It '
    start_ms: 10023
  - text: 'isn''t '
    start_ms: 11294
  - text: over
    start_ms: 12002
- text: Plain line
  start_ms: 13000
  end_ms: 15000
plain: |-
  ignored
`
	lines := ParseLyricsFile(src)
	if len(lines) != 2 {
		t.Fatalf("want 2 lines, got %d: %+v", len(lines), lines)
	}
	if lines[0].Text != "It isn't over" || math.Abs(lines[0].Time-9.85) > 0.001 || math.Abs(lines[0].End-12.01) > 0.001 {
		t.Errorf("line 0 = %+v", lines[0])
	}
	if len(lines[0].Words) != 3 {
		t.Fatalf("want 3 words, got %+v", lines[0].Words)
	}
	if lines[0].Words[1].Text != "isn't " || math.Abs(lines[0].Words[1].Time-11.294) > 0.001 {
		t.Errorf("word 1 = %+v", lines[0].Words[1])
	}
	if lines[1].Text != "Plain line" || len(lines[1].Words) != 0 {
		t.Errorf("line 1 = %+v", lines[1])
	}
	if got := ParseLyricsFile("version: '1.0'\nlines: []\n"); got != nil {
		t.Fatalf("empty lines should return nil, got %+v", got)
	}
}

func TestBuildPrefersWordSyncFile(t *testing.T) {
	rec := &record{
		TrackName:    "Song",
		ArtistName:   "Artist",
		SyncedLyrics: "[00:01.00]Hello world\n",
		LyricsFile: `version: '1.0'
lines:
- text: Hello world
  start_ms: 1000
  end_ms: 2000
  words:
  - text: 'Hello '
    start_ms: 1000
  - text: world
    start_ms: 1500
`,
	}
	res := build(rec)
	if !res.Synced || len(res.Lines) != 1 || len(res.Lines[0].Words) != 2 {
		t.Fatalf("expected word-synced lines from lyricsfile, got %+v", res.Lines)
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
		"Blinding Lights (Official Video)":   "blinding lights",
		"Blinding Lights [Lyric Video]":      "blinding lights",
		"Hello (feat. Adele)":                "hello",
		"Blinding Lights - Remastered 2011":  "blinding lights",
		"(I Can't Get No) Satisfaction":      "i can t get no satisfaction",
		"Save Your Tears (Remix) ft. Ariana": "save your tears remix",
		"  Şımarık  (Official Audio)  ":      "şımarık",
		"Die With A Smile":                   "die with a smile",
	}
	for in, want := range cases {
		if got := normalize(in); got != want {
			t.Errorf("normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLrcRedIndentedLyricsFile(t *testing.T) {
	// lrc.red writes the list items indented under lines:, with two more
	// spaces for the word list.
	src := `version: '1.0'
metadata:
  title: "Creep"
lines:
  - text: "When you were here"
    start_ms: 19764
    end_ms: 21900
    words:
      - text: "When "
        start_ms: 19764
        end_ms: 20105
      - text: "you were "
        start_ms: 20105
        end_ms: 20326
      - text: "here"
        start_ms: 20326
        end_ms: 21900
`
	lines := ParseLyricsFile(src)
	if len(lines) != 1 || len(lines[0].Words) != 3 {
		t.Fatalf("want 1 line with 3 words, got %+v", lines)
	}
	if lines[0].Text != "When you were here" || math.Abs(lines[0].Time-19.764) > 0.001 || math.Abs(lines[0].End-21.9) > 0.001 {
		t.Errorf("line = %+v", lines[0])
	}
	if lines[0].Words[2].Text != "here" || math.Abs(lines[0].Words[2].Time-20.326) > 0.001 {
		t.Errorf("word = %+v", lines[0].Words[2])
	}
}

func TestLrcRedHitSelection(t *testing.T) {
	hit := lrcHit{ISRC: "GBAYE9200070", Title: "Creep", Artist: "Radiohead", Duration: 238}
	if !lrcHitConfident(hit, "creep", "radiohead") {
		t.Fatal("exact hit should be confident")
	}
	miss := lrcHit{ISRC: "X", Title: "Different Song", Artist: "Someone Else", Duration: 200}
	if lrcHitConfident(miss, "creep", "radiohead") {
		t.Fatal("unrelated hit must be rejected")
	}
	if lrcHitScore(hit, "creep", "radiohead", 238) <= lrcHitScore(miss, "creep", "radiohead", 200) {
		t.Fatal("matching hit should score higher")
	}
	if lrcHitConfident(lrcHit{Title: "Creep", Artist: "Radiohead"}, "creep", "radiohead") {
		t.Fatal("hit without ISRC must be rejected")
	}
}

func TestBuildSetsSourceAttribution(t *testing.T) {
	rec := &record{
		TrackName:    "Creep",
		ArtistName:   "Radiohead",
		SyncedLyrics: "[00:19.76]When you were here\n",
		source:       "lrc.red",
		sourceURL:    "https://lrc.red/s/GBAYE9200070",
	}
	res := build(rec)
	if res.Source != "lrc.red" || res.SourceURL != "https://lrc.red/s/GBAYE9200070" {
		t.Fatalf("attribution lost: %+v", res)
	}
}

func TestParseTTMLWordTiming(t *testing.T) {
	src := `<tt xmlns="http://www.w3.org/ns/ttml" xmlns:lrc="http://lrc.red/lyric-ttml-internal" xmlns:ttm="http://www.w3.org/ns/ttml#metadata" lrc:timing="Word" xml:lang="en"><head/><body><div>
<p begin="0.000" end="3.720" lrc:key="L1" ttm:agent="v1"><span begin="0.000" end="0.131">I</span> <span begin="0.131" end="0.333">just</span> <span begin="0.333" end="0.500">want</span> <span begin="0.500" end="0.666">to</span> <span begin="0.666" end="1.577">rewind,</span></p>
<p begin="1:34.580" end="1:40.712" lrc:key="L2"><span begin="1:34.580" end="1:35.201">Baby,</span> <span begin="1:35.201" end="1:35.551">come</span> <span begin="1:35.852" end="1:36.680">home</span> <span ttm:role="x-bg"><span begin="1:36.805" end="1:37.008">(So</span> <span begin="1:37.008" end="1:37.309">baby,</span></span></p>
<p begin="100.0" end="105.0">Instrumental break</p>
</div></body></tt>`
	lines := ParseTTML(src)
	if len(lines) != 3 {
		t.Fatalf("want 3 lines, got %d: %+v", len(lines), lines)
	}
	if lines[0].Text != "I just want to rewind," || math.Abs(lines[0].Time) > 0.001 || math.Abs(lines[0].End-3.72) > 0.001 {
		t.Errorf("line 0 = %+v", lines[0])
	}
	if len(lines[0].Words) != 5 {
		t.Fatalf("want 5 words, got %+v", lines[0].Words)
	}
	if lines[0].Words[0].Text != "I " || lines[0].Words[4].Text != "rewind," {
		t.Errorf("word spacing = %+v", lines[0].Words)
	}
	if math.Abs(lines[0].Words[4].Time-0.666) > 0.001 {
		t.Errorf("word timing = %+v", lines[0].Words[4])
	}
	if lines[1].Text != "Baby, come home" || math.Abs(lines[1].Time-94.58) > 0.001 {
		t.Errorf("line 1 = %+v", lines[1])
	}
	if len(lines[1].Words) != 3 {
		t.Fatalf("background vocal leaked into words: %+v", lines[1].Words)
	}
	if lines[1].Words[2].Text != "home" || math.Abs(lines[1].Words[2].Time-95.852) > 0.001 {
		t.Errorf("line 1 last word = %+v", lines[1].Words[2])
	}
	if lines[2].Text != "Instrumental break" || len(lines[2].Words) != 0 {
		t.Errorf("plain TTML line = %+v", lines[2])
	}
	if !hasWordTiming(lines[:2]) {
		t.Fatal("word timing should be detected")
	}
}

func TestParseTTMLLineLevelIsNotWordSync(t *testing.T) {
	src := `<tt><body><div><p begin="1.0" end="4.0">Only line timing</p></div></body></tt>`
	lines := ParseTTML(src)
	if len(lines) != 1 || lines[0].Text != "Only line timing" {
		t.Fatalf("unexpected lines: %+v", lines)
	}
	if hasWordTiming(lines) {
		t.Fatal("line-level TTML must not count as word timing")
	}
}

func TestBuildUsesTTMLOnlyWithWords(t *testing.T) {
	rec := &record{
		TrackName:  "Song",
		ArtistName: "Artist",
		TTML:       `<tt><body><div><p begin="1.0" end="2.0"><span begin="1.0" end="1.5">Hello</span> <span begin="1.5" end="2.0">world</span></p></div></body></tt>`,
		source:     "bini",
		sourceURL:  "https://lrc.red/s/TEST",
	}
	res := build(rec)
	if !res.Synced || len(res.Lines) != 1 || len(res.Lines[0].Words) != 2 || res.Source != "bini" {
		t.Fatalf("expected word-synced TTML result, got %+v", res)
	}
	lineOnly := &record{TrackName: "Song", ArtistName: "Artist", TTML: `<tt><body><div><p begin="1.0" end="2.0">plain</p></div></body></tt>`}
	if res := build(lineOnly); res.Synced {
		t.Fatalf("line-only TTML must not be treated as synced word result: %+v", res)
	}
}

func TestBiniHitSelection(t *testing.T) {
	hit := biniHit{TrackName: "Shut up My Moms Calling", ArtistName: "Hotel Ugly", Duration: 136, LyricsURL: "https://lrc.red/s/X.ttml"}
	if !biniHitConfident(hit, normalize("Shut up My Moms Calling"), normalize("Hotel Ugly"), 136) {
		t.Fatal("matching Bini hit should be confident")
	}
	wrong := biniHit{TrackName: "Different Song", ArtistName: "Someone Else", Duration: 136, LyricsURL: "https://lrc.red/s/Y.ttml"}
	if biniHitConfident(wrong, normalize("Shut up My Moms Calling"), normalize("Hotel Ugly"), 136) {
		t.Fatal("unrelated Bini hit must be rejected")
	}
	if !(biniHitScore(hit, "shut up my moms calling", "hotel ugly", 136) > biniHitScore(wrong, "shut up my moms calling", "hotel ugly", 136)) {
		t.Fatal("matching Bini hit should score higher")
	}
	sped := biniHit{TrackName: "Shut up My Moms Calling (Sped Up)", ArtistName: "Hotel Ugly", Duration: 136, LyricsURL: "https://lrc.red/s/Z.ttml"}
	if biniHitConfident(sped, normalize("Shut up My Moms Calling"), normalize("Hotel Ugly"), 165) {
		t.Fatal("large duration mismatch (sped-up version) must be rejected")
	}
	if !biniHitConfident(sped, normalize("Shut up My Moms Calling"), normalize("Hotel Ugly"), 136) {
		t.Fatal("matching duration should be accepted")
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
