package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// These preferences are intentionally local to the user's account, not tied to
// the randomly allocated 127.0.0.1 port used by the desktop UI.
var updatePrefsMu sync.Mutex

type updatePreferences struct {
	SkippedVersion string `json:"skippedVersion"`
}

func defaultUpdatePrefsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "DeskCare", "update_preferences.json")
}

func (m *Manager) readSkippedUpdate() string {
	updatePrefsMu.Lock()
	defer updatePrefsMu.Unlock()
	if m.updatePrefsPath == "" {
		return ""
	}
	// A user-editable preference file must never be allowed to consume
	// unbounded memory or supply an arbitrary URL to the UI.
	st, err := os.Stat(m.updatePrefsPath)
	if err != nil || st.Size() > 4096 || st.Size() == 0 {
		return ""
	}
	b, err := os.ReadFile(m.updatePrefsPath)
	if err != nil {
		return ""
	}
	var p updatePreferences
	if json.Unmarshal(b, &p) != nil {
		return ""
	}
	if _, ok := parseVersion(p.SkippedVersion); !ok {
		return ""
	}
	return p.SkippedVersion
}

func (m *Manager) saveSkippedUpdate(version string) error {
	updatePrefsMu.Lock()
	defer updatePrefsMu.Unlock()
	if m.updatePrefsPath == "" {
		return errors.New("사용자 설정 저장 위치를 확인할 수 없습니다")
	}
	if version != "" {
		v, ok := parseVersion(version)
		current, _ := parseVersion(AppVersion)
		if !ok || v[0] != current[0] || !newerVersion(version, AppVersion) {
			return errors.New("저장할 버전이 올바르지 않습니다")
		}
	}
	dir := filepath.Dir(m.updatePrefsPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	b, err := json.Marshal(updatePreferences{SkippedVersion: version})
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".update-prefs-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if err := temp.Chmod(0600); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(b); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), m.updatePrefsPath)
}

func (m *Manager) setSkippedUpdate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Version string `json:"version"`
		Skip    *bool  `json:"skip"`
	}
	if err := readBody(r, &input); err != nil || input.Skip == nil {
		apiError(w, 400, "건너뛸 버전과 선택 여부를 확인하세요")
		return
	}
	input.Version = strings.TrimSpace(input.Version)
	// Save only the release actually confirmed by the GitHub API, not an
	// arbitrary client-provided string.
	updateCache.Lock()
	valid := updateCache.result.UpdateAvailable &&
		input.Version == updateCache.result.LatestVersion &&
		!updateCache.checkedAt.IsZero()
	updateCache.Unlock()
	if !valid {
		apiError(w, 409, "먼저 최신 버전 확인을 실행하세요")
		return
	}
	version := ""
	if *input.Skip {
		version = input.Version
	}
	if err := m.saveSkippedUpdate(version); err != nil {
		apiError(w, 500, "업데이트 건너뛰기 설정을 저장하지 못했습니다: "+err.Error())
		return
	}
	jsonResponse(w, 200, updatePreferences{SkippedVersion: version})
}
