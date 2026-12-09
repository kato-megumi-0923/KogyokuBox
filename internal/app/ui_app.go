package app

import (
	"image"
	"io"
	"log"
	"math"
	"os/exec"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type nativePage int

const (
	nativePagePets nativePage = iota
	nativePageCatalog
	nativePageHome
	nativePageCraft
	nativePageStorage
)

// 一级页切换照 main 的 WAAPI 参数：新页 360ms 从导航方向整幅盖入，
// 旧页只留 90ms 淡出，位移是 10vw，缓动 innerEase。
var pageSwapMotion = &ui.Transition{
	Animation:    ui.Animation{Duration: 360 * time.Millisecond, Ease: ui.CubicBezier(.22, .61, .36, 1)},
	Pose:         true,
	Opacity:      true,
	Shadow:       true,
	ExitDuration: 90 * time.Millisecond,
	ExitEase:     ui.CubicBezier(.22, .61, .36, 1),
}

// 二级面板照 main 的 inner-page：新面板 360ms 盖入，旧面板留 240ms
// 反向滑出淡出，方向和一级页一致。
var innerSwapMotion = &ui.Transition{
	Animation:    ui.Animation{Duration: 360 * time.Millisecond, Ease: ui.CubicBezier(.22, .61, .36, 1)},
	Pose:         true,
	Opacity:      true,
	Shadow:       true,
	ExitDuration: 240 * time.Millisecond,
	ExitEase:     ui.CubicBezier(.22, .61, .36, 1),
}

// innerSwap 是二级 tab 的面板转场壳：tab 自己只改信号，不重建整页。
func (a *nativeApp) innerSwap(key *ui.Signal[int], grow bool, gap float32, render func(int)) {
	host := []s.Attr{s.Width(s.Fill), s.Overflow(s.Clip)}
	if grow {
		host = append(host, s.Grow(1), s.MinHeight(0))
	}
	first := true
	ui.Box().Style(host...).ChildExit(s.Dynamic(func() s.Attr {
		dir := a.innerDirection
		if dir == 0 {
			return s.Of()
		}
		return s.Of(s.TranslatePercent(float32(-dir)*10, 0), s.Opacity(0), s.ZIndex(3))
	})).Children(func() {
		ui.DynamicOn(key.Get, func(value int) {
			dir := a.innerDirection
			// 首次建壳（含切页后重建、筛选项重建）不再补一次入场；
			// 只有 tab 真的换了才滑入。
			if first {
				dir = 0
				first = false
			}
			attrs := []s.Attr{s.Width(s.Fill), ui.Animate(innerSwapMotion), s.Overflow(s.Clip)}
			if grow {
				attrs = append(attrs, s.Height(s.Fill))
			}
			if gap > 0 {
				attrs = append(attrs, s.Gap(gap))
			}
			if dir != 0 {
				attrs = append(attrs, s.Enter(
					s.TranslatePercent(float32(dir)*10, 0),
					s.Shadow(s.BoxShadow{X: float32(dir) * 18, Y: 0, Blur: 32, Color: s.RGBA(0, 0, 0, 0.12)}),
				))
			}
			attrs = append(attrs, s.Exit(
				s.TranslatePercent(float32(-dir)*10, 0),
				s.Opacity(0),
			))
			ui.Column().Style(attrs...).Children(func() {
				render(value)
			})
		})
	})
}

type nativePalette struct {
	canvas     s.Color
	paper      s.Color
	surface    s.Color
	hover      s.Color
	ink        s.Color
	muted      s.Color
	line       s.Color
	accent     s.Color
	accentFill s.Color
	accentSoft s.Color
	warn       s.Color
	warnSoft   s.Color
}

type nativeStorageState struct {
	query      string
	group      string
	mode       int
	selected   string
	revealName string
	detailOpen *ui.Signal[bool]
}

type nativeCraftState struct {
	query      string
	facility   string
	tier       string
	tierOpen   bool
	mode       int
	selected   string
	revealID   string
	detailOpen *ui.Signal[bool]
}

// nativeCatalogFacet 是「配置筛选」里的一行：显示哪个 facet、是否展示。
type nativeCatalogFacet struct {
	Name    string `json:"name"`
	Visible bool   `json:"visible"`
}

type nativeCatalogState struct {
	subview int

	// 筛选
	selection map[string]map[string]bool
	allOf     map[string]bool
	layout    []nativeCatalogFacet
	showMore  bool
	query     string

	// 范围与排序
	scope      string
	strength   string
	sortKey    string
	sortScope  string
	descending bool
	view       int

	// 筛选弹窗草稿
	filterOpen     *ui.Signal[bool]
	filterName     string
	filterDraft    map[string]bool
	filterDraftAll bool
	filterQuery    string

	// 配置筛选弹窗草稿
	configOpen  *ui.Signal[bool]
	configDraft []nativeCatalogFacet

	selected   string
	detailOpen *ui.Signal[bool]

	// 捕捉点位：分组展开状态与大地图弹窗
	captureExpanded map[string]bool
	mapOpen         *ui.Signal[bool]
	mapPreview      *captureCrop
	mapTitle        string
	mapMeta         string

	// 家园配置
	guideTab    int
	guideTarget map[int]int
	guideOpen   map[string]bool
}

type nativePetsState struct {
	tab               int
	query             string
	selected          string
	selectedByHouse   map[string]string
	revealGUID        string
	sort              string
	box               string
	boxReady          bool
	release           string
	assignments       map[string]bool
	live              bool
	filterOpen        *ui.Signal[bool]
	housePickerOpen   *ui.Signal[bool]
	housePickerAnchor ui.Element
	housePickerShiftX float32
	housePickerShiftY float32
	housePickerScale  float32
	detailOpen        bool
	filter            filterState
	filterDraft       filterState
	sections          map[string]bool
	collection        collectionView
}

// nativePetsOptionsState holds the release rules being edited in settings.
type nativePetsOptionsState struct {
	config       ReleaseConfig
	whitelist    []int
	exempt       map[string]bool
	resetExempt  bool
	speciesQuery string
	summaryOpen  bool
	gradeText    string
	laborText    string
	talentText   string
	speedText    string
}

type nativeHomeState struct {
	tab            int
	query          string
	foodFilter     int
	tier           string
	sortKey        string
	sortDesc       bool
	selected       string
	revealDishID   string
	crafts         float64
	deduct         bool
	normal         float64
	fertile        float64
	planHours      float64
	cropFilter     int
	cropQuery      string
	planUseStock   bool
	planShopSeeds  bool
	planAllowAux   bool
	planBoosted    bool
	marketMode     int
	marketMult     float64
	marketSyncing  bool
	multiplier     float64
	multiApplied   float64
	productionOpen *ui.Signal[bool]
	prodLoaded     bool
	prodFarm       float64
	prodCraft      float64
	prodPlant      float64
	prodWater      float64
	prodWaterSpeed float64
	prodSeedSave   float64
	prodSoil       int
	prodTool1      bool
	prodTool2      bool
	prodCookMaster bool
	prodCook1      bool
	prodCook2      bool
	onlinePrices   map[string]int
	marketLabel    string
	prodSoilLabel  string
	noticeText     string
	booted         bool
}

type nativeApp struct {
	build          buildInfo
	win            *mygo.Window
	pinned         bool
	viewportHeight float32

	page                *ui.Signal[nativePage]
	pageDirection       int
	innerDirection      int
	petsHouseSlide      *ui.Animated
	pinTilt             *ui.Animated
	petDetailIn         *ui.Animated
	petDetailEnterX     float32
	petDetailEnterY     float32
	petDetailEnterAlpha float32
	panelIn             *ui.Animated
	petCardsIn          *ui.Animated
	animateLaunch       bool
	splashAt            time.Time
	splashDone          *ui.Signal[bool]
	iconEggCount        int
	iconEggLastAt       time.Time
	toastText           string
	toastHint           string
	toastSeq            int
	refreshStarted      time.Time
	refreshPhase        string  // "" | loading | success | error
	refreshT            float32 // 当前状态已持续秒数
	refreshFade         float32 // 指示器可见度 0..1
	refreshLoop         bool
	refreshBusy         bool
	pluginModsOpen      bool
	pluginModsReady     bool
	pluginModsDigest    string
	pluginModsCache     []petModInfo
	pluginRuntime       petPluginRuntime
	pluginRuntimeDigest string
	pluginRuntimeAt     time.Time
	pluginSwitchPos     map[string]*ui.Signal[float32]
	pluginSwitchBusy    map[string]bool
	pluginPollScheduled bool
	pluginStatusSig     string
	hud                 *pluginHUD
	toastIn             *ui.Animated
	petsHouseDirNow     int
	scrolls             map[string]*ui.ScrollState
	selectOpen          map[string]bool
	rev                 *ui.Signal[int]
	searchRefocus       string
	settingsOpen        *ui.Signal[bool]
	settingsTab         string
	settingsQuery       string
	petPluginBusy       bool
	petPluginRefreshing bool
	petPluginSnapshot   bool
	petPluginCachedAt   string
	petPluginMessage    string
	petBridge           *exec.Cmd
	petBridgeInput      io.WriteCloser
	petBridgeDone       chan struct{}
	petBridgeReady      bool
	petBridgeExternal   bool
	settingsSpotlight   string
	settingsReleaseTab  string
	settingsStatus      DataSourceStatus
	settingsStatusReady bool
	settingsError       string
	settingsAnchor      ui.Element
	settingsShiftX      float32
	settingsShiftY      float32
	settingsScale       float32
	updateOpen          *ui.Signal[bool]
	updateChecking      bool
	updatePolling       bool
	updateHint          string
	updateStatus        UpdateStatus
	pal                 nativePalette
	assets              *thumbCache

	settings UserSettings

	inventory         *nativeInventory
	crafting          *nativeCrafting
	catalog           *nativeCatalog
	pets              *nativePetExport
	petSourcePath     string
	petSourceUpdated  string
	homestead         *nativeHomestead
	ratings           map[string]map[string]nativeRating
	teams             []nativeTeam
	evolutions        map[string][]nativeEvolutionStep
	capturePoints     map[string]nativeCaptureGroups
	mapLandmarks      map[string]nativeMapLandmarkSet
	captureImages     map[string]image.Image
	captureImageOrder []string
	captureCache      map[string]*ui.Bitmap
	guides            *nativeHomesteadGuides
	outputRates       *nativeOutputRates
	inventoryErr      error
	craftingErr       error
	catalogErr        error
	petsErr           error
	homesteadErr      error

	storageRows       []nativeStorageRow
	stock             map[string]float64
	craftByName       map[string]*nativeCraftItem
	craftMaterialUses map[string]int
	storageGroups     map[string]float64

	storage       nativeStorageState
	craft         nativeCraftState
	cookItems     map[string]*nativeHomesteadItem
	cookSeeds     map[string]*nativeSeed
	cookFoods     map[string]*nativeFood
	cookSeedItem  map[string]string
	cookStock     map[string]float64
	cookCache     *cookAnalysis
	numText       map[string]string
	numLast       map[string]float64
	plotsFromSave bool
	catalogState  nativeCatalogState
	petsState     nativePetsState
	petsOptions   nativePetsOptionsState
	starState     nativeStarState
	// dark 记录当前是否暗色主题，卡片这类按元素取色的组件要用。
	dark      bool
	homeState nativeHomeState

	releaseConfig   ReleaseConfig
	releaseVerdicts map[string]releaseVerdict

	// liveStop 是实时同步轮询的停止信号；nil 表示没在跑。
	liveStop       chan struct{}
	livePath       string
	liveSize       int64
	liveMod        time.Time
	livePulseStart time.Time
	liveDotAt      time.Time

	petAnimKey         string
	petAnimStart       time.Time
	petsPopoverAnimate string
}

var (
	iconFolder   = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7.5A1.5 1.5 0 0 1 4.5 6h4l2 2.5h6.5A1.5 1.5 0 0 1 18.5 10v7.5A1.5 1.5 0 0 1 17 19H4.5A1.5 1.5 0 0 1 3 17.5z"/></svg>`))
	iconPin      = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 17v5"/><path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"/></svg>`))
	iconGear     = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/></svg>`))
	iconMinimize = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M6 12h12"/></svg>`))
	iconMaximize = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="6" y="6" width="12" height="12" rx="1.5"/></svg>`))
	iconRestore  = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="5.5" y="8.5" width="10" height="10" rx="1.4"/><path d="M8.5 8.5V7a1.5 1.5 0 0 1 1.5-1.5h7A1.5 1.5 0 0 1 18.5 7v7a1.5 1.5 0 0 1-1.5 1.5h-1.5"/></svg>`))
	iconCheck    = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12.6l4.6 4.6L19 7"/></svg>`))
	iconCross    = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3.2" stroke-linecap="round"><path d="M6.5 6.5l11 11"/><path d="M17.5 6.5l-11 11"/></svg>`))
	iconRefresh  = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v6h-6"/></svg>`))
	iconClose    = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M6.5 6.5l11 11"/><path d="M17.5 6.5l-11 11"/></svg>`))
	iconLock     = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" xmlns="http://www.w3.org/2000/svg"><path fill="currentColor" d="M8 1C9.65685 1 11 2.34315 11 4V6C12.1046 6 13 6.89543 13 8V13C13 14.1046 12.1046 15 11 15H5C3.89543 15 3 14.1046 3 13V8C3 6.89543 3.89543 6 5 6V4C5 2.34315 6.34315 1 8 1ZM8 9.5C7.44772 9.5 7 9.94772 7 10.5C7 11.0523 7.44772 11.5 8 11.5C8.55228 11.5 9 11.0523 9 10.5C9 9.94772 8.55228 9.5 8 9.5ZM8 2C6.89543 2 6 2.89543 6 4V6H10V4C10 2.89543 9.10457 2 8 2Z"/></svg>`))
)

