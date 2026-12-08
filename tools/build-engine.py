"""从星原计算器的 app.js 里抽出纯计算部分，生成 tools/reference/home-engine.js。

计算器的 app.js 是「计算 + 渲染」混在一个 IIFE 里的，收益表、推荐排田这些算法
都夹在 DOM 代码中间。小玉工具箱要把界面按设计稿重做，所以先把计算边界切出来：
按函数名截取，去掉里面的 DOM 调用，拼成一个只依赖 state 的模块。

它不是抄写，是切片：绝大多数函数体与源文件逐字一致，方便对拍。
少数旧版计算器缺少的字段由下方补丁函数明确补齐，避免重新生成时丢失修复。
用法：python tools/build-engine.py [计算器仓库路径]
未传路径时依次读取 AZURCALC_SRC 环境变量，或在项目目录旁查找
AzurCalc；都找不到则直接报错，不再回退到已删除的固定路径。
"""

from __future__ import annotations

import os
import sys
from pathlib import Path

PROJECT = Path(__file__).resolve().parent.parent


def resolve_source() -> Path:
    if len(sys.argv) > 1:
        return Path(sys.argv[1]).expanduser().resolve()
    if os.environ.get("AZURCALC_SRC"):
        return Path(os.environ["AZURCALC_SRC"]).expanduser().resolve()
    for candidate in (
        PROJECT.parent / "AzurCalc",
        Path.cwd() / "AzurCalc",
    ):
        if (candidate / "web" / "app.js").is_file():
            return candidate
    raise SystemExit(
        "找不到计算器源码。请传入仓库路径，或设置 AZURCALC_SRC，"
        "例如：python tools/build-engine.py D:\\WindowsDev\\AzurCalc"
    )


SRC = resolve_source()
APP = SRC / "web" / "app.js"
OUT = PROJECT / "tools" / "reference" / "home-engine.js"

FUNCTIONS = [
    "fmtNum", "fmtDuration", "fmtPlotHours",
    "getTotalPlots", "getEffectivePlotsForFertile", "getYieldMultiplier",
    "getMarketMultiplier", "getGrowTimeFactor", "getEffectiveCraftSpeedFactor",
    "getCookOutputMultiplier", "getSeedEffectiveCostFactor", "effectiveSeedMetrics",
    "pickBestSeedForItem", "expandMaterial", "collectLeaves", "computeInventoryCraftable",
    "recomputeAll", "classifyItem", "computeRecommendedPlan", "loadSettings",
]

HEADER = """// 由 tools/build-engine.py 从星原计算器 web/app.js 生成，不要手改。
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
"""

FOOTER = """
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
"""


def slice_function(lines: list[str], name: str) -> str:
    start = None
    for index, line in enumerate(lines):
        if line.startswith(f"  function {name}(") or line.startswith(f"  async function {name}("):
            start = index
            break
    if start is None:
        raise SystemExit(f"找不到函数 {name}")
    end = len(lines)
    for index in range(start + 1, len(lines)):
        line = lines[index]
        if line.startswith("  function ") or line.startswith("  async function "):
            end = index
            break
    return "\n".join(lines[start:end]).rstrip()


def patch_farm_speed(body: str) -> str:
    """把旧版计算器漏掉的作物成熟提速补进生长时间计算。"""
    if "farmSpeedDiv" in body:
        return body
    old = """    const speedDiv = 1 + Number(state.waterSpeedPct || 0) / 100;
    return Math.max(0.2, ((1 - pioneerReduce) * (1 - techReduce)) / speedDiv);"""
    new = """    const speedDiv = 1 + Number(state.waterSpeedPct || 0) / 100;
    const farmSpeedDiv = 1 + Number(state.farmSpeedPct || 0) / 100;
    return Math.max(0.2, ((1 - pioneerReduce) * (1 - techReduce)) / (speedDiv * farmSpeedDiv));"""
    if old not in body:
        raise SystemExit("getGrowTimeFactor 结构与预期不一致，无法补 farmSpeedPct")
    return body.replace(old, new, 1)


def patch_load_settings_farm_speed(body: str) -> str:
    """旧版计算器保存了 farmSpeedPct，却没有在读设置时恢复它。"""
    if "loaded.farmSpeedPct" in body:
        return body
    marker = "      if (!loaded.plotsSet && state.normalPlots === 0 && state.fertilePlots === 0) state.normalPlots = 12;\n"
    line = "      if (Number.isFinite(loaded.farmSpeedPct)) state.farmSpeedPct = loaded.farmSpeedPct;\n"
    if marker not in body:
        raise SystemExit("loadSettings 结构与预期不一致，无法补 farmSpeedPct")
    return body.replace(marker, marker + line, 1)


def main() -> None:
    lines = APP.read_text(encoding="utf-8").splitlines()
    chunks = []
    for name in FUNCTIONS:
        body = slice_function(lines, name)
        if name == "recomputeAll":
            # 去掉唯一的 DOM 更新（等效田数徽章）和三个渲染调用
            body = body.replace(
                """    $("effPlotsBadge").textContent = state.fertilePlots > 0
      ? `共 ${totalPlots} 块 · 等效 ${Number(effPlots.toFixed(2))} 块`
      : `共 ${totalPlots} 块`;
""",
                "",
            )
            body = body.replace("""
    updateGlobalKpi();
    updateInventoryBadge();
    renderCurrentTab();
""", "\n")
            body = body.replace("    const effPlots = getEffectivePlotsForFertile();\n", "")
        if name == "loadSettings":
            body = body.replace("\n    syncControlUi();\n", "\n")
            body = patch_load_settings_farm_speed(body)
        if name == "getGrowTimeFactor":
            body = patch_farm_speed(body)
        chunks.append(body)

    engine = HEADER + "\n\n" + "\n\n".join(chunks) + FOOTER
    OUT.parent.mkdir(parents=True, exist_ok=True)
    with OUT.open("w", encoding="utf-8", newline="\n") as handle:
        handle.write(engine)
    print(f"engine.js {len(engine.splitlines())} 行")


if __name__ == "__main__":
    main()
