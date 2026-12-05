// 家园页的界面层：只管渲染与交互，数值全部来自 HomeEngine（engine.js）。
(() => {
  const E = window.HomeEngine;
  if (!E) return;
  const state = E.state;
  const $ = (id) => document.getElementById(id);

  let tab = "income";
  let foodFilter = "all";
  let sortKey = "coinsPerPlotHour";
  let desc = true;
  let cropFilter = "all";
  let currentDish = null;
  let booted = false;

  const fmtInt = (n) => (Number.isFinite(n) ? Math.round(n).toLocaleString("zh-CN") : "—");
  const fmt1 = (n) => (Number.isFinite(n) && n !== 0 ? n.toFixed(1) : "—");
  const pct = (n) => `${Math.round(n * 100)}%`;

  function tierLabel(level) {
    return ["", "普通 · 1星", "优质 · 2星", "卓越 · 3星", "完美 · 4星", "臻品 · 5星"][level] || "";
  }

  const PANES_ORDER = ["income", "crops", "plan"];
  const PANE_EASE = "cubic-bezier(.22, .61, .36, 1)";
  const PANE_MOTION = 360;
  const paneEntrances = new WeakMap();
  const paneTravel = () => Math.max(72, Math.round(window.innerWidth * 0.1));

  function activePane() {
    return document.querySelector(`[data-pane="${tab}"]`);
  }

  // 和一级导航一致：目标按钮在右边时 -1，画面从左侧滑入向右平移。
  function tabDirection(fromButton, toButton, fallback = 1) {
    if (!fromButton || !toButton) return fallback;
    const fromLeft = fromButton.getBoundingClientRect().left;
    const toLeft = toButton.getBoundingClientRect().left;
    if (!Number.isFinite(fromLeft) || !Number.isFinite(toLeft) || fromLeft === toLeft) return fallback;
    return toLeft > fromLeft ? -1 : 1;
  }

  // 和「我的奇波」一级页切换同一套：按方向横向滑入，透明度 0.28 → 1。
  function enterPane(node, direction) {
    if (!node || !direction) return;
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    paneEntrances.get(node)?.cancel();
    paneEntrances.set(node, node.animate([
      { opacity: 0.28, transform: `translate3d(${paneTravel() * direction}px, 0, 0)` },
      { opacity: 1, transform: "translate3d(0, 0, 0)" },
    ], { duration: PANE_MOTION, easing: PANE_EASE }));
  }

  let paneSurfaceTransition = null;
  let paneSurfaceSerial = 0;
  const paneSurfaceOwners = new WeakMap();

  // 家园页内部的收益 / 作物 / 规划也走同一套转场：
  // 旧 pane 淡出，新 pane 按方向滑入，不再只是“换一下内容”。
  function swapPane(oldNode, nextNode, update, direction) {
    if (!oldNode || !nextNode || oldNode === nextNode ||
        matchMedia("(prefers-reduced-motion: reduce)").matches ||
        !document.startViewTransition) {
      update();
      enterPane(nextNode, direction);
      return;
    }
    paneSurfaceTransition?.skipTransition?.();
    const root = document.documentElement;
    const token = ++paneSurfaceSerial;
    let transition;
    const cleanup = () => {
      if (paneSurfaceOwners.get(oldNode) === token) {
        oldNode.style.removeProperty("view-transition-name");
        paneSurfaceOwners.delete(oldNode);
      }
      if (paneSurfaceOwners.get(nextNode) === token) {
        nextNode.style.removeProperty("view-transition-name");
        paneSurfaceOwners.delete(nextNode);
      }
      if (token === paneSurfaceSerial) {
        if (root.dataset.swapDirection) delete root.dataset.swapDirection;
        if (paneSurfaceTransition === transition) paneSurfaceTransition = null;
      }
    };
    paneEntrances.get(oldNode)?.cancel();
    paneEntrances.get(nextNode)?.cancel();
    oldNode.style.viewTransitionName = "inner-page";
    nextNode.style.viewTransitionName = "inner-page";
    paneSurfaceOwners.set(oldNode, token);
    paneSurfaceOwners.set(nextNode, token);
    root.dataset.swapDirection = direction >= 0 ? "forward" : "back";
    try {
      transition = document.startViewTransition(() => update());
    } catch {
      cleanup();
      update();
      enterPane(nextNode, direction);
      return;
    }
    paneSurfaceTransition = transition;
    Promise.resolve(transition.finished).catch(() => {}).finally(cleanup);
  }

  function resetPaneScroll(node) {
    for (let parent = node?.parentElement; parent && parent !== document.body; parent = parent.parentElement) {
      if (/(auto|scroll)/.test(getComputedStyle(parent).overflowY) && parent.scrollHeight > parent.clientHeight) {
        parent.scrollTo(0, 0);
        return;
      }
    }
  }

  function switchTab(next) {
    const previous = tab;
    const oldPane = activePane();
    tab = next;
    // 料理详情只属于收益页，切走就收起。
    if (next !== "income") closeRecipe();
    for (const button of $("home-tabs").querySelectorAll("[data-tab]")) {
      button.setAttribute("aria-selected", String(button.dataset.tab === tab));
    }
    syncSegIndicator();
    const nextPane = activePane();
    const applyPane = () => {
      for (const pane of document.querySelectorAll("#view-home [data-pane]")) {
        pane.hidden = pane.dataset.pane !== tab;
      }
      renderTab();
      resetPaneScroll(nextPane);
    };
    if (previous !== next) {
      const nav = $("home-tabs");
      const order = Math.sign(PANES_ORDER.indexOf(next) - PANES_ORDER.indexOf(previous)) || 1;
      const direction = tabDirection(
        nav.querySelector(`[data-tab="${previous}"]`),
        nav.querySelector(`[data-tab="${next}"]`),
        -order,
      );
      swapPane(oldPane, nextPane, applyPane, direction);
    } else {
      applyPane();
    }
  }

  // 分段导航的选中块滑动，和「我的奇波」的 tab-indicator 用同一套位移与缓动。
  // 一级导航和页面里的二级分组共用这一份，避免每加一个分组就少一段动效。
  function syncSegIndicator(instant = false, nav = $("home-tabs"), selector = '[data-tab][aria-selected="true"]') {
    if (!nav) return;
    const active = nav.querySelector(selector);
    if (!active || !active.offsetWidth) return;
    let indicator = nav.querySelector(".seg-indicator");
    if (!indicator) {
      indicator = document.createElement("span");
      indicator.className = "seg-indicator";
      indicator.setAttribute("aria-hidden", "true");
      nav.prepend(indicator);
      instant = true;
    }
    const width = `${active.offsetWidth}px`;
    const height = `${active.offsetHeight}px`;
    const transform = `translate3d(${active.offsetLeft}px, ${active.offsetTop}px, 0px)`;
    if (indicator.style.width === width && indicator.style.height === height && indicator.style.transform === transform) return;
    if (instant) indicator.classList.add("is-instant");
    indicator.style.width = width;
    indicator.style.height = height;
    indicator.style.transform = transform;
    nav.classList.add("has-indicator");
    if (instant) {
      indicator.getBoundingClientRect();
      indicator.classList.remove("is-instant");
    }
  }

  // —— 共用参数 ——
  function syncParams() {
    $("home-normal").value = state.normalPlots;
    $("home-fertile").value = state.fertilePlots;
    $("home-plan-hours").value = state.planHours;
    $("home-plan-hours-2").value = state.planHours;
    $("home-plan-stock").checked = state.recUseStock;
    $("home-plan-shop-seeds").checked = state.recIncludeDailyShop;
    $("home-plan-aux").checked = !state.recLimitAux;
    // 「只看行情加成」是这版新加的可见开关，旧配置里的隐形 true 一律不继承。
    $("home-plan-boosted").checked = false;
    state.recBoostedOnly = false;
    $("home-market-mode").value = state.usingTomorrowMarket ? "tomorrow" : "today";
    $("home-active-production").textContent = productionSummary();
    $("home-multiplier").hidden = $("home-market-mode").value !== "manual";
  }

  function allMarketTags() {
    const set = new Set();
    for (const food of E.foods) for (const tag of food.marketTags || []) set.add(tag);
    for (const seed of E.seeds) for (const tag of seed.marketTags || []) set.add(tag);
    // 接口有时会给出料理/种子都用不到的标签（例如材料类「动物素材」），也要能看见并调倍率。
    for (const tag of Object.keys(state.marketBoosts || {})) set.add(tag);
    for (const tag of state.todayMarketTags || []) set.add(tag);
    return Array.from(set).sort();
  }

  // 手动倍率：把同一个倍率写进全部行情标签，只影响本地估算，不改接口数据。
  function applyManualMultiplier(value) {
    const mult = Math.max(1, Math.min(3, Number(value) || 1));
    state.marketBoosts = {};
    if (mult > 1) for (const tag of allMarketTags()) state.marketBoosts[tag] = mult;
    headerRefresh();
    renderMarket();
    E.saveSettings();
  }

  function productionSummary() {
    const bits = [];
    if (state.farmSpeedPct) bits.push(`作物成熟提速 ${state.farmSpeedPct}%`);
    if (state.plantPioneerPct) bits.push(`种植先锋 ${state.plantPioneerPct}%`);
    if (state.waterPioneerPct) bits.push(`浇水先锋 ${state.waterPioneerPct}%`);
    if (state.waterSpeedPct) bits.push(`浇水提速 ${state.waterSpeedPct}%`);
    if (state.seedSavePct) bits.push(`省种 ${state.seedSavePct}%`);
    if (state.craftSpeedPct) bits.push(`加工提速 ${state.craftSpeedPct}%`);
    if (state.techTool1) bits.push("农具Ⅰ");
    if (state.techTool2) bits.push("农具Ⅱ");
    if (state.techCookTool1) bits.push("加工工具Ⅰ");
    if (state.techCookTool2) bits.push("加工工具Ⅱ");
    if (state.techCookMaster) bits.push("料理达人");
    if (state.techSoilLevel) bits.push(`土壤 ${state.techSoilLevel === 2 ? "Ⅱ" : "Ⅰ"}`);
    return bits.length ? `奇波与科技：${bits.join(" · ")}` : "奇波与科技：未加成";
  }

  function applyPlots() {
    const normal = Math.max(0, Math.min(200, Number($("home-normal").value) || 0));
    const fertile = Math.max(0, Math.min(200, Number($("home-fertile").value) || 0));
    state.normalPlots = normal;
    state.fertilePlots = fertile;
    // 手动改过就不再声称「读自存档」。
    state.plotsFromSave = false;
    headerRefresh();
  }

  // 田块数直接取存档导出里的 farmlands（旱田/良田是逐块摆放，只能数建筑数据）。
  // 没有这个字段（旧版 mod 导出）就保留手填值，不覆盖。
  async function syncPlotsFromSave() {
    if (!window.mygo || !window.mygo.call) return false;
    const path = state.inventoryJsonPath;
    if (!path) return false;
    try {
      const raw = await window.mygo.call("InventoryService.ReadInventoryJSON", path);
      const payload = JSON.parse(raw);
      // 新模组只导出一个 data.json，背包与田地都在 inventory 里；旧文件仍是平铺。
      const root = payload && payload.inventory && typeof payload.inventory === "object"
        ? payload.inventory : payload;
      const farm = root && (root.farmlands || root.Farmlands);
      if (!farm) return false;
      const normal = Number(farm.normal ?? farm.Normal ?? 0);
      const fertile = Number(farm.fertile ?? farm.Fertile ?? 0);
      if (!(normal > 0 || fertile > 0)) return false;
      state.plotsFromSave = true;
      if (normal === state.normalPlots && fertile === state.fertilePlots) return true;
      state.normalPlots = normal;
      state.fertilePlots = fertile;
      E.saveSettings();
      return true;
    } catch (error) {
      return false;
    }
  }

  // 库存同样只读存档：仓库页看到的和收益榜「库存可做」是同一份数据。
  async function syncInventoryFromSave() {
    if (!window.mygo || !window.mygo.call) return false;
    const path = state.inventoryJsonPath;
    if (!path) return false;
    try {
      const raw = await window.mygo.call("InventoryService.ReadInventoryJSON", path);
      const payload = JSON.parse(raw);
      const root = payload && payload.inventory && typeof payload.inventory === "object"
        ? payload.inventory : payload;
      const rows = [
        ...(Array.isArray(root.items) ? root.items : []),
        ...(Array.isArray(root.seed_warehouse) ? root.seed_warehouse : []),
      ];
      const map = {};
      for (const row of rows) {
        const name = row.name;
        const qty = Number(row.count) || 0;
        if (!name || qty <= 0) continue;
        const found = E.itemByName(name);
        if (found) map[found.id] = (map[found.id] || 0) + qty;
      }
      // data.json 可能是一份空背包；这里也要清掉旧库存，不能因为 map 为空就保留上一份存档。
      state.inventory = map;
      return true;
    } catch (error) {
      return false;
    }
  }

  async function reloadDataPath(path) {
    if (!path) return;
    state.inventoryJsonPath = path;
    await Promise.all([syncPlotsFromSave(), syncInventoryFromSave()]);
    $("home-normal").value = state.normalPlots;
    $("home-fertile").value = state.fertilePlots;
    $("home-active-production").textContent = productionSummary();
    if (currentDish) closeRecipe();
    E.compute();
    renderTab();
  }

  function headerRefresh() {
    if (!E.raw) return;
    E.compute();
    renderTab();
    E.saveSettings();
  }

  function setPlanHours(value) {
    state.planHours = Math.max(1, Math.min(48, Number(value) || 8));
    $("home-plan-hours").value = state.planHours;
    $("home-plan-hours-2").value = state.planHours;
    if (tab === "plan") renderPlan(true);
  }

  // —— 收益 ——
  function filteredFoods() {
    let rows = E.foods.filter((food) => food.coinsPerPlotHour > 0);
    if (state.tierFilter && state.tierFilter !== "all") {
      rows = rows.filter((food) => String(food.tierLevel) === state.tierFilter);
    }
    if (foodFilter === "farm") rows = rows.filter((food) => food.isPureFarm);
    if (foodFilter === "aux") rows = rows.filter((food) => !food.isPureFarm);
    if (foodFilter === "stock") rows = rows.filter((food) => food.inventoryCraftable > 0);
    const query = $("home-search").value.trim().toLowerCase();
    if (query) {
      rows = rows.filter((food) => {
        const hay = [food.name, ...(food.crops || []).map((c) => c.name), ...(food.aux || []).map((a) => a.name), ...(food.marketTags || [])]
          .join(" ")
          .toLowerCase();
        return hay.includes(query);
      });
    }
    const key = sortKey;
    rows.sort((a, b) => (desc ? b[key] - a[key] : a[key] - b[key]));
    return rows;
  }

  function renderIncome() {
    const rows = filteredFoods();
    const body = $("home-food-rows");
    body.replaceChildren();
    $("home-food-empty").hidden = rows.length > 0;

    const frag = document.createDocumentFragment();
    for (const food of rows) {
      const tr = document.createElement("tr");
      tr.tabIndex = 0;
      tr.dataset.id = food.id;
      tr.dataset.active = String(!!currentDish && currentDish.id === food.id);
      const market = food.marketMult > 1
        ? `<span class="pill pill-market">${food.matchedTag ? `${food.matchedTag} ` : ""}行情 ×${food.marketMult}</span>`
        : "";
      tr.innerHTML = `
        <td>
          <div class="dish-cell">
            ${dishIcon(food)}
            <div class="dish-copy">
              <div class="dish-name">${food.name}</div>
              <div class="dish-sub"><span class="pill">${tierLabel(food.tierLevel)}</span>${market}</div>
            </div>
          </div>
        </td>
        <td class="num"><span class="strong">${fmtInt(food.effectivePrice)}</span>${food.marketMult > 1 ? `<div class="sub">原 ${fmtInt(food.basePrice)}</div>` : ""}</td>
        <td class="num">${E.fmtPlotHours(food.totalPlotHours)}</td>
        <td class="num"><span class="strong accent">${fmt1(food.coinsPerPlotHour)}</span></td>
        <td class="num">${E.fmtDuration(food.cookSec)}</td>
        <td class="num">${food.inventoryCraftable > 0 ? `${food.inventoryCraftable} 份<div class="sub">${fmtInt(food.inventoryValue)} 币</div>` : '<span class="sub">—</span>'}</td>
        <td class="num">${food.valueMultiplier > 0 ? `${food.valueMultiplier.toFixed(2)}×` : "—"}</td>`;
      tr.addEventListener("click", () => openRecipe(food));
      tr.addEventListener("keydown", (event) => {
        if (event.key === "Enter" || event.key === " ") {
          event.preventDefault();
          openRecipe(food);
        }
      });
      frag.appendChild(tr);
    }
    body.appendChild(frag);

    const best = rows.slice().sort((a, b) => b.coinsPerPlotHour - a.coinsPerPlotHour)[0];
    $("home-best-rate").textContent = best ? `${fmt1(best.coinsPerPlotHour)} 币/田·时` : "—";
    $("home-best-name").textContent = best ? best.name : "";
    $("home-all-rate").textContent = best ? `${fmtInt(best.totalPlotsCoinsPerHour)} 币/时` : "—";
    const total = state.normalPlots + state.fertilePlots;
    const source = state.plotsFromSave ? " · 读自存档" : "";
    $("home-plot-note").textContent = `按 ${total} 块田（常规 ${state.normalPlots} + 良田 ${state.fertilePlots}）${source}`;
    renderMarketMetric();
  }

  function thumb(path) {
    if (!path) return "";
    // 资料站缺图的料理由 web/data/food 本地补齐，绝对路径直接给浏览器。
    if (path.startsWith("http") || path.startsWith("/data/") || path.startsWith("./")) return path;
    return `https://promilia.wiki${path}`;
  }

  // 资料站有几道菜（蜂蜜松饼、金麦奶早餐各 5 个星级）压根没导出图标，
  // 之前会回落到应用自己的 logo，看着像「图标错了」。缺图就画一个中性占位。
  function dishIcon(food) {
    if (!food.image) {
      return '<span class="dish-thumb dish-thumb-empty" aria-hidden="true" title="资料站暂无图标"></span>';
    }
    return `<img class="dish-thumb" src="${thumb(food.image)}" alt="" loading="lazy" onerror="this.style.visibility='hidden'">`;
  }

  function renderMarketMetric() {
    const boosted = Object.entries(state.marketBoosts || {}).filter(([, value]) => value > 1);
    const mode = state.usingTomorrowMarket ? "明日预估" : "今日实价";
    $("home-market-value").textContent = mode;
    $("home-market-hint").textContent = boosted.length
      ? `${boosted.map(([tag, value]) => `${tag} ×${value}`).join(" · ")}`
      : "没有行情加成";
  }

  // —— 料理详情 ——
  // 版式对齐「我的奇波」的奇波详情：横幅主图 + 关键标签 + 分节信息。
  function renderRecipeHero(food) {
    $("home-recipe-number").textContent = `料理 · ${tierLabel(food.tierLevel)}`;
    $("home-recipe-meta").textContent = food.marketMult > 1
      ? `售价 ${fmtInt(food.effectivePrice)} 币 · 原价 ${fmtInt(food.basePrice)} 币`
      : `售价 ${fmtInt(food.effectivePrice)} 币`;
    const tags = [];
    if (food.marketMult > 1) tags.push(`${food.matchedTag || "行情"} ×${food.marketMult}`);
    tags.push(food.isPureFarm ? "纯种植" : "含辅料");
    $("home-recipe-tags").innerHTML = tags.map((tag) => `<span class="dish-tag">${tag}</span>`).join("");
    $("home-recipe-art").innerHTML = food.image
      ? `<img src="${thumb(food.image)}" alt="" loading="lazy" onerror="this.style.visibility='hidden'">`
      : '<span class="dish-thumb dish-thumb-empty dish-hero-empty" aria-hidden="true" title="资料站暂无图标"></span>';

    const flags = [
      `<span class="dish-flag">每块 <b>${fmt1(food.coinsPerPlotHour)}</b> 币/田·时</span>`,
      food.valueMultiplier > 0 ? `<span class="dish-flag">加工增值 <b>${food.valueMultiplier.toFixed(2)}×</b></span>` : "",
      food.inventoryCraftable > 0
        ? `<span class="dish-flag">库存可做 <b>${food.inventoryCraftable}</b> 份</span>`
        : '<span class="dish-flag">库存不足一份</span>',
    ].filter(Boolean);
    $("home-recipe-flags").innerHTML = flags.join("");

    const recipeRows = E.recipePlan(food.id, 1, false);
    const info = [
      ["售价", `${fmtInt(food.effectivePrice)} 币`],
      ...(food.marketMult > 1 ? [["原价", `${fmtInt(food.basePrice)} 币`]] : []),
      ["单份耗田", E.fmtPlotHours(food.totalPlotHours)],
      ["烹饪耗时", E.fmtDuration(food.cookSec)],
      ["配方材料", recipeRows ? `${recipeRows.rows.length} 种` : "无配方数据"],
      ["主料", (food.crops || []).map((crop) => crop.name).join(" · ") || "—", "is-wide"],
    ];
    $("home-recipe-info").innerHTML = info
      .map(([name, value, cls]) => `<div${cls ? ` class="${cls}"` : ""}><dt>${name}</dt><dd>${value}</dd></div>`)
      .join("");
  }

  function openRecipe(food, crafts = 10, instant = false) {
    currentDish = food;
    const panel = $("home-recipe");
    $("home-recipe-title").textContent = food.name;
    renderRecipeHero(food);
    $("home-recipe-crafts").value = crafts;
    $("home-recipe-deduct").checked = true;
    renderRecipeRows();
    if (panel.querySelector(".dialog-content")) panel.querySelector(".dialog-content").scrollTop = 0;
    if (panel.hidden) {
      // 和「我的奇波」一致：详情是页面里的右侧卡片，不是盖在页面上的弹层。
      panel.hidden = false;
      $("home-split").dataset.detail = "open";
      if (!instant) enterPane(panel, 1);
    }
    markActiveDish();
  }

  function closeRecipe() {
    const panel = $("home-recipe");
    if (panel.hidden) return;
    panel.hidden = true;
    delete $("home-split").dataset.detail;
    currentDish = null;
    markActiveDish();
  }

  function markActiveDish() {
    for (const row of document.querySelectorAll("#home-food-rows tr")) {
      row.dataset.active = String(!!currentDish && row.dataset.id === String(currentDish.id));
    }
  }

  function renderRecipeRows() {
    if (!currentDish) return;
    const crafts = Math.max(1, Number($("home-recipe-crafts").value) || 1);
    const deduct = $("home-recipe-deduct").checked;
    const plan = E.recipePlan(currentDish.id, crafts, deduct);
    const rows = $("home-recipe-rows");
    rows.replaceChildren();
    if (!plan) {
      $("home-recipe-hint").hidden = false;
      $("home-recipe-hint").textContent = "这个料理没有配方数据。";
      $("home-recipe-note").textContent = "";
      return;
    }
    for (const row of plan.rows) {
      const tr = document.createElement("tr");
      tr.innerHTML = `<td>${row.name}</td><td class="num">${fmtQty(row.need)}</td><td class="num">${deduct ? fmtQty(row.stock) : "—"}</td><td class="num ${row.short ? "short" : ""}">${deduct && row.missing > 0 ? fmtQty(row.missing) : "—"}</td>`;
      rows.appendChild(tr);
    }
    const shortage = $("home-recipe-shortage");
    shortage.replaceChildren();
    for (const row of plan.shortage) {
      const tr = document.createElement("tr");
      tr.innerHTML = `<td>${row.name}</td><td>${row.kind === "crop" ? "作物" : row.kind === "semi" ? "半成品" : "材料"}</td><td class="num">${fmtQty(row.qty)}</td>`;
      shortage.appendChild(tr);
    }
    $("home-recipe-hint").hidden = plan.shortage.length > 0;
    if (!plan.shortage.length) $("home-recipe-hint").textContent = "库存够做，没有缺料。";
    $("home-recipe-note").textContent =
      `合计 ${E.fmtPlotHours(currentDish.totalPlotHours * crafts)} · ${fmtInt(currentDish.effectivePrice * crafts)} 币`;
  }

  function fmtQty(n) {
    if (!Number.isFinite(n)) return "—";
    return Number.isInteger(n) ? String(n) : n.toFixed(2);
  }

  // —— 作物 ——
  function renderCrops() {
    const body = $("home-crop-rows");
    body.replaceChildren();
    let rows = E.seeds.slice();
    // 良田能种全部 67 种，旱田（常规田）能种 52 种，差的正好是 15 个果树种子；
    // 所以这个筛选只在「只能种良田」上有意义，别再叫「可种良田」（那样等于全选）。
    if (cropFilter === "fertile") rows = rows.filter((seed) => (seed.fields || []).includes("良田") && !(seed.fields || []).includes("旱田"));
    const query = $("home-crop-search").value.trim().toLowerCase();
    if (query) rows = rows.filter((seed) => `${seed.name} ${seed.cropName}`.toLowerCase().includes(query));
    // 只按种地效率排：田·时/份 越低越省地。
    rows.sort((a, b) => a.plotHoursPerUnit - b.plotHoursPerUnit);
    const frag = document.createDocumentFragment();
    for (const seed of rows) {
      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td><div class="dish-name">${seed.name}</div><div class="sub">${seed.cropName || ""}</div></td>
        <td>${(seed.fields || []).join(" / ")}</td>
        <td class="num">${seed.effGrowMin > 0 ? `${Math.round(seed.effGrowMin)} 分` : "—"}</td>
        <td class="num">${seed.effYield ? fmtQty(Number(seed.effYield.toFixed(2))) : "—"}</td>
        <td class="num">${E.fmtPlotHours(seed.plotHoursPerUnit)}</td>`;
      frag.appendChild(tr);
    }
    body.appendChild(frag);
  }

  // —— 行情：收成推荐页顶上的一行 ——
  function renderMarket() {
    $("home-market-date").textContent = state.marketDate ? `同步 ${state.marketDate}` : "未同步";
    const boosts = Object.entries(state.marketBoosts || {}).filter(([, value]) => value > 1);
    const today = $("home-market-today");
    const tomorrow = $("home-market-tomorrow");
    today.replaceChildren();
    tomorrow.replaceChildren();
    if (boosts.length) {
      for (const [tag, value] of boosts) {
        const span = document.createElement("span");
        span.className = "strip-chip";
        span.textContent = `${tag} ×${value}`;
        today.appendChild(span);
      }
    } else {
      today.textContent = "没有加成";
    }
    const tomorrowTags = state.tomorrowMarketTags || [];
    tomorrow.textContent = tomorrowTags.length ? tomorrowTags.join(" · ") : "—";
  }

  // —— 推荐 ——
  function renderPlan(force = false) {
    if (!E.raw) return;
    state.recUseStock = $("home-plan-stock").checked;
    state.recIncludeDailyShop = $("home-plan-shop-seeds").checked;
    state.recLimitAux = !$("home-plan-aux").checked;
    state.recBoostedOnly = $("home-plan-boosted").checked;
    const plan = E.recommend();
    $("home-plan-coins").textContent = `${fmtInt(plan.totalCoins)} 币`;
    $("home-plan-dishes").textContent = `${plan.totalDishes} 份料理`;
    $("home-plan-hours-used").textContent = `${plan.usedPlotHours.toFixed(1)} / ${plan.budgetPlotHours.toFixed(0)} 田·时`;
    $("home-plan-budget").textContent = `${state.normalPlots + state.fertilePlots} 块 × ${state.planHours} 小时`;
    $("home-plan-summary").textContent = plan.truncated
      ? "排到计划上限后被截断，下面的结果是已排下的部分。"
      : "按当前田地、库存和计划时长排田。";
    $("home-plan-note").textContent = `${plan.dishList.length} 种料理 · ${plan.plantList.length} 种种子`;

    const dishRows = $("home-plan-dish-rows");
    dishRows.replaceChildren();
    for (const item of plan.dishList.slice(0, 12)) {
      const tr = document.createElement("tr");
      // 同时用了库存和新种植时，不能因为 farmCrafts 非零就误判成纯新种植。
      const stockOnly = Number(item.stockOnlyCrafts) || 0;
      const farm = Number(item.farmCrafts) || 0;
      const origin = stockOnly > 0 && farm > 0
        ? "库存+种植"
        : farm > 0 ? "新种植" : "纯库存";
      const food = item.food;
      // 命中行情加成的单子直接标出来，省得再去行情行里对标签。
      const deal = food.matchedTag && food.marketMult > 1
        ? ` <span class="deal-tag" title="${food.matchedTag} ×${food.marketMult}">特价</span>`
        : "";
      tr.innerHTML = `<td>${food.name}${deal}</td><td class="num">≈ ${fmtInt(item.qty)}</td><td class="num">${fmtInt(item.revenue)}</td><td class="num sub">${origin}</td>`;
      dishRows.appendChild(tr);
    }
    const plantRows = $("home-plan-plant-rows");
    plantRows.replaceChildren();
    for (const item of plan.plantList.slice(0, 12)) {
      const tr = document.createElement("tr");
      tr.innerHTML = `<td>${item.seed.name}</td><td class="num">${fmtInt(item.seedsUsed)}</td><td class="num">${fmtInt(item.estHarvest)}</td><td class="num">${item.fromShop ? `${item.shopPacks} 包 / ${fmtInt(item.shopCost)} 币` : "库存"}</td><td class="num">${item.suggestedPlots.toFixed(1)}</td>`;
      plantRows.appendChild(tr);
    }
    if (!plan.dishList.length) {
      const tr = document.createElement("tr");
      const reason = state.recBoostedOnly
        ? "「只看行情加成」开着，但当前没有命中加成标签的料理：同步行情或取消这个勾选。"
        : "当前条件下排不出料理，试试放宽库存或买种限制。";
      tr.innerHTML = `<td colspan="4" class="sub">${reason}</td>`;
      dishRows.appendChild(tr);
    }
    if (!plan.plantList.length) {
      const tr = document.createElement("tr");
      tr.innerHTML = '<td colspan="5" class="sub">这一轮不需要新种植。</td>';
      plantRows.appendChild(tr);
    }
  }

  // 库存只看「仓库」页那一份存档，这里不再单独导入或手改。

  // —— 渲染入口 ——
  function renderTab() {
    if (tab === "income") renderIncome();
    else if (tab === "crops") renderCrops();
    else if (tab === "plan") {
      // 行情已经并进推荐页，同一次切换把三块一起刷新。
      renderMarket();
      renderPlan();
    }
  }

  // —— 事件 ——
  function bind() {
    try {
      bindInner();
    } catch (error) {
      $("home-sub").textContent = `家园页绑定失败：${error.message || error}`;
    }
  }

  function bindInner() {
    $("home-production-open").addEventListener("click", openProduction);
    $("home-production-done").addEventListener("click", applyProduction);

    // 设置里换数据文件后，烹饪/家园页要立刻换库存和田块，而不是等下一次启动。
    window.addEventListener("kogyoku:data-path", (event) => {
      reloadDataPath(event.detail).catch((error) => {
        $("home-sub").textContent = `切换数据文件失败：${error.message || error}`;
      });
    });

    $("home-tabs").addEventListener("click", (event) => {
      const button = event.target.closest("[data-tab]");
      if (button) switchTab(button.dataset.tab);
    });
    $("home-normal").addEventListener("change", () => { applyPlots(); E.saveSettings(); });
    $("home-fertile").addEventListener("change", () => { applyPlots(); E.saveSettings(); });
    $("home-plan-hours").addEventListener("change", (event) => setPlanHours(event.target.value));
    $("home-plan-hours-2").addEventListener("change", (event) => setPlanHours(event.target.value));
    $("home-tier").addEventListener("change", (event) => { state.tierFilter = event.target.value; renderIncome(); });
    $("home-search").addEventListener("input", renderIncome);
    $("home-crop-search").addEventListener("input", renderCrops);

    $("home-food-filter").addEventListener("click", (event) => {
      const chip = event.target.closest("[data-value]");
      if (!chip) return;
      foodFilter = chip.dataset.value;
      for (const item of $("home-food-filter").querySelectorAll("[data-value]")) {
        item.setAttribute("aria-pressed", String(item.dataset.value === foodFilter));
      }
      renderIncome();
    });
    $("home-crop-filter").addEventListener("click", (event) => {
      const chip = event.target.closest("[data-value]");
      if (!chip) return;
      cropFilter = chip.dataset.value;
      for (const item of $("home-crop-filter").querySelectorAll("[data-value]")) {
        item.setAttribute("aria-pressed", String(item.dataset.value === cropFilter));
      }
      renderCrops();
    });
    $("home-food-table").querySelector("thead").addEventListener("click", (event) => {
      const button = event.target.closest("[data-sort]");
      if (!button) return;
      const map = { price: "effectivePrice", plot: "totalPlotHours", rate: "coinsPerPlotHour", cook: "cookSec", stock: "inventoryCraftable", lift: "valueMultiplier" };
      const key = map[button.dataset.sort];
      if (!key) return;
      desc = key === sortKey ? !desc : true;
      sortKey = key;
      renderIncome();
    });

    $("home-market-mode").addEventListener("change", (event) => {
      const mode = event.target.value;
      state.usingTomorrowMarket = mode === "tomorrow";
      $("home-multiplier").hidden = mode !== "manual";
      if (mode === "manual") {
        if (!$("home-multiplier").value) $("home-multiplier").value = "1.35";
        applyManualMultiplier($("home-multiplier").value);
      } else {
        // 切回今日/明日时把加成重建成该模式标签对应的倍率，避免沿用另一天的数据。
        const tags = state.usingTomorrowMarket ? state.tomorrowMarketTags : state.todayMarketTags;
        const mult = state.usingTomorrowMarket ? 1.35 : Number(state.marketMult) || 1.35;
        const boosts = {};
        for (const tag of tags || []) boosts[tag] = Number(mult.toFixed(2));
        // 目标标签为空也要清掉旧倍率，否则会继续沿用手动模式留下的所有标签加成。
        state.marketBoosts = boosts;
        headerRefresh();
      }
    });
    $("home-multiplier").addEventListener("change", (event) => applyManualMultiplier(event.target.value));
    $("home-market-sync").addEventListener("click", syncMarket);
    $("home-market-clear").addEventListener("click", () => {
      state.marketBoosts = {};
      state.onlineMarketPrices = {};
      headerRefresh();
      renderMarket();
      E.saveSettings();
      $("home-market-status").hidden = false;
      $("home-market-status").textContent = "已清空行情加成与精确售价，按基础价计算。";
    });

    $("home-plan-run").addEventListener("click", () => renderPlan(true));
    for (const id of ["home-plan-stock", "home-plan-shop-seeds", "home-plan-aux", "home-plan-boosted"]) {
      $(id).addEventListener("change", () => renderPlan(true));
    }

    $("home-recipe-crafts").addEventListener("input", renderRecipeRows);
    $("home-recipe-deduct").addEventListener("change", renderRecipeRows);
    $("home-recipe").addEventListener("click", (event) => {
      if (event.target.closest("[data-close]")) closeRecipe();
    });
    $("home-production").addEventListener("click", (event) => {
      if (event.target.closest("[data-close]")) $("home-production").close();
    });
    document.addEventListener("keydown", (event) => {
      if (event.key === "Escape" && !$("home-recipe").hidden) closeRecipe();
    });
  }

  async function syncMarket() {
    const status = $("home-market-status");
    status.hidden = false;
    if (!window.mygo || !window.mygo.call) {
      status.textContent = "当前不在桌面宿主里，无法联网同步。";
      return;
    }
    const button = $("home-market-sync");
    button.disabled = true;
    status.textContent = "正在从星原档案室同步今日实时行情…";
    try {
      const result = await window.mygo.call("InventoryService.SyncOnlineMarket");
      // Go 侧返回 OnlineMarketResult：date / defaultMult / todayTags / tomorrowTags / itemPrices
      const today = result.todayTags || [];
      const tomorrow = result.tomorrowTags || [];
      const mult = Number(result.defaultMult) || 1.35;
      state.marketMult = mult;
      state.todayMarketTags = today;
      state.tomorrowMarketTags = tomorrow;
      state.marketDate = result.date || new Date().toISOString().slice(0, 10);
      state.onlineMarketPrices = result.itemPrices || {};
      const tags = state.usingTomorrowMarket ? tomorrow : today;
      const boosts = {};
      for (const tag of tags) boosts[tag] = Number(mult.toFixed(2));
      state.marketBoosts = boosts;
      headerRefresh();
      E.saveSettings();
      const exact = Object.keys(state.onlineMarketPrices).length;
      status.textContent = tags.length
        ? `已同步 ${state.marketDate}：${tags.join("、")}（×${mult}，精确售价 ${exact} 条）`
        : `已同步 ${state.marketDate}，但接口没有返回加成标签`;
    } catch (error) {
      status.textContent = `同步失败：${error && error.message ? error.message : error}（可改用截图导入）`;
    } finally {
      button.disabled = false;
    }
  }

  function openProduction() {
    try {
      $("home-farm-speed").value = state.farmSpeedPct;
      $("home-craft-speed").value = state.craftSpeedPct;
      $("home-plant-pioneer").value = state.plantPioneerPct;
      $("home-water-pioneer").value = state.waterPioneerPct;
      $("home-water-speed").value = state.waterSpeedPct;
      $("home-seed-save").value = state.seedSavePct;
      $("home-soil-level").value = String(state.techSoilLevel || 0);
      $("home-tech-tool1").checked = Boolean(state.techTool1);
      $("home-tech-tool2").checked = Boolean(state.techTool2);
      $("home-tech-cookmaster").checked = Boolean(state.techCookMaster);
      $("home-tech-cook1").checked = Boolean(state.techCookTool1);
      $("home-tech-cook2").checked = Boolean(state.techCookTool2);
      $("home-production-note").textContent = "这些加成同样作用于作物与推荐。";
      $("home-production").showModal();
    } catch (error) {
      $("home-sub").textContent = `打开奇波与科技失败：${error.message || error}`;
    }
  }

  function applyProduction() {
    state.farmSpeedPct = Number($("home-farm-speed").value) || 0;
    state.craftSpeedPct = Number($("home-craft-speed").value) || 0;
    state.plantPioneerPct = Number($("home-plant-pioneer").value) || 0;
    state.waterPioneerPct = Number($("home-water-pioneer").value) || 0;
    state.waterSpeedPct = Number($("home-water-speed").value) || 0;
    state.seedSavePct = Number($("home-seed-save").value) || 0;
    state.techSoilLevel = Number($("home-soil-level").value) || 0;
    state.techTool1 = $("home-tech-tool1").checked;
    state.techTool2 = $("home-tech-tool2").checked;
    state.techCookMaster = $("home-tech-cookmaster").checked;
    state.techCookTool1 = $("home-tech-cook1").checked;
    state.techCookTool2 = $("home-tech-cook2").checked;
    $("home-production").close();
    $("home-active-production").textContent = productionSummary();
    E.compute();
    renderTab();
    E.saveSettings();
  }

  function openDishById(id) {
    if (!E.raw || !Array.isArray(E.foods)) return false;
    // E.raw.foods 是原始数据，没有 effectivePrice / inventoryCraftable 等计算字段；
    // 必须从 compute() 生成的 E.foods 里取，否则详情会全部显示「—」。
    const food = E.foods.find((candidate) => String(candidate.id) === String(id));
    if (!food) return false;
    // 从加工/仓库跳进来时先回到收益页并把筛选放宽，保证目标料理在列表里可见。
    state.tierFilter = "all";
    foodFilter = "all";
    const tier = $("home-tier");
    if (tier) tier.value = "all";
    const search = $("home-search");
    if (search) search.value = "";
    for (const chip of document.querySelectorAll("#home-food-filter [data-value]")) {
      chip.setAttribute("aria-pressed", String(chip.dataset.value === "all"));
    }
    switchTab("income");
    renderIncome();
    openRecipe(food, 10, false);
    setTimeout(() => {
      const row = document.querySelector(`#home-food-rows tr[data-id="${food.id}"]`);
      if (row) row.scrollIntoView({ behavior: "smooth", block: "center" });
    }, 60);
    return true;
  }

  window.HomeCookingPage = { openDishById };

  async function boot() {
    if (booted) return;
    booted = true;
    await E.loadData();
    await E.loadSettings();
    await syncPlotsFromSave();
    await syncInventoryFromSave();
    state.tierFilter = "all";
    syncParams();
    E.compute();
    renderTab();
    const raw = E.raw;
    $("home-sub").textContent = `蓝色星原：旅谣 · ${raw.version} · ${raw.counts.foods} 料理 / ${raw.counts.seeds} 种子`;
    $("home-tier").value = state.tierFilter;
    syncSegIndicator(true);
    window.addEventListener("resize", () => syncSegIndicator(true));
    bind();
    // 详情默认展开：进来就能看到榜首料理的配方，不用先点一行。
    const first = filteredFoods()[0];
    if (first) openRecipe(first, 10, true);
  }

  // 首次进入时启动；失败后清掉 booted 和缓存的 Promise，下次切回来可以重试。
  window.HomePageBoot = function startHomePage() {
    if (window.HomePageReady) return window.HomePageReady;
    window.HomePageReady = boot().catch((error) => {
      const sub = $("home-sub");
      if (sub) sub.textContent = `数据加载失败：${error.message || error}`;
      booted = false;
      window.HomePageReady = null;
      throw error;
    });
    return window.HomePageReady;
  };
})();
