// Package updater checks the project's public GitHub Releases feed and
// downloads the Windows installer for newer versions.
package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	Owner         = "LooplyDev"
	Repo          = "looply-desktop"
	ReleasesPage  = "https://github.com/" + Owner + "/" + Repo + "/releases"
	latestAPIURL  = "https://api.github.com/repos/" + Owner + "/" + Repo + "/releases/latest"
	preferredName = "Looply-amd64-installer.exe"
)

// Release describes the newest published GitHub release and its installer.
type Release struct {
	Tag       string
	Version   string
	Name      string
	Notes     string
	HTMLURL   string
	AssetName string
	AssetURL  string
	AssetSize int64
}

// Client talks to the GitHub Releases API.
type Client struct {
	http *http.Client
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 30 * time.Second}}
}

type apiRelease struct {
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	Body    string `json:"body"`
	HTMLURL string `json:"html_url"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
	} `json:"assets"`
}

// Latest fetches the latest non-draft, non-prerelease release.
func (c *Client) Latest(ctx context.Context) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestAPIURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Looply-Desktop-Updater")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New("yayınlanmış sürüm bulunamadı")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github yanıtı: %s", resp.Status)
	}
	var ar apiRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&ar); err != nil {
		return nil, err
	}
	rel := &Release{
		Tag:     strings.TrimSpace(ar.TagName),
		Version: NormalizeVersion(ar.TagName),
		Name:    strings.TrimSpace(ar.Name),
		Notes:   ar.Body,
		HTMLURL: ar.HTMLURL,
	}
	if rel.HTMLURL == "" {
		rel.HTMLURL = ReleasesPage
	}
	// Prefer the canonical installer name, otherwise the first installer-like
	// executable asset.
	for _, a := range ar.Assets {
		if strings.EqualFold(a.Name, preferredName) {
			rel.AssetName, rel.AssetURL, rel.AssetSize = a.Name, a.BrowserDownloadURL, a.Size
			break
		}
	}
	if rel.AssetURL == "" {
		for _, a := range ar.Assets {
			lower := strings.ToLower(a.Name)
			if strings.HasSuffix(lower, ".exe") && strings.Contains(lower, "installer") {
				rel.AssetName, rel.AssetURL, rel.AssetSize = a.Name, a.BrowserDownloadURL, a.Size
				break
			}
		}
	}
	return rel, nil
}

// Download saves the release installer under destDir and returns its path.
// progress, when set, receives bytes downloaded and the total size.
func (c *Client) Download(ctx context.Context, rel *Release, destDir string, progress func(done, total int64)) (string, error) {
	if rel == nil || rel.AssetURL == "" {
		return "", errors.New("kurulum dosyası bulunamadı")
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	name := rel.AssetName
	if name == "" {
		name = preferredName
	}
	final := filepath.Join(destDir, name)
	part := final + ".part"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rel.AssetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Looply-Desktop-Updater")
	client := &http.Client{Timeout: 0}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("indirme başarısız: %s", resp.Status)
	}
	total := resp.ContentLength
	if total <= 0 {
		total = rel.AssetSize
	}
	f, err := os.Create(part)
	if err != nil {
		return "", err
	}
	var done int64
	buf := make([]byte, 64*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				os.Remove(part)
				return "", werr
			}
			done += int64(n)
			if progress != nil {
				progress(done, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			os.Remove(part)
			return "", rerr
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(part)
		return "", err
	}
	if rel.AssetSize > 0 && done != rel.AssetSize {
		os.Remove(part)
		return "", errors.New("indirilen dosya eksik")
	}
	if err := os.Rename(part, final); err != nil {
		os.Remove(part)
		return "", err
	}
	return final, nil
}

// NormalizeVersion strips a leading "v" from a release tag.
func NormalizeVersion(tag string) string {
	return strings.TrimPrefix(strings.TrimSpace(tag), "v")
}

// CompareVersions compares dotted numeric versions. It returns -1 when a < b,
// 0 when equal and 1 when a > b. Pre-release suffixes are ignored.
func CompareVersions(a, b string) int {
	pa, pb := parseVersion(a), parseVersion(b)
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

func parseVersion(v string) []int {
	v = NormalizeVersion(v)
	if i := strings.IndexAny(v, "-+ "); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			n = 0
		}
		out = append(out, n)
	}
	return out
}
