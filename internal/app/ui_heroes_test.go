package app

import (
	"testing"

	"kogyokubox/internal/data"
)

func TestEquipmentDataLoads(t *testing.T) {
	d, err := data.LoadEquipment()
	if err != nil {
		t.Fatalf("LoadEquipment: %v", err)
	}
	if len(d.Heroes) != 23 {
		t.Fatalf("heroes=%d, want 23", len(d.Heroes))
	}
	if len(d.Sets) != 10 {
		t.Fatalf("sets=%d, want 10", len(d.Sets))
	}

	h, ok := d.Heroes["101010"]
	if !ok {
		t.Fatal("涂山小玉 不在数据里")
	}
	if h.Name != "涂山小玉" || h.Element != "风" || h.Profession != "猛攻" {
		t.Fatalf("角色字段异常: %+v", h)
	}

	build, ok := h.FinalBuild()
	if !ok || build.Level != 45 {
		t.Fatalf("终局档位=%d ok=%v, want 45", build.Level, ok)
	}
	if build.SetName != "长空协奏" {
		t.Fatalf("套装=%q, want 长空协奏", build.SetName)
	}
	if len(build.Dungeons) != 3 {
		t.Fatalf("副本数=%d, want 3: %v", len(build.Dungeons), build.Dungeons)
	}
	if len(build.Pieces) != 5 {
		t.Fatalf("部位数=%d, want 5", len(build.Pieces))
	}

	set := d.Sets["7"]
	if set.Name != "长空协奏" || set.Effects["2"] == "" || set.Effects["4"] == "" {
		t.Fatalf("套装效果缺失: %+v", set)
	}
}

func TestOwnedHeroesLoad(t *testing.T) {
	owned, err := data.LoadOwnedHeroes()
	if err != nil {
		t.Fatalf("LoadOwnedHeroes: %v", err)
	}
	if len(owned) != 16 {
		t.Fatalf("owned=%d, want 16", len(owned))
	}
}

func TestFullBitmapUnscaledAndBounded(t *testing.T) {
	cache := newThumbCache(8 << 20)

	bmp := cache.fullBitmap("portraits/101010.webp")
	if bmp == nil {
		t.Fatal("portraits/101010.webp 解码失败")
	}
	w, h := bmp.Size()
	if w != 1200 || h != 877 {
		t.Fatalf("fullBitmap size=%dx%d, want 1200x877", w, h)
	}
	if avatar := cache.bitmap("heroes/101010.webp", 150); avatar == nil {
		t.Fatal("heroes/101010.webp 解码失败")
	}

	if cache.fullBitmap("portraits/101003.webp") == nil {
		t.Fatal("portraits/101003.webp 解码失败")
	}
	if cache.fullBitmap("portraits/101007.webp") == nil {
		t.Fatal("portraits/101007.webp 解码失败")
	}

	if got := len(cache.fullEntries); got != 2 {
		t.Fatalf("fullEntries len=%d, want 2", got)
	}
	if cache.fullEntries[0].path != "portraits/101007.webp" || cache.fullEntries[1].path != "portraits/101003.webp" {
		t.Fatalf("unexpected fullEntries order: %+v", cache.fullEntries)
	}
	if missing := cache.fullBitmap("portraits/not_exists.webp"); missing != nil {
		t.Fatalf("expected nil for missing portrait, got %v", missing)
	}
}

func TestHeroBackdropRect(t *testing.T) {
	// 小窗口：保持原图 1200x877 基准，左右居中裁边、温和上抬 36px
	left, top, dw, dh := heroBackdropRect(1000, 620, 1200, 877)
	if left != -100 || top != -36 || dw != 1200 || dh != 877 {
		t.Fatalf("small window got (%v,%v,%v,%v), want (-100,-36,1200,877)", left, top, dw, dh)
	}
	// 宽屏窗口：等比放大铺满宽度，不露硬切边
	left, top, dw, dh = heroBackdropRect(1920, 1020, 1200, 877)
	if left != 0 || top != -36 || dw != 1920 || dh < 1020 {
		t.Fatalf("wide window got (%v,%v,%v,%v), want left=0 top=-36 dw=1920 dh>=1020", left, top, dw, dh)
	}
}
