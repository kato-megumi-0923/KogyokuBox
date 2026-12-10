import argparse
import json
import re
import urllib.parse
import urllib.request
from pathlib import Path

from catalog import DATA_FILE, PROJECT, write_json

EVOLUTIONS_FILE = PROJECT / "assets" / "data" / "evolutions.json"
BWIKI_API = "https://wiki.biligame.com/ap/api.php"

# BWIKI 尚未收录的 3 条进化线（按游戏图鉴编号与连续 ID 补齐）
FALLBACK_EDGES = {
    "500896": {"next": "500897"},  # 蒜绒 -> 蒜鸟
    "500932": {"next": "500933"},  # 耶罗达 -> 黄羽阿尔比
    "500319": {"next": "500320"},  # 笑般若 -> 嗔怨坊
    "500320": {"next": "500321"},  # 嗔怨坊 -> 狱鬼面
}


def fetch_bwiki_fields(names):
    found = {}
    for index in range(0, len(names), 40):
        batch = names[index:index + 40]
        url = f"{BWIKI_API}?" + urllib.parse.urlencode({
            "action": "query",
            "prop": "revisions",
            "rvprop": "content",
            "titles": "|".join(batch),
            "format": "json",
        })
        request = Request = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
        with urllib.request.urlopen(request, timeout=20) as response:
            payload = json.loads(response.read().decode("utf-8"))
        for page in payload.get("query", {}).get("pages", {}).values():
            if "missing" in page or "revisions" not in page:
                continue
            text = page["revisions"][0]["*"]
            fields = {}
            for match in re.finditer(r"^\s*\|([^=\n]+)=(.*)$", text, re.M):
                key, value = match.group(1).strip(), match.group(2).strip()
                if key in ("id", "名称", "阶段", "进化系列", "进化下级", "进化下级材料", "进化下级等级") and value:
                    fields[key] = value
            found[page["title"]] = fields
    return found


def build_evolutions(catalog):
    items = catalog["items"]
    by_id = {row["id"]: row for row in items}
    by_name = {}
    for row in items:
        by_name.setdefault(row["name"], []).append(row)

    bwiki = fetch_bwiki_fields(list(by_name.keys()))

    edges = {}
    for row in items:
        row_id = row["id"]
        if row_id in FALLBACK_EDGES:
            edges[row_id] = dict(FALLBACK_EDGES[row_id])
            continue
        meta = bwiki.get(row["name"])
        if not meta or not meta.get("进化下级"):
            continue
        next_name = meta["进化下级"]
        candidates = by_name.get(next_name, [])
        if not candidates:
            continue
        # 同名变体（如 12 苗鸡 / 12A 苗鸡）按编号后缀匹配对应的下级
        suffix = re.sub(r"^\d+", "", row["number"])
        target = next((c for c in candidates if re.sub(r"^\d+", "", c["number"]) == suffix), candidates[0])
        edge = {"next": target["id"]}
        level_text = meta.get("进化下级等级", "")
        if level_text.isdigit():
            edge["level"] = int(level_text)
        material = meta.get("进化下级材料", "").strip()
        if material:
            edge["material"] = material
        edges[row_id] = edge

    incoming = {edge["next"] for edge in edges.values()}
    chains = []
    visited = set()
    ordered = sorted(items, key=lambda r: (int(re.match(r"\d+", r["number"]).group(0)), r["number"]))
    for row in ordered:
        row_id = row["id"]
        if row_id in incoming or row_id not in edges or row_id in visited:
            continue
        chain = []
        current = row_id
        while current and current not in visited:
            visited.add(current)
            node = {"id": current}
            edge = edges.get(current)
            if edge:
                if "level" in edge:
                    node["level"] = edge["level"]
                if "material" in edge:
                    node["material"] = edge["material"]
                chain.append(node)
                current = edge["next"] if edge["next"] in by_id else None
            else:
                chain.append(node)
                current = None
        if len(chain) > 1:
            chains.append(chain)

    return {"source": "https://wiki.biligame.com/ap/", "chains": chains}


def main():
    parser = argparse.ArgumentParser(description="更新本地奇波进化路线数据")
    parser.parse_args()
    catalog = json.loads(DATA_FILE.read_text(encoding="utf-8"))
    data = build_evolutions(catalog)
    write_json(EVOLUTIONS_FILE, data)
    total_nodes = sum(len(chain) for chain in data["chains"])
    print(f"已写入 {len(data['chains'])} 条进化路线，覆盖 {total_nodes} / {len(catalog['items'])} 种奇波")


if __name__ == "__main__":
    main()
