# Installation, source builds, and libmpv

[简体中文](libmpv.md) · [繁體中文](libmpv.zh-Hant.md) · **English**

[Project home](../README.en.md) · [User guide](guide.en.md) · [Troubleshooting](known-issues.en.md)

## Installation and runtime dependencies

These docs describe the current source tree. Check Releases for available packages and their feature lists.

If the releases page offers a package for your operating system and processor, download it and follow that release’s installation instructions. You can also build from source as shown below. Yingxia loads a libmpv shared library built for the same architecture as the running player. [Project releases](https://github.com/tangoui/yingxia-player/releases)

| System | libmpv for development and standalone executables |
| --- | --- |
| macOS | Run `brew install mpv`. Tango checks the app bundle for `Contents/Frameworks/libmpv.2.dylib` first, then checks standard Homebrew library directories. Match the library to the architecture of the running app. |
| Windows x64 | Put the x64 `libmpv-2.dll` next to `yingxia.exe`. For development, you can use an `mpv-dev-x86_64-*.7z` archive from shinchiro’s releases. Verify the download using the release information. |
| Linux | Install your distribution’s `libmpv.so.2`. On Debian or Ubuntu releases that provide `libmpv2`, run `sudo apt install libmpv2`. See Tango’s Linux packaging guide for desktop libraries and package-specific dependencies. |

[shinchiro’s mpv builds](https://github.com/shinchiro/mpv-winbuild-cmake/releases) · [Tango Linux packaging guide](https://github.com/tangoui/tango/blob/main/docs/linux-packaging.md)

## Build from source

Use Go 1.27 or later. Install the relevant runtime dependency above and clone the repository.

```sh
git clone https://github.com/tangoui/yingxia-player.git
cd yingxia-player
```

On macOS or Linux, run the following commands.

```sh
go build -o yingxia .
./yingxia
```

On Windows, use PowerShell. Place `libmpv-2.dll` next to the new executable before launching it.

```powershell
go build -o yingxia.exe .
.\yingxia.exe
```

Run the standard tests and static checks from the repository root.

```sh
go test ./...
go vet ./...
```

To check your own single- or multi-repository configuration, replace `./my-config.json` with its file path or HTTP(S) URL. The probe contacts sites from the configuration, checks the CMS workflow on the first five sites with an eight-second timeout per operation, and reports whether playback URLs can be resolved. [Probe source](../cmd/yingxia-probe/main.go)

```sh
go run ./cmd/yingxia-probe -n 5 -timeout 8s ./my-config.json
```

## Package a distributable build

Install Go 1.27 and the packaging tools for your target. The desktop build script runs a pinned Tango CLI version through Go. To reuse a local copy of that version, set `TAN=/absolute/path/to/tan`. [Tango packaging guide](https://github.com/tangoui/tango/blob/main/docs/packaging.md)

The pinned Tan version requires at least one ASCII letter or digit in `name` and uses that field for both the executable and the system display name. The project keeps the system display name `影匣`, so the Tan commands below currently stop at configuration validation. Use `go build -o build/debug/Yingxia .` for a local debug executable.

From the repository root, stage the files declared in `tan.json` for your target. Each directory also needs the corresponding `mpv-license.txt`. [Packaging configuration](../tan.json)

| Target | Shared library to stage |
| --- | --- |
| `darwin/arm64` | `dist-libs/macos-arm64/libmpv.2.dylib` |
| `darwin/amd64` | `dist-libs/macos-amd64/libmpv.2.dylib` |
| `darwin/universal` | `dist-libs/macos-universal/libmpv.2.dylib` |
| `windows/amd64` | `dist-libs/windows-amd64/libmpv-2.dll` |

On macOS with the target toolchain installed, build the Apple Silicon app bundle, installation media, or debug build with the commands below. Tan applies `-trimpath`, `-s -w`, and the Windows GUI subsystem in release mode. The debug build keeps symbols and the Windows console. Use `windows/amd64` to make a Windows installer or `linux/amd64 -format tar,deb` to make Linux packages.

```sh
sh tools/build-desktop.sh release -platform darwin/arm64
sh tools/build-desktop.sh package -platform darwin/arm64
sh tools/build-desktop.sh debug -platform darwin/arm64 -o build/debug
```

On macOS, the library goes in `Contents/Frameworks` and the license in `Contents/Resources/licenses`. Check that the library loads on a machine without Homebrew. If it has other non-system shared dependencies, add the libraries and their licenses to `nativeLibraries` for the target. Tango rewrites Mach-O load paths for bundled libraries to relative paths. On Windows, the DLL goes next to the executable and the license goes in `licenses`. The Linux DEB depends on `libmpv2`, and the RPM requires `libmpv.so.2()(64bit)`. Check runtime dependencies for any other package format you produce.

## Licensing and distribution

Yingxia is licensed under AGPL-3.0. The source repository omits libmpv binaries. mpv’s default build is GPLv2+. Builds that exclude GPL-only files and meet upstream licensing conditions can be LGPLv2.1+. The project’s distribution plan calls for a qualifying LGPL build. Verify the licenses of the exact libmpv build and bundled dependencies, include their licenses and notices, and provide corresponding source or a compliant way to obtain it as the terms require. The `-Dgpl=false` switch excludes mpv’s GPL-only files. Dependencies and other bundled files require their own license checks. [Yingxia’s AGPL-3.0 license](../LICENSE) · [mpv copyright notice](https://github.com/mpv-player/mpv/blob/master/Copyright) · [GPL license text](https://github.com/mpv-player/mpv/blob/master/LICENSE.GPL) · [LGPL license text](https://github.com/mpv-player/mpv/blob/master/LICENSE.LGPL)
