const facets = [
  "元素", "对决标签", "阶段", "奇波类型", "家园工种", "战斗定位", "获得印记", "消耗印记",
  "捕捉地图", "骑乘类型", "种族", "体型", "异色", "特殊", "牧场产物", "击杀掉落",
];
const sorts = new Map([
  ["图鉴编号", null],
  ["工种评分下限", { kind: "labor", key: "min", facet: "家园工种" }],
  ["工种评分上限", { kind: "labor", key: "max", facet: "家园工种" }],
  ["牧场每日期望", { kind: "ranch", key: "expectedPerDay", facet: "牧场产物" }],
  ["骑乘速度下限", { kind: "mount", key: "min", facet: "骑乘类型" }],
  ["骑乘速度上限", { kind: "mount", key: "max", facet: "骑乘类型" }],
]);
const strengthModes = { duel: "奇波对决", coop: "协战" };
const tierOrder = { T0: 0, T1: 1 };
const defaultLayout = () => facets.map(name => ({ name, visible: true }));
const layoutKey = "kibobox.filter-layout";

// 焦点框只在键盘导航时出现：鼠标按下立刻切到 pointer，按 Tab 再切回 keyboard。
(() => {
  const root = document.documentElement;
  document.addEventListener("pointerdown", () => { root.dataset.input = "pointer"; }, true);
  document.addEventListener("keydown", event => {
    if (event.key === "Tab") root.dataset.input = "keyboard";
  }, true);
})();
const iconKey = "kibobox.icon";
const themeKey = "kibobox.theme";
const iconVariants = new Set(["brand", "500609", "500610", "500611"]);
const compareNumber = new Intl.Collator("zh-CN", { numeric: true });
const compareText = new Intl.Collator("zh-CN");
const byId = id => document.getElementById(id);
const motionEase = "cubic-bezier(.22, 1, .36, 1)";
const innerEase = "cubic-bezier(.22, .61, .36, 1)";
const motionPage = 230;
const motionSwap = 190;
const entrances = new WeakMap();

function innerTravel() {
  return Math.max(72, Math.round(window.innerWidth * 0.1));
}

// 目标按钮在旧按钮右边时返回 -1：新画面从左侧滑入，整体向右平移；
// 目标在左边则返回 1，新画面从右侧滑入。和一级导航保持同一套方向语义。
function tabMotionDirection(fromButton, toButton, fallback = 1) {
  if (!fromButton || !toButton) return fallback;
  const fromLeft = fromButton.getBoundingClientRect().left;
  const toLeft = toButton.getBoundingClientRect().left;
  if (!Number.isFinite(fromLeft) || !Number.isFinite(toLeft) || fromLeft === toLeft) return fallback;
  return toLeft > fromLeft ? -1 : 1;
}

function enterView(node, { x = 0, y = 0, opacity = .25, duration = motionPage, easing = motionEase, shadow = "" } = {}) {
  entrances.get(node)?.cancel();
  if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  const frames = [
    { opacity, transform: `translate3d(${x}px, ${y}px, 0)` },
    { opacity: 1, transform: "translate3d(0, 0, 0)" },
  ];
  if (shadow) {
    frames[0].boxShadow = shadow;
    frames[1].boxShadow = "0 0 0 #00000000";
  }
  entrances.set(node, node.animate(frames, { duration, easing }));
}

let activeSurfaceTransition = null;
let surfaceTransitionCleanup = null;
let surfaceTransitionSerial = 0;
const surfaceTransitionOwners = new WeakMap();

// 页面和二级面板共用同一套转场：旧画面留在原处滑出并淡掉，新画面从
// 按钮方向滑入。这里用 WAAPI 直接动真实节点，不再让 View Transition
// 截整页快照：图鉴/仓库这种几千个节点的页面，截图和重建样式会卡 70~100ms。
function animateSurfaceSwap(oldNode, nextNode, update, direction, enter, { crossfade = true, cover = false } = {}) {
  const reduced = matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (!oldNode || !nextNode || oldNode === nextNode || reduced) {
    update();
    if (oldNode !== nextNode && nextNode) enterView(nextNode, enter);
    return;
  }
  if (!crossfade) {
    // 一级页是整页切换，旧页再淡出会变成两层内容叠在一起的重影；
    // 直接让旧页退出，新页从点击方向整幅盖入。
    surfaceTransitionCleanup?.();
    surfaceTransitionCleanup = null;
    update();
    enterView(nextNode, { ...enter, opacity: 1 });
    return;
  }

  // 先把上一次还没收尾的转场清掉，再量节点位置和样式；否则会把
  // 上一次留下的 inline position/overflow 当成这次要恢复的基准。
  surfaceTransitionCleanup?.();
  surfaceTransitionCleanup = null;
  const parent = oldNode.parentElement;
  const oldRect = oldNode.getBoundingClientRect();
  const parentRect = parent?.getBoundingClientRect();
  if (!parent || !parentRect) {
    update();
    enterView(nextNode, enter);
    return;
  }

  // 把旧画面脱离文档流盖在原位置，避免和新画面同时占布局高度。
  const oldStyle = {
    position: oldNode.style.position, left: oldNode.style.left, top: oldNode.style.top,
    width: oldNode.style.width, height: oldNode.style.height, margin: oldNode.style.margin,
    zIndex: oldNode.style.zIndex, pointerEvents: oldNode.style.pointerEvents,
    overflow: oldNode.style.overflow, boxSizing: oldNode.style.boxSizing,
    visibility: oldNode.style.visibility,
  };
  const parentStyle = { position: parent.style.position, overflowX: parent.style.overflowX };
  const nextStyle = {
    position: nextNode.style.position, zIndex: nextNode.style.zIndex,
    minHeight: nextNode.style.minHeight,
  };
  const parentWasStatic = getComputedStyle(parent).position === "static";
  const travel = Math.abs(Number(enter.x) || innerTravel());
  // 一级页有整页画布底色，旧页只要快速退场，不要和新页长时间叠在一起；
  // 二级面板保持原来的 240ms，避免把子页切换改得太突然。
  const exitDuration = cover
    ? Math.min(90, Number(enter.duration) || 420)
    : Math.min(240, Number(enter.duration) || 420);
  const shadow = direction < 0 ? "-18px 0 32px #0000001f" : "18px 0 32px #0000001f";

  let oldAnimation;
  let nextAnimation;
  let oldHiddenAfterUpdate = oldNode.hidden;
  let cleaned = false;
  let cleanupTimer = 0;
  let oldHideTimer = 0;
  const cleanup = () => {
    if (cleaned) return;
    cleaned = true;
    clearTimeout(cleanupTimer);
    clearTimeout(oldHideTimer);
    oldAnimation?.cancel();
    nextAnimation?.cancel();
    // 各页面自己的 update() 决定旧节点最终是否 hidden：一级页和
    // 图鉴面板会 hide，奇波仓库则靠 data-pets-tab 的 CSS 隐藏。
    oldNode.hidden = oldHiddenAfterUpdate;
    Object.assign(oldNode.style, oldStyle);
    Object.assign(nextNode.style, nextStyle);
    if (parentWasStatic) parent.style.position = parentStyle.position;
    parent.style.overflowX = parentStyle.overflowX;
    if (surfaceTransitionCleanup === cleanup) surfaceTransitionCleanup = null;
  };

  surfaceTransitionCleanup = cleanup;
  entrances.get(oldNode)?.cancel();
  entrances.get(nextNode)?.cancel();

  try {
    if (parentWasStatic) parent.style.position = "relative";
    parent.style.overflowX = "clip";
    Object.assign(oldNode.style, {
      position: "absolute",
      left: `${oldRect.left - parentRect.left}px`,
      top: `${oldRect.top - parentRect.top}px`,
      width: `${oldRect.width}px`,
      height: `${Math.min(oldRect.height, window.innerHeight)}px`,
      margin: "0",
      zIndex: "3",
      pointerEvents: "none",
      overflow: "clip",
      boxSizing: "border-box",
    });
    update();
    oldHiddenAfterUpdate = oldNode.hidden;
    oldNode.hidden = false;
    nextNode.hidden = false;
    if (cover) {
      // 新页盖在旧页上面，并撑满可视高度；配 `.app-view` 的画布底色，
      // 旧页只会在新页还没盖到的边缘短暂露出，不会透成整页重影。
      Object.assign(nextNode.style, { position: "relative", zIndex: "4", minHeight: "100%" });
    }
  } catch (error) {
    cleanup();
    throw error;
  }

  oldAnimation = oldNode.animate([
    { opacity: 1, transform: "translate3d(0, 0, 0)" },
    { opacity: 0, transform: `translate3d(${-direction * travel}px, 0, 0)` },
  ], { duration: exitDuration, easing: innerEase, fill: "both" });
  nextAnimation = nextNode.animate([
    {
      opacity: enter.opacity ?? .25,
      transform: `translate3d(${direction * travel}px, 0, 0)`,
      boxShadow: shadow,
    },
    { opacity: 1, transform: "translate3d(0, 0, 0)", boxShadow: "0 0 0 #00000000" },
  ], { duration: enter.duration ?? 420, easing: enter.easing ?? innerEase, fill: "both" });

  // 一级页的旧页到 90ms 必须彻底不可见：透明动画可能被合成层留一帧，
  // 这里再兜一层 visibility，避免旧页文字残留到新页上面。
  if (cover) {
    oldHideTimer = setTimeout(() => {
      oldNode.style.visibility = "hidden";
    }, exitDuration + 10);
  }

  cleanupTimer = setTimeout(cleanup, (enter.duration ?? 420) + 250);
  Promise.allSettled([oldAnimation.finished, nextAnimation.finished]).then(cleanup);
}

// 页面和二级面板共用同一套转场。默认走轻量的 WAAPI 平移；需要截图式
// 转场时才显式打开 View Transition。
function swapSurfaces(oldNode, nextNode, update, {
  name = "inner-page", direction = 1, viewTransition = false, crossfade = true, cover = false,
  enter = { x: 28 * Math.sign(direction || 1), opacity: .3, duration: motionSwap },
} = {}) {
  const reduced = matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (!viewTransition || !document.startViewTransition) {
    animateSurfaceSwap(oldNode, nextNode, update, direction, enter, { crossfade, cover });
    return;
  }
  if (!oldNode || !nextNode || oldNode === nextNode || reduced) {
    update();
    if (oldNode !== nextNode && nextNode) enterView(nextNode, enter);
    return;
  }
  activeSurfaceTransition?.skipTransition?.();
  surfaceTransitionCleanup?.();
  const root = document.documentElement;
  const token = ++surfaceTransitionSerial;
  let transition;
  const cleanup = () => {
    // 快速连点时会叠加多个转场；只清理仍归本次转场所有的节点，避免后一次转场被前一次误清。
    if (surfaceTransitionOwners.get(oldNode) === token) {
      oldNode.style.removeProperty("view-transition-name");
      surfaceTransitionOwners.delete(oldNode);
    }
    if (surfaceTransitionOwners.get(nextNode) === token) {
      nextNode.style.removeProperty("view-transition-name");
      surfaceTransitionOwners.delete(nextNode);
    }
    if (token === surfaceTransitionSerial) {
      if (root.dataset.swapDirection) delete root.dataset.swapDirection;
      if (activeSurfaceTransition === transition) activeSurfaceTransition = null;
      if (surfaceTransitionCleanup === cleanup) surfaceTransitionCleanup = null;
    }
  };
  entrances.get(oldNode)?.cancel();
  entrances.get(nextNode)?.cancel();
  oldNode.style.viewTransitionName = name;
  nextNode.style.viewTransitionName = name;
  surfaceTransitionOwners.set(oldNode, token);
  surfaceTransitionOwners.set(nextNode, token);
  root.dataset.swapDirection = direction >= 0 ? "forward" : "back";
  try {
    transition = document.startViewTransition(() => update());
  } catch {
    cleanup();
    update();
    enterView(nextNode, enter);
    return;
  }
  activeSurfaceTransition = transition;
  surfaceTransitionCleanup = cleanup;
  Promise.resolve(transition.finished).catch(() => {}).finally(cleanup);
}

function openDialog(dialog) {
  if (dialog.open) return;
  dialog.scrollTop = 0;
  dialog.scrollLeft = 0;
  const source = document.activeElement?.getBoundingClientRect();
  const grows = dialog.classList.contains("settings-dialog");
  if (grows) delete dialog.dataset.grow;
  dialog.showModal();
  if (!source?.width || !source.height) return;
  if (grows) {
    const width = dialog.offsetWidth;
    const height = dialog.offsetHeight;
    const scale = Math.min(Math.max(source.width / width, source.height / height, 0.06), 1);
    dialog.style.transformOrigin = "center";
    dialog.style.setProperty("--settings-source-x", `${source.left + (source.width - width) / 2 - dialog.offsetLeft}px`);
    dialog.style.setProperty("--settings-source-y", `${source.top + (source.height - height) / 2 - dialog.offsetTop}px`);
    dialog.style.setProperty("--settings-source-scale", scale);
    dialog.dataset.grow = "";
    if (!matchMedia("(prefers-reduced-motion: reduce)").matches) {
      const motion = window.kiboSettingsMotion;
      entrances.get(dialog)?.cancel();
      entrances.set(dialog, dialog.animate([
        { opacity: .35, transform: "var(--settings-source-pose)" },
        { opacity: 1, offset: .2 },
        { opacity: 1, transform: "none" },
      ], { duration: motion?.openDuration ?? 360, easing: motion?.open ?? motionEase }));
    }
    return;
  }
  const bounds = dialog.getBoundingClientRect();
  const x = Math.max(0, Math.min(bounds.width, source.left + source.width / 2 - bounds.left));
  const y = Math.max(0, Math.min(bounds.height, source.top + source.height / 2 - bounds.top));
  dialog.style.transformOrigin = `${x}px ${y}px`;
}

function bindSettingsNavigation(dialog) {
  const search = dialog.querySelector(".settings-search input");
  const content = dialog.querySelector(".settings-content");
  const buttons = [...dialog.querySelectorAll("[data-settings-target]")];
  const pages = [...content.querySelectorAll("[data-settings-page]")];
  const empty = content.querySelector(".settings-empty[role='status']");
  let selected = buttons[0].dataset.settingsTarget;
  let showing = selected;
  let outgoing;
  const scroll = new Map();

  function render(animate = dialog.open) {
    const query = search.value.trim().toLocaleLowerCase();
    const next = query ? "search" : selected;
    const switching = animate && next !== showing;
    const moving = switching && !matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (next !== showing) scroll.set(showing, content.scrollTop);
    if (moving) {
      outgoing?.remove();
      outgoing = content.cloneNode(true);
      outgoing.classList.add("settings-outgoing");
      outgoing.inert = true;
      outgoing.setAttribute("aria-hidden", "true");
      outgoing.querySelectorAll("[id]").forEach(node => node.removeAttribute("id"));
      outgoing.querySelectorAll("input, button").forEach(node => {
        node.removeAttribute("name");
        node.setAttribute("form", "");
      });
      content.after(outgoing);
      outgoing.scrollTop = content.scrollTop;
      const previous = outgoing;
      previous.animate([{ opacity: getComputedStyle(content).opacity }, { opacity: 0 }], {
        duration: 60, easing: "ease-in",
      }).finished.then(() => previous.remove());
      // finished 在某些情况下（动画被跳过或元素不在渲染树里）不会兑现，兜一手定时清理。
      setTimeout(() => previous.remove(), 200);
    }
    buttons.forEach(button => {
      button.setAttribute("aria-pressed", String(!query && button.dataset.settingsTarget === selected));
    });
    for (const page of pages) {
      const categoryMatch = page.querySelector("h3").textContent.toLocaleLowerCase().includes(query);
      const cards = [...page.querySelectorAll(".settings-card")];
      for (const card of cards) {
        const rows = [...card.querySelectorAll(".settings-row")];
        const heading = card.previousElementSibling;
        const headingMatch = heading?.matches("h4") && heading.textContent.toLocaleLowerCase().includes(query);
        const cardMatch = categoryMatch || headingMatch || card.title.toLocaleLowerCase().includes(query) ||
          (card.classList.contains("settings-search-item") && card.textContent.toLocaleLowerCase().includes(query));
        for (const row of rows) {
          const terms = [row.textContent, ...Array.from(row.querySelectorAll("[title]"), node => node.title)];
          row.hidden = !cardMatch && !terms.some(text => text.toLocaleLowerCase().includes(query));
        }
        card.hidden = rows.length ? rows.every(row => row.hidden) : !cardMatch;
      }
      page.hidden = query ? !categoryMatch && cards.every(card => card.hidden) : page.dataset.settingsPage !== selected;
      for (const heading of page.querySelectorAll("h4")) heading.hidden = heading.nextElementSibling.hidden;
    }
    empty.hidden = pages.some(page => !page.hidden);
    if (next === "search") content.scrollTop = 0;
    else if (next !== showing) content.scrollTop = scroll.get(next) ?? 0;
    if (next !== showing) {
      entrances.get(content)?.cancel();
      for (const page of pages) entrances.get(page)?.cancel();
    }
    if (moving) {
      const motion = window.kiboSettingsMotion;
      const timing = { duration: motion?.swapDuration ?? 260, easing: motion?.swap ?? motionEase };
      entrances.set(content, content.animate([{ opacity: 0 }, { opacity: 1 }], timing));
      if (next !== "search") {
        const page = pages.find(page => page.dataset.settingsPage === selected);
        entrances.set(page, page.animate([{ transform: "translateY(8px)" }, { transform: "none" }], timing));
      }
    }
    showing = next;
  }

  function showPage(key, animate) {
    selected = key;
    search.value = "";
    render(animate);
  }

  // 重新打开时停在上次看的分类，不每次都跳回第一个。
  dialog.addEventListener("settings-open", () => showPage(selected, false));
  buttons.forEach(button => button.addEventListener("click", () => showPage(button.dataset.settingsTarget)));
  search.addEventListener("input", () => render());
  search.addEventListener("keydown", event => {
    if (event.key === "Enter" && !event.isComposing) event.preventDefault();
    if (event.key !== "Escape" || !search.value || event.isComposing) return;
    event.preventDefault();
    showPage(selected);
  });
  dialog.addEventListener("invalid", event => {
    const field = event.target;
    if (field !== field.form.querySelector("input:invalid") || !field.closest("[hidden]")) return;
    showPage(field.closest("[data-settings-page]").dataset.settingsPage, false);
  }, true);
}
const selected = new Map();
let rows = [];
let starCounts = new Map();
let petsTab = "warehouse";
let catalogStatus = new Map();
let catalogScope = "all";
let catalogScopeAvailable = false;
let catalogStatusReady = false;
let catalogDirty = false;
let guidesDirty = false;
let capturePoints = {};
let mapLandmarks = {};
const flisMapId = "tc-101000";
let kiboById = new Map();
let evolutionById = new Map();
let homesteadGuides = null;
let laborOutputRates = null;
let catalogSubview = "list";
let catalogGuideTab = "homestead";
const homesteadOutputTargets = new Map();
let ratings = {};
let teams = [];
let options = new Map();
let layout = loadLayout();
let showMore = false;
let descending = false;
let view = "grid";
let layoutDraft = [];
let activeFilter = null;
let currentIcon = "500609";
let queryFrame = 0;
const pageKey = "kibobox.page";
const liveKey = "kibobox.pets-live";
const petDetailCollapsedKey = "kibobox.pet-detail-collapsed";
const petDetailSectionsKey = "kibobox.pet-detail-sections";
const petDetailSectionDefs = [
  ["skills", "技能", true],
  ["six", "六维面板", false],
  ["genes", "词条", false],
  ["talents", "天赋", true],
  ["labor", "家园工种", true],
  ["evolution", "进化路线", false],
  ["species", "图鉴资料", false],
];
const pages = ["pets", "catalog", "home", "craft", "storage"];
const elementOrder = ["火", "水", "冰", "风", "木", "地", "雷", "光", "暗", "无"];
const sixDimOrder = ["生命", "攻击", "防御", "暴击率", "破韧值", "超限强度"];
const petMultiFields = {
  labor: "全部工种",
  talent: "全部天赋",
  mount: "全部骑乘",
  ...Object.fromEntries(sixDimOrder.map(name => [name, "不限"])),
};
const comprehensionRanks = ["F", "E", "D", "C", "B", "A", "S", "SS", "SSS"];
const elementCounter = [
  ["火", ["木", "冰"], ["地", "水"]],
  ["水", ["火", "地"], ["木", "雷"]],
  ["冰", ["木", "雷"], ["火", "风"]],
  ["风", ["地", "冰"], ["木", "雷"]],
  ["木", ["风", "水"], ["火", "冰"]],
  ["地", ["火", "雷"], ["风", "水"]],
  ["雷", ["风", "水"], ["地", "冰"]],
  ["光", ["暗"], []],
  ["暗", ["光"], []],
  ["无", [], []],
];
let page = "pets";
let petPath = "";
let petModified = 0;
let petSize = 0;
let petRows = [];
let petFilters = {};
let petDetailSections = loadPetDetailSections();
let petDetailDefaultCollapsed = loadPetDetailCollapsed();
let petDetailCollapsed = petDetailDefaultCollapsed;
let petBoxes = [];
let releaseWhitelistDraft = new Set();
let selectedPetBox = null;
let petUnique = 0;
let petData = null;
let petSourceState = "ok";
const petArtStyleKey = "kibobox.art-style";
let petArtStyle = loadPetArtStyle();
let releaseFilter = "";
let releaseFilterUI = null;
let selectedGuid = null;
let petBusy = false;
let petQueryTimer = 0;
let petsLive = false;
let liveTimer = 0;

function el(tag, { cls, text, ...attrs } = {}, children = []) {
  const node = document.createElement(tag);
  if (cls) node.className = cls;
  if (text !== undefined) node.textContent = text;
  for (const [key, value] of Object.entries(attrs)) node.setAttribute(key, value);
  node.append(...children);
  return node;
}

function loadLayout() {
  let saved = window.kiboPreviousLayout;
  try {
    saved = JSON.parse(localStorage.getItem(layoutKey)) ?? saved;
  } catch {
    // The previous version's settings remain available if browser storage is unreadable.
  }
  if (!Array.isArray(saved)) return defaultLayout();
  const unique = new Map();
  for (const entry of saved) {
    if (entry && facets.includes(entry.name)) unique.set(entry.name, entry.visible !== false);
  }
  for (const name of facets) {
    if (!unique.has(name)) unique.set(name, true);
  }
  return Array.from(unique, ([name, visible]) => ({ name, visible }));
}

async function applyIcon(variant) {
  if (!iconVariants.has(variant)) throw new Error("未知图标");
  await window.mygo.call("IconSettings.Apply", variant);
  currentIcon = variant;
  byId("brand-icon").src = variant === "brand" ? "./icons/brand.png" : `./data/art/${variant}.png`;
}

async function restoreIcon() {
  // 没存过选择就用默认图标；页眉标志先跟上，原生窗口图标调用失败也不会不一致。
  let stored = null;
  try {
    stored = localStorage.getItem(iconKey);
  } catch {
    // 读不到本地配置就用默认值。
  }
  const variant = stored && iconVariants.has(stored) ? stored : currentIcon;
  currentIcon = variant;
  byId("brand-icon").src = variant === "brand" ? "./icons/brand.png" : `./data/art/${variant}.png`;
  try {
    await window.mygo.call("IconSettings.Apply", variant);
  } catch (error) {
    console.warn("无法恢复程序图标", error);
  }
}

// 置顶：状态由 Go 侧 window.json 记住，preload 已经带过来了，按钮初值直接读，
// 不再发一次请求。切换后以返回的实际状态为准，避免按钮和窗口说法不一致。
function initPinButton() {
  const button = byId("pin-window");
  const apply = pinned => button.setAttribute("aria-pressed", pinned ? "true" : "false");
  apply(window.kiboPinned === true);
  let pending = false;
  button.addEventListener("click", async () => {
    if (pending) return;
    const next = button.getAttribute("aria-pressed") !== "true";
    pending = true;
    try {
      apply(await window.mygo.call("WindowSettings.SetPinned", next));
    } catch (error) {
      // 拿不到窗口时保持原状，别让按钮替窗口表态。
      console.warn("无法切换窗口置顶", error);
    } finally {
      pending = false;
    }
  });
}

// 最小化 / 最大化 / 关闭是页面自己画的（窗口侧 HideWindowButtons 关掉了原生控件），
// 所以和置顶、设置同一套样式。最大化图标跟窗口真实状态走，页眉双击最大化这类
// 系统行为也靠 resize 兜住。
function initWindowButtons() {
  const controls = window.mygo?.window;
  if (!controls) return;
  const minimize = byId("win-minimize");
  const maximize = byId("win-maximize");
  const close = byId("win-close");
  let latestRequest = 0;
  const syncMaximized = async () => {
    const request = ++latestRequest;
    const maximized = await controls.isMaximized();
    if (request !== latestRequest) return;
    document.documentElement.toggleAttribute("data-maximized", maximized);
    const label = maximized ? "还原" : "最大化";
    maximize.setAttribute("aria-label", label);
    maximize.title = label;
  };
  const run = action => action().catch(error => console.warn("窗口操作失败", error));
  minimize.addEventListener("click", () => run(() => controls.minimize()));
  maximize.addEventListener("click", () => run(async () => {
    await controls.toggleMaximize();
    await syncMaximized();
  }));
  close.addEventListener("click", () => run(() => controls.close()));
  window.addEventListener("resize", () => run(syncMaximized));
  byId("window-actions").hidden = false;
  run(syncMaximized);
}

// 主题：auto 跟随系统，light / dark 强制。色板用 light-dark() 写的，
// 所以只要切换 :root 的 data-theme（进而影响 color-scheme）就够。
function themePref() {
  try {
    const saved = localStorage.getItem(themeKey);
    if (saved === "light" || saved === "dark") return saved;
  } catch {
    // 读不到就跟随系统。
  }
  return "auto";
}

