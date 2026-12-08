package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	updateRepo      = "kato-megumi-0923/KogyokuBox"
	updateAssetName = "KogyokuBox.exe"
	updateFlag      = "--updated"
	waitPIDFlag     = "--wait-pid"
	autoCheckTTL    = 2 * time.Hour
	updateLogLimit  = 64 * 1024
)

var (
	currentBuild       buildInfo
	errAlreadyUpdated  = errors.New("当前已经是最新版本，无需更新")
	errRestartRequired = errors.New("新版本已就位，请手动关闭并重新打开小玉工具箱")
	errPendingCorrupt  = errors.New("pending update corrupt")
)

// UpdateStatus is what the 检查更新 dialog renders. State cycles through
// idle → checking → downloading → ready → applied, with up_to_date and error
// as terminal states.
type UpdateStatus struct {
	State           string `json:"state"`
	CurrentDisplay  string `json:"currentDisplay"`
	LatestLabel     string `json:"latestLabel"`
	LatestUpdatedAt string `json:"latestUpdatedAt"`
	Notes           string `json:"notes"`
	ReleaseURL      string `json:"releaseUrl"`
	DownloadURL     string `json:"downloadUrl"`
	Downloaded      int64  `json:"downloaded"`
	Total           int64  `json:"total"`
	Error           string `json:"error"`
}

// pendingUpdate is the staged package left in LOCALAPPDATA, applied on the
// next launch (or right away when the user clicks 立即重启更新).
type pendingUpdate struct {
	TagName     string `json:"tagName"`
	Label       string `json:"label"`
	UpdatedAt   string `json:"updatedAt"`
	Size        int64  `json:"size"`
	Digest      string `json:"digest"`
	Notes       string `json:"notes"`
	ReleaseURL  string `json:"releaseUrl"`
	DownloadURL string `json:"downloadUrl"`
}

