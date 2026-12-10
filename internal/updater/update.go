package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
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
	currentBuild       BuildInfo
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

// WaitForParentExit waits up to 10s for the process that triggered the
// restart, so the new build does not fight over the WebView2 directory or the
// .old executable.
func WaitForParentExit() {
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

// CleanupOldExecutable removes the .old left by the previous swap. It runs
// only after the window is up, so a build that crashes on start still has the
// previous executable available for a manual rollback.
func CleanupOldExecutable() {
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

// CleanupStalePartFile drops a half-downloaded package left by a previous run.
func CleanupStalePartFile() {
	if p, err := stagedExePath(); err == nil {
		_ = os.Remove(p + ".part")
	}
}

// ApplyPendingUpdate runs before the window is created. On a successful swap
// it exits inside swapExecutableAndRestart; on failure it records why so the
// 检查更新 dialog can show it instead of failing silently.
func ApplyPendingUpdate() {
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
