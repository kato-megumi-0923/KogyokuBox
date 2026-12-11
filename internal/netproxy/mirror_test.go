package netproxy

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsGitHubDownloadURL(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://github.com/kato-megumi-0923/KogyokuBox/releases/latest/download/latest.json", true},
		{"https://objects.githubusercontent.com/github-production-release-asset/123", true},
		{"https://release-assets.githubusercontent.com/github-production-release-asset/123", true},
		{"https://api.github.com/repos/kato-megumi-0923/KogyokuBox/releases/latest", false},
		{"https://127.0.0.1:8080/release.json", false},
		{"http://github.com/a/b", false},
		{"https://promilia.wiki/api/home/v1/market", false},
	}
	for _, tc := range cases {
		if got := IsGitHubDownloadURL(tc.url); got != tc.want {
			t.Errorf("IsGitHubDownloadURL(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestNormalizeMirrorPrefix(t *testing.T) {
	got, err := NormalizeMirrorPrefix("https://gh-proxy.org")
	if err != nil || got != "https://gh-proxy.org/" {
		t.Fatalf("NormalizeMirrorPrefix valid: got=%q err=%v", got, err)
	}
	if got, err := NormalizeMirrorPrefix("   "); err != nil || got != "" {
		t.Fatalf("NormalizeMirrorPrefix empty: got=%q err=%v", got, err)
	}
	if _, err := NormalizeMirrorPrefix("http://gh-proxy.org/"); err == nil {
		t.Fatal("expected http:// mirror prefix to be rejected")
	}
}

func TestCandidateURLs(t *testing.T) {
	raw := "https://github.com/kato-megumi-0923/KogyokuBox/releases/latest/download/latest.json"

	noProxy := CandidateURLs(raw, MirrorConfig{Mode: MirrorModeAuto}, false)
	if len(noProxy) != len(DefaultGitHubMirrors)+1 {
		t.Fatalf("auto without proxy count = %d, want %d", len(noProxy), len(DefaultGitHubMirrors)+1)
	}
	if !strings.HasPrefix(noProxy[0], DefaultGitHubMirrors[0]) || noProxy[len(noProxy)-1] != raw {
		t.Fatalf("auto without proxy order unexpected: %v", noProxy)
	}

	withProxy := CandidateURLs(raw, MirrorConfig{Mode: MirrorModeAuto}, true)
	if withProxy[0] != raw || !strings.HasPrefix(withProxy[1], DefaultGitHubMirrors[0]) {
		t.Fatalf("auto with proxy order unexpected: %v", withProxy)
	}

	direct := CandidateURLs(raw, MirrorConfig{Mode: MirrorModeDirect}, false)
	if len(direct) != 1 || direct[0] != raw {
		t.Fatalf("direct mode unexpected: %v", direct)
	}

	custom := CandidateURLs(raw, MirrorConfig{Mode: MirrorModeCustom, Custom: "https://custom.example"}, false)
	if len(custom) != 2 || custom[0] != "https://custom.example/"+raw || custom[1] != raw {
		t.Fatalf("custom mode unexpected: %v", custom)
	}

	local := "https://127.0.0.1:9999/release.json"
	if got := CandidateURLs(local, MirrorConfig{Mode: MirrorModeAuto}, false); len(got) != 1 || got[0] != local {
		t.Fatalf("non-github url should not be mirrored: %v", got)
	}
}

func TestFetchWithMirrorFallback(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/m1/") {
			http.Error(w, "bad gateway", http.StatusBadGateway)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/m2/") {
			_, _ = w.Write([]byte("not-json"))
			return
		}
		_, _ = w.Write([]byte("ok-payload"))
	}))
	defer srv.Close()

	prevMirrors := DefaultGitHubMirrors
	prevCfg := GitHubMirror()
	t.Cleanup(func() {
		DefaultGitHubMirrors = prevMirrors
		SetGitHubMirror(prevCfg.Mode, prevCfg.Custom)
	})

	DefaultGitHubMirrors = []string{
		srv.URL + "/m1/",
		srv.URL + "/m2/",
		srv.URL + "/m3/",
	}
	SetGitHubMirror(MirrorModeAuto, "")

	var got string
	err := FetchWithMirror(
		srv.Client(),
		"https://github.com/kato-megumi-0923/KogyokuBox/releases/latest/download/latest.json",
		nil,
		func(resp *http.Response, _ string) error {
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("http %d", resp.StatusCode)
			}
			b, err := io.ReadAll(resp.Body)
			if err != nil {
				return err
			}
			if string(b) != "ok-payload" {
				return fmt.Errorf("invalid body: %s", string(b))
			}
			got = string(b)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("FetchWithMirror failed: %v", err)
	}
	if got != "ok-payload" {
		t.Fatalf("got = %q, want ok-payload", got)
	}
}
