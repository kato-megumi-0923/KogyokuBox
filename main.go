package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"image/color"
	"io/fs"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed web
var frontend embed.FS

// buildInfo 由 build.ps1 在编译前写入 web/version.json，包含版本号、构建日期与 UTC 构建时间。
type buildInfo struct {
	Version string `json:"version"`
	Build   string `json:"build"`
	BuiltAt string `json:"builtAt"`
	Display string `json:"display"`
}

func loadBuildInfo() buildInfo {
	fallback := buildInfo{Version: "0.4.0", Display: "0.4.0"}
	raw, err := frontend.ReadFile("web/version.json")
	if err != nil {
		return fallback
	}
	var info buildInfo
	if json.Unmarshal(raw, &info) != nil || info.Display == "" {
		return fallback
	}
	return info
}

type filterSetting struct {
	Name    string `json:"name"`
	Visible bool   `json:"visible"`
}

type IconSettings struct{}

func (IconSettings) Apply(ctx context.Context, variant string) error {
	var asset string
	switch variant {
	case "brand":
		asset = "web/icons/brand.png"
	case "500609", "500610", "500611":
		asset = "web/data/art/" + variant + ".png"
	default:
		return fmt.Errorf("未知图标：%s", variant)
	}
	window := mygo.CallerWindow(ctx)
	if window == nil {
		return fmt.Errorf("无法找到当前窗口")
	}
	png, err := frontend.ReadFile(asset)
	if err != nil {
		return err
	}
	return window.SetIcon(png)
}

func webSpring(spring ui.SpringOptions) (string, int64) {
	duration := spring.SettleTime()
	const steps = 36
	samples := make([]string, 0, steps+1)
	for index := 0; index < steps; index++ {
		progress := spring.Progress(duration * time.Duration(index) / steps)
		samples = append(samples, fmt.Sprintf("%.5f", progress))
	}
	samples = append(samples, "1")
	return "linear(" + strings.Join(samples, ",") + ")", duration.Milliseconds()
}

func preload(build buildInfo, pinned bool) string {
	// Use the same Snappy preset and tileSpring settings as MyGo's native gallery.
	snappy, snappyDuration := webSpring(ui.Snappy.Spring)
	homesteadSnappy, homesteadSnappyDuration := webSpring(ui.Snappy.Spring)
	gallery, galleryDuration := webSpring(ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: 0.12})
	settingsSwap, settingsSwapDuration := webSpring(ui.SpringOptions{Duration: 260 * time.Millisecond})
	settingsSegment, settingsSegmentDuration := webSpring(ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.08})
	settingsOpen, settingsOpenDuration := webSpring(ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.12})
	return previousLayout() + fmt.Sprintf(
		"window.kiboMotion = {snappy: %q, snappyDuration: %d, gallery: %q, galleryDuration: %d};"+
			"window.kiboSettingsMotion = {swap: %q, swapDuration: %d, segment: %q, segmentDuration: %d, open: %q, openDuration: %d};"+
			"window.homesteadMotion = {snappy: %q, snappyDuration: %d};"+
			"window.kiboPinned = %t;"+
			"window.kiboVersion = {version: %q, build: %q, display: %q};",
		snappy, snappyDuration, gallery, galleryDuration,
		settingsSwap, settingsSwapDuration, settingsSegment, settingsSegmentDuration, settingsOpen, settingsOpenDuration,
		homesteadSnappy, homesteadSnappyDuration,
		pinned,
		build.Version, build.Build, build.Display,
	)
}

func previousLayout() string {
	raw, err := readAppData("filters.json")
	if err != nil {
		return ""
	}
	var layout []filterSetting
	if json.Unmarshal(raw, &layout) != nil || len(layout) == 0 {
		return ""
	}
	payload, err := json.Marshal(layout)
	if err != nil {
		return ""
	}
	return "window.kiboPreviousLayout = " + string(payload) + ";"
}

func main() {
	build := loadBuildInfo()
	currentBuild = build
	waitForParentExit()
	cleanupStalePartFile()
	applyPendingUpdate()
	site, err := fs.Sub(frontend, "web")
	if err != nil {
		log.Fatal(err)
	}
	mygo.SetFrontend(site)
	mygo.App.SetName("小玉工具箱")
	mygo.Bind(IconSettings{})
	mygo.Bind(PetLibrary{})
	mygo.Bind(UpdateService{})
	mygo.Bind(WindowSettings{})
	mygo.Bind(SettingsService{})
	mygo.Bind(InventoryService{})
	mygo.Bind(DataSourceService{})
	// 启动时先找一次游戏数据：找到就静默写进设置，找不到保持离线模式，不阻塞窗口。
	if _, err := probeDataSource(true); err != nil {
		log.Printf("数据源检测失败: %v", err)
	}
	// 置顶是窗口自己的状态，必须在 NewWindow 之前读出来，否则启动那一下要先被别的窗口压住。
	pinned := readAlwaysOnTop()
	mygo.App.WhenReady(func() {
		// 新版本能正常跑满 30 秒才删旧 exe，启动即崩时还留有回退余地。
		time.AfterFunc(30*time.Second, cleanupOldExecutable)
		window := mygo.NewWindow(mygo.WindowOptions{
			Title:          "小玉工具箱 " + build.Display,
			Width:          1260,
			Height:         900,
			MinWidth:       1000,
			MinHeight:      680,
			StateKey:       "catalog",
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 60,
			// 最小化 / 最大化 / 关闭由页面自己画，和页眉里的置顶、设置同一套样式。
			HideWindowButtons: true,
			AlwaysOnTop:       pinned,
			BackgroundColor:   "light-dark(#f4f4f6, #141416)",
			URL:               "/",
			Page:              mygo.PageOptions{PreloadScript: preload(build, pinned)},
		})
		window.Page().OnThemeColorChanged(func(canvas color.NRGBA, ok bool) {
			background := "light-dark(#f4f4f6, #141416)"
			if ok {
				// 页面自己选了浅色/深色时，背板也跟着走，免得启动那一下闪成系统的颜色。
				background = fmt.Sprintf("#%02x%02x%02x", canvas.R, canvas.G, canvas.B)
			}
			_ = window.SetBackgroundColor(background)
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
