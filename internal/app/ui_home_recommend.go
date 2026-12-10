package app

import (
	"math"
	"sort"
)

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
