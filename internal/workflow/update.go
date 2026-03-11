package workflow

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	versionpkg "github.com/hjun1052/xgit/internal/version"
)

type UpdateOptions struct {
	Repo        string
	Version     string
	CheckOnly   bool
	AutoApply   bool
	CurrentPath string
}

type githubRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

var (
	updateHTTPClient      = http.DefaultClient
	updateAPIBaseURL      = "https://api.github.com"
	updateRuntimeGOOS     = runtime.GOOS
	updateRuntimeGOARCH   = runtime.GOARCH
	currentExecutablePath = os.Executable
	applyDownloadedBinary = replaceCurrentExecutable
)

func RunUpdate(ctx context.Context, opts UpdateOptions) error {
	repo := strings.TrimSpace(opts.Repo)
	if repo == "" {
		repo = "hjun1052/xgit"
	}
	releaseVersion := strings.TrimSpace(opts.Version)
	if releaseVersion == "" {
		releaseVersion = "latest"
	}

	release, err := fetchRelease(ctx, repo, releaseVersion)
	if err != nil {
		return err
	}

	currentVersion := normalizeVersion(versionpkg.Version)
	targetVersion := normalizeVersion(release.TagName)
	assetName := expectedReleaseAssetName(targetVersion)
	assetURL, err := findReleaseAssetURL(release, assetName)
	if err != nil {
		return err
	}

	updateAvailable := isUpdateAvailable(currentVersion, targetVersion)
	if !updateAvailable {
		fmt.Printf("xgit is already up to date (%s)\n", release.TagName)
		return nil
	}

	fmt.Printf("Update available: %s -> %s\n", versionpkg.Version, release.TagName)
	fmt.Printf("Asset: %s\n", assetName)

	if opts.CheckOnly {
		return nil
	}

	if !opts.AutoApply {
		ok, err := requestApplyApproval("Install update now? [y/N]: ")
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println("Update skipped.")
			return nil
		}
	}

	binaryPath := opts.CurrentPath
	if strings.TrimSpace(binaryPath) == "" {
		binaryPath, err = currentExecutablePath()
		if err != nil {
			return fmt.Errorf("resolve current executable: %w", err)
		}
	}

	binaryBytes, err := downloadReleaseBinary(ctx, assetURL)
	if err != nil {
		return err
	}
	if err := applyDownloadedBinary(binaryPath, binaryBytes); err != nil {
		return err
	}

	fmt.Printf("Updated xgit from %s to %s\n", versionpkg.Version, release.TagName)
	fmt.Printf("Installed binary: %s\n", binaryPath)
	return nil
}

func fetchRelease(ctx context.Context, repo, releaseVersion string) (githubRelease, error) {
	endpoint := strings.TrimRight(updateAPIBaseURL, "/") + "/repos/" + repo + "/releases/latest"
	if releaseVersion != "latest" {
		endpoint = strings.TrimRight(updateAPIBaseURL, "/") + "/repos/" + repo + "/releases/tags/" + releaseVersion
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return githubRelease{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "xgit/"+normalizeVersion(versionpkg.Version))

	resp, err := updateHTTPClient.Do(req)
	if err != nil {
		return githubRelease{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return githubRelease{}, fmt.Errorf("update check failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var release githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return githubRelease{}, err
	}
	if strings.TrimSpace(release.TagName) == "" {
		return githubRelease{}, fmt.Errorf("release response did not include tag_name")
	}
	return release, nil
}

func expectedReleaseAssetName(version string) string {
	version = normalizeVersion(version)
	ext := "tar.gz"
	if updateRuntimeGOOS == "windows" {
		ext = "zip"
	}
	return fmt.Sprintf("xgit_%s_%s_%s.%s", strings.TrimPrefix(version, "v"), updateRuntimeGOOS, updateRuntimeGOARCH, ext)
}

func findReleaseAssetURL(release githubRelease, expectedName string) (string, error) {
	for _, asset := range release.Assets {
		if asset.Name == expectedName {
			return asset.BrowserDownloadURL, nil
		}
	}
	return "", fmt.Errorf("release %s does not contain asset %s", release.TagName, expectedName)
}

func downloadReleaseBinary(ctx context.Context, assetURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "xgit/"+normalizeVersion(versionpkg.Version))

	resp, err := updateHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("update download failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	archiveBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if updateRuntimeGOOS == "windows" {
		return extractBinaryFromZip(archiveBytes)
	}
	return extractBinaryFromTarGz(archiveBytes)
}

func extractBinaryFromTarGz(archiveBytes []byte) ([]byte, error) {
	gzr, err := gzip.NewReader(bytes.NewReader(archiveBytes))
	if err != nil {
		return nil, err
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if filepath.Base(hdr.Name) != "xgit" {
			continue
		}
		return io.ReadAll(tr)
	}
	return nil, fmt.Errorf("archive did not contain xgit binary")
}

func extractBinaryFromZip(archiveBytes []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(archiveBytes), int64(len(archiveBytes)))
	if err != nil {
		return nil, err
	}
	for _, file := range zr.File {
		base := strings.ToLower(filepath.Base(file.Name))
		if base != "xgit.exe" && base != "xgit" {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(rc)
	}
	return nil, fmt.Errorf("archive did not contain xgit.exe binary")
}

func replaceCurrentExecutable(targetPath string, binaryBytes []byte) error {
	if updateRuntimeGOOS == "windows" {
		return fmt.Errorf("automatic self-update is not supported on windows yet; use scripts/install.ps1")
	}

	dir := filepath.Dir(targetPath)
	tmp, err := os.CreateTemp(dir, "xgit-update-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(binaryBytes); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return err
	}
	return os.Rename(tmpPath, targetPath)
}

func isUpdateAvailable(current, target string) bool {
	current = normalizeVersion(current)
	target = normalizeVersion(target)
	if current == "" || current == "dev" || current == "unknown" || current == "none" {
		return current != target
	}
	if current == target {
		return false
	}
	if cmp, ok := compareSemanticVersions(current, target); ok {
		return cmp < 0
	}
	return current != target
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return v
	}
	if strings.HasPrefix(v, "v") {
		return v
	}
	if v == "dev" || v == "unknown" || v == "none" {
		return v
	}
	return "v" + v
}

func compareSemanticVersions(a, b string) (int, bool) {
	parse := func(v string) ([]int, bool) {
		v = strings.TrimPrefix(normalizeVersion(v), "v")
		v = strings.SplitN(v, "-", 2)[0]
		parts := strings.Split(v, ".")
		if len(parts) == 0 {
			return nil, false
		}
		out := make([]int, 0, len(parts))
		for _, part := range parts {
			n, err := strconv.Atoi(part)
			if err != nil {
				return nil, false
			}
			out = append(out, n)
		}
		return out, true
	}

	left, ok := parse(a)
	if !ok {
		return 0, false
	}
	right, ok := parse(b)
	if !ok {
		return 0, false
	}
	maxLen := len(left)
	if len(right) > maxLen {
		maxLen = len(right)
	}
	for len(left) < maxLen {
		left = append(left, 0)
	}
	for len(right) < maxLen {
		right = append(right, 0)
	}
	for i := 0; i < maxLen; i++ {
		switch {
		case left[i] < right[i]:
			return -1, true
		case left[i] > right[i]:
			return 1, true
		}
	}
	return 0, true
}
