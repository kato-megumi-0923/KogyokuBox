package main

import (
	"image"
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
	petHero    s.Color
}

// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
type nativeStorageState struct {
	query      string
	group      string
	mode       int
	selected   string
	detailOpen bool
	grid       ui.GridState
	list       ui.ListState
}

// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
type nativeCraftState struct {
	query      string
	facility   string
	tier       string
	mode       int
	selected   string
	detailOpen bool
	grid       ui.GridState
	list       ui.ListState
}

// nativeCatalogFacet 是「配置筛选」里的一行：显示哪个 facet、是否展示。
type nativeCatalogFacet struct {
	Name    string `json:"name"`
	Visible bool   `json:"visible"`
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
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
	filterOpen     bool
	filterName     string
	filterDraft    map[string]bool
	filterDraftAll bool
	filterQuery    string
	filterList     ui.ListState

	// 配置筛选弹窗草稿
	configOpen  bool
	configDraft []nativeCatalogFacet

	selected   string
	detailOpen bool

	// 捕捉点位：分组展开状态与大地图弹窗
	captureExpanded map[string]bool
	mapOpen         bool
	mapPreview      *captureCrop
	mapTitle        string
	mapMeta         string

	// 家园配置
	guideTab    int
	guideTarget map[int]int
	guideOpen   map[string]bool
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
type nativePetsState struct {
	tab         int
	query       string
	selected    string
	sort        string
	box         string
	boxReady    bool
	release     string
	assignment  string
	live        bool
	filterOpen  bool
	detailOpen  bool
	filter      filterState
	filterDraft filterState
	menus       map[string]*ui.ListState
	sections    map[string]bool
	collection  collectionView
}

// nativePetsOptionsState 是「仓库选项」弹窗的草稿状态，关窗即丢。
type nativePetsOptionsState struct {
	open         bool
	tab          string
	query        string
	config       ReleaseConfig
	whitelist    []int
	exempt       map[string]bool
	exemptReset  bool
	speciesQuery string
	summaryOpen  bool
	gradeText    string
	laborText    string
	talentText   string
	speedText    string
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
type nativeHomeState struct {
	tab            int
	query          string
	list           ui.ListState
	foodFilter     int
	tier           string
	sortKey        string
	sortDesc       bool
	selected       string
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
	multiplier     float64
	multiApplied   float64
	productionOpen bool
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

	page                nativePage
	settingsOpen        bool
	settingsTab         string
	settingsQuery       string
	settingsStatus      DataSourceStatus
	settingsStatusReady bool
	settingsIconDraft   string
	settingsError       string
	updateOpen          bool
	updateChecking      bool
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

	petAnimKey   string
	petAnimStart time.Time
}

var (
	iconPin      = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 17v5"/><path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"/></svg>`))
	iconGear     = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/></svg>`))
	iconMinimize = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M6 12h12"/></svg>`))
	iconMaximize = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="6" y="6" width="12" height="12" rx="1.5"/></svg>`))
	iconClose    = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M6.5 6.5l11 11"/><path d="M17.5 6.5l-11 11"/></svg>`))
	iconLock     = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" xmlns="http://www.w3.org/2000/svg"><path fill="currentColor" d="M8 1C9.65685 1 11 2.34315 11 4V6C12.1046 6 13 6.89543 13 8V13C13 14.1046 12.1046 15 11 15H5C3.89543 15 3 14.1046 3 13V8C3 6.89543 3.89543 6 5 6V4C5 2.34315 6.34315 1 8 1ZM8 9.5C7.44772 9.5 7 9.94772 7 10.5C7 11.0523 7.44772 11.5 8 11.5C8.55228 11.5 9 11.0523 9 10.5C9 9.94772 8.55228 9.5 8 9.5ZM8 2C6.89543 2 6 2.89543 6 4V6H10V4C10 2.89543 9.10457 2 8 2Z"/></svg>`))
)