type githubRelease struct {
	TagName string        `json:"tag_name"`
	Name    string        `json:"name"`
	Body    string        `json:"body"`
	HTMLURL string        `json:"html_url"`
	Assets  []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
	UpdatedAt          string `json:"updated_at"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type UpdateService struct{}

var updater = struct {
	mu          sync.Mutex
	status      UpdateStatus
	lastChecked time.Time
	checking    bool
	downloading bool
	applying    bool
	applied     bool
	startupErr  string
}{
	status: UpdateStatus{State: "idle"},
}

func updateDir() (string, error) {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return "", fmt.Errorf("无法找到本机数据目录")
	}
	return filepath.Join(local, "KogyokuBox", "update"), nil
}

func pendingMetaPath() (string, error) {
	dir, err := updateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "pending.json"), nil
}

func stagedExePath() (string, error) {
	dir, err := updateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, updateAssetName), nil
}

// lastCheckFile 记录上次检查的时间。GitHub 未认证接口每 IP 每小时只有 60 次，
// 靠它把「每次启动都打一次」压到两小时一次。
func lastCheckFile() (string, error) {
	dir, err := updateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lastcheck"), nil
}

func readLastCheck() time.Time {
	file, err := lastCheckFile()
	if err != nil {
		return time.Time{}
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return time.Time{}
	}
	ts, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil || ts <= 0 {
		return time.Time{}
	}
	return time.Unix(ts, 0)
}

func markChecked(at time.Time) {
	file, err := lastCheckFile()
	if err != nil {
		return
	}
	go func() {
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			return
		}
		_ = os.WriteFile(file, []byte(strconv.FormatInt(at.Unix(), 10)), 0600)
	}()
}

func parseSHA256Digest(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 7 && strings.EqualFold(s[:7], "sha256:") {
		s = s[7:]
	}
	if len(s) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(s); err != nil {
		return ""
	}
	return strings.ToLower(s)
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// isWindowsExecutable reports whether the file starts with the PE "MZ" magic.
// An IO error is returned as-is so callers can tell "truncated download" from
// "file is locked by the antivirus".
func isWindowsExecutable(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	var magic [2]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return false, nil
		}
		return false, err
	}
	return magic[0] == 'M' && magic[1] == 'Z', nil
}

func readPendingUpdate() (*pendingUpdate, string, error) {
	metaPath, err := pendingMetaPath()
	if err != nil {
		return nil, "", err
	}
	raw, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, "", err
	}
	var pending pendingUpdate
	if err := json.Unmarshal(raw, &pending); err != nil {
		return nil, "", fmt.Errorf("%w: invalid pending json: %v", errPendingCorrupt, err)
	}
	stagedPath, err := stagedExePath()
	if err != nil {
		return nil, "", err
	}
	info, err := os.Stat(stagedPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", fmt.Errorf("%w: staged file missing", errPendingCorrupt)
		}
		return nil, "", err
	}
	if pending.Size > 0 && info.Size() != pending.Size {
		return nil, "", fmt.Errorf("%w: size mismatch", errPendingCorrupt)
	}
	ok, err := isWindowsExecutable(stagedPath)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, "", fmt.Errorf("%w: invalid executable header", errPendingCorrupt)
	}
	if expected := parseSHA256Digest(pending.Digest); expected != "" {
		actual, err := fileSHA256(stagedPath)
		if err != nil {
			return nil, "", err
		}
		if actual != expected {
			return nil, "", fmt.Errorf("%w: sha256 mismatch", errPendingCorrupt)
		}
		pending.Digest = expected
	}
	return &pending, stagedPath, nil
}

func clearPendingFiles() {
	if p, err := pendingMetaPath(); err == nil {
		_ = os.Remove(p)
	}
	if p, err := stagedExePath(); err == nil {
		_ = os.Remove(p)
		_ = os.Remove(p + ".part")
	}
}

func logUpdateError(err error) {
	dir, derr := updateDir()
	if derr != nil {
		return
	}
	_ = os.MkdirAll(dir, 0700)
	logPath := filepath.Join(dir, "update.log")
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if info, serr := os.Stat(logPath); serr == nil && info.Size() > updateLogLimit {
		flags = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	}
	f, ferr := os.OpenFile(logPath, flags, 0600)
	if ferr != nil {
		return
	}
	_, _ = fmt.Fprintf(f, "[%s] %v\n", time.Now().Format(time.RFC3339), err)
	_ = f.Close()
}

func hasArgFlag(flag string) bool {
	for _, arg := range os.Args[1:] {
		if arg == flag {
			return true
		}
	}
	return false
}

func argFlagValue(flag string) string {
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == flag && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(args[i], flag+"=") {
			return strings.TrimPrefix(args[i], flag+"=")
		}
	}
	return ""
}

// waitForParentExit waits up to 10s for the process that triggered the
// restart, so the new build does not fight over the WebView2 directory or the
// .old executable.
func waitForParentExit() {
	pidStr := argFlagValue(waitPIDFlag)
	if pidStr == "" {
		return
	}
	pid, err := strconv.Atoi(pidStr)
	if err != nil || pid <= 0 || pid == os.Getpid() {
		return
	}
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(handle)
	_, _ = windows.WaitForSingleObject(handle, 10000)
}

// isDevExecutable keeps `go run` and `go tool mygo build` launches from
// self-replacing: both live under the temp directory.
func isDevExecutable(exePath string) bool {
	cleanExe := strings.ToLower(filepath.Clean(exePath))
	tempDir := strings.ToLower(filepath.Clean(os.TempDir()))
	if tempDir != "" && strings.HasPrefix(cleanExe, tempDir+string(os.PathSeparator)) {
		return true
	}
	return strings.Contains(cleanExe, string(os.PathSeparator)+"go-build")
}

// cleanupOldExecutable removes the .old left by the previous swap. It runs
// only after the window is up, so a build that crashes on start still has the
// previous executable available for a manual rollback.
func cleanupOldExecutable() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	oldPath := exePath + ".old"
	if _, err := os.Stat(oldPath); err != nil {
		return
	}
	go func() {
		for i := 0; i < 10; i++ {
			if err := os.Remove(oldPath); err == nil || os.IsNotExist(err) {
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()
}

// cleanupStalePartFile drops a half-downloaded package left by a previous run.
func cleanupStalePartFile() {
	if p, err := stagedExePath(); err == nil {
		_ = os.Remove(p + ".part")
	}
}

// applyPendingUpdate runs before the window is created. On a successful swap
// it exits inside swapExecutableAndRestart; on failure it records why so the
// 检查更新 dialog can show it instead of failing silently.
func applyPendingUpdate() {
	if hasArgFlag(updateFlag) {
		return
	}
	exePath, err := os.Executable()
	if err != nil || isDevExecutable(exePath) {
		return
	}
	metaPath, err := pendingMetaPath()
	if err != nil {
		return
	}
	if _, err := os.Stat(metaPath); os.IsNotExist(err) {
		return
	}
	pending, stagedPath, err := readPendingUpdate()
	if err != nil {
		logUpdateError(fmt.Errorf("pending check failed: %w", err))
		// Only drop a package that is actually broken; a locked file (antivirus,
		// sync client) is worth retrying on the next launch.
		if errors.Is(err, errPendingCorrupt) {
			clearPendingFiles()
		}
		return
	}
	err = swapExecutableAndRestart(pending, stagedPath, nil, true)
	if err == nil || errors.Is(err, errAlreadyUpdated) {
		return
	}
	logUpdateError(fmt.Errorf("startup apply failed: %w", err))
	updater.mu.Lock()
	defer updater.mu.Unlock()
	if errors.Is(err, errRestartRequired) {
		updater.applied = true
		updater.status = UpdateStatus{
			State:           "applied",
			CurrentDisplay:  currentBuild.Display,
			LatestLabel:     pending.Label,
			LatestUpdatedAt: pending.UpdatedAt,
			Notes:           pending.Notes,
			ReleaseURL:      pending.ReleaseURL,
			DownloadURL:     pending.DownloadURL,
			Downloaded:      pending.Size,
			Total:           pending.Size,
			Error:           err.Error(),
		}
		return
	}
	updater.startupErr = "上次启动自动更新失败：" + err.Error()
	updater.status = UpdateStatus{
		State:           "ready",
		CurrentDisplay:  currentBuild.Display,
		LatestLabel:     pending.Label,
		LatestUpdatedAt: pending.UpdatedAt,
		Notes:           pending.Notes,
		ReleaseURL:      pending.ReleaseURL,
		DownloadURL:     pending.DownloadURL,
		Downloaded:      pending.Size,
		Total:           pending.Size,
		Error:           updater.startupErr,
	}
}

func swapExecutableAndRestart(pending *pendingUpdate, stagedPath string, callerWindow any, exitImmediately bool) error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	if isDevExecutable(exePath) {
		return fmt.Errorf("开发调试环境下不执行自替换，请直接通过 build.ps1 构建")
	}
	curInfo, err := os.Stat(exePath)
	if err != nil {
		return err
	}
	if pending.Digest != "" {
		if curHash, herr := fileSHA256(exePath); herr == nil && curHash == pending.Digest {
			clearPendingFiles()
			return errAlreadyUpdated
		}
	} else if pending.Size > 0 && curInfo.Size() == pending.Size {
		clearPendingFiles()
		return errAlreadyUpdated
	}

	const permHint = "（若程序位于 Program Files 或 OneDrive 同步目录，请移至普通文件夹后重试，或点发布页手动下载）"
	newPath := exePath + ".new"
	oldPath := exePath + ".old"
	if err := copyFile(stagedPath, newPath); err != nil {
		_ = os.Remove(newPath)
		return fmt.Errorf("无法写入更新文件%s：%w", permHint, err)
	}
	_ = os.Remove(oldPath)
	if err := os.Rename(exePath, oldPath); err != nil {
		_ = os.Remove(newPath)
		return fmt.Errorf("无法替换当前程序%s：%w", permHint, err)
	}
	if err := os.Rename(newPath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath)
		_ = os.Remove(newPath)
		return fmt.Errorf("无法启用新版本%s：%w", permHint, err)
	}

	clearPendingFiles()

	args := make([]string, 0, len(os.Args)+3)
	rawArgs := os.Args[1:]
	for i := 0; i < len(rawArgs); i++ {
		arg := rawArgs[i]
		if arg == updateFlag {
			continue
		}
		if arg == waitPIDFlag {
			i++
			continue
		}
		if strings.HasPrefix(arg, waitPIDFlag+"=") {
			continue
		}
		args = append(args, arg)
	}
	args = append(args, updateFlag, waitPIDFlag, strconv.Itoa(os.Getpid()))

	cmd := exec.Command(exePath, args...)
	cmd.Dir = filepath.Dir(exePath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%w（自动拉起失败：%v）", errRestartRequired, err)
	}
	if exitImmediately {
		os.Exit(0)
	}
	go func() {
		time.Sleep(150 * time.Millisecond)
		if quitter, ok := any(mygo.App).(interface{ Quit() }); ok {
			quitter.Quit()
		} else if closer, ok := callerWindow.(interface{ Close() }); ok {
			closer.Close()
		}
		time.Sleep(1500 * time.Millisecond)
		os.Exit(0)
	}()
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// windowsProxyForRequest prefers the environment proxy and falls back to the
// Windows system proxy (Clash / v2rayN and friends only set that one).
func windowsProxyForRequest(req *http.Request) (*url.URL, error) {
	if u, err := http.ProxyFromEnvironment(req); err != nil || u != nil {
		return u, err
	}
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return nil, nil
	}
	defer key.Close()

	enabled, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil || enabled == 0 {
		return nil, nil
	}
	server, _, err := key.GetStringValue("ProxyServer")
	if err != nil {
		return nil, nil
	}
	server = strings.TrimSpace(server)
	if server == "" {
		return nil, nil
	}
	if override, _, err := key.GetStringValue("ProxyOverride"); err == nil && shouldBypassProxy(req.URL.Hostname(), override) {
		return nil, nil
	}

	rawURL := pickProxyServer(server, req.URL.Scheme)
	if rawURL == "" {
		return nil, nil
	}
	return url.Parse(rawURL)
}

func shouldBypassProxy(host, override string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" || strings.TrimSpace(override) == "" {
		return false
	}
	for _, entry := range strings.Split(override, ";") {
		p := strings.ToLower(strings.TrimSpace(entry))
		if p == "" {
			continue
		}
		if p == "<local>" && !strings.Contains(host, ".") {
			return true
		}
		if p == host {
			return true
		}
		if strings.HasPrefix(p, "*.") && strings.HasSuffix(host, p[1:]) {
			return true
		}
	}
	return false
}

func pickProxyServer(server, reqScheme string) string {
	ensureScheme := func(addr, defaultScheme string) string {
		addr = strings.TrimSpace(addr)
		if addr == "" {
			return ""
		}
		if strings.Contains(addr, "://") {
			return addr
		}
		return defaultScheme + "://" + addr
	}
	if !strings.Contains(server, "=") {
		return ensureScheme(server, "http")
	}
	byProto := make(map[string]string)
	for _, part := range strings.Split(server, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 {
			byProto[strings.ToLower(strings.TrimSpace(kv[0]))] = strings.TrimSpace(kv[1])
		}
	}
	if strings.EqualFold(reqScheme, "https") {
		if v := byProto["https"]; v != "" {
			return ensureScheme(v, "http")
		}
	}
	if v := byProto["http"]; v != "" {
		return ensureScheme(v, "http")
	}
	if v := byProto["socks"]; v != "" {
		return ensureScheme(v, "socks5")
	}
	return ""
}

func updateHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy: windowsProxyForRequest,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ResponseHeaderTimeout: 15 * time.Second,
		},
		Timeout: timeout,
	}
}

// baseVersion strips the leading v and any -YYYYMMDD / +build suffix, so
// v0.3.3-20261210 compares as 0.3.3.
func baseVersion(tag string) string {
	v := strings.TrimSpace(strings.TrimLeft(tag, "vV"))
	if idx := strings.IndexAny(v, "-+ "); idx >= 0 {
		v = v[:idx]
	}
	return v
}

func compareSemver(a, b string) int {
	parse := func(v string) []int {
		v = baseVersion(v)
		if v == "" {
			return nil
		}
		parts := strings.Split(v, ".")
		nums := make([]int, 0, len(parts))
		for _, p := range parts {
			n, err := strconv.Atoi(p)
			if err != nil {
				return nil
			}
			nums = append(nums, n)
		}
		return nums
	}
	pa, pb := parse(a), parse(b)
	if len(pa) == 0 || len(pb) == 0 {
		return 0
	}
	maxLen := len(pa)
	if len(pb) > maxLen {
		maxLen = len(pb)
	}
	for i := 0; i < maxLen; i++ {
		va, vb := 0, 0
		if i < len(pa) {
			va = pa[i]
		}
		if i < len(pb) {
			vb = pb[i]
		}
		if va < vb {
			return -1
		}
		if va > vb {
			return 1
		}
	}
	return 0
}

func localBuildTime(exePath string) time.Time {
	if currentBuild.BuiltAt != "" {
		if t, err := time.Parse(time.RFC3339, currentBuild.BuiltAt); err == nil {
			return t.UTC()
		}
	}
	if info, err := os.Stat(exePath); err == nil {
		return info.ModTime().UTC()
	}
	return time.Time{}
}

var rollingReleaseTitle = regexp.MustCompile(`^小玉工具箱 (\d+\.\d+\.\d+) · \d{8}$`)

func releaseVersion(rel githubRelease) string {
	if rel.TagName == "rolling" {
		if matches := rollingReleaseTitle.FindStringSubmatch(rel.Name); matches != nil {
			return matches[1]
		}
		return ""
	}
	return baseVersion(rel.TagName)
}

func releaseNotes(rel githubRelease, version string) string {
	if rel.TagName != "rolling" {
		return strings.TrimSpace(rel.Body)
	}
	body := strings.ReplaceAll(rel.Body, "\r\n", "\n")
	_, entry, _ := strings.Cut(body, "\n## "+version+" · ")
	_, notes, _ := strings.Cut(entry, "\n")
	notes, _, _ = strings.Cut(notes, "\n## ")
	return strings.TrimSpace(notes)
}

func formatReleaseLabel(rel githubRelease, asset githubAsset) string {
	ver := releaseVersion(rel)
	if t, err := time.Parse(time.RFC3339, asset.UpdatedAt); err == nil {
		dateStr := t.In(time.Local).Format("20060102")
		if ver != "" {
			return ver + " · " + dateStr
		}
		return dateStr
	}
	if ver != "" {
		return ver
	}
	return rel.Name
}

// pickReleaseAsset accepts the versioned asset names used by the releases
// (KiboBox-v0.3.3-20261210-windows-x64.exe) and prefers the one built for the
// current architecture.
func pickReleaseAsset(assets []githubAsset) (githubAsset, bool) {
	var candidates []githubAsset
	for _, a := range assets {
		lower := strings.ToLower(a.Name)
		if !strings.HasPrefix(lower, "kogyokubox") || !strings.HasSuffix(lower, ".exe") {
			continue
		}
		if strings.Contains(lower, "setup") || strings.Contains(lower, "installer") {
			continue
		}
		candidates = append(candidates, a)
	}
	if len(candidates) == 0 {
		return githubAsset{}, false
	}

	archRank := func(name string) int {
		lower := strings.ToLower(name)
		hints := []string{"windows-x64", "x64", "amd64"}
		if runtime.GOARCH == "arm64" {
			hints = []string{"windows-arm64", "arm64"}
		}
		for i, hint := range hints {
			if strings.Contains(lower, hint) {
				return i
			}
		}
		if strings.EqualFold(name, updateAssetName) {
			return len(hints)
		}
		return len(hints) + 1
	}

	// Architecture first, then newest upload, then biggest file, so the pick
	// never depends on the order GitHub returns assets in.
	sort.Slice(candidates, func(i, j int) bool {
		ri, rj := archRank(candidates[i].Name), archRank(candidates[j].Name)
		if ri != rj {
			return ri < rj
		}
		if candidates[i].UpdatedAt != candidates[j].UpdatedAt {
			return candidates[i].UpdatedAt > candidates[j].UpdatedAt
		}
		return candidates[i].Size > candidates[j].Size
	})
	return candidates[0], true
}

// latest.json 由 build.ps1 生成，随 Release 一起上传。github.com/.../releases/
// latest/download/ 会 302 到 CDN，不占用 api.github.com 每小时 60 次的配额，
// 所以它是主通道；只有拿不到 manifest 时才退回 API。
const latestManifestName = "latest.json"

func latestManifestURL() string {
	return "https://github.com/" + updateRepo + "/releases/latest/download/" + latestManifestName
}

func releaseDownloadURL(assetName string) string {
	return "https://github.com/" + updateRepo + "/releases/latest/download/" + assetName
}

func releasePageURL() string {
	return "https://github.com/" + updateRepo + "/releases/latest"
}

type latestManifest struct {
	Version     string `json:"version"`
	Build       string `json:"build"`
	BuiltAt     string `json:"builtAt"`
	AssetName   string `json:"assetName"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	Notes       string `json:"notes"`
	DownloadURL string `json:"downloadUrl"`
}