func newNativeApp(build buildInfo, pinned bool) *nativeApp {
	return &nativeApp{
		build:        build,
		pinned:       pinned,
		assets:       newThumbCache(128 << 20),
		page:         ui.NewSignal(nativePagePets),
		rev:          ui.NewSignal(0),
		settingsTab:  settingsPageData,
		settingsOpen: ui.NewSignal(false),
		splashDone:   ui.NewSignal(false),
		selectOpen:   map[string]bool{},
		updateOpen:   ui.NewSignal(false),
		petsState: nativePetsState{
			selectedByHouse: map[string]string{},
			filter:          newFilterState(),
			sort:            "box",
			assignments:     map[string]bool{},
			filterOpen:      ui.NewSignal(false),
			housePickerOpen: ui.NewSignal(false),
			detailOpen:      true,
			sections: map[string]bool{
				"skills":  true,
				"six":     false,
				"genes":   false,
				"talents": true,
				"labor":   true,
			},
		},
		homeState: nativeHomeState{
			productionOpen: ui.NewSignal(false),
		},
		catalogState: nativeCatalogState{
			filterOpen: ui.NewSignal(false),
			configOpen: ui.NewSignal(false),
			detailOpen: ui.NewSignal(false),
			mapOpen:    ui.NewSignal(false),
		},
		starState:     newNativeStarState(),
		releaseConfig: defaultReleaseConfig(),
		storage:       nativeStorageState{group: "all", detailOpen: ui.NewSignal(false)},
		craft:         nativeCraftState{tier: "全部", facility: "all", detailOpen: ui.NewSignal(false)},
	}
}

