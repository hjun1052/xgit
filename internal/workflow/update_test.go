package workflow

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestRunUpdateAppliesDownloadedBinary(t *testing.T) {
	restore := mockUpdateEnvironment(t)
	defer restore()

	assetName := expectedReleaseAssetName("v0.1.4")
	archive := buildArchiveAsset(t, []byte("new-binary"))

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/test/xgit/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.1.4","assets":[{"name":"` + assetName + `","browser_download_url":"` + testServerURL(r) + `/downloads/xgit-archive"}]}`))
	})
	mux.HandleFunc("/downloads/xgit-archive", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	updateAPIBaseURL = srv.URL
	updateHTTPClient = srv.Client()
	versionpkg.Version = "0.1.3"

	var (
		gotPath string
		gotData []byte
	)
	applyDownloadedBinary = func(path string, binaryBytes []byte) error {
		gotPath = path
		gotData = append([]byte(nil), binaryBytes...)
		return nil
	}

	out := captureStdout(t, func() {
		if err := RunUpdate(context.Background(), UpdateOptions{
			Repo:        "test/xgit",
			Version:     "latest",
			AutoApply:   true,
			CurrentPath: "/tmp/xgit-test",
		}); err != nil {
			t.Fatalf("RunUpdate(apply): %v", err)
		}
	})
	if gotPath != "/tmp/xgit-test" {
		t.Fatalf("unexpected install path: %q", gotPath)
	}
	if string(gotData) != "new-binary" {
		t.Fatalf("unexpected installed binary payload: %q", string(gotData))
	}
	if !strings.Contains(out, "Updated xgit from 0.1.3 to v0.1.4") {
		t.Fatalf("expected success output, got %q", out)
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

func TestRunUpdateSkippedWhenApprovalDeclined(t *testing.T) {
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
	interactiveInputCheck = func() (bool, error) { return false, nil }

	called := false
	applyDownloadedBinary = func(path string, binaryBytes []byte) error {
		called = true
		return nil
	}

	out := captureStdout(t, func() {
		if err := RunUpdate(context.Background(), UpdateOptions{
			Repo: "test/xgit",
		}); err != nil {
			t.Fatalf("RunUpdate(skip): %v", err)
		}
	})
	if called {
		t.Fatalf("did not expect updater to install when approval was declined")
	}
	if !strings.Contains(out, "Update skipped.") {
		t.Fatalf("expected skipped output, got %q", out)
	}
}

func TestRunUpdateUsesExecutablePathWhenCurrentPathEmpty(t *testing.T) {
	restore := mockUpdateEnvironment(t)
	defer restore()

	assetName := expectedReleaseAssetName("v0.1.4")
	archive := buildArchiveAsset(t, []byte("binary-from-server"))

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/test/xgit/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.1.4","assets":[{"name":"` + assetName + `","browser_download_url":"` + testServerURL(r) + `/downloads/xgit-archive"}]}`))
	})
	mux.HandleFunc("/downloads/xgit-archive", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	updateAPIBaseURL = srv.URL
	updateHTTPClient = srv.Client()
	versionpkg.Version = "0.1.3"
	currentExecutablePath = func() (string, error) { return "/tmp/from-executable", nil }

	gotPath := ""
	applyDownloadedBinary = func(path string, binaryBytes []byte) error {
		gotPath = path
		return nil
	}

	if err := RunUpdate(context.Background(), UpdateOptions{
		Repo:      "test/xgit",
		AutoApply: true,
	}); err != nil {
		t.Fatalf("RunUpdate(exec path): %v", err)
	}
	if gotPath != "/tmp/from-executable" {
		t.Fatalf("expected executable path to be used, got %q", gotPath)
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

func TestDownloadReleaseBinaryZipPathAndErrors(t *testing.T) {
	t.Run("zip path", func(t *testing.T) {
		restore := mockUpdateEnvironment(t)
		defer restore()

		updateRuntimeGOOS = "windows"
		updateRuntimeGOARCH = "amd64"
		archive := buildZipAsset(t, []byte("zip-binary"))

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(archive)
		}))
		defer srv.Close()

		updateHTTPClient = srv.Client()
		got, err := downloadReleaseBinary(context.Background(), srv.URL)
		if err != nil {
			t.Fatalf("downloadReleaseBinary(zip): %v", err)
		}
		if string(got) != "zip-binary" {
			t.Fatalf("unexpected zip binary: %q", string(got))
		}
	})

	t.Run("http status", func(t *testing.T) {
		restore := mockUpdateEnvironment(t)
		defer restore()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "download failed", http.StatusNotFound)
		}))
		defer srv.Close()

		updateHTTPClient = srv.Client()
		_, err := downloadReleaseBinary(context.Background(), srv.URL)
		if err == nil || !strings.Contains(err.Error(), "update download failed") {
			t.Fatalf("expected download status error, got %v", err)
		}
	})
}

