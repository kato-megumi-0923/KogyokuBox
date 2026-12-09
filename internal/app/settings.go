package app

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	stdurl "net/url"
)

// UserSettings 原样沿用星原计算器的配置结构，字段名不改，
// 这样迁移过来的 settings.json 不用转换就能读。
type UserSettings struct {
	NormalPlots         int                `json:"normalPlots"`
	FertilePlots        int                `json:"fertilePlots"`
	PlotsSet            bool               `json:"plotsSet,omitempty"`
	FarmSpeedPct        float64            `json:"farmSpeedPct"`
	PlantPioneerPct     float64            `json:"plantPioneerPct"`
	WaterPioneerPct     float64            `json:"waterPioneerPct"`
	WaterSpeedPct       float64            `json:"waterSpeedPct"`
	SeedSavePct         float64            `json:"seedSavePct"`
	TechTool1           bool               `json:"techTool1"`
	TechTool2           bool               `json:"techTool2"`
	TechSoilLevel       int                `json:"techSoilLevel"`
	TechCookMaster      bool               `json:"techCookMaster"`
	TechCookTool1       bool               `json:"techCookTool1"`
	TechCookTool2       bool               `json:"techCookTool2"`
	HomeLevel           int                `json:"homeLevel"`
	CraftSpeedPct       float64            `json:"craftSpeedPct"`
	CraftTimeReductPct  float64            `json:"craftTimeReductPct"`
	MarketBoosts        map[string]float64 `json:"marketBoosts"`
	MarketDate          string             `json:"marketDate,omitempty"`
	TodayMarketTags     []string           `json:"todayMarketTags,omitempty"`
	TomorrowTags        []string           `json:"tomorrowMarketTags,omitempty"`
	Favorites           []string           `json:"favorites"`
	Inventory           map[string]int     `json:"inventory"`
	RecRarities         []string           `json:"recRarities"`
	RecRaritiesSet      bool               `json:"recRaritiesSet,omitempty"`
	RecBoostedOnly      bool               `json:"recBoostedOnly,omitempty"`
	PlanHours           int                `json:"planHours,omitempty"`
	RecUseStock         *bool              `json:"recUseStock,omitempty"`
	RecIncludeDailyShop *bool              `json:"recIncludeDailyShop,omitempty"`
	RecLimitAux         *bool              `json:"recLimitAux,omitempty"`
	InventoryJSON       string             `json:"inventoryJsonPath,omitempty"`

	// 原生版的界面偏好。main 把这几个放在 localStorage；纯 Go 窗口没有
	// 页面存储，就跟设置一起落在 settings.json，字段空缺时按默认值处理。
	Theme            string `json:"theme,omitempty"`
	PetArtStyle      string `json:"petArtStyle,omitempty"`
	IconVariant      string `json:"iconVariant,omitempty"`
	IconPixel        bool   `json:"iconPixel,omitempty"`
	LastPage         string `json:"lastPage,omitempty"`
	CraftView        string `json:"craftView,omitempty"`
	StorageView      string `json:"storageView,omitempty"`
	PetPluginPackage string `json:"petPluginPackage,omitempty"`
	PetPluginEnabled bool   `json:"petPluginEnabled,omitempty"`
	// PetPluginLastRead 记录上次插件采集成功的时间，用来在设置页展示真实状态；
	// 插件是短进程，没有长连接可探活，所以只记"上次成功"而不是"当前可用"。
	PetPluginLastRead string `json:"petPluginLastRead,omitempty"`
	// 游戏侧安装需要知道游戏主程序所在目录；只记录游戏目录，启动器不参与安装。
	PetPluginGameDir       string `json:"petPluginGameDir,omitempty"`
	PetPluginGameInstalled bool   `json:"petPluginGameInstalled,omitempty"`
	// 写入游戏目录时用的目录单独记一份，即使之后改了设置也能按原路径移除。
	PetPluginGameDirInstalled string `json:"petPluginGameDirInstalled,omitempty"`

	// 插件浮窗：开关、位置尺寸（跨重启记住）与热键。展开状态只在本次运行内记。
	OverlayEnabled bool   `json:"overlayEnabled,omitempty"`
	OverlayX       int    `json:"overlayX,omitempty"`
	OverlayY       int    `json:"overlayY,omitempty"`
	OverlayW       int    `json:"overlayW,omitempty"`
	OverlayH       int    `json:"overlayH,omitempty"`
	OverlaySized   bool   `json:"overlaySized,omitempty"`
	OverlayPinned  *bool  `json:"overlayPinned,omitempty"`
	OverlayHotkey  string `json:"overlayHotkey,omitempty"`
}

