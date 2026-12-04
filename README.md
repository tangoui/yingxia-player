# 影匣

影匣是用 Tango 自绘界面构建的桌面视频目录。P3 和 P4 提供本地设置与备份、用户自备的 TVBox 点播配置、CMS 影片浏览和跨站搜索。播放页当前显示片名占位，播放引擎接入安排在 P5。

## 构建和检查

使用 Go 1.27 和本机 Tango 工作区。项目由 `tan init -template ui -local /Users/admin/min/tango` 创建。换机器时把 `go.mod` 中的 Tango 路径指向本机 checkout。

```sh
go build .
go test ./...
go vet ./...
GOOS=windows go build ./...
GOOS=linux go build ./...
```

## 演示片源

在与影匣相同的电脑上，从项目根目录启动本机演示服务：

```sh
go run ./cmd/yingxia-demo-source
```

在影匣打开「片源管理 → 导入配置」，选择「点播配置」，粘贴 `http://127.0.0.1:18180/config.json` 并点击「导入」。浏览期间保持服务运行。片单里的海报和影片使用发行方或公开镜像的直链。

片单覆盖电影、纪录片、动漫和短剧。可搜索「Sintel」或「大雄兔」验证中英文检索，打开《美国公路的自由》切换两集和两条线路。来源、许可证和媒体可达性见 [演示片源署名](cmd/yingxia-demo-source/ATTRIBUTION.md)。

## 片源探针

将自己有权使用的 TVBox 单仓、多仓配置 URL 或本地文件路径作为参数传入。探针依次读取前 N 个配置站点的首页、分类、详情与播放地址，并输出各步耗时和状态。

```sh
go run ./cmd/yingxia-probe -n 5 -timeout 8s ./my-config.json
```

## 数据与截图

配置、偏好、历史和追剧使用 Tango 应用数据目录里的版本化 JSON。通过设置的「存储与数据」导出或恢复 JSON 备份。恢复会替换当前本机数据。

截图通过 Tango Driver 渲染。设置 `YINGXIA_SCREENSHOTS` 为目标目录，再运行 `go test ./internal/appui -run TestHeadlessPages -count=1`。截图和测试使用合成数据。

[已知问题](docs/known-issues.md)