func TestExtractBinaryHelpersAndReplaceCurrentExecutable(t *testing.T) {
	t.Run("zip success and missing binary", func(t *testing.T) {
		got, err := extractBinaryFromZip(buildZipAsset(t, []byte("zip-ok")))
		if err != nil {
			t.Fatalf("extractBinaryFromZip success: %v", err)
		}
		if string(got) != "zip-ok" {
			t.Fatalf("unexpected zip payload: %q", string(got))
		}

		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.Create("README.txt")
		if err != nil {
			t.Fatalf("zip create readme: %v", err)
		}
		if _, err := w.Write([]byte("no binary")); err != nil {
			t.Fatalf("zip write readme: %v", err)
		}
		if err := zw.Close(); err != nil {
			t.Fatalf("zip close readme: %v", err)
		}
		_, err = extractBinaryFromZip(buf.Bytes())
		if err == nil || !strings.Contains(err.Error(), "did not contain xgit.exe") {
			t.Fatalf("expected missing binary zip error, got %v", err)
		}
	})

	t.Run("tar missing binary", func(t *testing.T) {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		if err := tw.WriteHeader(&tar.Header{Name: "README.txt", Mode: 0o644, Size: int64(len("x"))}); err != nil {
			t.Fatalf("tar header readme: %v", err)
		}
		if _, err := tw.Write([]byte("x")); err != nil {
			t.Fatalf("tar write readme: %v", err)
		}
		if err := tw.Close(); err != nil {
			t.Fatalf("tar close readme: %v", err)
		}
		if err := gz.Close(); err != nil {
			t.Fatalf("gzip close readme: %v", err)
		}

		_, err := extractBinaryFromTarGz(buf.Bytes())
		if err == nil || !strings.Contains(err.Error(), "did not contain xgit binary") {
			t.Fatalf("expected missing binary tar error, got %v", err)
		}
	})

	t.Run("replace executable", func(t *testing.T) {
		restore := mockUpdateEnvironment(t)
		defer restore()

		updateRuntimeGOOS = "linux"
		updateRuntimeGOARCH = "amd64"
		target := filepath.Join(t.TempDir(), "xgit")
		if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
			t.Fatalf("write old binary: %v", err)
		}
		if err := replaceCurrentExecutable(target, []byte("new-binary")); err != nil {
			t.Fatalf("replaceCurrentExecutable: %v", err)
		}
		got, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("read replaced binary: %v", err)
		}
		if string(got) != "new-binary" {
			t.Fatalf("unexpected replaced binary: %q", string(got))
		}
	})

	t.Run("replace executable windows unsupported", func(t *testing.T) {
		restore := mockUpdateEnvironment(t)
		defer restore()

		updateRuntimeGOOS = "windows"
		err := replaceCurrentExecutable(filepath.Join(t.TempDir(), "xgit.exe"), []byte("x"))
		if err == nil || !strings.Contains(err.Error(), "not supported on windows") {
			t.Fatalf("expected windows unsupported error, got %v", err)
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
	oldApply := applyDownloadedBinary
	oldExec := currentExecutablePath
	oldInteractive := interactiveInputCheck
	oldVersion := versionpkg.Version
	return func() {
		updateHTTPClient = oldClient
		updateAPIBaseURL = oldBase
		updateRuntimeGOOS = oldGOOS
		updateRuntimeGOARCH = oldGOARCH
		applyDownloadedBinary = oldApply
		currentExecutablePath = oldExec
		interactiveInputCheck = oldInteractive
		versionpkg.Version = oldVersion
	}
}

func buildArchiveAsset(t *testing.T, binary []byte) []byte {
	if updateRuntimeGOOS == "windows" {
		return buildZipAsset(t, binary)
	}
	return buildTarGzAsset(t, binary)
}

func buildTarGzAsset(t *testing.T, binary []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{
		Name: "xgit",
		Mode: 0o755,
		Size: int64(len(binary)),
	}); err != nil {
		t.Fatalf("tar header: %v", err)
	}
	if _, err := tw.Write(binary); err != nil {
		t.Fatalf("tar write: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar close: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

func buildZipAsset(t *testing.T, binary []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("xgit.exe")
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	if _, err := w.Write(binary); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func testServerURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
