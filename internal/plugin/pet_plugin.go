package plugin

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"kogyokubox/internal/config"
	"kogyokubox/internal/data"
)

// release.json 走 releases/latest/download，302 到 CDN，不占 api.github.com 的配额。
const PetPluginReleaseURL = "https://github.com/kato-megumi-0923/KogyokuBox-Plugin/releases/latest/download/release.json"

var ErrPetPluginWaitingRuntime = errors.New("等待游戏采集组件连接")

const (
	petPluginProtocol = 1
	PetPluginEntry    = "KogyokuPetPlugin.exe"
	petPluginMaxZip   = 48 << 20
	petPluginMaxExe   = 96 << 20
	petPluginMaxTree  = 32 << 20
)

// 插件包除清单和 EXE 外还带一份游戏侧运行时：宿主、xinput 代理、启动脚本和采集模组。
// 只允许这些固定路径，避免压缩包里出现任意文件。
var petPluginRuntimeFiles = map[string]int64{
	"runtime/AzurLuaHost.dll":                         32 << 20,
	"runtime/xinput1_4.dll":                           8 << 20,
	"runtime/runtime/bootstrap.lua":                   1 << 20,
	"runtime/enabled.ini":                             4 << 10,
	"runtime/loader.ini":                              4 << 10,
	"runtime/mods/kogyoku.petbridge/mod.ini":          4 << 10,
	"runtime/mods/kogyoku.petbridge/mod.lua":          1 << 20,
	"runtime/mods/kogyoku.petbridge/dispatch.lua":     1 << 20,
	"runtime/mods/kogyoku.petbridge/collector.lua":    1 << 20,
	"runtime/mods/kogyoku.petbridge/stages.lua":       4 << 20,
	"runtime/mods/kogyoku.petbridge/stages_items.lua": 4 << 20,
	"runtime/mods/kibo.hudrange/main.lua":             1 << 20,
	"runtime/mods/kibo.hudrange/mod.ini":              4 << 10,
	"runtime/mods/kibo.hudrange/config.ui.json":       16 << 10,
	"runtime/mods/kibo.hudrange/README.md":            32 << 10,
	"runtime/mods/kibo.aoi/main.lua":                  1 << 20,
	"runtime/mods/kibo.aoi/mod.ini":                   4 << 10,
	"runtime/mods/kibo.aoi/config.ui.json":            16 << 10,
	"runtime/mods/kibo.aoi/README.md":                 32 << 10,
}

var petPluginRequiredFiles = []string{
	"manifest.json",
	PetPluginEntry,
	"runtime/AzurLuaHost.dll",
	"runtime/xinput1_4.dll",
	"runtime/runtime/bootstrap.lua",
	"runtime/mods/kogyoku.petbridge/mod.lua",
}

type PetPluginManifest struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	Protocol int    `json:"protocol_version"`
	Entry    string `json:"entry"`
}

type PetPluginRelease struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// PetPluginPackageDir 是插件唯一的“在役”目录：固定路径，游戏侧注入与采集桥都指向它。
// 包仍按 sha256 校验，但不再按哈希分目录，这样更新模组后游戏里停用/启用一次就能重载。
func PetPluginPackageDir(root, digest string) (string, error) {
	data, err := hex.DecodeString(digest)
	if root == "" || err != nil || len(data) != sha256.Size {
		return "", fmt.Errorf("插件安装位置无效")
	}
	return filepath.Join(root, "plugins", "pets", "live"), nil
}

// PetPluginLegacyDir 是旧版按哈希分目录的安装位置，只用于迁移。
func PetPluginLegacyDir(root, digest string) (string, error) {
	data, err := hex.DecodeString(digest)
	if root == "" || err != nil || len(data) != sha256.Size {
		return "", fmt.Errorf("插件安装位置无效")
	}
	return filepath.Join(root, "plugins", "pets", strings.ToLower(digest)), nil
}

func parsePetPluginManifest(raw []byte) (PetPluginManifest, error) {
	var manifest PetPluginManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return manifest, fmt.Errorf("插件清单无效：%w", err)
	}
	if manifest.ID != "kogyoku.pets" || manifest.Protocol != petPluginProtocol ||
		manifest.Entry != PetPluginEntry || strings.TrimSpace(manifest.Version) == "" {
		return manifest, fmt.Errorf("插件清单或协议版本不兼容")
	}
	return manifest, nil
}