// releaseInfo normalises both channels (manifest and API) into one shape.
type releaseInfo struct {
	Version     string
	Label       string
	UpdatedAt   string
	Notes       string
	ReleaseURL  string
	DownloadURL string
	AssetName   string
	Size        int64
	Digest      string
}

func fetchManifest() (releaseInfo, error) {
	client := updateHTTPClient(10 * time.Second)
	req, err := http.NewRequest(http.MethodGet, latestManifestURL(), nil)
	if err != nil {
		return releaseInfo{}, err
	}
	req.Header.Set("User-Agent", "KogyokuBox/"+currentBuild.Version)
	req.Header.Set("Cache-Control", "no-cache")

	resp, err := client.Do(req)
	if err != nil {
		return releaseInfo{}, fmt.Errorf("连接 GitHub 失败，请检查网络或代理")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return releaseInfo{}, fmt.Errorf("latest.json 不可用（HTTP %d）", resp.StatusCode)
	}

	var manifest latestManifest
	if err := json.NewDecoder(resp.Body).Decode(&manifest); err != nil {
		return releaseInfo{}, fmt.Errorf("解析 latest.json 失败")
	}
	if strings.TrimSpace(manifest.Version) == "" {
		return releaseInfo{}, fmt.Errorf("latest.json 缺少版本号")
	}
	assetName := strings.TrimSpace(manifest.AssetName)
	if assetName == "" {
		assetName = updateAssetName
	}
	downloadURL := strings.TrimSpace(manifest.DownloadURL)
	if downloadURL == "" {
		downloadURL = releaseDownloadURL(assetName)
	}
	label := manifest.Version
	if manifest.Build != "" {
		label = manifest.Version + " · " + manifest.Build
	}
	return releaseInfo{
		Version:     manifest.Version,
		Label:       label,
		UpdatedAt:   manifest.BuiltAt,
		Notes:       strings.TrimSpace(manifest.Notes),
		ReleaseURL:  releasePageURL(),
		DownloadURL: downloadURL,
		AssetName:   assetName,
		Size:        manifest.Size,
		Digest:      parseSHA256Digest(manifest.SHA256),
	}, nil
}

