// 加工页与仓库页的数据与渲染。
// 两份数据都只读库存存档，不再单独存一份库存：
//   web/data/crafting.json      加工配方（tools/fetch-crafting.ps1 生成）
//   settings.inventoryJsonPath  home.inventory 导出的 data.json（背包在 inventory 字段里）
(() => {
  "use strict";

  const state = {
    loaded: false,
    loading: null,
    crafting: null,
    cooking: null,
    inventory: null,
    settings: null,
    inventoryError: "",
    inventoryPath: "",
    facility: "all",
    tier: "all",
    query: "",
    viewMode: (() => {
      try { return localStorage.getItem("kogyoku.craft.view") === "list" ? "list" : "cards"; }
      catch { return "cards"; }
    })(),
    selectedId: null,
    craftDetailAnimate: false,
    storageViewMode: (() => {
      try { return localStorage.getItem("kogyoku.storage.view") === "list" ? "list" : "cards"; }
      catch { return "cards"; }
    })(),
    storageGroup: "all",
    storageQuery: "",
    storageSelectedName: null,
    storageDetailAnimate: false,
    storageRows: [],
    craftRendered: false,
    storageRendered: false,
  };

  const $ = (id) => document.getElementById(id);
  const num = new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 1 });
  const surfaceAnimations = new WeakMap();

  function animateSurface(node) {
    if (!node || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    surfaceAnimations.get(node)?.cancel();
    const animation = node.animate([
      { opacity: .35, transform: "translate3d(0, 8px, 0)" },
      { opacity: 1, transform: "translate3d(0, 0, 0)" },
    ], { duration: 220, easing: "cubic-bezier(.22, 1, .36, 1)" });
    surfaceAnimations.set(node, animation);
  }

  // 数据路径里的 UID 目录不对外显示，只替换成“账号目录”。
  function maskDataPath(path) {
    if (!path) return "";
    const text = String(path);
    const marker = "\\state\\home.inventory\\";
    const index = text.toLowerCase().indexOf(marker);
    if (index < 0) return text;
    const tail = text.slice(index + marker.length);
    const parts = tail.split(/[\\/]/);
    if (parts.length > 1 && parts[0].toLowerCase() !== "data.json") {
      parts[0] = "账号目录";
      return text.slice(0, index + marker.length) + parts.join("\\");
    }
    return text;
  }

  // 用途分组：优先用加工数据里的细类，其次退回存档 item_type。
  const TYPE_GROUP = {
    305: "食材", 308: "食材", 314: "食材", 320: "食材", 321: "食材", 322: "食材",
    330: "食材", 355: "食材", 358: "食材", 360: "食材", 402: "食材",
    310: "种子",
    301: "矿产", 303: "矿产",
    300: "半成品", 313: "半成品", 317: "半成品", 350: "半成品", 351: "半成品",
    312: "星结", 410: "星结",
  };
  const CATEGORY_GROUP = {
    料理半成品: "半成品",
    工业半成品: "半成品",
    木材: "半成品",
    皮革和布: "半成品",
    矿石: "矿产",
    料理材料: "食材",
    星结卡材料: "星结",
  };
  const GROUP_ORDER = ["食材", "半成品", "矿产", "星结", "种子", "其他"];

  function fmtDuration(seconds) {
    const s = Math.max(0, Number(seconds) || 0);
    if (s < 60) return `${num.format(Math.round(s * 10) / 10)} 秒`;
    const m = Math.floor(s / 60);
    const rest = Math.round(s - m * 60);
    return rest ? `${m} 分 ${rest} 秒` : `${m} 分`;
  }

  async function call(service, ...args) {
    if (!window.mygo || !window.mygo.call) throw new Error("桌面接口不可用");
    return window.mygo.call(service, ...args);
  }

  async function loadSettings() {
    let loaded = null;
    try {
      loaded = await call("SettingsService.Load");
    } catch {}
    if (!loaded) {
      try {
        loaded = JSON.parse(localStorage.getItem("homestead-calc.settings.v2") || "null");
      } catch {}
    }
    state.settings = loaded || {};
    return state.settings;
  }

  async function loadInventory() {
    const path = state.settings && state.settings.inventoryJsonPath;
    // 物品详情缓存只对应当前 inventory；换文件或重读前必须清掉。
    state.detailNameIndex = null;
    if (!path) {
      state.inventoryError = "未连接游戏数据。可在右上角「设置 → 数据导入」点「重新检测」，或手动选择导出的 data.json。";
      return null;
    }
    try {
      const raw = await call("InventoryService.ReadInventoryJSON", path);
      // 新模组只导出一个 data.json，背包在 inventory 里；旧版 inventory.json 仍是平铺结构。
      state.inventory = unwrapExport(JSON.parse(raw));
      state.inventoryPath = path;
      state.inventoryError = "";
    } catch (error) {
      state.inventoryError = `读数据文件失败：${maskDataPath(String(error && error.message ? error.message : error))}`;
      state.inventory = null;
      state.inventoryPath = path;
    }
    return state.inventory;
  }

  // 统一数据文件把背包放在 inventory 字段里，旧文件没有这层包装。
  function unwrapExport(payload) {
    if (!payload || typeof payload !== "object") return payload;
    const inner = payload.inventory;
    if (inner && typeof inner === "object" && !Array.isArray(inner)) return inner;
    return payload;
  }

  function inventoryRows() {
    const bag = state.inventory && Array.isArray(state.inventory.items) ? state.inventory.items : [];
    const seeds = state.inventory && Array.isArray(state.inventory.seed_warehouse) ? state.inventory.seed_warehouse : [];
    const rows = [];
    for (const row of bag) {
      const count = Number(row.count) || 0;
      if (count > 0) rows.push({ ...row, count, fromSeed: false });
    }
    for (const row of seeds) {
      const count = Number(row.count) || 0;
      if (count > 0) rows.push({ ...row, count, fromSeed: true });
    }
    return rows;
  }

  function inventoryByName() {
    const map = new Map();
    for (const row of inventoryRows()) {
      map.set(row.name, (map.get(row.name) || 0) + row.count);
    }
    return map;
  }

  function craftableRounds(item, stock) {
    if (!item.materials || !item.materials.length) return { rounds: null, missing: [] };
    let rounds = Infinity;
    const missing = [];
    for (const material of item.materials) {
      const need = Number(material.quantity) || 0;
      const have = stock.get(material.name) || 0;
      if (need <= 0) continue;
      rounds = Math.min(rounds, Math.floor(have / need));
      if (have < need) missing.push({ name: material.name, need, have });
    }
    if (!Number.isFinite(rounds)) rounds = null;
    return { rounds, missing };
  }

  function speedFactor() {
    const pct = Number(state.settings && state.settings.craftSpeedPct) || 0;
    return 1 + pct / 100;
  }

  // ---------- 加工页 ----------

  function facilityCounts() {
    const counts = new Map();
    for (const item of state.crafting.items) {
      for (const facility of item.facilities || []) {
        counts.set(facility, (counts.get(facility) || 0) + 1);
      }
    }
    return [...counts.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0], "zh"));
  }

  function renderCraftChips() {
    const box = $("craft-facilities");
    if (!box) return;
    const counts = facilityCounts();
    const chips = [["all", "全部设施", state.crafting.count]];
    for (const [name, count] of counts) chips.push([name, name, count]);
    box.replaceChildren(...chips.map(([value, label, count]) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "chip";
      button.dataset.value = value;
      button.setAttribute("aria-pressed", String(state.facility === value));
      button.textContent = `${label} ${count}`;
      return button;
    }));
  }

  function filteredCraftItems() {
    const query = state.query.trim();
    return state.crafting.items.filter((item) => {
      if (state.facility !== "all" && !(item.facilities || []).includes(state.facility)) return false;
      if (state.tier !== "all" && String(item.tier || "").indexOf(state.tier) !== 0) return false;
      if (!query) return true;
      if ((item.name || "").includes(query)) return true;
      return (item.materials || []).some((material) => (material.name || "").includes(query));
    });
  }

  function node(tag, className, text) {
    const element = document.createElement(tag);
    if (className) element.className = className;
    if (text != null) element.textContent = text;
    return element;
  }

  function craftFallback(name, className) {
    const fallback = node("span", `${className || "craft-icon"} craft-icon-fallback`);
    fallback.textContent = (name || "?").slice(0, 1);
    return fallback;
  }

  function localIcon(stem) {
    return stem ? `/data/icons/${stem}.webp` : null;
  }

  function iconFromDetail(detail) {
    if (!detail || !detail.icon) return null;
    const path = String(detail.icon).replace(/\\/g, "/");
    const file = path.slice(path.lastIndexOf("/") + 1);
    const stem = file.replace(/\.[^.]+$/, "");
    return localIcon(stem);
  }

  function detailById(id) {
    const details = state.inventory && state.inventory.item_details;
    return details && details[String(id)] ? details[String(id)] : null;
  }

  function detailByName(name) {
    const details = state.inventory && state.inventory.item_details;
    if (!details || !name) return null;
    if (!state.detailNameIndex) {
      const index = new Map();
      for (const detail of Object.values(details)) {
        if (detail && detail.name && !index.has(detail.name)) index.set(detail.name, detail);
      }
      state.detailNameIndex = index;
    }
    return state.detailNameIndex.get(name) || null;
  }

  function craftIcon(image, name, className) {
    if (image) {
      const img = document.createElement("img");
      img.className = className || "craft-icon";
      img.src = image;
      img.alt = "";
      img.loading = "lazy";
      img.addEventListener("error", () => {
        if (img.isConnected) img.replaceWith(craftFallback(name, className));
      }, { once: true });
      return img;
    }
    return craftFallback(name, className);
  }

  function cookImage(food) {
    if (!food || !food.image) return null;
    const image = String(food.image);
    if (image.startsWith("http") || image.startsWith("/data/") || image.startsWith("./")) return image;
    return `https://promilia.wiki${image}`;
  }

  function storageImage(row, crafted = craftingByName(), foods = foodsByName()) {
    const detail = row && row.id ? detailById(row.id) : detailByName(row && row.name);
    const detailImage = iconFromDetail(detail);
    if (detailImage) return detailImage;
    const recipe = crafted.get(row.name);
    if (recipe && recipe.image) return recipe.image;
    const food = foods.get(row.name);
    return food ? cookImage(food) : null;
  }

  function reducedMotion() {
    try { return window.matchMedia("(prefers-reduced-motion: reduce)").matches; }
    catch { return false; }
  }

  function playDetailSwap(box) {
    if (!box || reducedMotion()) return;
    box.classList.remove("is-swapping");
    void box.offsetWidth;
    box.classList.add("is-swapping");
  }

  function scrollIntoViewSoft(element) {
    if (!element) return;
    element.scrollIntoView({ behavior: reducedMotion() ? "auto" : "smooth", block: "center" });
  }

  function fmtCraftDuration(seconds) {
    const value = Math.max(0, Number(seconds) || 0);
    if (!value) return "—";
    if (value < 1) return "<1 秒";
    const whole = Math.floor(value + 1e-6);
    if (whole < 60) return `${num.format(whole)} 秒`;
    const minutes = Math.floor(whole / 60);
    const rest = whole % 60;
    return rest ? `${minutes} 分 ${rest} 秒` : `${minutes} 分`;
  }

  function craftTimeInfo(item) {
    const base = Math.max(0, Number(item.duration) || 0);
    const explicit = Number(item.currentDuration ?? item.current_duration);
    const reductionPct = Math.max(0, Number(state.settings && state.settings.craftTimeReductPct) || 0);
    const speedPct = Math.max(0, Number(state.settings && state.settings.craftSpeedPct) || 0);
    let current = base;
    if (Number.isFinite(explicit) && explicit > 0) current = explicit;
    else if (reductionPct > 0) current = base * (1 - reductionPct / 100);
    else if (speedPct > 0) current = base / (1 + speedPct / 100);
    return { base, current, reductionPct, speedPct };
  }

  function craftRoundsText(info) {
    if (info.rounds == null) return "—";
    return num.format(info.rounds);
  }

  function craftStateText(info) {
    if (info.rounds == null) return "无配方";
    return info.rounds > 0 ? "可做" : "缺料";
  }

  function craftNameCell(item) {
    const cell = document.createElement("td");
    const wrap = node("div", "craft-name");
    wrap.appendChild(craftIcon(item.image, item.name, "craft-icon"));
    const copy = node("div", "craft-row-copy");
    copy.appendChild(node("span", "craft-row-title", item.name));
    const sub = node("span", "craft-row-sub");
    sub.textContent = [item.tier, item.category].filter(Boolean).join(" · ") || "—";
    copy.appendChild(sub);
    wrap.appendChild(copy);
    cell.appendChild(wrap);
    return cell;
  }

  function renderCraftCards(items, stock) {
    const grid = $("craft-card-grid");
    if (!grid) return;
    grid.hidden = state.viewMode !== "cards";
    grid.replaceChildren(...items.map((item) => {
      const info = craftableRounds(item, stock);
      const time = craftTimeInfo(item);
      const card = document.createElement("button");
      card.type = "button";
      card.className = "craft-card";
      card.dataset.id = item.id;
      card.dataset.active = String(state.selectedId === item.id);
      card.setAttribute("aria-pressed", String(state.selectedId === item.id));

      const top = node("div", "craft-card-top");
      top.appendChild(craftIcon(item.image, item.name, "craft-card-icon"));
      const heading = node("div", "craft-card-heading");
      heading.appendChild(node("strong", "craft-card-title", item.name));
      heading.appendChild(node("span", "craft-card-facility", (item.facilities || []).join(" · ") || "—"));
      top.appendChild(heading);
      card.appendChild(top);

      const foot = node("div", "craft-card-foot");
      const status = node("span", `craft-state ${info.rounds != null && info.rounds === 0 ? "is-short" : ""}`, craftStateText(info));
      foot.appendChild(status);
      const stats = node("span", "craft-card-stats");
      stats.textContent = info.rounds != null && info.rounds > 0
        ? `${craftRoundsText(info)} 轮 · ${fmtCraftDuration(time.current)}`
        : `单轮 ${fmtCraftDuration(time.current)}`;
      foot.appendChild(stats);
      card.appendChild(foot);
      return card;
    }));
  }

  function renderCraftList(items, stock) {
    const wrap = $("craft-table-wrap");
    if (wrap) wrap.hidden = state.viewMode !== "list";
    const tbody = $("craft-rows");
    if (!tbody) return;
    tbody.replaceChildren(...items.map((item) => {
      const info = craftableRounds(item, stock);
      const time = craftTimeInfo(item);
      const tr = document.createElement("tr");
      tr.dataset.id = item.id;
      tr.dataset.active = String(state.selectedId === item.id);
      tr.tabIndex = 0;
      tr.setAttribute("aria-selected", String(state.selectedId === item.id));

      tr.appendChild(craftNameCell(item));

      const facility = node("td", "craft-row-facility", (item.facilities || []).join(" / ") || "—");
      tr.appendChild(facility);

      const rounds = node("td", "num");
      rounds.textContent = craftRoundsText(info);
      if (info.rounds === 0) rounds.classList.add("is-short");
      tr.appendChild(rounds);

      const duration = node("td", "num");
      duration.textContent = fmtCraftDuration(time.current);
      if (time.base > 0) duration.title = `初始 ${fmtCraftDuration(time.base)}`;
      tr.appendChild(duration);

      const price = node("td", "num");
      price.textContent = item.sellPrice ? `${num.format(item.sellPrice)} 币` : "—";
      if (item.sellPrice) price.title = "交易站挂牌卖价";
      tr.appendChild(price);
      return tr;
    }));
  }

  function itemDetailFor(item) {
    const details = state.inventory && state.inventory.item_details;
    return details && details[String(item.outputId)] ? details[String(item.outputId)] : null;
  }

  function downstreamRecipes(item) {
    if (!state.crafting) return [];
    return state.crafting.items.filter((recipe) => (recipe.materials || []).some((material) => material.name === item.name));
  }

  function cookingUses(item) {
    if (!state.cooking || !Array.isArray(state.cooking.foods)) return [];
    const uses = [];
    const seen = new Set();
    for (const food of state.cooking.foods) {
      if (!food || seen.has(food.id)) continue;
      for (const recipe of food.recipes || []) {
        const required = (recipe.required || []).find((entry) => entry.name === item.name);
        if (!required) continue;
        seen.add(food.id);
        uses.push({ food, quantity: Number(required.quantity) || 0 });
        break;
      }
    }
    return uses;
  }

  function detailStat(label, value, title) {
    const box = node("div", "craft-detail-stat");
    box.appendChild(node("span", "craft-detail-stat-label", label));
    const strong = node("b", "craft-detail-stat-value", value);
    if (title) strong.title = title;
    box.appendChild(strong);
    return box;
  }

  function detailSection(title, count) {
    const section = node("section", "craft-detail-section");
    const head = node("div", "craft-detail-section-head");
    head.appendChild(node("h3", "", title));
    if (count != null) head.appendChild(node("span", "craft-detail-count", String(count)));
    section.appendChild(head);
    return section;
  }

  function makeLink(row, handler, title) {
    row.classList.add("is-link");
    row.tabIndex = 0;
    row.setAttribute("role", "button");
    if (title) row.title = title;
    row.addEventListener("click", handler);
    row.addEventListener("keydown", (event) => {
      if (event.key !== "Enter" && event.key !== " ") return;
      event.preventDefault();
      handler();
    });
  }

  function goToCraftItem(id) {
    const item = state.crafting && state.crafting.items.find((candidate) => candidate.id === id);
    if (!item) return;
    const visible = filteredCraftItems();
    if (!visible.some((candidate) => candidate.id === id)) {
      state.facility = "all";
      state.tier = "all";
      state.query = "";
      const search = $("craft-search");
      if (search) search.value = "";
      const tier = $("craft-tier");
      if (tier) tier.value = "all";
      const chips = $("craft-facilities");
      if (chips) {
        for (const chip of chips.querySelectorAll("button[data-value]")) {
          chip.setAttribute("aria-pressed", String(chip.dataset.value === "all"));
        }
      }
    }
    if (state.selectedId === id) {
      const current = document.querySelector(state.viewMode === "list"
        ? `#craft-rows tr[data-id="${id}"]`
        : `#craft-card-grid [data-id="${id}"]`);
      scrollIntoViewSoft(current);
      return;
    }
    state.selectedId = id;
    state.craftDetailAnimate = true;
    renderCraft(true);
    requestAnimationFrame(() => {
      const target = document.querySelector(state.viewMode === "list"
        ? `#craft-rows tr[data-id="${id}"]`
        : `#craft-card-grid [data-id="${id}"]`);
      if (!target) return;
      target.classList.add("is-jump");
      setTimeout(() => target.classList.remove("is-jump"), 600);
      scrollIntoViewSoft(target);
    });
  }

  async function goToDish(foodId) {
    const tab = document.querySelector('#view-tabs [data-view="home"]');
    if (tab) tab.click();
    for (let attempt = 0; attempt < 30; attempt += 1) {
      if (window.HomeCookingPage && typeof window.HomeCookingPage.openDishById === "function") {
        if (window.HomeCookingPage.openDishById(foodId)) return;
      }
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
  }

  function renderCraftDetail() {
    const box = $("craft-detail");
    if (!box) return;
    box.classList.remove("is-swapping");
    const item = state.crafting && state.crafting.items.find((candidate) => candidate.id === state.selectedId);
    if (!item) {
      const empty = node("div", "craft-detail-empty");
      empty.appendChild(node("span", "craft-detail-kicker", "产物详情"));
      empty.appendChild(node("h2", "", "选择一个产物"));
      empty.appendChild(node("p", "muted", "点左侧卡片或列表行，查看配方、说明和直接上下游。"));
      box.replaceChildren(empty);
      return;
    }

    const stock = inventoryByName();
    const info = craftableRounds(item, stock);
    const time = craftTimeInfo(item);
    const detail = itemDetailFor(item);
    const materials = item.materials || [];
    const uses = downstreamRecipes(item);
    const cookUses = cookingUses(item);
    const useCount = uses.length + cookUses.length;
    const own = stock.get(item.name) || 0;
    const recipes = craftingByName();

    box.replaceChildren();

    const head = node("div", "craft-detail-head");
    head.appendChild(craftIcon(item.image, item.name, "craft-detail-icon"));
    const copy = node("div", "craft-detail-head-copy");
    copy.appendChild(node("div", "craft-detail-kicker", "产物详情"));
    copy.appendChild(node("h2", "craft-detail-title", item.name));
    const tags = node("div", "craft-detail-tags");
    if (item.tier) tags.appendChild(node("span", "craft-detail-tag", item.tier));
    if (item.category) tags.appendChild(node("span", "craft-detail-tag", item.category));
    for (const facility of item.facilities || []) tags.appendChild(node("span", "craft-detail-tag is-quiet", facility));
    copy.appendChild(tags);
    head.appendChild(copy);
    box.appendChild(head);

    const stats = node("div", "craft-detail-stats");
    stats.appendChild(detailStat("拥有", num.format(own)));
    stats.appendChild(detailStat("售价", item.sellPrice ? `${num.format(item.sellPrice)} 币` : "—", "交易站挂牌卖价"));
    stats.appendChild(detailStat("单轮产出", `×${num.format(item.outputQty || 1)}`));
    stats.appendChild(detailStat("当前耗时", fmtCraftDuration(time.current), time.reductionPct ? `初始 ${fmtCraftDuration(time.base)}，耗时减少 ${num.format(time.reductionPct)}%` : "按当前加工提速折算"));
    stats.appendChild(detailStat("初始耗时", fmtCraftDuration(time.base)));
    stats.appendChild(detailStat("最多可做", info.rounds == null ? "—" : `${craftRoundsText(info)} 轮`));
    box.appendChild(stats);

    const recipeSection = detailSection("配方 · 上游", materials.length ? `${materials.length} 种材料` : "");
    if (!materials.length) {
      recipeSection.appendChild(node("p", "craft-detail-empty-line", "无加工配方，直接获取。"));
    } else {
      const list = node("div", "craft-mat-list");
      for (const material of materials) {
        const have = stock.get(material.name) || 0;
        const need = Number(material.quantity) || 0;
        const short = have < need;
        const row = node("div", `craft-mat-row${short ? " is-short" : ""}`);
        const materialRecipe = recipes.get(material.name);
        row.appendChild(craftIcon(storageImage({ name: material.name }, recipes), material.name, "craft-mat-icon"));
        const rowCopy = node("div", "craft-mat-copy");
        rowCopy.appendChild(node("span", "craft-mat-name", material.name));
        rowCopy.appendChild(node("span", "craft-mat-sub", short ? `缺 ${num.format(need - have)}` : "库存足够"));
        row.appendChild(rowCopy);
        const count = node("span", "craft-mat-count");
        const haveText = node("b", "", num.format(have));
        count.appendChild(haveText);
        count.appendChild(document.createTextNode(` / ${num.format(need)}`));
        row.appendChild(count);
        if (materialRecipe) {
          makeLink(row, () => goToCraftItem(materialRecipe.id), `查看 ${materialRecipe.name}`);
        }
        list.appendChild(row);
      }
      recipeSection.appendChild(list);
    }
    box.appendChild(recipeSection);

    const descSection = detailSection("说明");
    const desc = detail && detail.desc ? detail.desc : "";
    const special = detail && detail.special_desc ? detail.special_desc : "";
    if (desc) descSection.appendChild(node("p", "craft-detail-desc", desc));
    if (special) descSection.appendChild(node("p", "craft-detail-desc is-special", special));
    if (!desc && !special) descSection.appendChild(node("p", "craft-detail-empty-line", "暂无说明。"));
    box.appendChild(descSection);

    const useSection = detailSection("用于 · 下游", useCount ? `${useCount} 条配方` : "");
    if (!useCount) {
      useSection.appendChild(node("p", "craft-detail-empty-line", "暂未被加工或烹饪配方使用。"));
    } else {
      const list = node("div", "craft-use-list");
      for (const recipe of uses) {
        const need = (recipe.materials || []).find((material) => material.name === item.name);
        const recipeInfo = craftableRounds(recipe, stock);
        const row = node("div", "craft-use-row");
        row.appendChild(craftIcon(recipe.image, recipe.name, "craft-use-icon"));
        const rowCopy = node("div", "craft-use-copy");
        rowCopy.appendChild(node("span", "craft-use-name", recipe.name));
        rowCopy.appendChild(node("span", "craft-use-sub", (recipe.facilities || []).join(" · ") || "加工"));
        row.appendChild(rowCopy);
        const qty = node("span", "craft-use-qty", need ? `×${num.format(need.quantity)}` : "—");
        row.appendChild(qty);
        const stateText = node("span", `craft-use-state${recipeInfo.rounds === 0 ? " is-short" : ""}`, craftStateText(recipeInfo));
        row.appendChild(stateText);
        makeLink(row, () => goToCraftItem(recipe.id), `查看 ${recipe.name}`);
        list.appendChild(row);
      }
      for (const use of cookUses) {
        const row = node("div", "craft-use-row is-cook");
        row.appendChild(craftIcon(cookImage(use.food), use.food.name, "craft-use-icon"));
        const rowCopy = node("div", "craft-use-copy");
        rowCopy.appendChild(node("span", "craft-use-name", use.food.name));
        rowCopy.appendChild(node("span", "craft-use-sub", ["烹饪", use.food.category].filter(Boolean).join(" · ")));
        row.appendChild(rowCopy);
        row.appendChild(node("span", "craft-use-qty", `×${num.format(use.quantity)}`));
        row.appendChild(node("span", "craft-use-state is-cook", "料理"));
        makeLink(row, () => goToDish(use.food.id), `在烹饪页查看 ${use.food.name}`);
        list.appendChild(row);
      }
      useSection.appendChild(list);
    }
    box.appendChild(useSection);
    if (state.craftDetailAnimate) {
      state.craftDetailAnimate = false;
      playDetailSwap(box);
    }
  }

  function selectCraftItem(id) {
    if (state.selectedId === id) return;
    state.selectedId = id;
    state.craftDetailAnimate = true;
    renderCraft(true);
  }

  function renderCraft(force = false) {
    if (!state.crafting) return;
    if (state.craftRendered && !force) return;
    state.craftRendered = true;

    const stock = inventoryByName();
    const facilityRank = new Map(facilityCounts().map(([name], index) => [name, index]));
    const items = filteredCraftItems().slice().sort((a, b) => {
      const rankA = facilityRank.get((a.facilities || [])[0]) ?? 999;
      const rankB = facilityRank.get((b.facilities || [])[0]) ?? 999;
      if (rankA !== rankB) return rankA - rankB;
      const tierA = parseInt(a.tier, 10) || 0;
      const tierB = parseInt(b.tier, 10) || 0;
      if (tierB !== tierA) return tierB - tierA;
      return (a.name || "").localeCompare(b.name || "", "zh");
    });

    if (!state.selectedId || !items.some((item) => item.id === state.selectedId)) {
      state.selectedId = items[0] ? items[0].id : null;
    }

    renderCraftCards(items, stock);
    renderCraftList(items, stock);
    renderCraftDetail();

    const empty = $("craft-empty");
    if (empty) empty.hidden = items.length > 0;

    const all = state.crafting.items;
    let ready = 0;
    let blocked = 0;
    for (const item of all) {
      const info = craftableRounds(item, stock);
      if (info.rounds == null) continue;
      if (info.rounds > 0) ready += 1;
      else blocked += 1;
    }
    $("craft-count").textContent = num.format(all.length);
    $("craft-ready").textContent = num.format(ready);
    $("craft-blocked").textContent = num.format(blocked);
    const note = $("craft-count-note");
    if (note) note.textContent = `${facilityCounts().length} 个设施 · 按设施分组`;

    const speedValue = $("craft-speed-value");
    if (speedValue) {
      const reduction = Number(state.settings && state.settings.craftTimeReductPct) || 0;
      const pct = Number(state.settings && state.settings.craftSpeedPct) || 0;
      speedValue.textContent = reduction > 0 ? `-${num.format(reduction)}%` : `${num.format(pct)}%`;
      speedValue.title = reduction > 0 ? "按加工耗时减少比例显示" : "按加工提速比例显示";
    }

    const sub = $("craft-sub");
    if (sub) {
      const who = state.inventory && state.inventory.player_name ? state.inventory.player_name : "未读到存档";
      sub.textContent = `家园加工设施 · 配方 ${all.length} 条 · 库存 ${who}`;
    }
    const source = $("craft-source");
    if (source) {
      const missing = state.crafting.missingMaterials && state.crafting.missingMaterials.length
        ? `缺配方的产物：${state.crafting.missingMaterials.join("、")}（游戏里靠采集或木炭窑，不在加工台）。`
        : "";
      source.textContent = `${state.inventoryError || ""} 数据：promilia.wiki ${state.crafting.dataVersion || ""}（${state.crafting.fetchedAt || ""}）。${missing}`;
    }
  }

  function bindCraft() {
    const chips = $("craft-facilities");
    if (chips && !chips.dataset.bound) {
      chips.dataset.bound = "1";
      chips.addEventListener("click", (event) => {
        const button = event.target.closest("button[data-value]");
        if (!button) return;
        state.facility = button.dataset.value;
        for (const chip of chips.querySelectorAll("button")) {
          chip.setAttribute("aria-pressed", String(chip === button));
        }
        renderCraft(true);
      });
    }
    const tier = $("craft-tier");
    if (tier && !tier.dataset.bound) {
      tier.dataset.bound = "1";
      tier.addEventListener("change", () => {
        state.tier = tier.value;
        renderCraft(true);
      });
    }
    const search = $("craft-search");
    if (search && !search.dataset.bound) {
      search.dataset.bound = "1";
      let timer = 0;
      search.addEventListener("input", () => {
        clearTimeout(timer);
        timer = setTimeout(() => {
          state.query = search.value;
          renderCraft(true);
        }, 120);
      });
    }
    const viewToggle = $("craft-view-toggle");
    if (viewToggle && !viewToggle.dataset.bound) {
      viewToggle.dataset.bound = "1";
      viewToggle.addEventListener("click", (event) => {
        const button = event.target.closest("button[data-view]");
        if (!button) return;
        state.viewMode = button.dataset.view === "list" ? "list" : "cards";
        try { localStorage.setItem("kogyoku.craft.view", state.viewMode); } catch {}
        for (const tab of viewToggle.querySelectorAll("button")) {
          tab.setAttribute("aria-selected", String(tab === button));
        }
        renderCraft(true);
        animateSurface(state.viewMode === "cards" ? $("craft-card-grid") : $("craft-table-wrap"));
      });
    }
    const grid = $("craft-card-grid");
    if (grid && !grid.dataset.bound) {
      grid.dataset.bound = "1";
      grid.addEventListener("click", (event) => {
        const card = event.target.closest("[data-id]");
        if (card) selectCraftItem(card.dataset.id);
      });
    }
    const rows = $("craft-rows");
    if (rows && !rows.dataset.bound) {
      rows.dataset.bound = "1";
      rows.addEventListener("click", (event) => {
        const row = event.target.closest("tr[data-id]");
        if (row) selectCraftItem(row.dataset.id);
      });
      rows.addEventListener("keydown", (event) => {
        if (event.key !== "Enter" && event.key !== " ") return;
        const row = event.target.closest("tr[data-id]");
        if (!row) return;
        event.preventDefault();
        selectCraftItem(row.dataset.id);
      });
    }
    if (viewToggle) {
      for (const tab of viewToggle.querySelectorAll("button")) {
        tab.setAttribute("aria-selected", String(tab.dataset.view === state.viewMode));
      }
    }
  }
  // ---------- 仓库页 ----------

  function craftingByName() {
    const map = new Map();
    if (!state.crafting) return map;
    for (const item of state.crafting.items) map.set(item.name, item);
    return map;
  }

  function foodsByName() {
    const map = new Map();
    if (!state.cooking || !Array.isArray(state.cooking.foods)) return map;
    for (const food of state.cooking.foods) {
      if (food && food.name) map.set(food.name, food);
    }
    return map;
  }

  function materialUseCounts() {
    const counts = new Map();
    if (!state.crafting) return counts;
    for (const item of state.crafting.items) {
      for (const material of item.materials || []) {
        counts.set(material.name, (counts.get(material.name) || 0) + 1);
      }
    }
    return counts;
  }

  function groupOf(row, crafted, usedBy) {
    const recipe = crafted.get(row.name);
    if (recipe) {
      const mapped = CATEGORY_GROUP[recipe.category || ""];
      if (mapped) return mapped;
      if ((row.name || "").includes("星结卡")) return "星结";
      if (recipe.category) return "其他";
    }
    const byType = TYPE_GROUP[Number(row.item_type)];
    if (byType) return byType;
    if (usedBy.has(row.name)) return "半成品";
    if (row.fromSeed || Number(row.item_type) === 310) return "种子";
    return "其他";
  }

  function usageText(row, crafted, usedBy) {
    const recipe = crafted.get(row.name);
    const asMaterial = usedBy.get(row.name);
    if (recipe) {
      const facility = (recipe.facilities || [])[0];
      const where = facility ? `在${facility}` : "在家园设施";
      const hasMaterials = recipe.materials && recipe.materials.length > 0;
      const head = hasMaterials ? `${where}加工产出` : `${where}产出（无配方）`;
      return asMaterial ? `${head}，也是 ${asMaterial} 条配方的材料` : head;
    }
    if (asMaterial) return `加工原料 · 用于 ${asMaterial} 条配方`;
    if (row.fromSeed) return "种子 · 拿去家园田里播种";
    const group = groupOf(row, crafted, usedBy);
    if (group === "食材") return "烹饪食材";
    if (group === "矿产") return "矿产原料";
    if (group === "星结") return "星结相关";
    return "—";
  }

  function storageNameCell(row, crafted, foods) {
    const cell = node("td");
    const wrap = node("div", "craft-name");
    wrap.appendChild(craftIcon(storageImage(row, crafted, foods), row.name, "craft-icon"));
    const copy = node("div", "craft-row-copy");
    copy.appendChild(node("span", "craft-row-title", row.name || "—"));
    copy.appendChild(node("span", "craft-row-sub", row.fromSeed ? "种子仓" : "背包"));
    wrap.appendChild(copy);
    cell.appendChild(wrap);
    return cell;
  }

  function renderStorageCards(rows, crafted, foods) {
    const grid = $("storage-card-grid");
    if (!grid) return;
    grid.replaceChildren(...rows.map((row) => {
      const card = document.createElement("button");
      card.type = "button";
      card.className = "craft-card";
      card.dataset.name = row.name;
      card.dataset.active = String(state.storageSelectedName === row.name);
      card.setAttribute("aria-pressed", String(state.storageSelectedName === row.name));

      const top = node("div", "craft-card-top");
      top.appendChild(craftIcon(storageImage(row, crafted, foods), row.name, "craft-card-icon"));
      const heading = node("div", "craft-card-heading");
      heading.appendChild(node("strong", "craft-card-title", row.name || "—"));
      heading.appendChild(node("span", "craft-card-facility", [row.group, row.fromSeed ? "种子仓" : ""].filter(Boolean).join(" · ")));
      top.appendChild(heading);
      card.appendChild(top);

      const foot = node("div", "craft-card-foot");
      foot.appendChild(node("span", "storage-card-count", `${num.format(row.count)} 件`));
      foot.appendChild(node("span", "storage-card-usage", row.usage || "—"));
      card.appendChild(foot);
      return card;
    }));
  }

  function renderStorageList(rows, crafted, foods) {
    const tbody = $("storage-rows");
    if (!tbody) return;
    tbody.replaceChildren(...rows.map((row) => {
      const tr = document.createElement("tr");
      tr.dataset.name = row.name;
      tr.dataset.active = String(state.storageSelectedName === row.name);
      tr.tabIndex = 0;
      tr.setAttribute("aria-selected", String(state.storageSelectedName === row.name));
      tr.appendChild(storageNameCell(row, crafted, foods));

      tr.appendChild(node("td", "muted", row.fromSeed ? `${row.group} · 种子仓` : row.group));
      const count = node("td", "num");
      count.textContent = num.format(row.count);
      tr.appendChild(count);
      tr.appendChild(node("td", "craft-row-sub", row.usage || "—"));
      return tr;
    }));
  }

  function filteredStorageRows(rows = state.storageRows) {
    const query = state.storageQuery.trim();
    return rows
      .filter((row) => state.storageGroup === "all" || row.group === state.storageGroup)
      .filter((row) => !query || (row.name || "").includes(query))
      .sort((a, b) => b.count - a.count || (a.name || "").localeCompare(b.name || "", "zh"));
  }

  async function goToCraftPageItem(id) {
    const tab = document.querySelector('#view-tabs [data-view="craft"]');
    if (tab) tab.click();
    for (let attempt = 0; attempt < 30; attempt += 1) {
      if (state.crafting) {
        goToCraftItem(id);
        return;
      }
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
  }

  function goToStorageItem(name) {
    const row = state.storageRows.find((candidate) => candidate.name === name);
    if (!row) {
      const craft = craftingByName().get(name);
      if (craft) goToCraftPageItem(craft.id);
      else if (foodsByName().has(name)) goToDish(foodsByName().get(name).id);
      return;
    }
    const visible = filteredStorageRows();
    if (!visible.some((candidate) => candidate.name === name)) {
      state.storageGroup = "all";
      state.storageQuery = "";
      const search = $("storage-search");
      if (search) search.value = "";
      const chips = $("storage-groups");
      if (chips) {
        for (const chip of chips.querySelectorAll("button[data-value]")) {
          chip.setAttribute("aria-pressed", String(chip.dataset.value === "all"));
        }
      }
    }
    if (state.storageSelectedName === name) {
      scrollIntoViewSoft(document.querySelector(state.storageViewMode === "list"
        ? `#storage-rows tr[data-name="${CSS.escape(String(name))}"]`
        : `#storage-card-grid [data-name="${CSS.escape(String(name))}"]`));
      return;
    }
    state.storageSelectedName = name;
    state.storageDetailAnimate = true;
    renderStorage(true);
    requestAnimationFrame(() => {
      const target = document.querySelector(state.storageViewMode === "list"
        ? `#storage-rows tr[data-name="${CSS.escape(String(name))}"]`
        : `#storage-card-grid [data-name="${CSS.escape(String(name))}"]`);
      if (!target) return;
      target.classList.add("is-jump");
      setTimeout(() => target.classList.remove("is-jump"), 600);
      scrollIntoViewSoft(target);
    });
  }

  function selectStorageItem(name) {
    if (state.storageSelectedName === name) return;
    state.storageSelectedName = name;
    state.storageDetailAnimate = true;
    renderStorage(true);
  }

  function renderStorageDetail(crafted, foods) {
    const box = $("storage-detail");
    if (!box) return;
    box.classList.remove("is-swapping");
    const row = state.storageRows.find((candidate) => candidate.name === state.storageSelectedName);
    if (!row) {
      const empty = node("div", "craft-detail-empty");
      empty.appendChild(node("span", "craft-detail-kicker", "物品详情"));
      empty.appendChild(node("h2", "", "选择一个物品"));
      empty.appendChild(node("p", "muted", "点左侧卡片或列表行，查看库存、说明和直接上下游。"));
      box.replaceChildren(empty);
      return;
    }

    const craft = crafted.get(row.name);
    const food = foods.get(row.name);
    const stock = inventoryByName();
    const details = state.inventory && state.inventory.item_details;
    const detail = details && details[String(row.id)] ? details[String(row.id)] : (craft ? itemDetailFor(craft) : null);
    const uses = downstreamRecipes({ name: row.name });
    const cookUses = cookingUses({ name: row.name });
    const upstream = craft
      ? (craft.materials || [])
      : ((food && food.recipes && food.recipes[0] && food.recipes[0].required) || []);
    const have = stock.get(row.name) || row.count;

    box.replaceChildren();
    const head = node("div", "craft-detail-head");
    head.appendChild(craftIcon(storageImage(row, crafted, foods), row.name, "craft-detail-icon"));
    const copy = node("div", "craft-detail-head-copy");
    copy.appendChild(node("div", "craft-detail-kicker", "物品详情"));
    copy.appendChild(node("h2", "craft-detail-title", row.name || "—"));
    const tags = node("div", "craft-detail-tags");
    tags.appendChild(node("span", "craft-detail-tag", row.group || "其他"));
    if (row.rarity) tags.appendChild(node("span", "craft-detail-tag", `${row.rarity} 星`));
    if (row.fromSeed) tags.appendChild(node("span", "craft-detail-tag is-quiet", "种子仓"));
    copy.appendChild(tags);
    head.appendChild(copy);
    box.appendChild(head);

    const stats = node("div", "craft-detail-stats");
    stats.appendChild(detailStat("拥有", num.format(have)));
    stats.appendChild(detailStat("用途分组", row.group || "—"));
    stats.appendChild(detailStat("稀有度", row.rarity ? `${row.rarity} 星` : "—"));
    box.appendChild(stats);

    const descSection = detailSection("说明");
    const desc = detail && detail.desc ? detail.desc : (food && food.effect ? food.effect : "");
    const special = detail && detail.special_desc ? detail.special_desc : "";
    if (desc) descSection.appendChild(node("p", "craft-detail-desc storage-detail-desc", desc));
    if (special) descSection.appendChild(node("p", "craft-detail-desc is-special storage-detail-desc", special));
    if (food && Array.isArray(food.sources) && food.sources.length) {
      descSection.appendChild(node("p", "craft-detail-desc is-special", `来源：${food.sources.join(" · ")}`));
    }
    if (!desc && !special) descSection.appendChild(node("p", "craft-detail-empty-line", "暂无说明。"));
    box.appendChild(descSection);

    const usageSection = detailSection("用途");
    usageSection.appendChild(node("p", "storage-detail-usage", row.usage || "—"));
    if (row.fromSeed) usageSection.appendChild(node("p", "craft-detail-empty-line", "这是种子仓里的种子，可在家园田里播种。"));
    box.appendChild(usageSection);

    const recipeSection = detailSection("配方 · 上游", upstream.length ? `${upstream.length} 种材料` : "");
    if (!upstream.length) {
      recipeSection.appendChild(node("p", "craft-detail-empty-line", row.fromSeed
        ? "种子 · 播种获取。"
        : (cookUses.length ? "基础食材，没有加工配方，可直接用于烹饪。" : "基础材料，没有可追溯的加工配方。")));
    } else {
      const list = node("div", "craft-mat-list");
      for (const material of upstream) {
        const need = Number(material.quantity) || 0;
        const haveMaterial = stock.get(material.name) || 0;
        const short = haveMaterial < need;
        const rowNode = node("div", `craft-mat-row${short ? " is-short" : ""}`);
        const materialCraft = crafted.get(material.name);
        rowNode.appendChild(craftIcon(storageImage({ name: material.name }, crafted, foods), material.name, "craft-mat-icon"));
        const rowCopy = node("div", "craft-mat-copy");
        rowCopy.appendChild(node("span", "craft-mat-name", material.name));
        rowCopy.appendChild(node("span", "craft-mat-sub", short ? `缺 ${num.format(need - haveMaterial)}` : "库存足够"));
        rowNode.appendChild(rowCopy);
        const count = node("span", "craft-mat-count");
        const haveText = node("b", "", num.format(haveMaterial));
        count.appendChild(haveText);
        count.appendChild(document.createTextNode(` / ${num.format(need)}`));
        rowNode.appendChild(count);
        if (materialCraft || state.storageRows.some((candidate) => candidate.name === material.name)) {
          makeLink(rowNode, () => goToStorageItem(material.name), `查看 ${material.name}`);
        }
        list.appendChild(rowNode);
      }
      recipeSection.appendChild(list);
    }
    box.appendChild(recipeSection);

    const useSection = detailSection("用于 · 下游", (uses.length + cookUses.length) ? `${uses.length + cookUses.length} 条配方` : "");
    if (!uses.length && !cookUses.length) {
      useSection.appendChild(node("p", "craft-detail-empty-line", "没有直接下游，可能是成品或收藏品。"));
    } else {
      const list = node("div", "craft-use-list");
      for (const recipe of uses) {
        const need = (recipe.materials || []).find((material) => material.name === row.name);
        const rowNode = node("div", "craft-use-row");
        rowNode.appendChild(craftIcon(recipe.image, recipe.name, "craft-use-icon"));
        const rowCopy = node("div", "craft-use-copy");
        rowCopy.appendChild(node("span", "craft-use-name", recipe.name));
        rowCopy.appendChild(node("span", "craft-use-sub", (recipe.facilities || []).join(" · ") || "加工"));
        rowNode.appendChild(rowCopy);
        rowNode.appendChild(node("span", "craft-use-qty", need ? `×${num.format(need.quantity)}` : "—"));
        rowNode.appendChild(node("span", "craft-use-state", "加工"));
        makeLink(rowNode, () => goToStorageItem(recipe.name), `查看 ${recipe.name}`);
        list.appendChild(rowNode);
      }
      for (const use of cookUses) {
        const rowNode = node("div", "craft-use-row is-cook");
        rowNode.appendChild(craftIcon(cookImage(use.food), use.food.name, "craft-use-icon"));
        const rowCopy = node("div", "craft-use-copy");
        rowCopy.appendChild(node("span", "craft-use-name", use.food.name));
        rowCopy.appendChild(node("span", "craft-use-sub", ["烹饪", use.food.category].filter(Boolean).join(" · ")));
        rowNode.appendChild(rowCopy);
        rowNode.appendChild(node("span", "craft-use-qty", `×${num.format(use.quantity)}`));
        rowNode.appendChild(node("span", "craft-use-state is-cook", "料理"));
        makeLink(rowNode, () => goToDish(use.food.id), `在烹饪页查看 ${use.food.name}`);
        list.appendChild(rowNode);
      }
      useSection.appendChild(list);
    }
    box.appendChild(useSection);

    if (state.storageDetailAnimate) {
      state.storageDetailAnimate = false;
      playDetailSwap(box);
    }
  }

  function renderStorage(force = false) {
    if (state.storageRendered && !force) return;
    if (!state.inventory) {
      const empty = $("storage-empty");
      if (empty) {
        empty.hidden = false;
        empty.textContent = state.inventoryError || "还没有读到库存存档。";
      }
      return;
    }
    state.storageRendered = true;

    const crafted = craftingByName();
    const foods = foodsByName();
    const usedBy = materialUseCounts();
    const rows = inventoryRows().map((row) => {
      const group = groupOf(row, crafted, usedBy);
      return { ...row, group, usage: usageText(row, crafted, usedBy) };
    });
    state.storageRows = rows;

    const counts = new Map();
    let total = 0;
    let star = 0;
    for (const row of rows) {
      counts.set(row.group, (counts.get(row.group) || 0) + row.count);
      total += row.count;
      if (row.group === "星结" && (row.name || "").includes("星结卡")) star += row.count;
    }

    const groups = GROUP_ORDER.filter((group) => counts.has(group));
    const chipBox = $("storage-groups");
    if (chipBox) {
      const definitions = [["all", "全部", total]];
      for (const group of groups) definitions.push([group, group, counts.get(group)]);
      chipBox.replaceChildren(...definitions.map(([value, label, count]) => {
        const button = document.createElement("button");
        button.type = "button";
        button.className = "chip";
        button.dataset.value = value;
        button.setAttribute("aria-pressed", String(state.storageGroup === value));
        button.textContent = `${label} ${num.format(count)}`;
        return button;
      }));
    }

    const visible = filteredStorageRows(rows);
    if (!visible.some((row) => row.name === state.storageSelectedName)) {
      state.storageSelectedName = visible[0] ? visible[0].name : null;
    }

    const grid = $("storage-card-grid");
    const tableWrap = $("storage-table-wrap");
    if (grid) grid.hidden = state.storageViewMode !== "cards";
    if (tableWrap) tableWrap.hidden = state.storageViewMode !== "list";
    if (state.storageViewMode === "list") renderStorageList(visible, crafted, foods);
    else renderStorageCards(visible, crafted, foods);

    const empty = $("storage-empty");
    if (empty) {
      empty.hidden = visible.length > 0;
      empty.textContent = "没有匹配的物品。";
    }

    const top = groups.slice().sort((a, b) => counts.get(b) - counts.get(a))[0];
    $("storage-kinds").textContent = num.format(rows.length);
    $("storage-total").textContent = num.format(total);
    $("storage-top-group").textContent = top || "—";
    $("storage-star").textContent = num.format(star);
    const countNote = $("storage-count-note");
    if (countNote) countNote.textContent = "按件数 · 含种子仓";

    const toggle = $("storage-view-toggle");
    if (toggle) {
      for (const tab of toggle.querySelectorAll("button[data-view]")) {
        tab.setAttribute("aria-selected", String(tab.dataset.view === state.storageViewMode));
      }
    }

    renderStorageDetail(crafted, foods);

    const inv = state.inventory;
    const sub = $("storage-sub");
    if (sub) {
      sub.textContent = `读自 ${inv.player_name || "存档"} · 家园 Lv.${inv.home_lv || "?"} · 道具 ${inv.item_count || 0} 条 + 种子仓 ${inv.seed_warehouse_count || 0} 条`;
    }
    const source = $("storage-source");
    if (source) source.textContent = `数据文件：${maskDataPath(state.settings.inventoryJsonPath) || ""}（右上角「设置 → 数据导入」可更换）`;
  }

  function bindStorage() {
    const chips = $("storage-groups");
    if (chips && !chips.dataset.bound) {
      chips.dataset.bound = "1";
      chips.addEventListener("click", (event) => {
        const button = event.target.closest("button[data-value]");
        if (!button) return;
        state.storageGroup = button.dataset.value;
        for (const chip of chips.querySelectorAll("button")) {
          chip.setAttribute("aria-pressed", String(chip === button));
        }
        renderStorage(true);
      });
    }
    const search = $("storage-search");
    if (search && !search.dataset.bound) {
      search.dataset.bound = "1";
      let timer = 0;
      search.addEventListener("input", () => {
        clearTimeout(timer);
        timer = setTimeout(() => {
          state.storageQuery = search.value;
          renderStorage(true);
        }, 120);
      });
    }
    const grid = $("storage-card-grid");
    if (grid && !grid.dataset.bound) {
      grid.dataset.bound = "1";
      grid.addEventListener("click", (event) => {
        const card = event.target.closest("[data-name]");
        if (card) selectStorageItem(card.dataset.name);
      });
    }
    const rows = $("storage-rows");
    if (rows && !rows.dataset.bound) {
      rows.dataset.bound = "1";
      rows.addEventListener("click", (event) => {
        const row = event.target.closest("tr[data-name]");
        if (row) selectStorageItem(row.dataset.name);
      });
      rows.addEventListener("keydown", (event) => {
        if (event.key !== "Enter" && event.key !== " ") return;
        const row = event.target.closest("tr[data-name]");
        if (!row) return;
        event.preventDefault();
        selectStorageItem(row.dataset.name);
      });
    }
    const viewToggle = $("storage-view-toggle");
    if (viewToggle && !viewToggle.dataset.bound) {
      viewToggle.dataset.bound = "1";
      viewToggle.addEventListener("click", (event) => {
        const button = event.target.closest("button[data-view]");
        if (!button) return;
        state.storageViewMode = button.dataset.view === "list" ? "list" : "cards";
        try { localStorage.setItem("kogyoku.storage.view", state.storageViewMode); } catch {}
        for (const tab of viewToggle.querySelectorAll("button")) {
          tab.setAttribute("aria-selected", String(tab === button));
        }
        renderStorage(true);
        animateSurface(state.storageViewMode === "cards" ? $("storage-card-grid") : $("storage-table-wrap"));
      });
    }
    if (viewToggle) {
      for (const tab of viewToggle.querySelectorAll("button")) {
        tab.setAttribute("aria-selected", String(tab.dataset.view === state.storageViewMode));
      }
    }
  }

  // ---------- 入口 ----------

  async function load() {
    if (state.loaded) return;
    if (state.loading) return state.loading;
    state.loading = (async () => {
      const [crafting, cooking] = await Promise.all([
        fetch("./data/crafting.json").then((response) => {
          if (!response.ok) throw new Error(`加工数据加载失败：${response.status}`);
          return response.json();
        }),
        fetch("./data/homestead_data.json")
          .then((response) => (response.ok ? response.json() : null))
          .catch(() => null),
        loadSettings(),
      ]);
      state.crafting = crafting;
      state.cooking = cooking;
      await loadInventory();
      state.loaded = true;
      bindCraft();
      bindStorage();
      renderCraftChips();
      if (!$("view-craft").hidden) renderCraft(true);
      if (!$("view-storage").hidden) renderStorage(true);
    })().finally(() => {
      // 失败时也要释放，否则后续 ensure() 会一直复用这个 rejected promise，无法重试。
      state.loading = null;
    });
    return state.loading;
  }

  function settingsFingerprint() {
    try {
      return JSON.stringify(state.settings || {});
    } catch {
      return "";
    }
  }

  function ensure() {
    return load().then(async () => {
      // 每次进来都重读一次设置，避免烹饪页改了加工提速这里还拿旧值。
      const beforeSettings = settingsFingerprint();
      try {
        await loadSettings();
      } catch {}
      const settingsChanged = beforeSettings !== settingsFingerprint();
      // 在「我的奇波」换了数据文件后，这里同步换成新文件。
      if (state.inventoryPath !== state.settings.inventoryJsonPath) {
        await loadInventory();
        state.craftRendered = false;
        state.storageRendered = false;
        renderCraftChips();
      }
      // 首次进入时页面还没解除 hidden，不能只渲染当前可见页；
      // 两份都先画好，切页转场才能拿到完整快照。
      // 已画过且设置没变的页面不再强制重画，避免每次切页都重排两张长列表。
      if (!state.craftRendered || settingsChanged) renderCraft(true);
      if (!state.storageRendered || settingsChanged) renderStorage(true);
    }).catch((error) => {
      const sub = $("craft-sub");
      if (sub) sub.textContent = `数据加载失败：${error.message || error}`;
      const empty = $("craft-empty");
      if (empty) {
        empty.hidden = false;
        empty.textContent = `数据加载失败：${error.message || error}`;
      }
      // 让调用方知道失败，下一次切页才能重新加载。
      throw error;
    });
  }

  // 设置里换了数据文件后，加工与仓库立即按新文件重算，不用等切页。
  window.addEventListener("kogyoku:data-path", async () => {
    try {
      await load();
      await loadSettings();
      await loadInventory();
      state.craftRendered = false;
      state.storageRendered = false;
      renderCraftChips();
      if (!$("view-craft").hidden) renderCraft(true);
      if (!$("view-storage").hidden) renderStorage(true);
    } catch {}
  });

  window.ProductionPage = { ensure, renderCraft: () => renderCraft(true), renderStorage: () => renderStorage(true), state };
})();
