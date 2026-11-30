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
	if !strings.Contains(html, "DeskCare SAFE 2.0") {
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
