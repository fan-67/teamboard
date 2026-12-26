package ops

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultGitHubAPIBase = "https://api.github.com"

type UpdateInfo struct {
	CurrentVersion  string `json:"current_version"`
	LatestVersion   string `json:"latest_version"`
	UpdateAvailable bool   `json:"update_available"`
	ReleaseURL      string `json:"release_url"`
	ReleaseNotes    string `json:"release_notes"`
	PublishedAt     string `json:"published_at"`
	AssetName       string `json:"asset_name"`
	AssetURL        string `json:"asset_url"`
	ChecksumsURL    string `json:"checksums_url"`
	CheckedAt       string `json:"checked_at"`
	Enabled         bool   `json:"enabled"`
	Error           string `json:"error,omitempty"`
}

type UpgradeOptions struct {
	TargetVersion     string
	Force             bool
	DryRun            bool
	ExecPath          string
	AssetNameOverride string
	PreBackupFn       func(ctx context.Context) error
}

type UpgradeResult struct {
	CurrentVersion  string `json:"current_version"`
	TargetVersion   string `json:"target_version"`
	AlreadyUpToDate bool   `json:"already_up_to_date"`
	DryRun          bool   `json:"dry_run"`
	AssetName       string `json:"asset_name"`
	SHA256          string `json:"sha256"`
	ExecPath        string `json:"exec_path"`
	Applied         bool   `json:"applied"`
}

type Updater struct {
	Repo           string
	APIBaseURL     string
	CurrentVersion string
	Enabled        bool
	CacheTTL       time.Duration
	HTTPClient     *http.Client

	mu       sync.Mutex
	cached   *UpdateInfo
	cachedAt time.Time
}

func NewUpdater(repo, currentVersion string, enabled bool) *Updater {
	if strings.TrimSpace(repo) == "" {
		repo = "fan-67/teamboard"
	}
	return &Updater{
		Repo:           strings.TrimSpace(repo),
		APIBaseURL:     defaultGitHubAPIBase,
		CurrentVersion: strings.TrimSpace(currentVersion),
		Enabled:        enabled,
		CacheTTL:       6 * time.Hour,
		HTTPClient:     &http.Client{Timeout: 10 * time.Second},
	}
}

func parseSemver(raw string) ([3]int, string) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	var pre string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	var nums [3]int
	parts := strings.Split(s, ".")
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err == nil && n >= 0 {
			nums[i] = n
		}
	}
	return nums, pre
}

// CompareVersions parses v?major.minor.patch[-pre] and returns:
// -1 if current < latest, 0 if equal, 1 if current > latest (stable > prerelease).
func CompareVersions(current, latest string) int {
	cNum, cPre := parseSemver(current)
	lNum, lPre := parseSemver(latest)
	for i := 0; i < 3; i++ {
		if cNum[i] < lNum[i] {
			return -1
		}
		if cNum[i] > lNum[i] {
			return 1
		}
	}
	if cPre == lPre {
		return 0
	}
	if cPre == "" {
		return 1
	}
	if lPre == "" {
		return -1
	}
	if cPre < lPre {
		return -1
	}
	return 1
}

type githubReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubRelease struct {
	TagName     string               `json:"tag_name"`
	HTMLURL     string               `json:"html_url"`
	Body        string               `json:"body"`
	PublishedAt string               `json:"published_at"`
	Assets      []githubReleaseAsset `json:"assets"`
}

func (u *Updater) apiBase() string {
	b := strings.TrimRight(strings.TrimSpace(u.APIBaseURL), "/")
	if b == "" {
		return defaultGitHubAPIBase
	}
	return b
}

