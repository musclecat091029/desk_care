package main

import (
	"strings"
	"testing"
)

func TestDeskCare20UIControls(t *testing.T) {
	htmlBytes, err := staticFiles.ReadFile("ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlBytes)
	for _, id := range []string{"themeToggle", "checkUpdates", "updateBanner", "openRelease", "protectionBackdrop", "protectionAcknowledge", "protectionConfirm"} {
		if !strings.Contains(html, `id="`+id+`"`) {
			t.Errorf("UI control missing: %s", id)
		}
	}
	if !strings.Contains(html, "DeskCare SAFE 1.11") {
		t.Error("version label outdated")
	}
	cssBytes, err := staticFiles.ReadFile("ui/style.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`html[data-theme="dark"]`, `html[data-theme="light"]`} {
		if !strings.Contains(string(cssBytes), s) {
			t.Errorf("missing theme: %s", s)
		}
	}
}

func TestNoKeeperProtectionUIOption(t *testing.T) {
	js, err := staticFiles.ReadFile("ui/app.js")
	if err != nil { t.Fatal(err) }
	if strings.Contains(string(js), "보관용 보호") { t.Fatal("obsolete keeper protection label must not be displayed") }
	if !strings.Contains(string(js), "g.files.filter(f=>f.canTrash)") { t.Fatal("duplicate list must only show eligible cleanup candidates") }
}

func TestInstantProtectionUIAndAvatarRemoval(t *testing.T) {
    htmlBytes, err := staticFiles.ReadFile("ui/index.html")
    if err != nil { t.Fatal(err) }
    html := string(htmlBytes)
    if strings.Contains(html, `class="top-avatar"`) { t.Error("D avatar still present") }
    if !strings.Contains(html, "변경 즉시 적용 · 재실행 불필요") { t.Error("instant apply label missing") }
    js, err := staticFiles.ReadFile("ui/app.js")
    if err != nil { t.Fatal(err) }
    if !strings.Contains(string(js), "result.duplicatesRefreshing") { t.Error("automatic duplicate scan feedback missing") }
}
