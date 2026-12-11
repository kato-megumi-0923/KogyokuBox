package netproxy

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

const (
	MirrorModeAuto   = "auto"
	MirrorModeDirect = "direct"
	MirrorModeCustom = "custom"
)

// DefaultGitHubMirrors 是按实测可用性排序的 GitHub Release/文件加速镜像前缀。
var DefaultGitHubMirrors = []string{
	"https://cdn.gh-proxy.org/",
	"https://edgeone.gh-proxy.org/",
	"https://hk.gh-proxy.org/",
	"https://gh-proxy.org/",
	"https://ghfast.top/",
}

type MirrorConfig struct {
	Mode   string
	Custom string
}

var (
	mirrorMu  sync.RWMutex
	mirrorCfg = MirrorConfig{Mode: MirrorModeAuto}
)

// NormalizeMirrorMode 将未知或空的模式统一归一化为 MirrorModeAuto。
func NormalizeMirrorMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case MirrorModeDirect:
		return MirrorModeDirect
	case MirrorModeCustom:
		return MirrorModeCustom
	default:
		return MirrorModeAuto
	}
}

// NormalizeMirrorPrefix 校验并规范化自定义镜像前缀，确保为 https 且以 / 结尾。
func NormalizeMirrorPrefix(prefix string) (string, error) {
	trimmed := strings.TrimSpace(prefix)
	if trimmed == "" {
		return "", nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return "", fmt.Errorf("镜像地址须为有效的 https:// 链接")
	}
	if !strings.HasSuffix(trimmed, "/") {
		trimmed += "/"
	}
	return trimmed, nil
}

// SetGitHubMirror 更新全局 GitHub 下载镜像配置（启动加载与设置保存时调用）。
func SetGitHubMirror(mode, custom string) {
	normMode := NormalizeMirrorMode(mode)
	normCustom, err := NormalizeMirrorPrefix(custom)
	if err != nil {
		normCustom = ""
	}
	mirrorMu.Lock()
	mirrorCfg = MirrorConfig{
		Mode:   normMode,
		Custom: normCustom,
	}
	mirrorMu.Unlock()
}

// GitHubMirror 返回当前全局 GitHub 下载镜像配置。
func GitHubMirror() MirrorConfig {
	mirrorMu.RLock()
	cfg := mirrorCfg
	mirrorMu.RUnlock()
	return cfg
}

// IsGitHubDownloadURL 判断 URL 是否为适合走文件镜像加速的 GitHub 下载地址。
// api.github.com 与本地测试服务器（http://127.0.0.1 等）不走镜像前缀。
func IsGitHubDownloadURL(rawURL string) bool {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme != "https" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	switch host {
	case "github.com",
		"raw.githubusercontent.com",
		"objects.githubusercontent.com",
		"release-assets.githubusercontent.com",
		"codeload.github.com":
		return true
	default:
		return false
	}
}

// ApplyMirror 将 GitHub 下载地址改写为镜像代理地址。
func ApplyMirror(rawURL, mirrorPrefix string) (string, error) {
	if !IsGitHubDownloadURL(rawURL) {
		return rawURL, nil
	}
	prefix, err := NormalizeMirrorPrefix(mirrorPrefix)
	if err != nil {
		return "", err
	}
	if prefix == "" {
		return rawURL, nil
	}
	return prefix + rawURL, nil
}

// CandidateURLs 根据镜像配置与本地代理状态生成有序且去重的候选请求地址列表。
func CandidateURLs(rawURL string, cfg MirrorConfig, hasProxy bool) []string {
	if !IsGitHubDownloadURL(rawURL) {
		return []string{rawURL}
	}
	mode := NormalizeMirrorMode(cfg.Mode)
	if mode == MirrorModeDirect {
		return []string{rawURL}
	}

	seen := make(map[string]bool)
	var out []string
	add := func(u string) {
		if u == "" || seen[u] {
			return
		}
		seen[u] = true
		out = append(out, u)
	}

	if mode == MirrorModeCustom {
		if mirrored, err := ApplyMirror(rawURL, cfg.Custom); err == nil && mirrored != rawURL {
			add(mirrored)
			add(rawURL)
			return out
		}
		// 自定义地址为空或无效时，回落到自动模式。
	}

	if hasProxy {
		add(rawURL)
	}
	for _, m := range DefaultGitHubMirrors {
		if mirrored, err := ApplyMirror(rawURL, m); err == nil {
			add(mirrored)
		}
	}
	if !hasProxy {
		add(rawURL)
	}
	return out
}

// HasSystemOrEnvProxy 检测当前是否存在环境变量代理或 Windows 系统代理。
func HasSystemOrEnvProxy() bool {
	req, err := http.NewRequest(http.MethodGet, "https://github.com/", nil)
	if err != nil {
		return false
	}
	u, err := windowsProxyForRequest(req)
	return err == nil && u != nil
}

// CandidateURLsForCurrent 使用当前全局镜像配置与本机代理状态生成候选地址。
func CandidateURLsForCurrent(rawURL string) []string {
	return CandidateURLs(rawURL, GitHubMirror(), HasSystemOrEnvProxy())
}

// FetchWithMirror 按候选地址顺序发起请求并交给 consume 处理，任一环节失败则自动回退下一条线路。
func FetchWithMirror(
	client *http.Client,
	rawURL string,
	buildReq func(targetURL string) (*http.Request, error),
	consume func(resp *http.Response, targetURL string) error,
) error {
	if client == nil {
		return fmt.Errorf("HTTP 客户端未初始化")
	}
	candidates := CandidateURLsForCurrent(rawURL)
	var lastErr error
	for _, targetURL := range candidates {
		var (
			req *http.Request
			err error
		)
		if buildReq != nil {
			req, err = buildReq(targetURL)
		} else {
			req, err = http.NewRequest(http.MethodGet, targetURL, nil)
		}
		if err != nil {
			lastErr = err
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		err = consume(resp, targetURL)
		_ = resp.Body.Close()
		if err == nil {
			return nil
		}
		lastErr = err
	}
	if lastErr == nil {
		return fmt.Errorf("没有可用的下载地址")
	}
	return lastErr
}