func (u *Updater) httpClient() *http.Client {
	if u.HTTPClient != nil {
		return u.HTTPClient
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (u *Updater) cacheTTL() time.Duration {
	if u.CacheTTL > 0 {
		return u.CacheTTL
	}
	return 6 * time.Hour
}

func expectedBinaryAssetName(tag, goos, goarch string) string {
	ext := ""
	if goos == "windows" {
		ext = ".exe"
	}
	return fmt.Sprintf("teamboard-%s-%s-%s%s", tag, goos, goarch, ext)
}

func findReleaseAssets(rel *githubRelease, override string) (binaryAsset *githubReleaseAsset, checksumAsset *githubReleaseAsset) {
	want := strings.TrimSpace(override)
	if want == "" {
		want = expectedBinaryAssetName(rel.TagName, runtime.GOOS, runtime.GOARCH)
	}
	alt := ""
	if override == "" {
		trimmed := strings.TrimPrefix(rel.TagName, "v")
		if trimmed != rel.TagName {
			alt = expectedBinaryAssetName(trimmed, runtime.GOOS, runtime.GOARCH)
		} else {
			alt = expectedBinaryAssetName("v"+rel.TagName, runtime.GOOS, runtime.GOARCH)
		}
	}

	for i := range rel.Assets {
		a := &rel.Assets[i]
		if a.Name == "SHA256SUMS.txt" {
			checksumAsset = a
		}
		if a.Name == want {
			binaryAsset = a
		} else if binaryAsset == nil && alt != "" && a.Name == alt {
			binaryAsset = a
		}
	}
	return binaryAsset, checksumAsset
}

func (u *Updater) fetchRelease(ctx context.Context, targetVersion string) (*githubRelease, error) {
	repo := strings.TrimSpace(u.Repo)
	if repo == "" {
		repo = "fan-67/teamboard"
	}
	endpoint := fmt.Sprintf("%s/repos/%s/releases/latest", u.apiBase(), repo)
	if v := strings.TrimSpace(targetVersion); v != "" {
		endpoint = fmt.Sprintf("%s/repos/%s/releases/tags/%s", u.apiBase(), repo, v)
	}

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "TeamBoard/"+u.CurrentVersion)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := u.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("release lookup HTTP %d", resp.StatusCode)
	}

	var rel githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel); err != nil {
		return nil, fmt.Errorf("decode release JSON: %w", err)
	}
	if strings.TrimSpace(rel.TagName) == "" {
		return nil, errors.New("release tag_name is empty")
	}
	return &rel, nil
}

func (u *Updater) CheckLatest(ctx context.Context, force bool) *UpdateInfo {
	if !u.Enabled {
		return &UpdateInfo{
			CurrentVersion: u.CurrentVersion,
			Enabled:        false,
		}
	}

	u.mu.Lock()
	if !force && u.cached != nil && time.Since(u.cachedAt) < u.cacheTTL() {
		cp := *u.cached
		u.mu.Unlock()
		return &cp
	}
	u.mu.Unlock()

	nowStr := time.Now().UTC().Format(time.RFC3339)
	rel, err := u.fetchRelease(ctx, "")
	if err != nil {
		return &UpdateInfo{
			CurrentVersion: u.CurrentVersion,
			CheckedAt:      nowStr,
			Enabled:        true,
			Error:          err.Error(),
		}
	}

	binAsset, sumAsset := findReleaseAssets(rel, "")
	info := &UpdateInfo{
		CurrentVersion:  u.CurrentVersion,
		LatestVersion:   rel.TagName,
		UpdateAvailable: CompareVersions(u.CurrentVersion, rel.TagName) < 0,
		ReleaseURL:      rel.HTMLURL,
		ReleaseNotes:    rel.Body,
		PublishedAt:     rel.PublishedAt,
		CheckedAt:       nowStr,
		Enabled:         true,
	}
	if binAsset != nil {
		info.AssetName = binAsset.Name
		info.AssetURL = binAsset.BrowserDownloadURL
	}
	if sumAsset != nil {
		info.ChecksumsURL = sumAsset.BrowserDownloadURL
	}

	u.mu.Lock()
	cp := *info
	u.cached = &cp
	u.cachedAt = time.Now()
	u.mu.Unlock()

	return info
}

func (u *Updater) downloadText(ctx context.Context, url string) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "TeamBoard/"+u.CurrentVersion)
	resp, err := u.httpClient().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("download checksums HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func parseChecksumForAsset(sumsText, assetName string) (string, error) {
	scanner := bufio.NewScanner(strings.NewReader(sumsText))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(strings.TrimSpace(fields[0]))
		name := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		name = filepath.Base(name)
		if name == assetName {
			if len(sum) != 64 {
				return "", fmt.Errorf("invalid sha256 length for %s", assetName)
			}
			if _, err := hex.DecodeString(sum); err != nil {
				return "", fmt.Errorf("invalid sha256 hex for %s: %w", assetName, err)
			}
			return sum, nil
		}
	}
	return "", fmt.Errorf("checksum entry for %s not found in SHA256SUMS.txt", assetName)
}

