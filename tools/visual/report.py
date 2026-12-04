"""Crop shared poster fixtures and compare two headless RGBA renderings."""

import html
import json
import os
from pathlib import Path
import sys
from statistics import mean

from PIL import Image, ImageChops


def unpack_art(report):
    art = report / "art"
    manifest = json.loads((art / "sheets.json").read_text())
    scale = manifest["scale"]
    for index, items in enumerate(manifest["sheets"]):
        with Image.open(art / f"sheet-{index}.png") as sheet:
            for cell, (name, width, height) in enumerate(items):
                x, y = cell % 3 * 480, cell // 3 * 420
                box = tuple(coordinate * scale for coordinate in (x, y, x + width, y + height))
                sheet.crop(box).save(art / f"{name}.png")


def check_bounds(expected, actual, references, destination):
    failures, states = [], {}
    for name in references:
        errors, count, worst = [], 0, 0
        for selector, rectangles in expected[name].items():
            measured = actual.get(name, {}).get(selector, [])
            for index, reference in enumerate(rectangles):
                count += 1
                control = f"{selector}[{index + 1}]"
                if index >= len(measured):
                    errors.append({"control": control, "expected": reference, "actual": None})
                    continue
                got = measured[index]
                delta = max(abs(a - b) for a, b in zip(got, reference, strict=True))
                worst = max(worst, delta)
                if delta > 2:
                    errors.append({"control": control, "expected": reference, "actual": got, "delta": round(delta, 3)})
        states[name] = {"measured": count, "failed": len(errors), "max_delta": round(worst, 3), "failures": errors}
        failures.extend((name, error) for error in errors)
    destination.write_text(json.dumps(states, indent=2) + "\n")
    for page, error in failures:
        detail = "missing" if error["actual"] is None else f'{error["delta"]:.2f}px'
        print(f'{destination.stem} {page} {error["control"]}: {detail}; '
              f'expected {error["expected"]}, got {error["actual"]}', file=sys.stderr)
    return states, len(failures)