type SettingsService struct{}

// configRoot 是小玉工具箱自己的数据目录。
// 首个版本还没发，目录名先按产品走；读取时依次回退到计算器和更早的目录，
// 让老用户的田数、科技、库存导入路径不用重填。
func configRoot() string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return ""
	}
	return filepath.Join(local, "KogyokuBox")
}

func settingsPath() (string, error) {
	root := configRoot()
	if root == "" {
		return "", fmt.Errorf("无法定位本机数据目录")
	}
	return filepath.Join(root, "settings.json"), nil
}

func legacySettingsPaths() []string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return nil
	}
	return []string{
		filepath.Join(local, "AzurCalc", "settings.json"), filepath.Join(local, "HomesteadCalc", "settings.json"),
	}
}

func (SettingsService) Load() (UserSettings, error) {
	defaults := UserSettings{
		NormalPlots:   12,
		FertilePlots:  0,
		FarmSpeedPct:  0,
		CraftSpeedPct: 0,
		MarketBoosts:  map[string]float64{},
		Favorites:     []string{},
		Inventory:     map[string]int{},
	}
	path, err := settingsPath()
	if err != nil {
		return defaults, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		for _, legacy := range legacySettingsPaths() {
			raw, err = os.ReadFile(legacy)
			if err == nil {
				break
			}
		}
		if err != nil {
			return defaults, nil
		}
	}
	var loaded UserSettings
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return defaults, nil
	}
	if loaded.NormalPlots < 0 {
		loaded.NormalPlots = 0
	}
	if loaded.FertilePlots < 0 {
		loaded.FertilePlots = 0
	}
	if !loaded.PlotsSet && loaded.NormalPlots == 0 && loaded.FertilePlots == 0 {
		loaded.NormalPlots = defaults.NormalPlots
	}
	if loaded.MarketBoosts == nil {
		loaded.MarketBoosts = map[string]float64{}
	}
	if loaded.Favorites == nil {
		loaded.Favorites = []string{}
	}
	if loaded.Inventory == nil {
		loaded.Inventory = map[string]int{}
	}
	return loaded, nil
}

func (SettingsService) Save(cfg UserSettings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func (SettingsService) OpenExternal(url string) error {
	parsed, err := stdurl.Parse(url)
	if err != nil {
		return err
	}
	if parsed.Scheme != "https" {
		return fmt.Errorf("仅允许打开 https 资料链接")
	}
	host := strings.ToLower(parsed.Hostname())
	allowed := false
	for _, domain := range externalSourceDomains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			allowed = true
			break
		}
	}
	if !allowed {
		return fmt.Errorf("不在可打开的资料站点里：%s", host)
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// externalSourceDomains 是图鉴里资料链接的来源域名，只允许这些站点被打开。
var externalSourceDomains = []string{
	"promilia.wiki",
	"game8.jp",
	"taptap.cn",
	"biligame.com",
	"github.com",
}

func (InventoryService) ReadInventoryJSON(filePath string) (string, error) {
	p := strings.TrimSpace(strings.Trim(filePath, `"`))
	if p == "" {
		return "", fmt.Errorf("请先填写本地库存 JSON 文件路径")
	}
	if !strings.EqualFold(filepath.Ext(p), ".json") {
		return "", fmt.Errorf("仅支持读取 .json 文件")
	}
	info, err := os.Stat(p)
	if err != nil {
		return "", fmt.Errorf("无法访问文件: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("路径是文件夹，请指定具体的 .json 文件")
	}
	if info.Size() > 16*1024*1024 {
		return "", fmt.Errorf("JSON 文件过大（超过 16 MB）")
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %w", err)
	}
	return string(raw), nil
}

// appDataFile 指向小玉工具箱自己的数据文件。
func appDataFile(name string) (string, error) {
	root := configRoot()
	if root == "" {
		return "", fmt.Errorf("无法找到本机数据目录")
	}
	return filepath.Join(root, name), nil
}

// readAppData 先读新目录，再依次回退到 KiboBox / KiboSelector 的同名文件，
// 让改名前的宠物来源、窗口位置和筛选布局原样接过来。
func readAppData(name string) ([]byte, error) {
	path, err := appDataFile(name)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err == nil {
		return raw, nil
	}
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return nil, err
	}
	for _, dir := range []string{"KiboBox", "KiboSelector"} {
		legacy, legacyErr := os.ReadFile(filepath.Join(local, dir, name))
		if legacyErr == nil {
			return legacy, nil
		}
	}
	return nil, err
}
