package app

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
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
	fmt.Println("{\"protocol_version\":1,\"pets_export\":{\"total_pets\":1,\"pets\":[{\"guid\":\"fixture\",\"pet_id\":1}]}}")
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
	for name, payload := range map[string][]byte{
		"manifest.json": []byte(`{"id":"kogyoku.pets","version":"0.1.0","protocol_version":1,"entry":"KogyokuPetPlugin.exe"}`),
		petPluginEntry:  entry,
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
	if err != nil || snapshot.TotalPets != 1 || len(snapshot.Pets) != 1 {
		t.Fatalf("read fixture snapshot: %+v, err = %v", snapshot, err)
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
