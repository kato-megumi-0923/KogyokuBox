package app

import (
	"math"
	"sort"
)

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
