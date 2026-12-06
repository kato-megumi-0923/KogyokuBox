package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLiveWatchDetectsChange(t *testing.T) {
	previous := petsLiveInterval
	petsLiveInterval = 40 * time.Millisecond
	defer func() { petsLiveInterval = previous }()

	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")
	if err := os.WriteFile(path, []byte(`{"pets_export":{"pets":[]}}`), 0o644); err != nil {
		t.Fatalf("写入临时快照：%v", err)
	}

	stop := make(chan struct{})
	defer close(stop)
	calls := make(chan string, 8)
	go (&nativeApp{}).watchPetsFile(stop, path, func(changed string) { calls <- changed })

	// 文件没动的时候不该触发刷新。
	time.Sleep(150 * time.Millisecond)
	select {
	case <-calls:
		t.Fatal("文件没有变化却触发了刷新")
	default:
	}

	if err := os.WriteFile(path, []byte(`{"pets_export":{"pets":[],"total_pets":1}}`), 0o644); err != nil {
		t.Fatalf("改写临时快照：%v", err)
	}
	select {
	case changed := <-calls:
		if changed != path {
			t.Fatalf("回调路径不对：%q", changed)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("文件变了没有触发刷新")
	}
}

func TestSetPetsLiveStopsWatcher(t *testing.T) {
	app := newNativeApp(buildInfo{}, false)
	// 没有窗口就没有轮询，但开关本身要能翻回来。
	app.setPetsLive(true)
	if !app.petsState.live {
		t.Fatal("打开实时同步后开关应该是开的")
	}
	if app.liveStop != nil {
		t.Fatal("没有窗口时不应该启动轮询")
	}
	app.setPetsLive(false)
	if app.petsState.live {
		t.Fatal("关掉实时同步后开关应该是关的")
	}
}

func TestReloadPetsDropsMissingSelection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")
	payload := `{"pets_export":{"pets":[{"guid":"a","pet_id":1,"name":"小芽狐","lv":10,"grade_rank":2}],"total_pets":1}}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatalf("写入临时快照：%v", err)
	}

	app := newNativeApp(buildInfo{}, false)
	app.petsState.selected = "gone"
	app.reloadPets(path)
	if app.pets == nil || len(app.pets.Pets) != 1 {
		t.Fatalf("快照没有读进来：%+v", app.pets)
	}
	if app.petsState.selected != "" {
		t.Fatal("选中项已经不在快照里，应该被清空")
	}
	if len(app.releaseVerdicts) != 1 {
		t.Fatalf("重读之后应该重算判定，得到 %d 条", len(app.releaseVerdicts))
	}
}