func newNativeApp(build buildInfo, pinned bool) *nativeApp {
	return &nativeApp{
		build:       build,
		pinned:      pinned,
		assets:      newThumbCache(128 << 20),
		page:        nativePagePets,
		settingsTab: settingsPageData,
		petsState: nativePetsState{
			filter:     newFilterState(),
			sort:       "box",
			detailOpen: true,
			sections: map[string]bool{
				"skills":  true,
				"six":     false,
				"genes":   false,
				"talents": true,
				"labor":   true,
			},
		},
		petsOptions:   nativePetsOptionsState{tab: "detail", config: defaultReleaseConfig()},
		starState:     newNativeStarState(),
		releaseConfig: defaultReleaseConfig(),
		storage:       nativeStorageState{group: "all"},
		craft:         nativeCraftState{tier: "全部", facility: "all"},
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
			petHero:    s.Hex("#20282c"),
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
		petHero:    s.Hex("#edf5f8"),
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
	t.Font = "Microsoft YaHei UI"
	return t
}

func (a *nativeApp) view() {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	_, a.viewportHeight = c.Size()
	dark := c.Theme() != nil && c.Theme().Dark
	a.dark = dark
	a.pal = nativePaletteFor(dark)
	c.SetTheme(nativeTheme(a.pal, dark))

	// 上次退出时实时是开的：等窗口就绪后接着轮询。
	if a.petsState.live {
		a.startLiveWatcher()
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.petsState.filterOpen {
		open := true
		// TODO(mygo 1.0): ui.DialogBase takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
		ui.DialogBase(&open, func(backdrop, panel ui.Element) {
			backdrop.Background(s.RGBA(0, 0, 0, 0.42))
			a.petFilterPage(panel)
		})
		a.petsState.filterOpen = a.petsState.filterOpen && open
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.catalogState.filterOpen {
		open := true
		// TODO(mygo 1.0): ui.DialogBase takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
		ui.DialogBase(&open, func(backdrop, panel ui.Element) {
			backdrop.Background(s.RGBA(0, 0, 0, 0.42))
			a.catalogFilterDialog(panel)
		})
		a.catalogState.filterOpen = a.catalogState.filterOpen && open
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.catalogState.configOpen {
		open := true
		// TODO(mygo 1.0): ui.DialogBase takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
		ui.DialogBase(&open, func(backdrop, panel ui.Element) {
			backdrop.Background(s.RGBA(0, 0, 0, 0.42))
			a.catalogConfigDialog(panel)
		})
		a.catalogState.configOpen = a.catalogState.configOpen && open
		if !a.catalogState.configOpen {
			a.catalogState.configDraft = nil
		}
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.catalogState.detailOpen {
		open := true
		// TODO(mygo 1.0): ui.DialogBase takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
		ui.DialogBase(&open, func(backdrop, panel ui.Element) {
			backdrop.Background(s.RGBA(0, 0, 0, 0.42))
			a.catalogDetailDialog(panel)
		})
		a.catalogState.detailOpen = a.catalogState.detailOpen && open
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.catalogState.mapOpen {
		open := true
		// TODO(mygo 1.0): ui.DialogBase takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
		ui.DialogBase(&open, func(backdrop, panel ui.Element) {
			backdrop.Background(s.RGBA(0, 0, 0, 0.42))
			a.catalogMapDialog(panel)
		})
		a.catalogState.mapOpen = a.catalogState.mapOpen && open
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.petsOptions.open {
		open := true
		// TODO(mygo 1.0): ui.DialogBase takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
		ui.DialogBase(&open, func(backdrop, panel ui.Element) {
			backdrop.Background(s.RGBA(0, 0, 0, 0.42))
			a.petOptionsPage(panel)
		})
		a.petsOptions.open = a.petsOptions.open && open
	}

	// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(a.pal.canvas), s.Overflow(s.Clip)).Children(func() {
		a.topBar()
		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
			switch a.page {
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
	a.settingsModal()
	a.updateModal()
	a.starDetailModal()
}

func (a *nativeApp) setPage(page nativePage) {
	a.page = page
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
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Padding(3, 9), s.Radius(9), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("×").Style(s.FontSize(16), s.LineHeight(1), s.TextColor(a.pal.muted))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		b.BorderColor(a.pal.accent)
	}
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
	// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Height(60), s.Width(s.Fill), s.Padding(9, 22, 9, 36), s.Gap(18), s.Align(s.Center), s.Background(a.pal.canvas), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if bmp := a.assets.bitmap(a.currentIconPath(), 64); bmp != nil {
				// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Image(bmp).Size(32, 32).Style(s.Radius(9), s.Background(a.pal.surface))
			}
			ui.Text("小玉工具箱").Style(s.FontSize(14), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(a.build.Display).Style(s.FontSize(11), s.TextColor(a.pal.muted))
		})
		ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
			a.topTab("我的奇波", nativePagePets)
			a.topTab("图鉴", nativePageCatalog)
			a.topTab("烹饪", nativePageHome)
			a.topTab("加工", nativePageCraft)
			a.topTab("仓库", nativePageStorage)
		})
		ui.Box().Style(s.Grow(1))
		ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
			a.iconButton(iconPin, "窗口置顶", a.pinned, func() {
				a.pinned = !a.pinned
				if a.win != nil {
					a.win.SetAlwaysOnTop(a.pinned)
				}
			})
			a.iconButton(iconGear, "设置", false, func() { a.openSettings() })
			// TODO(mygo 1.0): .Background(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(1), s.Height(22), s.Background(a.pal.line), s.Margin(6, 8, 6, 4))
			a.iconButton(iconMinimize, "最小化", false, func() {
				if a.win != nil {
					a.win.Minimize()
				}
			})
			a.iconButton(iconMaximize, "最大化", false, func() {
				if a.win != nil {
					a.win.ToggleMaximize()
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
	selected := a.page == page
	bg := s.Transparent
	text := a.pal.muted
	if selected {
		bg = a.pal.paper
		text = a.pal.ink
	}
	b := ui.ButtonBase().Style(s.Padding(7, 13), s.Radius(9), s.Background(bg)).Children(func() {
		// TODO(mygo 1.0): .TextColor(text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(13), s.TextColor(text))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() && !selected {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	if selected {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		b.Shadow(0, 1, 3, 0, s.RGBA(21, 21, 34, 0.08))
	}
	b.OnClick(func() {
		a.setPage(page)
	})
}

func (a *nativeApp) iconButton(icon *ui.SVG, label string, active bool, action func()) {
	color := a.pal.muted
	if active {
		color = a.pal.accent
	}
	b := ui.ButtonBase().Size(30, 30).Style(s.Radius(8), s.Background(s.Transparent)).Children(func() {
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(icon).Size(17, 17).Style(s.TextColor(color))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	b.OnClick(func() {
		action()
	})
}

func (a *nativeApp) image(path string, w, h float32, fallback string) {
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if bmp := a.assets.pixelBitmap(path, int(max32(w, h))); bmp != nil {
		ui.Image(bmp).Fit(ui.Contain).Size(w, h)
		return
	}
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Size(w, h).Style(s.Background(a.pal.surface), s.Radius(10), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(fallback).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(a.pal.muted))
	})
}

func max32(a, b float32) float32 {
	if a > b {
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
