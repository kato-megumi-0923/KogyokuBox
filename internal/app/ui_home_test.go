package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHomeDetailEscapeAndTabCollapse(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()
	tt := ui.NewTester(app.view, 1260, 900)
	app.setPage(nativePageHome)
	tt.Frame()

	if app.homeState.selected == "" {
		t.Fatal("entering home page should auto-select the top dish")
	}

	// 按 Esc 关闭右侧料理详情卡
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.homeState.selected != "" {
		t.Fatalf("Escape did not close dish detail, selected = %q", app.homeState.selected)
	}

	// 重新选中料理，再切去「作物与种子」，详情应自动收起
	rows := app.filteredCookingFoods()
	if len(rows) == 0 {
		t.Fatal("expected at least one cooking food")
	}
	app.homeState.selected = rows[0].Food.ID
	app.invalidate()
	tt.Frame()

	if err := tt.Click("作物与种子"); err != nil {
		t.Fatalf("click 作物与种子: %v", err)
	}
	tt.Frame()
	if app.homeState.selected != "" {
		t.Fatalf("switching away from income tab should close dish detail, selected = %q", app.homeState.selected)
	}
}

func TestHomePlanSettingsPersistence(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())

	cfg, err := (SettingsService{}).Load()
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	cfg.PlanHours = 16
	cfg.RecUseStock = boolPtr(false)
	cfg.RecIncludeDailyShop = boolPtr(false)
	cfg.RecLimitAux = boolPtr(false)
	if err := (SettingsService{}).Save(cfg); err != nil {
		t.Fatalf("save settings: %v", err)
	}

	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()

	if app.homeState.planHours != 16 {
		t.Fatalf("planHours = %v, want 16", app.homeState.planHours)
	}
	if app.homeState.planUseStock {
		t.Fatal("planUseStock = true, want false")
	}
	if app.homeState.planShopSeeds {
		t.Fatal("planShopSeeds = true, want false")
	}
	if !app.homeState.planAllowAux {
		t.Fatal("planAllowAux = false, want true")
	}
}

func TestHomeResponsiveAndEmptyMetrics(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()

	// 窄屏（<=1180）下收益页指标卡 2x2、推荐页单栏均应正常渲染
	tt := ui.NewTester(app.view, 1000, 800)
	app.setPage(nativePageHome)
	app.homeState.query = "绝无可能匹配的料理名称_xyz"
	app.invalidate()
	tt.Frame()

	if got := len(app.filteredCookingFoods()); got != 0 {
		t.Fatalf("expected 0 foods for unmatched query, got %d", got)
	}

	// 切到推荐页验证窄屏单栏不崩溃
	app.homeState.tab = 2
	app.invalidate()
	tt.Frame()
}

func TestCookMultText(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{1.35, "1.35"},
		{2.0, "2"},
		{1.5, "1.5"},
	}
	for _, tc := range cases {
		if got := cookMultText(tc.in); got != tc.want {
			t.Errorf("cookMultText(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
