package bastion

import (
	"context"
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
	"time"

	"github.com/egoist/mygo"
)

// DefaultUpdateRepo can be injected at CI build time with:
//
//	MYGO_LDFLAGS="-X bastion-ui/internal/bastion.DefaultUpdateRepo=owner/repo"
var DefaultUpdateRepo = ""

// ErrUpdateRepoNotConfigured is returned when neither signed MyGo updates nor a GitHub repo is configured.
var ErrUpdateRepoNotConfigured = errors.New("未配置 GitHub 更新仓库，可在「设置 → 维护」填写 owner/repo")

// UpdateRelease describes a newer version discovered from either MyGo's signed updater
// or GitHub Releases API.
type UpdateRelease struct {
	Version        string       `json:"version"`
	TagName        string       `json:"tagName"`
	Name           string       `json:"name"`
	Notes          string       `json:"notes"`
	HTMLURL        string       `json:"htmlUrl"`
	AssetName      string       `json:"assetName"`
	AssetURL       string       `json:"assetUrl"`
	AssetSize      int64        `json:"assetSize"`
	PublishedAt    time.Time    `json:"publishedAt"`
	Prerelease     bool         `json:"prerelease"`
	ViaMyGoUpdater bool         `json:"viaMyGoUpdater"`
	MyGoUpdate     *mygo.Update `json:"-"`
}

// EffectiveUpdateRepo resolves the GitHub "owner/repo" slug from user override or build-time default.
func EffectiveUpdateRepo(override string) string {
	return NormalizeGitHubRepo(override, DefaultUpdateRepo)
}

// NormalizeGitHubRepo extracts "owner/repo" from either "owner/repo" or "https://github.com/owner/repo".
func NormalizeGitHubRepo(candidates ...string) string {
	for _, raw := range candidates {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		s = strings.TrimPrefix(s, "https://github.com/")
		s = strings.TrimPrefix(s, "http://github.com/")
		s = strings.TrimPrefix(s, "github.com/")
		s = strings.TrimSuffix(s, ".git")
		s = strings.Trim(s, "/")
		parts := strings.Split(s, "/")
		if len(parts) >= 2 && parts[0] != "" && parts[1] != "" {
			return parts[0] + "/" + parts[1]
		}
	}
	return ""
}

// CompareSemver compares two semantic version strings (with or without leading "v").
// Returns 1 if a > b, -1 if a < b, 0 if equal.
func CompareSemver(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)
	for i := 0; i < 3; i++ {
		if pa.core[i] != pb.core[i] {
			if pa.core[i] > pb.core[i] {
				return 1
			}
			return -1
		}
	}
	// Release without prerelease suffix > version with prerelease suffix (e.g. 1.0.0 > 1.0.0-beta.1).
	if pa.pre == "" && pb.pre == "" {
		return 0
	}
	if pa.pre == "" {
		return 1
	}
	if pb.pre == "" {
		return -1
	}
	sa := strings.Split(pa.pre, ".")
	sb := strings.Split(pb.pre, ".")
	n := len(sa)
	if len(sb) < n {
		n = len(sb)
	}
	for i := 0; i < n; i++ {
		if sa[i] == sb[i] {
			continue
		}
		na, erra := strconv.Atoi(sa[i])
		nb, errb := strconv.Atoi(sb[i])
		switch {
		case erra == nil && errb == nil:
			if na > nb {
				return 1
			}
			return -1
		case erra == nil:
			return -1 // numeric identifiers have lower precedence than non-numeric
		case errb == nil:
			return 1
		default:
			if sa[i] > sb[i] {
				return 1
			}
			return -1
		}
	}
	if len(sa) > len(sb) {
		return 1
	}
	if len(sa) < len(sb) {
		return -1
	}
	return 0
}

type parsedSemver struct {
	core [3]int
	pre  string
}

func parseSemver(raw string) parsedSemver {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	var out parsedSemver
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		out.pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	for i := 0; i < 3 && i < len(parts); i++ {
		if v, err := strconv.Atoi(parts[i]); err == nil && v >= 0 {
			out.core[i] = v
		}
	}
	return out
}

type githubReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type githubReleaseDTO struct {
	TagName     string               `json:"tag_name"`
	Name        string               `json:"name"`
	Body        string               `json:"body"`
	HTMLURL     string               `json:"html_url"`
	Draft       bool                 `json:"draft"`
	Prerelease  bool                 `json:"prerelease"`
	PublishedAt time.Time            `json:"published_at"`
	Assets      []githubReleaseAsset `json:"assets"`
}

// CheckForUpdate checks for a newer release using MyGo's signed updater first when enabled,
// falling back automatically to the GitHub Releases API for portable/unsigned builds.
func CheckForUpdate(ctx context.Context, currentVersion, repoOverride string, includePrerelease bool) (*UpdateRelease, error) {
	if mygo.Updater.Enabled() {
		mygo.Updater.SetPrereleases(includePrerelease)
		up, err := mygo.Updater.Check(ctx)
		if err != nil {
			return nil, fmt.Errorf("检查更新失败: %w", err)
		}
		if up == nil {
			return nil, nil
		}
		ver := strings.TrimPrefix(strings.TrimSpace(up.Version), "v")
		rel := &UpdateRelease{
			Version:        ver,
			TagName:        "v" + ver,
			Name:           "v" + ver,
			Notes:          strings.TrimSpace(up.Notes),
			PublishedAt:    up.Date,
			Prerelease:     strings.Contains(ver, "-"),
			ViaMyGoUpdater: true,
			MyGoUpdate:     up,
		}
		if repo := EffectiveUpdateRepo(repoOverride); repo != "" {
			rel.HTMLURL = "https://github.com/" + repo + "/releases/tag/v" + ver
		}
		return rel, nil
	}

	repo := EffectiveUpdateRepo(repoOverride)
	if repo == "" {
		return nil, ErrUpdateRepoNotConfigured
	}
	return checkGitHubReleaseAPI(ctx, "https://api.github.com", repo, currentVersion, includePrerelease)
}