func InstalledPetPlugin(root, digest string) (PetPluginManifest, string, error) {
	dir, err := PetPluginPackageDir(root, digest)
	if err != nil {
		return PetPluginManifest{}, "", err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return PetPluginManifest{}, "", err
	}
	manifest, err := parsePetPluginManifest(raw)
	if err != nil {
		return manifest, "", err
	}
	entry := filepath.Join(dir, manifest.Entry)
	info, err := os.Stat(entry)
	if err != nil || !info.Mode().IsRegular() {
		return manifest, "", fmt.Errorf("插件可执行文件缺失")
	}
	return manifest, entry, nil
}

func readPetPluginBytes(r io.Reader, limit int64) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, fmt.Errorf("插件数据超过大小限制")
	}
	return raw, nil
}

func fetchPetPluginBytes(client *http.Client, location string, limit int64) ([]byte, error) {
	addr, err := url.Parse(location)
	if err != nil || addr.Scheme != "https" || addr.Host == "" || addr.User != nil {
		return nil, fmt.Errorf("插件下载地址无效")
	}
	response, err := client.Get(location)
	if err != nil {
		return nil, fmt.Errorf("下载失败：%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Request.URL.Scheme != "https" {
		return nil, fmt.Errorf("无法下载插件（HTTP %d）", response.StatusCode)
	}
	return readPetPluginBytes(response.Body, limit)
}

func withCacheBust(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	query := parsed.Query()
	query.Set("cb", strconv.FormatInt(time.Now().Unix(), 10))
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func DownloadPetPlugin(client *http.Client, releaseURL, root string) (string, error) {
	// releases/latest/download 走 CDN，刚发完版会短暂命旧缓存；带一个时间戳绕开。
	raw, err := fetchPetPluginBytes(client, withCacheBust(releaseURL), 32<<10)
	if err != nil {
		return "", err
	}
	var release PetPluginRelease
	if err := json.Unmarshal(raw, &release); err != nil {
		return "", fmt.Errorf("插件发布清单无效：%w", err)
	}
	dest, err := PetPluginPackageDir(root, release.SHA256)
	if err != nil {
		return "", err
	}
	raw, err = fetchPetPluginBytes(client, release.URL, petPluginMaxZip)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])
	if !strings.EqualFold(digest, release.SHA256) {
		return "", fmt.Errorf("插件包校验失败")
	}
	if _, _, err := InstalledPetPlugin(root, digest); err == nil {
		// 固定目录不区分哈希，用包内记录的摘要判断这一版是否已经装过。
		if raw, readErr := os.ReadFile(filepath.Join(dest, ".digest")); readErr == nil &&
			strings.EqualFold(strings.TrimSpace(string(raw)), digest) {
			return digest, nil
		}
	}
	if err := InstallPetPluginZip(raw, dest); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dest, ".digest"), []byte(digest), 0600); err != nil {
		return "", err
	}
	return digest, nil
}

// InstallPetPluginLocalZip 从本地 zip 安装包安装或更新插件，走与在线下载一致的校验与合并流程。
func InstallPetPluginLocalZip(zipPath, root string) (string, error) {
	if strings.TrimSpace(zipPath) == "" {
		return "", fmt.Errorf("未选择插件安装包")
	}
	file, err := os.Open(zipPath)
	if err != nil {
		return "", fmt.Errorf("无法读取插件包：%w", err)
	}
	defer file.Close()

	raw, err := readPetPluginBytes(file, petPluginMaxZip)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])
	dest, err := PetPluginPackageDir(root, digest)
	if err != nil {
		return "", err
	}
	if err := InstallPetPluginZip(raw, dest); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dest, ".digest"), []byte(digest), 0600); err != nil {
		return "", err
	}
	return digest, nil
}

