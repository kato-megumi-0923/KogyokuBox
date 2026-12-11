package app

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPetPluginDownloadAndActivation(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	fixture := t.TempDir()
	source := filepath.Join(fixture, "main.go")
	exe := filepath.Join(fixture, petPluginEntry)
	if err := os.WriteFile(source, []byte(`package main
import ("encoding/json"; "fmt"; "os")
func main() {
	var request map[string]any
	if json.NewDecoder(os.Stdin).Decode(&request) != nil || request["protocol_version"] != float64(1) || request["command"] != "read_pets" {
		os.Exit(1)
	}
	if os.Getenv("KOGYOKU_PET_PLUGIN_WAITING_TEST") == "1" {
		fmt.Println("{\"protocol_version\":1,\"state\":\"waiting_runtime\",\"error\":\"waiting\"}")
		return
	}
	fmt.Println("{\"protocol_version\":1,\"pets_export\":{\"total_pets\":1,\"pets\":[{\"guid\":\"fixture\",\"pet_id\":1}]},\"inventory\":{\"player_name\":\"fixture\",\"home_lv\":9,\"item_count\":1,\"items\":[{\"id\":1,\"name\":\"wood\",\"count\":5,\"bag_count\":5}],\"farmlands\":{\"normal\":3,\"fertile\":1}}}")
}
`), 0600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("go", "build", "-o", exe, source).CombinedOutput(); err != nil {
		t.Fatalf("build fixture: %v: %s", err, output)
	}
	entry, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	var buffer bytes.Buffer
	bundle := zip.NewWriter(&buffer)
	dll := minimalPEImage()
	for name, payload := range map[string][]byte{
		"manifest.json":                                []byte(`{"id":"kogyoku.pets","version":"0.1.0","protocol_version":1,"entry":"KogyokuPetPlugin.exe"}`),
		petPluginEntry:                                 entry,
		"runtime/AzurLuaHost.dll":                      dll,
		"runtime/xinput1_4.dll":                        dll,
		"runtime/runtime/bootstrap.lua":                []byte("-- fixture\n"),
		"runtime/enabled.ini":                          []byte("[mods]\r\nkogyoku.petbridge=1\r\n"),
		"runtime/loader.ini":                           []byte("[loader]\r\ngraphics_library=\r\n"),
		"runtime/mods/kogyoku.petbridge/mod.ini":       []byte("[mod]\r\nid=kogyoku.petbridge\r\n"),
		"runtime/mods/kogyoku.petbridge/mod.lua":       []byte("return {}\n"),
		"runtime/mods/kogyoku.petbridge/dispatch.lua":  []byte("return {}\n"),
		"runtime/mods/kogyoku.petbridge/collector.lua": []byte("return {}\n"),
		"runtime/mods/kogyoku.petbridge/stages.lua":    []byte("return {}\n"),
	} {
		file, err := bundle.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := bundle.Close(); err != nil {
		t.Fatal(err)
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(buffer.Bytes()))
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/release.json":
			json.NewEncoder(w).Encode(petPluginRelease{URL: "https://" + r.Host + "/plugin.zip", SHA256: hash})
		case "/plugin.zip":
			w.Write(buffer.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	digest, err := downloadPetPlugin(server.Client(), server.URL+"/release.json", configRoot())
	if err != nil || digest != hash {
		t.Fatalf("download plugin: digest = %q, err = %v", digest, err)
	}
	app := newNativeApp(buildInfo{}, false)
	tester := ui.NewTester(func() {
		ui.Dynamic(func() {
			_ = app.rev.Get()
			app.settingsPluginsPage()
		})
	}, 800, 400)
	tester.Frame()
	if !tester.HasExactText("安装") || tester.HasExactText("启用") {
		t.Fatal("missing plugin should offer installation only")
	}
	if !app.savePetPlugin(digest, false) {
		t.Fatal("could not save installation")
	}
	tester.Frame()
	if !tester.HasExactText("启用") || tester.HasExactText("停用") {
		t.Fatal("installed plugin should start disabled")
	}
	if err := tester.Click("启用"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("停用") {
		t.Fatal("enabled plugin should offer deactivation")
	}
	saved, err := (SettingsService{}).Load()
	if err != nil || saved.PetPluginPackage != digest || !saved.PetPluginEnabled {
		t.Fatalf("activation did not persist: enabled = %t, err = %v", saved.PetPluginEnabled, err)
	}
	_, installedEntry, err := installedPetPlugin(configRoot(), digest)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := readPetPluginSnapshot(installedEntry)
	if err != nil || snapshot.Pets == nil || snapshot.Pets.TotalPets != 1 || len(snapshot.Pets.Pets) != 1 {
		t.Fatalf("read fixture snapshot: %+v, err = %v", snapshot, err)
	}
	if snapshot.Inventory == nil || snapshot.Inventory.HomeLV != 9 || len(snapshot.Inventory.Items) != 1 ||
		snapshot.Inventory.Farmlands == nil || snapshot.Inventory.Farmlands.Fertile != 1 {
		t.Fatalf("inventory not parsed: %+v", snapshot.Inventory)
	}
	t.Setenv("KOGYOKU_PET_PLUGIN_WAITING_TEST", "1")
	if _, err := readPetPluginSnapshot(installedEntry); !errors.Is(err, errPetPluginWaitingRuntime) {
		t.Fatalf("expected waiting-runtime status, got %v", err)
	}
	if err := tester.Click("卸载"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if app.settings.PetPluginEnabled || app.settings.PetPluginPackage != "" || !tester.HasExactText("安装") {
		t.Fatal("uninstall did not restore the uninstalled state")
	}
	if _, err := os.Stat(installedEntry); !os.IsNotExist(err) {
		t.Fatalf("uninstall left the plugin executable: %v", err)
	}
}

// minimalPEImage 构造一个能被 debug/pe 识别的空 PE64，用于填充 DLL 条目。
func minimalPEImage() []byte {
	var buffer bytes.Buffer
	dos := make([]byte, 0x40)
	copy(dos, "MZ")
	binary.LittleEndian.PutUint32(dos[0x3c:], 0x40)
	buffer.Write(dos)
	buffer.WriteString("PE\x00\x00")
	coff := make([]byte, 20)
	binary.LittleEndian.PutUint16(coff[0:], 0x8664)
	binary.LittleEndian.PutUint16(coff[16:], 240)
	binary.LittleEndian.PutUint16(coff[18:], 0x2022)
	buffer.Write(coff)
	optional := make([]byte, 240)
	binary.LittleEndian.PutUint16(optional[0:], 0x20b)
	binary.LittleEndian.PutUint32(optional[56:], 0x1000)
	binary.LittleEndian.PutUint32(optional[60:], 0x200)
	binary.LittleEndian.PutUint32(optional[108:], 16)
	buffer.Write(optional)
	return buffer.Bytes()
}

// TestInstallPetPluginZipRequiresRuntime 检查缺少游戏侧运行时的包会被拒绝，
// 避免升级后插件能装但游戏侧永远是等待状态。
func TestInstallPetPluginZipRequiresRuntime(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	var buffer bytes.Buffer
	bundle := zip.NewWriter(&buffer)
	for name, payload := range map[string][]byte{
		"manifest.json": []byte(`{"id":"kogyoku.pets","version":"0.1.0","protocol_version":1,"entry":"KogyokuPetPlugin.exe"}`),
		petPluginEntry:  minimalPEImage(),
	} {
		file, err := bundle.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := bundle.Close(); err != nil {
		t.Fatal(err)
	}
	dest, err := petPluginPackageDir(configRoot(), strings.Repeat("cd", 32))
	if err != nil {
		t.Fatal(err)
	}
	if err := installPetPluginZip(buffer.Bytes(), dest); err == nil {
		t.Fatal("package without runtime was accepted")
	}
}

// TestInstallPetPluginZipRejectsExtraFiles 检查白名单外的条目会被拒绝。
func TestInstallPetPluginZipRejectsExtraFiles(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	var buffer bytes.Buffer
	bundle := zip.NewWriter(&buffer)
	entries := map[string][]byte{
		"manifest.json":                          []byte(`{"id":"kogyoku.pets","version":"0.1.0","protocol_version":1,"entry":"KogyokuPetPlugin.exe"}`),
		petPluginEntry:                           minimalPEImage(),
		"runtime/AzurLuaHost.dll":                minimalPEImage(),
		"runtime/xinput1_4.dll":                  minimalPEImage(),
		"runtime/runtime/bootstrap.lua":          []byte("-- fixture\n"),
		"runtime/mods/kogyoku.petbridge/mod.lua": []byte("return {}\n"),
		"runtime/extra-tool.exe":                 minimalPEImage(),
	}
	for name, payload := range entries {
		file, err := bundle.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := bundle.Close(); err != nil {
		t.Fatal(err)
	}
	dest, err := petPluginPackageDir(configRoot(), strings.Repeat("de", 32))
	if err != nil {
		t.Fatal(err)
	}
	if err := installPetPluginZip(buffer.Bytes(), dest); err == nil {
		t.Fatal("package with unexpected entry was accepted")
	}
}

// TestInstallPetPluginZipAcceptsBackslashEntries 兼容用反斜杠分隔条目的打包器，
// 旧版 Compress-Archive 生成的包就是这样，不归一化会被白名单判成无效文件。
func TestInstallPetPluginZipAcceptsBackslashEntries(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	var buffer bytes.Buffer
	bundle := zip.NewWriter(&buffer)
	entries := map[string][]byte{
		"manifest.json":                          []byte(`{"id":"kogyoku.pets","version":"0.1.0","protocol_version":1,"entry":"KogyokuPetPlugin.exe"}`),
		petPluginEntry:                           minimalPEImage(),
		`runtime\AzurLuaHost.dll`:                minimalPEImage(),
		`runtime\xinput1_4.dll`:                  minimalPEImage(),
		`runtime\runtime\bootstrap.lua`:          []byte("-- fixture\n"),
		`runtime\mods\kogyoku.petbridge\mod.lua`: []byte("return {}\n"),
	}
	for name, payload := range entries {
		file, err := bundle.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := bundle.Close(); err != nil {
		t.Fatal(err)
	}
	dest, err := petPluginPackageDir(configRoot(), strings.Repeat("ef", 32))
	if err != nil {
		t.Fatal(err)
	}
	if err := installPetPluginZip(buffer.Bytes(), dest); err != nil {
		t.Fatalf("backslash package rejected: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "runtime", "AzurLuaHost.dll")); err != nil {
		t.Fatalf("runtime not extracted: %v", err)
	}
}

func TestInstallPetPluginLocalZip(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	var buffer bytes.Buffer
	bundle := zip.NewWriter(&buffer)
	for name, payload := range map[string][]byte{
		"manifest.json":                          []byte(`{"id":"kogyoku.pets","version":"0.1.0","protocol_version":1,"entry":"KogyokuPetPlugin.exe"}`),
		petPluginEntry:                           minimalPEImage(),
		"runtime/AzurLuaHost.dll":                minimalPEImage(),
		"runtime/xinput1_4.dll":                  minimalPEImage(),
		"runtime/runtime/bootstrap.lua":          []byte("-- fixture\n"),
		"runtime/mods/kogyoku.petbridge/mod.lua": []byte("return {}\n"),
	} {
		file, err := bundle.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := bundle.Close(); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), "plugin.zip")
	if err := os.WriteFile(zipPath, buffer.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}

	digest, err := installPetPluginLocalZip(zipPath, configRoot())
	if err != nil {
		t.Fatalf("installPetPluginLocalZip failed: %v", err)
	}
	wantSum := fmt.Sprintf("%x", sha256.Sum256(buffer.Bytes()))
	if digest != wantSum {
		t.Fatalf("digest=%q, want %q", digest, wantSum)
	}
	if _, _, err := installedPetPlugin(configRoot(), digest); err != nil {
		t.Fatalf("installedPetPlugin failed: %v", err)
	}

	badZip := filepath.Join(t.TempDir(), "bad.zip")
	_ = os.WriteFile(badZip, []byte("not-a-zip"), 0600)
	if _, err := installPetPluginLocalZip(badZip, configRoot()); err == nil {
		t.Fatal("expected error for invalid zip")
	}
}