func nativePaletteFor(dark bool) nativePalette {
	if dark {
		return nativePalette{
			canvas:     s.Hex("#141416"),
			paper:      s.Hex("#1c1c1f"),
			surface:    s.Hex("#252529"),
			hover:      s.Hex("#303036"),
			ink:        s.Hex("#f5f5f7"),
			muted:      s.Hex("#aaaab5"),
			line:       s.Hex("#35353b"),
			accent:     s.Hex("#f27b8e"),
			accentFill: s.Hex("#ae2e43"),
			accentSoft: s.Hex("#3b242d"),
			warn:       s.Hex("#e0b072"),
			warnSoft:   s.Hex("#372a19"),
		}
	}
	return nativePalette{
		canvas:     s.Hex("#f4f4f6"),
		paper:      s.Hex("#ffffff"),
		surface:    s.Hex("#f0f0f3"),
		hover:      s.Hex("#eaeaee"),
		ink:        s.Hex("#1d1d1f"),
		muted:      s.Hex("#595960"),
		line:       s.Hex("#e0e0e5"),
		accent:     s.Hex("#bd354b"),
		accentFill: s.Hex("#ae2e43"),
		accentSoft: s.Hex("#fbeaf0"),
		warn:       s.Hex("#a5661b"),
		warnSoft:   s.Hex("#fdf3e3"),
	}
}

