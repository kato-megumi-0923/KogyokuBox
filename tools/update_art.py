import argparse
import io
import json
from concurrent.futures import ThreadPoolExecutor
from urllib.parse import urlsplit
from urllib.request import Request, urlopen

from PIL import Image

from catalog import DATA_FILE, PROJECT

ART_DIR = PROJECT / "assets" / "data" / "art"


def download(row):
    path = ART_DIR / f'{row["id"]}.png'
    if path.exists():
        return None
    url = row.get("art") or ""
    if urlsplit(url).hostname != "promilia.wiki":
        return row["id"]
    try:
        request = Request(url, headers={"User-Agent": "Mozilla/5.0"})
        with urlopen(request, timeout=12) as response:
            original = Image.open(io.BytesIO(response.read())).convert("RGBA")
        box = original.getchannel("A").getbbox()
        if box is None:
            return row["id"]
        art = original.crop(box)
        art.thumbnail((160, 156), Image.Resampling.LANCZOS)
        temporary = path.with_suffix(".tmp")
        art.save(temporary, format="PNG", optimize=True)
        temporary.replace(path)
    except (OSError, ValueError):
        return row["id"]
    return None


def main():
    parser = argparse.ArgumentParser(description="缓存奇波图鉴插画")
    parser.parse_args()
    rows = json.loads(DATA_FILE.read_text(encoding="utf-8"))["items"]
    ART_DIR.mkdir(parents=True, exist_ok=True)
    with ThreadPoolExecutor(max_workers=6) as pool:
        missing = [identifier for identifier in pool.map(download, rows) if identifier]
    print(f"插画缓存 {len(rows) - len(missing)} / {len(rows)}")
    if missing:
        parser.exit(1, "以下数据 ID 缺少插画：" + "、".join(missing) + "\n")


if __name__ == "__main__":
    main()
