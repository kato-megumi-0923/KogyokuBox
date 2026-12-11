package netproxy

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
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
	mirrorMu      sync.RWMutex
	mirrorCfg     = MirrorConfig{Mode: MirrorModeAuto}
	remoteMirrors []string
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

// SetRemoteMirrors 更新由远端清单下发的镜像列表（自动校验并去重）。
func SetRemoteMirrors(mirrors []string) {
	cleaned := sanitizeMirrorList(mirrors)
	mirrorMu.Lock()
	remoteMirrors = cleaned
	mirrorMu.Unlock()
}

// EffectiveGitHubMirrors 返回合并后的镜像列表：远程下发镜像优先，内置列表保底。
func EffectiveGitHubMirrors() []string {
	mirrorMu.RLock()
	remote := append([]string(nil), remoteMirrors...)
	mirrorMu.RUnlock()
	return mergeMirrorLists(remote, DefaultGitHubMirrors)
}

func sanitizeMirrorList(list []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, item := range list {
		norm, err := NormalizeMirrorPrefix(item)
		if err != nil || norm == "" || seen[norm] {
			continue
		}
		seen[norm] = true
		out = append(out, norm)
	}
	return out
}

func mergeMirrorLists(primary, fallback []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, list := range [][]string{primary, fallback} {
		for _, item := range list {
			norm, err := NormalizeMirrorPrefix(item)
			if err != nil || norm == "" || seen[norm] {
				continue
			}
			seen[norm] = true
			out = append(out, norm)
		}
	}
	return out
}

// LoadCachedMirrors 从本地缓存文件加载远端下发的镜像列表。
func LoadCachedMirrors(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		return
	}
	if cleaned := sanitizeMirrorList(list); len(cleaned) > 0 {
		SetRemoteMirrors(cleaned)
	}
}

// SaveCachedMirrors 将远端下发的合法镜像列表持久化到本地缓存。
func SaveCachedMirrors(path string, mirrors []string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	cleaned := sanitizeMirrorList(mirrors)
	if len(cleaned) == 0 {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	data, err := json.MarshalIndent(cleaned, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0600)
}

// UsedMirrorPrefix 从实际请求的 targetURL 中提取所使用的镜像前缀；直连时返回空字符串。
func UsedMirrorPrefix(targetURL, rawURL string) string {
	if targetURL == "" || targetURL == rawURL {
		return ""
	}
	if strings.HasSuffix(targetURL, rawURL) {
		return strings.TrimSuffix(targetURL, rawURL)
	}
	return ""
}

func mirrorHostFamily(prefix string) string {
	parsed, err := url.Parse(strings.TrimSpace(prefix))
	if err != nil {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	parts := strings.Split(host, ".")
	if len(parts) >= 2 {
		return parts[len(parts)-2] + "." + parts[len(parts)-1]
	}
	return host
}

// SameMirrorFamily 判断两个镜像前缀是否属于同一主域家族；任意一方为空（直连）则返回 false。
func SameMirrorFamily(a, b string) bool {
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return false
	}
	fa, fb := mirrorHostFamily(a), mirrorHostFamily(b)
	return fa != "" && fa == fb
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
	return CandidateURLsExcluding(rawURL, cfg, hasProxy, "")
}

// CandidateURLsExcluding 生成候选请求地址列表，并将与 avoidMirrorPrefix 同主域家族的镜像延后，
// 以避免清单与二进制安装包永远从同一第三方镜像站拉取带来的单点篡改风险。
func CandidateURLsExcluding(rawURL string, cfg MirrorConfig, hasProxy bool, avoidMirrorPrefix string) []string {
	if !IsGitHubDownloadURL(rawURL) {
		return []string{rawURL}
	}
	mode := NormalizeMirrorMode(cfg.Mode)
	if mode == MirrorModeDirect {
		return []string{rawURL}
	}

	seen := make(map[string]bool)
	var preferred []string
	var deferred []string
	avoidFamily := mirrorHostFamily(avoidMirrorPrefix)

	add := func(u string, isDeferred bool) {
		if u == "" || seen[u] {
			return
		}
		seen[u] = true
		if isDeferred {
			deferred = append(deferred, u)
		} else {
			preferred = append(preferred, u)
		}
	}

	if mode == MirrorModeCustom {
		if mirrored, err := ApplyMirror(rawURL, cfg.Custom); err == nil && mirrored != rawURL {
			sameFamily := avoidFamily != "" && mirrorHostFamily(cfg.Custom) == avoidFamily
			if sameFamily {
				add(rawURL, false)
				add(mirrored, true)
			} else {
				add(mirrored, false)
				add(rawURL, false)
			}
			return append(preferred, deferred...)
		}
		// 自定义地址为空或无效时，回落到自动模式。
	}

	if hasProxy {
		add(rawURL, false)
	}
	for _, m := range EffectiveGitHubMirrors() {
		if mirrored, err := ApplyMirror(rawURL, m); err == nil {
			sameFamily := avoidFamily != "" && mirrorHostFamily(m) == avoidFamily
			add(mirrored, sameFamily)
		}
	}
	if !hasProxy {
		// 若避开了同源镜像，直连比同源镜像更适合做跨源兜底。
		add(rawURL, false)
	}
	return append(preferred, deferred...)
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
	return CandidateURLsExcluding(rawURL, GitHubMirror(), HasSystemOrEnvProxy(), "")
}

// FetchWithMirror 按候选地址顺序发起请求并交给 consume 处理，任一环节失败则自动回退下一条线路。
func FetchWithMirror(
	client *http.Client,
	rawURL string,
	buildReq func(targetURL string) (*http.Request, error),
	consume func(resp *http.Response, targetURL string) error,
) error {
	_, err := FetchWithMirrorExcluding(client, rawURL, "", buildReq, consume)
	return err
}

// FetchWithMirrorExcluding 与 FetchWithMirror 类似，但会优先避开与 avoidMirrorPrefix 同家族的镜像，
// 并返回最终成功命中的镜像前缀（直连时返回空字符串）。
func FetchWithMirrorExcluding(
	client *http.Client,
	rawURL string,
	avoidMirrorPrefix string,
	buildReq func(targetURL string) (*http.Request, error),
	consume func(resp *http.Response, targetURL string) error,
) (string, error) {
	if client == nil {
		return "", fmt.Errorf("HTTP 客户端未初始化")
	}
	candidates := CandidateURLsExcluding(rawURL, GitHubMirror(), HasSystemOrEnvProxy(), avoidMirrorPrefix)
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
			return UsedMirrorPrefix(targetURL, rawURL), nil
		}
		lastErr = err
	}
	if lastErr == nil {
		return "", fmt.Errorf("没有可用的下载地址")
	}
	return "", lastErr
}