func nativeTheme(p nativePalette, dark bool) *ui.Theme {
	var t *ui.Theme
	if dark {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	t.Background = p.canvas
	t.Surface = p.paper
	t.SurfaceHover = p.hover
	t.SurfacePressed = p.hover
	t.Border = p.line
	t.Text = p.ink
	t.TextMuted = p.muted
	t.Accent = p.accent
	t.AccentHover = p.accent
	t.AccentPressed = p.accentFill
	t.AccentText = s.Hex("#ffffff")
	t.Selection = p.accentSoft
	t.Focus = p.accent
	t.Radius = 12
	t.Spacing = 4
	t.FontSize = 14
	// main 的样式表是 Inter, "Segoe UI", "Microsoft YaHei UI"：
	// 拉丁字母和数字走 Segoe UI，中文再回退到雅黑。MyGo 的字体列表支持逗号回退。
	t.Font = "Inter, Segoe UI, Microsoft YaHei UI, sans-serif"
	return t
}

func (a *nativeApp) view() {
	c := ui.Current()
	a.viewportHeight = c.Size().Get().Height
	// 1.0 的视图只运行一次：窗口尺寸变化时按新宽度重建，卡片列数和详情栏才会跟着走。
	ui.Watch(func() float32 { return c.Size().Get().Width }, func(w, prev float32) {
		if w != prev {
			a.invalidate()
		}
	})
	dark := c.Theme() != nil && c.Theme().Dark
	a.dark = dark
	a.pal = nativePaletteFor(dark)
	c.SetTheme(nativeTheme(a.pal, dark))
	// 小屋卡片切换的动画值挂在根视图上创建，避免随页面 Dynamic 重建被回收。
	if a.petsHouseSlide == nil {
		a.petsHouseSlide = ui.NewAnimated(1, ui.Animation{Duration: 190 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)})
	}
	if a.petDetailIn == nil {
		a.petDetailIn = ui.NewAnimated(1, ui.Animation{Duration: 190 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)})
		a.petDetailEnterAlpha = 1
	}
	if a.petCardsIn == nil {
		a.petCardsIn = ui.NewAnimated(1, ui.Animation{Duration: 190 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)})
	}
	if a.panelIn == nil {
		a.panelIn = ui.NewAnimated(1, ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.CubicBezier(.2, .8, .2, 1)})
	}
	if a.toastIn == nil {
		a.toastIn = ui.NewAnimated(0, ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)})
	}
	if a.pinTilt == nil {
		tilt := float32(-45)
		if a.pinned {
			tilt = 0
		}
		a.pinTilt = ui.NewAnimated(tilt, ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(.22, .8, .24, 1)})
	}

	// 上次退出时实时是开的：等窗口就绪后接着轮询。
	if a.petsState.live {
		a.startLiveWatcher()
	}

	// 外壳固定，页面层只按 page 重建；页内数据仍由 rev 重建。
	// 这样切页时旧页能按 s.Exit 退场、新页按 s.Enter 入场，筛选和搜索不会重播转场。
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(a.pal.canvas), s.Overflow(s.Clip)).Children(func() {
		ui.Dynamic(func() {
			_ = a.page.Get()
			_ = a.rev.Get()
			a.topBar()
		})
		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).ChildExit(s.Dynamic(func() s.Attr {
			// 旧页往新页来的反方向退场，方向按真正切页的那一刻算。
			dir := a.pageDirection
			if dir == 0 {
				dir = 1
			}
			return s.Of(s.TranslatePercent(float32(-dir)*10, 0), s.Opacity(0))
		})).Children(func() {
			ui.DynamicOn(func() int { return int(a.page.Get()) }, func(value int) {
				a.pageSurface(nativePage(value))
			})
		})
	})

	// 全部弹窗挂在 rev 重建之外：弹窗内切菜单、改开关或搜索只重建面板内容，
	// 不再销毁重挂 DialogBase 导致遮罩和面板重播入场动画。
	a.mountedDialog(a.petsState.filterOpen, a.petFilterPage)
	a.petHousePickerModal()
	a.mountedDialog(a.catalogState.filterOpen, a.catalogFilterDialog)
	a.mountedDialog(a.catalogState.configOpen, a.catalogConfigDialog)
	a.mountedDialog(a.catalogState.detailOpen, a.catalogDetailDialog)
	a.mountedDialog(a.catalogState.mapOpen, a.catalogMapDialog)

	ui.Dynamic(func() {
		_ = a.rev.Get()
		a.updateModal()
		a.starDetailModal()
	})
	// 设置弹窗放在 rev 重建之外：设置页签、搜索和主题切换只重建弹窗内容，
	// 不再把 Dialog 面板整个换掉重播一次“从齿轮长出”的动画。
	a.settingsModal()
	a.toastOverlay()
	a.splashOverlay()
}

