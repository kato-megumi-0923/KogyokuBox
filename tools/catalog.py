import json
from pathlib import Path

PROJECT = Path(__file__).resolve().parent.parent
DATA_FILE = PROJECT / "assets" / "data" / "catalog.json"
SOURCE = "https://promilia.wiki/pet"

FACETS = (
    "元素", "对决标签", "阶段", "家园工种", "战斗定位", "获得印记", "消耗印记",
    "捕捉地图", "骑乘类型", "种族", "体型", "异色", "特殊", "牧场产物", "击杀掉落",
)


def apply_catalog_details(row):
    facets = row["facets"]
    facets["奇波类型"] = ["BOSS" if "超限体" in facets["阶段"] else "普通"]


def write_json(path, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(".tmp")
    temporary.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    temporary.replace(path)
