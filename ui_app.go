package main

import (
	"image"
	"strings"
	"time"

	"github.com/egoist/mygo"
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
	canvas     ui.Color
	paper      ui.Color
	surface    ui.Color
	hover      ui.Color
	ink        ui.Color
	muted      ui.Color
	line       ui.Color
	accent     ui.Color
	accentFill ui.Color
	accentSoft ui.Color
	petHero    ui.Color
}

type nativeStorageState struct {
	query    string
	group    string
	mode     int
	selected string
	grid     ui.GridState
	list     ui.ListState
}

type nativeCraftState struct {
	query    string
	facility string
	tier     string
	mode     int
	selected string
	grid     ui.GridState
	list     ui.ListState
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

type nativePetsState struct {
	tab         int
	query       string
	selected    string
	sort        string
	box         string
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
	build  buildInfo
	win    *mygo.Window
	pinned bool

	page         nativePage
	settingsOpen bool
	pal          nativePalette
	assets       *thumbCache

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
		build:  build,
		pinned: pinned,
		assets: newThumbCache(128 << 20),
		page:   nativePagePets,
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
			canvas:     ui.Hex("#141416"),
			paper:      ui.Hex("#1c1c1f"),
			surface:    ui.Hex("#252529"),
			hover:      ui.Hex("#303036"),
			ink:        ui.Hex("#f5f5f7"),
			muted:      ui.Hex("#aaaab5"),
			line:       ui.Hex("#35353b"),
			accent:     ui.Hex("#f27b8e"),
			accentFill: ui.Hex("#ae2e43"),
			accentSoft: ui.Hex("#3b242d"),
			petHero:    ui.Hex("#20282c"),
		}
	}
	return nativePalette{
		canvas:     ui.Hex("#f4f4f6"),
		paper:      ui.Hex("#ffffff"),
		surface:    ui.Hex("#f0f0f3"),
		hover:      ui.Hex("#eaeaee"),
		ink:        ui.Hex("#1d1d1f"),
		muted:      ui.Hex("#595960"),
		line:       ui.Hex("#e0e0e5"),
		accent:     ui.Hex("#bd354b"),
		accentFill: ui.Hex("#ae2e43"),
		accentSoft: ui.Hex("#fbeaf0"),
		petHero:    ui.Hex("#edf5f8"),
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
	t.AccentText = ui.Hex("#ffffff")
	t.Selection = p.accentSoft
	t.Focus = p.accent
	t.Radius = 12
	t.Spacing = 4
	t.FontSize = 14
	t.Font = "Microsoft YaHei UI"
	return t
}

func (a *nativeApp) view(c *ui.Context) {
	dark := c.Theme() != nil && c.Theme().Dark
	a.dark = dark
	a.pal = nativePaletteFor(dark)
	c.SetTheme(nativeTheme(a.pal, dark))

	// 上次退出时实时是开的：等窗口就绪后接着轮询。
	if a.petsState.live {
		a.startLiveWatcher()
	}

	if a.petsState.filterOpen {
		open := true
		ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, 0.42))
			a.petFilterPage(c, panel)
		})
		a.petsState.filterOpen = a.petsState.filterOpen && open
	}

	if a.catalogState.filterOpen {
		open := true
		ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, 0.42))
			a.catalogFilterDialog(c, panel)
		})
		a.catalogState.filterOpen = a.catalogState.filterOpen && open
	}

	if a.catalogState.configOpen {
		open := true
		ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, 0.42))
			a.catalogConfigDialog(c, panel)
		})
		a.catalogState.configOpen = a.catalogState.configOpen && open
		if !a.catalogState.configOpen {
			a.catalogState.configDraft = nil
		}
	}

	if a.catalogState.detailOpen {
		open := true
		ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, 0.42))
			a.catalogDetailDialog(c, panel)
		})
		a.catalogState.detailOpen = a.catalogState.detailOpen && open
	}

	if a.catalogState.mapOpen {
		open := true
		ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, 0.42))
			a.catalogMapDialog(c, panel)
		})
		a.catalogState.mapOpen = a.catalogState.mapOpen && open
	}

	if a.petsOptions.open {
		open := true
		ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, 0.42))
			a.petOptionsPage(c, panel)
		})
		a.petsOptions.open = a.petsOptions.open && open
	}

	ui.Column(c).Fill().Background(a.pal.canvas).Clip().Children(func() {
		a.topBar(c)
		ui.Box(c).Grow(1).MinHeight(0).Clip().Children(func() {
			switch a.page {
			case nativePagePets:
				a.petsPage(c)
			case nativePageCatalog:
				a.catalogPage(c)
			case nativePageHome:
				a.homePage(c)
			case nativePageCraft:
				a.craftPage(c)
			case nativePageStorage:
				a.storagePage(c)
			}
		})
	})
	a.settingsModal(c)
	a.starDetailModal(c)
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

