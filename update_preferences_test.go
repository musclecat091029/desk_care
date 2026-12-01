package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSkippedUpdatePersistsAcrossNewManager(t *testing.T) {
	path := filepath.Join(t.TempDir(), "DeskCare", "update_preferences.json")
	m := &Manager{updatePrefsPath: path}
	if got := m.readSkippedUpdate(); got != "" {
		t.Fatalf("initial skip: %s", got)
	}
	if err := m.saveSkippedUpdate("1.13"); err != nil {
		t.Fatal(err)
	}
	restarted := &Manager{updatePrefsPath: path}
	if got := restarted.readSkippedUpdate(); got != "1.13" {
		t.Fatalf("skip was not persisted: %q", got)
	}
	if err := restarted.saveSkippedUpdate(""); err != nil {
		t.Fatal(err)
	}
	if got := m.readSkippedUpdate(); got != "" {
		t.Fatalf("skip was not cleared: %q", got)
	}
	for _, bad := range []string{"1.12", "2.0", "../../evil", "1.13\nhttps://evil.test"} {
		if err := m.saveSkippedUpdate(bad); err == nil {
			t.Errorf("accepted invalid version %q", bad)
		}
	}
}

func TestSkipUpdateRequiresVerifiedRelease(t *testing.T) {
	m := &Manager{updatePrefsPath: filepath.Join(t.TempDir(), "skip.json")}
	updateCache.Lock()
	old := updateCache.result
	oldTime := updateCache.checkedAt
	updateCache.result = updateStatus{CurrentVersion: AppVersion, LatestVersion: "1.13", UpdateAvailable: true, Status: "ok"}
	updateCache.checkedAt = time.Now()
	updateCache.Unlock()
	defer func() {
		updateCache.Lock()
		updateCache.result = old
		updateCache.checkedAt = oldTime
		updateCache.Unlock()
	}()
	request := func(body string) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/updates/skip", strings.NewReader(body))
		w := httptest.NewRecorder()
		m.setSkippedUpdate(w, req)
		var result map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return w.Code, result
	}
	if c, _ := request(`{"version":"1.14","skip":true}`); c != 409 {
		t.Errorf("unverified version returned %d", c)
	}
	if c, r := request(`{"version":"1.13","skip":true}`); c != 200 || r["skippedVersion"] != "1.13" {
		t.Fatalf("valid skip: %d %v", c, r)
	}
	if got := m.readSkippedUpdate(); got != "1.13" {
		t.Errorf("skip not saved: %q", got)
	}
	if c, _ := request(`{"version":"1.13","skip":false}`); c != 200 {
		t.Fatalf("unskip: %d", c)
	}
}
