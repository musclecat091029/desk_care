package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// AppVersion is the version embedded in this binary. GitHub releases are
// informational only: DeskCare never installs or runs a remote executable.
const AppVersion = "1.12"
const releaseAPI = "https://api.github.com/repos/musclecat091029/desk_care/releases?per_page=15"
const releasePagePrefix = "https://github.com/musclecat091029/desk_care/releases/tag/"

var semverPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)(?:\.(\d+))?$`)

type updateStatus struct {
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	UpdateAvailable bool   `json:"updateAvailable"`
	SkippedVersion  string `json:"skippedVersion,omitempty"`
	ReleaseURL      string `json:"releaseUrl,omitempty"`
	PublishedAt     string `json:"publishedAt,omitempty"`
	Notes           string `json:"notes,omitempty"`
	Status          string `json:"status"`
}

type releaseInfo struct {
	TagName     string `json:"tag_name"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Body        string `json:"body"`
	Assets      []struct {
		Name string `json:"name"`
	} `json:"assets"`
}

func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	m := semverPattern.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return out, false
	}
	for i := 1; i <= 3; i++ {
		if m[i] == "" {
			continue
		}
		n, err := strconv.Atoi(m[i])
		if err != nil || n > 1000000 {
			return out, false
		}
		out[i-1] = n
	}
	return out, true
}

func newerVersion(a, b string) bool {
	va, oka := parseVersion(a)
	vb, okb := parseVersion(b)
	if !oka || !okb {
		return false
	}
	for i := 0; i < len(va); i++ {
		if va[i] != vb[i] {
			return va[i] > vb[i]
		}
	}
	return false
}

func inspectReleases(ctx context.Context, client *http.Client, endpoint string) (updateStatus, error) {
	result := updateStatus{CurrentVersion: AppVersion, LatestVersion: AppVersion, Status: "ok"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return result, err
	}
	req.Header.Set("User-Agent", "DeskCare-UpdateChecker/1.12")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return result, fmt.Errorf("GitHub API HTTP %d", resp.StatusCode)
	}
	var releases []releaseInfo
	dec := json.NewDecoder(io.LimitReader(resp.Body, 512*1024))
	if err := dec.Decode(&releases); err != nil {
		return result, err
	}
	if len(releases) > 30 {
		return result, errors.New("too many releases")
	}
	current, _ := parseVersion(AppVersion)
	for _, rel := range releases {
		if rel.Draft || !newerVersion(rel.TagName, result.LatestVersion) {
			continue
		}
		// Notify only for a release whose Windows EXE is really attached.
		v, valid := parseVersion(rel.TagName)
		if !valid {
			continue
		}
		// Only announce updates in the 1.x release series. Historical v2.0
		// and accidental v0.10 must not override the current 1.12 line.
		if current[0] == 1 && v[0] != 1 {
			continue
		}
		short := fmt.Sprintf("%d.%d", v[0], v[1])
		if v[2] != 0 {
			short = fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2])
		}
		if rel.HTMLURL != releasePagePrefix+rel.TagName {
			continue
		}
		expected := "deskcare_window_" + short + ".exe"
		found := false
		for _, asset := range rel.Assets {
			if asset.Name == expected {
				found = true
				break
			}
		}
		if !found {
			continue
		}
		result.LatestVersion = short
		result.ReleaseURL = rel.HTMLURL
		result.PublishedAt = rel.PublishedAt
		notes := strings.TrimSpace(rel.Body)
		if len([]rune(notes)) > 300 {
			notes = string([]rune(notes)[:300]) + "…"
		}
		result.Notes = notes
	}
	result.UpdateAvailable = newerVersion(result.LatestVersion, AppVersion)
	return result, nil
}

var updateCache = struct {
	sync.Mutex
	checkedAt time.Time
	result    updateStatus
}{}

func (m *Manager) checkForUpdates(w http.ResponseWriter, r *http.Request) {
	updateCache.Lock()
	defer updateCache.Unlock()
	if !updateCache.checkedAt.IsZero() && time.Since(updateCache.checkedAt) < 6*time.Hour {
		cached := updateCache.result
		cached.SkippedVersion = m.readSkippedUpdate()
		jsonResponse(w, 200, cached)
		return
	}
	client := &http.Client{Timeout: 7 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	status, err := inspectReleases(r.Context(), client, releaseAPI)
	if err != nil {
		// An offline PC remains fully functional; UI can retry later.
		jsonResponse(w, 200, updateStatus{CurrentVersion: AppVersion, LatestVersion: AppVersion, Status: "offline"})
		return
	}
	updateCache.result = status
	updateCache.checkedAt = time.Now()
	status.SkippedVersion = m.readSkippedUpdate()
	jsonResponse(w, 200, status)
}
