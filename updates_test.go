package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestVersionComparison(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"1.12", "1.11", true}, {"v1.13", "1.12", true},
		{"1.12", "1.12", false}, {"1.11", "1.12", false},
		{"1.12.1", "1.12", true}, {"1.100", "1.99", true},
		{"v1.11-test", "1.10", false}, {"malicious", "1.11", false},
	}
	for _, tc := range cases {
		if got := newerVersion(tc.a, tc.b); got != tc.want {
			t.Errorf("%s vs %s: got %v want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestUpdateCheckerOnlyAnnouncesRealGithubExeAndIgnoresLegacy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[
            {"tag_name":"v2.1","html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v2.1","assets":[{"name":"deskcare_window_2.1.exe"}]},
            {"tag_name":"v0.15","html_url":"https://evil.test/releases/tag/v0.15","assets":[{"name":"deskcare_window_0.15.exe"}]},
            {"tag_name":"v0.14","draft":true,"html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v0.14","assets":[{"name":"deskcare_window_0.14.exe"}]},
            {"tag_name":"v0.13","html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v0.13","assets":[]},
            {"tag_name":"v1.13","html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v1.13","body":"New!","assets":[{"name":"deskcare_window_1.13.exe"}]}
        ]`))
	}))
	defer srv.Close()
	out, err := inspectReleases(context.Background(), &http.Client{Timeout: time.Second}, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !out.UpdateAvailable || out.LatestVersion != "1.13" || out.ReleaseURL != "https://github.com/musclecat091029/desk_care/releases/tag/v1.13" {
		t.Fatalf("wrong update status: %+v", out)
	}
}

func TestUpdateCheckerIgnoresLegacyAndMissingAssets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[
          {"tag_name":"v2.0","html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v2.0","assets":[{"name":"deskcare_window_2.0.exe"}]},
          {"tag_name":"v0.12","html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v0.12","assets":[{"name":"source.zip"}]}
        ]`))
	}))
	defer srv.Close()
	out, err := inspectReleases(context.Background(), &http.Client{Timeout: time.Second}, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if out.UpdateAvailable || out.LatestVersion != "1.12" {
		t.Fatalf("should not offer legacy releases or unpublished EXE: %+v", out)
	}
}
