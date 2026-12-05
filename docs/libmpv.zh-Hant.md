# 安裝、原始碼建置與 libmpv

[简体中文](libmpv.md) · **繁體中文** · [English](libmpv.en.md)

[專案首頁](../README.zh-Hant.md) · [使用指南](guide.zh-Hant.md) · [疑難排解](known-issues.zh-Hant.md)

## 安裝與執行所需套件

本頁說明目前原始碼中的功能。安裝套件的供應情況與功能以各版本說明為準。

若發行頁面提供符合系統和處理器的套件，請下載並依該版本的說明安裝。若沒有適用的套件，可依下文從原始碼建置。影匣播放音訊和視訊時，會載入與程式架構相符的 libmpv 動態程式庫。[專案發行頁面](https://github.com/tangoui/yingxia-player/releases)

| 系統 | 開發與獨立執行檔所需的 libmpv |
| --- | --- |
| macOS | 執行 `brew install mpv`。Tango 先找應用程式套件內的 `Contents/Frameworks/libmpv.2.dylib`，再查找常用的 Homebrew 程式庫目錄。程式庫的架構須和執行中的程式相符。 |
| Windows x64 | 把 x64 版的 `libmpv-2.dll` 放在 `yingxia.exe` 所在的目錄。可從 shinchiro 的發行頁面下載 `mpv-dev-x86_64-*.7z` 供開發使用，並依發布資訊驗證下載。 |
| Linux | 安裝發行版提供的 `libmpv.so.2`。若 Debian 或 Ubuntu 版本提供 `libmpv2` 套件，可執行 `sudo apt install libmpv2`。桌面執行環境和各封裝格式所需的系統程式庫請參閱 Tango 的 Linux 封裝說明。 |

[shinchiro 的 mpv 建置版本](https://github.com/shinchiro/mpv-winbuild-cmake/releases) · [Tango Linux 封裝說明](https://github.com/tangoui/tango/blob/main/docs/linux-packaging.md)

## 從原始碼建置

需要 Go 1.27 或更新版本。先備妥上表的執行依賴，再取得原始碼。

```sh
git clone https://github.com/tangoui/yingxia-player.git
cd yingxia-player
```

在 macOS 或 Linux 上執行以下指令。

```sh
go build -o yingxia .
./yingxia
```

在 Windows 上使用 PowerShell。啟動前，先把 `libmpv-2.dll` 放在剛建置好的執行檔旁。

```powershell
go build -o yingxia.exe .
.\yingxia.exe
```

在原始碼根目錄執行一般測試及靜態檢查。

```sh
go test ./...
go vet ./...
```

若要檢查自己的單倉或多倉設定檔，請把 `./my-config.json` 換成實際的設定檔路徑或 HTTP(S) 網址。檢查工具會連線至設定檔中的前 5 個站點，驗證 CMS 流程並回報播放網址的解析結果，每個步驟最多等待 8 秒。[檢查工具原始碼](../cmd/yingxia-probe/main.go)

```sh
go run ./cmd/yingxia-probe -n 5 -timeout 8s ./my-config.json
```

## 封裝發行檔

準備 Go 1.27 與目標平台的封裝工具。桌面建置指令碼預設透過 Go 執行固定版本的 Tango CLI。若已有相同版本，可用 `TAN=/絕對路徑/tan` 指定本機工具。[Tango 封裝說明](https://github.com/tangoui/tango/blob/main/docs/packaging.md)

目前固定版本的 Tan 要求 `name` 至少含一個 ASCII 字母或數字，並用它產生執行檔名稱和系統顯示名稱。專案保留系統顯示名稱「影匣」，因此下列 Tan 指令目前會在設定驗證階段停止。可先用 `go build -o build/debug/Yingxia .` 建置本機偵錯程式。

在原始碼根目錄，依目標準備 `tan.json` 指定的檔案。每個目錄也須包含對應的 `mpv-license.txt`。[封裝設定](../tan.json)

| 目標 | 所需的動態程式庫 |
| --- | --- |
| `darwin/arm64` | `dist-libs/macos-arm64/libmpv.2.dylib` |
| `darwin/amd64` | `dist-libs/macos-amd64/libmpv.2.dylib` |
| `darwin/universal` | `dist-libs/macos-universal/libmpv.2.dylib` |
| `windows/amd64` | `dist-libs/windows-amd64/libmpv-2.dll` |

在具備相應工具鏈的 macOS 上，可用以下指令建置 Apple Silicon 應用程式套件、安裝媒體和偵錯版本。發行模式由 Tan 套用 `-trimpath`、`-s -w` 與 Windows GUI 子系統設定。偵錯版本保留符號和 Windows 主控台。製作 Windows 安裝程式時使用 `windows/amd64`，製作 Linux 套件時使用 `linux/amd64 -format tar,deb`。

```sh
sh tools/build-desktop.sh release -platform darwin/arm64
sh tools/build-desktop.sh package -platform darwin/arm64
sh tools/build-desktop.sh debug -platform darwin/arm64 -o build/debug
```

在 macOS，動態程式庫會放入 `Contents/Frameworks`，授權文字會放入 `Contents/Resources/licenses`。請確認程式庫可在沒有 Homebrew 的電腦載入。若還需要其他非系統動態程式庫，把對應架構的程式庫及授權加入 `nativeLibraries`。Tango 會將指向同一套件內程式庫的 Mach-O 載入路徑改為相對路徑。在 Windows，DLL 位於執行檔旁，授權文字放在 `licenses` 目錄。Linux 的 DEB 依賴 `libmpv2`，RPM 依賴 `libmpv.so.2()(64bit)`。其他封裝格式的執行依賴須依實際產物確認。

## 授權與散布

影匣採用 AGPL-3.0。原始碼儲存庫未附 libmpv 二進位檔。mpv 的預設建置適用 GPLv2+，符合上游授權條件且排除僅以 GPL 授權的檔案時，可適用 LGPLv2.1+。影匣的發行方案採用符合條件的 LGPL 建置。請核對實際散布的 libmpv 與一併提供的依賴，附上對應的授權與聲明，並依條款提供對應原始碼或合規的取得方式。`-Dgpl=false` 可排除 mpv 中僅以 GPL 授權的檔案，依賴和一起封裝的其他檔案也須核對授權。[影匣 AGPL-3.0 原文](../LICENSE) · [mpv 版權說明](https://github.com/mpv-player/mpv/blob/master/Copyright) · [GPL 原文](https://github.com/mpv-player/mpv/blob/master/LICENSE.GPL) · [LGPL 原文](https://github.com/mpv-player/mpv/blob/master/LICENSE.LGPL)