func (a *nativeApp) mountedDialog(open *ui.Signal[bool], render func(panel ui.Element)) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		a.styleGlassDialogBackdrop(backdrop)
		styleDialogPanelMotion(panel)
		panel.Style(s.Background(s.Transparent), s.Padding(0)).Children(func() {
			ui.Dynamic(func() {
				_ = a.rev.Get()
				inner := ui.Column()
				render(inner)
			})
		})
	})
}

// pageSurface 是一级页的转场壳。main 里目标在右侧时 direction=-1，
// 新页从左侧整幅盖入；目标在左侧时从右侧盖入，阴影也跟着方向翻转。
func (a *nativeApp) pageSurface(page nativePage) {
	dir := a.pageDirection
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(a.pal.canvas),
		s.Overflow(s.Clip),
		ui.Animate(pageSwapMotion),
	}
	// 首屏没有入场方向；第一次切页时退出方向由外层 ChildExit 按切页那一刻补上。
	if dir != 0 {
		shadowX := float32(dir) * 18
		attrs = append(attrs,
			s.Enter(
				s.TranslatePercent(float32(dir)*10, 0),
				s.Shadow(s.BoxShadow{X: shadowX, Y: 0, Blur: 32, Color: s.RGBA(0, 0, 0, 0.12)}),
			),
		)
	}
	ui.Column().Style(attrs...).Children(func() {
		ui.Dynamic(func() {
			_ = a.rev.Get()
			switch page {
			case nativePagePets:
				a.petsPage()
			case nativePageCatalog:
				a.catalogPage()
			case nativePageHome:
				a.homePage()
			case nativePageCraft:
				a.craftPage()
			case nativePageStorage:
				a.storagePage()
			}
		})
	})
}

// scrollState 为长列表和详情卡保留一份跨重建的滚动位置。key 在页面内
// 稳定；详情类 key 带上当前对象 id，换对象时从顶部重新开始。
func (a *nativeApp) scrollState(key string) *ui.ScrollState {
	if a.scrolls == nil {
		a.scrolls = map[string]*ui.ScrollState{}
	}
	if st := a.scrolls[key]; st != nil {
		return st
	}
	st := ui.NewScrollState()
	a.scrolls[key] = st
	return st
}

// invalidate 让当前页整页重建：1.0 的视图只运行一次，筛选、排序这类
// 直接读结构体字段的旧代码要靠这次重建才能把结果画出来。
func (a *nativeApp) invalidate() {
	a.searchRefocus = ""
	a.rev.Update(func(v int) int { return v + 1 })
}

// invalidateSearch 只在搜索内容变化时重绘，并允许同一个搜索框在重建后拿回焦点。
// 其他 invalidate 会清掉这个标记，所以点 chip、切页时焦点不会被搜索框抢回去。
func (a *nativeApp) invalidateSearch(key string) {
	a.searchRefocus = key
	a.rev.Update(func(v int) int { return v + 1 })
}

func (a *nativeApp) setPage(page nativePage) {
	if prev := a.page.Peek(); prev != page {
		// main 的 tabMotionDirection：目标在右边时 -1，目标在左边时 1。
		if page > prev {
			a.pageDirection = -1
		} else {
			a.pageDirection = 1
		}
		a.innerDirection = 0
		a.searchRefocus = ""
		a.selectOpen = map[string]bool{}
		a.page.Set(page)
		if name := nativePageKey(page); name != "" && a.settings.LastPage != name {
			a.settings.LastPage = name
			_ = (SettingsService{}).Save(a.settings)
		}
	}
	if page != nativePageCraft {
		a.craft.tierOpen = false
	}
	// 旧版只在「我的奇波 / 图鉴」页挂着实时轮询，离开就停。
	if a.petsState.live {
		if page == nativePagePets || page == nativePageCatalog {
			a.startLiveWatcher()
		} else {
			a.stopLiveWatcher()
		}
	}
}

