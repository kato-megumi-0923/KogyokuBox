package app

import (
	"math"
	"strings"
)

// 这一层是「烹饪收益」的计算内核，逻辑对标旧版 tools/reference/home-engine.js。
// 所有数量都按「份」计算，时间按秒 / 田·时计算。

type cookSeedMetrics struct {
	CropID           string
	CropName         string
	BaseYield        float64
	EffYield         float64
	BaseGrowMin      float64
	EffGrowMin       float64
	PlotHoursPerUnit float64
	SupportsFertile  bool
}

type cookSeedPick struct {
	Seed    *nativeSeed
	Metrics cookSeedMetrics
}

type cookNode struct {
	ID         string
	Name       string
	Qty        float64
	Kind       string // semi / crop / aux
	DirectSell float64
	ProcessSec float64
	PlotHours  float64
	SeedInfo   *cookSeedPick
	Sources    []string
	Children   []*cookNode
}

type cookLeaf struct {
	ID         string
	Name       string
	Qty        float64
	PlotHours  float64
	DirectSell float64
	ProcessSec float64
	Kind       string
}

type cookFoodRow struct {
	Food                   *nativeFood
	Tree                   []*cookNode
	Crops                  []cookLeaf
	Aux                    []cookLeaf
	Semis                  []cookLeaf
	RawDirectSell          float64
	TotalPlotHours         float64
	MillSec                float64
	CookSec                float64
	TotalCraftSec          float64
	MarketMult             float64
	MatchedTag             string
	BasePrice              float64
	EffectivePrice         float64
	CoinsPerPlotHour       float64
	TotalPlotsCoinsPerHour float64
	CoinsPerCookHour       float64
	ValueMultiplier        float64
	SatietyPerPlotHour     float64
	IsPureFarm             bool
	InventoryCraftable     float64
	InventoryValue         float64
}

type cookSeedRow struct {
	Seed              *nativeSeed
	Metrics           cookSeedMetrics
	MarketTags        []string
	MarketMult        float64
	MatchedTag        string
	DirectPrice       float64
	DirectPerPlotHour float64
	BestDish          *cookFoodRow
	BestDishPerHour   float64
	LiftRatio         float64
}

type cookAnalysis struct {
	Foods      []*cookFoodRow
	Seeds      []*cookSeedRow
	TotalPlots int
}

func (a *nativeApp) buildCookIndexes() {
	a.cookItems = map[string]*nativeHomesteadItem{}
	a.cookSeeds = map[string]*nativeSeed{}
	a.cookFoods = map[string]*nativeFood{}
	a.cookSeedItem = map[string]string{}
	a.cookStock = map[string]float64{}
	a.cookCache = nil
	a.numText = map[string]string{}
	a.numLast = map[string]float64{}
	if a.homestead == nil {
		return
	}
	nameToIDs := map[string][]string{}
	addNameID := func(name, id string) {
		if name == "" || id == "" {
			return
		}
		for _, existing := range nameToIDs[name] {
			if existing == id {
				return
			}
		}
		nameToIDs[name] = append(nameToIDs[name], id)
	}
	for id := range a.homestead.Items {
		item := a.homestead.Items[id]
		copy := item
		a.cookItems[id] = &copy
		addNameID(item.Name, id)
		if item.Group == "seed" {
			a.cookSeedItem[item.Name] = id
		}
		for _, recipe := range item.Recipes {
			for _, req := range recipe.Required {
				addNameID(req.Name, req.ID)
			}
		}
	}
	for i := range a.homestead.Seeds {
		seed := &a.homestead.Seeds[i]
		a.cookSeeds[seed.ID] = seed
		addNameID(seed.Name, seed.ID)
	}
	for i := range a.homestead.Foods {
		food := &a.homestead.Foods[i]
		a.cookFoods[food.ID] = food
		addNameID(food.Name, food.ID)
		for _, recipe := range food.Recipes {
			for _, req := range recipe.Required {
				addNameID(req.Name, req.ID)
			}
		}
	}
	if a.inventory != nil {
		for _, rows := range [][]nativeInventoryItem{a.inventory.Items, a.inventory.SeedWarehouse} {
			for _, row := range rows {
				if row.Count <= 0 {
					continue
				}
				for _, id := range nameToIDs[row.Name] {
					a.cookStock[id] += row.Count
				}
			}
		}
	}
	a.homeState.normal = float64(a.settings.NormalPlots)
	a.homeState.fertile = float64(a.settings.FertilePlots)
	planHours := a.settings.PlanHours
	if planHours < 1 || planHours > 48 {
		planHours = 8
	}
	a.homeState.planHours = float64(planHours)
	a.homeState.crafts = 10
	a.homeState.deduct = true
	a.homeState.tier = "全部"
	a.homeState.sortKey = "coinsPerPlotHour"
	a.homeState.sortDesc = true
	a.homeState.multiplier = 1.35
	a.homeState.marketLabel = "今日实价"
	a.homeState.planUseStock = a.settings.RecUseStock == nil || *a.settings.RecUseStock
	a.homeState.planShopSeeds = a.settings.RecIncludeDailyShop == nil || *a.settings.RecIncludeDailyShop
	a.homeState.planAllowAux = a.settings.RecLimitAux != nil && !*a.settings.RecLimitAux
}

