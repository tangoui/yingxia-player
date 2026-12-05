# 安装、源码构建与 libmpv

**简体中文** · [繁體中文](libmpv.zh-Hant.md) · [English](libmpv.en.md)

[项目首页](../README.md) · [用户指南](guide.md) · [疑难排解](known-issues.md)

## 安装与运行依赖

本文描述当前源码中的功能，安装包是否可用及其功能以对应发布为准。

如发布页有匹配系统和处理器的安装包，下载并按该版本的说明安装。没有相应安装包时，可按下文从源码构建。影匣播放音视频时会加载与程序架构匹配的 libmpv 动态库。[项目发布页](https://github.com/tangoui/yingxia-player/releases)

| 系统 | 开发和独立可执行文件所需的 libmpv |
| --- | --- |
| macOS | 执行 `brew install mpv`。Tango 先查找应用包内的 `Contents/Frameworks/libmpv.2.dylib`，再查找常见的 Homebrew 库目录。库的架构需与正在运行的程序一致。 |
| Windows x64 | 将 x64 的 `libmpv-2.dll` 放在 `yingxia.exe` 同一目录。可从 shinchiro 发布页选取 `mpv-dev-x86_64-*.7z` 用于开发，并按发布页信息核对下载。 |
| Linux | 安装发行版提供的 `libmpv.so.2`。在提供 `libmpv2` 软件包的 Debian 或 Ubuntu 版本中可执行 `sudo apt install libmpv2`。桌面运行和不同包格式所需的系统库见 Tango 的 Linux 打包说明。 |

[shinchiro 的 mpv 构建](https://github.com/shinchiro/mpv-winbuild-cmake/releases) · [Tango Linux 打包说明](https://github.com/tangoui/tango/blob/main/docs/linux-packaging.md)

## 从源码构建

需要 Go 1.27 或更新版本。先准备上表中的运行依赖，然后获取源码。

```sh
git clone https://github.com/tangoui/yingxia-player.git
cd yingxia-player
```

macOS 或 Linux 上执行以下命令。

```sh
go build -o yingxia .
./yingxia
```

Windows 上使用 PowerShell。启动前把 `libmpv-2.dll` 放到刚生成的程序旁边。

```powershell
go build -o yingxia.exe .
.\yingxia.exe
```

在源码根目录运行常规测试与静态检查。

```sh
go test ./...
go vet ./...
```

如需检查自备的单仓或多仓配置，把 `./my-config.json` 换成实际的配置路径或 HTTP(S) 地址。探针检查前 5 个站点的 CMS 流程，每步超时 8 秒，报告播放地址解析结果。它会访问配置中的站点。[探针源码](../cmd/yingxia-probe/main.go)

```sh
go run ./cmd/yingxia-probe -n 5 -timeout 8s ./my-config.json
```

## 打包发布产物

准备 Go 1.27 和目标平台的打包工具链。桌面构建脚本默认通过 Go 运行固定版本的 Tango CLI。已有同版本 CLI 时，可用 `TAN=/绝对路径/tan` 指定本地工具。[Tango 打包说明](https://github.com/tangoui/tango/blob/main/docs/packaging.md)

当前固定版本的 Tan 要求 `name` 至少含一个 ASCII 字母或数字，并用它生成可执行文件名和系统显示名。项目保留系统显示名「影匣」，因此下列 Tan 命令目前会在配置校验处停止。暂可用 `go build -o build/debug/Yingxia .` 构建本机调试程序。

在源码根目录按目标准备 `tan.json` 声明的文件，每个目录还须包含对应的 `mpv-license.txt`。[打包配置](../tan.json)

| 目标 | 需准备的动态库 |
| --- | --- |
| `darwin/arm64` | `dist-libs/macos-arm64/libmpv.2.dylib` |
| `darwin/amd64` | `dist-libs/macos-amd64/libmpv.2.dylib` |
| `darwin/universal` | `dist-libs/macos-universal/libmpv.2.dylib` |
| `windows/amd64` | `dist-libs/windows-amd64/libmpv-2.dll` |

在具备相应工具链的 macOS 上，可用下面的命令构建 Apple Silicon 应用包、安装介质和调试版。发布模式由 Tan 应用 `-trimpath`、`-s -w` 和 Windows GUI 子系统设置。调试版保留符号和 Windows 控制台。构建 Windows 安装器时用 `windows/amd64`，构建 Linux 软件包时用 `linux/amd64 -format tar,deb`。

```sh
sh tools/build-desktop.sh release -platform darwin/arm64
sh tools/build-desktop.sh package -platform darwin/arm64
sh tools/build-desktop.sh debug -platform darwin/arm64 -o build/debug
```

macOS 的库放入 `Contents/Frameworks`，许可证放入 `Contents/Resources/licenses`。确认库可在没有 Homebrew 的机器上加载。若还有非系统动态依赖，将对应架构的库及许可证加入 `nativeLibraries`。Tango 会将指向同包库的 Mach-O 加载路径改为相对路径。Windows 的 DLL 放到程序旁边，许可证放入 `licenses`。Linux 的 DEB 依赖 `libmpv2`，RPM 依赖 `libmpv.so.2()(64bit)`。其他包格式须按实际产物核对运行依赖。

## 许可与分发

影匣采用 AGPL-3.0。仓库未附带 libmpv 二进制文件。mpv 默认构建适用 GPLv2+，符合上游许可条件并排除 GPL-only 内容的构建可适用 LGPLv2.1+。项目分发方案使用符合条件的 LGPL 构建。核对实际的 libmpv 和捆绑依赖，附上对应的许可和通知，并按适用条款提供相应源码或合规获取方式。`-Dgpl=false` 用于排除 mpv 的 GPL-only 文件，依赖及其他随包文件也需要核对许可。[影匣 AGPL-3.0 原文](../LICENSE) · [mpv 版权说明](https://github.com/mpv-player/mpv/blob/master/Copyright) · [GPL 原文](https://github.com/mpv-player/mpv/blob/master/LICENSE.GPL) · [LGPL 原文](https://github.com/mpv-player/mpv/blob/master/LICENSE.LGPL)
