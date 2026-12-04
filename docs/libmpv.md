# libmpv

日常开发用系统动态库。Apple Silicon 上可运行 `brew install mpv`，Homebrew 提供 `libmpv.dylib` 和同一库的 ABI 名称 `libmpv.2.dylib`。Tango 优先查找应用内的 ABI 名称，再查找 Homebrew。Windows 在 `yingxia.exe` 同目录查找 `libmpv-2.dll`。Linux 从系统加载 `libmpv.so.2`。

`tan.json` 声明了各桌面构建的分发文件。执行 `tan build` 或 `tan package` 前，将目标架构的库和对应许可证放到 `dist-libs/`。macOS 每个目标的文件名是 `libmpv.2.dylib`，Windows x64 的文件名是 `libmpv-2.dll`。许可证文件名为 `mpv-license.txt`。tan 把 Mac 库和许可证分别放进 `Contents/Frameworks` 和 `Contents/Resources/licenses`，Windows 库和许可证分别放进 exe 所在目录和 `licenses` 子目录。Linux 的 deb 和 RPM 包依赖发行版提供的 libmpv。

随应用发布的库使用项目设计指定的 LGPL 构建及对应许可证。Mac 分发库需要能在没有 Homebrew 的机器上加载。如果构建产物还有非系统动态依赖，把这些库及许可证也加入 `nativeLibraries`，tan 会把指向同包库的 Mach-O 加载路径改成相对路径。

Windows 开发和测试可以使用 shinchiro 的 mpv 开发归档（`mpv-dev-x86_64-*.7z`）中的 `libmpv-2.dll`。下载后请核对发布页给出的校验值。
