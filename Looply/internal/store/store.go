// Package store persists the user's Looply preferences and library as JSON.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"Looply/internal/ytm"
)

// CustomPlaylist is a user-created playlist stored locally in settings.
type CustomPlaylist struct {
	ID     string     `json:"id"`
	Title  string     `json:"title"`
	Tracks []ytm.Item `json:"tracks"`
}

type Settings struct {
	Onboarded       bool             `json:"onboarded"`
	TermsAccepted   bool             `json:"termsAccepted"`
	TermsVersion    string           `json:"termsVersion"`
	TermsAcceptedAt string           `json:"termsAcceptedAt"`
	Theme           string           `json:"theme"`  // "dark" | "light"
	Accent          string           `json:"accent"` // "bordo" | "mono"
	Lang            string           `json:"lang"`   // "tr" | "en"
	Snow            bool             `json:"snow"`
	Volume          float64          `json:"volume"`
	AudioKbps       int              `json:"audioKbps"`    // 0 = auto; 48 | 64 | 128 | 160
	DownloadKbps    int              `json:"downloadKbps"` // 0 = auto; 48 | 64 | 128 | 160
	Liked           []ytm.Item       `json:"liked"`
	Recent          []ytm.Item       `json:"recent"`
	Playlists       []ytm.Item       `json:"playlists"`
	CustomPlaylists []CustomPlaylist `json:"customPlaylists"`
	NewYearEnabled  bool             `json:"newYearEnabled,omitempty"`
	NewYearSong     *ytm.Item        `json:"newYearSong,omitempty"`
	NewYearOffset   int              `json:"newYearOffset,omitempty"`
	NewYearNotice   string           `json:"newYearNotice,omitempty"`
}

func Default() Settings {
	return Settings{Onboarded: false, Theme: "dark", Accent: "bordo", Lang: "tr", Snow: true, Volume: 0.8}
}

// NormalizeAudioKbps maps an audio quality preference to one of the offered
// kbps targets, falling back to automatic (0) for unknown values.
func NormalizeAudioKbps(kbps int) int {
	switch kbps {
	case 48, 64, 128, 160:
		return kbps
	default:
		return 0
	}
}

// NormalizeDownloadKbps maps a download audio quality preference to one of
// the offered kbps targets, falling back to automatic (0) for unknown values.
func NormalizeDownloadKbps(kbps int) int {
	return NormalizeAudioKbps(kbps)
}

type Store struct {
	mu   sync.Mutex
	path string
}

func New() *Store {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return &Store{path: filepath.Join(dir, "Looply", "settings.json")}
}

func (s *Store) Path() string { return s.path }

// Load reads settings from disk. A missing or unreadable file yields defaults.
func (s *Store) Load() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return Default()
	}
	st := Default()
	if err := json.Unmarshal(raw, &st); err != nil {
		return Default()
	}
	if st.Theme != "light" && st.Theme != "dark" {
		st.Theme = "dark"
	}
	if st.Accent != "mono" {
		st.Accent = "bordo"
	}
	if st.Lang == "" {
		st.Lang = "tr"
	}
	if st.Volume < 0 || st.Volume > 1 {
		st.Volume = 0.8
	}
	st.AudioKbps = NormalizeAudioKbps(st.AudioKbps)
	st.DownloadKbps = NormalizeDownloadKbps(st.DownloadKbps)
	if st.Liked == nil {
		st.Liked = []ytm.Item{}
	}
	if st.Recent == nil {
		st.Recent = []ytm.Item{}
	}
	if st.Playlists == nil {
		st.Playlists = []ytm.Item{}
	}
	if st.CustomPlaylists == nil {
		st.CustomPlaylists = []CustomPlaylist{}
	}
	for i := range st.CustomPlaylists {
		if st.CustomPlaylists[i].Tracks == nil {
			st.CustomPlaylists[i].Tracks = []ytm.Item{}
		}
	}
	return st
}

func (s *Store) Save(st Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return errors.New("ayar klasörü oluşturulamadı")
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Reset removes the persisted settings so the next launch behaves like a
// first run. Missing files are not an error.
func (s *Store) Reset() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range []string{s.path + ".tmp", s.path} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
