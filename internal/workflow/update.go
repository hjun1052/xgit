package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
	updateHTTPClient    = http.DefaultClient
	updateAPIBaseURL    = "https://api.github.com"
	updateRuntimeGOOS   = runtime.GOOS
	updateRuntimeGOARCH = runtime.GOARCH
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
	if err := ensureReleaseAssetExists(release, assetName); err != nil {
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

	return fmt.Errorf("automatic self-update is disabled until release authenticity verification is implemented; download and verify %s manually from the project releases", assetName)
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

func ensureReleaseAssetExists(release githubRelease, expectedName string) error {
	for _, asset := range release.Assets {
		if asset.Name == expectedName {
			return nil
		}
	}
	return fmt.Errorf("release %s does not contain asset %s", release.TagName, expectedName)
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