func InstallPetPluginZip(raw []byte, dest string) error {
	bundle, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return fmt.Errorf("插件压缩包无效：%w", err)
	}
	limits := map[string]int64{"manifest.json": 16 << 10, PetPluginEntry: petPluginMaxExe}
	for name, limit := range petPluginRuntimeFiles {
		limits[name] = limit
	}
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	seen := map[string]bool{}
	var total int64
	for _, entry := range bundle.File {
		// 有些打包器（如旧版 Compress-Archive）用反斜杠分隔，先统一成 / 再比对白名单。
		name := strings.ReplaceAll(entry.Name, "\\", "/")
		if entry.Mode().IsDir() || strings.HasSuffix(name, "/") {
			continue
		}
		limit := limits[name]
		if limit == 0 || !entry.Mode().IsRegular() || seen[name] {
			return fmt.Errorf("插件包含有无效文件")
		}
		if entry.UncompressedSize64 > uint64(limit) {
			return fmt.Errorf("插件包含有无效文件")
		}
		total += int64(entry.UncompressedSize64)
		if total > petPluginMaxTree {
			return fmt.Errorf("插件包超过大小限制")
		}
		seen[name] = true
		in, err := entry.Open()
		if err != nil {
			return err
		}
		payload, err := readPetPluginBytes(in, limit)
		in.Close()
		if err != nil {
			return err
		}
		switch {
		case name == "manifest.json":
			if _, err := parsePetPluginManifest(payload); err != nil {
				return err
			}
		case strings.HasSuffix(name, ".dll"):
			if err := checkPluginBinary(payload); err != nil {
				return err
			}
		}
		target := filepath.Join(stage, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(target, payload, 0700); err != nil {
			return err
		}
	}
	for _, name := range petPluginRequiredFiles {
		if !seen[name] {
			return fmt.Errorf("插件包缺少 %s", name)
		}
	}
	return MergePetPluginTree(stage, dest)
}

