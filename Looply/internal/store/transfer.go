package store

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// ErrInvalidState is returned when a state file cannot be understood.
var ErrInvalidState = errors.New("geçersiz durum dosyası")

// FormatState renders the user's settings and library as a portable text
// file: a short human-readable header followed by the state as JSON.
func FormatState(s Settings, version string, when time.Time) string {
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		raw = []byte("{}")
	}
	var b strings.Builder
	b.WriteString("# Looply durum kaydı\n")
	b.WriteString("# Bu dosyayı Looply > Ayarlar > Durumu içeri aktar ile geri yükleyebilirsin.\n")
	b.WriteString("# Sürüm: " + version + " · Tarih: " + when.Format("2006-01-02 15:04") + "\n")
	b.Write(raw)
	b.WriteString("\n")
	return b.String()
}

// ParseState reads a file produced by FormatState. Comment lines before the
// JSON body are ignored, so a plain JSON file works as well.
func ParseState(data []byte) (Settings, error) {
	text := strings.TrimPrefix(string(data), "\ufeff")
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return Settings{}, ErrInvalidState
	}
	body := text[start : end+1]
	var probe map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &probe); err != nil {
		return Settings{}, ErrInvalidState
	}
	// A real state file always carries at least the onboarding flag or the
	// theme; rejecting unrelated JSON keeps a wrong file from wiping data.
	_, hasOnboarded := probe["onboarded"]
	_, hasTheme := probe["theme"]
	if !hasOnboarded && !hasTheme {
		return Settings{}, ErrInvalidState
	}
	var s Settings
	if err := json.Unmarshal([]byte(body), &s); err != nil {
		return Settings{}, ErrInvalidState
	}
	return s, nil
}