function resolveTheme(pref) {
  if (pref === "light" || pref === "dark") return pref;
  return matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function applyTheme(pref = themePref()) {
  const theme = resolveTheme(pref);
  document.documentElement.dataset.theme = theme;
  byId("window-theme-color").content = theme === "dark" ? "#141416" : "#f4f4f6";
}

let themeTransition;
function revealTheme(pref, control) {
  const root = document.documentElement;
  const previous = themeTransition;
  themeTransition = undefined;
  previous?.skipTransition();
  if (!document.startViewTransition || root.dataset.theme === resolveTheme(pref) ||
      matchMedia("(prefers-reduced-motion: reduce)").matches) {
    root.classList.remove("settings-theme-reveal");
    applyTheme(pref);
    return;
  }
  const rect = control.getBoundingClientRect();
  const x = rect.left + rect.width / 2;
  const y = rect.top + rect.height / 2;
  const radius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
  root.style.setProperty("--theme-reveal-x", `${x}px`);
  root.style.setProperty("--theme-reveal-y", `${y}px`);
  root.style.setProperty("--theme-reveal-radius", `${radius}px`);
  root.classList.add("settings-theme-reveal");
  const transition = document.startViewTransition(() => {
    if (themeTransition === transition) applyTheme(pref);
  });
  themeTransition = transition;
  // Skipped transitions can reject ready, but still finish the DOM update.
  transition.ready.catch(() => {});
  transition.finished.finally(() => {
    if (themeTransition !== transition) return;
    themeTransition = undefined;
    root.classList.remove("settings-theme-reveal");
  });
}

function watchSystemTheme() {
  const query = matchMedia("(prefers-color-scheme: dark)");
  const onChange = () => {
    if (themePref() === "auto") applyTheme("auto");
  };
  if (query.addEventListener) query.addEventListener("change", onChange);
  else if (query.addListener) query.addListener(onChange);
}

// 图标风格是全局的：卡片、详情大图、图鉴都要跟着重画。
function setPetArtStyle(next) {
  const style = next === "hd" ? "hd" : "pixel";
  if (style === petArtStyle) return false;
  petArtStyle = style;
  stopAllPetIcons();
  try {
    localStorage.setItem(petArtStyleKey, style);
  } catch {
    // 保存失败时仅本次会话生效。
  }
  if (page === "pets") renderPets();
  if (rows.length && page === "catalog") renderResults();
  if (page === "catalog" && catalogSubview === "guides") {
    guidesDirty = false;
    renderHomesteadGuides();
  } else {
    guidesDirty = true;
  }
  return true;
}

function setOptions(select, values) {
  select.replaceChildren(...values.map(value => el("option", { value, text: value })));
  syncSelectMenu(select);
}

function getTerms() {
  return byId("query").value.trim().toLowerCase().split(/\s+/).filter(Boolean);
}

function matches(row, terms, exclude) {
  if (!terms.every(term => row.search.includes(term))) return false;
  for (const [name, selection] of selected) {
    if (name === exclude) continue;
    const values = row.facets[name];
    const chosen = [...selection.values];
    if (selection.all ? !chosen.every(value => values.includes(value)) : !chosen.some(value => values.includes(value))) {
      return false;
    }
  }
  return true;
}

function score(row, spec, scope) {
  if (!spec) return null;
  if (spec.kind === "mount") {
    if (scope.size && !row.facets[spec.facet].some(value => scope.has(value))) return null;
    return row.mount?.[spec.key] ?? null;
  }
  const values = row[spec.kind].filter(item => !scope.size || scope.has(item.name)).map(item => item[spec.key]);
  return values.length ? Math.max(...values) : null;
}

function strengthOrder(row, mode) {
  const strength = ratings[row.id];
  if (mode === "off" || !strength) return 2;
  if (mode !== "all") return tierOrder[strength[mode]?.tier] ?? 2;
  return Math.min(...Object.keys(strengthModes).map(key => tierOrder[strength[key]?.tier] ?? 2));
}

function catalogScopeRows() {
  if (!catalogScopeAvailable || catalogScope === "all") return rows;
  if (catalogScope === "unlocked") {
    return rows.filter(row => catalogStatus.get(String(row.id)) === "unlocked");
  }
  // 没有个人记录的条目也算未开；状态未识别的两边都不进。
  return rows.filter(row => {
    const status = catalogStatus.get(String(row.id));
    return status === "locked" || status === undefined;
  });
}

function updateCatalogScope() {
  const host = byId("catalog-scope");
  host.hidden = rows.length === 0;
  const counts = { all: rows.length, unlocked: 0, locked: 0 };
  let unknown = 0;
  if (catalogScopeAvailable) {
    for (const row of rows) {
      const status = catalogStatus.get(String(row.id));
      if (status === "unlocked") counts.unlocked += 1;
      else if (status === "unknown") unknown += 1;
    }
    // 没有个人记录的条目归为未开；状态未识别的两边都不算。
    counts.locked = Math.max(0, rows.length - counts.unlocked - unknown);
  }
  if (!catalogScopeAvailable) catalogScope = "all";
  for (const button of host.querySelectorAll("button[data-scope]")) {
    const scope = button.dataset.scope;
    const available = scope === "all" || catalogScopeAvailable;
    button.disabled = !available;
    button.setAttribute("aria-pressed", String(scope === catalogScope));
    const badge = button.querySelector(".scope-count");
    if (badge) badge.textContent = available ? String(counts[scope] ?? 0) : "—";
    if (available) button.removeAttribute("title");
    else button.title = "导入含图鉴记录的奇波 JSON 后可查看";
  }
  syncTabIndicator(host);
  byId("catalog-unlock-hint").hidden = !catalogStatusReady || catalogScopeAvailable;
}

function setCatalogScope(scope) {
  if (scope !== "all" && !catalogScopeAvailable) return;
  if (catalogScope === scope) return;
  // 范围切换只替换结果，不让整块结果横向滑入：全部（215 只）和
  // 未开（29 只）高度差很大，滑入时旧结果还撑着页面高度，收起时会
  // 像整页抖一下。范围按钮自己保留指示器动画即可。
  catalogScope = scope;
  updateCatalogScope();
  renderResults(false);
}

function applyPetCatalog(data) {
  const records = Array.isArray(data?.pet_catalog) ? data.pet_catalog : null;
  // 现行格式的空数组无法区分「没有进度」和「没读到」，按不可用处理。
  catalogScopeAvailable = Boolean(records?.length);
  catalogStatus = new Map();
  starCounts = new Map();
  catalogStatusReady = true;
  if (catalogScopeAvailable) {
    for (const record of records) {
      const id = String(record?.pet_id ?? "").trim();
      if (!id) continue;
      const count = Number(record?.obtain_count) || 0;
      if (count > (starCounts.get(id) ?? 0)) starCounts.set(id, count);
      const status = Number(record?.status);
      const value = status === 3 ? "unlocked" : status === 0 ? "locked" : "unknown";
      if (catalogStatus.get(id) === "unlocked") continue;
      catalogStatus.set(id, value);
    }
  } else {
    catalogScope = "all";
  }
  updateCatalogScope();
  if (page === "catalog") renderResults();
  else catalogDirty = true;
  if (petsTab === "star") renderStarGaps();
}

function setCatalogSubview(next, animate = true) {
  const target = next === "guides" || next === "counter" ? next : "list";
  const previous = catalogSubview;
  const changed = previous !== target;
  catalogSubview = target;
  for (const button of byId("catalog-subnav").querySelectorAll("button[data-subview]")) {
    button.setAttribute("aria-pressed", String(button.dataset.subview === catalogSubview));
  }
  syncTabIndicator(byId("catalog-subnav"));
  const panels = {
    list: byId("catalog-list-panel"),
    guides: byId("catalog-guides-panel"),
    counter: byId("catalog-counter-panel"),
  };
  if (target === "guides") {
    guidesDirty = false;
    renderHomesteadGuides();
  } else if (target === "counter") {
    renderCounter();
  }
  const applyPanel = () => {
    for (const panel of Object.values(panels)) if (panel) panel.hidden = panel !== panels[target];
    if (changed) byId("main-content").scrollTo(0, 0);
  };
  if (changed && animate) {
    const nav = byId("catalog-subnav");
    const direction = tabMotionDirection(
      nav.querySelector(`[data-subview="${previous}"]`),
      nav.querySelector(`[data-subview="${target}"]`),
    );
    swapSurfaces(panels[previous], panels[target], applyPanel, {
      name: "inner-page",
      direction,
      enter: { x: innerTravel() * direction, opacity: 1, duration: 360, easing: innerEase },
    });
  } else {
    applyPanel();
  }
}

function guideKiboButton(id, ownedCounts) {
  const species = kiboById.get(String(id));
  if (!species) return null;
  const count = ownedCounts.get(String(id)) ?? 0;
  const img = artImage(species.id);
  const button = el("button", { type: "button", cls: "guide-kibo", title: `查看 ${species.name} 图鉴` }, [
    img,
    el("span", { cls: "guide-kibo-name", text: species.name }),
    ...(count > 0 ? [el("small", { cls: "guide-owned", text: `已有 ${count}` })] : []),
  ]);
  button.addEventListener("click", () => showDetails(species));
  return button;
}

function homesteadTalentEffect(talent) {
  const percent = talent.desc.match(/(\d+(?:\.\d+)?)\s*[%％]/);
  if (!percent) return null;
  const type = /返还/.test(talent.desc) ? "refund" :
    /双倍产物|产物.*翻倍/.test(talent.desc) ? "double" :
    /饱腹值消耗/.test(talent.desc) ? "satiety" :
    /所需时间|间隔时间/.test(talent.desc) ? "time" : null;
  const label = { refund: "返料", double: "双倍", satiety: "饱腹消耗 −", time: "耗时 −" }[type];
  return type ? { type, percent: Number(percent[1]), label } : null;
}

function exportedLaborEfficiency() {
  const table = petData?.labor_efficiency;
  return table && typeof table === "object" && !Array.isArray(table) ? table : null;
}

function homesteadOutput(candidate, target, field) {
  const { grade, talents } = candidate;
  const fromExport = exportedLaborEfficiency()?.[grade]?.[field];
  const useExport = Number.isInteger(fromExport) && fromExport >= 0 && fromExport < 10000;
  const raw = useExport ? fromExport : laborOutputRates?.basisPointsByScore[field]?.[grade - 1];
  const hasRate = Number.isInteger(raw) && raw >= 0 && raw < 10000;
  const rateInfo = hasRate ? `${field} = ${raw} · ${raw / 100}%（${useExport ? "存档配表" : "内置参考表"}）` : "";
  if (field !== "maturity" && !hasRate) return { base: null, total: null, label: "" };
  const scoreEffect = raw / 10000;
  if (field === "SeedRecycle" || field === "SeedHarvest") {
    return { base: null, total: scoreEffect, label: field === "SeedRecycle" ? "省种概率 +" : "获种概率 +", rateInfo };
  }
  let timeReduction = 0;
  let doubleChance = 0;
  for (const { id, effect } of talents) {
    if (!effect || target !== Math.floor(id / (target >= 10000 ? 100 : 10000))) continue;
    const rate = effect.percent / 100;
    if (effect.type === "time" && rate < 1) timeReduction = Math.max(timeReduction, rate);
    if (effect.type === "double" && rate <= 1) doubleChance = Math.max(doubleChance, rate);
  }
  if (field === "maturity") return { base: null, total: 1 / (1 - timeReduction) - 1, label: "成熟阶段 +" };
  const baseTime = 1 - scoreEffect;
  // 公测采集、加工按两层耗时比例相乘；浇水效果和评分减免相加。
  const remainingTime = field === "WaterTimeReduct" ? baseTime - timeReduction :
    field === "AccessoryTimeReduct" ? baseTime : baseTime * (1 - timeReduction);
  return {
    base: 1 / baseTime - 1,
    total: remainingTime > 0 ? (1 + doubleChance) / remainingTime - 1 : null,
    label: "总效率 +",
    rateInfo,
  };
}

function homesteadJobCandidates(laborId) {
  const candidates = [];
  for (const row of petRows) {
    const grade = Number(row.labor.find(item => item.id === laborId)?.grade);
    if (!Number.isFinite(grade) || grade <= 0) continue;
    const talents = row.talents
      .filter(talent => talent.laborId === laborId && Number(talent.level) > 0)
      .map(talent => ({ ...talent, effect: homesteadTalentEffect(talent) }))
      .sort((a, b) => b.level - a.level);
    candidates.push({ row, grade, talents });
  }
  candidates.sort((a, b) =>
    b.grade - a.grade ||
    Number(b.talents.some(talent => talent.effect)) - Number(a.talents.some(talent => talent.effect)) ||
    Number(b.row.pet.grade ?? 0) - Number(a.row.pet.grade ?? 0) ||
    Number(a.row.pet.box_index ?? 0) - Number(b.row.pet.box_index ?? 0) ||
    Number(a.row.pet.box_slot ?? 0) - Number(b.row.pet.box_slot ?? 0));
  return candidates;
}

function jumpToPet(row) {
  const { pet } = row;
  const targetBox = petBoxes.some(box => String(box.index) === String(pet.box_index))
    ? String(pet.box_index) : "";
  selectedPetBox = targetBox;
  const boxSelect = byId("pets-box");
  boxSelect.value = targetBox;
  syncSelectMenu(boxSelect);
  if (releaseFilter && row.release?.tier !== releaseFilter) {
    releaseFilter = "";
    updatePetFilters();
  }
  byId("pets-query").value = "";
  // 先静默清掉冲突条件，切页后只渲染一次。
  for (const id of ["pets-element", "pets-assignment"]) {
    petMultiMenus.get(id)?.reset({ render: false });
  }
  if (Object.keys(petFilters).length && !matchesPetFilters(row, petFilters)) {
    applyPetFilters({}, { render: false });
  }
  selectedGuid = pet.guid;
  petDetailCollapsed = false;
  setPetsTab("warehouse");
  setPage("pets");
  renderPets();
  requestAnimationFrame(() => {
    const activeCard = byId("pets-cards").querySelector('.pet-card[aria-pressed="true"]');
    const behavior = matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth";
    activeCard?.scrollIntoView({ behavior, block: "center" });
    activeCard?.focus({ preventScroll: true });
  });
}

function renderHomesteadCandidate({ row, grade, talents, output }) {
  const { pet, species } = row;
  const name = pet.name?.trim() || species?.name || `物种 ${pet.pet_id}`;
  const house = pet.box_name?.trim() || (Number(pet.box_index) > 0 ? `奇波小屋${pet.box_index}号` : "");
  const location = [
    house || "未放入小屋",
    Number(pet.box_slot) > 0 ? `${pet.box_slot} 号位` : "",
    row.building || petAssignment(row)?.label,
  ].filter(Boolean).join(" · ");
  const total = Number.isFinite(output.total) ? `${output.label}${Number((output.total * 100).toFixed(2))}%` : "效果待核";
  const panelEffect = output.base == null ? "" : ` · 基础 +${Math.floor(output.base * 100 + 1e-7)}%`;
  const scoreDetails = [output.rateInfo, output.base == null ? "" : `未取整基础效率 +${(output.base * 100).toFixed(2)}%`]
    .filter(Boolean).join(" · ");
  const button = el("button", {
    type: "button", cls: "guide-candidate", title: `在「我的奇波」中查看 ${name}`,
  }, [
    petArt(pet),
    el("span", { cls: "guide-candidate-info" }, [
      el("span", { cls: "guide-candidate-head" }, [
        el("strong", { text: name, title: name }),
        el("span", { cls: "guide-candidate-output" }, [
          el("b", { cls: "guide-candidate-score", text: total }),
          el("small", { text: `评分 ${grade}${panelEffect}`, ...(scoreDetails ? { title: scoreDetails } : {}) }),
        ]),
      ]),
      el("small", { cls: "guide-candidate-location",
        text: [species?.name !== name ? species?.name : "", location].filter(Boolean).join(" · ") }),
      ...(talents.length ? [el("span", { cls: "guide-candidate-talents" }, talents.map(talent =>
        el("span", {
          cls: "guide-owned", title: talent.desc,
          text: `${talent.name} Lv.${talent.level}${talent.effect ? ` · ${talent.effect.label} ${talent.effect.percent}%` : ""}`,
        })))] : []),
    ]),
  ]);
  button.addEventListener("click", () => jumpToPet(row));
  return el("li", {}, [button]);
}

function renderHomesteadCandidates({ laborId, job, outputTargets, recommendationCount = 3 }) {
  const candidates = homesteadJobCandidates(laborId);
  if (!candidates.length) return el("p", { cls: "guide-reason", text: "仓库暂无该工种的个体。" });
  const list = el("ol", { cls: "guide-candidates", "aria-label": `${job}推荐个体` });
  const render = target => {
    const [, , field] = outputTargets.find(([id]) => id === target) ?? outputTargets[0];
    const ranked = candidates.map(candidate => ({ ...candidate, output: homesteadOutput(candidate, target, field) }))
      .sort((a, b) =>
        (Number.isFinite(b.output.total) ? b.output.total : -1) - (Number.isFinite(a.output.total) ? a.output.total : -1));
    list.replaceChildren(...ranked.slice(0, recommendationCount).map(renderHomesteadCandidate));
  };
  const [firstTarget, firstLabel] = outputTargets[0];
  if (outputTargets.length === 1) {
    render(firstTarget);
    return el("div", { cls: "guide-candidate-group" }, [
      el("small", { cls: "guide-candidate-location", text: outputTargets[0][2] === "AccessoryTimeReduct"
        ? `${firstLabel} · 锻造先锋单列，叠加规则待核` : firstLabel }),
      list,
    ]);
  }
  const filter = el("select", { cls: "guide-effect-filter", "aria-label": `${job}产出场景` },
    outputTargets.map(([id, label]) => el("option", { value: id, text: label })));
  filter.value = homesteadOutputTargets.get(laborId) ?? firstTarget;
  filter.addEventListener("change", () => {
    homesteadOutputTargets.set(laborId, Number(filter.value));
    render(Number(filter.value));
  });
  render(Number(filter.value));
  const group = el("div", { cls: "guide-candidate-group" }, [filter, list]);
  setupSelectMenu(filter);
  return group;
}

function exportedStationLimit(value, minimum = 0) {
  const limit = Number(value);
  return Number.isSafeInteger(limit) && limit > 0 && limit >= minimum ? limit : null;
}

function ranchOccupancy(ranch) {
  const productSlots = ranch?.product_pets ?? [];
  const ranchObservedSlots = productSlots.reduce((highest, pet) => {
    const slot = Number(pet.slot);
    return Number.isSafeInteger(slot) ? Math.max(highest, slot) : highest;
  }, productSlots.length);
  const collector = String(ranch?.harvest_pet_guid ?? "0");
  return { ranchUsed: productSlots.length, ranchObservedSlots, collectorUsed: collector !== "0" && collector !== "" };
}

function ranchProductionPlan(groups, slots) {
  const base = Math.min(slots, groups.length * 3);
  const flex = slots - base;
  const allocations = groups.map((group, i) => ({
    group, count: Math.floor(base / groups.length) + Number(i < base % groups.length), extra: 0,
    products: group.kibos.map(id => kiboById.get(id)?.ranch).find(items => items?.length) ?? [],
  }));
  const flexGroups = allocations.filter(({ group }) => group.flex);
  if (flexGroups.length) {
    for (let i = 0; i < flex; i++) {
      const allocation = flexGroups[i % flexGroups.length];
      allocation.count++;
      allocation.extra++;
    }
  }
  return { base, flex, allocations };
}

function renderHomesteadGuides(animate = false) {
  const host = byId("guide-panel-content");
  if (!homesteadGuides) {
    host.replaceChildren(el("p", { cls: "empty", text: "暂未加载家园推荐资料。" }));
    return;
  }
  const ownedCounts = new Map();
  for (const row of petRows) {
    const id = String(row.pet.pet_id);
    ownedCounts.set(id, (ownedCounts.get(id) ?? 0) + 1);
  }
  const { ranch, homestead } = homesteadGuides;
  const level = Number(petData?.home_lv);
  const homeUsed = petData?.home_stationed_count;
  const homeLimit = exportedStationLimit(petData?.home_labor_limit, homeUsed) ??
    exportedStationLimit(petData?.home_stationed_limit, homeUsed);
  const ranchData = petData?.ranchs?.[0];
  const { ranchUsed, ranchObservedSlots, collectorUsed } = ranchOccupancy(ranchData);
  const pastureLimit = exportedStationLimit(petData?.pasture_limit, ranchObservedSlots);
  const ranchLabel = pastureLimit != null ? `${ranch.title}（${pastureLimit}+1）` :
    ranchObservedSlots ? `${ranch.title}（≥${ranchObservedSlots} 个产出位）` : ranch.title;
  const switcher = byId("guide-tabs");
  for (const button of switcher.querySelectorAll("button[data-guide]")) {
    const label = button.dataset.guide === "ranch" ? ranchLabel : homestead.title;
    if (button.textContent !== label) button.textContent = label;
    button.setAttribute("aria-pressed", String(catalogGuideTab === button.dataset.guide));
  }
  const homeStatus = [
    level > 0 ? `家园 Lv.${level}` : "",
    homeLimit != null ? (homeUsed != null ? `驻扎 ${homeUsed}/${homeLimit}` : `驻扎上限 ${homeLimit} 只`) : "",
  ].filter(Boolean).join(" · ");
  const status = byId("guide-home-status");
  status.textContent = homeStatus;
  status.hidden = !homeStatus;
  syncTabIndicator(switcher, !animate);

  if (catalogGuideTab === "ranch") {
    const plan = ranchProductionPlan(ranch.groups, pastureLimit ?? (ranchObservedSlots || ranch.groups.length * 3));
    const collectorKibos = ranch.collector.kibos.map(id => guideKiboButton(id, ownedCounts)).filter(Boolean);
    const productCount = new Set(plan.allocations.filter(group => group.count)
      .flatMap(group => group.products.map(item => item.name))).size;
    const capacityNote = pastureLimit != null
      ? (ranchData ? `产出位已驻扎 ${ranchUsed}/${pastureLimit} 只` : `产出位上限 ${pastureLimit} 只`)
      : ranchData ? `产出位已驻扎 ${ranchUsed} 只 · 上限未导出${ranchObservedSlots ? `（至少 ${ranchObservedSlots} 位）` : ""}`
        : "载入牧场记录后显示驻扎数量，当前为基础参考配置。";
    const principles = [
      `${plan.base} 个基础位 · 覆盖 ${productCount} 种产物`,
      ...(plan.flex ? [`${plan.flex} 个弹性位 · 默认分给奶、蛋、原石、蜜汁`] : []),
      "日产按图鉴基础产量计算",
    ];
    const body = el("div", { cls: "guide-content" }, [
      el("div", { cls: "guide-overview" }, [
        el("h2", { text: ranchLabel }),
        el("p", { cls: "muted", text: capacityNote }),
        el("div", { cls: "guide-principles" }, principles.map(text => el("span", { cls: "guide-pill", text }))),
      ]),
      el("article", { cls: "guide-card guide-collector" }, [
        el("div", { cls: "guide-card-head" }, [
          el("strong", { text: ranch.collector.title }),
          el("span", { cls: "guide-badge", text: ranchData ? `采集位 ${Number(collectorUsed)}/1` : "全牧场提效" }),
        ]),
        el("div", { cls: "guide-kibos" }, collectorKibos),
        el("p", { cls: "guide-reason", text: ranch.collector.reason }),
      ]),
      el("div", { cls: "guide-grid" }, plan.allocations.map(({ group, count, extra, products }) => {
        const kibos = group.kibos.map(id => guideKiboButton(id, ownedCounts)).filter(Boolean);
        const daily = factor => products.map(item => `${item.name} ${item.expectedPerDay * factor}`).join(" · ") || "暂无数据";
        return el("article", { cls: "guide-card" }, [
          el("div", { cls: "guide-card-head" }, [
            el("strong", { text: group.name }),
            el("span", { cls: "guide-badge", text: `${count} 只${extra ? `（含弹性 +${extra}）` : ""}` }),
          ]),
          el("div", { cls: "guide-kibos" }, kibos),
          el("dl", { cls: "guide-metrics" }, [
            el("div", {}, [el("dt", { text: "单只日产" }), el("dd", { text: daily(1) })]),
            el("div", {}, [el("dt", { text: "合计日产" }), el("dd", { text: daily(count) })]),
          ]),
          el("p", { cls: "guide-reason", text: group.reason }),
        ]);
      })),
    ]);
    host.replaceChildren(body);
    return;
  }

  const hasInventory = petRows.length > 0;
  const body = el("div", { cls: "guide-content" }, [
    el("div", { cls: "guide-overview" }, [
      el("h2", { text: homestead.title }),
      el("p", { cls: "muted", text: hasInventory
        ? "优先用存档配表换算基础效果，缺项用内置参考表。总效率计入该场景适用的天赋，未计入心得、建筑加成和配方取整。返料和饱腹单列。"
        : "载入「我的奇波」数据后，可按工种评分和对口天赋推荐仓库个体。" }),
      ...(!hasInventory ? [el("p", { cls: "muted", text: homestead.summary })] : []),
    ]),
    el("div", { cls: "guide-grid" }, homestead.jobs.map(item => {
      const kibos = item.kibos.map(id => guideKiboButton(id, ownedCounts)).filter(Boolean);
      const reference = [
        el("div", { cls: "guide-kibos" }, kibos),
        el("p", { cls: "guide-reason", text: item.reason }),
      ];
      return el("article", { cls: "guide-card" }, [
        el("div", { cls: "guide-card-head" }, [
          el("strong", { cls: "guide-job-title" }, [
            el("span", { text: item.job }),
            ...(item.deploymentNote
              ? [el("span", { cls: "guide-deployment-note", text: item.deploymentNote })]
              : []),
          ]),
          el("span", { cls: "guide-badge", text: `评分 ${item.range}` }),
        ]),
        ...(hasInventory ? [
          renderHomesteadCandidates(item),
          el("details", { cls: "guide-job-reference" }, [
            el("summary", { text: "物种参考" }),
            ...reference,
          ]),
        ] : reference),
      ]);
    })),
  ]);
  host.replaceChildren(body);
}

// 换列表时把旧列表留在原位淡出，盖住替换瞬间的空档（图片重新解码、网格重排），
// 否则整屏卡片一起换会"闪一下"。
function swapResults(next, travel) {
  const host = byId("results");
  const previous = host.firstElementChild;
  if (previous) previous.remove();
  host.append(next);
  if (!travel) return;
  enterView(next, { x: 14 * travel, opacity: .35, duration: motionSwap });
  if (!previous) return;
  previous.style.position = "absolute";
  previous.style.top = "0";
  previous.style.left = "0";
  previous.style.right = "0";
  previous.style.pointerEvents = "none";
  host.append(previous);
  const fade = previous.animate([{ opacity: 1 }, { opacity: 0 }], { duration: motionSwap, easing: motionEase });
  fade.finished.then(() => previous.remove(), () => previous.remove());
  // finished 万一不兑现也要收走，否则旧列表会一直盖在新列表上面。
  setTimeout(() => previous.remove(), motionSwap + 200);
}

function renderResults(animate = false, travel = 0) {
  const terms = getTerms();
  const spec = sorts.get(byId("sort").value);
  const explicitScope = byId("scope").value;
  const scope = spec && explicitScope !== "自动" ? new Set([explicitScope]) : selected.get(spec?.facet)?.values ?? new Set();
  const direction = descending ? -1 : 1;
  const mode = byId("strength-sort").value;
  const scopeRows = catalogScopeRows();
  const found = scopeRows.filter(row => matches(row, terms)).map(row => ({
    row, value: score(row, spec, scope), rank: strengthOrder(row, mode),
  }));
  found.sort((a, b) => {
    if (a.rank !== b.rank) return a.rank - b.rank;
    const numberOrder = compareNumber.compare(a.row.number, b.row.number) || compareNumber.compare(a.row.id, b.row.id);
    if (!spec) return direction * numberOrder;
    if (a.value === b.value) return numberOrder;
    if (a.value === null) return 1;
    if (b.value === null) return -1;
    return direction * (a.value - b.value);
  });
  byId("result-count").textContent = `${found.length} / ${scopeRows.length} 只`;
  if (!found.length) {
    const empty = !scopeRows.length
      ? (catalogScope === "locked" ? "这个范围内没有未开的奇波。" : "还没有已开的奇波。")
      : "没有匹配的奇波，试试放宽筛选条件。";
    const notice = el("p", { cls: "empty", text: empty });
    if (travel) swapResults(notice, travel);
    else byId("results").replaceChildren(notice);
    return;
  }
  const result = view === "grid"
    ? el("div", { cls: "grid" }, found.map(record => renderCard(record, spec)))
    : renderTable(found, spec);
  if (!travel && animate === true) result.classList.add("result-arrive");
  if (travel) swapResults(result, travel);
  else byId("results").replaceChildren(result);
}

function elementGroup(row) {
  return el("span", { cls: "element-group" }, row.facets.元素.map(element =>
    el("span", { cls: "element", "data-element": element, text: element })
  ));
}

function artwork(row, { decorative = false, lazy = false } = {}) {
  return artImage(row.id, { alt: decorative ? "" : row.name, lazy });
}

function tierBadge(mode, rating) {
  const label = `${strengthModes[mode]} ${rating.tier}`;
  return el("span", {
    cls: "tier-badge",
    "data-tier": rating.tier,
    text: rating.variant ? `${label} · ${rating.variant}` : label,
    title: rating.scope,
  });
}

function tierBadges(row) {
  const badges = [];
  for (const mode of Object.keys(strengthModes)) {
    const rating = ratings[row.id]?.[mode];
    if (rating) badges.push(tierBadge(mode, rating));
  }
  return badges.length ? el("span", { cls: "tier-badges" }, badges) : null;
}

function renderCard({ row, value }, spec) {
  const badges = tierBadges(row);
  const card = el("button", { type: "button", cls: "card" }, [
    el("span", { cls: "artwork", "data-element": row.facets.元素[0] ?? "" }, [
      el("span", { cls: "art-meta" }, [el("span", { cls: "number", text: `No. ${row.number}` }), elementGroup(row)]),
      artwork(row, { decorative: true, lazy: true }),
    ]),
    el("span", { cls: "card-body" }, [
      el("span", { cls: "card-name" }, [
        el("strong", { text: row.name }), el("span", { cls: "card-stage", text: row.facets.阶段.join(" · ") }),
      ]),
      ...(badges ? [badges] : []),
      el("span", { cls: "tags" }, row.facets.对决标签.map(label => el("span", { cls: "tag", text: label }))),
      el("span", { cls: "card-summary" }, [
        el("span", { text: "家园" }, [el("b", { text: row.facets.家园工种.join(" · ") || "—" })]),
        el("span", { text: spec ? byId("sort").value : "捕捉" }, [
          el("b", { text: spec ? (value ?? "—") : (row.facets.捕捉地图.join(" · ") || "暂无地区") }),
        ]),
      ]),
    ]),
  ]);
  card.addEventListener("click", () => showDetails(row));
  return card;
}

function renderTable(found, spec) {
  const headings = ["编号", "名称", "强度", "元素", "对决标签", "家园工种", "捕捉地图"];
  if (spec) headings.push(byId("sort").value);
  return el("div", { cls: "table-wrap" }, [el("table", {}, [
    el("thead", {}, [el("tr", {}, headings.map(text => el("th", { text, scope: "col" })))]),
    el("tbody", {}, found.map(({ row, value }) => {
      const name = el("button", { type: "button", cls: "table-name" }, [
        artwork(row, { decorative: true, lazy: true }), el("span", { text: row.name }),
      ]);
      name.addEventListener("click", () => showDetails(row));
      const badge = tierBadges(row);
      const cells = [el("td", { text: row.number }), el("td", {}, [name]), el("td", {}, [badge ?? "—"])];
      for (const facet of ["元素", "对决标签", "家园工种", "捕捉地图"]) {
        cells.push(el("td", { text: row.facets[facet].join(" · ") || "—" }));
      }
      if (spec) cells.push(el("td", { text: value ?? "—" }));
      return el("tr", {}, cells);
    })),
  ])]);
}

let filterMoreButton = null;
let filterMoreAnimations = [];

function motionAllowed() {
  return !matchMedia("(prefers-reduced-motion: reduce)").matches;
}

// 苹果式错峰入场：后面的项延迟递增，但封顶，长列表也不会等到天荒地老。
function staggerIn(nodes, { duration = 200, delay = 18, distance = 6, maxDelay = 160 } = {}) {
  if (!motionAllowed()) return [];
  return [...nodes].map((node, index) => {
    for (const animation of node.getAnimations()) animation.cancel();
    return node.animate(
      [{ opacity: 0, transform: `translateY(-${distance}px)` }, { opacity: 1, transform: "none" }],
      { duration, delay: Math.min(index * delay, maxDelay), easing: "cubic-bezier(.22,1,.36,1)", fill: "backwards" },
    );
  });
}

// 设置里的长说明：原生 details 是瞬间撑开，这里补上高度+淡入，收起时先播完再真正关闭。
function bindSummaryDisclosure(details) {
  const summary = details.querySelector(":scope > summary");
  const body = details.querySelector(".settings-summary-body");
  if (!summary || !body) return;
  let closing = false;
  summary.addEventListener("click", event => {
    if (!motionAllowed() || closing) return;
    if (!details.open) {
      body.style.overflow = "hidden";
      body.style.height = "0px";
      return;
    }
    event.preventDefault();
    closing = true;
    const viaKeyboard = event.detail === 0;
    const from = body.getBoundingClientRect().height;
    body.style.overflow = "hidden";
    const leave = body.animate(
      [{ height: `${from}px`, opacity: 1 }, { height: "0px", opacity: 0 }],
      { duration: 200, easing: "cubic-bezier(.22,1,.36,1)" },
    );
    leave.onfinish = () => {
      details.open = false;
      body.style.cssText = "";
      closing = false;
      if (viaKeyboard) summary.focus({ preventScroll: true });
    };
  });
  details.addEventListener("toggle", () => {
    if (!details.open || !motionAllowed()) return;
    body.style.height = "";
    body.style.opacity = "";
    const to = body.getBoundingClientRect().height;
    body.style.overflow = "hidden";
    const enter = body.animate(
      [{ height: "0px", opacity: 0 }, { height: `${to}px`, opacity: 1 }],
      { duration: 280, easing: "cubic-bezier(.22,1,.36,1)" },
    );
    enter.onfinish = () => { body.style.cssText = ""; };
  });
}

function filterMoreToggle() {
  if (filterMoreButton) return filterMoreButton;
  const button = el("button", {
    type: "button", cls: "quiet filter-more", id: "filter-more", "aria-expanded": "false",
  }, [
    el("span", { cls: "filter-more-text" }, [
      el("span", { text: "更多筛选" }),
      el("span", { text: "收起筛选" }),
    ]),
    el("span", { cls: "filter-more-chev", "aria-hidden": "true" }),
  ]);
  button.addEventListener("click", toggleMoreFilters);
  filterMoreButton = button;
  return button;
}

function toggleMoreFilters() {
  const box = byId("filter-items");
  for (const animation of filterMoreAnimations) animation.cancel();
  filterMoreAnimations = [];
  box.querySelectorAll(".filter-ghost").forEach(node => node.remove());
  box.style.overflow = "";
  const boxTop = box.getBoundingClientRect().top;
  const fromHeight = box.getBoundingClientRect().height;
  const before = new Map();
  for (const item of box.querySelectorAll("[data-filter]")) before.set(item.dataset.filter, item.getBoundingClientRect());
  if (filterMoreButton) before.set("__more", filterMoreButton.getBoundingClientRect());
  // 收起时先记住要淡出的第二行，等重排后贴在原位做退场，避免它们凭空消失。
  const leaving = showMore ? [...box.querySelectorAll("[data-extra='1']")]
    .filter(item => !selected.has(item.dataset.filter))
    .map(item => {
    const rect = item.getBoundingClientRect();
    return { node: item.cloneNode(true), left: rect.left - box.getBoundingClientRect().left, top: rect.top - boxTop, width: rect.width, height: rect.height };
  }) : [];
  showMore = !showMore;
  renderFilters();
  filterMoreButton?.focus({ preventScroll: true });
  if (!motionAllowed()) return;

  for (const item of leaving) {
    item.node.classList.add("filter-ghost");
    item.node.removeAttribute("data-filter");
    item.node.removeAttribute("data-extra");
    item.node.removeAttribute("id");
    item.node.style.cssText = `left:${item.left}px;top:${item.top}px;width:${item.width}px;height:${item.height}px`;
    box.append(item.node);
    const fade = item.node.animate([{ opacity: 1 }, { opacity: 0 }], {
      duration: 150, easing: "ease-out", fill: "forwards",
    });
    fade.onfinish = () => item.node.remove();
    filterMoreAnimations.push(fade);
  }

  const boxRect = box.getBoundingClientRect();
  const overflow = box.style.overflow;
  box.style.overflow = "hidden";
  const grow = box.animate(
    [{ height: `${fromHeight}px` }, { height: `${boxRect.height}px` }],
    { duration: showMore ? 340 : 220, easing: "cubic-bezier(.22,1,.36,1)" },
  );
  grow.onfinish = () => {
    box.style.overflow = overflow;
    grow.cancel();
  };
  grow.oncancel = () => {
    box.style.overflow = overflow;
  };
  filterMoreAnimations.push(grow);

  // 老按钮从旧位置滑到新位置（FLIP），新筛选项错峰淡入。
  for (const item of [...box.querySelectorAll("[data-filter]"), filterMoreButton]) {
    if (!item) continue;
    const old = before.get(item === filterMoreButton ? "__more" : item.dataset.filter);
    if (!old) continue;
    const now = item.getBoundingClientRect();
    const dx = old.left - now.left;
    const dy = old.top - now.top;
    if (Math.abs(dx) < 1 && Math.abs(dy) < 1) continue;
    const move = item.animate(
      [{ transform: `translate(${dx}px, ${dy}px)` }, { transform: "none" }],
      { duration: 260, easing: "cubic-bezier(.22,1,.36,1)" },
    );
    filterMoreAnimations.push(move);
  }
  const entering = [...box.querySelectorAll("[data-filter][data-extra='1']")]
    .filter(item => !before.has(item.dataset.filter));
  filterMoreAnimations.push(...staggerIn(entering, { duration: 200, delay: 18, distance: 6, maxDelay: 160 }));
}

function renderFilters() {
  const visible = layout.filter(item => item.visible).map(item => item.name);
  const extras = visible.slice(7);
  const buttons = visible.filter((name, index) => index < 7 || showMore || selected.has(name)).map(name => {
    const selection = selected.get(name);
    const values = selection ? [...selection.values].join("、") : "";
    const button = el("button", {
      type: "button", cls: "filter", "aria-pressed": Boolean(selection), "data-filter": name,
      ...(visible.indexOf(name) >= 7 ? { "data-extra": "1" } : {}),
    }, [
      el("span", { text: name }),
      ...(selection ? [el("span", { cls: "filter-values", text: values })] : []),
    ]);
    if (selection) button.title = `${name}：${values}`;
    button.addEventListener("click", () => openFilter(name));
    return button;
  });
  if (extras.length) {
    const toggle = filterMoreToggle();
    toggle.setAttribute("aria-expanded", String(showMore));
    const labels = toggle.querySelectorAll(".filter-more-text > span");
    labels[0].setAttribute("aria-hidden", String(showMore));
    labels[1].setAttribute("aria-hidden", String(!showMore));
    buttons.push(toggle);
  }
  if (!visible.length) buttons.push(el("span", { text: "在「配置筛选」中选择显示的项目。" }));
  byId("filter-items").replaceChildren(...buttons);
}

function openFilter(name) {
  const terms = getTerms();
  const counts = new Map();
  // 计数必须和结果列表同源：切到「已开 / 未开」后，选项旁的数字也该只数这个范围。
  for (const row of catalogScopeRows()) {
    if (!matches(row, terms, name)) continue;
    for (const value of row.facets[name]) counts.set(value, (counts.get(value) ?? 0) + 1);
  }
  activeFilter = { name, values: new Set(selected.get(name)?.values), counts };
  const showSearch = options.get(name).length > 10;
  byId("options").classList.toggle("is-two-column", !showSearch || name === "对决标签");
  byId("option-search").hidden = !showSearch;
  byId("filter-title").textContent = name;
  byId("option-query").value = "";
  byId("all-values").checked = selected.get(name)?.all ?? false;
  renderOptions();
  openDialog(byId("filter-dialog"));
  byId("options").scrollTop = 0;
}

function renderOptions() {
  const query = byId("option-query").value.trim().toLowerCase();
  const choices = options.get(activeFilter.name).filter(value => value.toLowerCase().includes(query));
  byId("options").replaceChildren(...choices.map(value => {
    const box = el("input", { type: "checkbox" });
    box.checked = activeFilter.values.has(value);
    box.addEventListener("change", () => {
      if (box.checked) activeFilter.values.add(value);
      else activeFilter.values.delete(value);
    });
    return el("label", { cls: "pets-menu-option catalog-filter-option" }, [
      box,
      el("span", { cls: "pets-menu-label", text: value }),
      el("span", { cls: "pets-menu-count", text: activeFilter.counts.get(value) ?? 0 }),
    ]);
  }));
  if (!choices.length) byId("options").append(el("p", { cls: "empty", text: "没有匹配选项" }));
}

function renderLayout() {
  byId("layout-items").replaceChildren(...layoutDraft.map((item, index) => {
    const box = el("input", { type: "checkbox" });
    box.checked = item.visible;
    box.addEventListener("change", () => { item.visible = box.checked; });
    const controls = [-1, 1].map(offset => {
      const action = offset < 0 ? "上移" : "下移";
      const button = el("button", { type: "button", cls: "settings-action", text: offset < 0 ? "↑" : "↓", "aria-label": `${action}${item.name}`, title: `${action}${item.name}` });
      button.disabled = index + offset < 0 || index + offset >= layoutDraft.length;
      button.addEventListener("click", () => {
        layoutDraft.splice(index + offset, 0, ...layoutDraft.splice(index, 1));
        renderLayout();
        const replacement = [...byId("layout-items").querySelectorAll("button")]
          .find(control => control.getAttribute("aria-label") === `${action}${item.name}`);
        if (replacement?.disabled) replacement.closest(".layout-row").querySelector("input").focus();
        else replacement?.focus();
      });
      return button;
    });
    box.className = "settings-switch";
    box.setAttribute("role", "switch");
    return el("div", { cls: "settings-row layout-row" }, [
      el("label", { title: "控制筛选项是否显示。" }, [el("span", { cls: "settings-label", text: item.name }), box]),
      ...controls,
    ]);
  }));
}

function regionScreen(region) {
  const fallback = el("div", { cls: "placeholder", text: "暂无捕捉地区截图" });
  const file = region.screenshot?.file;
  if (typeof file !== "string" || !/^[\w.-]+\.(png|jpe?g|webp)$/i.test(file)) return fallback;
  const image = el("img", {
    cls: "capture-image", src: `./data/capture/${encodeURIComponent(file)}`,
    alt: region.screenshot.caption || `${region.name}捕捉地区截图`,
  });
  image.addEventListener("error", () => image.replaceWith(fallback));
  return image;
}

function externalSource(url) {
  return el("a", { text: "查看来源 ↗", href: url, target: "_blank", rel: "noreferrer" });
}

function strengthSection(row) {
  const hasAny = Object.keys(strengthModes).some(mode => Boolean(ratings[row.id]?.[mode]));
  if (!hasAny) return null;
  const entries = Object.entries(strengthModes).map(([mode, label]) => {
    const rating = ratings[row.id]?.[mode];
    const header = el("div", { cls: "recommendation-heading" }, [
      el("strong", { text: label }), rating ? tierBadge(mode, rating) : el("span", { cls: "muted", text: "暂无" }),
    ]);
    const info = [header];
    if (rating) {
      info.push(
        el("p", { text: rating.note }),
        el("div", { cls: "recommendation-meta" }, [el("span", { text: rating.scope }), externalSource(rating.source)]),
      );
    }
    return el("div", { cls: "recommendation" }, info);
  });
  return el("section", { cls: "detail-section" }, [
    el("h3", { text: "强度" }),
    el("div", { cls: "strength-grid" }, entries),
  ]);
}

function teamsSection(row) {
  const compatible = teams.filter(team => team.slots.some(slot =>
    slot.kibo === row.id || slot.alternatives?.includes(row.id),
  ));
  if (!compatible.length) return null;
  const entries = compatible.map(team => {
    const slots = team.slots.map(slot => {
      const active = slot.kibo === row.id || slot.alternatives?.includes(row.id);
      const name = kiboById.get(slot.kibo)?.name ?? "暂无";
      const alternatives = slot.alternatives?.map(id => kiboById.get(id)?.name).filter(Boolean);
      return el("li", { cls: active ? "team-slot is-current" : "team-slot" }, [
        el("span", { text: slot.character ?? slot.position ?? "暂无" }),
        el("strong", { text: name }),
        ...(alternatives?.length ? [el("small", { text: `可替换：${alternatives.join("、")}` })] : []),
      ]);
    });
    return el("article", { cls: "recommendation" }, [
      el("div", { cls: "recommendation-heading" }, [
        el("h4", { text: team.name }),
        el("span", { cls: "muted", text: strengthModes[team.mode] }),
      ]),
      el("ul", { cls: "team-slots" }, slots),
      el("div", { cls: "recommendation-meta" }, [
        el("span", { text: team.mode === "duel" ? `${team.scope} · 队员为奇波` : team.scope }),
        externalSource(team.source),
      ]),
    ]);
  });
  return el("section", { cls: "detail-section" }, [
    el("h3", { text: "适配队伍" }),
    ...(entries.length ? entries : [el("p", { cls: "placeholder", text: "暂无" })]),
  ]);
}

function captureLocation(region) {
  return region.locations?.length
    ? region.locations.map(location => `${region.name}·${location}`).join("、")
    : region.name;
}

function mapPositionText(point) {
  const [x, y, z] = point.position;
  return y == null ? `X ${Math.round(x)} · Z ${Math.round(z)}` : [x, y, z].map(Math.round).join(", ");
}

function landmarkName(point) {
  return point.type.replace(/·(?:星脉节点|简易节点)$/, "");
}

function mergeFlisLandmarks(wikiLandmarks, gameLandmarks) {
  const navigationPoints = gameLandmarks.filter(p => p.landmark === "teleport" || p.icon);
  const ids = new Set(navigationPoints.map(p => p.id));
  const namedPoints = new Set(navigationPoints
    .filter(p => p.type !== "传送点")
    .map(p => `${p.landmark}/${landmarkName(p)}`));
  return [...navigationPoints, ...wikiLandmarks.filter(p =>
    !ids.has(p.id) && !namedPoints.has(`${p.landmark}/${landmarkName(p)}`))];
}

const previewViewWidth = 1020;
const previewViewHeight = 650;
const previewTileSize = 2048;
const mapImageCache = new Map();
let pendingPreviews = [];
let previewScrollBound = false;
let previewReturnFocus = null;
let previewDrawSeq = 0;

function mapPixelSize(mapId) {
  return mapId === "tc-200000" ? 2048 : 8192;
}

function loadMapImage(url) {
  if (!mapImageCache.has(url)) {
    mapImageCache.set(url, new Promise(resolve => {
      const image = new Image();
      image.decoding = "async";
      image.onload = () => resolve(image);
      image.onerror = () => resolve(null);
      image.src = url;
    }));
  }
  return mapImageCache.get(url);
}

function mapPointValue(point) {
  const map = Array.isArray(point?.map) ? point.map.map(Number) : null;
  return map && Number.isFinite(map[0]) && Number.isFinite(map[1]) ? map : null;
}

function clusterPreviewPoints(points, radius = 620) {
  const items = points
    .map((point, index) => ({ point, index, map: mapPointValue(point) }))
    .filter(item => item.map);
  const clusters = [];
  const remaining = new Set(items.map((_, index) => index));
  for (let i = 0; i < items.length; i += 1) {
    if (!remaining.has(i)) continue;
    remaining.delete(i);
    const cluster = [items[i]];
    for (let j = i + 1; j < items.length; j += 1) {
      if (!remaining.has(j)) continue;
      const distance = Math.hypot(items[i].map[0] - items[j].map[0], items[i].map[1] - items[j].map[1]);
      if (distance <= radius) {
        cluster.push(items[j]);
        remaining.delete(j);
      }
    }
    clusters.push(cluster);
  }
  return clusters;
}

function mergePreviewMarkers(points, threshold = 32) {
  const groups = [];
  for (const item of points) {
    const group = groups.find(candidate => candidate.some(member =>
      Math.hypot(member.map[0] - item.map[0], member.map[1] - item.map[1]) <= threshold));
    if (group) group.push(item);
    else groups.push([item]);
  }
  return groups.map(group => ({
    map: [
      group.reduce((sum, item) => sum + item.map[0], 0) / group.length,
      group.reduce((sum, item) => sum + item.map[1], 0) / group.length,
    ],
    labels: group.map(item => String(item.index + 1)),
  }));
}

function previewCropForPoints(mapId, items) {
  const points = items.filter(item => item.map);
  if (!points.length) return null;
  const size = mapPixelSize(mapId);
  const xs = points.map(item => item.map[0]);
  const ys = points.map(item => item.map[1]);
  const pad = 80;
  let width = Math.max(previewViewWidth, Math.max(...xs) - Math.min(...xs) + pad * 2);
  let height = Math.max(previewViewHeight, Math.max(...ys) - Math.min(...ys) + pad * 2);
  const aspect = previewViewWidth / previewViewHeight;
  if (width / height > aspect) height = width / aspect;
  else width = height * aspect;
  // 夹到地图边界时保持视野比例，避免拉伸变形。
  if (width > size) {
    width = size;
    height = width / aspect;
  }
  if (height > size) {
    height = size;
    width = height * aspect;
  }
  const centerX = (Math.min(...xs) + Math.max(...xs)) / 2;
  const centerY = (Math.min(...ys) + Math.max(...ys)) / 2;
  return {
    mapId,
    size,
    width,
    height,
    x: Math.min(Math.max(centerX - width / 2, 0), size - width),
    y: Math.min(Math.max(centerY - height / 2, 0), size - height),
    points,
    markers: mergePreviewMarkers(points),
  };
}

function previewTiles(crop) {
  if (crop.size <= previewTileSize) return [];
  const tiles = [];
  const firstCol = Math.floor(crop.x / previewTileSize);
  const lastCol = Math.floor((crop.x + crop.width - 0.01) / previewTileSize);
  const firstRow = Math.floor(crop.y / previewTileSize);
  const lastRow = Math.floor((crop.y + crop.height - 0.01) / previewTileSize);
  for (let row = firstRow; row <= lastRow; row += 1) {
    for (let col = firstCol; col <= lastCol; col += 1) {
      tiles.push({ col, row, x: col * previewTileSize, y: row * previewTileSize });
    }
  }
  return tiles;
}

function previewLandmark(mapId, crop) {
  const points = mapLandmarks[mapId]?.points ?? [];
  let best = null;
  let bestDistance = Infinity;
  const centerX = crop.x + crop.width / 2;
  const centerY = crop.y + crop.height / 2;
  for (const item of points) {
    if (!item?.type || !Array.isArray(item.map)) continue;
    if (!/[\u3400-\u9fff]/.test(item.type)) continue;
    const [x, y] = item.map.map(Number);
    if (!Number.isFinite(x) || !Number.isFinite(y)) continue;
    if (x < crop.x || x > crop.x + crop.width || y < crop.y || y > crop.y + crop.height) continue;
    const distance = (x - centerX) ** 2 + (y - centerY) ** 2;
    if (distance < bestDistance) {
      bestDistance = distance;
      best = { x, y, name: item.type };
    }
  }
  return best;
}

function previewDot(ctx, x, y, radius, color) {
  ctx.beginPath();
  ctx.arc(x, y, radius, 0, Math.PI * 2);
  ctx.fillStyle = color;
  ctx.fill();
  ctx.lineWidth = 2;
  ctx.strokeStyle = "rgba(255, 255, 255, .95)";
  ctx.stroke();
}

function previewNumberedDot(ctx, x, y, radius, label) {
  previewDot(ctx, x, y, radius, "#cf372f");
  if (!label) return;
  ctx.fillStyle = "#fff";
  ctx.font = `700 ${label.length > 1 ? radius + 0.5 : radius + 2}px "Microsoft YaHei UI", "Segoe UI", sans-serif`;
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(label, x, y + 0.5);
  ctx.textAlign = "start";
  ctx.textBaseline = "alphabetic";
}

function previewLabel(ctx, text, dotX, dotY, font, width, height) {
  ctx.font = `600 ${font}px "Microsoft YaHei UI", "Segoe UI", sans-serif`;
  const padding = 3;
  const textWidth = ctx.measureText(text).width;
  let x = dotX + 9;
  let baseline = dotY - 9;
  if (x + textWidth + padding * 2 > width) x = dotX - 9 - textWidth - padding * 2;
  x = Math.max(padding, Math.min(x, width - textWidth - padding));
  if (baseline < font + padding) baseline = dotY + font + 9;
  baseline = Math.max(font + padding, Math.min(baseline, height - padding));
  ctx.lineWidth = 3;
  ctx.strokeStyle = "rgba(255, 255, 255, .94)";
  ctx.lineJoin = "round";
  ctx.strokeText(text, x, baseline);
  ctx.fillStyle = "#1d1d1f";
  ctx.fillText(text, x, baseline);
}

async function drawMapPreview(canvas, crop, { outputWidth, outputHeight, dpr, dotRadius, showLabel = false }) {
  const drawToken = String(++previewDrawSeq);
  canvas.dataset.drawToken = drawToken;
  const scaleX = outputWidth / crop.width;
  const scaleY = outputHeight / crop.height;
  canvas.width = Math.round(outputWidth * dpr);
  canvas.height = Math.round(outputHeight * dpr);
  const ctx = canvas.getContext("2d");
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, outputWidth, outputHeight);
  let painted = false;
  const base = await loadMapImage(`./data/maps/${crop.mapId}.webp`);
  if (!canvas.isConnected || canvas.dataset.drawToken !== drawToken) return false;
  if (base?.naturalWidth) {
    const ratio = base.naturalWidth / crop.size;
    ctx.drawImage(base, crop.x * ratio, crop.y * ratio, crop.width * ratio, crop.height * ratio,
      0, 0, outputWidth, outputHeight);
    painted = true;
  }
  const tiles = await Promise.all(previewTiles(crop).map(async tile => ({
    tile,
    image: await loadMapImage(`./data/maps/detail/${crop.mapId}-${tile.col}-${tile.row}.webp`),
  })));
  if (!canvas.isConnected || canvas.dataset.drawToken !== drawToken) return false;
  for (const { tile, image } of tiles) {
    if (!image?.naturalWidth) continue;
    const left = Math.max(crop.x, tile.x);
    const top = Math.max(crop.y, tile.y);
    const right = Math.min(crop.x + crop.width, tile.x + previewTileSize);
    const bottom = Math.min(crop.y + crop.height, tile.y + previewTileSize);
    if (right <= left || bottom <= top) continue;
    ctx.drawImage(image, left - tile.x, top - tile.y, right - left, bottom - top,
      (left - crop.x) * scaleX, (top - crop.y) * scaleY, (right - left) * scaleX, (bottom - top) * scaleY);
    painted = true;
  }
  if (!painted) return false;
  const landmark = previewLandmark(crop.mapId, crop);
  if (landmark) {
    const blueX = (landmark.x - crop.x) * scaleX;
    const blueY = (landmark.y - crop.y) * scaleY;
    previewDot(ctx, blueX, blueY, dotRadius - 1.5, "#2f6fd0");
    if (showLabel) previewLabel(ctx, landmark.name, blueX, blueY, 14, outputWidth, outputHeight);
  }
  for (const marker of crop.markers) {
    const x = (marker.map[0] - crop.x) * scaleX;
    const y = (marker.map[1] - crop.y) * scaleY;
    const radius = marker.labels.length > 1 ? dotRadius + 2 : dotRadius;
    previewNumberedDot(ctx, x, y, radius, marker.labels.join("/"));
  }
  return true;
}

