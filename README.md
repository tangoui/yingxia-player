# 影匣

影匣是一款开源的桌面视频聚合播放器，用 [Tango](https://github.com/tangoui/tango) 的自绘界面构建，播放内核是 [libmpv](https://mpv.io)。支持 macOS 和 Windows，Linux 尽量支持。

> **影匣不内置任何片源。** 点播配置、直播列表和本地文件都由用户自己提供。请只导入你有权访问的内容，并遵守当地法律和内容提供方的条款。

## 功能

- **点播**：导入 TVBox 格式的单仓、多仓配置（CMS 类型站点），可以浏览分类、跨站搜索、查看详情、选集，在多条线路之间换源。
- **频道筛选**：电视剧、电影、综艺、动漫、纪录片、短剧各有一套筛选项。片源提供 `filters` 时，交给片源服务端筛选；没有提供时，按影片信息在本地筛选。在「设置 → 频道与筛选」里可以调整。
- **直播**：导入 M3U / TXT 频道列表，点开频道就能播放。
- **本地视频**：打开或拖入文件即可播放，自动加载同名外挂字幕。
- **播放**：倍速、音量、全屏、迷你小窗、跳过片头片尾、记住播放进度、自动连播、弹幕叠层。视频画面直接交给 Tango 的 GPU 合成（Metal / D3D11 / OpenGL）。
- **本机数据**：配置、历史、追剧都保存在本机，可以导出和恢复 JSON 备份。

## 构建

需要 Go 1.27 或更新的版本，以及 libmpv。

| 平台 | libmpv |
| --- | --- |
| macOS | `brew install mpv`。开发时 Tango 会自动查找 Homebrew 的 `libmpv.2.dylib`。 |
| Windows | 把 `libmpv-2.dll` 放到 `yingxia.exe` 所在目录，例如使用 [shinchiro 的 mpv 构建](https://github.com/shinchiro/mpv-winbuild-cmake/releases) 里的 `mpv-dev` 包。 |
| Linux | 安装发行版的 libmpv，例如 Debian / Ubuntu 上的 `libmpv2`。 |

```sh
go build .
go test ./...
go vet ./...
```

打包使用 Tango 的 `tan` 命令（`tan build` / `tan package`）。打包前要把各平台的 libmpv 和许可证放进 `dist-libs/`，详见 [libmpv 说明](docs/libmpv.md)。

## 演示片源

仓库里的演示服务提供开放许可或公有领域的点播作品，以及海外电视和网络电台的直播列表。先在运行影匣的电脑上启动服务：

```sh
go run ./cmd/yingxia-demo-source
```

在影匣打开「片源管理 → 导入配置」，选择要导入的类型，再粘贴对应地址。

| 导入类型 | 地址 | 内容 |
| --- | --- | --- |
| 点播配置 | `http://127.0.0.1:18180/config.json` | 电影、电视剧、综艺、动漫、纪录片和短剧 |
| 直播列表 | `http://127.0.0.1:18180/live.m3u` | 在左栏「直播」中选择「海外电视」或「网络电台」 |

两个列表都需要手动导入。浏览点播或刷新列表期间请保持本机服务运行。播放由影匣直接连接各来源站点，需要网络可达且已安装 libmpv。节目可用性和地区限制由各来源方决定。 [署名、使用条件与实测记录](cmd/yingxia-demo-source/ATTRIBUTION.md)

## 片源探针

用来检查你自己的 TVBox 配置能否被影匣读取。探针会依次请求前 N 个站点的首页、分类、详情和播放地址，并输出每一步的耗时和状态：

```sh
go run ./cmd/yingxia-probe -n 5 -timeout 8s ./my-config.json
```

## 许可证

影匣以 [GNU Affero General Public License v3.0](LICENSE) 发布。

libmpv 不包含在本仓库中，按它自己的许可证分发：mpv 默认构建为 GPLv2+，按 LGPL 选项构建时为 LGPLv2.1+。随应用分发 libmpv 时，请一并附上对应构建的许可证和源码获取方式。演示片源中各影片的许可证见 [ATTRIBUTION.md](cmd/yingxia-demo-source/ATTRIBUTION.md)。

[已知问题](docs/known-issues.md)
