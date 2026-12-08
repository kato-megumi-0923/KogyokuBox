package app

import (
	"testing"
	"time"
)

// TestPetPluginCacheRoundTrip 覆盖快照缓存的写入与读回：小玉重启后靠它续上插件数据。
func TestPetPluginCacheRoundTrip(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())

	raw := []byte(`{"total_pets":1,"pets":[{"guid":"p1","name":"测试"}]}`)
	pets, err := parseNativePetsRaw(raw)
	if err != nil {
		t.Fatal(err)
	}
	savedAt := time.Date(2026, 12, 9, 4, 30, 0, 0, time.Local)
	if err := writePetPluginCache(&petPluginSnapshot{Pets: pets, PetsRaw: raw}, savedAt); err != nil {
		t.Fatal(err)
	}

	got, at, ok := readPetPluginCache()
	if !ok {
		t.Fatal("缓存应当可读回")
	}
	if got.Pets == nil || got.Pets.TotalPets != 1 {
		t.Fatalf("快照内容不一致：%+v", got.Pets)
	}
	if !at.Equal(savedAt) {
		t.Fatalf("时间不一致：%v", at)
	}
}

func TestPetPluginCacheMissing(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if _, _, ok := readPetPluginCache(); ok {
		t.Fatal("没有缓存时不应返回数据")
	}
}

// TestLocalDataPrefersPluginCache 覆盖启动路径：插件启用时先用上次采集，而不是退回更旧的 JSON。
func TestLocalDataPrefersPluginCache(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())

	raw := []byte(`{"total_pets":2,"pets":[{"guid":"a"},{"guid":"b"}]}`)
	pets, err := parseNativePetsRaw(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := writePetPluginCache(&petPluginSnapshot{Pets: pets, PetsRaw: raw}, time.Now()); err != nil {
		t.Fatal(err)
	}

	settings, err := (SettingsService{}).Load()
	if err != nil {
		t.Fatal(err)
	}
	settings.PetPluginEnabled = true
	if err := (SettingsService{}).Save(settings); err != nil {
		t.Fatal(err)
	}

	app := newNativeApp(buildInfo{}, false)
	app.loadLocalData()

	if !app.petPluginSnapshot {
		t.Fatal("启用插件且有缓存时应当标记为插件数据")
	}
	if app.pets == nil || len(app.pets.Pets) != 2 {
		t.Fatalf("应当使用缓存快照：%+v", app.pets)
	}
	if app.petPluginCachedAt == "" {
		t.Fatal("应当显示缓存时间")
	}
}
