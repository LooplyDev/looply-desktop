package stream

import "testing"

func audioFormatsFixture() map[string]any {
	fmtAt := func(itag int, mime string, bitrate int, url string) map[string]any {
		return map[string]any{
			"itag":     float64(itag),
			"mimeType": mime,
			"bitrate":  float64(bitrate),
			"url":      url,
		}
	}
	return map[string]any{
		"streamingData": map[string]any{
			"adaptiveFormats": []any{
				fmtAt(139, `audio/mp4; codecs="mp4a.40.5"`, 50002, "u139"),
				fmtAt(140, `audio/mp4; codecs="mp4a.40.2"`, 130539, "u140"),
				fmtAt(249, `audio/webm; codecs="opus"`, 58205, "u249"),
				fmtAt(250, `audio/webm; codecs="opus"`, 77005, "u250"),
				fmtAt(251, `audio/webm; codecs="opus"`, 151057, "u251"),
				fmtAt(137, `video/mp4; codecs="avc1"`, 4000000, "video"),
			},
		},
	}
}

func TestPickAudioURLTargets(t *testing.T) {
	fixture := audioFormatsFixture()
	cases := []struct {
		kbps int
		want string
	}{
		{0, "u140"},   // automatic keeps the compatible 128k AAC stream
		{48, "u139"},  // low AAC
		{64, "u250"},  // mid Opus
		{128, "u140"}, // AAC
		{160, "u251"}, // high Opus
		{999, "u140"}, // invalid targets fall back to automatic
	}
	for _, tc := range cases {
		if got := pickAudioURL(fixture, tc.kbps); got != tc.want {
			t.Errorf("pickAudioURL(%d) = %q, want %q", tc.kbps, got, tc.want)
		}
	}
}

func TestPickAudioURLFallsBackToNearest(t *testing.T) {
	body := map[string]any{
		"streamingData": map[string]any{
			"adaptiveFormats": []any{
				map[string]any{"itag": float64(250), "mimeType": "audio/webm; codecs=opus", "bitrate": float64(77005), "url": "u250"},
				map[string]any{"itag": float64(140), "mimeType": "audio/mp4; codecs=mp4a.40.2", "bitrate": float64(130539), "url": "u140"},
			},
		},
	}
	if got := pickAudioURL(body, 48); got != "u250" {
		t.Fatalf("nearest to 48 kbps = %q, want u250", got)
	}
	if got := pickAudioURL(body, 160); got != "u140" {
		t.Fatalf("nearest to 160 kbps = %q, want u140", got)
	}
}

func TestNormalizeQualityAndCacheReset(t *testing.T) {
	r := New()
	if got := NormalizeQualityKbps(64); got != 64 {
		t.Fatalf("NormalizeQualityKbps(64) = %d", got)
	}
	if got := NormalizeQualityKbps(123); got != 0 {
		t.Fatalf("NormalizeQualityKbps(123) = %d, want 0", got)
	}
	r.cache["abcdefghijk"] = cacheEntry{url: "old"}
	r.SetQualityKbps(160)
	if len(r.cache) != 0 {
		t.Fatalf("quality change did not clear cached URLs")
	}
	r.cache["abcdefghijk"] = cacheEntry{url: "keep"}
	r.SetQualityKbps(160)
	if len(r.cache) != 1 {
		t.Fatalf("unchanged quality unexpectedly cleared cache")
	}
	if got := ytdlpFormat(160); got != "bestaudio[abr<=175]/bestaudio/best" {
		t.Fatalf("ytdlpFormat(160) = %q", got)
	}
	if got := ytdlpFormat(0); got != "bestaudio[ext=m4a]/bestaudio/best" {
		t.Fatalf("ytdlpFormat(0) = %q", got)
	}
}