func fetchReleaseFromAPI() (releaseInfo, error) {
	rel, asset, err := fetchLatestRelease()
	if err != nil {
		return releaseInfo{}, err
	}
	version := releaseVersion(rel)
	if version == "" {
		return releaseInfo{}, fmt.Errorf("发布页缺少有效版本号")
	}
	return releaseInfo{
		Version:     version,
		Label:       formatReleaseLabel(rel, asset),
		UpdatedAt:   asset.UpdatedAt,
		Notes:       releaseNotes(rel, version),
		ReleaseURL:  rel.HTMLURL,
		DownloadURL: asset.BrowserDownloadURL,
		AssetName:   asset.Name,
		Size:        asset.Size,
		Digest:      parseSHA256Digest(asset.Digest),
	}, nil
}

// fetchRelease prefers latest.json and falls back to the API when the file is
// missing (older releases) or the network fails.
func fetchRelease() (releaseInfo, error) {
	info, err := fetchManifest()
	if err == nil {
		return info, nil
	}
	fromAPI, apiErr := fetchReleaseFromAPI()
	if apiErr == nil {
		return fromAPI, nil
	}
	return releaseInfo{}, fmt.Errorf("%v；备用接口同样失败：%v", err, apiErr)
}

func finishCheck(status UpdateStatus, recordTime bool) UpdateStatus {
	updater.mu.Lock()
	defer updater.mu.Unlock()
	updater.checking = false
	if updater.applied {
		return updater.status
	}
	if recordTime {
		updater.lastChecked = time.Now()
		markChecked(updater.lastChecked)
	}
	if status.State == "ready" && status.Error == "" && updater.startupErr != "" {
		status.Error = updater.startupErr
	}
	if status.State == "up_to_date" {
		updater.startupErr = ""
	}
	updater.status = status
	return status
}