func checkGitHubReleaseAPI(ctx context.Context, apiBase, repo, currentVersion string, includePrerelease bool) (*UpdateRelease, error) {
	endpoint := strings.TrimRight(apiBase, "/") + "/repos/" + repo + "/releases/latest"
	if includePrerelease {
		endpoint = strings.TrimRight(apiBase, "/") + "/repos/" + repo + "/releases?per_page=15"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "BastionHub/"+strings.TrimSpace(currentVersion))

	hc := &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
		},
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接 GitHub 失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("未找到发布版本，请确认仓库 %s 已发布 Release", repo)
	}
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return nil, errors.New("GitHub API 请求频率受限，请稍后再试")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API 返回状态 %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	var picked *githubReleaseDTO
	if includePrerelease {
		var list []githubReleaseDTO
		if err := json.Unmarshal(body, &list); err != nil {
			return nil, fmt.Errorf("解析发布列表失败: %w", err)
		}
		for i := range list {
			r := &list[i]
			if r.Draft || strings.TrimSpace(r.TagName) == "" {
				continue
			}
			if picked == nil || CompareSemver(r.TagName, picked.TagName) > 0 {
				picked = r
			}
		}
	} else {
		var latest githubReleaseDTO
		if err := json.Unmarshal(body, &latest); err != nil {
			return nil, fmt.Errorf("解析最新版本失败: %w", err)
		}
		if !latest.Draft && strings.TrimSpace(latest.TagName) != "" {
			picked = &latest
		}
	}

	if picked == nil {
		return nil, nil
	}
	if CompareSemver(picked.TagName, currentVersion) <= 0 {
		return nil, nil
	}

	ver := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(picked.TagName), "v"), "V")
	assetName, assetURL, assetSize := pickBestReleaseAsset(picked.Assets, runtime.GOOS, runtime.GOARCH)
	name := strings.TrimSpace(picked.Name)
	if name == "" {
		name = picked.TagName
	}
	return &UpdateRelease{
		Version:     ver,
		TagName:     picked.TagName,
		Name:        name,
		Notes:       strings.TrimSpace(picked.Body),
		HTMLURL:     picked.HTMLURL,
		AssetName:   assetName,
		AssetURL:    assetURL,
		AssetSize:   assetSize,
		PublishedAt: picked.PublishedAt,
		Prerelease:  picked.Prerelease,
	}, nil
}

func pickBestReleaseAsset(assets []githubReleaseAsset, goos, goarch string) (string, string, int64) {
	if goos != "windows" {
		return "", "", 0
	}
	arch := strings.ToLower(goarch)
	bestScore := -1
	var best githubReleaseAsset
	for _, a := range assets {
		low := strings.ToLower(a.Name)
		if !strings.HasPrefix(strings.ToLower(a.BrowserDownloadURL), "https://") {
			continue
		}
		score := -1
		switch {
		case strings.HasSuffix(low, ".exe") && strings.Contains(low, "setup") && strings.Contains(low, arch):
			score = 100
		case strings.HasSuffix(low, ".exe") && strings.Contains(low, "setup"):
			score = 80
		case strings.HasSuffix(low, ".exe"):
			score = 60
		case strings.HasSuffix(low, ".zip") && strings.Contains(low, "windows") && strings.Contains(low, arch):
			score = 40
		case strings.HasSuffix(low, ".zip") && strings.Contains(low, "windows"):
			score = 20
		}
		if score > bestScore {
			bestScore = score
			best = a
		}
	}
	if bestScore < 0 {
		return "", "", 0
	}
	return best.Name, best.BrowserDownloadURL, best.Size
}

// DownloadReleaseAsset downloads a GitHub release asset over HTTPS into a temporary update folder
// with live progress callbacks.
func DownloadReleaseAsset(ctx context.Context, assetURL, assetName string, onProgress func(downloaded, total int64)) (string, error) {
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(assetURL)), "https://") {
		return "", errors.New("仅支持通过 HTTPS 下载更新文件")
	}
	safeName := filepath.Base(strings.TrimSpace(assetName))
	if safeName == "" || safeName == "." || safeName == string(filepath.Separator) {
		safeName = "BastionHub-update.exe"
	}

	dir := filepath.Join(os.TempDir(), "BastionHub-Update")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, safeName)
	part := dst + ".part"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "BastionHub-Updater")

	hc := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
		},
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载更新失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败，状态码 %d", resp.StatusCode)
	}

	out, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return "", err
	}
	total := resp.ContentLength
	var downloaded int64
	buf := make([]byte, 32*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				out.Close()
				_ = os.Remove(part)
				return "", werr
			}
			downloaded += int64(n)
			if onProgress != nil {
				onProgress(downloaded, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			_ = os.Remove(part)
			return "", rerr
		}
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(part)
		return "", err
	}
	_ = os.Remove(dst)
	if err := os.Rename(part, dst); err != nil {
		return "", err
	}
	return dst, nil
}

// LaunchDownloadedInstaller starts a downloaded Windows .exe installer asynchronously,
// using ShellExecuteW on Windows so UAC prompts work cleanly if required.
func LaunchDownloadedInstaller(path string) error {
	return launchExecutableShell(path)
}
