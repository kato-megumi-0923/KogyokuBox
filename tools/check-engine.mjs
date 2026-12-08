// 数值对拍：用同一份 settings.json 跑 engine.js，打印收益榜前几行。
// 用法：node tools/check-engine.mjs [settings.json 路径]
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, "..");
const settingsPath =
  process.argv[2] ?? join(process.env.LOCALAPPDATA ?? "", "AzurCalc", "settings.json");

const settings = JSON.parse(readFileSync(settingsPath, "utf8"));

// engine.js 是给浏览器写的，这里补最小的运行环境。
globalThis.window = globalThis;
globalThis.localStorage = {
  store: new Map([["homestead-calc.settings.v2", JSON.stringify(settings)]]),
  getItem(key) {
    return this.store.has(key) ? this.store.get(key) : null;
  },
  setItem(key, value) {
    this.store.set(key, String(value));
  },
};
globalThis.fetch = async () => ({
  ok: true,
  json: async () =>
    JSON.parse(readFileSync(join(root, "assets/data/homestead_data.json"), "utf8")),
});

const source = readFileSync(join(root, "tools/reference/home-engine.js"), "utf8");
new Function(source)();

const engine = window.HomeEngine;
await engine.loadData();
await engine.loadSettings();
engine.compute();
engine.state.sortKey ??= "coinsPerPlotHour";

const rows = engine.foods
  .filter((food) => food.coinsPerPlotHour > 0 && food.tierLevel === 1)
  .sort((a, b) => b.coinsPerPlotHour - a.coinsPerPlotHour)
  .slice(0, 6);

console.log(
  JSON.stringify(
    {
      plots: [engine.state.normalPlots, engine.state.fertilePlots],
      rows: rows.map((food) => ({
        name: food.name,
        price: food.effectivePrice,
        plotHours: Number(food.totalPlotHours.toFixed(2)),
        perPlotHour: Number(food.coinsPerPlotHour.toFixed(1)),
        allPlots: Math.round(food.totalPlotsCoinsPerHour),
        stock: food.inventoryCraftable,
        lift: Number(food.valueMultiplier.toFixed(2)),
      })),
    },
    null,
    2,
  ),
);