func (a *nativeApp) invalidateCook() {
	a.cookCache = nil
}

func (a *nativeApp) totalPlots() int {
	normal := a.settings.NormalPlots
	fertile := a.settings.FertilePlots
	if normal < 0 {
		normal = 0
	}
	if fertile < 0 {
		fertile = 0
	}
	return normal + fertile
}

func (a *nativeApp) cookYieldMultiplier(supportsFertile bool) float64 {
	if !supportsFertile {
		return 1
	}
	total := float64(a.settings.NormalPlots + a.settings.FertilePlots)
	if total <= 0 {
		return 1
	}
	return (float64(a.settings.NormalPlots) + float64(a.settings.FertilePlots)*1.25) / total
}

func (a *nativeApp) marketMultiplier(tags []string) (float64, string) {
	mult := 1.0
	matched := ""
	for _, tag := range tags {
		if value := a.settings.MarketBoosts[tag]; value > mult {
			mult = value
			matched = tag
		}
	}
	return mult, matched
}

func (a *nativeApp) growTimeFactor() float64 {
	pioneer := math.Min(0.6, (a.settings.PlantPioneerPct+a.settings.WaterPioneerPct)/100)
	tech := 0.0
	if a.settings.TechTool1 {
		tech += 0.05
	}
	if a.settings.TechTool2 {
		tech += 0.05
	}
	speedDiv := 1 + a.settings.WaterSpeedPct/100
	farmDiv := 1 + a.settings.FarmSpeedPct/100
	return math.Max(0.2, ((1-pioneer)*(1-tech))/(speedDiv*farmDiv))
}

func (a *nativeApp) effectiveCraftSpeedFactor() float64 {
	tech := 0.0
	if a.settings.TechCookTool1 {
		tech += 10
	}
	if a.settings.TechCookTool2 {
		tech += 10
	}
	return 1 + (a.settings.CraftSpeedPct+tech)/100
}

func (a *nativeApp) cookOutputMultiplier() float64 {
	if a.settings.TechCookMaster {
		return 1.1
	}
	return 1
}

func (a *nativeApp) seedCostFactor() float64 {
	return math.Max(0.2, 1-a.settings.SeedSavePct/100)
}

func (a *nativeApp) effectiveSeedMetrics(seed *nativeSeed) cookSeedMetrics {
	out := cookSeedMetrics{CropName: seed.Name}
	if len(seed.BaseHarvest) > 0 {
		base := seed.BaseHarvest[0]
		out.CropID = base.ItemID
		out.CropName = base.Name
		out.BaseYield = base.AvgQty
		if out.BaseYield <= 0 {
			out.BaseYield = 1
		}
	} else {
		out.BaseYield = 1
	}
	for _, field := range seed.Fields {
		if field == "良田" {
			out.SupportsFertile = true
			break
		}
	}
	soilBonus := 0.0
	switch a.settings.TechSoilLevel {
	case 1:
		soilBonus = 0.1
	case 2:
		soilBonus = 0.2
	}
	out.EffYield = out.BaseYield*a.cookYieldMultiplier(out.SupportsFertile) + soilBonus
	out.BaseGrowMin = seed.GrowMinutes
	if out.BaseGrowMin > 0 {
		out.EffGrowMin = out.BaseGrowMin * a.growTimeFactor()
	}
	if out.EffYield > 0 && out.EffGrowMin > 0 {
		out.PlotHoursPerUnit = (out.EffGrowMin / 60) / out.EffYield
	}
	return out
}

func cookTierLabel(level int) string {
	switch level {
	case 1:
		return "普通 · 1星"
	case 2:
		return "优质 · 2星"
	case 3:
		return "卓越 · 3星"
	case 4:
		return "完美 · 4星"
	case 5:
		return "臻品 · 5星"
	}
	return "料理"
}

func cookFmtNum(value float64, digits int) string {
	if math.IsNaN(value) || math.IsInf(value, 0) || value == 0 {
		return "—"
	}
	if digits <= 0 {
		return nativeFloat(math.Round(value))
	}
	return nativeFloat(math.Round(value*math.Pow10(digits)) / math.Pow10(digits))
}

func cookFmtQty(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "—"
	}
	if value == math.Round(value) {
		return nativeFloat(value)
	}
	return cookTrimFloat(value, 2)
}

func cookFmtPlotHours(hours float64) float64 {
	return hours
}

var _ = strings.TrimSpace
