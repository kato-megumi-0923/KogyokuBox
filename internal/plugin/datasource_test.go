package plugin

import (
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

func writeUTF16LE(t *testing.T, path, text string) {
	t.Helper()
	units := utf16.Encode([]rune(text))
	raw := []byte{0xFF, 0xFE}
	for _, unit := range units {
		raw = append(raw, byte(unit), byte(unit>>8))
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func makeLoader(t *testing.T, enabled bool) string {
	t.Helper()
	root := t.TempDir()
	modRoot := filepath.Join(root, "mods", "home.inventory")
	if err := os.MkdirAll(modRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modRoot, "main.lua"), []byte("return {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modRoot, "mod.ini"), []byte("id=home.inventory\nversion=0.3.2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	value := "0"
	if enabled {
		value = "1"
	}
	writeUTF16LE(t, filepath.Join(root, "enabled.ini"), "[mods]\nhome.inventory="+value+"\n")
	return root
}

func writeExport(t *testing.T, root string) string {
	t.Helper()
	base := filepath.Join(root, "state", "home.inventory")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(base, "data.json")
	body := `{"format":"kogyoku.export.v1","schema":3,"inventory":{"player_uid":"14682748123","player_name":"夏川真凉","item_count":396,"items":[]},"pets_export":{"total_pets":456}}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeUIDExport(t *testing.T, root, uid string) string {
	t.Helper()
	base := filepath.Join(root, "state", "home.inventory", uid)
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(base, "data.json")
	body := `{"format":"kogyoku.export.v1","schema":3,"inventory":{"player_uid":"` + uid + `","player_name":"夏川真凉","item_count":396,"items":[]},"pets_export":{"total_pets":456}}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestProbeStates(t *testing.T) {
	t.Run("no loader", func(t *testing.T) {
		status, hasFile := probeRoots([]string{filepath.Join(t.TempDir(), "missing")}, "")
		if hasFile || status.State != dataSourceNoLoader {
			t.Fatalf("got %+v hasFile=%v", status, hasFile)
		}
	})

	t.Run("loader without mod", func(t *testing.T) {
		root := t.TempDir()
		status, hasFile := probeRoots([]string{root}, "")
		if hasFile || status.State != dataSourceNoMod {
			t.Fatalf("got %+v hasFile=%v", status, hasFile)
		}
		if status.LoaderRoot != root {
			t.Fatalf("loader root not kept: %+v", status)
		}
	})

	t.Run("mod disabled without export", func(t *testing.T) {
		root := makeLoader(t, false)
		status, hasFile := probeRoots([]string{root}, "")
		if hasFile || status.State != dataSourceModDisabled {
			t.Fatalf("got %+v hasFile=%v", status, hasFile)
		}
	})

	t.Run("mod enabled without export", func(t *testing.T) {
		root := makeLoader(t, true)
		status, hasFile := probeRoots([]string{root}, "")
		if hasFile || status.State != dataSourceNoExport {
			t.Fatalf("got %+v hasFile=%v", status, hasFile)
		}
	})

	t.Run("ready export", func(t *testing.T) {
		root := makeLoader(t, true)
		path := writeUIDExport(t, root, "14682748123")
		status, hasFile := probeRoots([]string{root}, "")
		if !hasFile || status.State != dataSourceReady {
			t.Fatalf("got %+v hasFile=%v", status, hasFile)
		}
		if status.Path != path || status.ItemCount != 396 || status.PetCount != 456 || status.PlayerName != "夏川真凉" {
			t.Fatalf("unexpected status: %+v", status)
		}
	})

	t.Run("uid export beats legacy root copy", func(t *testing.T) {
		root := makeLoader(t, true)
		legacy := writeExport(t, root)
		uidPath := writeUIDExport(t, root, "14682748123")
		status, hasFile := probeRoots([]string{root}, legacy)
		if !hasFile || status.Path != uidPath {
			t.Fatalf("got %+v hasFile=%v, want %s", status, hasFile, uidPath)
		}
	})

	t.Run("legacy root export still works", func(t *testing.T) {
		root := makeLoader(t, true)
		path := writeExport(t, root)
		status, hasFile := probeRoots([]string{root}, "")
		if !hasFile || status.Path != path {
			t.Fatalf("got %+v hasFile=%v", status, hasFile)
		}
	})

	t.Run("saved path beats scan", func(t *testing.T) {
		root := makeLoader(t, true)
		writeUIDExport(t, root, "14682748123")
		other := writeUIDExport(t, makeLoader(t, true), "99999999999")
		status, hasFile := probeRoots([]string{root}, other)
		if !hasFile || status.Path != other {
			t.Fatalf("got %+v hasFile=%v", status, hasFile)
		}
	})
}

func TestReadTextFileUTF16(t *testing.T) {
	path := filepath.Join(t.TempDir(), "enabled.ini")
	writeUTF16LE(t, path, "[mods]\nhome.inventory=1\n")
	got, err := readTextFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != "[mods]\nhome.inventory=1\n" {
		t.Fatalf("got %q", got)
	}
}
