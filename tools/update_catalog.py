import argparse
import base64
import gzip
import json
import re
from pathlib import Path
from urllib.parse import urljoin
from urllib.request import Request, urlopen

from catalog import DATA_FILE, FACETS, SOURCE, apply_catalog_details, write_json

CAPTURE_MAPS = {"新芽山谷": "tc-100000", "弗利斯": "tc-101000"}
MAP_SOURCE = "https://promilia.wiki/interactive-map/"


def read_url(url):
    request = Request(url, headers={"User-Agent": "Mozilla/5.0"})
    with urlopen(request, timeout=20) as response:
        return response.read().decode("utf-8")


def contains_point(outline, lat, lng):
    inside = False
    for (a_lat, a_lng), (b_lat, b_lng) in zip(outline, outline[1:] + outline[:1]):
        if (a_lat > lat) != (b_lat > lat):
            crossing = a_lng + (b_lng - a_lng) * (lat - a_lat) / (b_lat - a_lat)
            if lng < crossing:
                inside = not inside
    return inside


def add_capture_locations(catalog):
    script = read_url(urljoin(MAP_SOURCE, "js/region-exploration-data.js"))
    boundaries = json.loads(script.split("=", 1)[1].strip().removesuffix(";"))
    version = str(boundaries["resourceVersion"])
    if not re.search(rf"\b{re.escape(version)}\b", catalog["version"]):
        raise ValueError("地图区域与图鉴的资源版本不一致")

    for name, map_id in CAPTURE_MAPS.items():
        script = read_url(urljoin(MAP_SOURCE, f"data/cn-{version}/{map_id}.js"))
        arguments = script.split(".receive(", 1)[1].split(");", 1)[0]
        atlas_id, payload = json.loads(f"[{arguments}]")
        atlas = json.loads(gzip.decompress(base64.b64decode(payload)))
        if atlas_id != map_id or atlas["sourceVersion"] != f"CN-PC-{version}":
            raise ValueError(f"捕捉地图版本不符：{name}")

        regions = boundaries["maps"][map_id]
        by_pet = {}
        for point in atlas["points"]:
            entries = point.get("capture", {}).get("entries", [])
            if not entries or not point.get("map"):
                continue
            coords = point["map"]
            matches = [region["name"] for region in regions
                       if contains_point(region["outline"], coords["lat"], coords["lng"])]
            if len(matches) == 1:
                for entry in entries:
                    by_pet.setdefault(str(entry["petId"]), set()).add(matches[0])

        for row in catalog["items"]:
            for region in row["captureRegions"]:
                if region["name"] == name:
                    region.pop("location", None)
                    locations = by_pet.get(row["id"], set())
                    if locations:
                        region["locations"] = [area["name"] for area in regions if area["name"] in locations]
                    else:
                        region.pop("locations", None)


def extract_catalog(html, existing_screenshots):
    chunks = []
    for match in re.finditer(r"self\.__next_f\.push\((\[.*?\])\)</script>", html):
        chunk = json.loads(match[1])
        if len(chunk) > 1 and chunk[0] == 1:
            chunks.append(chunk[1])
    payload = "".join(chunks)
    if '"initialItems":' not in payload:
        raise ValueError("找不到图鉴列表，资料站页面结构可能已更新")
    items, _ = json.JSONDecoder().raw_decode(payload.split('"initialItems":', 1)[1])
    if not items or not set(FACETS).issubset({name for row in items for name in row["facets"]}):
        raise ValueError("图鉴筛选字段不完整")

    version = re.search(r'"eyebrow":"PET · ([^"]+)"', payload)
    if version is None:
        raise ValueError("无法识别图鉴数据版本")
    count = re.search(r'"id":"pet","label":"奇波"[^{}]*"count":(\d+)', payload)
    if count is None or len(items) != int(count[1]) or len({row["id"] for row in items}) != len(items):
        raise ValueError("图鉴条目数量与来源不符")

    result = []
    for item in items:
        comparison = item.get("petComparison") or {}
        regions = []
        for name in item["facets"].get("捕捉地图", []):
            map_id = CAPTURE_MAPS.get(name)
            regions.append({
                "name": name,
                "mapUrl": urljoin(SOURCE, f'/map?map={map_id}&pet={item["id"]}') if map_id else None,
                "screenshot": existing_screenshots.get((item["id"], name)),
            })
        result.append({
            "id": item["id"],
            "name": item["title"],
            "number": item["iconographyNumber"],
            "art": urljoin(SOURCE, item["image"]["url"]) if item.get("image") else None,
            "facets": {name: item["facets"].get(name, []) for name in FACETS},
            "labor": comparison.get("labor", []),
            "ranch": comparison.get("ranch", []),
            "mount": comparison.get("mount"),
            "captureRegions": regions,
        })
    for row in result:
        apply_catalog_details(row)
    return {"source": SOURCE, "version": version[1], "items": result}


def main():
    parser = argparse.ArgumentParser(description="更新本地奇波图鉴快照")
    parser.add_argument("--html", type=Path, help="从已下载的图鉴网页更新")
    args = parser.parse_args()
    try:
        if args.html:
            html = args.html.read_text(encoding="utf-8")
        else:
            html = read_url(SOURCE)
        previous = json.loads(DATA_FILE.read_text(encoding="utf-8"))["items"] if DATA_FILE.exists() else []
        screenshots = {
            (row["id"], region["name"]): region["screenshot"]
            for row in previous
            for region in row.get("captureRegions", [])
            if region.get("screenshot")
        }
        catalog = extract_catalog(html, screenshots)
        add_capture_locations(catalog)
        write_json(DATA_FILE, catalog)
    except (OSError, ValueError, KeyError, TypeError, IndexError) as error:
        parser.exit(1, f"更新失败，已保留原数据：{error}\n")
    print(f"已更新 {len(catalog['items'])} 条奇波图鉴记录 · {catalog['version']}")


if __name__ == "__main__":
    main()