func (UpdateService) Status() UpdateStatus {
	updater.mu.Lock()
	defer updater.mu.Unlock()
	if updater.status.CurrentDisplay == "" {
		updater.status.CurrentDisplay = currentBuild.Display
	}
	return updater.status
}

func (UpdateService) Check(force bool) UpdateStatus {
	updater.mu.Lock()
	if updater.status.CurrentDisplay == "" {
		updater.status.CurrentDisplay = currentBuild.Display
	}
	if updater.applied || updater.applying || updater.checking || updater.downloading {
		s := updater.status
		updater.mu.Unlock()
		return s
	}
	if !force && updater.lastChecked.IsZero() {
		updater.lastChecked = readLastCheck()
	}
	// 自动检查两小时内不重复请求，避免把 GitHub 的匿名配额打光；手动点仍强制检查。
	if !force && !updater.lastChecked.IsZero() && time.Since(updater.lastChecked) < autoCheckTTL {
		s := updater.status
		updater.mu.Unlock()
		return s
	}
	updater.checking = true
	updater.status.State = "checking"
	updater.status.Error = ""
	updater.mu.Unlock()

	rel, err := fetchRelease()
	if err != nil {
		// 失败也记一次时间（内存和落盘都要记），免得这次会话里反复去撞同一个限额。
		if pending, _, perr := readPendingUpdate(); perr == nil {
			return finishCheck(UpdateStatus{
				State:           "ready",
				CurrentDisplay:  currentBuild.Display,
				LatestLabel:     pending.Label,
				LatestUpdatedAt: pending.UpdatedAt,
				Notes:           pending.Notes,
				ReleaseURL:      pending.ReleaseURL,
				DownloadURL:     pending.DownloadURL,
				Downloaded:      pending.Size,
				Total:           pending.Size,
			}, true)
		}
		return finishCheck(UpdateStatus{
			State:          "error",
			CurrentDisplay: currentBuild.Display,
			ReleaseURL:     releasePageURL(),
			Error:          err.Error(),
		}, true)
	}

	exePath, _ := os.Executable()
	var localSize int64
	if info, serr := os.Stat(exePath); serr == nil {
		localSize = info.Size()
	}
	remoteHash := rel.Digest
	localHash := ""
	if remoteHash != "" && exePath != "" {
		localHash, _ = fileSHA256(exePath)
	}

	builtAt := localBuildTime(exePath)
	remoteTime, hasRemoteTime := time.Time{}, false
	if t, terr := time.Parse(time.RFC3339, rel.UpdatedAt); terr == nil {
		remoteTime, hasRemoteTime = t.UTC(), true
	}

	hasUpdate := false
	// 版本号更低时一律不更新：本地自己编译的包即使 builtAt 早于远端资产，
	// 也不能被线上旧版本顶回去。
	cmp := compareSemver(rel.Version, currentBuild.Version)
	switch {
	case cmp < 0:
		hasUpdate = false
	case remoteHash != "" && localHash != "":
		if remoteHash != localHash && (cmp > 0 || !hasRemoteTime || builtAt.IsZero() || remoteTime.After(builtAt)) {
			hasUpdate = true
		}
	case cmp > 0:
		hasUpdate = true
	case rel.Size > 0 && localSize > 0 && rel.Size != localSize:
		if hasRemoteTime && (builtAt.IsZero() || remoteTime.After(builtAt)) {
			hasUpdate = true
		}
	}

	if !hasUpdate {
		clearPendingFiles()
		return finishCheck(UpdateStatus{
			State:           "up_to_date",
			CurrentDisplay:  currentBuild.Display,
			LatestLabel:     rel.Label,
			LatestUpdatedAt: rel.UpdatedAt,
			Notes:           rel.Notes,
			ReleaseURL:      rel.ReleaseURL,
			DownloadURL:     rel.DownloadURL,
		}, true)
	}

	if pending, _, perr := readPendingUpdate(); perr == nil {
		samePending := (remoteHash != "" && pending.Digest == remoteHash) ||
			(remoteHash == "" && pending.Size == rel.Size && pending.UpdatedAt == rel.UpdatedAt)
		if samePending {
			return finishCheck(UpdateStatus{
				State:           "ready",
				CurrentDisplay:  currentBuild.Display,
				LatestLabel:     rel.Label,
				LatestUpdatedAt: rel.UpdatedAt,
				Notes:           rel.Notes,
				ReleaseURL:      rel.ReleaseURL,
				DownloadURL:     rel.DownloadURL,
				Downloaded:      rel.Size,
				Total:           rel.Size,
			}, true)
		}
	}

	updater.mu.Lock()
	updater.checking = false
	updater.downloading = true
	updater.lastChecked = time.Now()
	markChecked(updater.lastChecked)
	updater.status = UpdateStatus{
		State:           "downloading",
		CurrentDisplay:  currentBuild.Display,
		LatestLabel:     rel.Label,
		LatestUpdatedAt: rel.UpdatedAt,
		Notes:           rel.Notes,
		ReleaseURL:      rel.ReleaseURL,
		DownloadURL:     rel.DownloadURL,
		Downloaded:      0,
		Total:           rel.Size,
	}
	s := updater.status
	updater.mu.Unlock()

	go downloadUpdateAsset(rel, remoteHash)
	return s
}

