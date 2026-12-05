// 奇波放生助手 —— 四级判定（见《放生助手规格说明》）
// 纯数据逻辑，不依赖 DOM；app.js 在载入快照后调用 evaluateRelease()。
const releaseStorageKey = "kibobox.release-config";

const releaseTiers = {
  hard_protect: { label: "硬保护", badge: "", cls: "is-hard" },
  value_protect: { label: "建议保留", badge: "", cls: "is-value" },
  fodder_optional: { label: "狗粮备选", badge: "可选放", cls: "is-fodder" },
  safe_release: { label: "放心放生", badge: "可放生", cls: "is-safe" },
};

// 天赋 ID 前四位 -> 家园工种。不要解析中文 desc（存在错别字与重复字）。
const talentPrefixToLabor = {
  1001: 5,  // 耕作
  1002: 6,  // 浇水
  2001: 3,  // 伐木
  2003: 7,  // 采矿
  2004: 9,  // 照料（投食点 / 狩猎）
  2005: 4,  // 元素（元素祭坛）
  3003: 1,  // 燃火（熔炉 / 熔炼铺）
  3004: 2,  // 手工（制革）
  3005: 4,  // 元素（元素石炉）
  3006: 2,  // 手工（纺织）
  3007: 2,  // 手工（磨坊）
  8008: 11, // 锻造
};

function petTalentLaborId(talentId) {
  return talentPrefixToLabor[Math.floor(Number(talentId) / 10000)];
}

// 全局功能型天赋，不参与工种匹配。
const releaseFunctionTalents = { 5001: "促进孵化" };

// 乌尔的两个形态在本地图鉴中没有进化链，单独作为种子加入。
const releaseStarterSeeds = ["500258", "500244", "500261", "500020", "500072", "500356"];
const releaseStarterIds = new Set(releaseStarterSeeds.map(Number));

function setReleaseStarterFamilies(evolutionById) {
  for (const id of releaseStarterSeeds) {
    for (const stage of evolutionById.get(id) ?? []) releaseStarterIds.add(Number(stage.id));
  }
}

function defaultReleaseConfig() {
  return {
    exemptKeywords: ["主力", "家园", "牧场", "特殊"],
    // null = 按关键词自动匹配；数组（含空数组）= 用户显式勾选的结果。
    exemptBoxes: null,
    protectStarters: true,
    minGradeRank: 6,
    protectSSDim: true,
    protectDoubleS: true,
    minNonInnateGoldGenes: 2,
    laborTopN: 5,
    protectMatchedLv3Talent: true,
    matchedTalentLaborTopN: 15,
    minMountSpeedCoeff: 10300,
    protectFastestPerMount: true,
    keepOnePerSpecies: true,
    whitelistSpeciesIds: [],
  };
}

function loadReleaseConfig() {
  const config = defaultReleaseConfig();
  let saved = null;
  try {
    saved = JSON.parse(localStorage.getItem(releaseStorageKey) ?? "null");
    if (saved && typeof saved === "object") {
      for (const [key, fallback] of Object.entries(config)) {
        if (!(key in saved)) continue;
        const value = saved[key];
        if (Array.isArray(fallback)) {
          if (Array.isArray(value)) config[key] = value;
        } else if (typeof fallback === "number") {
          const number = Number(value);
          if (Number.isFinite(number)) config[key] = number;
        } else if (typeof fallback === "boolean") {
          config[key] = Boolean(value);
        }
      }
    }
  } catch {
    // 读取失败时使用默认值。
  }
  // exemptBoxes 的 null（关键词自动匹配）与 []（用户取消全部豁免）含义不同。
  config.exemptBoxes = Array.isArray(saved?.exemptBoxes) ? saved.exemptBoxes : null;
  if (!Array.isArray(config.whitelistSpeciesIds)) config.whitelistSpeciesIds = [];
  return config;
}

function saveReleaseConfig(config) {
  try {
    localStorage.setItem(releaseStorageKey, JSON.stringify(config));
  } catch {
    // 保存失败时仅本次会话生效。
  }
}

function releaseLaborThresholds(pets, topN) {
  const scores = new Map();
  for (const pet of pets) {
    for (const item of pet.labor_info ?? []) {
      const id = Number(item.laborId);
      if (!scores.has(id)) scores.set(id, []);
      scores.get(id).push(Number(item.laborGrade) || 0);
    }
  }
  const thresholds = new Map();
  for (const [id, list] of scores) {
    list.sort((a, b) => b - a);
    thresholds.set(id, list[Math.min(Math.max(topN, 1), list.length) - 1]);
  }
  return thresholds;
}