function previewSchedule(button, crop) {
  const canvas = button.querySelector("canvas");
  button.previewRender = () => {
    if (canvas.dataset.rendered) return;
    canvas.dataset.rendered = "1";
    drawMapPreview(canvas, crop, {
      outputWidth: 340,
      outputHeight: 217,
      dpr: Math.min(window.devicePixelRatio || 1, 2),
      dotRadius: 8,
    }).then(ok => {
      if (!ok && button.isConnected) button.remove();
    }).catch(() => {
      if (button.isConnected) button.remove();
    });
  };
}

function renderVisiblePreviews() {
  if (!pendingPreviews.length) return;
  const root = byId("detail-content");
  const bounds = root.getBoundingClientRect();
  pendingPreviews = pendingPreviews.filter(button => {
    if (!button.isConnected) return false;
    const canvas = button.querySelector("canvas");
    if (canvas?.dataset.rendered) return false;
    const rect = button.getBoundingClientRect();
    if (!rect.width || !rect.height) return true;
    if (rect.bottom < bounds.top - 140 || rect.top > bounds.bottom + 140) return true;
    button.previewRender?.();
    return false;
  });
}

function activatePreviews(buttons) {
  pendingPreviews = buttons.filter(button => !button.querySelector("canvas")?.dataset.rendered);
  if (!previewScrollBound) {
    byId("detail-content").addEventListener("scroll", renderVisiblePreviews, { passive: true });
    window.addEventListener("resize", renderVisiblePreviews);
    previewScrollBound = true;
  }
  requestAnimationFrame(renderVisiblePreviews);
  setTimeout(renderVisiblePreviews, 250);
}

