# 影匣无头视觉对照

依赖 Go、Node.js、Playwright Core、Microsoft Edge 以及 Python 3 的 Pillow。
可用 `NODE_PATH` 指向已有的 Playwright Core 安装，用 `EDGE_BIN` 指定 Edge 路径。

```sh
tools/visual/run.sh /path/to/prototype-v2.html /path/to/baseline
tools/visual/run.sh /path/to/prototype-v2.html /path/to/report /path/to/baseline
```

第一条命令用无头 Edge 截取原型的窗口客户区，用 Tango Driver 渲染应用，
并生成共用的程序海报。第二条命令复用基线的原型截图和海报，保持前后对比分母一致。
`index.html` 记录差异分数并链接到全尺寸并排图和热力图。
`scores.json` 另有任意非零差异比例和最大通道差均值。
`prototype/bounds.json` 记录原型主要控件在客户区内的逻辑像素坐标。