function releaseFastestMounts(pets) {
  const fastest = new Map();
  for (const pet of pets) {
    if (!(Number(pet.mount_speed) > 0)) continue;
    const current = fastest.get(pet.pet_id);
    if (!current ||
      Number(pet.mount_speed) > Number(current.mount_speed) ||
      (Number(pet.mount_speed) === Number(current.mount_speed) && Number(pet.grade) > Number(current.grade))) {
      fastest.set(pet.pet_id, pet);
    }
  }
  return fastest;
}

function releaseBoxExempt(name, config) {
  const box = String(name ?? "").trim();
  if (!box) return false;
  if (Array.isArray(config.exemptBoxes)) return config.exemptBoxes.includes(box);
  return (config.exemptKeywords ?? []).some(keyword => keyword && box.includes(keyword));
}

function releaseGoldGenes(pet, geneTable) {
  return (pet.genes ?? []).filter(gene =>
    Number(gene.pos) !== 1 && (Number(geneTable[String(gene.gene_id)]?.rarity) || 0) >= 5);
}

// 逐只判定。返回 { tier, reasons: [{ text, weak }] }
function judgeReleasePet(pet, context) {
  const {
    config, topLabor, topTalent, fastest, geneTable, geneNames,
    talentTable, rankNames, laborNames, whitelist,
  } = context;
  const reasons = [];
  const add = (text, weak = false) => reasons.push({ text, weak });

  // Level 1 —— 硬保护
  if (releaseBoxExempt(pet.box_name, config)) add("免检小屋");
  if (Number(pet.ranch_block_id) > 0) add("牧场在岗");
  if (pet.in_home_hub || Number(pet.work_build_id) > 0) add("劳作在岗");
  if (Number(pet.show_build_guid) > 0) add("展示台");
  if (pet.hero_id != null && String(pet.hero_id) !== "0" && String(pet.hero_id) !== "") add("已绑角色");
  if (Number(pet.mount_roulette_pos) > 0) add("坐骑轮盘");
  if (pet.is_lock) add("已锁定");
  if (Number(pet.special) > 0 || Number(pet.color) > 0 || pet.is_color || pet.is_flash || pet.is_special) add("异色/闪光/星彩");
  // 野外捕获的进化体也会自带阶数，rank 无法证明玩家投入过培养资源。
  if (Number(pet.favor_lv) >= 2) add(`好感 Lv.${pet.favor_lv}`);
  if ((pet.comprehension ?? []).some(item => item.feed_fruit)) add("已喂果子", true);
  const catchLv = Number(pet.catch_lv) || 0;
  const level = Number(pet.lv) || 0;
  if ((catchLv > 0 && level - catchLv >= 10) || (catchLv === 0 && level >= 30)) add("已手动练级", true);
  if (config.protectStarters && releaseStarterIds.has(Number(pet.pet_id))) add("御四家保留");
  if (whitelist.has(Number(pet.pet_id))) add("物种白名单");
  if (reasons.length) return { tier: "hard_protect", reasons };

  // Level 2 —— 价值保护
  const gradeRank = Number(pet.grade_rank) || 0;
  if (gradeRank >= config.minGradeRank) add(`总评 ${rankNames[String(gradeRank)] ?? gradeRank}`);
  const six = pet.comprehension ?? [];
  if (config.protectSSDim && six.some(item => Number(item.level) >= 8)) add("含 SS/SSS 资质");
  if (config.protectDoubleS && six.filter(item => Number(item.level) >= 7).length >= 2) add("双 S+ 资质");
  const gold = releaseGoldGenes(pet, geneTable);
  if (gold.length >= config.minNonInnateGoldGenes) add(`多金词条 (${gold.length})`);
  const labor = new Map((pet.labor_info ?? []).map(item => [Number(item.laborId), Number(item.laborGrade) || 0]));
  for (const [id, grade] of labor) {
    const threshold = topLabor.get(id);
    if (threshold != null && grade >= threshold) {
      add(`${laborNames[String(id)] ?? `工种${id}`}全仓前${config.laborTopN}(${grade})`);
    }
  }
  const optionalTalents = [];
  for (const talentId of pet.talent_ids ?? []) {
    const info = talentTable[String(talentId)];
    if (!(Number(info?.level) >= 3)) continue;
    const prefix = Math.floor(Number(talentId) / 10000);
    if (releaseFunctionTalents[prefix]) {
      optionalTalents.push(`功能天赋：${info.name ?? releaseFunctionTalents[prefix]} Lv.3`);
      continue;
    }
    const laborId = petTalentLaborId(talentId);
    const grade = labor.get(laborId);
    const threshold = topTalent.get(laborId);
    if (grade == null || threshold == null) continue;
    if (grade < threshold) {
      optionalTalents.push(`对口 Lv.3 天赋（非前${config.matchedTalentLaborTopN}）：${info.name ?? talentId}`);
    } else if (config.protectMatchedLv3Talent) {
      add(`对口 Lv.3 天赋：${info.name ?? talentId}`);
    } else {
      // 关闭“保护对口 Lv.3”时不能把这类奇波直接落到 safe_release：
      // 它仍然是可用的备选狗粮，应进入 fodder_optional。
      optionalTalents.push(`对口 Lv.3 天赋（前${config.matchedTalentLaborTopN}，未启用保护）：${info.name ?? talentId}`);
    }
  }
  if (Number(pet.mount_speed) > 0) {
    const speed = Number(pet.speed) || 0;
    if (speed >= config.minMountSpeedCoeff) add(`高速坐骑（移速系数 ${speed / 100}%）`);
    if (config.protectFastestPerMount && fastest.get(pet.pet_id) === pet) add("同种最快坐骑");
  }
  if (reasons.length) return { tier: "value_protect", reasons };

  // Level 3 —— 狗粮 / 备选
  // 说明：工种完全不匹配的错配天赋不保护、不进备选，直接落 safe_release。
  if (gold.length === 1) add(`单金词条：${geneNames[String(gold[0].gene_id)] ?? "卓越词条"}`);
  if (six.some(item => Number(item.level) === 7)) add("含单 S 资质");
  for (const talent of optionalTalents) add(talent);
  if (reasons.length) return { tier: "fodder_optional", reasons };

  return { tier: "safe_release", reasons: [] };
}