func (a *nativeApp) topBar(c *ui.Context) {
	ui.Row(c).Height(60).FillWidth().Padding(9, 22, 9, 36).Gap(18).AlignItems(ui.Center).
		Background(a.pal.canvas).BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).DragWindow().Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			if bmp := a.assets.bitmap("web/data/art/500609.png", 64); bmp != nil {
				ui.Image(c, bmp).Size(32, 32).Radius(9).Background(a.pal.surface)
			}
			ui.Text(c, "小玉工具箱").FontSize(14).Bold()
			ui.Text(c, a.build.Display).FontSize(11).TextColor(a.pal.muted)
		})
		ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
			a.topTab(c, "我的奇波", nativePagePets)
			a.topTab(c, "图鉴", nativePageCatalog)
			a.topTab(c, "烹饪", nativePageHome)
			a.topTab(c, "加工", nativePageCraft)
			a.topTab(c, "仓库", nativePageStorage)
		})
		ui.Box(c).Grow(1)
		ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
			a.iconButton(c, iconPin, "窗口置顶", a.pinned, func() {
				a.pinned = !a.pinned
				if a.win != nil {
					a.win.SetAlwaysOnTop(a.pinned)
				}
			})
			a.iconButton(c, iconGear, "设置", false, func() { a.settingsOpen = true })
			ui.Box(c).Width(1).Height(22).Background(a.pal.line).Margin(6, 8, 6, 4)
			a.iconButton(c, iconMinimize, "最小化", false, func() {
				if a.win != nil {
					a.win.Minimize()
				}
			})
			a.iconButton(c, iconMaximize, "最大化", false, func() {
				if a.win != nil {
					a.win.ToggleMaximize()
				}
			})
			a.iconButton(c, iconClose, "关闭", false, func() {
				if a.win != nil {
					a.win.Close()
				}
			})
		})
	})
}

func (a *nativeApp) topTab(c *ui.Context, label string, page nativePage) {
	selected := a.page == page
	bg := ui.Transparent
	text := a.pal.muted
	if selected {
		bg = a.pal.paper
		text = a.pal.ink
	}
	b := ui.ButtonBase(c).Padding(7, 13).Radius(9).Background(bg).Children(func() {
		ui.Text(c, label).FontSize(13).TextColor(text)
	})
	if b.Hovered() && !selected {
		b.Background(a.pal.hover)
	}
	if selected {
		b.Shadow(0, 1, 3, 0, ui.RGBA(21, 21, 34, 0.08))
	}
	if b.Clicked() {
		a.setPage(page)
	}
}

func (a *nativeApp) iconButton(c *ui.Context, icon *ui.SVG, label string, active bool, action func()) {
	color := a.pal.muted
	if active {
		color = a.pal.accent
	}
	b := ui.ButtonBase(c).Size(30, 30).Radius(8).Background(ui.Transparent).Children(func() {
		ui.Icon(c, icon).Size(17, 17).TextColor(color)
	})
	if b.Hovered() {
		b.Background(a.pal.hover)
	}
	if b.Clicked() {
		action()
	}
}

func (a *nativeApp) settingsModal(c *ui.Context) {
	if !a.settingsOpen {
		return
	}
	ui.Modal(c, &a.settingsOpen, func() {
		ui.Column(c).Width(540).Padding(24).Gap(14).Background(a.pal.paper).Border(1, a.pal.line).Radius(20).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "设置").FontSize(21).Bold()
				ui.Box(c).Grow(1)
				if ui.Button(c, "关闭").Clicked() {
					a.settingsOpen = false
				}
			})
			ui.Text(c, "原生界面正在迁移；这里先保留数据状态和版本信息。").FontSize(13).TextColor(a.pal.muted)
			a.settingLine(c, "版本", a.build.Display)
			a.settingLine(c, "库存文件", nativeMaskPath(a.settings.InventoryJSON))
			if path, err := readPetConfig(); err == nil {
				a.settingLine(c, "奇波文件", nativeMaskPath(path))
			}
			a.settingLine(c, "库存状态", a.dataStatus(a.inventory != nil, a.inventoryErr))
			a.settingLine(c, "加工数据", a.dataStatus(a.crafting != nil, a.craftingErr))
			a.settingLine(c, "图鉴数据", a.dataStatus(a.catalog != nil, a.catalogErr))
		})
	})
}

func (a *nativeApp) settingLine(c *ui.Context, label, value string) {
	if value == "" {
		value = "—"
	}
	ui.Column(c).Gap(3).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(a.pal.muted)
		ui.Text(c, value).FontSize(13)
	})
}

func (a *nativeApp) dataStatus(ok bool, err error) string {
	if ok {
		return "已载入"
	}
	if err != nil {
		return err.Error()
	}
	return "未载入"
}

func (a *nativeApp) image(c *ui.Context, path string, w, h float32, fallback string) {
	if bmp := a.assets.pixelBitmap(path, int(max32(w, h))); bmp != nil {
		ui.Image(c, bmp).Size(w, h).Fit(ui.Contain)
		return
	}
	ui.Box(c).Size(w, h).Background(a.pal.surface).Radius(10).Center().Children(func() {
		ui.Text(c, fallback).FontSize(18).Bold().TextColor(a.pal.muted)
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