func (a *nativeApp) detailCloseButton(action func()) {
	b := closeButton().Label("关闭").Style(s.Width(28), s.Height(28), s.Radius(14), s.Background(s.RGBA(128, 128, 128, 0.09)), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.RGBA(128, 128, 128, 0.16)))).Children(func() {
		ui.Icon(iconClose).Style(s.Width(15), s.Height(15), s.TextColor(a.pal.muted))
	})
	b.OnClick(func() {
		action()
	})
}

// detailPanelMaxHeight mirrors main's `max-height: calc(100vh - 96px)`.
func (a *nativeApp) detailPanelMaxHeight() float32 {
	h := a.viewportHeight - 96
	if h < 320 {
		h = 320
	}
	return h
}

func (a *nativeApp) topBar() {
	ui.Row().Style(s.Height(60), s.Width(s.Fill), s.Padding(9, 22, 9, 26), s.Gap(18), s.Align(s.Center), s.Background(a.pal.canvas), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			if bmp := a.iconBitmap(a.currentIconVariant(), 64); bmp != nil {
				ui.Image(bmp).Fit(ui.Contain).Style(s.Width(28), s.Height(28), s.Radius(7), s.NoShrink(true))
			}
			ui.Text("小玉工具箱").Style(s.FontSize(14), s.FontWeight(s.Bold))
			ui.Text(a.build.Display).Style(s.FontSize(11), s.TextColor(a.pal.muted))
		})
		ui.Row().Style(s.Background(a.pal.surface), s.Radius(14), s.Padding(3), s.Gap(3), s.Align(s.Center)).Children(func() {
			a.topTab("我的奇波", nativePagePets)
			a.topTab("图鉴", nativePageCatalog)
			a.topTab("烹饪", nativePageHome)
			a.topTab("加工", nativePageCraft)
			a.topTab("仓库", nativePageStorage)
		})
		ui.Box().Style(s.Grow(1))
		ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
			a.refreshButton()
			a.pinButton()
			a.settingsAnchor = a.settingsButton()
			ui.Box().Style(s.Width(1), s.Height(22), s.Background(a.pal.line), s.Margin(6, 8, 6, 4))
			a.iconButton(iconMinimize, "最小化", false, func() {
				if a.win != nil {
					a.win.Minimize()
				}
			})
			maxIcon, maxLabel := iconMaximize, "最大化"
			if a.win != nil && a.win.IsMaximized() {
				maxIcon, maxLabel = iconRestore, "还原"
			}
			a.iconButton(maxIcon, maxLabel, false, func() {
				if a.win != nil {
					a.win.ToggleMaximize()
					a.invalidate()
				}
			})
			a.iconButton(iconClose, "关闭", false, func() {
				if a.win != nil {
					a.win.Close()
				}
			})
		})
	})
}

func (a *nativeApp) topTab(label string, page nativePage) {
	selected := a.page.Get() == page
	text := a.pal.muted
	textAttrs := []s.Attr{s.Position(s.Relative), s.ZIndex(1), s.FontSize(13)}
	if selected {
		text = a.pal.accent
		textAttrs = append(textAttrs, s.FontWeight(s.Bold))
	}
	textAttrs = append(textAttrs, s.TextColor(text))
	style := []s.Attr{s.Position(s.Relative), s.Padding(7, 13), s.Radius(9), s.Background(s.Transparent)}
	if !selected {
		style = append(style, s.Hover(s.Background(a.pal.hover), s.TextColor(a.pal.ink)))
	}
	b := motionButton().Style(style...).Children(func() {
		if selected {
			a.selectionPill("top-nav", 9, a.pal.paper, selectionPillMotion, s.Shadow(pillIndicatorShadow))
		}
		ui.Text(label).Style(textAttrs...)
	})
	b.OnClick(func() {
		a.setPage(page)
	})
}

func nativePageKey(page nativePage) string {
	switch page {
	case nativePagePets:
		return "pets"
	case nativePageCatalog:
		return "catalog"
	case nativePageHome:
		return "home"
	case nativePageCraft:
		return "craft"
	case nativePageStorage:
		return "storage"
	}
	return ""
}

func parseNativePageKey(name string) (nativePage, bool) {
	switch name {
	case "pets":
		return nativePagePets, true
	case "catalog":
		return nativePageCatalog, true
	case "home":
		return nativePageHome, true
	case "craft":
		return nativePageCraft, true
	case "storage":
		return nativePageStorage, true
	}
	return nativePagePets, false
}

const (
	// 涟漪一圈 1.4s；加载至少转满一圈。
	refreshRippleCycle = 1.4
	refreshSpinMinimum = 1400 * time.Millisecond
	// 结束后定格停留时间，再淡回箭头。
	refreshHoldSuccess = 1000 * time.Millisecond
	refreshHoldError   = 1400 * time.Millisecond
	refreshRingSize    = 22.0
	refreshRingStroke  = 2.5
)