func (UpdateService) ApplyNow(ctx context.Context) error {
	updater.mu.Lock()
	if updater.applied || updater.applying {
		updater.mu.Unlock()
		return errRestartRequired
	}
	updater.applying = true
	updater.mu.Unlock()

	pending, stagedPath, err := readPendingUpdate()
	if err != nil {
		updater.mu.Lock()
		updater.applying = false
		updater.mu.Unlock()
		return fmt.Errorf("还没有就绪的更新包，请先检查更新")
	}
	err = swapExecutableAndRestart(pending, stagedPath, mygo.CallerWindow(ctx), false)
	if err == nil {
		// swapExecutableAndRestart 成功后会在 150ms–1650ms 后异步退出；
		// 这段时间内再次点击也可能进入这里，必须立刻标记为已应用。
		updater.mu.Lock()
		updater.applied = true
		updater.applying = false
		updater.mu.Unlock()
		return nil
	}
	if errors.Is(err, errAlreadyUpdated) {
		updater.mu.Lock()
		updater.applying = false
		updater.startupErr = ""
		updater.status.State = "up_to_date"
		updater.status.Error = ""
		updater.mu.Unlock()
		return errAlreadyUpdated
	}
	if errors.Is(err, errRestartRequired) {
		logUpdateError(err)
		updater.mu.Lock()
		updater.applying = false
		updater.applied = true
		updater.startupErr = ""
		updater.status.State = "applied"
		updater.status.Error = err.Error()
		updater.mu.Unlock()
		return err
	}
	logUpdateError(err)
	updater.mu.Lock()
	updater.applying = false
	updater.mu.Unlock()
	return err
}

