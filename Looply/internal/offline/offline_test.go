package offline

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"Looply/internal/ytm"
)

const sampleAudio = "0123456789abcdefghijklmnopqrstuvwxyz"

func waitState(t *testing.T, ch <-chan Status, want string) Status {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case st := <-ch:
			if st.State == want {
				return st
			}
		case <-deadline:
			t.Fatalf("timed out waiting for %q", want)
			return Status{}
		}
	}
}

func TestDownloadServeAndRemove(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mp4")
		w.Header().Set("Content-Length", "36")
		_, _ = w.Write([]byte(sampleAudio))
	}))
	defer srv.Close()

	dir := filepath.Join(t.TempDir(), "offline")
	events := make(chan Status, 16)
	qualityCh := make(chan int, 1)
	m := New(dir, func(id string, quality int) (string, error) {
		qualityCh <- quality
		return srv.URL + "/videoplayback?id=" + id + "&itag=140&mime=audio%2Fmp4", nil
	}, func(st Status) { events <- st })

	item := ytm.Item{Kind: "song", ID: "dQw4w9WgXcQ", Title: "Test"}
	if err := m.Start(item, 64); err != nil {
		t.Fatalf("Start: %v", err)
	}
	done := waitState(t, events, "done")
	if done.Entry == nil || done.Entry.Size != int64(len(sampleAudio)) || done.Entry.Ext != "m4a" {
		t.Fatalf("unexpected done event: %+v", done)
	}
	if gotQuality := <-qualityCh; gotQuality != 64 {
		t.Fatalf("quality = %d, want 64", gotQuality)
	}

	path := filepath.Join(dir, "dQw4w9WgXcQ.m4a")
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != sampleAudio {
		t.Fatalf("stored file = %q, err = %v", raw, err)
	}

	list := m.List()
	if len(list) != 1 || list[0].ID != item.ID {
		t.Fatalf("List = %+v", list)
	}
	url := m.LocalURL(item.ID)
	if url != "/offline-audio/dQw4w9WgXcQ.m4a" {
		t.Fatalf("LocalURL = %q", url)
	}

	// Full request through ServeAsset.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	if !m.ServeAsset(rec, req) {
		t.Fatal("ServeAsset did not claim the offline route")
	}
	if rec.Code != http.StatusOK || rec.Body.String() != sampleAudio {
		t.Fatalf("serve status=%d body=%q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "audio/mp4" {
		t.Fatalf("content-type = %q", ct)
	}

	// Range request must be honored so the player can seek offline.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Range", "bytes=10-13")
	m.ServeAsset(rec, req)
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "abcd" {
		t.Fatalf("range status=%d body=%q", rec.Code, rec.Body.String())
	}

	// Unknown path falls through to the regular asset server.
	rec = httptest.NewRecorder()
	if m.ServeAsset(rec, httptest.NewRequest(http.MethodGet, "/js/app.js", nil)) {
		t.Fatal("ServeAsset claimed a regular asset")
	}
	// Traversal attempts are rejected.
	rec = httptest.NewRecorder()
	if !m.ServeAsset(rec, httptest.NewRequest(http.MethodGet, "/offline-audio/..%2F..%2Fsettings.json", nil)) || rec.Code != http.StatusNotFound {
		t.Fatalf("traversal not rejected: code=%d", rec.Code)
	}

	// Index survives a restart.
	m2 := New(dir, nil, nil)
	if list := m2.List(); len(list) != 1 || m2.LocalURL(item.ID) != url {
		t.Fatalf("reloaded list = %+v", list)
	}

	if _, err := m.Remove(item.ID); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file still exists after remove: %v", err)
	}
	if len(m.List()) != 0 || m.LocalURL(item.ID) != "" {
		t.Fatal("entry still listed after remove")
	}
}

func TestDownloadFailureAndCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	dir := filepath.Join(t.TempDir(), "offline")
	events := make(chan Status, 16)
	m := New(dir, func(id string, quality int) (string, error) { return srv.URL, nil }, func(st Status) { events <- st })
	if err := m.Start(ytm.Item{ID: "aaaaaaaaaaa"}, 0); err != nil {
		t.Fatalf("Start: %v", err)
	}
	waitState(t, events, "error")
	if len(m.List()) != 0 || m.LocalURL("aaaaaaaaaaa") != "" {
		t.Fatal("failed download should not be listed")
	}

	slow := make(chan struct{})
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "1000000")
			return
		}
		w.Header().Set("Content-Length", "1000000")
		_, _ = w.Write([]byte("chunk"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		select {
		case <-slow:
		case <-r.Context().Done():
		}
	}))
	defer srv2.Close()
	defer close(slow)
	events2 := make(chan Status, 16)
	m2 := New(filepath.Join(t.TempDir(), "offline"), func(id string, quality int) (string, error) { return srv2.URL, nil }, func(st Status) { events2 <- st })
	if err := m2.Start(ytm.Item{ID: "bbbbbbbbbbb"}, 0); err != nil {
		t.Fatalf("Start: %v", err)
	}
	waitState(t, events2, "downloading")
	if _, err := m2.Cancel("bbbbbbbbbbb"); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	waitState(t, events2, "idle")
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		entries, _ := os.ReadDir(m2.Dir())
		if len(entries) == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("partial file left behind after cancel")
}

func TestParallelRangeDownload(t *testing.T) {
	payload := make([]byte, 400*1024)
	for i := range payload {
		payload[i] = byte((i * 7) % 251)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
			w.Header().Set("Accept-Ranges", "bytes")
			w.WriteHeader(http.StatusOK)
			return
		}
		http.ServeContent(w, r, "audio.m4a", time.Unix(0, 0), strings.NewReader(string(payload)))
	}))
	defer srv.Close()

	dir := filepath.Join(t.TempDir(), "offline")
	events := make(chan Status, 256)
	m := New(dir, func(id string, quality int) (string, error) {
		return srv.URL + "/videoplayback?itag=140&mime=audio%2Fmp4", nil
	}, func(st Status) { events <- st })

	if err := m.Start(ytm.Item{Kind: "song", ID: "ccccccccccc", Title: "Parallel"}, 128); err != nil {
		t.Fatalf("Start: %v", err)
	}
	done := waitState(t, events, "done")
	if done.Entry == nil || done.Entry.Size != int64(len(payload)) {
		t.Fatalf("unexpected done: %+v", done)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "ccccccccccc.m4a"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(raw) != string(payload) {
		t.Fatal("parallel download content mismatch")
	}
}

func TestExtFromURL(t *testing.T) {
	cases := map[string]string{
		"https://x/videoplayback?itag=140&mime=audio%2Fmp4":  "m4a",
		"https://x/videoplayback?itag=251&mime=audio%2Fwebm": "webm",
		"https://x/videoplayback?itag=249":                   "webm",
		"https://x/videoplayback?id=1":                       "m4a",
	}
	for raw, want := range cases {
		if got := extFromURL(raw); got != want {
			t.Errorf("extFromURL(%q) = %q, want %q", raw, got, want)
		}
	}
	if got := strings.TrimSpace(contentTypeFor("webm")); got != "audio/webm" {
		t.Errorf("contentTypeFor(webm) = %q", got)
	}
}
