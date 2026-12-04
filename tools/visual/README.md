# 影匣无头视觉对照

工具依赖 Go、Node.js、Playwright Core、Microsoft Edge 和 Python 3 的 Pillow。用 `NODE_PATH` 指向 Playwright Core 安装目录，用 `EDGE_BIN` 指定 Edge 可执行文件。

```sh
tools/visual/run.sh /path/to/prototype-v2.html /path/to/report /path/to/first-round
```

命令捕获原有 38 个状态和新增 38 个交互状态。原型由无头 Edge 渲染，影匣由 Tango Driver 渲染。两边以相同的逻辑窗口和 2 倍倍率截图。播放页共用冻结的模拟视频帧，帧直接取自原型的 canvas 像素。第三个参数可选，用于在并排图和分数表里链接第一轮结果。编译或截图中断时保留上一轮报告。再次捕获时可用 `YINGXIA_VISUAL_REUSE_ART=1` 复用报告目录内已生成的程序海报。

- `index.html` 包含并排图、差异热力图、第一轮和第二轮分数，以及通过 Tango Driver 模拟的 Windows 深浅色顶栏截图。
- `scores.json` 记录任一 RGB 通道相差超过 8 的像素占比、任意非零差异比例和最大通道差均值。
- `prototype/bounds.json` 和 `tango/bounds.json` 记录各控件的 x、y、宽、高，单位为逻辑像素。
- `positions.json` 列出每个状态的最大坐标差和失败明细。传入第一轮目录后，工具也会逐项复核第一轮的原型坐标，结果在 `positions-first-round.json`。坐标缺失或任一分量相差超过 2 个逻辑像素时，工具在写出结果后返回失败。
- 原有 38 个状态平均差异上限为 3%。每个状态的差异上限为 5%。新增交互截图必须在两侧都和对应的普通截图有可见变化。

应用的降级海报使用一张由原型 SVG 噪点滤镜生成的透明纹理。纹理由 headless Edge 以 300 × 420 像素生成，并以 PNG 内嵌于应用。SVG 参数为 `fractalNoise`、`baseFrequency=.9`、`numOctaves=2`、`stitchTiles=stitch`，白色噪点的透明度乘数为 `.07`。同一纹理走 Tango 现有的图片渲染和缓存路径。
