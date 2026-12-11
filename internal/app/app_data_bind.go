package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"kogyokubox/assets"
	"kogyokubox/internal/config"
	"kogyokubox/internal/netproxy"

	"github.com/egoist/mygo"
)

func (a *nativeApp) syncCookPlotsFromInventory() {
	if a.inventoryErr == nil && a.inventory != nil && a.inventory.Farmlands != nil {
		farm := a.inventory.Farmlands
		if farm.Normal > 0 || farm.Fertile > 0 {
			a.plotsFromSave = true
			normal, fertile := farm.Normal, farm.Fertile
			a.homeState.normal = float64(normal)
			a.homeState.fertile = float64(fertile)
			if normal != a.settings.NormalPlots || fertile != a.settings.FertilePlots {
				a.settings.NormalPlots = normal
				a.settings.FertilePlots = fertile
				a.settings.PlotsSet = true
				_ = (SettingsService{}).Save(a.settings)
			}
		}
	}
}

func (a *nativeApp) loadLocalData() {
	// 插件快照还在生效时，本地 JSON 只能补空缺，不能把插件刚采集的数据覆盖回去。
	keepPlugin := a.petPluginSnapshot
	keepPets, keepPetsErr := a.pets, a.petsErr
	keepInventory, keepInventoryErr := a.inventory, a.inventoryErr
	a.petPluginSnapshot = false
	a.settings, _ = (SettingsService{}).Load()
	netproxy.SetGitHubMirror(a.settings.GitHubMirrorMode, a.settings.GitHubMirrorCustom)
	if mirrorsPath, err := config.AppDataFile("mirrors.json"); err == nil {
		netproxy.LoadCachedMirrors(mirrorsPath)
	}
	if a.mirrorCustomSig != nil {
		a.mirrorCustomSig.Set(a.settings.GitHubMirrorCustom)
	}
	// 插件启用时优先用上次成功的采集快照：游戏没开或刚重启，也不该退回更旧的本地 JSON。
	var pluginCache *petPluginSnapshot
	var pluginCacheAt time.Time
	if a.settings.PetPluginEnabled && !keepPlugin {
		if snapshot, savedAt, ok := readPetPluginCache(); ok {
			pluginCache, pluginCacheAt = snapshot, savedAt
		}
	}
	if page, ok := parseNativePageKey(a.settings.LastPage); ok {
		a.page.Set(page)
	}
	if a.settings.CraftView == "list" {
		a.craft.mode = 1
	}
	if a.settings.StorageView == "list" {
		a.storage.mode = 1
	}
	a.inventory, a.inventoryErr = loadNativeInventory(a.settings.InventoryJSON)
	if a.inventoryErr != nil {
		if path, err := readPetConfig(); err == nil && strings.TrimSpace(path) != "" {
			a.inventory, a.inventoryErr = loadNativeInventory(path)
		}
	}
	if keepPlugin && keepInventory != nil {
		a.inventory, a.inventoryErr = keepInventory, keepInventoryErr
	} else if pluginCache != nil && pluginCache.Inventory != nil {
		a.inventory, a.inventoryErr = pluginCache.Inventory, nil
	}
	a.syncCookPlotsFromInventory()
	a.crafting, a.craftingErr = loadNativeCrafting()
	a.catalog, a.catalogErr = loadNativeCatalog()
	a.homestead, a.homesteadErr = loadNativeHomestead()
	a.buildCookIndexes()
	if rec, err := loadNativeRecommendations(); err == nil {
		a.ratings = rec.Ratings
		a.teams = rec.Teams
	}
	if evo, err := loadNativeEvolutions(); err == nil {
		a.evolutions = map[string][]nativeEvolutionStep{}
		for _, chain := range evo.Chains {
			for _, step := range chain {
				a.evolutions[step.ID] = chain
			}
		}
		setReleaseStarterFamilies(a.evolutions)
	}
	if points, err := loadNativeCapturePoints(); err == nil {
		a.capturePoints = points
	}
	if landmarks, err := loadNativeMapLandmarks(); err == nil {
		a.mapLandmarks = landmarks
	}
	if flis, err := loadNativeFlisData(); err == nil {
		if a.mapLandmarks == nil {
			a.mapLandmarks = map[string]nativeMapLandmarkSet{}
		}
		existing := a.mapLandmarks[flisCaptureMapID]
		existing.Points = mergeFlisLandmarks(flis.Landmarks, existing.Points)
		a.mapLandmarks[flisCaptureMapID] = existing
		if a.capturePoints == nil {
			a.capturePoints = map[string]nativeCaptureGroups{}
		}
		seen := map[string]bool{}
		for id := range a.capturePoints {
			seen[id] = true
		}
		for id := range flis.Captures {
			seen[id] = true
		}
		for id := range seen {
			a.capturePoints[id] = mergeFlisCaptureGroups(a.capturePoints[id], flis.Captures[id], flisCaptureMapID)
		}
	}
	a.guides, _ = loadNativeHomesteadGuides()
	a.outputRates, _ = loadNativeOutputRates()
	if path, err := readPetConfig(); err == nil {
		a.petSourcePath = path
		a.pets, a.petsErr = loadNativePetsWithCache(path)
		if info, statErr := os.Stat(path); statErr == nil {
			a.petSourceUpdated = info.ModTime().Format("2006-01-02 15:04")
		}
	}
	if keepPlugin && keepPets != nil {
		a.pets, a.petsErr = keepPets, keepPetsErr
	} else if pluginCache != nil && pluginCache.Pets != nil {
		a.pets, a.petsErr = pluginCache.Pets, nil
		a.petSourceUpdated = ""
		if pluginCacheAt.IsZero() {
			a.petPluginCachedAt = "上次采集"
		} else {
			a.petPluginCachedAt = pluginCacheAt.Format("01-02 15:04")
		}
	}
	a.petPluginSnapshot = keepPlugin || pluginCache != nil
	a.buildCraftLookups()
	a.buildStorageRows()
	a.buildStorageGroups()
	a.applyPetsOptions()
}

