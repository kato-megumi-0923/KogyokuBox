// 由 tools/build-engine.py 从星原计算器 web/app.js 生成，不要手改。
// 只保留计算部分：不查询、不渲染任何 DOM。
(() => {
  "use strict";
  const WIKI_BASE = "https://promilia.wiki";
  const TIER_NAMES = {
    1: "普通 · 1星",
    2: "优质 · 2星",
    3: "卓越 · 3星",
    4: "完美 · 4星",
    5: "臻品 · 5星",
  };

  let rawData = null;
  let foodsById = new Map();
  let itemsById = new Map();
  let seedsById = new Map();
  let seedItemIdByName = new Map();
  let analyzedFoods = [];
  let analyzedSeeds = [];

  const state = {
    normalPlots: 12,
    fertilePlots: 0,
    farmSpeedPct: 0,
    plantPioneerPct: 0,
    waterPioneerPct: 0,
    waterSpeedPct: 0,
    seedSavePct: 0,
    techTool1: false,
    techTool2: false,
    techSoilLevel: 0,
    techCookMaster: false,
    techCookTool1: false,
    techCookTool2: false,
    homeLevel: 40,
    craftSpeedPct: 0,
    planHours: 8,
    marketBoosts: {},
    marketDate: "",
    onlineMarketPrices: {},
    todayMarketTags: [],
    tomorrowMarketTags: [],
    usingTomorrowMarket: false,
    favorites: new Set(),
    inventory: {},
    recTierMode: "all",
    recIncludeDailyShop: true,
    recUseStock: true,
    recLimitAux: true,
    recBoostedOnly: false,
    recRarityLow: true,
    recRarityPurple: true,
    recRarityGold: true,
    inventoryJsonPath: "",
  };


  function fmtNum(n, digits = 1) {
    if (!Number.isFinite(n) || n === 0) return "—";
    if (Math.abs(n) >= 1000) return Math.round(n).toLocaleString("zh-CN");
    return Number(n.toFixed(digits)).toLocaleString("zh-CN");
  }

  function fmtDuration(sec) {
    if (!Number.isFinite(sec) || sec <= 0) return "—";
    if (sec < 60) return `${Math.round(sec)}秒`;
    const m = sec / 60;
    if (m < 60) return `${Number(m.toFixed(1))}分`;
    return `${Number((m / 60).toFixed(2))}时`;
  }

  function fmtPlotHours(ph) {
    if (!Number.isFinite(ph) || ph <= 0) return "—";
    if (ph < 1) return `${Number((ph * 60).toFixed(1))} 田·分`;
    return `${Number(ph.toFixed(2))} 田·时`;
  }

  function getTotalPlots() {
    return Math.max(0, (state.normalPlots || 0) + (state.fertilePlots || 0));
  }

  function getEffectivePlotsForFertile() {
    const n = Math.max(0, state.normalPlots || 0);
    const f = Math.max(0, state.fertilePlots || 0);
    return n + f * 1.25;
  }

  function getYieldMultiplier(supportsFertile) {
    if (!supportsFertile) return 1.0;
    const total = (state.normalPlots || 0) + (state.fertilePlots || 0);
    if (total <= 0) return 1.0;
    return ((state.normalPlots || 0) * 1.0 + (state.fertilePlots || 0) * 1.25) / total;
  }

  function getMarketMultiplier(tags) {
    let mult = 1.0;
    let matchedTag = "";
    for (const t of tags || []) {
      const m = state.marketBoosts[t] || 1.0;
      if (m > mult) {
        mult = m;
        matchedTag = t;
      }
    }
    return { mult, matchedTag };
  }

  function getGrowTimeFactor() {
    const pioneerReduce = Math.min(0.6, (Number(state.plantPioneerPct || 0) + Number(state.waterPioneerPct || 0)) / 100);
    const techReduce = (state.techTool1 ? 0.05 : 0) + (state.techTool2 ? 0.05 : 0);
    const speedDiv = 1 + Number(state.waterSpeedPct || 0) / 100;
    const farmSpeedDiv = 1 + Number(state.farmSpeedPct || 0) / 100;
    return Math.max(0.2, ((1 - pioneerReduce) * (1 - techReduce)) / (speedDiv * farmSpeedDiv));
  }

  function getEffectiveCraftSpeedFactor() {
    const techBonus = (state.techCookTool1 ? 10 : 0) + (state.techCookTool2 ? 10 : 0);
    return 1 + (Number(state.craftSpeedPct || 0) + techBonus) / 100;
  }

  function getCookOutputMultiplier() {
    return state.techCookMaster ? 1.1 : 1.0;
  }

  function getSeedEffectiveCostFactor() {
    // With p% chance not to consume a seed (up to 80%), each planted plot consumes (1 - p) seeds on average
    return Math.max(0.2, 1 - Number(state.seedSavePct || 0) / 100);
  }

  function effectiveSeedMetrics(seed) {
    const base = (seed.baseHarvest && seed.baseHarvest[0]) || null;
    const baseYield = base ? Number(base.avgQty || 1) : 1;
    const supportsFertile = (seed.fields || []).includes("良田");
    const yieldMult = getYieldMultiplier(supportsFertile);
    const soilBonus = state.techSoilLevel === 2 ? 0.2 : state.techSoilLevel === 1 ? 0.1 : 0;
    const effYield = baseYield * yieldMult + soilBonus;
    const baseGrowMin = Number(seed.growMinutes || 0);
    const effGrowMin = baseGrowMin > 0 ? baseGrowMin * getGrowTimeFactor() : 0;
    const plotHoursPerUnit = effYield > 0 && effGrowMin > 0 ? (effGrowMin / 60) / effYield : 0;
    return {
      cropId: base ? base.itemId : "",
      cropName: base ? base.name : seed.name,
      baseYield,
      effYield,
      baseGrowMin,
      effGrowMin,
      plotHoursPerUnit,
      supportsFertile,
    };
  }

  function pickBestSeedForItem(item) {
    const sources = item.seedSources || [];
    if (!sources.length) return null;
    let best = null;
    for (const s of sources) {
      const fullSeed = seedsById.get(s.seedId);
      if (!fullSeed) continue;
      const m = effectiveSeedMetrics(fullSeed);
      if (!best || (m.plotHoursPerUnit > 0 && m.plotHoursPerUnit < best.metrics.plotHoursPerUnit)) {
        best = { seed: fullSeed, metrics: m };
      }
    }
    return best;
  }

  function expandMaterial(matId, matName, qty, depth = 0) {
    const item = itemsById.get(matId) || foodsById.get(matId);
    const craftSpeedFactor = 1 + state.craftSpeedPct / 100;
    const node = {
      id: matId,
      name: item ? item.name : matName,
      qty,
      kind: "aux",
      directSell: item ? Number(item.sellPrice || 0) * qty : 0,
      processSec: 0,
      plotHours: 0,
      seedInfo: null,
      sources: item ? (item.sources || []) : [],
      children: [],
    };
    if (!item || depth > 4) return node;

    if (item.recipes && item.recipes.length > 0) {
      const rec = item.recipes[0];
      const outQty = Number(rec.quantity || 1);
      const runs = qty / outQty;
      const unitDur = Number(item.processDuration || item.cookDuration || 0);
      node.kind = "semi";
      node.processSec = (runs * unitDur) / craftSpeedFactor;
      for (const req of rec.required || []) {
        const child = expandMaterial(req.id, req.name, Number(req.quantity || 1) * runs, depth + 1);
        node.children.push(child);
        node.plotHours += child.plotHours;
        node.processSec += child.processSec;
      }
      return node;
    }

    const seedPick = pickBestSeedForItem(item);
    if (seedPick) {
      node.kind = "crop";
      node.seedInfo = seedPick;
      node.plotHours = qty * seedPick.metrics.plotHoursPerUnit;
      return node;
    }

    node.kind = "aux";
    return node;
  }

  function collectLeaves(nodes, cropMap, auxMap, semiMap) {
    for (const n of nodes) {
      if (n.kind === "semi") {
        const cur = semiMap.get(n.id) || { id: n.id, name: n.name, qty: 0, processSec: 0 };
        cur.qty += n.qty;
        cur.processSec += n.processSec;
        semiMap.set(n.id, cur);
        collectLeaves(n.children, cropMap, auxMap, semiMap);
      } else if (n.kind === "crop") {
        const cur = cropMap.get(n.id) || {
          id: n.id, name: n.name, qty: 0, plotHours: 0, directSell: 0, seedInfo: n.seedInfo,
        };
        cur.qty += n.qty;
        cur.plotHours += n.plotHours;
        cur.directSell += n.directSell;
        cropMap.set(n.id, cur);
      } else {
        const cur = auxMap.get(n.id) || {
          id: n.id, name: n.name, qty: 0, directSell: 0, sources: n.sources,
        };
        cur.qty += n.qty;
        cur.directSell += n.directSell;
        auxMap.set(n.id, cur);
      }
    }
  }

  // Compute max dishes craftable right now using existing inventory (both existing semi-finished AND raw crops -> semi-finished!)

  function computeInventoryCraftable(dish) {
    if (!dish.recipes || !dish.recipes.length) return 0;
    const invKeys = Object.keys(state.inventory);
    if (invKeys.length === 0) return 0;

    // Clone inventory pool for simulation
    const pool = {};
    for (const k of invKeys) pool[k] = Number(state.inventory[k] || 0);

    function canConsume(itemId, needQty, depth = 0) {
      const have = pool[itemId] || 0;
      if (have >= needQty) {
        pool[itemId] = have - needQty;
        return true;
      }
      const short = needQty - have;
      const item = itemsById.get(itemId);
      if (!item || !item.recipes || !item.recipes.length || depth > 3) return false;
      pool[itemId] = 0;
      const rec = item.recipes[0];
      const runs = Math.ceil(short / Number(rec.quantity || 1));
      for (const req of rec.required || []) {
        if (!canConsume(req.id, Number(req.quantity || 1) * runs, depth + 1)) return false;
      }
      const produced = runs * Number(rec.quantity || 1);
      pool[itemId] = produced - short;
      return true;
    }

    const rec = dish.recipes[0];
    let made = 0;
    const cap = 5000;
    while (made < cap) {
      const snapshot = { ...pool };
      let ok = true;
      for (const req of rec.required || []) {
        if (!canConsume(req.id, Number(req.quantity || 1), 0)) {
          ok = false;
          break;
        }
      }
      if (!ok) {
        Object.assign(pool, snapshot);
        break;
      }
      made += Number(rec.quantity || 1);
    }
    return made;
  }

  function recomputeAll() {
    if (!rawData) return;
    const craftSpeedFactor = 1 + state.craftSpeedPct / 100;
    const totalPlots = getTotalPlots();

    analyzedFoods = [];
    const bestDishByCropId = new Map();

    for (const f of rawData.foods) {
      if (!f.recipes || f.recipes.length === 0) continue;
      const rec = f.recipes[0];
      const outQty = Number(rec.quantity || 1);
      const tree = [];
      let totalPlotHours = 0;
      let millSec = 0;

      for (const req of rec.required || []) {
        const node = expandMaterial(req.id, req.name, Number(req.quantity || 1) / outQty, 0);
        tree.push(node);
        totalPlotHours += node.plotHours;
        millSec += node.processSec;
      }

      const cropMap = new Map();
      const auxMap = new Map();
      const semiMap = new Map();
      collectLeaves(tree, cropMap, auxMap, semiMap);

      let rawDirectSell = 0;
      for (const c of cropMap.values()) rawDirectSell += c.directSell;
      for (const a of auxMap.values()) rawDirectSell += a.directSell;

      const cookSec = Number(f.cookDuration || 0) / getEffectiveCraftSpeedFactor();
      const totalCraftSec = millSec + cookSec;
      const { mult: marketMult, matchedTag } = getMarketMultiplier(f.marketTags);
      const basePrice = Number(f.sellPrice || 0);
      const onlineExact = !state.usingTomorrowMarket ? state.onlineMarketPrices[f.id] : 0;
      const effectivePrice = onlineExact > 0 ? onlineExact : Math.round(basePrice * marketMult);
      const cookYieldMult = getCookOutputMultiplier();
      const expectedValuePerCraft = effectivePrice * cookYieldMult;

      const coinsPerPlotHour = totalPlotHours > 0 && expectedValuePerCraft > 0 ? expectedValuePerCraft / totalPlotHours : 0;
      const coinsPerCookHour = cookSec > 0 && expectedValuePerCraft > 0 ? expectedValuePerCraft / (cookSec / 3600) : 0;
      const valueMultiplier = rawDirectSell > 0 && expectedValuePerCraft > 0 ? expectedValuePerCraft / rawDirectSell : 0;
      const satietyPerPlotHour = totalPlotHours > 0 && f.satiety > 0 ? f.satiety / totalPlotHours : 0;
      const isPureFarm = auxMap.size === 0 && totalPlotHours > 0;
      const inventoryCraftable = computeInventoryCraftable(f);
      const inventoryValue = Math.round(inventoryCraftable * expectedValuePerCraft);

      const row = {
        ...f,
        tree,
        crops: Array.from(cropMap.values()),
        aux: Array.from(auxMap.values()),
        semis: Array.from(semiMap.values()),
        rawDirectSell,
        totalPlotHours,
        millSec,
        cookSec,
        totalCraftSec,
        marketMult,
        matchedTag,
        basePrice,
        effectivePrice,
        coinsPerPlotHour,
        totalPlotsCoinsPerHour: coinsPerPlotHour * totalPlots,
        coinsPerCookHour,
        valueMultiplier,
        satietyPerPlotHour,
        isPureFarm,
        inventoryCraftable,
        inventoryValue,
      };
      analyzedFoods.push(row);

      for (const c of row.crops) {
        const prev = bestDishByCropId.get(c.id);
        if (!prev || row.coinsPerPlotHour > prev.coinsPerPlotHour) {
          bestDishByCropId.set(c.id, row);
        }
      }
    }

    analyzedSeeds = rawData.seeds.map(seed => {
      const m = effectiveSeedMetrics(seed);
      const cropItem = itemsById.get(m.cropId);
      const basePrice = cropItem ? Number(cropItem.sellPrice || 0) : 0;
      const marketTags = cropItem ? (cropItem.marketTags || []) : [];
      const { mult: marketMult, matchedTag } = getMarketMultiplier(marketTags);
      const directPrice = Math.round(basePrice * marketMult);
      const directPerPlotHour = m.plotHoursPerUnit > 0 && directPrice > 0 ? directPrice / m.plotHoursPerUnit : 0;
      const bestDish = bestDishByCropId.get(m.cropId) || null;
      const bestDishPerPlotHour = bestDish ? bestDish.coinsPerPlotHour : 0;
      const liftRatio = directPerPlotHour > 0 && bestDishPerPlotHour > 0 ? bestDishPerPlotHour / directPerPlotHour : 0;

      return {
        ...seed, ...m, marketTags, marketMult, matchedTag,
        directPrice, directPerPlotHour, bestDish, bestDishPerPlotHour, liftRatio,
      };
    });

  }

  function classifyItem(item) {
    if (item.group === "seed") return "seed";
    if (item.group === "crop" || (item.seedSources && item.seedSources.length > 0)) return "crop";
    if (item.group === "semi") return "semi";
    if (item.group === "aux") return "aux";
    return "material";
  }

  function computeRecommendedPlan() {
    const totalPlots = Math.max(0, (state.normalPlots || 0) + (state.fertilePlots || 0));
    const planMinutes = state.planHours * 60;
    const budgetPlotHours = totalPlots * state.planHours;
    const cookYieldMult = getCookOutputMultiplier();

    // Separate initial stock from newly grown/milled surplus so "纯库存直做" only counts initial stock.
    // When recUseStock is false, skip existing crops & semi-finished goods,
    // while keeping auxiliary materials (meat/eggs/milk/condiments) so recLimitAux still sees real aux inventory.
    const remInitInv = {};
    const remGrownInv = {};
    for (const [k, v] of Object.entries(state.inventory)) {
      if (v <= 0) continue;
      const it = itemsById.get(k);
      const kind = it ? classifyItem(it) : "material";
      if (!state.recUseStock && (kind === "crop" || kind === "semi")) continue;
      remInitInv[k] = Number(v);
    }

    const seedById = new Map(analyzedSeeds.map(s => [s.id, s]));
    const ownedSeedById = {};
    const remSeeds = {};
    for (const s of analyzedSeeds) {
      const invId = seedItemIdByName.get(s.name) || "";
      const owned = invId ? Number(state.inventory[invId] || 0) : 0;
      const daily = state.recIncludeDailyShop ? Number(s.dailyBuyLimit || 0) : 0;
      ownedSeedById[s.id] = owned;
      // Factor in seed-save chance (p% chance not to consume seed -> effective plantings = seeds / (1 - p))
      const saveDiv = getSeedEffectiveCostFactor();
      remSeeds[s.id] = Math.floor((owned + daily) / saveDiv);
    }

    // Filter eligible dishes by tier mode, boosted-only & rarity checkboxes
    const candidates = analyzedFoods.filter(f => {
      if (f.effectivePrice <= 0 || !f.recipes || !f.recipes.length) return false;
      if (state.recBoostedOnly && !(f.effectivePrice > Number(f.sellPrice || 0) + 1e-6)) return false;
      const r = Number(f.rarity || 0);
      if (r <= 3 && !state.recRarityLow) return false;
      if (r === 4 && !state.recRarityPurple) return false;
      if (r >= 5 && !state.recRarityGold) return false;
      if (state.recTierMode === "1" && f.tierLevel !== 1) return false;
      if (state.recTierMode === "2" && f.tierLevel !== 2) return false;
      if (state.recTierMode === "3" && f.tierLevel !== 3) return false;
      if (state.recTierMode === "1-2" && f.tierLevel > 2) return false;
      return true;
    });

    // Discrete per-plot remaining time (in minutes) so 2 plots × 3h can fit at most 2 plantings of a 2h crop
    const plotRemMin = new Float64Array(totalPlots);
    plotRemMin.fill(planMinutes);
    let remPlotHours = budgetPlotHours;

    const dishCrafts = new Map();           // dishId -> number of crafts
    const dishStockOnlyCrafts = new Map();  // dishId -> crafts made 100% from initial inventory (no missing aux)
    const dishFarmCrafts = new Map();       // dishId -> crafts that used new planting or newly grown surplus
    const dishMissingAuxCrafts = new Map(); // dishId -> crafts that skipped missing aux (when !recLimitAux)
    const plantedSeeds = new Map();         // seedId -> count of plantings
    const plotHoursBySeed = new Map();      // seedId -> plot-hours allocated

    function allocatePlots(workPlots, count, growMin) {
      for (let i = 0; i < count; i++) {
        let bestIdx = -1;
        let bestRem = -1;
        for (let p = 0; p < workPlots.length; p++) {
          const r = workPlots[p];
          if (r + 1e-6 >= growMin && r > bestRem) {
            bestRem = r;
            bestIdx = p;
          }
        }
        if (bestIdx < 0) return false;
        workPlots[bestIdx] = Math.max(0, workPlots[bestIdx] - growMin);
      }
      return true;
    }

    // Simulate making 1 craft of dish `f` against current pools without mutating them
    function trySimulateOne(f) {
      const rec = f.recipes[0];
      const deltaInit = {};
      const deltaGrown = {};
      const deltaSeeds = {};
      const queriedInit = new Set();
      let workPlots = null;
      let needPlotHours = 0;
      let stockValUsed = 0;
      let usedInitStock = false;
      let usedGrown = false;
      let usedMissingAux = false;
      let missingAuxCount = 0;

      function getInit(id) {
        return (remInitInv[id] || 0) + (deltaInit[id] || 0);
      }
      function getGrown(id) {
        return (remGrownInv[id] || 0) + (deltaGrown[id] || 0);
      }
      function addInit(id, delta) {
        deltaInit[id] = (deltaInit[id] || 0) + delta;
      }
      function addGrown(id, delta) {
        deltaGrown[id] = (deltaGrown[id] || 0) + delta;
      }
      function getSeed(sid) {
        return (remSeeds[sid] || 0) - (deltaSeeds[sid] || 0);
      }

      function consume(itemId, qty, depth = 0) {
        let short = qty;
        const it = itemsById.get(itemId);
        queriedInit.add(itemId);

        // 0a. Consume from initial inventory first
        const haveInit = getInit(itemId);
        if (haveInit > 0) {
          const take = Math.min(haveInit, short);
          addInit(itemId, -take);
          usedInitStock = true;
          if (it) stockValUsed += take * Math.max(1, Number(it.sellPrice || 1));
          short -= take;
          if (short <= 1e-9) return true;
        }

        // 0b. Consume from newly grown/milled surplus
        const haveGrown = getGrown(itemId);
        if (haveGrown > 0) {
          const take = Math.min(haveGrown, short);
          addGrown(itemId, -take);
          usedGrown = true;
          if (it) stockValUsed += take * Math.max(1, Number(it.sellPrice || 1));
          short -= take;
          if (short <= 1e-9) return true;
        }

        if (!it || depth > 4) return false;

        // 1. Craftable semi-finished (e.g. flour, sauce, mash)
        if (it.recipes && it.recipes.length > 0) {
          const r = it.recipes[0];
          const outQ = Number(r.quantity || 1);
          const runs = Math.ceil(short / outQ);
          const prevGrown = usedGrown;
          const prevPH = needPlotHours;
          const prevMissing = missingAuxCount;
          for (const req of r.required || []) {
            if (!consume(req.id, Number(req.quantity || 1) * runs, depth + 1)) return false;
          }
          const leftover = runs * outQ - short;
          if (leftover > 0 && missingAuxCount === prevMissing) {
            if (usedGrown || needPlotHours > prevPH || prevGrown) addGrown(itemId, leftover);
            else addInit(itemId, leftover);
          }
          return true;
        }

        // 2. Farm crop -> plant seeds on discrete plots
        const seedPick = pickBestSeedForItem(it);
        if (seedPick) {
          const sid = seedPick.seed.id;
          const sInfo = seedById.get(sid);
          if (!sInfo || sInfo.effYield <= 0 || sInfo.effGrowMin <= 0) return false;
          if (sInfo.effGrowMin > planMinutes + 1e-6) return false;
          const seedsNeeded = Math.ceil(short / sInfo.effYield);
          if (getSeed(sid) < seedsNeeded) return false;
          const ph = seedsNeeded * (sInfo.effGrowMin / 60);
          if (needPlotHours + ph > remPlotHours + 1e-6) return false;
          if (!workPlots) workPlots = new Float64Array(plotRemMin);
          if (!allocatePlots(workPlots, seedsNeeded, sInfo.effGrowMin)) return false;
          deltaSeeds[sid] = (deltaSeeds[sid] || 0) + seedsNeeded;
          needPlotHours += ph;
          usedGrown = true;
          const harvested = seedsNeeded * sInfo.effYield;
          if (harvested > short) addGrown(itemId, harvested - short);
          return true;
        }

        // 3. Auxiliary material (meat/eggs/milk/salt/sugar/flowers)
        if (!state.recLimitAux) {
          usedMissingAux = true;
          missingAuxCount++;
          return true;
        }
        return false;
      }

      for (const req of rec.required || []) {
        if (!consume(req.id, Number(req.quantity || 1), 0)) return null;
      }

      // Guard against infinite phantom crafts when recLimitAux is disabled and a dish consumes 0 plots & 0 real stock
      if (needPlotHours <= 1e-6 && !usedInitStock && !usedGrown) return null;

      const outQ = Number(rec.quantity || 1);
      const craftValue = f.effectivePrice * outQ * cookYieldMult;
      const usesFarm = needPlotHours > 1e-6 || usedGrown;
      const isStockOnly = !usesFarm && !usedMissingAux;

      let score;
      if (needPlotHours <= 1e-6) {
        // Pure-stock (or already-harvested surplus) profit: prefer highest coin-per-stock-value ratio
        score = 1e9 + (stockValUsed > 0 ? (craftValue / stockValUsed) * 1000 : 0) + craftValue * 0.01;
      } else {
        score = craftValue / needPlotHours;
      }
      return { f, deltaInit, deltaGrown, deltaSeeds, queriedInit, workPlots, needPlotHours, usesFarm, isStockOnly, usedMissingAux, score };
    }

    const commitBatch = (sim, times) => {
      for (const [k, d] of Object.entries(sim.deltaInit)) {
        remInitInv[k] = Math.max(0, (remInitInv[k] || 0) + d * times);
      }
      for (const [k, d] of Object.entries(sim.deltaGrown)) {
        remGrownInv[k] = Math.max(0, (remGrownInv[k] || 0) + d * times);
      }
      for (const [sid, cnt] of Object.entries(sim.deltaSeeds)) {
        const totalCnt = cnt * times;
        remSeeds[sid] = Math.max(0, (remSeeds[sid] || 0) - totalCnt);
        plantedSeeds.set(sid, (plantedSeeds.get(sid) || 0) + totalCnt);
        const sInfo = seedById.get(sid);
        if (sInfo) {
          plotHoursBySeed.set(sid, (plotHoursBySeed.get(sid) || 0) + totalCnt * (sInfo.effGrowMin / 60));
        }
      }
      if (sim.workPlots && times === 1) {
        plotRemMin.set(sim.workPlots);
      }
      remPlotHours = Math.max(0, remPlotHours - sim.needPlotHours * times);
      dishCrafts.set(sim.f.id, (dishCrafts.get(sim.f.id) || 0) + times);
      if (sim.isStockOnly) {
        dishStockOnlyCrafts.set(sim.f.id, (dishStockOnlyCrafts.get(sim.f.id) || 0) + times);
      }
      if (sim.usesFarm) {
        dishFarmCrafts.set(sim.f.id, (dishFarmCrafts.get(sim.f.id) || 0) + times);
      }
      if (sim.usedMissingAux) {
        dishMissingAuxCrafts.set(sim.f.id, (dishMissingAuxCrafts.get(sim.f.id) || 0) + times);
      }
    };

    const MAX_ITERS = 15000;
    let truncated = false;
    for (let iter = 0; iter < MAX_ITERS; iter++) {
      let best = null;
      const viableSims = [];
      for (const f of candidates) {
        const sim = trySimulateOne(f);
        if (sim) {
          viableSims.push(sim);
          if (!best || sim.score > best.score) best = sim;
        }
      }
      if (!best) break;

      // Only O(1) batch non-farm steps with no leftover surplus AND zero overlap between
      // best's consumed initial-inventory keys and ANY other viable candidate's queriedInit set.
      // Because trySimulateOne(other) only depends on keys in other.queriedInit, disjointness guarantees
      // batching produces the exact same sequence as step-by-step greedy.
      let batch = 1;
      const hasLeftover =
        Object.values(best.deltaInit).some(d => d > 1e-9) ||
        Object.values(best.deltaGrown).some(d => d > 1e-9);
      if (!best.usesFarm && !hasLeftover) {
        const consumedKeys = Object.entries(best.deltaInit)
          .filter(([, d]) => d < -1e-9)
          .map(([k]) => k);
        const hasContention = viableSims.some(other => {
          if (other === best) return false;
          for (const k of consumedKeys) {
            if (other.queriedInit.has(k)) return true;
          }
          return false;
        });
        if (!hasContention && consumedKeys.length > 0) {
          let cap = Infinity;
          for (const k of consumedKeys) {
            cap = Math.min(cap, Math.floor((remInitInv[k] || 0) / (-best.deltaInit[k])));
          }
          if (Number.isFinite(cap) && cap > 1) batch = cap;
        }
      }

      commitBatch(best, batch);

      if (iter === MAX_ITERS - 1) {
        truncated = candidates.some(f => Boolean(trySimulateOne(f)));
      }
    }

    // Build output summaries (factoring in 料理达人 +10% expected output)
    let totalCoins = 0;
    let totalDishesRaw = 0;
    const dishList = [];
    for (const [fid, crafts] of dishCrafts.entries()) {
      const f = analyzedFoods.find(x => x.id === fid);
      if (!f) continue;
      const outQ = Number(f.recipes[0].quantity || 1);
      const stockOnlyCrafts = dishStockOnlyCrafts.get(fid) || 0;
      const farmCrafts = dishFarmCrafts.get(fid) || 0;
      const missingAuxCrafts = dishMissingAuxCrafts.get(fid) || 0;
      const qty = Math.round(crafts * outQ * cookYieldMult * 10) / 10;
      const stockOnlyQty = Math.round(stockOnlyCrafts * outQ * cookYieldMult * 10) / 10;
      const farmQty = Math.round(farmCrafts * outQ * cookYieldMult * 10) / 10;
      const missingAuxQty = Math.round(missingAuxCrafts * outQ * cookYieldMult * 10) / 10;
      const revenue = Math.round(crafts * outQ * cookYieldMult * f.effectivePrice);
      totalCoins += revenue;
      totalDishesRaw += crafts * outQ * cookYieldMult;
      dishList.push({
        food: f,
        crafts,
        stockOnlyCrafts,
        farmCrafts,
        missingAuxCrafts,
        qty,
        stockOnlyQty,
        farmQty,
        missingAuxQty,
        revenue,
      });
    }
    dishList.sort((a, b) => b.revenue - a.revenue);
    const totalDishes = Math.round(totalDishesRaw * 10) / 10;

    let totalShopSeeds = 0;
    let totalShopCost = 0;
    const plantList = [];
    const saveFactor = getSeedEffectiveCostFactor();
    for (const [sid, seedsUsed] of plantedSeeds.entries()) {
      const sInfo = seedById.get(sid);
      if (!sInfo) continue;
      const owned = ownedSeedById[sid] || 0;
      const dailyCap = state.recIncludeDailyShop ? Number(sInfo.dailyBuyLimit || 0) : 0;
      const actualConsumed = Math.min(owned + dailyCap, Math.ceil(seedsUsed * saveFactor));
      const fromOwned = Math.min(actualConsumed, owned);
      const fromShop = Math.max(0, actualConsumed - owned);
      const shopPacks = fromShop > 0 ? Math.ceil(fromShop / 10) : 0;
      const shopCost = shopPacks * Number(sInfo.packPrice || 0);
      totalShopSeeds += fromShop;
      totalShopCost += shopCost;
      const ph = plotHoursBySeed.get(sid) || 0;
      plantList.push({
        seed: sInfo,
        seedsUsed,
        actualConsumed,
        dailyCap,
        fromOwned,
        fromShop,
        shopPacks,
        shopCost,
        estHarvest: Math.round(seedsUsed * sInfo.effYield),
        plotHours: ph,
        suggestedPlots: state.planHours > 0 ? ph / state.planHours : 0,
      });
    }
    plantList.sort((a, b) => b.plotHours - a.plotHours);

    return {
      budgetPlotHours,
      usedPlotHours: budgetPlotHours - remPlotHours,
      totalCoins,
      totalDishes,
      totalShopSeeds,
      totalShopCost,
      dishList,
      plantList,
      truncated,
    };
  }

  async function loadSettings() {
    let loaded = null;
    if (window.mygo && window.mygo.call) {
      try { loaded = await window.mygo.call("SettingsService.Load"); } catch {}
    }
    if (!loaded) {
      try { loaded = JSON.parse(localStorage.getItem("homestead-calc.settings.v2") || "null"); } catch {}
    }
    if (loaded) {
      if (Number.isFinite(loaded.normalPlots) && loaded.normalPlots >= 0) state.normalPlots = loaded.normalPlots;
      if (Number.isFinite(loaded.fertilePlots) && loaded.fertilePlots >= 0) state.fertilePlots = loaded.fertilePlots;
      if (!loaded.plotsSet && state.normalPlots === 0 && state.fertilePlots === 0) state.normalPlots = 12;
      if (Number.isFinite(loaded.farmSpeedPct)) state.farmSpeedPct = loaded.farmSpeedPct;
      if (Number.isFinite(loaded.plantPioneerPct)) state.plantPioneerPct = loaded.plantPioneerPct;
      if (Number.isFinite(loaded.waterPioneerPct)) state.waterPioneerPct = loaded.waterPioneerPct;
      if (Number.isFinite(loaded.waterSpeedPct)) state.waterSpeedPct = loaded.waterSpeedPct;
      if (Number.isFinite(loaded.seedSavePct)) state.seedSavePct = loaded.seedSavePct;
      state.techTool1 = Boolean(loaded.techTool1);
      state.techTool2 = Boolean(loaded.techTool2);
      if (Number.isFinite(loaded.techSoilLevel)) state.techSoilLevel = loaded.techSoilLevel;
      state.techCookMaster = Boolean(loaded.techCookMaster);
      state.techCookTool1 = Boolean(loaded.techCookTool1);
      state.techCookTool2 = Boolean(loaded.techCookTool2);
      if (Number.isFinite(loaded.homeLevel) && loaded.homeLevel > 0) state.homeLevel = loaded.homeLevel;
      if (Number.isFinite(loaded.craftSpeedPct)) state.craftSpeedPct = loaded.craftSpeedPct;
      if (loaded.marketBoosts && typeof loaded.marketBoosts === "object") state.marketBoosts = loaded.marketBoosts;
      if (typeof loaded.marketDate === "string") state.marketDate = loaded.marketDate;
      if (Array.isArray(loaded.todayMarketTags)) state.todayMarketTags = loaded.todayMarketTags;
      if (Array.isArray(loaded.tomorrowMarketTags)) state.tomorrowMarketTags = loaded.tomorrowMarketTags;
      if (Array.isArray(loaded.favorites)) state.favorites = new Set(loaded.favorites);
      if (loaded.inventory && typeof loaded.inventory === "object") state.inventory = loaded.inventory;
      if (Array.isArray(loaded.recRarities) && (loaded.recRaritiesSet || loaded.recRarities.length > 0)) {
        const set = new Set(loaded.recRarities);
        state.recRarityLow = set.has("low");
        state.recRarityPurple = set.has("purple");
        state.recRarityGold = set.has("gold");
      }
      if (typeof loaded.recBoostedOnly === "boolean") state.recBoostedOnly = loaded.recBoostedOnly;
      if (typeof loaded.inventoryJsonPath === "string") state.inventoryJsonPath = loaded.inventoryJsonPath;
    }
  }
  async function loadData(url = "./data/homestead_data.json") {
    const response = await fetch(url);
    rawData = await response.json();
    foodsById = new Map(rawData.foods.map((f) => [f.id, f]));
    itemsById = new Map(Object.entries(rawData.items));
    seedsById = new Map(rawData.seeds.map((s) => [s.id, s]));
    seedItemIdByName = new Map();
    for (const [id, item] of itemsById.entries()) {
      if (item.group === "seed") seedItemIdByName.set(item.name, id);
    }
    return rawData;
  }

  function compute() {
    recomputeAll();
    return { foods: analyzedFoods, seeds: analyzedSeeds };
  }

  // 料理详情：直接配方 + 按库存抵扣后的缺料，缺料再展开成底层作物/半成品。
  function recipePlan(dishId, crafts, deduct) {
    const dish = analyzedFoods.find((f) => f.id === dishId) || foodsById.get(dishId);
    if (!dish || !dish.recipes || !dish.recipes.length) return null;
    const recipe = dish.recipes[0];
    const outQty = Number(recipe.quantity || 1);
    const runs = Math.max(0, Number(crafts) || 0) / outQty;
    const rows = [];
    let shortTotal = 0;
    for (const req of recipe.required || []) {
      const need = Number(req.quantity || 1) * runs;
      const stock = deduct ? Number(state.inventory[req.id] || 0) : 0;
      const missing = Math.max(0, need - stock);
      shortTotal += missing;
      rows.push({
        id: req.id,
        name: req.name,
        unit: (itemsById.get(req.id) || {}).name || "",
        need,
        stock,
        missing,
        short: missing > 0,
      });
    }
    const leaves = new Map();
    for (const row of rows) {
      if (row.missing <= 0) continue;
      const node = expandMaterial(row.id, row.name, row.missing, 0);
      const crops = new Map();
      const aux = new Map();
      const semis = new Map();
      collectLeaves([node], crops, aux, semis);
      for (const item of [...crops.values(), ...aux.values(), ...semis.values()]) {
        const prev = leaves.get(item.id) || { id: item.id, name: item.name, qty: 0, kind: crops.has(item.id) ? "crop" : semis.has(item.id) ? "semi" : "aux" };
        prev.qty += item.qty;
        leaves.set(item.id, prev);
      }
    }
    return { dish, rows, shortage: Array.from(leaves.values()), shortTotal };
  }

  function saveSettings() {
    const payload = {
      normalPlots: state.normalPlots,
      fertilePlots: state.fertilePlots,
      plotsSet: true,
      farmSpeedPct: state.farmSpeedPct,
      plantPioneerPct: state.plantPioneerPct,
      waterPioneerPct: state.waterPioneerPct,
      waterSpeedPct: state.waterSpeedPct,
      seedSavePct: state.seedSavePct,
      techTool1: state.techTool1,
      techTool2: state.techTool2,
      techSoilLevel: state.techSoilLevel,
      techCookMaster: state.techCookMaster,
      techCookTool1: state.techCookTool1,
      techCookTool2: state.techCookTool2,
      homeLevel: state.homeLevel,
      craftSpeedPct: state.craftSpeedPct,
      marketBoosts: state.marketBoosts,
      marketDate: state.marketDate,
      todayMarketTags: state.todayMarketTags,
      tomorrowMarketTags: state.tomorrowMarketTags,
      favorites: Array.from(state.favorites),
      inventory: state.inventory,
      recRarities: [
        ...(state.recRarityLow ? ["low"] : []),
        ...(state.recRarityPurple ? ["purple"] : []),
        ...(state.recRarityGold ? ["gold"] : []),
      ],
      recRaritiesSet: true,
      recBoostedOnly: state.recBoostedOnly,
      inventoryJsonPath: state.inventoryJsonPath,
    };
    try { localStorage.setItem("homestead-calc.settings.v2", JSON.stringify(payload)); } catch {}
    if (window.mygo && window.mygo.call) {
      window.mygo.call("SettingsService.Save", payload).catch(() => {});
    }
  }

  window.HomeEngine = {
    state,
    loadData,
    loadSettings,
    saveSettings,
    compute,
    recipePlan,
    recommend: () => computeRecommendedPlan(),
    get foods() { return analyzedFoods; },
    get seeds() { return analyzedSeeds; },
    get raw() { return rawData; },
    get items() { return Array.from(itemsById.values()); },
    itemById: (id) => itemsById.get(id),
    itemByName: (name) => Array.from(itemsById.values()).find((item) => item.name === name) || null,
    seedById: (id) => seedsById.get(id),
    fmtNum,
    fmtDuration,
    fmtPlotHours,
  };
})();
