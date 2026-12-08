package app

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
	"strings"
	"syscall"
	"time"
)

// release.json 走 releases/latest/download，302 到 CDN，不占 api.github.com 的配额。
const petPluginReleaseURL = "https://github.com/kato-megumi-0923/KogyokuBox-PetPlugin/releases/latest/download/release.json"

var errPetPluginWaitingRuntime = errors.New("等待游戏采集组件连接")

const (
	petPluginProtocol = 1
	petPluginEntry    = "KogyokuPetPlugin.exe"
	petPluginMaxZip   = 48 << 20
	petPluginMaxExe   = 96 << 20
)

type petPluginManifest struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	Protocol int    `json:"protocol_version"`
	Entry    string `json:"entry"`
}

type petPluginRelease struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

func petPluginPackageDir(root, digest string) (string, error) {
	data, err := hex.DecodeString(digest)
	if root == "" || err != nil || len(data) != sha256.Size {
		return "", fmt.Errorf("插件安装位置无效")
	}
	return filepath.Join(root, "plugins", "pets", strings.ToLower(digest)), nil
}

func parsePetPluginManifest(raw []byte) (petPluginManifest, error) {
	var manifest petPluginManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return manifest, fmt.Errorf("插件清单无效：%w", err)
	}
	if manifest.ID != "kogyoku.pets" || manifest.Protocol != petPluginProtocol ||
		manifest.Entry != petPluginEntry || strings.TrimSpace(manifest.Version) == "" {
		return manifest, fmt.Errorf("插件清单或协议版本不兼容")
	}
	return manifest, nil
}

func installedPetPlugin(root, digest string) (petPluginManifest, string, error) {
	dir, err := petPluginPackageDir(root, digest)
	if err != nil {
		return petPluginManifest{}, "", err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return petPluginManifest{}, "", err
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

func downloadPetPlugin(client *http.Client, releaseURL, root string) (string, error) {
	raw, err := fetchPetPluginBytes(client, releaseURL, 32<<10)
	if err != nil {
		return "", err
	}
	var release petPluginRelease
	if err := json.Unmarshal(raw, &release); err != nil {
		return "", fmt.Errorf("插件发布清单无效：%w", err)
	}
	dest, err := petPluginPackageDir(root, release.SHA256)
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
	if _, _, err := installedPetPlugin(root, digest); err == nil {
		return digest, nil
	}
	if err := installPetPluginZip(raw, dest); err != nil {
		return "", err
	}
	return digest, nil
}

func installPetPluginZip(raw []byte, dest string) error {
	bundle, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return fmt.Errorf("插件压缩包无效：%w", err)
	}
	if len(bundle.File) != 2 {
		return fmt.Errorf("插件包必须包含清单和入口文件")
	}
	limits := map[string]int64{"manifest.json": 16 << 10, petPluginEntry: petPluginMaxExe}
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for _, entry := range bundle.File {
		limit := limits[entry.Name]
		if limit == 0 || !entry.Mode().IsRegular() || entry.UncompressedSize64 > uint64(limit) {
			return fmt.Errorf("插件包含有无效文件")
		}
		delete(limits, entry.Name)
		in, err := entry.Open()
		if err != nil {
			return err
		}
		payload, err := readPetPluginBytes(in, limit)
		in.Close()
		if err != nil {
			return err
		}
		if entry.Name == "manifest.json" {
			if _, err := parsePetPluginManifest(payload); err != nil {
				return err
			}
		} else {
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
		}
		if err := os.WriteFile(filepath.Join(stage, entry.Name), payload, 0700); err != nil {
			return err
		}
	}
	return os.Rename(stage, dest)
}

func readPetPluginSnapshot(entry string) (*nativePetExport, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, entry)
	cmd.Dir = filepath.Dir(entry)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stdin = strings.NewReader("{\"protocol_version\":1,\"command\":\"read_pets\"}\n")
	cmd.WaitDelay = time.Second
	var out petPluginOutput
	cmd.Stdout = &out
	waitErr := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("插件读取超时")
	}
	if waitErr != nil {
		return nil, waitErr
	}
	var response struct {
		Protocol int             `json:"protocol_version"`
		Pets     json.RawMessage `json:"pets_export"`
		Error    string          `json:"error"`
		State    string          `json:"state"`
	}
	if err := json.Unmarshal(out.Bytes(), &response); err != nil || response.Protocol != petPluginProtocol {
		return nil, fmt.Errorf("插件响应无效或协议版本不兼容")
	}
	if response.State == "waiting_runtime" {
		return nil, errPetPluginWaitingRuntime
	}
	if response.Error != "" {
		return nil, fmt.Errorf("插件读取失败：%s", response.Error)
	}
	if len(response.Pets) == 0 || response.Pets[0] != '{' {
		return nil, fmt.Errorf("插件没有返回奇波快照")
	}
	return parseNativePetsRaw(response.Pets)
}

type petPluginOutput struct{ bytes.Buffer }

func (out *petPluginOutput) Write(data []byte) (int, error) {
	if len(data) > (16<<20)-out.Len() {
		return 0, fmt.Errorf("插件响应超过大小限制")
	}
	return out.Buffer.Write(data)
}
