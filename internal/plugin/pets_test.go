package plugin

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPetLibraryPreservesHeroIDs(t *testing.T) {
	// Keep the test from overwriting the real %LOCALAPPDATA%\KiboBox\pets-cache.json.
	t.Setenv("LOCALAPPDATA", "")
	path := filepath.Join(t.TempDir(), "pets.json")
	const export = `{"pets":[{"hero_id":72057600130741467},{"hero_id":"72057647375381723"},{"hero_id":0},{}]}`
	if err := os.WriteFile(path, []byte(export), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := (PetLibrary{}).Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"72057600130741467", "72057647375381723", "0", ""}
	if !reflect.DeepEqual(snapshot.HeroIDs, want) {
		t.Fatalf("hero IDs = %v, want %v", snapshot.HeroIDs, want)
	}
	if string(snapshot.Data) != export {
		t.Fatal("snapshot data differs from the original export")
	}
}

func TestPetLibraryReadsUnifiedDataFile(t *testing.T) {
	// 新模组只导出一个 data.json，奇波在 pets_export 里，背包在 inventory 里。
	t.Setenv("LOCALAPPDATA", "")
	path := filepath.Join(t.TempDir(), "data.json")
	const export = `{"format":"kogyoku.export.v1","schema":3,` +
		`"inventory":{"items":[{"name":"尘石","count":10}],"farmlands":{"normal":50,"fertile":42}},` +
		`"pets_export":{"total_pets":2,"unique_species":2,"pets":[{"hero_id":"72057600130741467"},{"hero_id":72057647375381723}]}}`
	if err := os.WriteFile(path, []byte(export), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := (PetLibrary{}).Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Total != 2 || snapshot.Unique != 2 {
		t.Fatalf("total/unique = %d/%d, want 2/2", snapshot.Total, snapshot.Unique)
	}
	want := []string{"72057600130741467", "72057647375381723"}
	if !reflect.DeepEqual(snapshot.HeroIDs, want) {
		t.Fatalf("hero IDs = %v, want %v", snapshot.HeroIDs, want)
	}
	// 前端拿到的是 pets_export 这一段，而不是整个外壳。
	if string(snapshot.Data)[0] != '{' || !strings.Contains(string(snapshot.Data), `"pets"`) {
		t.Fatalf("snapshot data should be the pets_export object, got %.80s", snapshot.Data)
	}
}

func TestPetConfigUsesBoxDirAndFallsBack(t *testing.T) {
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	legacy := filepath.Join(local, "KiboSelector")
	if err := os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "pets-source.json"), []byte(`{"path":"D:/old.json"}`), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadPetConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got != "D:/old.json" {
		t.Fatalf("legacy config = %q", got)
	}
	if err := WritePetConfig("D:/new.json"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(local, "KogyokuBox", "pets-source.json")); err != nil {
		t.Fatalf("new config not written: %v", err)
	}
	got, err = ReadPetConfig()
	if err != nil || got != "D:/new.json" {
		t.Fatalf("box config = %q, %v", got, err)
	}
}
