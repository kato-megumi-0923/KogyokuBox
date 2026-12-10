#!/usr/bin/env python3
"""根据客户端 captureCropFor 算法离线预裁切所有捕捉点小地图 WebP。"""

from __future__ import annotations

import argparse
import json
import math
import os
import subprocess
import tempfile
from collections import OrderedDict
from pathlib import Path

from PIL import Image

TILE_SIZE = 2048


def rnd(value: float) -> int:
    """对齐 Go 的 math.Round：正数 half-up，而不是 Python 的银行家舍入。"""
    return int(math.floor(value + 0.5))


class TileCache:
    def __init__(self, maps_dir: Path, limit: int = 6) -> None:
        self.maps_dir = maps_dir
        self.limit = limit
        self._cache: OrderedDict[Path, Image.Image | None] = OrderedDict()

    def load(self, rel_path: str) -> Image.Image | None:
        full = self.maps_dir / rel_path
        if full in self._cache:
            self._cache.move_to_end(full)
            return self._cache[full]
        if not full.exists():
            image = None
        else:
            with Image.open(full) as source:
                image = source.convert("RGBA")
        self._cache[full] = image
        if len(self._cache) > self.limit:
            self._cache.popitem(last=False)
        return image


def export_specs(repo_root: Path) -> list[dict]:
    with tempfile.NamedTemporaryFile(
        prefix="kogyoku-crops-", suffix=".json", delete=False
    ) as temporary:
        spec_path = Path(temporary.name)
    try:
        env = os.environ.copy()
        env["KOGYOKU_EXPORT_CROPS"] = str(spec_path)
        subprocess.run(
            [
                "go",
                "test",
                "-count=1",
                "-run",
                "^TestExportCaptureCropSpecs$",
                "./internal/app",
            ],
            cwd=repo_root,
            env=env,
            check=True,
        )
        return json.loads(spec_path.read_text(encoding="utf-8"))
    finally:
        spec_path.unlink(missing_ok=True)


def render_crop(spec: dict, cache: TileCache, dst_w: int, dst_h: int) -> Image.Image | None:
    map_id = spec["mapId"]
    size = float(spec["size"])
    cx, cy = float(spec["x"]), float(spec["y"])
    cw, ch = float(spec["w"]), float(spec["h"])

    canvas = Image.new("RGBA", (dst_w, dst_h), (0, 0, 0, 0))
    scale_x = dst_w / cw
    scale_y = dst_h / ch
    painted = False

    def paste_patch(patch: Image.Image, target: tuple[int, int], at: tuple[int, int]) -> None:
        if patch.size != target:
            patch = patch.resize(target, Image.Resampling.LANCZOS)
        canvas.paste(patch, at)

    if size <= TILE_SIZE:
        source = cache.load(f"{map_id}.webp")
        if source is not None:
            ratio = source.width / size
            box = (
                max(0, rnd(cx * ratio)),
                max(0, rnd(cy * ratio)),
                min(source.width, rnd((cx + cw) * ratio)),
                min(source.height, rnd((cy + ch) * ratio)),
            )
            if box[2] > box[0] and box[3] > box[1]:
                paste_patch(source.crop(box), (dst_w, dst_h), (0, 0))
                painted = True
    else:
        first_col = math.floor(cx / TILE_SIZE)
        last_col = math.floor((cx + cw - 0.01) / TILE_SIZE)
        first_row = math.floor(cy / TILE_SIZE)
        last_row = math.floor((cy + ch - 0.01) / TILE_SIZE)

        for row in range(first_row, last_row + 1):
            for col in range(first_col, last_col + 1):
                tile_x = col * TILE_SIZE
                tile_y = row * TILE_SIZE
                source = cache.load(f"detail/{map_id}-{col}-{row}.webp")
                if source is None:
                    continue
                ratio = source.width / TILE_SIZE
                left = max(cx, tile_x)
                top = max(cy, tile_y)
                right = min(cx + cw, tile_x + TILE_SIZE)
                bottom = min(cy + ch, tile_y + TILE_SIZE)
                if right <= left or bottom <= top:
                    continue

                source_box = (
                    max(0, rnd((left - tile_x) * ratio)),
                    max(0, rnd((top - tile_y) * ratio)),
                    min(source.width, rnd((right - tile_x) * ratio)),
                    min(source.height, rnd((bottom - tile_y) * ratio)),
                )
                if source_box[2] <= source_box[0] or source_box[3] <= source_box[1]:
                    continue

                dst_x0 = max(0, rnd((left - cx) * scale_x))
                dst_y0 = max(0, rnd((top - cy) * scale_y))
                dst_x1 = min(dst_w, rnd((right - cx) * scale_x))
                dst_y1 = min(dst_h, rnd((bottom - cy) * scale_y))
                if dst_x1 <= dst_x0 or dst_y1 <= dst_y0:
                    continue

                # 1020×650 的裁切框按 1:1 拼接多张瓦片；只有大跨度裁切才 resize。
                paste_patch(
                    source.crop(source_box),
                    (dst_x1 - dst_x0, dst_y1 - dst_y0),
                    (dst_x0, dst_y0),
                )
                painted = True

    return canvas if painted else None


def save_atomic(image: Image.Image, out_path: Path, quality: int) -> int:
    temporary = out_path.with_name(out_path.name + ".tmp")
    try:
        image.save(temporary, format="WEBP", quality=quality, method=6)
        os.replace(temporary, out_path)
    finally:
        temporary.unlink(missing_ok=True)
    return out_path.stat().st_size


def main() -> int:
    parser = argparse.ArgumentParser(description="离线预裁切图鉴捕捉点地图")
    parser.add_argument("--maps-dir", default="assets/maps-source", help="原始地图目录")
    parser.add_argument("--out-dir", default="assets/data/capture-crops", help="输出目录")
    parser.add_argument("--width", type=int, default=1020, help="输出宽度")
    parser.add_argument("--height", type=int, default=650, help="输出高度")
    parser.add_argument("--quality", type=int, default=48, help="WebP 质量（1-100）")
    args = parser.parse_args()

    repo_root = Path(__file__).resolve().parent.parent
    maps_dir = (repo_root / args.maps_dir).resolve()
    out_dir = (repo_root / args.out_dir).resolve()
    if not maps_dir.is_dir():
        print(f"原始地图目录不存在: {maps_dir}")
        return 1
    out_dir.mkdir(parents=True, exist_ok=True)

    specs = export_specs(repo_root)
    cache = TileCache(maps_dir)
    expected: set[str] = set()
    missing: list[str] = []
    generated = 0
    total_bytes = 0

    for stale in out_dir.glob("*.tmp"):
        stale.unlink(missing_ok=True)

    for spec in specs:
        filename = f"{spec['key']}.webp"
        expected.add(filename)
        image = render_crop(spec, cache, args.width, args.height)
        if image is None:
            missing.append(spec["key"])
            continue
        total_bytes += save_atomic(image, out_dir / filename, args.quality)
        generated += 1

    if missing:
        print(f"缺少底图或无法裁切 {len(missing)} 张：")
        for key in missing[:20]:
            print(f"  {key}")
        if len(missing) > 20:
            print(f"  ... 其余 {len(missing) - 20} 张")
        return 1

    removed = 0
    for existing in out_dir.glob("*.webp"):
        if existing.name not in expected:
            existing.unlink()
            removed += 1

    print(
        f"完成: 生成 {generated}/{len(specs)} 张 "
        f"({args.width}x{args.height}, q={args.quality}), "
        f"总计 {total_bytes / 1024 / 1024:.2f} MB, 清理过期文件 {removed} 个"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
