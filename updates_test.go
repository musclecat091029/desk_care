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
		{"v2.1", "2.0", true}, {"2.0.1", "2.0", true}, {"v1.9", "2.0", false},
		{"2.0", "2.0", false}, {"2.10", "2.9", true}, {"malicious", "2.0", false},
		{"v2.0-test", "2.0", false}, {"3.0", "3.0.1", false},
	}
	for _, tc := range cases {
		if got := newerVersion(tc.a, tc.b); got != tc.want {
			t.Errorf("%s vs %s: got %v want %v", tc.a, tc.b, got, tc.want)
		}
	}
}
func TestUpdateCheckerOnlyAnnouncesRealGithubExe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[
          {"tag_name":"v3.4","draft":false,"html_url":"https://evil.test/releases/tag/v3.4","assets":[{"name":"deskcare_window_3.4.exe"}]},
          {"tag_name":"v3.2","draft":true,"html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v3.2","assets":[{"name":"deskcare_window_3.2.exe"}]},
          {"tag_name":"v2.2","draft":false,"html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v2.2","assets":[]},
          {"tag_name":"v2.1","draft":false,"html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v2.1","body":"New!","assets":[{"name":"deskcare_window_2.1.exe"}]}
        ]`))
	}))
	defer srv.Close()
	client := &http.Client{Timeout: time.Second}
	out, err := inspectReleases(context.Background(), client, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !out.UpdateAvailable || out.LatestVersion != "2.1" || out.ReleaseURL != "https://github.com/musclecat091029/desk_care/releases/tag/v2.1" {
		t.Fatalf("wrong update status: %+v", out)
	}
}
func TestUpdateCheckerIgnoresUnpublishedFiles(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"tag_name":"v2.3","html_url":"https://github.com/musclecat091029/desk_care/releases/tag/v2.3","assets":[{"name":"source.zip"}]}]`))
	}))
	defer srv.Close()
	out, err := inspectReleases(context.Background(), &http.Client{Timeout: time.Second}, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if out.UpdateAvailable {
		t.Fatalf("unpublished exe should not trigger: %+v", out)
	}
}