// applyThemeSetting 把设置里的主题偏好交给框架；auto 跟随系统，
// light/dark 由 mygo.Theme 覆盖，窗口和原生调色板下一帧一起切换。
func (a *nativeApp) applyThemeSetting() {
	switch a.settings.Theme {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// applyPetsOptions 读回仓库选项；只有用户真的保存过才覆盖详情卡的默认状态，
// 否则沿用界面原来的默认展开。实时开关同理，保存过才恢复。
func (a *nativeApp) applyPetsOptions() {
	a.releaseConfig = loadReleaseConfig()
	if path := petsOptionsPath(); path != "" {
		if _, err := os.Stat(path); err == nil {
			a.petsState.sections = copyBoolMap(a.releaseConfig.DetailSections)
			a.petsState.detailOpen = !a.releaseConfig.DetailCollapsed
			a.petsState.live = a.releaseConfig.LiveSync
			a.livePulseStart = time.Now()
		}
	}
	a.recomputeRelease()
}

func (a *nativeApp) buildStorageRows() {
	a.storageRows = nil
	a.stock = map[string]float64{}
	if a.inventory == nil {
		return
	}
	for _, item := range a.inventory.Items {
		if item.Count > 0 {
			a.addStorageRow(item, false)
		}
	}
	for _, item := range a.inventory.SeedWarehouse {
		if item.Count > 0 {
			a.addStorageRow(item, true)
		}
	}
	sort.SliceStable(a.storageRows, func(i, j int) bool {
		if a.storageRows[i].Count != a.storageRows[j].Count {
			return a.storageRows[i].Count > a.storageRows[j].Count
		}
		return a.storageRows[i].Item.Name < a.storageRows[j].Item.Name
	})
}

func (a *nativeApp) addStorageRow(item nativeInventoryItem, fromSeed bool) {
	row := nativeStorageRow{Item: item, FromSeed: fromSeed, Count: item.Count}
	row.Group = a.storageGroupOf(item, fromSeed)
	row.Usage = a.storageUsageOf(item, row.Group, fromSeed)
	a.storageRows = append(a.storageRows, row)
	a.stock[item.Name] += item.Count
}

func (a *nativeApp) buildCraftLookups() {
	a.craftByName = map[string]*nativeCraftItem{}
	a.craftMaterialUses = map[string]int{}
	if a.crafting != nil {
		for i := range a.crafting.Items {
			item := &a.crafting.Items[i]
			a.craftByName[item.Name] = item
			for _, material := range item.Materials {
				a.craftMaterialUses[material.Name]++
			}
		}
	}
}

func (a *nativeApp) buildStorageGroups() {
	a.storageGroups = map[string]float64{}
	for _, row := range a.storageRows {
		a.storageGroups[row.Group] += row.Count
	}
}

func (a *nativeApp) storageGroupOf(item nativeInventoryItem, fromSeed bool) string {
	if recipe := a.craftByName[item.Name]; recipe != nil {
		switch recipe.Category {
		case "料理半成品", "工业半成品", "木材", "皮革和布":
			return "半成品"
		case "矿石":
			return "矿产"
		case "料理材料":
			return "食材"
		case "星结卡材料":
			return "星结"
		}
		if strings.Contains(item.Name, "星结卡") {
			return "星结"
		}
		if recipe.Category != "" {
			return "其他"
		}
	}
	switch item.ItemType {
	case 305, 308, 314, 320, 321, 322, 330, 355, 358, 360, 402:
		return "食材"
	case 310:
		return "种子"
	case 301, 303:
		return "矿产"
	case 300, 313, 317, 350, 351:
		return "半成品"
	case 312, 410:
		return "星结"
	}
	if fromSeed || item.ItemType == 310 {
		return "种子"
	}
	if a.craftMaterialUses[item.Name] > 0 {
		return "半成品"
	}
	return "其他"
}

func (a *nativeApp) storageUsageOf(item nativeInventoryItem, group string, fromSeed bool) string {
	if recipe := a.craftByName[item.Name]; recipe != nil {
		facility := "家园设施"
		if len(recipe.Facilities) > 0 {
			facility = recipe.Facilities[0]
		}
		head := ""
		if len(recipe.Materials) > 0 {
			head = fmt.Sprintf("在%s加工产出", facility)
		} else {
			head = fmt.Sprintf("在%s产出（无配方）", facility)
		}
		if count := a.craftMaterialUses[item.Name]; count > 0 {
			return fmt.Sprintf("%s，也是 %d 条配方的材料", head, count)
		}
		return head
	}
	if a.craftMaterialUses[item.Name] > 0 {
		return fmt.Sprintf("加工原料 · 用于 %d 条配方", a.craftMaterialUses[item.Name])
	}
	if fromSeed {
		return "种子 · 拿去家园田里播种"
	}
	switch group {
	case "食材":
		return "烹饪食材"
	case "矿产":
		return "矿产原料"
	case "星结":
		return "星结相关"
	}
	return "—"
}

func (a *nativeApp) craftInfo(item *nativeCraftItem) nativeCraftInfo {
	if len(item.Materials) == 0 {
		return nativeCraftInfo{}
	}
	rounds := float64(-1)
	for _, material := range item.Materials {
		have := a.stock[material.Name]
		need := material.Quantity
		if need <= 0 {
			continue
		}
		n := float64(int(have / need))
		if rounds < 0 || n < rounds {
			rounds = n
		}
	}
	if rounds < 0 {
		rounds = 0
	}
	return nativeCraftInfo{Rounds: rounds, HasInfo: true}
}

func nativeTierMatches(tier string, filter string) bool {
	if filter == "" || filter == "全部" || filter == "all" {
		return true
	}
	return strings.HasPrefix(tier, filter)
}

func nativeMaskPath(path string) string {
	if path == "" {
		return ""
	}
	lower := strings.ToLower(path)
	marker := `\state\home.inventory\`
	index := strings.Index(lower, marker)
	if index < 0 {
		return path
	}
	tail := path[index+len(marker):]
	parts := strings.FieldsFunc(tail, func(r rune) bool { return r == '\\' || r == '/' })
	if len(parts) > 1 && !strings.EqualFold(parts[0], "data.json") {
		parts[0] = "账号目录"
		return path[:index+len(marker)] + strings.Join(parts, `\`)
	}
	return path
}

func nativeItemIconPath(icon string) string {
	if icon == "" {
		return ""
	}
	base := filepath.Base(strings.ReplaceAll(icon, "\\", "/"))
	for _, ext := range []string{".webp", ".png"} {
		candidate := "data/icons/" + strings.TrimSuffix(base, filepath.Ext(base)) + ext
		if assets.Exists(candidate) {
			return candidate
		}
	}
	return ""
}

func nativeCatalogArtPath(item nativeCatalogItem) string {
	if item.ID != "" {
		for _, ext := range []string{".png", ".webp"} {
			candidate := "data/art/" + item.ID + ext
			if assets.Exists(candidate) {
				return candidate
			}
		}
	}
	return ""
}

func nativeCatalogPixelArtPath(item nativeCatalogItem) string {
	if item.ID != "" {
		for _, ext := range []string{".png", ".webp"} {
			candidate := "data/art-pixel/" + item.ID + ext
			if assets.Exists(candidate) {
				return candidate
			}
		}
	}
	return ""
}

// nativePetPixelFrames returns the eight 100ms frames the legacy page played
// for a pet, trying the pet's colour skin first and falling back to the base
// colour when that skin has no frames.
func nativePetPixelFrames(id, color int) []string {
	stems := []string{}
	if color > 0 {
		stems = append(stems, fmt.Sprintf("%d_s%d", id, color))
	}
	stems = append(stems, fmt.Sprint(id))
	for _, stem := range stems {
		var frames []string
		for i := 1; i <= 8; i++ {
			name := stem
			if i > 1 {
				name = fmt.Sprintf("%s_v%d", stem, i)
			}
			path := "data/art-pixel/" + name + ".png"
			if assets.Exists(path) {
				frames = append(frames, path)
			}
		}
		if len(frames) > 0 {
			return frames
		}
	}
	return nil
}

func nativeDataImagePath(raw string) string {
	if raw == "" {
		return ""
	}
	// Existing data tables use /data/ paths. Also accept old web/ paths.
	raw = strings.TrimPrefix(raw, "web/")
	raw = strings.TrimPrefix(raw, "/")
	if assets.Exists(raw) {
		return raw
	}
	return nativeItemIconPath(raw)
}