// rateLimitError turns GitHub's 403 into something actionable: the anonymous
// quota is 60 requests per hour per IP, and X-RateLimit-Reset says when it is
// back. Telling the user "请稍后再试" without a number is useless.
func rateLimitError(resp *http.Response) error {
	if resp.Header.Get("X-RateLimit-Remaining") == "0" {
		if ts, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil && ts > 0 {
			if wait := time.Until(time.Unix(ts, 0)); wait > 0 {
				return fmt.Errorf("GitHub 接口限额已用完（每小时 60 次），约 %d 分钟后恢复", int(wait.Minutes())+1)
			}
		}
		return fmt.Errorf("GitHub 接口限额已用完（每小时 60 次），请稍后再试")
	}
	return fmt.Errorf("GitHub API 请求受限，请稍后再试")
}

func fetchLatestRelease() (githubRelease, githubAsset, error) {
	client := updateHTTPClient(10 * time.Second)
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/"+updateRepo+"/releases/latest", nil)
	if err != nil {
		return githubRelease{}, githubAsset{}, err
	}
	req.Header.Set("User-Agent", "KogyokuBox/"+currentBuild.Version)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return githubRelease{}, githubAsset{}, fmt.Errorf("连接 GitHub 失败，请检查网络或代理")
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return githubRelease{}, githubAsset{}, rateLimitError(resp)
	}
	if resp.StatusCode != http.StatusOK {
		return githubRelease{}, githubAsset{}, fmt.Errorf("检查更新失败（HTTP %d）", resp.StatusCode)
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return githubRelease{}, githubAsset{}, fmt.Errorf("解析更新信息失败")
	}
	if asset, ok := pickReleaseAsset(rel.Assets); ok {
		return rel, asset, nil
	}
	return githubRelease{}, githubAsset{}, fmt.Errorf("最新发布页未找到 Windows 可执行文件")
}

