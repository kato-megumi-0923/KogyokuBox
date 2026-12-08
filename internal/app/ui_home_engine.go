package app

import (
	"math"
	"sort"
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

func (a *nativeApp) pickBestSeedForItem(item *nativeHomesteadItem) *cookSeedPick {
	if item == nil || len(item.SeedSources) == 0 {
		return nil
	}
	var best *cookSeedPick
	for _, source := range item.SeedSources {
		seed := a.cookSeeds[source.SeedID]
		if seed == nil {
			continue
		}
		metrics := a.effectiveSeedMetrics(seed)
		if best == nil || (metrics.PlotHoursPerUnit > 0 && metrics.PlotHoursPerUnit < best.Metrics.PlotHoursPerUnit) {
			best = &cookSeedPick{Seed: seed, Metrics: metrics}
		}
	}
	return best
}

func (a *nativeApp) expandMaterial(itemID, name string, qty float64, depth int) *cookNode {
	item := a.cookItems[itemID]
	node := &cookNode{ID: itemID, Name: name, Qty: qty, Kind: "aux"}
	if item != nil {
		node.Name = item.Name
		node.DirectSell = item.SellPrice * qty
		node.Sources = item.Sources
	}
	if item == nil || depth > 4 {
		return node
	}
	if len(item.Recipes) > 0 {
		recipe := item.Recipes[0]
		outQty := recipe.Quantity
		if outQty <= 0 {
			outQty = 1
		}
		runs := qty / outQty
		duration := item.ProcessDuration
		node.Kind = "semi"
		node.ProcessSec = runs * duration / (1 + a.settings.CraftSpeedPct/100)
		for _, req := range recipe.Required {
			child := a.expandMaterial(req.ID, req.Name, req.Quantity*runs, depth+1)
			node.Children = append(node.Children, child)
			node.PlotHours += child.PlotHours
			node.ProcessSec += child.ProcessSec
		}
		return node
	}
	if pick := a.pickBestSeedForItem(item); pick != nil {
		node.Kind = "crop"
		node.SeedInfo = pick
		node.PlotHours = qty * pick.Metrics.PlotHoursPerUnit
		return node
	}
	return node
}

func collectCookLeaves(nodes []*cookNode, crops, aux, semis map[string]*cookLeaf) {
	for _, node := range nodes {
		switch node.Kind {
		case "semi":
			leaf := semis[node.ID]
			if leaf == nil {
				leaf = &cookLeaf{ID: node.ID, Name: node.Name, Kind: "semi"}
				semis[node.ID] = leaf
			}
			leaf.Qty += node.Qty
			leaf.ProcessSec += node.ProcessSec
			collectCookLeaves(node.Children, crops, aux, semis)
		case "crop":
			leaf := crops[node.ID]
			if leaf == nil {
				leaf = &cookLeaf{ID: node.ID, Name: node.Name, Kind: "crop"}
				crops[node.ID] = leaf
			}
			leaf.Qty += node.Qty
			leaf.PlotHours += node.PlotHours
			leaf.DirectSell += node.DirectSell
		default:
			leaf := aux[node.ID]
			if leaf == nil {
				leaf = &cookLeaf{ID: node.ID, Name: node.Name, Kind: "aux"}
				aux[node.ID] = leaf
			}
			leaf.Qty += node.Qty
			leaf.DirectSell += node.DirectSell
		}
	}
}

func (a *nativeApp) computeInventoryCraftable(dish *nativeFood) float64 {
	if dish == nil || len(dish.Recipes) == 0 || len(a.cookStock) == 0 {
		return 0
	}
	pool := make(map[string]float64, len(a.cookStock))
	for id, qty := range a.cookStock {
		pool[id] = qty
	}
	var canConsume func(itemID string, need float64, depth int) bool
	canConsume = func(itemID string, need float64, depth int) bool {
		have := pool[itemID]
		if have >= need {
			pool[itemID] = have - need
			return true
		}
		short := need - have
		item := a.cookItems[itemID]
		if item == nil || len(item.Recipes) == 0 || depth > 3 {
			return false
		}
		pool[itemID] = 0
		recipe := item.Recipes[0]
		outQty := recipe.Quantity
		if outQty <= 0 {
			outQty = 1
		}
		runs := math.Ceil(short / outQty)
		for _, req := range recipe.Required {
			if !canConsume(req.ID, req.Quantity*runs, depth+1) {
				return false
			}
		}
		pool[itemID] = runs*outQty - short
		return true
	}
	recipe := dish.Recipes[0]
	outQty := recipe.Quantity
	if outQty <= 0 {
		outQty = 1
	}
	made := 0.0
	for made < 5000 {
		snapshot := make(map[string]float64, len(pool))
		for id, qty := range pool {
			snapshot[id] = qty
		}
		ok := true
		for _, req := range recipe.Required {
			if !canConsume(req.ID, req.Quantity, 0) {
				ok = false
				break
			}
		}
		if !ok {
			for id, qty := range snapshot {
				pool[id] = qty
			}
			break
		}
		made += outQty
	}
	return made
}

func (a *nativeApp) analyzeCook() *cookAnalysis {
	if a.cookCache != nil {
		return a.cookCache
	}
	out := &cookAnalysis{TotalPlots: a.totalPlots()}
	if a.homestead == nil {
		a.cookCache = out
		return out
	}
	bestDishByCrop := map[string]*cookFoodRow{}
	for i := range a.homestead.Foods {
		food := &a.homestead.Foods[i]
		if len(food.Recipes) == 0 {
			continue
		}
		recipe := food.Recipes[0]
		outQty := recipe.Quantity
		if outQty <= 0 {
			outQty = 1
		}
		row := &cookFoodRow{Food: food}
		for _, req := range recipe.Required {
			node := a.expandMaterial(req.ID, req.Name, req.Quantity/outQty, 0)
			row.Tree = append(row.Tree, node)
			row.TotalPlotHours += node.PlotHours
			row.MillSec += node.ProcessSec
		}
		crops := map[string]*cookLeaf{}
		aux := map[string]*cookLeaf{}
		semis := map[string]*cookLeaf{}
		collectCookLeaves(row.Tree, crops, aux, semis)
		for _, leaf := range crops {
			row.Crops = append(row.Crops, *leaf)
			row.RawDirectSell += leaf.DirectSell
		}
		for _, leaf := range aux {
			row.Aux = append(row.Aux, *leaf)
			row.RawDirectSell += leaf.DirectSell
		}
		for _, leaf := range semis {
			row.Semis = append(row.Semis, *leaf)
		}
		sort.SliceStable(row.Crops, func(i, j int) bool { return row.Crops[i].Name < row.Crops[j].Name })
		sort.SliceStable(row.Aux, func(i, j int) bool { return row.Aux[i].Name < row.Aux[j].Name })

		row.CookSec = food.CookDuration / a.effectiveCraftSpeedFactor()
		row.TotalCraftSec = row.MillSec + row.CookSec
		row.MarketMult, row.MatchedTag = a.marketMultiplier(food.MarketTags)
		row.BasePrice = food.SellPrice
		row.EffectivePrice = math.Round(row.BasePrice * row.MarketMult)
		if a.homeState.marketMode == 0 {
			if exact := a.homeState.onlinePrices[food.ID]; exact > 0 {
				row.EffectivePrice = float64(exact)
			}
		}
		valuePerCraft := row.EffectivePrice * a.cookOutputMultiplier()
		if row.TotalPlotHours > 0 && valuePerCraft > 0 {
			row.CoinsPerPlotHour = valuePerCraft / row.TotalPlotHours
		}
		if row.CookSec > 0 && valuePerCraft > 0 {
			row.CoinsPerCookHour = valuePerCraft / (row.CookSec / 3600)
		}
		if row.RawDirectSell > 0 && valuePerCraft > 0 {
			row.ValueMultiplier = valuePerCraft / row.RawDirectSell
		}
		if row.TotalPlotHours > 0 && food.Satiety > 0 {
			row.SatietyPerPlotHour = float64(food.Satiety) / row.TotalPlotHours
		}
		row.IsPureFarm = len(aux) == 0 && row.TotalPlotHours > 0
		row.InventoryCraftable = a.computeInventoryCraftable(food)
		row.InventoryValue = math.Round(row.InventoryCraftable * valuePerCraft)
		row.TotalPlotsCoinsPerHour = row.CoinsPerPlotHour * float64(out.TotalPlots)
		out.Foods = append(out.Foods, row)
		for _, crop := range row.Crops {
			prev := bestDishByCrop[crop.ID]
			if prev == nil || row.CoinsPerPlotHour > prev.CoinsPerPlotHour {
				bestDishByCrop[crop.ID] = row
			}
		}
	}
	for i := range a.homestead.Seeds {
		seed := &a.homestead.Seeds[i]
		metrics := a.effectiveSeedMetrics(seed)
		row := &cookSeedRow{Seed: seed, Metrics: metrics}
		if crop := a.cookItems[metrics.CropID]; crop != nil {
			row.MarketTags = crop.MarketTags
			row.MarketMult, row.MatchedTag = a.marketMultiplier(crop.MarketTags)
			row.DirectPrice = math.Round(crop.SellPrice * row.MarketMult)
		}
		if metrics.PlotHoursPerUnit > 0 && row.DirectPrice > 0 {
			row.DirectPerPlotHour = row.DirectPrice / metrics.PlotHoursPerUnit
		}
		row.BestDish = bestDishByCrop[metrics.CropID]
		if row.BestDish != nil {
			row.BestDishPerHour = row.BestDish.CoinsPerPlotHour
		}
		if row.DirectPerPlotHour > 0 && row.BestDishPerHour > 0 {
			row.LiftRatio = row.BestDishPerHour / row.DirectPerPlotHour
		}
		out.Seeds = append(out.Seeds, row)
	}
	a.cookCache = out
	return out
}

func (a *nativeApp) cookFoodRows() []*cookFoodRow {
	return a.analyzeCook().Foods
}

type cookPlanRow struct {
	Name string
	Kind string
	Qty  float64
}

type cookRecipePlan struct {
	Rows       []cookPlanRow
	Shortage   []cookPlanRow
	ShortTotal float64
}

func (a *nativeApp) recipePlan(dishID string, crafts float64, deduct bool) *cookRecipePlan {
	var dish *nativeFood
	for _, row := range a.cookFoodRows() {
		if row.Food.ID == dishID {
			dish = row.Food
			break
		}
	}
	if dish == nil {
		dish = a.cookFoods[dishID]
	}
	if dish == nil || len(dish.Recipes) == 0 {
		return nil
	}
	recipe := dish.Recipes[0]
	outQty := recipe.Quantity
	if outQty <= 0 {
		outQty = 1
	}
	runs := math.Max(0, crafts) / outQty
	var rows []cookPlanRow
	shortTotal := 0.0
	missingNodes := []*cookNode{}
	for _, req := range recipe.Required {
		need := req.Quantity * runs
		stock := 0.0
		if deduct {
			stock = a.cookStock[req.ID]
		}
		missing := math.Max(0, need-stock)
		shortTotal += missing
		rows = append(rows, cookPlanRow{Name: req.Name, Kind: "", Qty: need})
		if missing > 0 {
			missingNodes = append(missingNodes, a.expandMaterial(req.ID, req.Name, missing, 0))
		}
	}
	leaves := map[string]*cookPlanRow{}
	for _, node := range missingNodes {
		crops := map[string]*cookLeaf{}
		aux := map[string]*cookLeaf{}
		semis := map[string]*cookLeaf{}
		collectCookLeaves([]*cookNode{node}, crops, aux, semis)
		for _, group := range []map[string]*cookLeaf{crops, semis, aux} {
			for _, leaf := range group {
				prev := leaves[leaf.ID]
				if prev == nil {
					prev = &cookPlanRow{Name: leaf.Name, Kind: leaf.Kind}
					leaves[leaf.ID] = prev
				}
				prev.Qty += leaf.Qty
			}
		}
	}
	var shortage []cookPlanRow
	for _, row := range leaves {
		shortage = append(shortage, *row)
	}
	sort.SliceStable(shortage, func(i, j int) bool { return shortage[i].Qty > shortage[j].Qty })
	return &cookRecipePlan{Rows: rows, Shortage: shortage, ShortTotal: shortTotal}
}

// —— 推荐排产 ——

type cookSim struct {
	food           *cookFoodRow
	deltaInit      map[string]float64
	deltaGrown     map[string]float64
	deltaSeeds     map[string]float64
	queriedInit    map[string]bool
	workPlots      []float64
	needPlotHours  float64
	usesFarm       bool
	isStockOnly    bool
	usedMissingAux bool
	score          float64
}

type cookPlanDish struct {
	Food       *cookFoodRow
	Crafts     float64
	StockOnly  float64
	FarmCrafts float64
	MissingAux float64
	Qty        float64
	Revenue    float64
}

type cookPlanPlant struct {
	Seed           *cookSeedRow
	SeedsUsed      float64
	EstHarvest     float64
	FromShop       float64
	ShopPacks      float64
	ShopCost       float64
	SuggestedPlots float64
}

type cookPlan struct {
	BudgetPlotHours float64
	UsedPlotHours   float64
	TotalCoins      float64
	TotalDishes     float64
	TotalShopSeeds  float64
	TotalShopCost   float64
	Dishes          []cookPlanDish
	Plants          []cookPlanPlant
	Truncated       bool
}

func (a *nativeApp) classifyCookItem(item *nativeHomesteadItem) string {
	if item == nil {
		return "material"
	}
	if item.Group == "seed" {
		return "seed"
	}
	if item.Group == "crop" || len(item.SeedSources) > 0 {
		return "crop"
	}
	if item.Group == "semi" {
		return "semi"
	}
	if item.Group == "aux" {
		return "aux"
	}
	return "material"
}

func (a *nativeApp) recRarityAllowed(food *nativeFood) bool {
	if !a.settings.RecRaritiesSet && len(a.settings.RecRarities) == 0 {
		return true
	}
	allowed := map[string]bool{}
	for _, tag := range a.settings.RecRarities {
		allowed[tag] = true
	}
	switch {
	case food.Rarity <= 3:
		return allowed["low"]
	case food.Rarity == 4:
		return allowed["purple"]
	default:
		return allowed["gold"]
	}
}

func (a *nativeApp) recommend() *cookPlan {
	analysis := a.analyzeCook()
	totalPlots := analysis.TotalPlots
	planHours := a.homeState.planHours
	if planHours <= 0 {
		planHours = 8
	}
	planMinutes := planHours * 60
	budget := float64(totalPlots) * planHours
	yieldMult := a.cookOutputMultiplier()

	remInit := map[string]float64{}
	for id, qty := range a.cookStock {
		if qty <= 0 {
			continue
		}
		kind := a.classifyCookItem(a.cookItems[id])
		if !a.homeState.planUseStock && (kind == "crop" || kind == "semi") {
			continue
		}
		remInit[id] = qty
	}
	remGrown := map[string]float64{}

	seedByID := map[string]*cookSeedRow{}
	remSeeds := map[string]float64{}
	ownedSeeds := map[string]float64{}
	saveFactor := a.seedCostFactor()
	for _, seed := range analysis.Seeds {
		seedByID[seed.Seed.ID] = seed
		invID := a.cookSeedItem[seed.Seed.Name]
		owned := 0.0
		if invID != "" {
			owned = a.cookStock[invID]
		}
		ownedSeeds[seed.Seed.ID] = owned
		daily := 0.0
		if a.homeState.planShopSeeds {
			daily = seed.Seed.DailyBuyLimit
		}
		remSeeds[seed.Seed.ID] = math.Floor((owned + daily) / saveFactor)
	}

	var candidates []*cookFoodRow
	for _, row := range analysis.Foods {
		if row.EffectivePrice <= 0 || len(row.Food.Recipes) == 0 {
			continue
		}
		if a.homeState.planBoosted && !(row.EffectivePrice > row.Food.SellPrice+1e-6) {
			continue
		}
		if !a.recRarityAllowed(row.Food) {
			continue
		}
		candidates = append(candidates, row)
	}

	plotRem := make([]float64, totalPlots)
	for i := range plotRem {
		plotRem[i] = planMinutes
	}
	remPlotHours := budget
	dishCrafts := map[string]float64{}
	dishStockOnly := map[string]float64{}
	dishFarm := map[string]float64{}
	dishMissing := map[string]float64{}
	plantedSeeds := map[string]float64{}
	plotHoursBySeed := map[string]float64{}

	allocate := func(work []float64, count int, growMin float64) bool {
		for i := 0; i < count; i++ {
			bestIdx, bestRem := -1, -1.0
			for p, remain := range work {
				if remain+1e-6 >= growMin && remain > bestRem {
					bestRem, bestIdx = remain, p
				}
			}
			if bestIdx < 0 {
				return false
			}
			work[bestIdx] = math.Max(0, work[bestIdx]-growMin)
		}
		return true
	}

	trySim := func(row *cookFoodRow) *cookSim {
		recipe := row.Food.Recipes[0]
		sim := &cookSim{
			food:        row,
			deltaInit:   map[string]float64{},
			deltaGrown:  map[string]float64{},
			deltaSeeds:  map[string]float64{},
			queriedInit: map[string]bool{},
		}
		stockValUsed := 0.0
		usedInit := false
		usedGrown := false
		usedMissingAux := false

		getInit := func(id string) float64 { return remInit[id] + sim.deltaInit[id] }
		getGrown := func(id string) float64 { return remGrown[id] + sim.deltaGrown[id] }

		var consume func(id string, qty float64, depth int) bool
		consume = func(id string, qty float64, depth int) bool {
			short := qty
			item := a.cookItems[id]
			sim.queriedInit[id] = true
			if have := getInit(id); have > 0 {
				take := math.Min(have, short)
				sim.deltaInit[id] -= take
				usedInit = true
				if item != nil {
					stockValUsed += take * math.Max(1, item.SellPrice)
				}
				short -= take
				if short <= 1e-9 {
					return true
				}
			}
			if have := getGrown(id); have > 0 {
				take := math.Min(have, short)
				sim.deltaGrown[id] -= take
				usedGrown = true
				if item != nil {
					stockValUsed += take * math.Max(1, item.SellPrice)
				}
				short -= take
				if short <= 1e-9 {
					return true
				}
			}
			if item == nil || depth > 4 {
				return false
			}
			if len(item.Recipes) > 0 {
				r := item.Recipes[0]
				outQ := r.Quantity
				if outQ <= 0 {
					outQ = 1
				}
				runs := math.Ceil(short / outQ)
				for _, req := range r.Required {
					if !consume(req.ID, req.Quantity*runs, depth+1) {
						return false
					}
				}
				leftover := runs*outQ - short
				if leftover > 0 {
					if usedGrown || sim.needPlotHours > 0 {
						sim.deltaGrown[id] += leftover
					} else {
						sim.deltaInit[id] += leftover
					}
				}
				return true
			}
			if pick := a.pickBestSeedForItem(item); pick != nil {
				info := seedByID[pick.Seed.ID]
				if info == nil || info.Metrics.EffYield <= 0 || info.Metrics.EffGrowMin <= 0 {
					return false
				}
				if info.Metrics.EffGrowMin > planMinutes+1e-6 {
					return false
				}
				seedsNeeded := math.Ceil(short / info.Metrics.EffYield)
				haveSeeds := remSeeds[pick.Seed.ID] - sim.deltaSeeds[pick.Seed.ID]
				if haveSeeds < seedsNeeded {
					return false
				}
				hours := seedsNeeded * (info.Metrics.EffGrowMin / 60)
				if sim.needPlotHours+hours > remPlotHours+1e-6 {
					return false
				}
				if sim.workPlots == nil {
					sim.workPlots = make([]float64, len(plotRem))
					copy(sim.workPlots, plotRem)
				}
				if !allocate(sim.workPlots, int(seedsNeeded), info.Metrics.EffGrowMin) {
					return false
				}
				sim.deltaSeeds[pick.Seed.ID] += seedsNeeded
				sim.needPlotHours += hours
				usedGrown = true
				harvested := seedsNeeded * info.Metrics.EffYield
				if harvested > short {
					sim.deltaGrown[id] += harvested - short
				}
				return true
			}
			if a.homeState.planAllowAux {
				usedMissingAux = true
				return true
			}
			return false
		}

		for _, req := range recipe.Required {
			if !consume(req.ID, req.Quantity, 0) {
				return nil
			}
		}
		if sim.needPlotHours <= 1e-6 && !usedInit && !usedGrown {
			return nil
		}
		outQ := recipe.Quantity
		if outQ <= 0 {
			outQ = 1
		}
		craftValue := row.EffectivePrice * outQ * yieldMult
		sim.usesFarm = sim.needPlotHours > 1e-6 || usedGrown
		sim.isStockOnly = !sim.usesFarm && !usedMissingAux
		sim.usedMissingAux = usedMissingAux
		if sim.needPlotHours <= 1e-6 {
			sim.score = 1e9 + craftValue*0.01
			if stockValUsed > 0 {
				sim.score += (craftValue / stockValUsed) * 1000
			}
		} else {
			sim.score = craftValue / sim.needPlotHours
		}
		return sim
	}

	commit := func(sim *cookSim, times float64) {
		for id, delta := range sim.deltaInit {
			remInit[id] = math.Max(0, remInit[id]+delta*times)
		}
		for id, delta := range sim.deltaGrown {
			remGrown[id] = math.Max(0, remGrown[id]+delta*times)
		}
		for id, count := range sim.deltaSeeds {
			total := count * times
			remSeeds[id] = math.Max(0, remSeeds[id]-total)
			plantedSeeds[id] += total
			if info := seedByID[id]; info != nil {
				plotHoursBySeed[id] += total * (info.Metrics.EffGrowMin / 60)
			}
		}
		if sim.workPlots != nil && times == 1 {
			copy(plotRem, sim.workPlots)
		}
		remPlotHours = math.Max(0, remPlotHours-sim.needPlotHours*times)
		dishCrafts[sim.food.Food.ID] += times
		if sim.isStockOnly {
			dishStockOnly[sim.food.Food.ID] += times
		}
		if sim.usesFarm {
			dishFarm[sim.food.Food.ID] += times
		}
		if sim.usedMissingAux {
			dishMissing[sim.food.Food.ID] += times
		}
	}

	truncated := false
	const maxIters = 15000
	for iter := 0; iter < maxIters; iter++ {
		var best *cookSim
		var viable []*cookSim
		for _, candidate := range candidates {
			if sim := trySim(candidate); sim != nil {
				viable = append(viable, sim)
				if best == nil || sim.score > best.score {
					best = sim
				}
			}
		}
		if best == nil {
			break
		}
		batch := 1.0
		hasLeftover := false
		for _, delta := range best.deltaInit {
			if delta > 1e-9 {
				hasLeftover = true
			}
		}
		for _, delta := range best.deltaGrown {
			if delta > 1e-9 {
				hasLeftover = true
			}
		}
		if !best.usesFarm && !hasLeftover {
			var consumed []string
			for id, delta := range best.deltaInit {
				if delta < -1e-9 {
					consumed = append(consumed, id)
				}
			}
			contention := false
			for _, other := range viable {
				if other == best {
					continue
				}
				for _, id := range consumed {
					if other.queriedInit[id] {
						contention = true
						break
					}
				}
				if contention {
					break
				}
			}
			if !contention && len(consumed) > 0 {
				cap := math.Inf(1)
				for _, id := range consumed {
					cap = math.Min(cap, math.Floor(remInit[id]/(-best.deltaInit[id])))
				}
				if !math.IsInf(cap, 1) && cap > 1 {
					batch = cap
				}
			}
		}
		commit(best, batch)
		if iter == maxIters-1 {
			for _, candidate := range candidates {
				if trySim(candidate) != nil {
					truncated = true
					break
				}
			}
		}
	}

	plan := &cookPlan{BudgetPlotHours: budget, UsedPlotHours: budget - remPlotHours, Truncated: truncated}
	totalDishes := 0.0
	if len(analysis.Foods) == 0 {
		return plan
	}
	for id, crafts := range dishCrafts {
		row := analysis.Foods[0]
		found := false
		for _, candidate := range analysis.Foods {
			if candidate.Food.ID == id {
				row = candidate
				found = true
				break
			}
		}
		if !found {
			continue
		}
		outQ := row.Food.Recipes[0].Quantity
		if outQ <= 0 {
			outQ = 1
		}
		qty := math.Round(crafts*outQ*yieldMult*10) / 10
		revenue := math.Round(crafts * outQ * yieldMult * row.EffectivePrice)
		plan.TotalCoins += revenue
		totalDishes += crafts * outQ * yieldMult
		plan.Dishes = append(plan.Dishes, cookPlanDish{
			Food: row, Crafts: crafts, StockOnly: dishStockOnly[id], FarmCrafts: dishFarm[id],
			MissingAux: dishMissing[id], Qty: qty, Revenue: revenue,
		})
	}
	plan.TotalDishes = math.Round(totalDishes*10) / 10
	sort.SliceStable(plan.Dishes, func(i, j int) bool { return plan.Dishes[i].Revenue > plan.Dishes[j].Revenue })

	for id, used := range plantedSeeds {
		info := seedByID[id]
		if info == nil {
			continue
		}
		owned := ownedSeeds[id]
		daily := 0.0
		if a.homeState.planShopSeeds {
			daily = info.Seed.DailyBuyLimit
		}
		actual := math.Min(owned+daily, math.Ceil(used*saveFactor))
		fromOwned := math.Min(actual, owned)
		fromShop := math.Max(0, actual-fromOwned)
		packs := 0.0
		if fromShop > 0 {
			packs = math.Ceil(fromShop / 10)
		}
		cost := packs * info.Seed.PackPrice
		plan.TotalShopSeeds += fromShop
		plan.TotalShopCost += cost
		hours := plotHoursBySeed[id]
		plan.Plants = append(plan.Plants, cookPlanPlant{
			Seed: info, SeedsUsed: used, EstHarvest: math.Round(used * info.Metrics.EffYield),
			FromShop: fromShop, ShopPacks: packs, ShopCost: cost,
			SuggestedPlots: hours / planHours,
		})
	}
	sort.SliceStable(plan.Plants, func(i, j int) bool {
		return plotHoursBySeed[plan.Plants[i].Seed.Seed.ID] > plotHoursBySeed[plan.Plants[j].Seed.Seed.ID]
	})
	return plan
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