def compare(report, baseline):
    references = sorted((report / "prototype").glob("*.png"))
    if not references:
        raise ValueError("No prototype screenshots")
    old = json.loads((baseline / "scores.json").read_text()) if baseline else {}
    names = [ref.stem for ref in references]
    actual_bounds = json.loads((report / "tango" / "bounds.json").read_text())
    expected_bounds = json.loads((report / "prototype" / "bounds.json").read_text())
    positions, bound_failures = check_bounds(expected_bounds, actual_bounds, names, report / "positions.json")
    expected_count = 38
    original = [name for name in names if not name.endswith("-interaction")]
    extra = [name for name in names if name.endswith("-interaction")]
    if len(original) != expected_count or len(extra) != expected_count:
        raise ValueError(f"Expected {expected_count} original states and {expected_count} interaction states")
    if baseline and set(old) != set(original):
        raise ValueError("First-round states differ from the original state list")
    first_round_positions = ""
    if baseline:
        baseline_bounds = json.loads((baseline / "prototype" / "bounds.json").read_text())
        first_round, first_round_failures = check_bounds(
            baseline_bounds, actual_bounds, original, report / "positions-first-round.json")
        first_round_positions = '<p><a href="positions-first-round.json">第一轮原型坐标复核</a></p>'
        count = sum(state["measured"] for state in first_round.values())
        print(f"First-round bounds {count} checks, {first_round_failures} failures")
        bound_failures += first_round_failures
    score_failures = []
    duplicate_interactions = []
    for folder in ["pair", "heat"]:
        (report / folder).mkdir(exist_ok=True)
    scores, rows, sections = {}, [], []
    for ref in references:
        name = ref.stem
        with Image.open(ref) as image:
            reference = image.convert("RGB")
        with Image.open(report / "tango" / ref.name) as image:
            actual = image.convert("RGB")
        if name.endswith("-interaction"):
            number, scenario = name.split("-", 1)
            base_file = f"{int(number) - expected_count:02d}-{scenario.removesuffix('-interaction')}.png"
            for folder, image in (("prototype", reference), ("tango", actual)):
                with Image.open(report / folder / base_file) as base:
                    if ImageChops.difference(image, base.convert("RGB")).getbbox() is None:
                        duplicate_interactions.append(f"{folder}/{name}")
        if reference.size != actual.size:
            raise ValueError(f"{name}: {reference.size} != {actual.size}")
        width, height = reference.size
        diff = ImageChops.difference(reference, actual)
        red, green, blue = diff.split()
        delta = ImageChops.lighter(red, ImageChops.lighter(green, blue))
        histogram = delta.histogram()
        pixels = width * height
        score = 100 * sum(histogram[9:]) / pixels
        if score > 5:
            score_failures.append(name)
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
        geometry = positions[name]
        prior = ""
        if before and (baseline / "pair" / ref.name).exists():
            before_path = html.escape(os.path.relpath(baseline / "pair" / ref.name, report), quote=True)
            before_label = f'<a href="{before_path}">{before_label}</a>'
            prior = f'<p><a href="{before_path}">第一轮并排截图</a></p>'
        rows.append(f'<tr><th><a href="#{safe}">{safe}</a></th><td>{before_label}</td><td>{score:.2f}%</td><td>{geometry["failed"]}/{geometry["measured"]}</td></tr>')
        sections.append(f'<section id="{safe}"><h2>{safe}</h2><p>原型在左，Tango 在右</p>{prior}'
                        f'<a href="pair/{safe}.png"><img loading="lazy" src="pair/{safe}.png" alt="并排截图"></a>'
                        f'<p>像素差异热力图</p><a href="heat/{safe}.png"><img loading="lazy" src="heat/{safe}.png" alt="差异热力图"></a></section>')

    (report / "scores.json").write_text(json.dumps(scores, indent=2) + "\n")
    average = mean(scores[name]["changed_pct"] for name in original)
    old_average = mean(old[name]["changed_pct"] for name in original) if old else None
    average_label = f"{old_average:.2f}% → {average:.2f}%" if old_average is not None else f"{average:.2f}%"
    window_states = {
        "normal": "常态", "maximized": "最大化", "close-hover": "悬停关闭按钮", "player": "播放页",
    }
    window_links = []
    for mode, caption in (("dark", "深色"), ("light", "浅色")):
        for state, state_caption in window_states.items():
            path = f"windows/{mode}-{state}.png"
            if (report / path).is_file():
                window_links.append(f'<li><a href="{path}">{caption} · {state_caption}</a></li>')
    window_section = f'<h2>Windows 顶栏无头截图</h2><ul>{"".join(window_links)}</ul>' if window_links else ""

    (report / "index.html").write_text(
        '<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width">'
        '<title>影匣视觉对照</title><style>body{margin:auto;max-width:1480px;padding:24px;background:#0c0d10;color:#eef0f4;'
        'font:15px/1.55 system-ui,sans-serif}a{color:#ff9a64}th,td{padding:4px 16px;text-align:left}h2{margin-bottom:0}'
        'img{display:block;width:100%;height:auto}section{margin-top:36px;border-top:1px solid #333843}</style>'
        '<h1>影匣视觉对照</h1><p>1360 × 860 逻辑像素，倍率 2。'
        '任一 RGB 通道相差超过 8 的像素计入差异比例。热力图亮度随最大通道差异增加。</p>'
        f'<p>原 38 个状态的平均差异 {average_label}。位置超差或缺失 {bound_failures} 处。</p>'
        '<p><a href="positions.json">位置检查明细</a> · <a href="scores.json">像素分数</a> · <a href="report.md">验收报告</a></p>'
        + first_round_positions + window_section +
        '<table><thead><tr><th>页面</th><th>第一轮</th><th>第二轮</th><th>位置未通过／总数</th></tr></thead>'
        '<tbody>' + ''.join(rows) + '</tbody></table>' + ''.join(sections) + '</html>',
        encoding="utf-8",
    )
    print(f"Original state mean {average:.2f}% (limit 3%), {len(score_failures)} states over 5%, {bound_failures} position failures")
    if score_failures:
        print("States over 5%: " + ", ".join(score_failures), file=sys.stderr)
    if duplicate_interactions:
        print("Interactions identical to their base state: " + ", ".join(duplicate_interactions), file=sys.stderr)
    return not (bound_failures or score_failures or duplicate_interactions or average > 3)


if __name__ == "__main__":
    mode, directory, *args = sys.argv[1:]
    report = Path(directory)
    if mode == "art":
        unpack_art(report)
    elif mode == "compare":
        sys.exit(0 if compare(report, Path(args[0]) if args and args[0] else None) else 1)
    else:
        raise ValueError(f"Unknown command: {mode}")
