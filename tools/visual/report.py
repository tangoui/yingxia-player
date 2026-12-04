"""Crop shared poster fixtures and compare two headless RGBA renderings."""

import html
import json
from pathlib import Path
import sys

from PIL import Image, ImageChops


def unpack_art(report):
    art = report / "art"
    sheets = json.loads((art / "sheets.json").read_text())
    for index, items in enumerate(sheets):
        with Image.open(art / f"sheet-{index}.png") as sheet:
            for cell, (name, width, height) in enumerate(items):
                x, y = cell % 3 * 480, cell // 3 * 420
                sheet.crop((x, y, x + width, y + height)).save(art / f"{name}.png")


def compare(report, baseline):
    references = sorted((report / "prototype").glob("*.png"))
    if not references:
        raise ValueError("No prototype screenshots")
    old = json.loads((baseline / "scores.json").read_text()) if baseline else {}
    for folder in ["pair", "heat"]:
        (report / folder).mkdir(exist_ok=True)
    scores, rows, sections = {}, [], []
    for ref in references:
        name = ref.stem
        with Image.open(ref) as image:
            reference = image.convert("RGB")
        with Image.open(report / "tango" / ref.name) as image:
            actual = image.convert("RGB")
        if reference.size != actual.size:
            raise ValueError(f"{name}: {reference.size} != {actual.size}")
        width, height = reference.size
        diff = ImageChops.difference(reference, actual)
        red, green, blue = diff.split()
        delta = ImageChops.lighter(red, ImageChops.lighter(green, blue))
        histogram = delta.histogram()
        pixels = width * height
        score = 100 * sum(histogram[9:]) / pixels
        scores[name] = {
            "changed_pct": round(score, 3),
            "exact_changed_pct": round(100 * (pixels - histogram[0]) / pixels, 3),
            "mean_max_rgb_delta": round(sum(i * n for i, n in enumerate(histogram)) / pixels, 3),
        }
        pair = Image.new("RGB", (width * 2, height))
        pair.paste(reference, (0, 0))
        pair.paste(actual, (width, 0))
        pair.save(report / "pair" / ref.name, compress_level=3)
        heat = Image.merge("RGB", (
            delta.point(lambda value: min(255, value * 5)),
            delta.point(lambda value: max(0, min(255, (value - 36) * 2))),
            delta.point(lambda value: max(0, min(255, (value - 128) * 2))),
        ))
        heat.save(report / "heat" / ref.name, compress_level=3)
        safe = html.escape(name)
        before = old.get(name)
        before_label = f'{before["changed_pct"]:.2f}%' if before else "—"
        rows.append(f'<tr><th><a href="#{safe}">{safe}</a></th><td>{before_label}</td><td>{score:.2f}%</td><td>{scores[name]["mean_max_rgb_delta"]:.2f}</td></tr>')
        sections.append(f'<section id="{safe}"><h2>{safe}</h2><p>原型在左，Tango 在右</p>'
                        f'<a href="pair/{safe}.png"><img loading="lazy" src="pair/{safe}.png" alt="并排截图"></a>'
                        f'<p>像素差异热力图</p><a href="heat/{safe}.png"><img loading="lazy" src="heat/{safe}.png" alt="差异热力图"></a></section>')

    (report / "scores.json").write_text(json.dumps(scores, indent=2) + "\n")
    (report / "index.html").write_text(
        '<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width">'
        '<title>影匣视觉对照</title><style>body{margin:auto;max-width:1480px;padding:24px;background:#0c0d10;color:#eef0f4;'
        'font:15px/1.55 system-ui,sans-serif}a{color:#ff9a64}th,td{padding:4px 16px;text-align:left}h2{margin-bottom:0}'
        'img{display:block;width:100%;height:auto}section{margin-top:36px;border-top:1px solid #333843}</style>'
        '<h1>影匣视觉对照</h1><p>1360 × 860 逻辑像素，倍率 2。'
        '任一 RGB 通道相差超过 8 的像素计入差异比例。热力图亮度随最大通道差异增加。</p>'
        '<table><thead><tr><th>页面</th><th>对齐前</th><th>本次</th><th>最大通道差平均值</th></tr></thead>'
        '<tbody>' + ''.join(rows) + '</tbody></table>' + ''.join(sections) + '</html>',
        encoding="utf-8",
    )


if __name__ == "__main__":
    mode, directory, *args = sys.argv[1:]
    report = Path(directory)
    if mode == "art":
        unpack_art(report)
    elif mode == "compare":
        compare(report, Path(args[0]) if args and args[0] else None)
    else:
        raise ValueError(f"Unknown command: {mode}")