// 给每一行挂上 row.release = { tier, reasons }
function evaluateRelease(rows, data, config = loadReleaseConfig()) {
  const pets = rows.map(row => row.pet);
  const context = {
    config,
    topLabor: releaseLaborThresholds(pets, config.laborTopN),
    topTalent: releaseLaborThresholds(pets, config.matchedTalentLaborTopN),
    fastest: releaseFastestMounts(pets),
    geneTable: data?.gene_desc ?? {},
    geneNames: data?.gene_names ?? {},
    talentTable: data?.home_talents ?? {},
    rankNames: data?.comprehension_rank_names ?? {},
    laborNames: data?.labor_names ?? {},
    whitelist: new Set((config.whitelistSpeciesIds ?? []).map(Number)),
  };
  for (const row of rows) row.release = judgeReleasePet(row.pet, context);

  // 第 2.5 步：物种独苗保底
  if (config.keepOnePerSpecies) {
    const bySpecies = new Map();
    for (const row of rows) {
      if (!bySpecies.has(row.pet.pet_id)) bySpecies.set(row.pet.pet_id, []);
      bySpecies.get(row.pet.pet_id).push(row);
    }
    for (const group of bySpecies.values()) {
      if (group.some(row => row.release.tier === "hard_protect" || row.release.tier === "value_protect")) continue;
      // 个别个体可能缺 pet_talent_id，先归一成 0，避免 NaN 让整条比较链失效。
      const num = value => {
        const n = Number(value);
        return Number.isFinite(n) ? n : 0;
      };
      const better = (a, b) =>
        (num(b.pet_talent_id) - num(a.pet_talent_id)) ||
        (num(b.grade) - num(a.grade)) ||
        (num(b.lv) - num(a.lv));
      let best = group[0];
      for (const row of group) {
        if (better(best.pet, row.pet) > 0) best = row;
      }
      best.release = {
        tier: "hard_protect",
        reasons: [...best.release.reasons, { text: "物种保底留1只", weak: false }],
      };
    }
  }
  return rows;
}

function releaseConfigSummary(config, rankNames = {}) {
  const grade = rankNames[String(config.minGradeRank)] ?? config.minGradeRank;
  const parts = [`总评≥${grade}`, `工种前${config.laborTopN}`];
  if (config.protectStarters) parts.unshift("御四家保留");
  if (config.protectMatchedLv3Talent) parts.push(`对口天赋前${config.matchedTalentLaborTopN}`);
  if (config.protectSSDim) parts.push("SS 资质");
  if (config.protectDoubleS) parts.push("双 S");
  if (config.protectFastestPerMount) parts.push("最快坐骑");
  if (config.keepOnePerSpecies) parts.push("独苗保底");
  parts.push(`金词条≥${config.minNonInnateGoldGenes}`);
  const whitelist = (config.whitelistSpeciesIds ?? []).length;
  if (whitelist) parts.push(`白名单 ${whitelist} 种`);
  return parts.join(" · ");
}