// refreshButton 是右上角的通用刷新：空闲箭头，加载涟漪，结束定格对勾或叉。
func (a *nativeApp) refreshButton() {
	b := motionButton().Style(s.Width(36), s.Height(36), s.Radius(8), s.Background(s.Transparent), s.Hover(s.Background(a.pal.hover))).Children(func() {
		ui.Box().Style(s.Width(36), s.Height(36), s.Position(s.Relative)).Children(func() {
			fade := a.refreshFade
			if fade < 1 {
				ui.Icon(iconRefresh).Style(
					s.Position(s.Absolute), s.Left(9.5), s.Top(9.5),
					s.Width(17), s.Height(17), s.TextColor(a.pal.muted), s.Opacity(1-fade))
			}
			if fade > 0 {
				a.refreshIndicator(fade)
			}
		})
	})
	b.Label("刷新数据")
	b.OnClick(a.refreshData)
}

// refreshIndicator 按状态画涟漪、定格圆环与对勾/叉。
func (a *nativeApp) refreshIndicator(fade float32) {
	rose := s.Hex("#f43f5e")
	red := s.Hex("#ef4444")
	const center = 18.0
	t := a.refreshT
	switch a.refreshPhase {
	case "loading":
		for i := 0; i < 2; i++ {
			p := math.Mod(float64(t)/refreshRippleCycle+float64(i)*0.5, 1)
			scale := 0.12 + 0.88*float64(cubicY(float32(p), 0, 0.2, 0.8, 1))
			size := refreshRingSize * scale
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(float32(center-size/2)), s.Top(float32(center-size/2)),
				s.Width(float32(size)), s.Height(float32(size)), s.Radius(999),
				s.BorderWidth(refreshRingStroke), s.BorderColor(rose),
				s.Opacity(fade*float32(1-p)),
			)
		}
	case "success", "error":
		color := rose
		if a.refreshPhase == "error" {
			color = red
		}
		// 圆环弹性放大：0.65 → 1，0.5s，带回弹。
		ringScale := 0.65 + 0.35*cubicY(minF32(t/0.5, 1), 0.34, 1, 0.56, 1)
		size := refreshRingSize * float64(ringScale)
		dx := float32(0)
		if a.refreshPhase == "error" {
			dx = refreshShake(t)
		}
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Left(float32(center-size/2)+dx), s.Top(float32(center-size/2)),
			s.Width(float32(size)), s.Height(float32(size)), s.Radius(999),
			s.BorderWidth(refreshRingStroke), s.BorderColor(color), s.Opacity(fade),
		)
		// 对勾/叉弹入：0.12s 后开始，0.3s 到 1。
		glyph := iconCheck
		if a.refreshPhase == "error" {
			glyph = iconCross
		}
		if pop := cubicY(minF32((t-0.12)/0.3, 1), 0.34, 1.2, 0.64, 1); t > 0.12 && pop > 0 {
			ui.Icon(glyph).Style(
				s.Position(s.Absolute), s.Left(center-7+dx), s.Top(center-7),
				s.Width(14), s.Height(14), s.TextColor(color),
				s.Opacity(fade*pop), s.Scale(0.6+0.4*pop))
		}
	}
}

// refreshShake 复刻 0.42s 的横向抖动，0.1s 后开始。
func refreshShake(t float32) float32 {
	u := (t - 0.1) / 0.42
	if u < 0 || u > 1 {
		return 0
	}
	switch {
	case u < 0.2:
		return -4 * (u / 0.2)
	case u < 0.4:
		return -4 + 8*((u-0.2)/0.2)
	case u < 0.6:
		return 4 - 7*((u-0.4)/0.2)
	case u < 0.8:
		return -3 + 5*((u-0.6)/0.2)
	}
	return 2 - 2*((u-0.8)/0.2)
}

func minF32(v, limit float32) float32 {
	if v < 0 {
		return 0
	}
	if v > limit {
		return limit
	}
	return v
}

// cubicY 求 cubic-bezier(x1,y1,x2,y2) 在 x 处的 y；y 可超过 1（回弹用）。
func cubicY(x, x1, y1, x2, y2 float32) float32 {
	curve := func(t, c1, c2 float32) float32 {
		u := 1 - t
		return 3*u*u*t*c1 + 3*u*t*t*c2 + t*t*t
	}
	slope := func(t, c1, c2 float32) float32 {
		u := 1 - t
		return 3*u*u*c1 + 6*u*t*(c2-c1) + 3*t*t*(1-c2)
	}
	t := x
	for i := 0; i < 8; i++ {
		d := slope(t, x1, x2)
		if d == 0 {
			break
		}
		t -= (curve(t, x1, x2) - x) / d
		t = clampSpinner(t)
	}
	return curve(t, y1, y2)
}

