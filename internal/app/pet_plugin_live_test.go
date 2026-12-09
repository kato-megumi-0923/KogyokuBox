package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMergePetPluginTreeKeepsConfigAndUpdatesMods(t *testing.T) {
	root := t.TempDir()
	live := filepath.Join(root, "live")
	stage := filepath.Join(root, "stage")
	write := func(base, rel, content string) {
		path := filepath.Join(base, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(live, "runtime/enabled.ini", "[mods]\nkogyoku.petbridge=1\n")
	write(live, "runtime/mods/kogyoku.petbridge/stages_items.lua", "old")
	write(live, "KogyokuPetPlugin.exe", "same")
	write(stage, "runtime/mods/kogyoku.petbridge/stages_items.lua", "new")
	write(stage, "KogyokuPetPlugin.exe", "same")

	if err := mergePetPluginTree(stage, live); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(filepath.Join(live, "runtime/mods/kogyoku.petbridge/stages_items.lua")); string(raw) != "new" {
		t.Fatalf("lua not updated: %q", raw)
	}
	if raw, _ := os.ReadFile(filepath.Join(live, "runtime/enabled.ini")); string(raw) != "[mods]\nkogyoku.petbridge=1\n" {
		t.Fatalf("enabled.ini was overwritten: %q", raw)
	}
}

func TestEnsurePetPluginLiveMigratesLegacyDigestDir(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("ab", 32)
	legacy, err := petPluginLegacyDir(configRoot(), digest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(legacy, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "manifest.json"), []byte(`{"id":"kogyoku.pets","version":"0.1.1","protocol_version":1,"entry":"KogyokuPetPlugin.exe"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	app := newNativeApp(buildInfo{}, false)
	app.settings.PetPluginPackage = digest
	if !app.ensurePetPluginLive() {
		t.Fatal("expected migration to run")
	}
	live, _ := petPluginPackageDir(configRoot(), digest)
	if _, err := os.Stat(filepath.Join(live, "manifest.json")); err != nil {
		t.Fatalf("live manifest missing: %v", err)
	}
	// 再跑一次应是无操作，不会重复迁移。
	if app.ensurePetPluginLive() {
		t.Fatal("second migration should be a no-op")
	}
}

func TestPetGameSideIsLegacyOurs(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("cd", 32)
	legacy, err := petPluginLegacyDir(configRoot(), digest)
	if err != nil {
		t.Fatal(err)
	}
	gameDir := t.TempDir()
	ini := "[Loader]\nLibrary=" + filepath.Join(legacy, "runtime", petGameHostName) + "\n"
	if err := os.WriteFile(filepath.Join(gameDir, petGameBootstrapName), []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}
	if !petGameSideIsLegacyOurs(gameDir, digest) {
		t.Fatal("legacy runtime path should be recognized as ours")
	}
	if petGameSideIsLegacyOurs(gameDir, strings.Repeat("ef", 32)) {
		t.Fatal("different digest must not match")
	}
}

func TestReloadPetPluginModsTogglesAndRestores(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("12", 32)
	runtimeDir, err := petPluginRuntimeDir(digest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(runtimeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(runtimeDir, "enabled.ini")
	original := "[mods]\nkogyoku.petbridge=1\nkibo.hudrange=0\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	app := newNativeApp(buildInfo{}, false)
	app.settings.PetPluginPackage = digest

	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := app.reloadPetPluginMods(); err != nil {
			t.Errorf("reload: %v", err)
		}
	}()
	time.Sleep(200 * time.Millisecond)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "=1") {
		t.Fatalf("mods should be disabled while reloading: %q", raw)
	}
	<-done
	raw, _ = os.ReadFile(path)
	if string(raw) != original {
		t.Fatalf("enabled.ini not restored: %q", raw)
	}
}