func (u *Updater) DownloadAndApply(ctx context.Context, opts UpgradeOptions) (*UpgradeResult, error) {
	execPath := strings.TrimSpace(opts.ExecPath)
	if execPath == "" {
		exe, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("resolve executable path: %w", err)
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		execPath = exe
	}

	rel, err := u.fetchRelease(ctx, opts.TargetVersion)
	if err != nil {
		return nil, err
	}

	if !opts.Force && CompareVersions(u.CurrentVersion, rel.TagName) >= 0 {
		return &UpgradeResult{
			CurrentVersion:  u.CurrentVersion,
			TargetVersion:   rel.TagName,
			AlreadyUpToDate: true,
			ExecPath:        execPath,
		}, nil
	}

	binAsset, sumAsset := findReleaseAssets(rel, opts.AssetNameOverride)
	if binAsset == nil {
		return nil, fmt.Errorf("no matching release binary asset found for %s/%s (%s)", runtime.GOOS, runtime.GOARCH, rel.TagName)
	}
	if sumAsset == nil {
		return nil, errors.New("release missing mandatory SHA256SUMS.txt asset")
	}

	sumsText, err := u.downloadText(ctx, sumAsset.BrowserDownloadURL)
	if err != nil {
		return nil, fmt.Errorf("fetch SHA256SUMS.txt: %w", err)
	}
	expectedHash, err := parseChecksumForAsset(sumsText, binAsset.Name)
	if err != nil {
		return nil, err
	}

	if opts.DryRun {
		return &UpgradeResult{
			CurrentVersion: u.CurrentVersion,
			TargetVersion:  rel.TagName,
			DryRun:         true,
			AssetName:      binAsset.Name,
			SHA256:         expectedHash,
			ExecPath:       execPath,
		}, nil
	}

	dir := filepath.Dir(execPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	tmpFile, err := os.CreateTemp(dir, ".teamboard-upgrade-*")
	if err != nil {
		return nil, fmt.Errorf("create temp binary: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	dlCtx, dlCancel := context.WithTimeout(ctx, 2*time.Minute)
	defer dlCancel()
	req, err := http.NewRequestWithContext(dlCtx, http.MethodGet, binAsset.BrowserDownloadURL, nil)
	if err != nil {
		_ = tmpFile.Close()
		return nil, err
	}
	req.Header.Set("User-Agent", "TeamBoard/"+u.CurrentVersion)
	resp, err := u.httpClient().Do(req)
	if err != nil {
		_ = tmpFile.Close()
		return nil, fmt.Errorf("download binary: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_ = resp.Body.Close()
		_ = tmpFile.Close()
		return nil, fmt.Errorf("download binary HTTP %d", resp.StatusCode)
	}

	hasher := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(tmpFile, hasher), resp.Body)
	_ = resp.Body.Close()
	closeErr := tmpFile.Close()
	if copyErr != nil || closeErr != nil {
		return nil, fmt.Errorf("write downloaded binary: %v", errors.Join(copyErr, closeErr))
	}

	actualHash := hex.EncodeToString(hasher.Sum(nil))
	if actualHash != expectedHash {
		return nil, fmt.Errorf("sha256 mismatch for %s: got %s, want %s", binAsset.Name, actualHash, expectedHash)
	}

	if opts.PreBackupFn != nil {
		if err := opts.PreBackupFn(ctx); err != nil {
			return nil, fmt.Errorf("pre-upgrade backup failed: %w", err)
		}
	}

	if runtime.GOOS != "windows" {
		if err := os.Chmod(tmpPath, 0o755); err != nil {
			return nil, fmt.Errorf("chmod new binary: %w", err)
		}
		if err := os.Rename(tmpPath, execPath); err != nil {
			return nil, fmt.Errorf("replace binary: %w", err)
		}
	} else {
		oldPath := execPath + ".old"
		_ = os.Remove(oldPath)
		hadExisting := false
		if _, statErr := os.Stat(execPath); statErr == nil {
			if err := os.Rename(execPath, oldPath); err != nil {
				return nil, fmt.Errorf("backup existing windows binary: %w", err)
			}
			hadExisting = true
		}
		if err := os.Rename(tmpPath, execPath); err != nil {
			if hadExisting {
				_ = os.Rename(oldPath, execPath)
			}
			return nil, fmt.Errorf("replace windows binary: %w", err)
		}
		_ = os.Remove(oldPath)
	}
	cleanupTmp = false

	return &UpgradeResult{
		CurrentVersion: u.CurrentVersion,
		TargetVersion:  rel.TagName,
		AssetName:      binAsset.Name,
		SHA256:         actualHash,
		ExecPath:       execPath,
		Applied:        true,
	}, nil
}