func downloadUpdateAsset(rel releaseInfo, expectedHash string) {
	fail := func(msg string) {
		updater.mu.Lock()
		updater.downloading = false
		updater.status.State = "error"
		updater.status.Error = msg
		updater.mu.Unlock()
	}

	dir, err := updateDir()
	if err != nil {
		fail(err.Error())
		return
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		fail("无法创建更新缓存目录")
		return
	}
	stagedPath, _ := stagedExePath()
	partPath := stagedPath + ".part"

	client := updateHTTPClient(10 * time.Minute)
	req, err := http.NewRequest(http.MethodGet, rel.DownloadURL, nil)
	if err != nil {
		fail("创建下载请求失败")
		return
	}
	req.Header.Set("User-Agent", "KogyokuBox/"+currentBuild.Version)

	resp, err := client.Do(req)
	if err != nil {
		fail("下载更新包失败，请检查网络或代理")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fail(fmt.Sprintf("下载更新包失败（HTTP %d）", resp.StatusCode))
		return
	}

	out, err := os.OpenFile(partPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		fail("无法写入临时更新文件")
		return
	}

	hasher := sha256.New()
	writer := io.MultiWriter(out, hasher)
	buf := make([]byte, 32*1024)
	var written int64
	var lastReport time.Time
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := writer.Write(buf[:n]); werr != nil {
				out.Close()
				_ = os.Remove(partPath)
				fail("写入更新文件时出错")
				return
			}
			written += int64(n)
			if time.Since(lastReport) > 120*time.Millisecond {
				lastReport = time.Now()
				updater.mu.Lock()
				updater.status.Downloaded = written
				updater.mu.Unlock()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			_ = os.Remove(partPath)
			fail("下载中断，请重试")
			return
		}
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(partPath)
		fail("保存更新文件失败")
		return
	}

	actualHash := hex.EncodeToString(hasher.Sum(nil))
	if rel.Size > 0 && written != rel.Size {
		_ = os.Remove(partPath)
		fail("更新包大小校验未通过，请重试")
		return
	}
	if expectedHash != "" && actualHash != expectedHash {
		_ = os.Remove(partPath)
		fail("更新包 SHA-256 校验未通过，请重试")
		return
	}
	if ok, err := isWindowsExecutable(partPath); err != nil || !ok {
		_ = os.Remove(partPath)
		fail("下载内容不是有效的程序文件")
		return
	}

	_ = os.Remove(stagedPath)
	if err := os.Rename(partPath, stagedPath); err != nil {
		_ = os.Remove(partPath)
		fail("保存更新包失败")
		return
	}

	metaPath, _ := pendingMetaPath()
	meta := pendingUpdate{
		TagName:     rel.Version,
		Label:       rel.Label,
		UpdatedAt:   rel.UpdatedAt,
		Size:        written,
		Digest:      actualHash,
		Notes:       rel.Notes,
		ReleaseURL:  rel.ReleaseURL,
		DownloadURL: rel.DownloadURL,
	}
	payload, _ := json.Marshal(meta)
	tmpMeta := metaPath + ".tmp"
	if err := os.WriteFile(tmpMeta, payload, 0600); err != nil || os.Rename(tmpMeta, metaPath) != nil {
		_ = os.Remove(tmpMeta)
		fail("写入更新记录失败")
		return
	}

	updater.mu.Lock()
	updater.downloading = false
	updater.startupErr = ""
	updater.status.State = "ready"
	updater.status.Downloaded = written
	updater.status.Total = written
	updater.status.Error = ""
	updater.mu.Unlock()
}