func clampSpinner(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// refreshData 按当前数据源刷新：插件启用时走游戏采集，否则重读本地 JSON。
func (a *nativeApp) refreshData() {
	if a.refreshBusy || a.petPluginRefreshing {
		return
	}
	a.refreshStarted = time.Now()
	a.refreshBusy = true
	a.beginRefreshPhase("loading")
	if a.settings.PetPluginEnabled {
		a.refreshMyPets()
		return
	}
	a.loadLocalData()
	a.startLiveWatcher()
	a.finishRefresh(false, nil)
}

// beginRefreshPhase 切到某个刷新状态并（必要时）启动帧循环。
func (a *nativeApp) beginRefreshPhase(phase string) {
	a.refreshPhase = phase
	a.refreshT = 0
	if phase == "loading" {
		a.refreshFade = 0
	} else {
		a.refreshFade = 1
	}
	if a.refreshLoop || a.win == nil {
		return
	}
	a.refreshLoop = true
	go func() {
		last := time.Now()
		for {
			time.Sleep(16 * time.Millisecond)
			now := time.Now()
			dt := float32(now.Sub(last).Seconds())
			last = now
			t := a.refreshT + dt
			fade := a.refreshFade
			phase := a.refreshPhase
			switch phase {
			case "loading":
				fade = minF32(fade+dt/0.09, 1)
			case "success", "error":
				hold := float32(refreshHoldSuccess.Seconds())
				if phase == "error" {
					hold = float32(refreshHoldError.Seconds())
				}
				if t > hold {
					fade = maxF32(fade-dt/0.12, 0)
				}
			default:
				if fade <= 0 {
					return
				}
			}
			done := (phase == "success" || phase == "error") && fade <= 0
			a.win.Update(func() {
				a.refreshT = t
				a.refreshFade = fade
				if done {
					a.refreshPhase = ""
					a.refreshT = 0
					a.refreshLoop = false
				}
				a.invalidate()
			})
			if done {
				return
			}
		}
	}()
}

// finishRefresh 收尾：先保证加载状态至少一个涟漪周期，再定格兰或叉，之后淡回箭头。
func (a *nativeApp) finishRefresh(fail bool, after func()) {
	go func() {
		if remain := refreshSpinMinimum - time.Since(a.refreshStarted); remain > 0 {
			time.Sleep(remain)
		}
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			a.refreshBusy = false
			a.petPluginRefreshing = false
			phase := "success"
			if fail {
				phase = "error"
			}
			a.beginRefreshPhase(phase)
			if after != nil {
				after()
			}
			a.invalidate()
		})
	}()
}

func maxF32(v, limit float32) float32 {
	if v > limit {
		return v
	}
	return limit
}

// pinButton 照 main 的 .pin-trigger：未钉住时图钉斜放 -45°、中性色；
// 钉住后转正、换成强调色和强调底色。状态以窗口实际返回为准。
func (a *nativeApp) pinButton() {
	if a.pinTilt == nil {
		a.pinTilt = ui.NewAnimated(-45, ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(.22, .8, .24, 1)})
	}
	color := a.pal.muted
	background := s.Transparent
	hover := a.pal.hover
	if a.pinned {
		color = a.pal.accent
		background = a.pal.accentSoft
		hover = a.pal.accentSoft
	}
	b := motionButton().Style(s.Width(36), s.Height(36), s.Radius(8), s.Background(background), s.Hover(s.Background(hover))).Children(func() {
		ui.Icon(iconPin).Style(s.Width(17), s.Height(17), s.TextColor(color), s.Rotate(a.pinTilt.Get()))
	})
	b.Label("窗口置顶")
	b.OnClick(func() {
		next := !a.pinned
		actual := next
		if a.win != nil {
			a.win.SetAlwaysOnTop(next)
			actual = a.win.IsAlwaysOnTop()
		}
		a.pinned = actual
		if actual {
			a.pinTilt.Set(0)
		} else {
			a.pinTilt.Set(-45)
		}
		if err := writeAlwaysOnTop(actual); err != nil {
			log.Printf("无法保存置顶状态：%v", err)
		}
		a.invalidate()
	})
}

// settingsButton 照 main 的 settings-trigger：齿轮旁在 ready/applied 时点一颗
// 7×7 的绿色更新提示点。
func (a *nativeApp) settingsButton() ui.Element {
	showDot := a.updateStatus.State == "ready" || a.updateStatus.State == "applied"
	b := motionButton().Style(s.Width(36), s.Height(36), s.Radius(8), s.Background(s.Transparent), s.Hover(s.Background(a.pal.hover))).Children(func() {
		ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(iconGear).Style(s.Width(17), s.Height(17), s.TextColor(a.pal.muted))
			if showDot {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.NoShrink(true), s.Background(s.Hex("#3f8a63")))
			}
		})
	})
	b.Label("设置")
	b.OnClick(func() {
		a.openSettings()
	})
	return b
}

func (a *nativeApp) iconButton(icon *ui.SVG, label string, active bool, action func()) ui.Element {
	color := a.pal.muted
	if active {
		color = a.pal.accent
	}
	b := motionButton().Style(s.Width(36), s.Height(36), s.Radius(8), s.Background(s.Transparent), s.Hover(s.Background(a.pal.hover))).Children(func() {
		ui.Icon(icon).Style(s.Width(17), s.Height(17), s.TextColor(color))
	})
	b.Label(label)
	b.OnClick(func() {
		action()
	})
	return b
}

func (a *nativeApp) image(path string, w, h float32, fallback string) {
	if bmp := a.assets.pixelBitmap(path, int(max32(w, h))); bmp != nil {
		ui.Image(bmp).Fit(ui.Contain).Style(s.Width(w), s.Height(h))
		return
	}
	ui.Box().Style(s.Width(w), s.Height(h), s.Background(a.pal.surface), s.Radius(10), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(fallback).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(a.pal.muted))
	})
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func nativeInitial(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "?"
	}
	r := []rune(name)
	if len(r) == 0 {
		return "?"
	}
	return string(r[0])
}
