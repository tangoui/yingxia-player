# 影匣

**简体中文** · [繁體中文](README.zh-Hant.md) · [English](README.en.md) · [在线文档](https://tangoui.github.io/yingxia-player/) · [GitHub 仓库](https://github.com/tangoui/yingxia-player)

影匣是支持 macOS、Windows 和 Linux 的开源桌面媒体播放器。它用 Tango 绘制界面，用 libmpv 播放媒体。[Tango](https://github.com/tangoui/tango) · [mpv](https://mpv.io/)

![电视剧频道：筛选栏和已导入的演示剧集](docs/images/catalog.webp)

- **点播**：导入 TVBox 单仓或多仓配置，浏览 CMS 站点的分类、跨站搜索、选集和换线路。可按频道设置筛选项。
- **直播与电台**：导入 M3U 或 TXT 列表，按分组收看电视、收听网络电台。
- **本地媒体**：打开或拖入音频和视频文件，支持同名外挂字幕、倍速和迷你小窗。
- **本机记录**：保存观看进度、追剧清单和偏好，支持 JSON 备份和恢复。

![播放本地 FLAC 时的曲目名称和播放控件](docs/images/audio.webp)

## 开始使用

本文描述当前源码中的功能。可从源码构建，或在项目发布页查找适合系统和架构的安装包，并查看对应版本说明。首次启动时可直接打开本地文件，或在欢迎页导入自己的片源。影匣的片源列表起初为空，请只使用你有权访问的内容。[发布页](https://github.com/tangoui/yingxia-player/releases) · [安装与构建](docs/libmpv.md) · [用户指南](docs/guide.md)

在「设置 → 通用 → 语言」切换简体中文、繁體中文和 English。视频播放器支持本地弹幕输入和自定义 XML 弹幕。

## 试用演示片源

在运行影匣的同一台电脑上，从源码根目录启动演示服务。

```sh
go run ./cmd/yingxia-demo-source
```

在「片源管理 → 导入配置」中分别导入两个地址。

| 导入类型 | 地址 |
| --- | --- |
| 点播配置 | `http://127.0.0.1:18180/config.json` |
| 直播列表 | `http://127.0.0.1:18180/live.m3u` |

浏览点播或重新读取直播列表时，请保持演示服务运行。影匣直接向外部来源请求媒体，可用性、地区限制与使用条件由各来源方决定。[导入步骤](docs/guide.md) · [演示资源署名与使用条件](cmd/yingxia-demo-source/ATTRIBUTION.md)

## 帮助与许可

查看播放、片源兼容性和当前版本的功能限制。[疑难排解与已知限制](docs/known-issues.md)

影匣由 tango 与贡献者开发，以 GNU Affero General Public License v3.0 发布。libmpv 及演示资源各自适用其许可证或使用条件。[项目贡献记录](https://github.com/tangoui/yingxia-player/graphs/contributors) · [AGPL-3.0 原文](LICENSE) · [libmpv 分发说明](docs/libmpv.md) · [演示资源署名与使用条件](cmd/yingxia-demo-source/ATTRIBUTION.md)