// MergePetPluginTree 把新包合并进在役目录，保留 enabled.ini 这类用户配置。
// 只覆盖有变化的文件；被游戏占用的运行时文件给出可读错误，模组脚本仍能更新。
func MergePetPluginTree(stage, dest string) error {
	if _, err := os.Stat(dest); os.IsNotExist(err) {
		return os.Rename(stage, dest)
	}
	if err := filepath.Walk(stage, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(stage, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if same, err := sameFileContent(path, target); err == nil && same {
			return nil
		}
		payload, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		tmp := target + ".new"
		if err := os.WriteFile(tmp, payload, 0700); err != nil {
			return err
		}
		if err := os.Rename(tmp, target); err != nil {
			_ = os.Remove(tmp)
			if isFileLocked(err) {
				return fmt.Errorf("游戏正在占用 %s，关掉游戏后再更新", filepath.ToSlash(rel))
			}
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	// 新包里删掉的模组要从在役目录清掉，否则宿主下次扫目录还会把它加载起来。
	return prunePetPluginMods(stage, dest)
}

func prunePetPluginMods(stage, dest string) error {
	keep := map[string]bool{}
	entries, err := os.ReadDir(filepath.Join(stage, "runtime", "mods"))
	if err != nil {
		return nil
	}
	for _, entry := range entries {
		keep[strings.ToLower(entry.Name())] = true
	}
	liveMods := filepath.Join(dest, "runtime", "mods")
	liveEntries, err := os.ReadDir(liveMods)
	if err != nil {
		return nil
	}
	for _, entry := range liveEntries {
		if keep[strings.ToLower(entry.Name())] {
			continue
		}
		if err := os.RemoveAll(filepath.Join(liveMods, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func sameFileContent(left, right string) (bool, error) {
	a, err := os.ReadFile(left)
	if err != nil {
		return false, err
	}
	b, err := os.ReadFile(right)
	if err != nil {
		return false, err
	}
	return bytes.Equal(a, b), nil
}

func isFileLocked(err error) bool {
	if errors.Is(err, syscall.Errno(32)) || errors.Is(err, syscall.Errno(5)) {
		return true
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "being used by another process") || strings.Contains(text, "另一个程序正在使用")
}

// checkPluginBinary 确认包里的 DLL 与本机架构一致。
func checkPluginBinary(payload []byte) error {
	exe, err := pe.NewFile(bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("插件入口不是有效的 Windows 程序")
	}
	machine := exe.Machine
	exe.Close()
	want := map[string]uint16{"amd64": pe.IMAGE_FILE_MACHINE_AMD64, "arm64": pe.IMAGE_FILE_MACHINE_ARM64, "386": pe.IMAGE_FILE_MACHINE_I386}
	if machine != want[runtime.GOARCH] {
		return fmt.Errorf("插件与当前系统架构不兼容")
	}
	return nil
}

// PetPluginSnapshot 是插件一次刷新带回的全部数据：奇波与家园/道具。
type PetPluginSnapshot struct {
	Pets      *data.NativePetExport
	Inventory *data.NativeInventory
	// 原始载荷保留下来，写缓存时原样落盘，重启后按同一套解析读回。
	PetsRaw      json.RawMessage
	InventoryRaw json.RawMessage
}

func ReadPetPluginSnapshot(entry string) (*PetPluginSnapshot, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, entry)
	cmd.Dir = filepath.Dir(entry)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stdin = strings.NewReader("{\"protocol_version\":1,\"command\":\"read_pets\"}\n")
	cmd.WaitDelay = time.Second
	var out PetPluginOutput
	cmd.Stdout = &out
	waitErr := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("插件读取超时")
	}
	if waitErr != nil {
		return nil, waitErr
	}
	var response struct {
		Protocol  int             `json:"protocol_version"`
		Pets      json.RawMessage `json:"pets_export"`
		Inventory json.RawMessage `json:"inventory"`
		Error     string          `json:"error"`
		State     string          `json:"state"`
	}
	if err := json.Unmarshal(out.Bytes(), &response); err != nil || response.Protocol != petPluginProtocol {
		return nil, fmt.Errorf("插件响应无效或协议版本不兼容")
	}
	if response.State == "waiting_runtime" {
		return nil, ErrPetPluginWaitingRuntime
	}
	if response.Error != "" {
		return nil, fmt.Errorf("插件读取失败：%s", response.Error)
	}
	if len(response.Pets) == 0 || response.Pets[0] != '{' {
		return nil, fmt.Errorf("插件没有返回奇波快照")
	}
	pets, err := data.ParseNativePetsRaw(response.Pets)
	if err != nil {
		return nil, err
	}
	snapshot := &PetPluginSnapshot{Pets: pets, PetsRaw: response.Pets}
	// 家园/道具是附带载荷：解析失败不影响奇波刷新。
	if len(response.Inventory) > 0 && response.Inventory[0] == '{' {
		if inventory, invErr := data.ParseNativeInventoryRaw(response.Inventory); invErr == nil {
			snapshot.Inventory = inventory
			snapshot.InventoryRaw = response.Inventory
		}
	}
	return snapshot, nil
}

// petPluginCachePath 是上次成功采集的快照，小玉重启后先用它，避免退回更旧的本地 JSON。
func petPluginCachePath() (string, error) {
	root := config.ConfigRoot()
	if root == "" {
		return "", errors.New("无法定位本机数据目录")
	}
	return filepath.Join(root, "plugins", "pets", "snapshot.json"), nil
}

type petPluginCacheFile struct {
	SavedAt   string          `json:"saved_at"`
	Pets      json.RawMessage `json:"pets_export"`
	Inventory json.RawMessage `json:"inventory,omitempty"`
}

func WritePetPluginCache(snapshot *PetPluginSnapshot, savedAt time.Time) error {
	path, err := petPluginCachePath()
	if err != nil {
		return err
	}
	if len(snapshot.PetsRaw) == 0 {
		return errors.New("快照为空")
	}
	payload, err := json.Marshal(petPluginCacheFile{
		SavedAt:   savedAt.Format(time.RFC3339),
		Pets:      snapshot.PetsRaw,
		Inventory: snapshot.InventoryRaw,
	})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, payload, 0600)
}

// ReadPetPluginCache 读取上次的插件快照；文件不存在或内容失效时返回 false。
func ReadPetPluginCache() (*PetPluginSnapshot, time.Time, bool) {
	path, err := petPluginCachePath()
	if err != nil {
		return nil, time.Time{}, false
	}
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) > 32<<20 {
		return nil, time.Time{}, false
	}
	var file petPluginCacheFile
	if json.Unmarshal(raw, &file) != nil || len(file.Pets) == 0 || file.Pets[0] != '{' {
		return nil, time.Time{}, false
	}
	pets, err := data.ParseNativePetsRaw(file.Pets)
	if err != nil {
		return nil, time.Time{}, false
	}
	snapshot := &PetPluginSnapshot{Pets: pets, PetsRaw: file.Pets}
	if len(file.Inventory) > 0 && file.Inventory[0] == '{' {
		if inventory, invErr := data.ParseNativeInventoryRaw(file.Inventory); invErr == nil {
			snapshot.Inventory = inventory
			snapshot.InventoryRaw = file.Inventory
		}
	}
	savedAt, _ := time.Parse(time.RFC3339, file.SavedAt)
	return snapshot, savedAt, true
}

type PetPluginOutput struct{ bytes.Buffer }

func (out *PetPluginOutput) Write(data []byte) (int, error) {
	if len(data) > (16<<20)-out.Len() {
		return 0, fmt.Errorf("插件响应超过大小限制")
	}
	return out.Buffer.Write(data)
}
