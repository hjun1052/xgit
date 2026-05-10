package workflow

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	versionpkg "github.com/hjun1052/xgit/internal/version"
)

func TestRunUpdateCheckOnly(t *testing.T) {
	restore := mockUpdateEnvironment(t)
	defer restore()

	assetName := expectedReleaseAssetName("v0.1.4")

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/test/xgit/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.1.4","assets":[{"name":"` + assetName + `","browser_download_url":"http://example.invalid/xgit-archive"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	updateAPIBaseURL = srv.URL
	versionpkg.Version = "0.1.3"

	out := captureStdout(t, func() {
		if err := RunUpdate(context.Background(), UpdateOptions{
			Repo:      "test/xgit",
			Version:   "latest",
			CheckOnly: true,
		}); err != nil {
			t.Fatalf("RunUpdate(check): %v", err)
		}
	})
	if !strings.Contains(out, "Update available: 0.1.3 -> v0.1.4") {
		t.Fatalf("expected update check output, got %q", out)
	}
}

func TestRunUpdateSelfUpdateDisabled(t *testing.T) {
	restore := mockUpdateEnvironment(t)
	defer restore()

	assetName := expectedReleaseAssetName("v0.1.4")

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/test/xgit/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.1.4","assets":[{"name":"` + assetName + `","browser_download_url":"` + testServerURL(r) + `/downloads/xgit-archive"}]}`))
	})
	mux.HandleFunc("/downloads/xgit-archive", func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("self-update should not download unverified release assets")
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	updateAPIBaseURL = srv.URL
	updateHTTPClient = srv.Client()
	versionpkg.Version = "0.1.3"

	err := RunUpdate(context.Background(), UpdateOptions{
		Repo:        "test/xgit",
		Version:     "latest",
		AutoApply:   true,
		CurrentPath: "/tmp/xgit-test",
	})
	if err == nil || !strings.Contains(err.Error(), "automatic self-update is disabled") {
		t.Fatalf("expected disabled self-update error, got %v", err)
	}
}

func TestRunUpdateAlreadyCurrent(t *testing.T) {
	restore := mockUpdateEnvironment(t)
	defer restore()

	assetName := expectedReleaseAssetName("v0.1.3")

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/test/xgit/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.1.3","assets":[{"name":"` + assetName + `","browser_download_url":"http://example.invalid/xgit-archive"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	updateAPIBaseURL = srv.URL
	versionpkg.Version = "0.1.3"

	out := captureStdout(t, func() {
		if err := RunUpdate(context.Background(), UpdateOptions{
			Repo:      "test/xgit",
			Version:   "latest",
			CheckOnly: true,
		}); err != nil {
			t.Fatalf("RunUpdate(current): %v", err)
		}
	})
	if !strings.Contains(out, "already up to date") {
		t.Fatalf("expected up-to-date message, got %q", out)
	}
}

func TestRunUpdateMissingAssetReturnsError(t *testing.T) {
	restore := mockUpdateEnvironment(t)
	defer restore()

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/test/xgit/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.1.4","assets":[{"name":"wrong.tar.gz","browser_download_url":"http://example.invalid/wrong"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	updateAPIBaseURL = srv.URL
	versionpkg.Version = "0.1.3"

	err := RunUpdate(context.Background(), UpdateOptions{
		Repo:      "test/xgit",
		CheckOnly: true,
	})
	if err == nil || !strings.Contains(err.Error(), "does not contain asset") {
		t.Fatalf("expected missing asset error, got %v", err)
	}
}

func TestFetchReleaseErrors(t *testing.T) {
	t.Run("http status", func(t *testing.T) {
		restore := mockUpdateEnvironment(t)
		defer restore()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusBadGateway)
		}))
		defer srv.Close()

		updateAPIBaseURL = srv.URL
		_, err := fetchRelease(context.Background(), "test/xgit", "latest")
		if err == nil || !strings.Contains(err.Error(), "update check failed") {
			t.Fatalf("expected update check failure, got %v", err)
		}
	})

	t.Run("missing tag", func(t *testing.T) {
		restore := mockUpdateEnvironment(t)
		defer restore()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"assets":[]}`))
		}))
		defer srv.Close()

		updateAPIBaseURL = srv.URL
		_, err := fetchRelease(context.Background(), "test/xgit", "latest")
		if err == nil || !strings.Contains(err.Error(), "tag_name") {
			t.Fatalf("expected missing tag error, got %v", err)
		}
	})
}

func TestVersionHelpers(t *testing.T) {
	if got := normalizeVersion("1.2.3"); got != "v1.2.3" {
		t.Fatalf("normalizeVersion: got %q", got)
	}
	if got := normalizeVersion("dev"); got != "dev" {
		t.Fatalf("normalizeVersion dev: got %q", got)
	}
	if cmp, ok := compareSemanticVersions("v1.2.3", "v1.2.4"); !ok || cmp >= 0 {
		t.Fatalf("expected v1.2.3 < v1.2.4, got cmp=%d ok=%v", cmp, ok)
	}
	if cmp, ok := compareSemanticVersions("bad", "v1.2.4"); ok || cmp != 0 {
		t.Fatalf("expected invalid semver parse failure, got cmp=%d ok=%v", cmp, ok)
	}
	if !isUpdateAvailable("dev", "v9.9.9") {
		t.Fatalf("expected dev build to consider tagged release an update")
	}
	if isUpdateAvailable("v1.2.4", "v1.2.3") {
		t.Fatalf("did not expect downgrade to be treated as update")
	}
}

func mockUpdateEnvironment(t *testing.T) func() {
	t.Helper()
	oldClient := updateHTTPClient
	oldBase := updateAPIBaseURL
	oldGOOS := updateRuntimeGOOS
	oldGOARCH := updateRuntimeGOARCH
	oldInteractive := interactiveInputCheck
	oldVersion := versionpkg.Version
	return func() {
		updateHTTPClient = oldClient
		updateAPIBaseURL = oldBase
		updateRuntimeGOOS = oldGOOS
		updateRuntimeGOARCH = oldGOARCH
		interactiveInputCheck = oldInteractive
		versionpkg.Version = oldVersion
	}
}

func testServerURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
