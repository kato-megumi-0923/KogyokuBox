"""Refresh the offline Flis map from BWiki's public release layer."""

from collections import defaultdict
from html.parser import HTMLParser
import json
import math
from pathlib import Path
import re
from urllib.parse import quote
from urllib.request import urlopen


DATA = Path(__file__).resolve().parent.parent / "assets" / "data"
MAP_ID = "tc-101000"
WIKI = "https://wiki.biligame.com/ap/"


class Sections(HTMLParser):
    def __init__(self, html, *ids):
        super().__init__()
        self.content = {key: [] for key in ids}
        self.active = None
        self.feed(html)

    def handle_starttag(self, tag, attrs):
        element_id = dict(attrs).get("id")
        if tag == "div" and element_id in self.content:
            self.active = element_id

    def handle_endtag(self, tag):
        if tag == "div":
            self.active = None

    def handle_data(self, text):
        if self.active:
            self.content[self.active].append(text)

    def text(self, key):
        return "".join(self.content[key]).strip()


def fetch(url):
    with urlopen(url, timeout=30) as response:
        return response.read().decode("utf-8")


def local_data(name):
    return json.loads((DATA / f"{name}.json").read_text(encoding="utf-8"))[MAP_ID]


def map_position(point):
    coords = [round(4096 + point[axis], 1) for axis in ("x", "y")]
    if not all(0 <= axis <= 8192 for axis in coords):
        raise ValueError(f"Flis point outside the base map: {point}")
    return coords


def inside(x, y, outline):
    contains = False
    previous_y, previous_x = outline[-1]
    for current_y, current_x in outline:
        if (current_y > y) != (previous_y > y):
            crossing = (previous_x - current_x) * (y - current_y) / (previous_y - current_y) + current_x
            if x < crossing:
                contains = not contains
        previous_y, previous_x = current_y, current_x
    return contains


def classify_layer(category, mark_type):
    if category == "奇波-可星结":
        return "可星结奇波"
    if category in ("奇波-完全体", "奇波-首领"):
        return "头目"
    if category.startswith("采集物-"):
        return category.replace("-", "·", 1)
    return {
        3: "奇波对决", 10: "普通奇波蛋", 11: "书籍", 302: "挑战",
        304: "奇波解谜", 305: "乌咪",
    }.get(mark_type, category if category == "宝箱" else "其他玩法")


def main():
    page = Sections(fetch(WIKI + quote("弗利斯大地图")), "categoryData", "textLayerData")
    categories = {str(item["markType"]): item for item in json.loads(page.text("categoryData"))["data"]}
    point_page = Sections(fetch(WIKI + "Data:Map/fls/point.json"), "mapPointData")
    content = re.sub(r":Data:[^:]{0,30}/json", ":[]", point_page.text("mapPointData"))
    points = json.loads(re.sub(r'([,{]\s*)(\d+):', r'\1"\2":', content))
    live = [
        (int(key), categories[key], point)
        for key, group in points.items() for point in group
        if point.get("layer") == "G" and point.get("point")
    ]
    if not live or len({point["id"] for _, _, point in live}) != len(live):
        raise ValueError("Empty layer or duplicate BWiki point IDs")

    # These boundaries drive the existing area filter. They add no point coordinates.
    boundaries = fetch("https://promilia.wiki/interactive-map/js/region-exploration-data.js")
    regions = json.loads(boundaries.split("=", 1)[1].strip().rstrip(";"))["maps"][MAP_ID]
    old_landmarks = local_data("map-landmarks")["points"]
    old_exploration = local_data("map-exploration")
    match_groups = defaultdict(list)
    for point in old_landmarks + old_exploration:
        match_groups[point.get("layer") or point["landmark"]].append(point)

    labels = [
        {"name": label["text"], "map": map_position(label["point"]), "kind": "region"}
        for label in json.loads(page.text("textLayerData")).get("G", [])
    ]
    label_names = {label["name"] for label in labels}
    landmarks, exploration = [], []
    captures = defaultdict(dict)
    used_legacy_ids = set()
    for mark_type, category, point in live:
        x, y = xy = map_position(point["point"])
        if mark_type in (1, 13):
            landmark = "teleport"
        elif mark_type in (4, 6, 8, 9, 201, 202, 203, 206, 207, 208, 210):
            landmark = "place"
        else:
            landmark = None
        layer = classify_layer(category["type"], mark_type) if not landmark else None
        nearby = [
            old for old in match_groups[landmark or layer]
            if math.dist(xy, old["map"]) < (1 if layer else 2)
        ]
        legacy = nearby[0] if len(nearby) == 1 and nearby[0]["id"] not in used_legacy_ids else None
        if legacy:
            used_legacy_ids.add(legacy["id"])
        region = next((region["name"] for region in regions if inside(x, y, region["outline"])), None)
        row = {
            "id": legacy["id"] if legacy else f"bwiki:{point['id']}",
            "map": xy,
            "position": legacy["position"] if legacy else [
                round((x - 2129.92) / 3.2768, 2), None, round((y - 2129.92) / 3.2768, 2),
            ],
            "type": point.get("title") or category["markTypeName"],
        }
        if landmark:
            row["landmark"] = landmark
            if legacy:
                row.update((key, legacy[key]) for key in ("category", "icon") if key in legacy)
            elif landmark == "teleport":
                row["icon"] = "teleport" if mark_type == 1 else "minor-teleport"
            landmarks.append(row)
            if mark_type in (1, 13) and point.get("title"):
                name = point["title"].removesuffix("·星脉节点")
                if name not in label_names:
                    labels.append({"name": name, "map": xy, "kind": "local", "atNode": True})
                    label_names.add(name)
            continue

        row.update(layer=layer, region=legacy.get("region", region) if legacy else region)
        text = point.get("text", "")
        if layer == "头目" and text:
            row["type"] = text
        if layer == "可星结奇波" and text:
            row["appearance"] = f"BWiki 出现记录 {text}"
        exploration.append(row)
        if layer in ("可星结奇波", "头目"):
            zone = f"弗利斯·{row['region']}" if row["region"] else "弗利斯"
            group = captures[str(mark_type)].setdefault(zone, {"name": zone, "mapId": MAP_ID, "points": []})
            group["points"].append({key: value for key, value in row.items() if key not in ("layer", "region")})

    output = {"landmarks": landmarks, "exploration": exploration, "captures": captures, "labels": labels}
    assert len(landmarks) + len(exploration) == len(live)
    (DATA / "bwiki-flis.json").write_text(json.dumps(output, ensure_ascii=False, separators=(",", ":")) + "\n",
                                         encoding="utf-8")
    print(f"{len(live)} points, {len(labels)} labels, {len(used_legacy_ids)} verified legacy matches")


if __name__ == "__main__":
    main()