function openMapPreview({ row, group, crop, trigger }) {
  const dialog = byId("map-preview-dialog");
  previewReturnFocus = trigger;
  byId("map-preview-title").textContent = `${row.name} · ${group.name}`;
  byId("map-preview-meta").textContent = `${crop.points.length} 个点位`;
  const source = byId("map-preview-source");
  if (group.mapId === flisMapId) {
    source.replaceChildren("底图与点位：", el("a", {
      href: "https://wiki.biligame.com/ap/弗利斯大地图",
      target: "_blank",
      rel: "noreferrer",
      text: "BWiki 弗利斯大地图 ↗",
    }));
  } else {
    source.textContent = "底图与点位：内置地图数据";
  }
  if (!dialog.open) dialog.showModal();
  drawMapPreview(byId("map-preview-canvas"), crop, {
    outputWidth: 1020,
    outputHeight: 650,
    dpr: Math.min(window.devicePixelRatio || 1, 2),
    dotRadius: 12,
    showLabel: true,
  }).catch(() => {});
}

function petCall(method, ...args) {
  return window.mygo.call(`PetLibrary.${method}`, ...args);
}

function hasPetBridge() {
  return typeof window.mygo?.call === "function";
}

function formatPetTime(ms) {
  if (!ms) return "";
  const date = new Date(ms);
  const pad = value => String(value).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

function syncTabIndicator(nav, instant = false) {
  const active = nav.querySelector('button[aria-pressed="true"]');
  if (!active?.offsetWidth) return;
  let indicator = nav.querySelector(".tab-indicator");
  if (!indicator) {
    indicator = el("span", { cls: "tab-indicator", "aria-hidden": "true" });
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

function activateViewTab(name, focus = false, instant = false) {
  for (const button of byId("view-tabs").querySelectorAll("[data-view]")) {
    const active = button.dataset.view === name;
    button.setAttribute("aria-pressed", String(active));
    if (active && focus) button.focus();
  }
  syncTabIndicator(byId("view-tabs"), instant);
}

let homeAssets = null;
let homePageReady = null;
let productionPageReady = null;
let pageSwitchSerial = 0;
// 家园页是星原计算器搬过来的独立脚本，第一次进入时再取，避免首屏多付一份解析成本。
function ensureHomeLoaded() {
  if (homeAssets) return homeAssets;
  const view = byId("view-home");
  // 页面骨架现在由 pages.js 统一生成；上一次加载失败会清空容器，这里重建。
  if (!view.querySelector(".home-page")) window.PageShells?.render?.("home", true);
  homeAssets = Promise.resolve()
    .then(() => {
      const load = (src) =>
        new Promise((resolve, reject) => {
          const script = document.createElement("script");
          script.src = src;
          script.onload = resolve;
          script.onerror = () => reject(new Error(`家园脚本加载失败：${src}`));
          document.body.appendChild(script);
        });
      return load("./home/engine.js").then(() => load("./home/view.js"));
    })
    .catch((error) => {
      const notice = document.createElement("p");
      notice.className = "counter-note muted";
      notice.textContent = String(error.message || error);
      view.replaceChildren(notice);
      homeAssets = null;
      // 让 preparePageAssets 感知失败，下次切页才能重新尝试。
      throw error;
    });
  return homeAssets;
}

function preparePageAssets(name) {
  if (name === "home") {
    if (!homePageReady) {
      homePageReady = ensureHomeLoaded()
        .then(() => window.HomePageBoot ? window.HomePageBoot() : window.HomePageReady)
        .catch((error) => {
          homePageReady = null;
          throw error;
        });
    }
    return homePageReady;
  }
  if (name === "craft" || name === "storage") {
    // 每次切入都调用 ensure()：它会重读设置；首次加载和失败重试仍由 load() 去重。
    productionPageReady = Promise.resolve(window.ProductionPage?.ensure?.());
    return productionPageReady;
  }
  return null;
}

let pageDataPrefetch = null;
// 只预取资源，不提前生成 DOM。首屏绘制完成后立即开始，避免点开
// 烹饪/加工/仓库时才开始读本地文件；真正的页面渲染仍放在切页时。
function prefetchPageData() {
  if (pageDataPrefetch) return pageDataPrefetch;
  if (document.visibilityState === "hidden") return Promise.resolve();
  const urls = [];
  if (page !== "home") {
    urls.push("./home/home.css", "./home/engine.js", "./home/view.js");
  }
  if (page !== "craft" && page !== "storage") urls.push("./data/crafting.json");
  // 烹饪和加工/仓库都用这份家园数据，去重后只取一次。
  urls.push("./data/homestead_data.json");
  pageDataPrefetch = Promise.allSettled([...new Set(urls)].map((url) =>
    fetch(url, { cache: "force-cache" }).then((response) => {
      if (!response.ok) throw new Error(`${url} 预取失败：${response.status}`);
      return response.arrayBuffer();
    }),
  ));
  return pageDataPrefetch;
}

function afterFirstPaint(callback) {
  if (typeof requestAnimationFrame === "function") {
    requestAnimationFrame(() => setTimeout(callback, 0));
  } else {
    setTimeout(callback, 0);
  }
}

async function setPage(name, focus = false) {
  const target = pages.includes(name) ? name : "catalog";
  const previous = page;
  const request = ++pageSwitchSerial;
  // 先动导航，再准备目标页资源：加工/仓库首次加载可能需要等数据，
  // 但点击必须立刻有反馈，不能等页面画完才亮按钮。
  if (target !== previous) activateViewTab(target, focus);
  // 烹饪/加工/仓库的数据和首屏渲染是异步的。先等它们画完再截转场，
  // 否则首切时上半页已经出来、下半页还是空的，会看到明显的割裂。
  const ready = target !== previous ? preparePageAssets(target) : null;
  if (ready) {
    try {
      await ready;
    } catch {
      // 页面内部已经显示加载失败原因；这里继续切页，避免卡在旧页面。
    }
  }
  if (request !== pageSwitchSerial || page !== previous) return;
  page = target;
  activateViewTab(page, false, previous === page);
  // 五个一级入口统一按页面数组显隐，新增页面不用再改这里。
  const viewNodes = new Map();
  for (const name of pages) {
    const view = byId(`view-${name}`);
    if (view) viewNodes.set(name, view);
  }
  const previousView = previous !== page ? viewNodes.get(previous) : null;
  const nextView = viewNodes.get(page);
  // 目标按钮在旧按钮右边：新页面从左侧滑入，整体向右平移；
  // 目标按钮在左边则反向。这样动效方向和点击方向一致。
  const previousTab = byId("view-tabs").querySelector(`[data-view="${previous}"]`);
  const nextTab = byId("view-tabs").querySelector(`[data-view="${page}"]`);
  const direction = tabMotionDirection(previousTab, nextTab);
  const applyPage = () => {
    for (const [name, view] of viewNodes) view.hidden = name !== page;
    // 动画只在「我的奇波」页跑，切走时停掉，避免隐藏页面在后台持续换图。
    if (page === "pets") {
      syncCardPlayback();
      syncTabIndicator(byId("pets-tabs"), true);
    } else {
      stopAllPetIcons();
    }
  };
  if (previous !== page && previousView && nextView) {
    // group 宽度必须跟页面内容宽度一致；用视口宽度会把快照横向拉宽，
    // 转场结束时再恢复实际宽度，看起来就是“画面突然缩一下”。
    const pageWidth = previousView.getBoundingClientRect().width;
    if (pageWidth) document.documentElement.style.setProperty("--app-page-width", `${pageWidth}px`);
    // 先回到顶部再截旧页，否则长页在滚动位置截、短页从零截，会出现纵向错位。
    byId("main-content").scrollTo(0, 0);
    // 一级导航按左右位置决定进入方向，不再固定同向。
    swapSurfaces(previousView, nextView, applyPage, {
      name: "app-page",
      direction,
      // 和「我的奇波」里的仓库 / 星结补漏保持同一套双层转场：
      // 旧页滑出、新页同时滑入。新页带画布底色并压在旧页上方，
      // 旧页不会从新页内容里透出来。
      crossfade: true,
      cover: true,
      enter: {
        x: direction * innerTravel(),
        opacity: 1,
        duration: 300,
        shadow: direction < 0 ? "-18px 0 32px #0000001f" : "18px 0 32px #0000001f",
      },
    });
  } else {
    applyPage();
    if (previous !== page && nextView) {
      enterView(nextView, { x: direction * 100, opacity: .28, duration: motionPage });
    }
  }
  try {
    localStorage.setItem(pageKey, page);
  } catch {
    // The page still switches without browser storage.
  }
  if (page === "pets" || page === "catalog") {
    refreshPets({ silent: true });
    if (petsLive && !liveTimer) liveTimer = setInterval(syncPets, 2000);
    if (page === "catalog") {
      if (catalogDirty) {
        catalogDirty = false;
        renderResults();
      }
      if (catalogSubview === "guides" && guidesDirty) {
        guidesDirty = false;
        renderHomesteadGuides();
      }
    }
  } else {
    clearInterval(liveTimer);
    liveTimer = 0;
  }
}

function renderCounter() {
  const rate = text => el("small", { cls: "counter-rate", text });
  const cell = values => values.length
    ? values.map(name => el("span", { cls: "element-pill", "data-element": name, text: name }))
    : [el("span", { cls: "muted", text: "—" })];
  const table = el("table", { cls: "counter-table" }, [
    el("thead", {}, [el("tr", {}, [
      el("th", { scope: "col", text: "攻击属性" }),
      el("th", { scope: "col" }, [el("span", { text: "克制目标 " }), rate("×1.33")]),
      el("th", { scope: "col" }, [el("span", { text: "被目标克制 " }), rate("×0.67")]),
    ])]),
    el("tbody", {}, elementCounter.map(([name, strong, weak]) => el("tr", {}, [
      el("th", { scope: "row" }, [el("span", { cls: "element-pill", "data-element": name, text: name })]),
      el("td", {}, cell(strong)),
      el("td", {}, cell(weak)),
    ]))),
  ]);
  byId("counter-table").replaceChildren(el("div", { cls: "table-wrap" }, [table]));
}

function loadPetArtStyle() {
  try {
    return localStorage.getItem(petArtStyleKey) === "hd" ? "hd" : "pixel";
  } catch {
    return "pixel";
  }
}

// 像素图标库：每套配色 8 帧（100ms），按 pet.color 选套；缺失时回退基础配色 → 高清图。
const iconFrameCount = 8;
const iconFrameMs = 100;
const iconTimers = new WeakMap();
const iconFrameCache = new Map();
const iconSeq = new WeakMap();

function iconMotionAllowed() {
  return !matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function iconStem(id, color) {
  const skin = Number(color) > 0 ? `_s${Number(color)}` : "";
  return `${id}${skin}`;
}

function iconUrl(stem, frame = 1) {
  return `./data/art-pixel/${stem}${frame > 1 ? `_v${frame}` : ""}.png`;
}

function iconFrameList(stem) {
  return Array.from({ length: iconFrameCount }, (_, index) => iconUrl(stem, index + 1));
}

// 只做「尽量预载」：onload 计数比 img.decode() 在 WebView2 上更稳。
// 预载失败也照常播放，靠字符串路径切帧，最多首帧闪一下白。
function preloadIconFrames(stem) {
  if (iconFrameCache.has(stem)) return iconFrameCache.get(stem);
  const urls = iconFrameList(stem);
  const task = Promise.all(urls.map(url => new Promise(resolve => {
    const probe = new Image();
    probe.onload = () => resolve(url);
    probe.onerror = () => resolve(null);
    probe.src = url;
  }))).then(list => list.filter(Boolean));
  iconFrameCache.set(stem, task);
  return task;
}

// 只播预载确认存在的帧：盲切 1..8 遇到缺帧会触发 error，把像素图降级成高清图。
async function playPetIcon(image) {
  // 隐藏页（图鉴/属性页/星结补漏）里的详情大图不该开定时器，统一在这里把关。
  if (page !== "pets" || petsTab !== "warehouse" || petArtStyle !== "pixel" || !iconMotionAllowed()) return;
  const stem = image.dataset.icon;
  if (!stem || iconTimers.has(image)) return;
  const seq = (iconSeq.get(image) ?? 0) + 1;
  iconSeq.set(image, seq);
  const frames = await preloadIconFrames(stem);
  if (iconSeq.get(image) !== seq || iconTimers.has(image)) return;
  if (frames.length < 2 || !image.isConnected || image.dataset.icon !== stem) return;
  let next = 1 % frames.length;
  const timer = setInterval(() => {
    if (!image.isConnected || image.dataset.icon !== stem) {
      clearInterval(timer);
      iconTimers.delete(image);
      return;
    }
    image.src = frames[next];
    next = (next + 1) % frames.length;
  }, iconFrameMs);
  iconTimers.set(image, timer);
}

function stopPetIcon(image) {
  iconSeq.set(image, (iconSeq.get(image) ?? 0) + 1);
  const timer = iconTimers.get(image);
  if (!timer) return;
  clearInterval(timer);
  iconTimers.delete(image);
  const stem = image.dataset.icon;
  if (stem && image.isConnected) image.src = iconUrl(stem);
}

// 该图标当前是否处于「应该播放」的状态（选中卡片 / 展开的详情大图）。
function shouldPlayIcon(image) {
  const card = image.closest(".pet-card");
  if (card) return card.getAttribute("aria-pressed") === "true";
  if (image.closest(".pet-hero-art")) return !byId("pets-detail").hidden;
  return false;
}

// 列表里只有当前选中的那只在播，其余回到首帧；详情大图一并跟上。
function syncCardPlayback() {
  if (page !== "pets" || petsTab !== "warehouse") return;
  const cards = byId("pets-cards");
  if (cards) {
    for (const card of cards.querySelectorAll(".pet-card")) {
      const image = card.querySelector("img[data-icon]");
      if (!image) continue;
      if (card.getAttribute("aria-pressed") === "true") playPetIcon(image);
      else stopPetIcon(image);
    }
  }
  const detail = byId("pets-detail");
  const hero = detail.querySelector(".pet-hero-art img[data-icon]");
  if (hero) {
    if (!detail.hidden) playPetIcon(hero);
    else stopPetIcon(hero);
  }
}

function stopAllPetIcons() {
  for (const image of document.querySelectorAll("img[data-icon]")) stopPetIcon(image);
}

function artImage(id, { alt = "", lazy = true, color = 0 } = {}) {
  const pixel = petArtStyle === "pixel";
  const stem = iconStem(id, color);
  const image = el("img", {
    src: pixel ? iconUrl(stem) : `./data/art/${id}.png`,
    alt,
    loading: lazy ? "lazy" : "eager",
    decoding: "async",
    ...(pixel ? { "data-art": "pixel", "data-icon": stem } : {}),
  });
  // 回退顺序：异色配色 → 基础配色 → 高清图
  let stage = !pixel ? 0 : stem !== String(id) ? 1 : 2;
  image.addEventListener("error", () => {
    if (stage === 1) {
      stage = 2;
      image.dataset.icon = String(id);
      image.src = iconUrl(id);
      // 异色不存在时回退到基础配色，若它正处于选中态要接着播基础帧。
      if (shouldPlayIcon(image)) playPetIcon(image);
      return;
    }
    if (stage === 2) {
      stage = 3;
      image.removeAttribute("data-icon");
      image.removeAttribute("data-art");
      image.src = `./data/art/${id}.png`;
      return;
    }
    image.remove();
  });
  return image;
}

function petArt(pet) {
  return artImage(pet.pet_id, { color: pet.color });
}

function panelValue(panel, attr) {
  if (!panel) return null;
  const value = panel[String(attr)];
  if (value === null || value === undefined) return null;
  // A zeroed export means the mod could not read the panel value; fall back to the 资质.
  return Number(value) === 0 ? null : value;
}

function statText(value) {
  if (value === null || value === undefined) return "—";
  if (typeof value !== "number") return String(value);
  return Number.isInteger(value) ? value.toLocaleString("zh-CN") : String(value);
}

function panelText(name, value) {
  const number = Number(value);
  if (!Number.isFinite(number)) return String(value);
  // 暴击率在导出里是万分位整数（5080 = 50.8%）。
  if (name === "暴击率") return `${Number((number > 100 ? number / 100 : number).toFixed(2))}%`;
  return Math.round(number).toLocaleString("zh-CN");
}

function petSpecialKinds(pet) {
  const star = Boolean(Number(pet.special) & 4);
  return {
    星彩: star,
    异色: Number(pet.color) > 0 || (!star && Boolean(pet.is_color)),
    闪光: Boolean(pet.is_flash),
  };
}

function petFlags(pet) {
  const kinds = petSpecialKinds(pet);
  const flags = [];
  if (kinds.星彩) flags.push("星彩");
  if (kinds.异色) flags.push("异色");
  if (kinds.闪光) flags.push("闪光");
  if (pet.is_special && !kinds.星彩 && !kinds.异色 && !kinds.闪光) flags.push("特殊");
  if (pet.is_lock) flags.push("锁定");
  return flags;
}

function petCrownName(talentId) {
  const id = Number(talentId);
  const names = { 6: "幻彩皇冠", 5: "金色皇冠", 4: "银色皇冠", 3: "铜色皇冠" };
  if (names[id]) return `${names[id]}（${id} 档）`;
  if (id > 0) return `无皇冠（${id} 档）`;
  return "—";
}

function petNotice(title, body, withAction = false) {
  const children = [el("strong", { text: title }), el("p", { text: body })];
  if (withAction) {
    const button = el("button", { type: "button", cls: "primary", text: "选择数据文件" });
    button.addEventListener("click", chooseDataFile);
    children.push(button);
  }
  return el("div", { cls: "pet-notice" }, children);
}

function updatePetDetailVisibility(available) {
  const toggle = byId("pets-detail-toggle");
  const expanded = available && !petDetailCollapsed;
  toggle.hidden = !available;
  toggle.setAttribute("aria-expanded", String(expanded));
  toggle.textContent = expanded ? "收起详情" : "展开详情";
  byId("pets-detail").hidden = !expanded;
  const hero = byId("pets-detail").querySelector(".pet-hero-art img[data-icon]");
  if (hero) {
    if (expanded) playPetIcon(hero);
    else stopPetIcon(hero);
  }
}

function renderPetsEmpty() {
  byId("pets-house-nav").hidden = true;
  releaseFilter = "";
  petSourceState = "ok";
  updateReleaseFilterUI();
  byId("pets-count").textContent = "未读取数据";
  byId("pets-source").textContent = "";
  byId("pets-cards").replaceChildren(petNotice(
    "读取你的奇波仓库",
    "选择本地奇波 JSON 文件后，软件会记住路径。文件更新后可点击「刷新」。",
    true,
  ));
  updatePetDetailVisibility(false);
  byId("pets-detail").replaceChildren(el("p", {
    cls: "placeholder", text: "选择 mod 导出的 data.json 后，这里显示等级、总评、小屋槽位与图鉴资料。",
  }));
  if (petsTab === "star") renderStarGaps();
  setPetBusy(false);
}

async function restorePets() {
  if (!hasPetBridge()) {
    renderPetsEmpty();
    return;
  }
  try {
    const stat = await petCall("Current");
    petPath = stat?.path ?? "";
    if (petPath && stat.exists) {
      await refreshPets();
      return;
    }
    if (petPath) {
      byId("pets-cards").replaceChildren(petNotice(
        "找不到上次的奇波数据",
        `文件已被移动或删除：${maskDataPath(petPath)}`,
        true,
      ));
      updatePetDetailVisibility(false);
      byId("pets-detail").replaceChildren(el("p", { cls: "placeholder", text: "重新选择数据文件后即可继续。" }));
      byId("pets-count").textContent = "未读取数据";
      byId("pets-source").textContent = `上次路径：${maskDataPath(petPath)}`;
      return;
    }
  } catch (error) {
    console.error("无法读取奇波数据路径", error);
  }
  renderPetsEmpty();
}

function setPetBusy(busy) {
  byId("pets-refresh").disabled = busy || !petPath;
  const choose = byId("app-data-choose");
  if (choose) choose.disabled = busy;
  byId("view-pets").setAttribute("aria-busy", String(busy));
}

async function choosePets() {
  if (!hasPetBridge()) return null;
  setPetBusy(true);
  try {
    const chosen = await petCall("Choose");
    if (!chosen) return null;
    petPath = chosen;
    petModified = 0;
    petSize = 0;
    await refreshPets();
    return chosen;
  } catch (error) {
    console.error("无法选择奇波数据", error);
    byId("pets-cards").replaceChildren(petNotice("无法读取所选文件", maskDataPath(String(error?.message ?? error)), true));
    return null;
  } finally {
    setPetBusy(false);
  }
}

async function chooseDataFile() {
  const chosen = await choosePets();
  // 用户取消选择时 petPath 仍是旧值，不能因此派发一次无意义的重载。
  if (!chosen) return;
  renderDataPathLabel();
  // 通知加工/仓库/家园页换成同一份文件，不用等下一次进入页面。
  window.dispatchEvent(new CustomEvent("kogyoku:data-path", { detail: chosen }));
}

function setPetsLive(on, { persist = true } = {}) {
  petsLive = Boolean(on);
  byId("pets-live").setAttribute("aria-pressed", String(petsLive));
  const liveBox = byId("app-data-live");
  if (liveBox) liveBox.checked = petsLive;
  if (persist) {
    try {
      localStorage.setItem(liveKey, petsLive ? "1" : "0");
    } catch {
      // The switch still works without browser storage.
    }
  }
  clearInterval(liveTimer);
  if (petsLive && (page === "pets" || page === "catalog")) {
    liveTimer = setInterval(syncPets, 2000);
    syncPets();
  }
}

async function syncPets() {
  if (!petsLive || (page !== "pets" && page !== "catalog") || !hasPetBridge() || petBusy) return;
  if (document.visibilityState === "hidden") return;
  try {
    const stat = await petCall("Current");
    if (!stat?.path || !stat.exists) return;
    // 状态不干净（文件丢了又放回、上次读取失败）时，即使 stat 没变也要重读一次，
    // 否则实时同步会一直卡在警告态，只能手动点刷新。
    if (petSourceState === "ok" && stat.path === petPath &&
        stat.modified === petModified && stat.size === petSize) return;
    petPath = stat.path;
    await refreshPets();
  } catch (error) {
    console.warn("实时同步失败", error);
  }
}

let petLoadQueue = Promise.resolve();

// 主动刷新（选文件、点刷新、实时同步）必须排队执行，不能被正在进行的加载吞掉；
// 只有静默刷新（切页、窗口重新聚焦）在忙时跳过。
function refreshPets({ silent = false } = {}) {
  if (!hasPetBridge()) return Promise.resolve();
  if (silent && petBusy) return petLoadQueue;
  petLoadQueue = petLoadQueue.then(() => runPetRefresh({ silent })).catch(error => {
    console.error("奇波数据加载失败", error);
  });
  return petLoadQueue;
}

async function runPetRefresh({ silent = false } = {}) {
  petBusy = true;
  setPetBusy(true);
  try {
    if (silent) {
      const stat = await petCall("Current");
      petPath = stat?.path || petPath;
      if (!petPath) {
        const hadScope = catalogScopeAvailable;
        catalogScopeAvailable = false;
        catalogStatus = new Map();
        starCounts = new Map();
        catalogStatusReady = true;
        catalogScope = "all";
        updateCatalogScope();
        if (hadScope) {
          if (page === "catalog") {
            catalogDirty = false;
            renderResults();
          } else {
            catalogDirty = true;
          }
        }
        renderPetsEmpty();
        return;
      }
      if (!stat.exists) {
        // 文件被移动或删除：已有数据就原样保留，没有就退回上次缓存。
        if (petRows.length) {
          petSourceState = "missing";
          renderPetSource();
          return;
        }
        if (await restoreCachedPets()) return;
        showPetSourceUnavailable();
        return;
      }
      // 只有状态干净时才敢按 stat 提前返回。文件可能是丢了又被放回原位（同名、同时间、同大小），
      // 也可能是上次读取失败——这两种情况只翻标志位会把旧数据当成已同步，所以退回去真正重读一次。
      if (petSourceState === "ok" && stat.path === petPath &&
          stat.modified === petModified && stat.size === petSize) {
        return;
      }
    }
    const snapshot = await petCall("Load", petPath);
    applyPetSnapshot(snapshot);
    renderDataPathLabel();
  } catch (error) {
    console.error("无法读取奇波数据", error);
    // 只有加载成功才覆盖；失败时保留手上这份数据，避免仓库页被清空。
    if (petRows.length) {
      petSourceState = "error";
      renderPetSource();
      return;
    }
    if (await restoreCachedPets()) return;
    petRows = [];
    const hadScope = catalogScopeAvailable;
    catalogScopeAvailable = false;
    catalogStatus = new Map();
    starCounts = new Map();
    catalogStatusReady = true;
    catalogScope = "all";
    updateCatalogScope();
    if (hadScope) {
      if (page === "catalog") {
        catalogDirty = false;
        renderResults();
      } else {
        catalogDirty = true;
      }
    }
    byId("pets-filter-open").disabled = true;
    releaseFilter = "";
    updateReleaseFilterUI();
    byId("pets-count").textContent = "未读取数据";
    byId("pets-cards").replaceChildren(petNotice("无法读取奇波数据", String(error?.message ?? error), true));
    updatePetDetailVisibility(false);
    byId("pets-detail").replaceChildren(el("p", { cls: "placeholder", text: "重新选择数据文件后即可继续。" }));
    if (petsTab === "star") renderStarGaps();
  } finally {
    petBusy = false;
    setPetBusy(false);
  }
}

const petCacheKey = "kibobox.pets-cache";

// 旧版把整份快照塞进 localStorage，1MB+ 会卡一帧还占配额。现在由 Go 侧
// 落盘到 LOCALAPPDATA，这里只负责读旧缓存做一次性迁移。
function readLegacyPetCache() {
  try {
    const raw = localStorage.getItem(petCacheKey);
    if (!raw) return null;
    const cached = JSON.parse(raw);
    return Array.isArray(cached?.data?.pets) && cached.data.pets.length ? cached : null;
  } catch {
    return null;
  }
}

// 上次成功加载的快照，文件被移动/删除时用它兜底，避免仓库页突然变空。
async function restoreCachedPets() {
  if (hasPetBridge()) {
    try {
      const cached = await petCall("LoadCache");
      if (Array.isArray(cached?.data?.pets) && cached.data.pets.length) {
        applyPetSnapshot({ ...cached, path: petPath || cached.path }, { fromCache: true });
        return true;
      }
    } catch (error) {
      console.warn("读取本地奇波缓存失败", error);
    }
  }
  const legacy = readLegacyPetCache();
  if (!legacy) return false;
  applyPetSnapshot({ ...legacy, path: petPath || legacy.path }, { fromCache: true });
  return true;
}

function showPetSourceUnavailable() {
  byId("pets-cards").replaceChildren(petNotice(
    "找不到上次的奇波数据",
    `文件已被移动或删除：${maskDataPath(petPath)}`,
    true,
  ));
  updatePetDetailVisibility(false);
  byId("pets-detail").replaceChildren(el("p", { cls: "placeholder", text: "重新选择数据文件后即可继续。" }));
  byId("pets-count").textContent = "未读取数据";
  byId("pets-source").textContent = `上次路径：${maskDataPath(petPath)}`;
}

function renderPetSource() {
  const host = byId("pets-source");
  const items = [
    el("span", { text: "数据文件：" }),
    el("code", { cls: "pets-path", text: maskDataPath(petPath) || "未选择" }),
  ];
  if (petModified) items.push(el("span", { text: ` · 更新于 ${formatPetTime(petModified)}` }));
  if (petSourceState === "cache") {
    items.push(el("span", { cls: "pets-source-warn", text: " · 文件不可用，当前显示上次缓存" }));
  } else if (petSourceState === "missing") {
    items.push(el("span", { cls: "pets-source-warn", text: " · 文件已丢失，保留上次载入的数据" }));
  } else if (petSourceState === "error") {
    items.push(el("span", { cls: "pets-source-warn", text: " · 读取失败，保留上次载入的数据" }));
  }
  items.push(el("span", {
    text: ` · ${petBoxes.length} 间小屋${petData?.box_limit ? `（每间上限 ${petData.box_limit}）` : ""}`,
  }));
  host.replaceChildren(...items);
}

function applyPetSnapshot(snapshot, { fromCache = false } = {}) {
  const data = snapshot?.data ?? {};
  petPath = snapshot?.path || petPath;
  petData = data;
  petModified = snapshot?.modified ?? 0;
  petSize = snapshot?.size ?? 0;
  petBoxes = Array.isArray(data.boxes) ? data.boxes : [];
  const sixNames = data.six_dim_names ?? {};
  const rankNames = data.comprehension_rank_names ?? {};
  const laborNames = data.labor_names ?? {};
  const geneNames = data.gene_names ?? {};
  const talentTable = data.home_talents ?? {};
  const skillTable = data.skill_info ?? {};
  const geneTable = data.gene_desc ?? {};
  const featureTable = data.feature_names ?? {};
  const buildTable = data.build_names ?? {};
  const heroNames = data.hero_names ?? {};
  const catchItemNames = data.catch_item_names ?? {};
  const skillElements = ["无", "火", "风", "地", "木", "冰", "水", "雷", "光", "暗"];
  const sixOrder = name => {
    const index = sixDimOrder.indexOf(name);
    return index < 0 ? 99 : index;
  };
  petRows = (data.pets ?? []).map((pet, index) => {
    const species = kiboById.get(String(pet.pet_id)) ?? null;
    const panel = pet.panel_attrs && typeof pet.panel_attrs === "object" ? pet.panel_attrs : null;
    const six = (pet.comprehension ?? []).map(item => ({
      attr: String(item.attr_id),
      name: sixNames[String(item.attr_id)] ?? `属性 #${item.attr_id}`,
      level: item.level ?? 0,
      init: item.init_level ?? 0,
      value: item.value ?? 0,
      grade: comprehensionGrade(item.level, rankNames),
      panel: panelValue(panel, item.attr_id),
    }));
    if (panel) {
      for (const [attr, value] of Object.entries(panel)) {
        if (six.some(item => item.attr === attr)) continue;
        const safe = Number(value) === 0 ? null : value;
        if (safe !== null) six.push({ attr, name: sixNames[attr] ?? `属性 #${attr}`, level: 0, init: 0, value: null, panel: safe });
      }
    }
    six.sort((a, b) => sixOrder(a.name) - sixOrder(b.name));
    const genes = (pet.genes ?? []).map(gene => {
      const meta = geneTable[String(gene.gene_id)] ?? {};
      return {
        name: geneNames[String(gene.gene_id)] ?? `词条 #${gene.gene_id}`,
        level: gene.gene_lv ?? 0,
        score: meta.score ?? null,
        rarity: meta.rarity ?? null,
      };
    });
    const heroId = snapshot?.heroIds?.[index] || (typeof pet.hero_id === "string" || Number.isSafeInteger(pet.hero_id) ? String(pet.hero_id) : "");
    const heroName = heroNames[heroId]?.name?.trim() || "";
    const catchItemName = catchItemNames[pet.catch_item]?.trim() || "";
    const mutation = pet.mutation_info;
    const mutations = (Array.isArray(mutation) ? mutation : [mutation])
      .filter(record => Number(record?.gene_id) > 0)
      .map(record => ({
        name: geneNames[String(record.gene_id)] ?? `词条 #${record.gene_id}`,
        slot: record.pos,
      }));
    const skills = (pet.skills ?? []).map(skill => {
      const info = skillTable[String(skill.skill_id)] ?? {};
      return {
        name: (info.name ?? "").trim(),
        level: skill.skill_lv ?? 0,
        slot: skill.skill_slot ?? 0,
        element: skillElements[(info.element ?? [])[0] ?? 0] ?? "",
      };
    }).filter(skill => skill.name).sort((a, b) => a.slot - b.slot);
    const feature = featureTable[String(pet.feature_id)]?.name ?? "";
    const gradeName = comprehensionGrade(pet.grade_rank, rankNames);
    const crownName = petCrownName(pet.pet_talent_id);
    const building = buildTable[String(pet.work_build_id)] ?? "";
    const talents = (pet.talent_ids ?? []).filter(id => Number(id) > 0)
      .map(id => resolvePetTalent(id, talentTable[String(id)]));
    const labor = (pet.labor_info ?? []).map(item => {
      const name = laborNames[String(item.laborId)] ?? `工种 #${item.laborId}`;
      return {
        id: Number(item.laborId), name, grade: item.laborGrade ?? 0,
        satiety: item.satiety_val ?? null,
        range: species?.labor.find(entry => entry.name === name),
      };
    });
    const search = [
      pet.name, pet.pet_id, species?.name, species?.number, `no.${species?.number}`,
      ...(species?.facets.种族 ?? []), pet.box_name,
      ...six.map(item => item.name), ...genes.map(gene => gene.name),
      ...talents.map(talent => talent.name), ...labor.map(item => item.name),
      ...skills.map(skill => skill.name), feature, building,
    ].join(" ").toLowerCase();
    return { pet, species, search, six, genes, heroId, heroName, catchItemName, mutations, talents, labor, skills, feature, gradeName, crownName, building };
  });
  if (typeof evaluateRelease === "function") {
    try {
      evaluateRelease(petRows, data);
    } catch (error) {
      console.error("放生评估失败", error);
    }
  }
  if (!petRows.length) releaseFilter = "";
  petUnique = new Set(petRows.map(row => row.pet.pet_id)).size;
  if (!petRows.some(row => row.pet.guid === selectedGuid)) selectedGuid = petRows[0]?.pet.guid ?? null;
  const eggs = Number(data.egg_count) || 0;
  byId("pets-count").textContent = `${petRows.length} 只 · ${petUnique} 种${eggs ? ` · 蛋 ${eggs} 枚` : ""}`;
  petSourceState = fromCache ? "cache" : "ok";
  renderPetSource();
  if (!fromCache) {
    // Go 侧 Load 已经把快照写到 LOCALAPPDATA，这里顺手清掉旧版遗留的 localStorage 大对象。
    try {
      localStorage.removeItem(petCacheKey);
    } catch {
      // 清理失败不影响使用。
    }
  }
  byId("pets-filter-open").disabled = petRows.length === 0;
  updatePetFilters();
  renderPets();
  applyPetCatalog(data);
  if (page === "catalog" && catalogSubview === "guides") {
    guidesDirty = false;
    renderHomesteadGuides();
  } else {
    guidesDirty = true;
  }
}

function updatePetFilters() {
  const box = byId("pets-box");
  const tier = releaseFilter;
  const counts = new Map();
  if (tier) {
    for (const row of petRows) {
      if (row.release?.tier !== tier) continue;
      const key = String(row.pet.box_index);
      counts.set(key, (counts.get(key) ?? 0) + 1);
    }
  }
  const scope = tier === "safe_release" ? "可放" : "含";
  const total = [...counts.values()].reduce((sum, value) => sum + value, 0);
  box.replaceChildren(houseOption("", "全部小屋", tier ? `${scope} ${total} 只` : ""),
    ...petBoxes.map(item => {
      const count = tier
        ? `${scope} ${counts.get(String(item.index)) ?? 0} 只`
        : `${item.count}/${item.limit}`;
      return houseOption(String(item.index), item.name, count);
    }));
  if (selectedPetBox === null || !Array.from(box.options).some(option => option.value === selectedPetBox)) {
    selectedPetBox = petBoxes.length ? String(petBoxes[0].index) : "";
  }
  box.value = selectedPetBox;
  syncSelectMenu(box);
  updateReleaseFilterUI();
}

function houseOption(value, label, count) {
  return el("option", {
    value, text: count ? `${label} · ${count}` : label,
    "data-label": label, "data-count": count,
  });
}

const selectMenus = new WeakMap();

function measureMenuWidth(filter, anchor) {
  const panel = filter.querySelector(".pets-multi-options");
  if (!panel) return anchor.width;
  // 让面板按内容撑开量一次，量完立刻还原，不留在元素上。
  // 用 offsetWidth 而不是 getBoundingClientRect：关闭态带 scale(.97) 的入场变换，
  // rect 会被缩到 97%，量出来总是偏窄。
  panel.style.setProperty("--menu-width", "max-content");
  let width = panel.offsetWidth;
  // 滚动容器的 max-content 对竖向滚动条算得不一定准，按实际溢出补齐，
  // 否则打开后会多出一条横向滚动条。
  panel.style.setProperty("--menu-width", `${width}px`);
  for (let pass = 0; pass < 3 && panel.scrollWidth > panel.clientWidth; pass++) {
    width += panel.scrollWidth - panel.clientWidth;
    panel.style.setProperty("--menu-width", `${width}px`);
  }
  panel.style.removeProperty("--menu-width");
  return Math.max(width, anchor.width);
}

function positionDropdown(filter, summary) {
  const edge = 8;
  const gap = 5;
  const viewport = byId("main-content");
  const bounds = viewport.getBoundingClientRect();
  const anchor = summary.getBoundingClientRect();
  const above = anchor.top - gap - bounds.top - edge;
  const below = bounds.bottom - anchor.bottom - gap - edge;
  const height = Math.min(280, innerHeight * .55);
  const opensUp = below < height && above > below;
  filter.dataset.opensUp = String(opensUp);
  filter.style.setProperty("--menu-height", `${Math.max(0, Math.min(height, opensUp ? above : below))}px`);
  // 宽度以最长的一项为准（计数、名字都会变，所以每次打开都重新量），
  // 但不会比触发按钮本身还窄。
  const width = Math.min(measureMenuWidth(filter, anchor), viewport.clientWidth - edge * 2);
  // 以触发按钮为中心展开，只有贴到窗口边缘时才被挤回可视区。
  const centered = anchor.left + (anchor.width - width) / 2;
  const left = Math.max(edge, Math.min(centered, viewport.clientWidth - edge - width));
  filter.style.setProperty("--menu-width", `${width}px`);
  filter.style.setProperty("--menu-offset", `${left - anchor.left}px`);
}

function setupDropdown(filter, summary, panel) {
  filter.setAttribute("name", "app-dropdown");
  summary.addEventListener("click", () => {
    if (!filter.open) positionDropdown(filter, summary);
  });
  filter.addEventListener("keydown", event => {
    if (event.key === "Escape" && filter.open) {
      event.preventDefault();
      filter.open = false;
      summary.focus();
    }
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      const options = Array.from(panel.querySelectorAll("button:not(:disabled), input:not(:disabled)"));
      if (!options.length) return;
      event.preventDefault();
      if (!filter.open) {
        positionDropdown(filter, summary);
        filter.open = true;
      }
      const current = options.indexOf(document.activeElement);
      const next = event.key === "ArrowDown"
        ? (current + 1) % options.length
        : (current > 0 ? current - 1 : options.length - 1);
      options[next].focus();
    }
  });
}

function setupSelectMenu(select) {
  const label = select.getAttribute("aria-label") ?? select.labels[0]?.textContent.trim() ?? "选择";
  const value = el("span", { cls: "pets-menu-value" });
  const summary = el("summary", { cls: "outline" }, [value]);
  const panel = el("div", { cls: "pets-multi-options", role: "group", "aria-label": label });
  const filter = el("details", { cls: `pets-multi-filter pets-select-filter ${select.className}`.trim() }, [summary, panel]);
  const isHouseMenu = select.id === "pets-box";
  panel.classList.toggle("pets-house-options", isHouseMenu);
  selectMenus.set(select, { filter, label, summary, panel, value });
  filter.hidden = select.hidden;
  select.after(filter);
  select.hidden = true;
  setupDropdown(filter, summary, panel);
  select.addEventListener("change", () => syncSelectMenu(select));
  panel.addEventListener("click", event => {
    const button = event.target.closest("button[data-value]");
    if (!button || button.disabled) return;
    filter.open = false;
    if (select.value !== button.dataset.value) {
      select.value = button.dataset.value;
      select.dispatchEvent(new Event("change", { bubbles: true }));
    }
    summary.focus();
  });
  syncSelectMenu(select);
}

function syncSelectMenu(select) {
  const menu = selectMenus.get(select);
  if (!menu) return;
  const { label, summary, panel, value } = menu;
  const current = select.selectedOptions[0]?.textContent ?? "";
  value.textContent = current;
  summary.title = current;
  summary.setAttribute("aria-label", current ? `${label}：${current}` : label);
  const focused = panel.contains(document.activeElement) ? document.activeElement.dataset.value : undefined;
  const options = Array.from(select.options, option => {
    const { label = option.textContent, count } = option.dataset;
    const button = el("button", {
      type: "button", cls: "pets-menu-option pets-select-option",
      "data-value": option.value, "aria-pressed": String(option.selected), title: option.textContent,
    }, [
      el("span", { cls: "pets-menu-label", text: label }),
      ...(count ? [el("span", { cls: "pets-menu-count", text: count })] : []),
    ]);
    button.disabled = option.disabled;
    return button;
  });
  const scrollTop = panel.scrollTop;
  panel.replaceChildren(...options);
  panel.scrollTop = scrollTop;
  if (focused !== undefined) {
    (options.find(option => option.dataset.value === focused && !option.disabled) ?? summary).focus({ preventScroll: true });
  }
}

function selectedPetOptions(id) {
  return Array.from(byId(id).querySelectorAll("input:checked"), input => input.value);
}

const petMultiMenus = new Map();

function setupPetMultiFilter(id, label, choices) {
  const filter = byId(id);
  const value = el("span", { cls: "pets-menu-value", text: `全部${label}` });
  const summary = el("summary", { cls: "outline", "aria-label": label }, [value]);
  const rows = choices.map(([key, name]) => el("label", { cls: "pets-menu-option" }, [
    el("input", { type: "checkbox", value: key }),
    el("span", { text: name }),
  ]));
  const clear = el("button", { type: "button", cls: "quiet", text: "清空选择" });
  const update = (render = true) => {
    const selected = selectedPetOptions(id);
    const text = selected.length ? choices.filter(([key]) => selected.includes(key)).map(([, name]) => name).join("、") : `全部${label}`;
    value.textContent = text;
    summary.title = text;
    summary.setAttribute("aria-label", `${label}：${text}`);
    filter.dataset.active = String(selected.length > 0);
    clear.disabled = selected.length === 0;
    if (render) renderPets(true);
  };
  // 静默重置：跳转定位时先清条件，最后统一渲染一次，避免每清一个筛选项就重绘。
  const reset = ({ render = true } = {}) => {
    const checked = filter.querySelectorAll("input:checked");
    if (!checked.length) return;
    for (const input of checked) input.checked = false;
    update(render);
  };
  petMultiMenus.set(id, { reset });
  clear.disabled = true;
  clear.addEventListener("click", () => {
    reset();
    summary.focus();
  });
  const panel = el("div", { cls: "pets-multi-options", role: "group", "aria-label": label }, [...rows, clear]);
  filter.replaceChildren(summary, panel);
  setupDropdown(filter, summary, panel);
  filter.addEventListener("change", () => update(true));
}

const releaseFilterOptions = [
  ["", "全部"],
  ["safe_release", "放心放生"],
  ["fodder_optional", "狗粮备选"],
  ["value_protect", "建议保留"],
  ["hard_protect", "硬保护"],
];

function setupPetReleaseFilter() {
  const filter = byId("pets-release");
  const dot = el("span", { cls: "release-dot", "data-tier": "", "aria-hidden": "true" });
  const label = el("span", { cls: "pets-menu-value", text: "放生评估" });
  const summary = el("summary", { cls: "outline", "aria-label": "放生评估" }, [dot, label]);
  summary.addEventListener("click", event => {
    if (!petRows.length) event.preventDefault();
  });
  const options = releaseFilterOptions.map(([tier, name]) => {
    const button = el("button", {
      type: "button", cls: "pets-menu-option", role: "option",
      "data-tier": tier, "aria-selected": "false",
    }, [
      el("span", { cls: "release-dot", "data-tier": tier, "aria-hidden": "true" }),
      el("span", { cls: "pets-menu-label", text: name }),
      el("span", { cls: "pets-menu-count", text: "" }),
    ]);
    button.addEventListener("click", () => {
      setReleaseFilter(tier);
      filter.open = false;
      summary.focus();
    });
    return button;
  });
  const panel = el("div", { cls: "pets-multi-options", role: "listbox", "aria-label": "放生评估" }, options);
  filter.replaceChildren(summary, panel);
  setupDropdown(filter, summary, panel);
  releaseFilterUI = { filter, summary, dot, label, options };
  updateReleaseFilterUI();
}

function setReleaseFilter(tier) {
  releaseFilter = tier;
  if (tier) selectedPetBox = "";
  updatePetFilters();
  renderPets(true);
}

function updateReleaseFilterUI() {
  const ui = releaseFilterUI;
  if (!ui) return;
  const counts = new Map();
  for (const row of petRows) {
    const tier = row.release?.tier;
    if (tier) counts.set(tier, (counts.get(tier) ?? 0) + 1);
  }
  const current = releaseFilterOptions.find(([tier]) => tier === releaseFilter);
  ui.dot.dataset.tier = releaseFilter;
  ui.dot.hidden = !releaseFilter;
  ui.label.textContent = releaseFilter
    ? `${current?.[1] ?? ""} (${counts.get(releaseFilter) ?? 0})`
    : "放生评估";
  ui.summary.title = releaseFilter ? `放生评估：${ui.label.textContent}` : "按放生建议筛选";
  for (const button of ui.options) {
    const tier = button.dataset.tier;
    const count = tier ? counts.get(tier) ?? 0 : petRows.length;
    button.querySelector(".pets-menu-count").textContent = `(${count})`;
    button.setAttribute("aria-selected", String(tier === releaseFilter));
  }
  ui.filter.dataset.disabled = String(petRows.length === 0);
  ui.filter.dataset.selected = String(Boolean(releaseFilter));
}

function renderPetHouseNavigation() {
  const index = petBoxes.findIndex(box => String(box.index) === selectedPetBox);
  const house = petBoxes[index];
  byId("pets-house-nav").hidden = !petBoxes.length;
  byId("pets-house-name").textContent = house?.name || (house ? `奇波小屋${house.index}号` : "全部小屋");
  byId("pets-house-position").textContent = house ? `${index + 1} / ${petBoxes.length}` : `${petBoxes.length} 间小屋`;
  const canSwitch = petBoxes.length > 1 || (petBoxes.length === 1 && !house);
  byId("pets-house-prev").disabled = !canSwitch;
  byId("pets-house-next").disabled = !canSwitch;
}

function selectPetBox(value, direction = 0) {
  if (selectedPetBox === value) return;
  const cards = byId("pets-cards");
  const list = cards.parentElement;
  const scrollTop = list.scrollTop;
  selectedPetBox = value;
  const box = byId("pets-box");
  box.value = value;
  syncSelectMenu(box);
  renderPets();
  if (scrollTop) list.scrollTop = 0;
  enterView(cards, { x: 18 * direction, opacity: .38, duration: motionSwap });
}

function stepPetBox(direction) {
  const count = petBoxes.length;
  if (!count) return;
  const index = petBoxes.findIndex(box => String(box.index) === selectedPetBox);
  const next = index < 0 ? (direction < 0 ? count - 1 : 0) : (index + direction + count) % count;
  selectPetBox(String(petBoxes[next].index), direction);
}

function initPetFilterForm() {
  for (const [host, name, label, choices] of [
    ["pets-high-filter", "high", "S 级及以上数量", [
      ["", "不限"],
      ...sixDimOrder.map((_, index) => [String(index + 1), `至少 ${index + 1} 项`]),
    ]],
    ["pets-special-mode-filter", "specialMode", "多选时", [["any", "满足任一"], ["all", "同时满足"]]],
  ]) {
    const labelId = `${host}-label`;
    const valueId = `${host}-value`;
    const options = choices.map(([value, text], index) => {
      const input = el("input", { type: "radio", name, value });
      input.defaultChecked = index === 0;
      return el("label", { cls: "option-row" }, [input, el("span", { text })]);
    });
    byId(host).replaceChildren(el("div", { cls: "filter-multi-field" }, [
      el("span", { id: labelId, text: label }),
      el("details", { cls: "filter-multi is-single", "data-field": name }, [
        el("summary", { cls: "outline", "aria-labelledby": `${labelId} ${valueId}` }, [
          el("span", { cls: "multi-value", id: valueId, text: choices[0][1] }),
        ]),
        el("div", { cls: "multi-options", role: "group", "aria-labelledby": labelId }, options),
      ]),
    ]));
  }
  byId("pets-rank-filters").replaceChildren(...sixDimOrder.map((name, index) => {
    const labelId = `pet-rank-label-${index}`;
    const valueId = `pet-rank-value-${index}`;
    return el("div", { cls: "filter-multi-field" }, [
      el("span", { id: labelId, text: `${name}评级` }),
      el("details", { cls: "filter-multi", "data-field": name }, [
        el("summary", { cls: "outline", "aria-labelledby": `${labelId} ${valueId}` }, [
          el("span", { cls: "multi-value", id: valueId, text: petMultiFields[name] }),
        ]),
        el("div", { cls: "multi-options", role: "group", "aria-labelledby": labelId }),
      ]),
    ]);
  }));
  for (const menu of byId("pets-filter-form").querySelectorAll(".filter-multi")) {
    menu.setAttribute("name", "pet-filter-menu");
  }
}

function updatePetFilterDependencies() {
  const form = byId("pets-filter-form");
  const hasLabor = form.querySelectorAll('input[name="labor"]:checked').length > 0;
  form.elements.laborScore.disabled = !hasLabor;
  if (!hasLabor) form.elements.laborScore.value = "";
  const hasTalent = form.querySelectorAll('input[name="talent"]:checked').length > 0;
  form.elements.talentLevel.disabled = !hasTalent;
  if (!hasTalent) form.elements.talentLevel.value = "";
}

function readPetFilters(form) {
  const data = new FormData(form);
  const filters = {};
  const multiple = new Set(Object.keys(petMultiFields));
  for (const [key, raw] of data.entries()) {
    if (key === "special" || key === "specialMode") continue;
    const value = String(raw).trim();
    if (value === "") continue;
    if (multiple.has(key)) (filters[key] ??= []).push(value);
    else filters[key] = value;
  }
  const special = data.getAll("special").map(String).filter(Boolean);
  if (special.length) {
    filters.special = special;
    if (data.get("specialMode") === "all") filters.specialMode = "all";
  }
  return filters;
}

function updateFilterMultiSummary(details) {
  const selected = [...details.querySelectorAll("input:checked")];
  details.querySelector(".multi-value").textContent = selected.length
    ? selected.map(input => input.nextElementSibling.textContent).join("、")
    : petMultiFields[details.dataset.field];
  details.dataset.active = String(selected.some(input => input.type === "checkbox" || !input.defaultChecked));
}

function fillFilterMulti(form, name, options) {
  const details = form.querySelector(`.filter-multi[data-field="${name}"]`);
  if (!details) return;
  const panel = details.querySelector(".multi-options");
  const selected = Array.isArray(petFilters[name]) ? petFilters[name] : [];
  const rows = options.map(option => {
    const input = el("input", { type: "checkbox", name, value: option });
    input.checked = selected.includes(option);
    return el("label", { cls: "option-row" }, [input, el("span", { text: option })]);
  });
  const clear = el("button", { type: "button", cls: "quiet multi-clear", text: "清空选择" });
  clear.addEventListener("click", () => {
    for (const input of panel.querySelectorAll("input:checked")) input.checked = false;
    updateFilterMultiSummary(details);
    updatePetFilterDependencies();
  });
  panel.replaceChildren(
    ...(rows.length ? rows : [el("p", { cls: "multi-empty", text: "暂无可选项" })]),
    ...(rows.length ? [clear] : []),
  );
  updateFilterMultiSummary(details);
  details.open = false;
}

function openPetFilters() {
  const form = byId("pets-filter-form");
  form.reset();
  const values = {
    labor: [...new Set([...petRows.flatMap(row => row.labor.map(item => item.name)), ...(petFilters.labor ?? [])])].sort(compareText.compare),
    talent: [...new Set([...petRows.flatMap(row => row.talents.map(item => item.name)), ...(petFilters.talent ?? [])])].sort(compareText.compare),
    mount: [...new Set([...rows.flatMap(row => row.facets.骑乘类型 ?? []), ...(petFilters.mount ?? [])])].sort(compareText.compare),
  };
  const rankChoices = [...comprehensionRanks].reverse();
  for (const name of sixDimOrder) values[name] = rankChoices;
  for (const [name, options] of Object.entries(values)) fillFilterMulti(form, name, options);
  for (const field of form.elements) {
    if (!field.name || petMultiFields[field.name]) continue;
    if (field.type === "checkbox") field.checked = petFilters.special?.includes(field.value) ?? false;
    else if (field.type === "radio") {
      const value = petFilters[field.name];
      field.checked = value == null ? field.defaultChecked : field.value === value;
    }
    else if (petFilters[field.name] != null) field.value = petFilters[field.name];
  }
  for (const menu of form.querySelectorAll(".is-single")) updateFilterMultiSummary(menu);
  updatePetFilterDependencies();
  updateSpecialHint();
  openDialog(byId("pets-filter-dialog"));
}

// 星彩与异色互斥，同时满足时按二选一处理；勾了这两个就提示一下，免得以为是 bug。
function updateSpecialHint() {
  const form = byId("pets-filter-form");
  const hint = byId("pets-special-hint");
  if (!form || !hint) return;
  const picked = new Set([...form.querySelectorAll('input[name="special"]:checked')].map(input => input.value));
  const mode = form.elements.namedItem("specialMode")?.value ?? "any";
  hint.hidden = !(picked.has("星彩") && picked.has("异色") && mode === "all");
}

// 清空「个体筛选」表单本身。reset() 不会触发 change，多选摘要、依赖项和互斥提示都要手动同步一次。
function clearPetFilterForm(form) {
  form.reset();
  for (const details of form.querySelectorAll(".filter-multi")) {
    updateFilterMultiSummary(details);
    details.open = false;
  }
  updatePetFilterDependencies();
  updateSpecialHint();
}

function applyPetFilters(filters, { render = true } = {}) {
  petFilters = filters;
  const chips = [];
  const chip = (keys, text) => {
    const button = el("button", { type: "button", cls: "outline", text: `${text} ×`, "aria-label": `移除筛选 ${text}` });
    button.addEventListener("click", () => {
      const remaining = { ...petFilters };
      for (const key of keys) delete remaining[key];
      applyPetFilters(remaining);
      (byId("pets-filter-chips").firstElementChild ?? byId("pets-filter-open")).focus();
    });
    chips.push(button);
  };
  if (filters.high) chip(["high"], `至少 ${filters.high} 项 S+`);
  if (filters.favor) chip(["favor"], `好感 ≥ Lv.${filters.favor}`);
  for (const name of sixDimOrder) {
    if (filters[name]?.length) chip([name], `${name} ${filters[name].join("、")}`);
  }
  if (filters.labor?.length) chip(["labor", "laborScore"], `${filters.labor.join("、")}${filters.laborScore ? ` ≥ ${filters.laborScore}` : ""}`);
  if (filters.talent?.length) chip(["talent", "talentLevel"], `${filters.talent.join("、")}${filters.talentLevel ? ` ≥ Lv.${filters.talentLevel}` : ""}`);
  if (filters.mount?.length) chip(["mount"], filters.mount.join("、"));
  if (filters.speed) chip(["speed"], `骑乘速度 ≥ ${filters.speed}`);
  if (filters.special?.length) {
    const variant = filters.special.filter(kind => kind === "星彩" || kind === "异色");
    const others = filters.special.filter(kind => kind !== "星彩" && kind !== "异色");
    const parts = [...(variant.length ? [variant.join("/")] : []), ...others];
    chip(["special", "specialMode"], parts.join(filters.specialMode === "all" ? " 且 " : " 或 "));
  }
  const host = byId("pets-filter-chips");
  const openButton = byId("pets-filter-open");
  openButton.textContent = chips.length ? `筛选 (${chips.length})` : "筛选";
  openButton.dataset.active = String(chips.length > 0);
  if (chips.length > 1) {
    const clearAll = el("button", { type: "button", cls: "quiet", text: "清空全部" });
    clearAll.addEventListener("click", () => {
      applyPetFilters({});
      openButton.focus();
    });
    chips.push(clearAll);
  }
  host.replaceChildren(...chips);
  host.hidden = chips.length === 0;
  const sort = byId("pets-sort");
  const laborCount = Array.isArray(filters.labor) ? filters.labor.length : 0;
  sort.querySelector('[value="labor"]').disabled = laborCount !== 1;
  if (laborCount !== 1 && sort.value === "labor") sort.value = "box";
  syncSelectMenu(sort);
  if (render) renderPets(true);
}

function petLaborScore(row, labor) {
  return row.labor.find(item => item.name === labor)?.grade;
}

function matchesPetFilters(row, filters) {
  const { pet, species, six, talents } = row;
  const gradeOrder = comprehensionRanks;
  const hasMinimum = (value, minimum) => !minimum || (value != null && Number(value) >= Number(minimum));
  const sCount = six.filter(item => gradeOrder.indexOf(item.grade) >= gradeOrder.indexOf("S")).length;
  if (!hasMinimum(sCount, filters.high) || !hasMinimum(pet.favor_lv, filters.favor)) return false;
  if (!sixDimOrder.every(name => !filters[name]?.length ||
    filters[name].includes(six.find(item => item.name === name)?.grade))) return false;
  if (filters.labor?.length) {
    const minimum = Number(filters.laborScore) || 0;
    const scores = filters.labor.map(name => petLaborScore(row, name)).filter(value => value != null);
    if (!scores.some(value => value >= minimum)) return false;
  }
  if (filters.talent?.length) {
    const minimum = Number(filters.talentLevel) || 0;
    if (!filters.talent.some(name => talents.some(item => item.name === name && item.level >= minimum))) return false;
  }
  if (filters.mount?.length && !filters.mount.some(name => species?.facets.骑乘类型.includes(name))) return false;
  if (!hasMinimum(pet.mount_speed, filters.speed)) return false;
  if (!filters.special?.length) return true;
  const kinds = petSpecialKinds(pet);
  const variant = filters.special.filter(kind => kind === "星彩" || kind === "异色");
  const others = filters.special.filter(kind => kind !== "星彩" && kind !== "异色");
  if (filters.specialMode !== "all") return filters.special.some(kind => kinds[kind]);
  // 星彩与异色互斥，同时勾选时按「二选一」处理，否则永远筛不出结果。
  const variantOK = !variant.length || variant.some(kind => kinds[kind]);
  return variantOK && others.every(kind => kinds[kind]);
}

function renderPets(animate = false) {
  if (!petRows.length) return;
  renderPetHouseNavigation();
  const terms = byId("pets-query").value.trim().toLowerCase().split(/\s+/).filter(Boolean);
  const elements = selectedPetOptions("pets-element");
  const box = byId("pets-box").value;
  const assignments = selectedPetOptions("pets-assignment");
  const sort = byId("pets-sort").value;
  const release = releaseFilter;
  const found = petRows.filter(row =>
    terms.every(term => row.search.includes(term)) &&
    (!elements.length || elements.some(element => row.species?.facets.元素.includes(element))) &&
    (!box || String(row.pet.box_index) === box) &&
    (!release || row.release?.tier === release) &&
    matchesPetAssignment(row, assignments) &&
    matchesPetFilters(row, petFilters));
  switch (sort) {
    case "grade":
      found.sort((a, b) => b.pet.grade - a.pet.grade || b.pet.lv - a.pet.lv);
      break;
    case "level":
      found.sort((a, b) => b.pet.lv - a.pet.lv || b.pet.grade - a.pet.grade);
      break;
    case "favor":
      found.sort((a, b) => (b.pet.favor_lv ?? -1) - (a.pet.favor_lv ?? -1) ||
        (b.pet.favor_val ?? -1) - (a.pet.favor_val ?? -1));
      break;
    case "speed":
      found.sort((a, b) => (b.pet.mount_speed ?? -1) - (a.pet.mount_speed ?? -1));
      break;
    case "labor": {
      const labor = petFilters.labor?.[0];
      found.sort((a, b) => (petLaborScore(b, labor) ?? -1) - (petLaborScore(a, labor) ?? -1));
      break;
    }
    case "number":
      found.sort((a, b) => compareNumber.compare(a.species?.number ?? "", b.species?.number ?? "") ||
        compareText.compare(a.pet.name, b.pet.name));
      break;
    default:
      found.sort((a, b) => a.pet.box_index - b.pet.box_index || a.pet.box_slot - b.pet.box_slot ||
        compareText.compare(a.pet.name, b.pet.name));
  }
  if (!found.some(row => row.pet.guid === selectedGuid)) selectedGuid = found[0]?.pet.guid ?? null;
  const filtered = Boolean(terms.length || elements.length || assignments.length || release || Object.keys(petFilters).length);
  const speciesCount = new Set(found.map(row => row.pet.pet_id)).size;
  byId("pets-count").textContent = `${filtered ? "筛选结果共 " : ""}${found.length} 只 · ${speciesCount} 种`;
  const emptyHint = box
    ? "可以切换小屋，或调整搜索和筛选。"
    : "换个关键词，或调整筛选条件。";
  byId("pets-cards").replaceChildren(...(found.length
    ? found.map(renderPetCard)
    : [petNotice("没有符合条件的奇波", emptyHint)]));
  renderPetDetail(found.find(row => row.pet.guid === selectedGuid) ?? null);
  syncCardPlayback();
  if (petsTab === "star") renderStarGaps();
  // 筛选/排序后给一次轻淡入（跟图鉴结果区同一套），避免列表"啪"地换掉；
  // 输入框逐字搜索不触发，否则一边打字一边淡会闪。
  if (animate === true) enterView(byId("pets-cards"), { y: 10, opacity: .48, duration: 260 });
}

const petsTabKey = "kibobox.pets-tab";

function loadPetsTab() {
  try {
    return localStorage.getItem(petsTabKey) === "star" ? "star" : "warehouse";
  } catch {
    return "warehouse";
  }
}

function setPetsTab(name) {
  const previous = petsTab;
  petsTab = name === "star" ? "star" : "warehouse";
  try {
    localStorage.setItem(petsTabKey, petsTab);
  } catch {
    // The view still switches without browser storage.
  }
  const starPanel = byId("pets-star-panel");
  const layout = byId("pets-layout");
  const oldPanel = previous === "star" ? starPanel : layout;
  const nextPanel = petsTab === "star" ? starPanel : layout;
  for (const button of byId("pets-tabs").querySelectorAll("[data-pets-tab]")) {
    button.setAttribute("aria-pressed", String(button.dataset.petsTab === petsTab));
  }
  syncTabIndicator(byId("pets-tabs"));
  if (petsTab === "star") {
    stopAllPetIcons();
    renderStarGaps();
  }
  const applyTab = () => {
    byId("view-pets").dataset.petsTab = petsTab;
    starPanel.hidden = petsTab !== "star";
    if (petsTab === "warehouse") syncCardPlayback();
  };
  if (page === "pets" && previous !== petsTab) {
    const nav = byId("pets-tabs");
    const direction = tabMotionDirection(
      nav.querySelector(`[data-pets-tab="${previous}"]`),
      nav.querySelector(`[data-pets-tab="${petsTab}"]`),
      petsTab === "star" ? -1 : 1,
    );
    swapSurfaces(oldPanel, nextPanel, applyTab, {
      name: "inner-page",
      direction,
      enter: { x: innerTravel() * direction, opacity: 1, duration: 360, easing: innerEase },
    });
  } else {
    applyTab();
  }
}

// 星结补漏以图鉴全量为准：没有 pet_catalog 记录的物种按 0 次算。
function starGapList() {
  return rows
    .map(row => {
      const count = Math.min(5, Number(starCounts.get(String(row.id)) ?? 0));
      return { row, count, diff: 5 - count };
    })
    .filter(item => item.diff > 0);
}

function renderStarRow({ row, count, diff }) {
  const button = el("button", { type: "button", cls: "pets-star-row" }, [
    artwork(row, { decorative: true, lazy: true }),
    el("span", { cls: "pets-star-no", text: row.number || "—" }),
    el("span", { cls: "pets-star-name", text: row.name }),
    el("span", { cls: "pets-star-progress", text: `${count}/5` }),
    el("span", { cls: "pets-star-diff", text: `差 ${diff}` }),
  ]);
  button.addEventListener("click", () => showDetails(row));
  return button;
}

function renderStarGaps() {
  const groupsHost = byId("pets-star-groups");
  const summary = byId("pets-star-summary");
  if (!groupsHost || !summary) return;

  if (!rows.length) {
    summary.textContent = "图鉴数据尚未载入。";
    groupsHost.replaceChildren();
    return;
  }
  if (!catalogStatusReady || !catalogScopeAvailable) {
    summary.textContent = "";
    groupsHost.replaceChildren(petNotice(
      "还没有星结记录",
      "导入含图鉴记录的数据文件后，这里会按物种列出还差几只。",
      true,
    ));
    return;
  }

  const sort = byId("pets-star-sort").value;
  const onlyOne = byId("pets-star-only-one").checked;
  const byNumber = (a, b) => String(a.row.number ?? "").localeCompare(String(b.row.number ?? ""), "zh-CN", { numeric: true });
  const all = starGapList().sort((a, b) => (sort === "name"
    ? String(a.row.name ?? "").localeCompare(String(b.row.name ?? ""), "zh-CN")
    : byNumber(a, b)));

  const buckets = [
    { title: "差 1 只", open: true, items: all.filter(item => item.diff === 1) },
    { title: "差 2–4 只", open: true, items: all.filter(item => item.diff >= 2 && item.diff <= 4) },
    { title: "差 5 只（还没星结过）", open: false, items: all.filter(item => item.diff === 5) },
  ].filter(bucket => bucket.items.length && (!onlyOne || bucket.items.every(item => item.diff === 1)));

  // 摘要跟随筛选，勾选「只看差 1 只」后不该还显示总数。
  const shown = buckets.reduce((acc, bucket) => ({
    count: acc.count + bucket.items.length,
    gap: acc.gap + bucket.items.reduce((sum, item) => sum + item.diff, 0),
  }), { count: 0, gap: 0 });

  summary.replaceChildren(
    el("strong", { text: String(shown.count) }),
    document.createTextNode(" 个物种未满 · 共差 "),
    el("strong", { text: String(shown.gap) }),
    document.createTextNode(" 次星结"),
  );

  if (!buckets.length) {
    groupsHost.replaceChildren(el("p", {
      cls: "pets-star-empty",
      text: onlyOne ? "没有只差 1 只的物种。" : "所有物种都已星结满 5 次。",
    }));
    return;
  }

  groupsHost.replaceChildren(...buckets.map(bucket => {
    const details = el("details", { cls: "pets-star-group" });
    if (bucket.open) details.open = true;
    const head = el("summary", {}, [
      el("span", { text: bucket.title }),
      el("span", { cls: "muted", text: `${bucket.items.length} 个物种` }),
    ]);
    head.addEventListener("click", animatePetSection);
    details.append(head, el("div", { cls: "pets-star-body" }, bucket.items.map(renderStarRow)));
    return details;
  }));
}

function comprehensionGrade(level, rankNames) {
  if (comprehensionRanks.includes(level)) return level;
  const name = rankNames[level];
  if (comprehensionRanks.includes(name)) return name;
  const index = Number(level) - 1;
  return Number.isInteger(index) ? comprehensionRanks[index] ?? "" : "";
}

function resolvePetTalent(id, talent) {
  const name = String(talent?.name ?? "").trim();
  if (name && name !== "0") {
    return { id: Number(id), name, level: talent.level ?? 0, desc: String(talent.desc ?? ""), laborId: petTalentLaborId(id) };
  }
  if (String(id) === "50010220") {
    return { name: "促进孵化", level: 2, desc: "所有奇波蛋孵化时间-1350秒。" };
  }
  return { name: `天赋 #${id}`, level: 0, desc: "" };
}

function petRanchLabel(role) {
  return { harvest: "牧场采集", product: "牧场产出" }[role] ?? "牧场";
}

function petRanchLocation(pet) {
  return [
    petRanchLabel(pet.ranch_role),
    `区块 ${pet.ranch_block_id}`,
    Number(pet.ranch_slot) > 0 ? `${pet.ranch_slot} 号位` : "",
  ].filter(Boolean).join(" · ");
}

function petAssignment(row) {
  const { pet, building } = row;
  if (Number(pet.ranch_block_id) > 0) {
    return { kind: "ranch", label: petRanchLabel(pet.ranch_role), location: petRanchLocation(pet) };
  }
  if (!pet.work_build_guid && !pet.work_build_id && !pet.in_home_hub) return null;
  if (building?.includes("牧场")) return { kind: "ranch", label: "牧场" };
  // 家园同时包含劳作与牧场，这里只表示「在劳作建筑 / 家园里」，所以标劳作而不是家园。
  return { kind: "home", label: "劳作" };
}

function matchesPetAssignment(row, selected) {
  if (!selected.length) return true;
  const kind = petAssignment(row)?.kind ?? "unassigned";
  if (selected.includes(kind)) return true;
  const { pet } = row;
  return selected.includes("home-idle") && kind === "home" && pet.in_home_hub === true &&
    ![pet.work_build_guid, pet.work_build_id, pet.work_block_id, pet.show_build_guid].some(id => Number(id) > 0);
}

function renderPetCard(row) {
  const { pet, species } = row;
  const assignment = petAssignment(row);
  const houseName = pet.box_name?.trim() || (Number(pet.box_index) > 0 ? `奇波小屋${pet.box_index}号` : "");
  const houseLabel = houseName.replace(/^奇波小屋\s*(\d+)\s*号?$/, "$1号");
  const tags = petFlags(pet).filter(flag => flag !== "锁定");
  const tier = row.release?.tier ?? "";
  const tierInfo = typeof releaseTiers === "object" ? releaseTiers[tier] ?? null : null;
  const releaseMode = Boolean(releaseFilter);
  const dimmed = releaseMode && (tier === "hard_protect" || tier === "value_protect");
  const card = el("button", {
    type: "button", cls: `pet-card${dimmed ? " is-protected" : ""}`, "aria-pressed": String(pet.guid === selectedGuid),
    "data-element": species?.facets.元素[0] ?? "",
    title: `${pet.name} · ${pet.box_name || "未放入小屋"}${pet.box_slot ? ` ${pet.box_slot} 号位` : ""}`,
  }, [
    ...(tierInfo?.badge ? [el("span", {
      cls: `pet-release-badge ${tierInfo.cls}`, title: tierInfo.label, text: tierInfo.badge,
    })] : []),
    el("span", { cls: "pet-portrait" }, [petArt(pet)]),
    ...(!selectedPetBox && houseLabel ? [el("span", {
      cls: "pet-house-badge", title: houseName, text: houseLabel,
    })] : []),
    ...(assignment ? [el("span", {
      cls: "pet-assignment", "data-assignment": assignment.kind,
      title: assignment.location || row.building || "派驻建筑未知", text: assignment.label,
    })] : []),
    el("span", { cls: "pet-name-row" }, [
      el("strong", { cls: "pet-name", text: pet.name, title: pet.name }),
      ...(pet.is_lock ? [el("span", {
        cls: "pet-lock", role: "img", "aria-label": "已锁定", title: "已锁定",
      })] : []),
    ]),
    el("span", { cls: "pet-meta", text: `Lv. ${pet.lv} · ${species ? `No. ${species.number}` : `ID ${pet.pet_id}`}` }),
    el("span", { cls: "pet-rating" }, [
      el("b", { cls: "pet-grade" }, [
        ...(row.gradeName ? [el("span", { cls: "pet-letter", "data-grade": row.gradeName, text: row.gradeName })] : []),
        el("span", { text: pet.grade ? pet.grade.toLocaleString("zh-CN") : "—" }),
      ]),
    ]),
    el("span", { cls: "pet-tags" }, [
      ...(pet.rank ? [el("span", { cls: "pet-rank", "data-rank": String(pet.rank), text: `${pet.rank} 阶` })] : []),
      ...tags.map(flag => el("span", { cls: "pet-flag", text: flag })),
    ]),
  ]);
  card.addEventListener("click", () => {
    selectedGuid = pet.guid;
    for (const other of byId("pets-cards").querySelectorAll(".pet-card")) {
      other.setAttribute("aria-pressed", String(other === card));
    }
    const changed = byId("pets-detail").dataset.petGuid !== String(pet.guid);
    renderPetDetail(row);
    syncCardPlayback();
    if (changed && !petDetailCollapsed) enterView(byId("pets-detail"), { y: 6, opacity: .75, duration: motionSwap });
    if (!petDetailCollapsed && matchMedia("(max-width: 790px)").matches) {
      byId("pets-detail").scrollIntoView({ behavior: "smooth", block: "start" });
    }
  });
  return card;
}

function loadPetDetailCollapsed() {
  try {
    const saved = localStorage.getItem(petDetailCollapsedKey);
    if (saved === "0") return false;
    if (saved === "1") return true;
  } catch {
    // Fall back to default collapsed state.
  }
  return true;
}

function defaultPetDetailSections() {
  return Object.fromEntries(petDetailSectionDefs.map(([key, , open]) => [key, open]));
}

function loadPetDetailSections() {
  const defaults = defaultPetDetailSections();
  try {
    const saved = JSON.parse(localStorage.getItem(petDetailSectionsKey) ?? "null");
    if (saved && typeof saved === "object") {
      for (const [key] of petDetailSectionDefs) {
        if (typeof saved[key] === "boolean") defaults[key] = saved[key];
      }
    }
  } catch {
    // Fall back to defaults.
  }
  return defaults;
}

function openPetSettings() {
  const form = byId("pets-settings-form");
  form.elements.namedItem("detailDefault").value = petDetailDefaultCollapsed ? "collapsed" : "expanded";
  const host = byId("pets-settings-sections");
  host.replaceChildren(...petDetailSectionDefs.map(([key, label]) => {
    const checkbox = el("input", { cls: "settings-switch", type: "checkbox", role: "switch", name: key });
    checkbox.checked = Boolean(petDetailSections[key]);
    return el("label", { cls: "settings-row" }, [el("span", { cls: "settings-label", text: label }), checkbox]);
  }));
  fillReleaseSettings(form);
  const dialog = byId("pets-settings-dialog");
  dialog.dispatchEvent(new Event("settings-open"));
  openDialog(dialog);
}

function maskDataPath(path) {
  if (!path) return "";
  const text = String(path);
  const marker = "\\state\\home.inventory\\";
  const index = text.toLowerCase().indexOf(marker);
  if (index < 0) return text;
  const tail = text.slice(index + marker.length);
  const parts = tail.split(/[\\/]/);
  // UID 目录只用于内部读写，界面上统一显示成“账号目录”。
  if (parts.length > 1 && parts[0].toLowerCase() !== "data.json") {
    parts[0] = "账号目录";
    return text.slice(0, index + marker.length) + parts.join("\\");
  }
  return text;
}
window.kogyokuMaskPath = maskDataPath;

function renderDataPathLabel() {
  const value = byId("app-data-path");
  if (!value) return;
  const shown = maskDataPath(petPath);
  value.textContent = shown || "未连接游戏数据（可离线使用）";
  value.title = shown || "启动时会自动检测 AzurLua 导出的 data.json，也可以手动选择";
}

let dataSourceStatus = null;

function dataSourceCall(method) {
  if (!window.mygo?.call) return Promise.reject(new Error("桌面接口不可用"));
  return window.mygo.call(`DataSourceService.${method}`);
}

function renderDataSourceStatus(status) {
  if (!status) return;
  dataSourceStatus = status;
  const state = status.state || "unreadable";
  const labels = {
    ready: "已连接",
    "no-loader": "未检测到 AzurLua",
    "no-mod": "未安装 home.inventory",
    "mod-disabled": "mod 未启用",
    "no-export": "等待首次导出",
    unreadable: "数据不可读",
  };
  const pieces = [labels[state] || "未连接"];
  if ((state === "ready" || state === "mod-disabled") && status.playerName) {
    pieces.push(status.playerName);
  }
  if ((state === "ready" || state === "mod-disabled") && status.exportedText) {
    pieces.push(`导出于 ${status.exportedText}`);
  }
  if ((state === "ready" || state === "mod-disabled") && status.itemCount > 0) {
    pieces.push(`${status.itemCount} 种物品`);
  }
  const summary = byId("app-data-status");
  if (summary) {
    summary.textContent = pieces.join(" · ");
    summary.dataset.state = state;
  }

  const detail = byId("app-data-detail");
  if (detail) {
    detail.textContent = status.message || "";
    detail.dataset.state = state;
  }

  const openRow = byId("app-data-open-row");
  const target = status.modRoot || status.loaderRoot || "";
  if (openRow) openRow.hidden = !target;
  const modPath = byId("app-data-mod-path");
  if (modPath) {
    modPath.textContent = target;
    modPath.title = target;
  }

  if (status.path) {
    petPath = status.path;
    renderDataPathLabel();
  }
}

async function probeDataSource() {
  if (!hasPetBridge()) return null;
  const button = byId("app-data-retry");
  if (button) button.disabled = true;
  try {
    const previousPath = petPath;
    const status = await dataSourceCall("Probe");
    renderDataSourceStatus(status);
    if (status?.path) {
      petPath = status.path;
      renderDataPathLabel();
      if (status.path !== previousPath) {
        window.dispatchEvent(new CustomEvent("kogyoku:data-path", { detail: status.path }));
      }
    } else if (status) {
      // 上次选的路径已失效、也没自动找到新文件：不要再把旧路径当“已连接”显示。
      petPath = "";
      renderDataPathLabel();
    }
    return status;
  } catch (error) {
    renderDataSourceStatus({
      state: "unreadable",
      message: `检测数据源失败：${maskDataPath(String(error?.message ?? error))}`,
    });
    return null;
  } finally {
    if (button) button.disabled = false;
  }
}

async function openModFolder() {
  try {
    await dataSourceCall("OpenModFolder");
  } catch (error) {
    byId("app-data-detail").textContent = String(error?.message ?? error);
  }
}

// 仓库页不会初始化奇波数据，打开设置时直接问 Go 侧要当前路径。
async function syncDataPathLabel() {
  try {
    const stat = await petCall("Current");
    if (stat?.path) petPath = stat.path;
  } catch {}
  renderDataPathLabel();
}

function fillReleaseSettings(form, config) {
  if (typeof loadReleaseConfig !== "function") return;
  form.dataset.exemptBoxes = config ? "reset" : "unchanged";
  config = config ?? loadReleaseConfig();
  byId("release-rule-summary").textContent = releaseConfigSummary(config, petData?.comprehension_rank_names ?? {});
  for (const name of ["minGradeRank", "laborTopN", "matchedTalentLaborTopN"]) {
    const input = form.elements.namedItem(name);
    if (input) input.value = String(config[name]);
  }
  form.elements.minMountSpeedPercent.value = config.minMountSpeedCoeff / 100;
  for (const name of ["protectStarters", "protectSSDim", "protectDoubleS", "protectFastestPerMount", "keepOnePerSpecies"]) {
    const input = form.elements.namedItem(name);
    if (input) input.checked = Boolean(config[name]);
  }
  renderReleaseExemptBoxes(config);
  releaseWhitelistDraft = new Set((config.whitelistSpeciesIds ?? []).map(Number));
  byId("release-species-query").value = "";
  renderReleaseWhitelist();
  renderReleaseSpeciesResults();
}

function renderReleaseExemptBoxes(config, draft = new Map()) {
  byId("release-exempt-boxes").replaceChildren(...petBoxes.map(item => {
    const checkbox = el("input", { cls: "settings-switch", type: "checkbox", role: "switch", name: "exemptBox", value: item.name });
    checkbox.checked = draft.get(item.name) ?? releaseBoxExempt(item.name, config);
    return el("label", { cls: "settings-row" }, [
      el("span", { cls: "settings-label", text: `${item.name}（${item.count} 只）` }), checkbox,
    ]);
  }));
  byId("release-exempt-empty").hidden = Boolean(petBoxes.length);
}

function renderReleaseWhitelist() {
  const host = byId("release-whitelist");
  if (!releaseWhitelistDraft.size) {
    host.replaceChildren(el("p", { cls: "pet-hint", text: "暂无自选保护物种" }));
    return;
  }
  host.replaceChildren(...Array.from(releaseWhitelistDraft, id => {
    const label = kiboById.get(String(id))?.name ??
      petRows.find(row => Number(row.pet.pet_id) === id)?.pet.name ?? `物种 ${id}`;
    const button = el("button", { type: "button", "aria-label": `移出 ${label}`, text: "×" });
    button.addEventListener("click", () => {
      releaseWhitelistDraft.delete(id);
      renderReleaseWhitelist();
      renderReleaseSpeciesResults();
      byId("release-species-query").focus();
    });
    return el("span", { cls: "release-whitelist-chip" }, [el("span", { text: label }), button]);
  }));
}

function renderReleaseSpeciesResults() {
  const search = byId("release-species-query");
  const host = byId("release-species-results");
  const query = search.value.trim().toLowerCase().replace(/^no\.?\s*/i, "");
  host.hidden = !query;
  if (!query) {
    host.replaceChildren();
    return;
  }
  const speciesById = new Map(kiboById);
  for (const { pet } of petRows) {
    const id = String(pet.pet_id);
    if (!speciesById.has(id)) speciesById.set(id, { id, name: pet.name || `物种 ${id}` });
  }
  const matches = Array.from(speciesById.values()).filter(species =>
    species.name.toLowerCase().includes(query) ||
    String(species.number ?? "").toLowerCase().includes(query) ||
    String(species.id) === query);
  host.replaceChildren(...matches.map(species => {
    const id = Number(species.id);
    const protectedSpecies = releaseWhitelistDraft.has(id);
    const button = el("button", { type: "button", cls: "pets-menu-option" }, [
      el("span", { cls: "pets-menu-label", text: species.name }),
      el("span", { cls: "pets-menu-count", text: protectedSpecies ? "已保护" : species.number ? `No. ${species.number}` : String(id) }),
    ]);
    button.disabled = protectedSpecies;
    button.addEventListener("click", () => {
      releaseWhitelistDraft.add(id);
      search.value = "";
      renderReleaseWhitelist();
      renderReleaseSpeciesResults();
      search.focus();
    });
    return button;
  }));
  if (!matches.length) host.append(el("p", { cls: "pet-hint", text: "没有匹配的物种" }));
}

function animatePetSection(event) {
  const section = event.currentTarget.parentElement;
  const body = section.querySelector(".pet-section-body, .pets-star-body");
  if (!body || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  event.preventDefault();
  const currentHeight = section.open ? body.getBoundingClientRect().height : 0;
  const opening = !section.open || section.classList.contains("is-collapsing");
  entrances.get(body)?.cancel();
  section.open = true;
  section.classList.toggle("is-collapsing", !opening);
  const fullHeight = body.getBoundingClientRect().height;
  const targetHeight = opening ? fullHeight : 0;
  // 高度差越大走得越久：几行的分组 190ms 刚好，上千像素的分组用 190ms 就成了"啪"地弹开。
  const duration = Math.min(420, Math.max(motionSwap, Math.round(Math.abs(targetHeight - currentHeight) * .3)));
  const animation = body.animate(
    [{ height: `${currentHeight}px`, overflow: "hidden" }, { height: `${targetHeight}px`, overflow: "hidden" }],
    { duration, easing: motionEase, fill: "both" },
  );
  entrances.set(body, animation);
  animation.finished.then(() => {
    section.open = opening;
    section.classList.remove("is-collapsing");
    animation.cancel();
  }, () => {});
}

function renderPetDetail(row, { resetSections = false } = {}) {
  const host = byId("pets-detail");
  updatePetDetailVisibility(petRows.length > 0);
  if (!row) {
    host.replaceChildren(el("p", { cls: "placeholder", text: "选择一只奇波查看个体资料。" }));
    return;
  }
  const { pet, species } = row;
  host.dataset.petGuid = String(pet.guid);
  const previousSections = resetSections
    ? new Map()
    : new Map(Array.from(host.querySelectorAll("details[data-section]"),
      section => [section.dataset.section, section.open && !section.classList.contains("is-collapsing")]));
  const collapsible = (key, title, content) => {
    const summary = el("summary", { text: title });
    summary.addEventListener("click", animatePetSection);
    return el("details", {
      cls: "pet-section pet-collapsible", "data-section": key,
      ...((previousSections.get(key) ?? Boolean(petDetailSections[key])) ? { open: "" } : {}),
    }, [summary, el("div", { cls: "pet-section-body" }, [el("div", { cls: "pet-section-spacing" }, [content])])]);
  };
  const facets = species?.facets ?? {};
  const subtitle = species
    ? [species.name !== pet.name ? species.name : "", ...(facets.战斗定位 ?? [])].filter(Boolean).join(" · ")
    : "图鉴未收录";
  const info = [
    ["等级", `${pet.lv} / 70`],
    ["总评", pet.grade ? `${row.gradeName ? `${row.gradeName} · ` : ""}${pet.grade.toLocaleString("zh-CN")}` : "—"],
    ["突破阶段", pet.rank ? `${pet.rank} 阶` : "未突破"],
    ["天资皇冠", row.crownName],
    ["小屋", pet.box_name || "未放入小屋"],
    ["槽位", pet.box_slot ? `${pet.box_slot} 号位` : "—"],
    ["锁定", pet.is_lock ? "已锁定" : "否"],
  ];
  if (row.feature) info.push(["特性", row.feature]);
  if (Number.isFinite(pet.favor_lv) || Number.isFinite(pet.favor_val)) {
    info.push(["好感度", [
      Number.isFinite(pet.favor_lv) ? `Lv.${pet.favor_lv}` : "",
      Number.isFinite(pet.favor_val) ? `经验 ${statText(pet.favor_val)}` : "",
    ].filter(Boolean).join(" · ")]);
  }
  if (row.heroId) info.push(["出战角色", row.heroId === "0" ? "未绑定" : row.heroName || "名称未收录"]);
  if (Number(pet.catch_item) > 0) info.push(["捕获星结卡", row.catchItemName || "名称未收录"]);
  if (Number.isFinite(pet.mount_speed)) {
    info.push(["骑乘速度", pet.mount_speed > 0 ? pet.mount_speed.toLocaleString("zh-CN") : "不可骑乘"]);
  } else if (species?.mount) {
    info.push(["骑乘速度", "导出未提供"]);
  }
  if (Number(pet.ranch_block_id) > 0) info.push(["牧场派驻", petRanchLocation(pet)]);
  if (pet.work_build_guid || pet.work_build_id || pet.work_block_id) {
    const place = row.building || `#${pet.work_build_id || "—"}`;
    info.push(["驻扎建筑", row.building ? place : `${place}${pet.work_block_id ? ` · 区块 ${pet.work_block_id}` : ""}`]);
  }
  const speciesInfo = species ? [
    ["阶段", facets.阶段.join(" · ") || "—"],
    ["种族", facets.种族.join(" · ") || "—"],
    ["体型", facets.体型.join(" · ") || "—"],
    ["牧场期望", species.ranch.map(item => `${item.name} ${item.expectedPerDay}/日`).join(" · ") || "—"],
  ] : [];
  const flags = petFlags(pet);
  const release = row.release;
  const releaseInfo = typeof releaseTiers === "object" ? releaseTiers[release?.tier] ?? null : null;
  let releaseBlock = null;
  if (release && releaseInfo) {
    const config = typeof loadReleaseConfig === "function" ? loadReleaseConfig() : null;
    const listed = Boolean(config && config.whitelistSpeciesIds.map(Number).includes(Number(pet.pet_id)));
    const whitelistButton = config ? el("button", {
      type: "button", cls: "outline release-whitelist-button",
      text: listed ? "移出物种保护白名单" : "本物种加入保护白名单",
    }) : null;
    if (whitelistButton) {
      whitelistButton.addEventListener("click", () => {
        const next = loadReleaseConfig();
        const ids = new Set((next.whitelistSpeciesIds ?? []).map(Number));
        if (ids.has(Number(pet.pet_id))) ids.delete(Number(pet.pet_id));
        else ids.add(Number(pet.pet_id));
        next.whitelistSpeciesIds = [...ids];
        saveReleaseConfig(next);
        evaluateRelease(petRows, petData, next);
        // 加入白名单后该只会离开当前档位，切回全部视图免得它凭空消失。
        const now = petRows.find(item => item.pet.guid === pet.guid)?.release?.tier;
        if (releaseFilter && now !== releaseFilter) releaseFilter = "";
        updatePetFilters();
        renderPets();
      });
    }
    releaseBlock = el("section", { cls: "pet-section pet-release" }, [
      el("h4", { text: "放生评估" }),
      el("div", { cls: "release-head" }, [
        el("span", { cls: `release-chip ${releaseInfo.cls}` }, [
          el("span", { cls: "release-dot", "data-tier": release.tier, "aria-hidden": "true" }),
          el("span", { text: releaseInfo.label }),
        ]),
        ...(!release.reasons.length ? [el("span", { cls: "release-none", text: "无亮点冗余，可直接放生" })] : []),
      ]),
      ...(release.reasons.length ? [el("div", { cls: "release-reasons" }, release.reasons.map(reason =>
        el("span", {
          cls: "release-reason",
          ...(reason.weak ? { "data-weak": "true", title: "辅助兜底条件，可自行斟酌" } : {}),
          text: reason.text,
        })))] : []),
      ...(whitelistButton ? [el("div", { cls: "release-actions" }, [whitelistButton])] : []),
    ]);
  }
  const actions = el("div", { cls: "pet-actions" });
  if (species) {
    const speciesButton = el("button", { type: "button", cls: "outline", text: "查看物种图鉴" });
    speciesButton.addEventListener("click", () => {
      setPage("catalog");
      showDetails(species);
    });
    actions.append(speciesButton);
  }
  host.replaceChildren(
    el("header", { cls: "pet-hero", "data-element": facets.元素?.[0] ?? "" }, [
      el("div", { cls: "pet-hero-copy" }, [
        el("span", { cls: "number", text: species ? `No. ${species.number}` : `数据 ID ${pet.pet_id}` }),
        el("h3", { text: pet.name }),
        ...(subtitle ? [el("p", { cls: "muted", text: subtitle })] : []),
        el("div", { cls: "element-group" }, (facets.元素 ?? []).map(name =>
          el("span", { cls: "element", "data-element": name, text: name }))),
      ]),
      el("span", { cls: "pet-hero-art" }, [petArt(pet)]),
    ]),
    ...(flags.length ? [el("div", { cls: "pet-flags" }, flags.map(flag =>
      el("span", { cls: "pet-flag", text: flag })))] : []),
    ...(releaseBlock ? [releaseBlock] : []),
    el("section", { cls: "pet-section" }, [
      el("h4", { text: "个体资料" }),
      el("dl", { cls: "detail-info pet-individual-info" }, info.map(([name, value]) =>
        el("div", {}, [el("dt", { text: name }), el("dd", { text: value })]))),
    ]),
    ...(row.skills.length ? [collapsible("skills", `技能（${row.skills.length}）`,
      el("ul", { cls: "pet-skills" }, row.skills.map(skill => el("li", {}, [
        el("span", { cls: "skill-name", text: skill.name }),
        ...(skill.element ? [el("span", { cls: "element", "data-element": skill.element, text: skill.element })] : []),
        el("small", { text: `Lv.${skill.level}` }),
      ]))),
    )] : []),
    ...(row.six.length ? [collapsible("six", row.six.some(item => item.panel != null) ? "六维面板" : "六维资质",
      el("ul", { cls: "six-grid" }, row.six.map(item => el("li", {}, [
        el("span", { text: item.name }),
        el("b", { cls: "six-value" }, [
          ...(item.grade ? [el("span", { cls: "six-grade", text: item.grade, "data-grade": item.grade, "aria-label": `评级 ${item.grade}` })] : []),
          document.createTextNode(item.panel != null ? panelText(item.name, item.panel) : statText(item.value)),
        ]),
        el("small", {
          text: item.panel != null
            ? `资质 ${statText(item.value)} · Lv.${item.level}`
            : `Lv.${item.level}`,
        }),
      ]))),
    )] : []),
    ...(row.genes.length || row.mutations.length || pet.mutation_times > 0 ? [collapsible("genes", "词条",
      el("div", {}, [
        el("div", { cls: "pet-genes" }, row.genes.map(gene => el("span", {
          cls: "pet-gene",
          text: gene.level ? `${gene.name} Lv.${gene.level}` : gene.name,
          ...(gene.score == null ? {} : { title: `稀有度 ${gene.rarity ?? "—"} · 评分 ${gene.score}` }),
        }))),
        ...(pet.mutation_times > 0 ? [el("p", { cls: "pet-hint", text: `待使用异变次数 ${pet.mutation_times}` })] : []),
        ...row.mutations.map(record => el("p", {
          cls: "pet-hint",
          text: ["待确认异变", Number(record.slot) > 0 ? `${record.slot} 号位` : "", record.name].filter(Boolean).join(" · "),
        })),
      ]),
    )] : []),
    ...(row.talents.length ? [collapsible("talents", "天赋",
      el("ul", { cls: "pet-talents" }, row.talents.map(talent => el("li", {}, [
        el("strong", { text: talent.level ? `${talent.name} Lv.${talent.level}` : talent.name }),
        ...(talent.desc ? [el("small", { text: talent.desc })] : []),
      ]))),
    )] : []),
    ...(row.labor.length ? [collapsible("labor", "家园工种",
      el("ul", { cls: "pet-labor" }, row.labor.map(item => el("li", {}, [
        el("span", { text: item.name }),
        el("b", { text: String(item.grade) }),
        el("small", {
          text: [
            item.range ? `图鉴 ${item.range.min}–${item.range.max}` : "",
            item.satiety != null ? `饱食 ${item.satiety}/100` : "",
          ].filter(Boolean).join(" · "),
        }),
      ]))),
    )] : []),
    ...(species ? [collapsible("evolution", "进化路线", renderEvolutionChain(species.id, { compact: true }))] : []),
    ...(species ? [collapsible("species", "图鉴资料",
      el("dl", { cls: "detail-info" }, speciesInfo.map(([name, value]) =>
        el("div", {}, [el("dt", { text: name }), el("dd", { text: value })]))),
    )] : [el("p", { cls: "pet-hint", text: "图鉴里还没有收录这只奇波，只显示导出文件中的字段。" })]),
    ...(actions.children.length ? [actions] : []),
  );
  if (!petDetailCollapsed) {
    const heroImage = host.querySelector(".pet-hero-art img[data-icon]");
    if (heroImage) playPetIcon(heroImage);
  }
}

function renderEvolutionChain(speciesId, { compact = false } = {}) {
  const chain = evolutionById.get(String(speciesId));
  if (!chain || chain.length < 2) {
    return el("p", { cls: "pet-hint evo-empty", text: "无进化路线（独立形态）" });
  }
  const items = [];
  chain.forEach((step, index) => {
    const id = String(step.id);
    const target = kiboById.get(id);
    const isCurrent = id === String(speciesId);
    const art = artImage(id);
    const content = [
      art,
      el("strong", { cls: "evo-name", text: target?.name ?? `#${id}` }),
      ...(target?.facets.阶段?.[0] ? [el("small", { cls: "evo-stage", text: target.facets.阶段[0] })] : []),
    ];
    let node;
    if (!isCurrent && target) {
      node = el("button", { type: "button", cls: "evo-node", title: `查看 ${target.name} 图鉴` }, content);
      node.addEventListener("click", () => showDetails(target));
    } else {
      node = el("span", { cls: `evo-node${isCurrent ? " is-current" : ""}`, ...(isCurrent ? { "aria-current": "step" } : {}) }, content);
    }
    items.push(el("li", {}, [node]));
    if (index < chain.length - 1) {
      const condTitle = [step.level ? `Lv.${step.level}` : "", step.material ?? ""].filter(Boolean).join(" · ");
      items.push(el("li", { cls: "evo-arrow", "aria-hidden": "true", ...(condTitle ? { title: condTitle } : {}) }, [
        ...(step.level ? [el("small", { cls: "evo-cond-lv", text: `Lv.${step.level}` })] : []),
        el("span", { cls: "evo-arrow-glyph", text: compact ? "↓" : "→" }),
        ...(step.material ? [el("small", { cls: "evo-cond-mat", text: step.material })] : []),
      ]));
    }
  });
  return el("ol", { cls: `evo-chain${compact ? " evo-chain-compact" : ""}`, "aria-label": "进化路线" }, items);
}

function showDetails(row) {
  const previewButtons = [];
  const pointGroups = Object.entries(capturePoints[row.id] ?? {}).map(([map, group]) => {
    const visibleCount = 6;
    const pointItems = group.points.map((point, index) => el("li", {}, [
      el("div", { cls: "capture-point-card is-static" }, [
        el("span", { cls: "capture-point-head" }, [
          el("span", { cls: "capture-point-index", text: String(index + 1) }),
          el("span", { cls: "capture-point-pos", text: mapPositionText(point) }),
        ]),
        ...(["可捕捉奇波", row.name].includes(point.type) ? [] : [el("small", { cls: "muted", text: point.type })]),
        ...(point.appearance ? [el("small", { cls: "muted", text: point.appearance })] : []),
      ]),
    ]));
    const clusterPreviews = clusterPreviewPoints(group.points).map(cluster => {
      const crop = previewCropForPoints(group.mapId, cluster);
      if (!crop) return null;
      const trigger = el("button", {
        type: "button", cls: "region-preview",
        "aria-label": `${row.name} · ${group.name} · ${cluster.length} 个点位局部地图`,
      }, [el("canvas", { cls: "capture-preview-canvas", width: "340", height: "217" })]);
      trigger.addEventListener("click", () => openMapPreview({ row, group, crop, trigger }));
      previewSchedule(trigger, crop);
      previewButtons.push(trigger);
      return trigger;
    }).filter(Boolean);
    const additionalItems = pointItems.slice(visibleCount);
    const listId = `capture-list-${map}`;
    const more = el("button", { type: "button", cls: "quiet capture-more",
      "aria-controls": listId, "aria-expanded": "false", text: `展开其余 ${additionalItems.length} 个点位` });
    for (const item of additionalItems) item.hidden = true;
    more.addEventListener("click", () => {
      const expanded = more.getAttribute("aria-expanded") === "false";
      more.setAttribute("aria-expanded", String(expanded));
      more.textContent = expanded ? "收起点位" : `展开其余 ${additionalItems.length} 个点位`;
      for (const item of additionalItems) item.hidden = !expanded;
      if (expanded) requestAnimationFrame(renderVisiblePreviews);
    });
    return el("section", { cls: "region" }, [
      el("div", { cls: "region-line" }, [
        el("div", { cls: "capture-region-name" }, [
          el("strong", { text: group.name }),
          el("small", { cls: "muted", text: `${group.points.length} 个点位` }),
        ]),
      ]),
      ...(clusterPreviews.length ? [el("div", { cls: "region-previews" }, clusterPreviews)] : []),
      el("ol", { cls: "capture-point-list", id: listId }, pointItems),
      ...(additionalItems.length ? [more] : []),
    ]);
  });
  const screenRegions = row.captureRegions.filter(region =>
    typeof region.screenshot?.file === "string" && /^[\w.-]+\.(png|jpe?g|webp)$/i.test(region.screenshot.file),
  );
  const regions = screenRegions.map(region => {
    const line = el("div", { cls: "region-line" }, [el("strong", { text: captureLocation(region) })]);
    return el("section", { cls: "region" }, [line, regionScreen(region)]);
  });
  const fields = new Map(facets.map(name => [name, row.facets[name].join(" · ")]));
  if (row.captureRegions.length) fields.set("捕捉地图", row.captureRegions.map(captureLocation).join("、"));
  if (row.captureRegions.length && row.wildLevel) fields.set("野外等级", row.wildLevel);
  if (row.labor.length) fields.set("工种评分", row.labor.map(item => `${item.name} ${item.min}–${item.max}`).join(" · "));
  if (row.ranch.length) fields.set("牧场每日期望", row.ranch.map(item => `${item.name} ${item.expectedPerDay}`).join(" · "));
  if (row.mount) fields.set("骑乘速度", `${row.mount.min}–${row.mount.max}`);
  const strength = strengthSection(row);
  const team = teamsSection(row);
  byId("detail-number").textContent = `图鉴编号 ${row.number}`;
  byId("detail-content").replaceChildren(
    el("header", { cls: "detail-hero", "data-element": row.facets.元素[0] ?? "" }, [
      artwork(row),
      el("div", { cls: "detail-hero-copy" }, [
        el("h2", { id: "detail-title", text: row.name }),
        el("div", { cls: "tags" }, row.facets.对决标签.map(text => el("span", { cls: "tag", text }))),
        elementGroup(row),
      ]),
    ]),
    el("div", { cls: "detail-body" }, [
      el("section", { cls: "detail-section" }, [
        el("h3", { text: "进化路线" }),
        renderEvolutionChain(row.id),
      ]),
      el("section", { cls: "detail-section" }, [
        el("h3", { text: "图鉴资料" }),
        el("dl", { cls: "detail-info detail-catalog-info" }, [...fields].filter(([, value]) => value).map(([name, value]) =>
          el("div", {}, [el("dt", { text: name }), el("dd", { text: value })])
        )),
      ]),
      ...(pointGroups.length ? [el("section", { cls: "detail-section", id: "capture-points" }, [
        el("h3", { text: "捕捉点位" }),
        el("p", { cls: "muted detail-note", text: "公测地图候选点，坐标为候选记录，实际出现受刷新和解锁条件影响。" }),
        ...pointGroups,
      ])] : []),
      ...(strength ? [strength] : []),
      ...(team ? [team] : []),
      ...(regions.length ? [el("section", { cls: "detail-section" }, [
        el("h3", { text: "捕捉地区与截图" }),
        ...regions,
      ])] : []),
      el("p", { cls: "detail-source" }, [
        el("a", { text: "查看来源详情 ↗", href: `https://promilia.wiki/pet/${row.id}`, target: "_blank", rel: "noreferrer" }),
      ]),
    ]),
  );
  openDialog(byId("detail-dialog"));
  byId("detail-content").scrollTop = 0;
  activatePreviews(previewButtons);
}

function updateSort() {
  const spec = sorts.get(byId("sort").value);
  const scope = byId("scope");
  const scopeMenu = selectMenus.get(scope).filter;
  scopeMenu.hidden = !spec;
  if (!spec) scopeMenu.open = false;
  setOptions(scope, spec ? ["自动", ...options.get(spec.facet).filter(value => value !== "不可骑乘")] : []);
  renderResults();
}

function updateDirection() {
  byId("direction").textContent = descending ? "↓" : "↑";
  byId("direction").setAttribute("aria-label", descending ? "降序排列" : "升序排列");
}


function bindEvents() {
  for (const button of byId("pets-tabs").querySelectorAll("[data-pets-tab]")) {
    button.addEventListener("click", () => setPetsTab(button.dataset.petsTab));
  }
  byId("pets-star-sort").addEventListener("change", renderStarGaps);
  byId("pets-star-only-one").addEventListener("change", renderStarGaps);
  for (const button of byId("view-tabs").querySelectorAll("[data-view]")) {
    button.addEventListener("click", () => setPage(button.dataset.view));
  }
  for (const button of byId("catalog-subnav").querySelectorAll("button[data-subview]")) {
    button.addEventListener("click", () => setCatalogSubview(button.dataset.subview));
  }
  const guideTabs = byId("guide-tabs");
  for (const button of guideTabs.querySelectorAll("button[data-guide]")) {
    button.addEventListener("click", () => {
      const next = button.dataset.guide;
      if (catalogGuideTab === next) return;
      const previousButton = guideTabs.querySelector(`[data-guide="${catalogGuideTab}"]`);
      catalogGuideTab = next;
      renderHomesteadGuides(true);
      const direction = tabMotionDirection(previousButton, button);
      enterView(byId("guide-panel-content"), {
        x: innerTravel() * direction,
        opacity: .35,
        duration: 420,
        easing: innerEase,
      });
    });
  }
  for (const button of byId("catalog-scope").querySelectorAll("button[data-scope]")) {
    button.addEventListener("click", () => setCatalogScope(button.dataset.scope));
  }
  byId("catalog-unlock-import").addEventListener("click", () => {
    setPage("pets");
    openPetSettings();
  });
  const tabResize = new ResizeObserver(entries => {
    for (const { target } of entries) syncTabIndicator(target, true);
  });
  tabResize.observe(byId("view-tabs"));
  tabResize.observe(guideTabs);
  tabResize.observe(byId("pets-tabs"));
  // 图鉴这三组分段控件也要滑动指示器；页面从隐藏变可见时 RO 会补建一次（不带动画）。
  for (const nav of [byId("catalog-subnav"), byId("catalog-scope"), byId("grid-view").closest(".views")]) {
    tabResize.observe(nav);
  }
  byId("pets-query").addEventListener("input", () => {
    clearTimeout(petQueryTimer);
    petQueryTimer = setTimeout(renderPets, 110);
  });
  setupPetMultiFilter("pets-element", "元素", elementOrder.map(name => [name, name]));
  setupPetMultiFilter("pets-assignment", "派驻状态", [
    ["home", "劳作"], ["home-idle", "劳作·无业"], ["ranch", "牧场"], ["unassigned", "未派驻"],
  ]);
  for (const select of document.querySelectorAll("select")) setupSelectMenu(select);
  document.addEventListener("click", event => {
    const menu = document.querySelector('details[name="app-dropdown"][open]');
    if (menu && !menu.contains(event.target)) menu.open = false;
  });
  for (const details of document.querySelectorAll(".settings-summary")) bindSummaryDisclosure(details);
  document.addEventListener("toggle", event => {
    const details = event.target;
    if (!(details instanceof HTMLDetailsElement) || !details.open || !motionAllowed()) return;
    const panel = details.querySelector(":scope > .pets-multi-options, :scope > .multi-options");
    if (!panel) return;
    const items = [...panel.children].filter(node => !node.hidden);
    staggerIn(items, { duration: 160, delay: 10, distance: 5, maxDelay: 90 });
  }, true);
  window.addEventListener("resize", () => {
    const menu = document.querySelector('details[name="app-dropdown"][open]');
    if (menu) positionDropdown(menu, menu.querySelector("summary"));
  });
  byId("pets-box").addEventListener("change", event => selectPetBox(event.target.value));
  setupPetReleaseFilter();
  byId("pets-detail-toggle").addEventListener("click", () => {
    petDetailCollapsed = !petDetailCollapsed;
    updatePetDetailVisibility(petRows.length > 0);
    if (petDetailCollapsed) {
      enterView(byId("pets-cards"), { opacity: .8, duration: motionSwap });
    } else {
      enterView(byId("pets-detail"), { x: 10, opacity: .55, duration: motionSwap });
    }
  });
  byId("pets-house-prev").addEventListener("click", () => stepPetBox(-1));
  byId("pets-house-next").addEventListener("click", () => stepPetBox(1));
  byId("pets-sort").addEventListener("change", () => renderPets(true));
  initPetFilterForm();
  const petFilterDialog = byId("pets-filter-dialog");
  const petFilterForm = byId("pets-filter-form");
  petFilterForm.addEventListener("change", updateSpecialHint);
  const filterScroller = petFilterForm.querySelector(".dialog-scroll");
  petFilterDialog.addEventListener("click", event => {
    const openMenu = petFilterForm.querySelector(".filter-multi[open]");
    if (openMenu && !openMenu.contains(event.target)) openMenu.open = false;
    const summary = event.target.closest(".filter-multi > summary");
    if (!summary || summary.parentElement.open) return;
    const menu = summary.parentElement;
    const anchor = summary.getBoundingClientRect();
    const viewport = filterScroller.getBoundingClientRect();
    const above = anchor.top - viewport.top - 8;
    const below = viewport.bottom - anchor.bottom - 8;
    const opensUp = below < 240 && above > below;
    menu.dataset.opensUp = String(opensUp);
    menu.style.setProperty("--menu-height", `${Math.max(0, Math.min(240, opensUp ? above : below))}px`);
  });
  petFilterDialog.addEventListener("cancel", event => {
    const openMenu = petFilterForm.querySelector(".filter-multi[open]");
    if (!openMenu) return;
    event.preventDefault();
    openMenu.open = false;
    openMenu.querySelector("summary").focus();
  });
  petFilterDialog.addEventListener("close", () => {
    const openMenu = petFilterForm.querySelector(".filter-multi[open]");
    if (openMenu) openMenu.open = false;
  });
  byId("pets-filter-open").addEventListener("click", openPetFilters);
  petFilterForm.addEventListener("change", event => {
    const menu = event.target.closest(".filter-multi");
    if (!menu) return;
    updateFilterMultiSummary(menu);
    updatePetFilterDependencies();
  });
  byId("pets-filter-clear").addEventListener("click", () => {
    clearPetFilterForm(petFilterForm);
  });
  // 一键重置「我的奇波」上的全部筛选：搜索、元素、小屋、放生评估、派驻状态、个体筛选与排序。
  byId("pets-reset").addEventListener("click", () => {
    byId("pets-query").value = "";
    clearTimeout(petQueryTimer);
    for (const menu of petMultiMenus.values()) menu.reset({ render: false });
    releaseFilter = "";
    // 回到「默认视图」而不是全部小屋：进入页面时本来就落在第一间小屋，
    // 重置如果把小屋拉成全部，等于重置出了一个从没出现过的状态。
    selectedPetBox = null;
    const sort = byId("pets-sort");
    if (sort.value !== "box") {
      sort.value = "box";
      syncSelectMenu(sort);
    }
    clearPetFilterForm(petFilterForm);
    updatePetFilters();
    applyPetFilters({});
    byId("pets-reset").blur();
  });
  petFilterForm.addEventListener("submit", event => {
    event.preventDefault();
    applyPetFilters(readPetFilters(petFilterForm));
    petFilterDialog.close();
    byId("pets-filter-open").focus();
  });
  byId("pets-live").addEventListener("click", () => setPetsLive(!petsLive));

  byId("pets-refresh").addEventListener("click", () => refreshPets());
  const petSettingsDialog = byId("pets-settings-dialog");
  const petSettingsForm = byId("pets-settings-form");
  bindSettingsNavigation(petSettingsDialog);
  byId("pets-settings-open").addEventListener("click", openPetSettings);
  byId("release-exempt-boxes").addEventListener("change", () => {
    petSettingsForm.dataset.exemptBoxes = "edited";
  });
  const releaseSpeciesQuery = byId("release-species-query");
  releaseSpeciesQuery.addEventListener("input", renderReleaseSpeciesResults);
  releaseSpeciesQuery.addEventListener("keydown", event => {
    if (event.key !== "Enter" || event.isComposing) return;
    event.preventDefault();
    byId("release-species-results").querySelector("button:enabled")?.focus();
  });
  byId("pets-settings-reset").addEventListener("click", () => {
    petSettingsForm.elements.namedItem("detailDefault").value = "collapsed";
    const defaults = defaultPetDetailSections();
    for (const [key] of petDetailSectionDefs) {
      const input = petSettingsForm.elements.namedItem(key);
      if (input) input.checked = defaults[key];
    }
    if (typeof defaultReleaseConfig === "function") fillReleaseSettings(petSettingsForm, defaultReleaseConfig());
  });
  petSettingsForm.addEventListener("submit", event => {
    event.preventDefault();
    const wasCollapsed = petDetailCollapsed;
    petDetailDefaultCollapsed = petSettingsForm.elements.namedItem("detailDefault").value === "collapsed";
    petDetailCollapsed = petDetailDefaultCollapsed;
    const next = {};
    for (const [key] of petDetailSectionDefs) {
      next[key] = Boolean(petSettingsForm.elements.namedItem(key)?.checked);
    }
    petDetailSections = next;
    if (typeof loadReleaseConfig === "function") {
      const releaseConfig = loadReleaseConfig();
      for (const name of ["minGradeRank", "laborTopN", "matchedTalentLaborTopN"]) {
        const value = Number(petSettingsForm.elements.namedItem(name)?.value);
        if (Number.isFinite(value) && value > 0) releaseConfig[name] = value;
      }
      const speedPercent = petSettingsForm.elements.minMountSpeedPercent.valueAsNumber;
      if (Number.isFinite(speedPercent)) releaseConfig.minMountSpeedCoeff = Math.round(speedPercent * 100);
      for (const name of ["protectStarters", "protectSSDim", "protectDoubleS", "protectFastestPerMount", "keepOnePerSpecies"]) {
        const input = petSettingsForm.elements.namedItem(name);
        if (input) releaseConfig[name] = Boolean(input.checked);
      }
      releaseConfig.whitelistSpeciesIds = [...releaseWhitelistDraft];
      if (petSettingsForm.dataset.exemptBoxes === "reset") releaseConfig.exemptBoxes = null;
      if (petSettingsForm.dataset.exemptBoxes === "edited") {
        const checked = Array.from(
          petSettingsForm.querySelectorAll('input[name="exemptBox"]:checked'), input => input.value);
        const autoExempt = petBoxes
          .filter(item => releaseBoxExempt(item.name, defaultReleaseConfig()))
          .map(item => item.name);
        const sameAsAuto = checked.length === autoExempt.length &&
          checked.every(name => autoExempt.includes(name));
        releaseConfig.exemptBoxes = sameAsAuto ? null : checked;
      }
      saveReleaseConfig(releaseConfig);
      if (typeof evaluateRelease === "function") evaluateRelease(petRows, petData, releaseConfig);
    }
    try {
      localStorage.setItem(petDetailCollapsedKey, petDetailDefaultCollapsed ? "1" : "0");
      localStorage.setItem(petDetailSectionsKey, JSON.stringify(petDetailSections));
    } catch {
      // Settings still apply for the current session.
    }
    petSettingsDialog.close();
    if (petRows.length) {
      updatePetFilters();
      renderPets();
      // 展开/收起偏好刚变，详情需要按新默认重建一次。
      const current = petRows.find(row => row.pet.guid === selectedGuid) ?? null;
      if (current) renderPetDetail(current, { resetSections: true });
    } else {
      updatePetDetailVisibility(false);
    }
    if (wasCollapsed !== petDetailCollapsed && petRows.length > 0) {
      if (petDetailCollapsed) {
        enterView(byId("pets-cards"), { opacity: .8, duration: motionSwap });
      } else {
        enterView(byId("pets-detail"), { x: 10, opacity: .55, duration: motionSwap });
      }
    }
    byId("pets-settings-open").focus();
  });
  window.addEventListener("focus", () => {
    if ((page === "pets" || page === "catalog") && petPath) refreshPets({ silent: true });
  });
  for (const button of document.querySelectorAll("dialog .close")) {
    button.addEventListener("click", () => button.closest("dialog").close());
  }
  byId("map-preview-dialog").addEventListener("close", () => {
    previewReturnFocus?.focus();
    previewReturnFocus = null;
  });
  const iconError = byId("icon-error");
  const saveIcon = byId("save-icon");
  const updateDialog = byId("update-dialog");
  const settingsTrigger = byId("open-settings");
  settingsTrigger.addEventListener("click", event => {
    settingsTrigger.toggleAttribute("data-pointer-focus", event.detail > 0);
    openAppSettings();
  });
  document.addEventListener("keydown", event => {
    if (event.key === "Tab") settingsTrigger.removeAttribute("data-pointer-focus");
  });
  const appSettingsForm = byId("app-settings-form");
  bindSettingsNavigation(byId("app-settings-dialog"));
  byId("app-data-live").addEventListener("change", event => setPetsLive(event.target.checked));
  byId("app-data-choose").addEventListener("click", () => chooseDataFile());
  byId("app-data-retry").addEventListener("click", () => probeDataSource());
  byId("app-data-open").addEventListener("click", () => openModFolder());
  appSettingsForm.addEventListener("submit", event => event.preventDefault());
  appSettingsForm.addEventListener("change", event => {
    const { name, value } = event.target;
    if (name === "theme") {
      try {
        localStorage.setItem(themeKey, value);
      } catch {
        // 保存失败时仅本次会话生效。
      }
      revealTheme(value, event.target);
    } else if (name === "artStyle") {
      setPetArtStyle(value);
    }
  });
  byId("check-update").addEventListener("click", () => {
    // 先关掉设置，避免两个 modal 叠在一起。
    byId("app-settings-dialog").close();
    openDialog(updateDialog);
    if (lastUpdateStatus?.state === "downloading" || lastUpdateStatus?.state === "checking") {
      renderUpdateStatus(lastUpdateStatus);
      startUpdatePolling();
    } else if (lastUpdateStatus?.state === "ready" || lastUpdateStatus?.state === "applied") {
      renderUpdateStatus(lastUpdateStatus);
    } else {
      runUpdateCheck(true);
    }
  });
  byId("update-recheck").addEventListener("click", () => runUpdateCheck(true));
  byId("update-apply").addEventListener("click", async () => {
    const btn = byId("update-apply");
    btn.disabled = true;
    byId("update-error").hidden = true;
    try {
      await updateCall("ApplyNow");
      byId("update-status").textContent = "正在重启并应用更新…";
    } catch (error) {
      try {
        renderUpdateStatus(await updateCall("Status"));
      } catch {
        // 状态查询失败时直接显示错误。
      }
      byId("update-error").textContent = String(error?.message ?? error);
      byId("update-error").hidden = false;
      btn.disabled = false;
    }
  });
  saveIcon.addEventListener("click", async () => {
    if (saveIcon.disabled) return;
    const variant = appSettingsForm.elements.namedItem("variant").value;
    saveIcon.disabled = true;
    iconError.hidden = true;
    let applied = false;
    try {
      await applyIcon(variant);
      applied = true;
      localStorage.setItem(iconKey, variant);
      byId("app-settings-dialog").close();
    } catch (error) {
      console.error(error);
      iconError.textContent = applied ? "图标已应用，但本地保存失败。" : "无法应用所选图标，请重试。";
      iconError.hidden = false;
    } finally {
      saveIcon.disabled = false;
    }
  });
  byId("query").addEventListener("keydown", event => {
    if (event.key === "Escape" && !event.isComposing && byId("query").value) {
      event.preventDefault();
      byId("query").value = "";
      renderResults();
    }
  });
  byId("query").addEventListener("input", () => {
    cancelAnimationFrame(queryFrame);
    queryFrame = requestAnimationFrame(renderResults);
  });
  byId("sort").addEventListener("change", updateSort);
  byId("scope").addEventListener("change", renderResults);
  byId("strength-sort").addEventListener("change", renderResults);
  byId("direction").addEventListener("click", () => {
    descending = !descending;
    updateDirection();
    renderResults();
  });
  for (const name of ["grid", "table"]) {
    byId(`${name}-view`).addEventListener("click", () => {
      if (view === name) return;
      const travel = name === "table" ? 1 : -1;
      view = name;
      byId("grid-view").setAttribute("aria-pressed", view === "grid");
      byId("table-view").setAttribute("aria-pressed", view === "table");
      syncTabIndicator(byId("grid-view").closest(".views"));
      renderResults(false, travel);
    });
  }
  byId("reset").addEventListener("click", () => {
    selected.clear();
    byId("query").value = "";
    byId("sort").value = "图鉴编号";
    byId("strength-sort").value = "all";
    syncSelectMenu(byId("sort"));
    syncSelectMenu(byId("strength-sort"));
    descending = false;
    updateDirection();
    renderFilters();
    updateSort();
  });
  byId("filter-form").addEventListener("submit", event => {
    event.preventDefault();
    const { name, values } = activeFilter;
    if (values.size) selected.set(name, { values, all: byId("all-values").checked });
    else selected.delete(name);
    renderFilters();
    renderResults(true);
    byId("filter-dialog").close();
    [...byId("filter-items").querySelectorAll(".filter")].find(button => button.firstChild.textContent === name)?.focus();
  });
  byId("option-query").addEventListener("input", renderOptions);
  byId("clear-options").addEventListener("click", () => {
    activeFilter.values.clear();
    byId("all-values").checked = false;
    renderOptions();
  });
  byId("configure").addEventListener("click", () => {
    byId("layout-error").hidden = true;
    layoutDraft = layout.map(item => ({ ...item }));
    renderLayout();
    byId("layout-items").parentElement.scrollTop = 0;
    openDialog(byId("config-dialog"));
  });
  byId("reset-layout").addEventListener("click", () => {
    layoutDraft = defaultLayout();
    renderLayout();
  });
  byId("config-form").addEventListener("submit", event => {
    try {
      localStorage.setItem(layoutKey, JSON.stringify(layoutDraft));
    } catch {
      event.preventDefault();
      const error = byId("layout-error");
      error.textContent = "无法写入本地配置，请检查应用的存储权限。";
      error.hidden = false;
      return;
    }
    layout = layoutDraft;
    for (const item of layout) {
      if (!item.visible) selected.delete(item.name);
    }
    renderFilters();
    renderResults();
  });
}

function applyBuildVersion() {
  const info = window.kiboVersion;
  const display = info?.display || info?.version;
  if (!display) return;
  document.title = `小玉工具箱 ${display}`;
  const badge = byId("app-version");
  if (badge) {
    badge.textContent = display;
    if (info.build) badge.title = `构建日期 ${info.build}`;
  }
}

let updatePollTimer = 0;
let lastUpdateStatus = null;

function updateCall(method, ...args) {
  return window.mygo.call(`UpdateService.${method}`, ...args);
}

function formatBytesMB(bytes) {
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function renderUpdateStatus(status) {
  if (!status) return;
  lastUpdateStatus = status;
  // 页眉只剩一个「设置」，用一个小圆点提示有新版本。
  const dot = byId("settings-update-dot");
  if (dot) dot.hidden = status.state !== "ready" && status.state !== "applied";
  updateSettingsUpdateHint();

  const statusText = byId("update-status");
  const meta = byId("update-meta");
  const progress = byId("update-progress");
  const notes = byId("update-notes");
  const errorNode = byId("update-error");
  const releaseLink = byId("update-release-link");
  const recheckBtn = byId("update-recheck");
  const applyBtn = byId("update-apply");

  if (status.releaseUrl) releaseLink.href = status.releaseUrl;
  errorNode.hidden = true;
  progress.hidden = true;
  applyBtn.hidden = true;
  recheckBtn.disabled = status.state === "checking" || status.state === "downloading" || status.state === "applied";

  const current = status.currentDisplay || window.kiboVersion?.display || "";
  const latest = status.latestLabel || "";
  meta.textContent = latest && current ? `当前：${current} · 最新：${latest}` : current ? `当前：${current}` : "";
  meta.hidden = !meta.textContent;

  notes.textContent = status.notes || "";
  // 更新说明常驻：即使已经是最新版，也让人能看到这一版改了什么。
  notes.hidden = !status.notes;

  switch (status.state) {
    case "checking":
      statusText.textContent = "正在检查 GitHub Releases…";
      break;
    case "downloading": {
      const pct = status.total > 0 ? Math.min(100, Math.round((status.downloaded / status.total) * 100)) : 0;
      statusText.textContent = status.total > 0
        ? `发现新版本，正在静默下载（${pct}% · ${formatBytesMB(status.downloaded)} / ${formatBytesMB(status.total)}）`
        : "发现新版本，正在静默下载…";
      progress.hidden = false;
      progress.value = pct;
      break;
    }
    case "ready":
      statusText.textContent = "新版本已下载完成，下次启动时将自动更新。";
      applyBtn.hidden = false;
      if (status.error) {
        errorNode.textContent = status.error;
        errorNode.hidden = false;
      }
      break;
    case "applied":
      statusText.textContent = "新版本已替换就位，请手动关闭并重新打开小玉工具箱。";
      if (status.error) {
        errorNode.textContent = status.error;
        errorNode.hidden = false;
      }
      break;
    case "up_to_date":
      statusText.textContent = "当前已是最新版本。";
      break;
    case "error":
      statusText.textContent = "检查更新未完成。";
      errorNode.textContent = status.error || "连接 GitHub 失败，请稍后重试。";
      errorNode.hidden = false;
      break;
    default:
      statusText.textContent = "点击下方按钮检查新版本。";
  }
}

function startUpdatePolling() {
  if (updatePollTimer) return;
  updatePollTimer = setInterval(async () => {
    try {
      const status = await updateCall("Status");
      renderUpdateStatus(status);
      if (status.state !== "downloading" && status.state !== "checking") {
        clearInterval(updatePollTimer);
        updatePollTimer = 0;
      }
    } catch {
      clearInterval(updatePollTimer);
      updatePollTimer = 0;
    }
  }, 400);
}

async function runUpdateCheck(force = false) {
  if (!hasPetBridge()) return;
  if (force) {
    renderUpdateStatus({
      ...(lastUpdateStatus ?? {}),
      state: "checking",
      currentDisplay: window.kiboVersion?.display || "",
    });
  }
  try {
    const status = await updateCall("Check", force);
    renderUpdateStatus(status);
    if (status.state === "downloading" || status.state === "checking") startUpdatePolling();
  } catch (error) {
    if (force) {
      renderUpdateStatus({
        state: "error",
        currentDisplay: window.kiboVersion?.display || "",
        error: String(error?.message ?? error),
      });
    }
  }
}

function updateSettingsUpdateHint() {
  const hint = byId("settings-update-hint");
  if (!hint) return;
  const state = lastUpdateStatus?.state;
  const text = state === "downloading" ? "正在后台下载新版本…"
    : state === "ready" ? "新版本已下载完成，下次启动将自动更新。"
    : state === "applied" ? "新版本已就位，请关闭并重新打开程序。"
    : "";
  hint.textContent = text;
  hint.hidden = !text;
}

function openAppSettings() {
  const form = byId("app-settings-form");
  const pref = themePref();
  for (const input of form.querySelectorAll('input[name="theme"]')) input.checked = input.value === pref;
  for (const input of form.querySelectorAll('input[name="artStyle"]')) input.checked = input.value === petArtStyle;
  form.elements.namedItem("variant").value = currentIcon;
  byId("icon-error").hidden = true;
  const info = window.kiboVersion;
  byId("settings-version").textContent = info?.display ? `小玉工具箱 ${info.display}` : "小玉工具箱";
  renderDataPathLabel();
  probeDataSource();
  byId("app-data-live").checked = petsLive;
  updateSettingsUpdateHint();
  const dialog = byId("app-settings-dialog");
  dialog.dispatchEvent(new Event("settings-open"));
  openDialog(dialog);
}

async function start() {
  applyTheme();
  watchSystemTheme();
  applyBuildVersion();
  if (window.kiboMotion) {
    const motion = window.kiboMotion;
    const style = document.documentElement.style;
    style.setProperty("--snappy-ease", motion.snappy);
    style.setProperty("--snappy-duration", `${motion.snappyDuration}ms`);
    style.setProperty("--gallery-ease", motion.gallery);
    style.setProperty("--gallery-duration", `${motion.galleryDuration}ms`);
  }
  if (window.kiboSettingsMotion) {
    const motion = window.kiboSettingsMotion;
    document.documentElement.style.setProperty("--settings-segment-ease", motion.segment);
    document.documentElement.style.setProperty("--settings-segment-duration", `${motion.segmentDuration}ms`);
  }
  // 先定好按钮状态，别让恢复图标的桥接往返把它拖后一帧。
  initPinButton();
  initWindowButtons();
  await restoreIcon();
  const [catalog, recommendations, points, landmarks, flis, evolutions, guides, outputRates] = await Promise.all(
    ["catalog", "recommendations", "capture-points", "map-landmarks", "bwiki-flis", "evolutions", "homestead-guides", "labor-output-rates"].map(async name => {
      const response = await fetch(`./data/${name}.json`);
      if (!response.ok) throw new Error(`无法读取本地资料：${name}`);
      return response.json();
    }),
  );
  byId("version").textContent = catalog.version;
  rows = catalog.items.map(row => ({
    ...row,
    search: [row.name, row.id, row.number, `No.${row.number}`, ...row.facets.种族, ...row.facets.家园工种].join(" ").toLowerCase(),
  }));
  kiboById = new Map(rows.map(row => [row.id, row]));
  homesteadGuides = guides;
  laborOutputRates = outputRates;
  evolutionById = new Map();
  for (const chain of evolutions.chains ?? []) {
    for (const node of chain) evolutionById.set(String(node.id), chain);
  }
  if (typeof setReleaseStarterFamilies === "function") setReleaseStarterFamilies(evolutionById);
  const flisLandmarks = mergeFlisLandmarks(flis.landmarks, landmarks[flisMapId].points);
  landmarks[flisMapId].points = flisLandmarks;
  for (const id of new Set([...Object.keys(points), ...Object.keys(flis.captures)])) {
    const otherMaps = Object.fromEntries(Object.entries(points[id] ?? {}).filter(([, group]) => group.mapId !== flisMapId));
    points[id] = { ...otherMaps, ...flis.captures[id] };
  }
  capturePoints = points;
  mapLandmarks = landmarks;
  ratings = recommendations.ratings;
  teams = recommendations.teams;
  options = new Map(facets.map(name => [
    name, [...new Set(rows.flatMap(row => row.facets[name]))].sort(compareText.compare),
  ]));
  setOptions(byId("sort"), [...sorts.keys()]);
  bindEvents();
  setPetsTab(loadPetsTab());
  updateCatalogScope();
  renderFilters();
  updateSort();
  renderCounter();
  let savedPage = "pets";
  try {
    savedPage = localStorage.getItem(pageKey) ?? "pets";
  } catch {
    // Fall back to the default page.
  }
  // 仓库页换成统一数据文件时，奇波页也跟着换，不用再手动选一次。
  // 先注册监听，再切页和启动检测；否则启动时 probeDataSource() 找到新路径会漏掉刷新。
  window.addEventListener("kogyoku:data-path", (event) => {
    const path = event.detail;
    if (!path) return;
    petPath = path;
    petModified = 0;
    petSize = 0;
    if (page === "pets" || page === "catalog") refreshPets();
  });
  // 等首屏切完再启动 live 检测和 data-path 探测，避免 setPage 还在加载时
  // 用旧的 page 值误触发奇波刷新，或漏掉家园页刚绑好的 data-path 监听。
  await setPage(savedPage);
  let savedLive = false;
  try {
    savedLive = localStorage.getItem(liveKey) === "1";
  } catch {
    // Off by default.
  }
  setPetsLive(savedLive, { persist: false });
  // Go 侧启动时已经检测过一次；这里补一次是为了把状态显示到设置页，并接住检测期间才出现的文件。
  probeDataSource();
  // 首屏稳定后立即预取重页面资源，但先不生成 DOM；空闲时再预热渲染。
  afterFirstPaint(() => {
    prefetchPageData();
  });
  const warmPageAssets = () => {
    if (document.visibilityState === "hidden") return;
    prefetchPageData().finally(() => {
      if (document.visibilityState === "hidden") return;
      if (page !== "home") preparePageAssets("home").catch(() => {});
      if (page !== "craft" && page !== "storage") preparePageAssets("craft").catch(() => {});
    });
  };
  if (typeof window.requestIdleCallback === "function") {
    window.requestIdleCallback(warmPageAssets, { timeout: 2200 });
  } else {
    setTimeout(warmPageAssets, 1200);
  }
  if (hasPetBridge()) {
    // 先把上次替换的结果回显出来（ready 带失败原因 / applied），不用等网络检查。
    updateCall("Status").then(renderUpdateStatus).catch(() => {});
    // 启动 2 秒后静默检查更新，不打扰首页渲染。
    setTimeout(() => runUpdateCheck(false), 2000);
  }
}

start().catch(error => {
  console.error(error);
  const detail = String(error?.message ?? error);
  // 首屏是「我的奇波」，而进入 catch 时 bindEvents() 还没执行、标签点不动，
  // 所以错误必须写在当前可见的页面上；只写进隐藏的图鉴结果区等于没有提示。
  byId("result-count").textContent = "";
  byId("results").replaceChildren(el("p", { cls: "empty", text: `无法读取本地奇波图鉴：${detail}` }));
  byId("pets-count").textContent = "载入失败";
  byId("pets-source").textContent = "内置图鉴数据读取失败。";
  byId("pets-cards").replaceChildren(petNotice(
    "无法读取内置图鉴数据",
    `${detail}。请重新运行 build.ps1 构建，或重新下载安装包。`,
  ));
  byId("pets-filter-open").disabled = true;
});
