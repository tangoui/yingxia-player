# 影匣

[简体中文](README.md) · **繁體中文** · [English](README.en.md) · [線上文件](https://tangoui.github.io/yingxia-player/zh-hant/) · [GitHub 儲存庫](https://github.com/tangoui/yingxia-player)

影匣是支援 macOS、Windows 和 Linux 的開放原始碼桌面媒體播放器。介面由 Tango 繪製，媒體由 libmpv 播放。[Tango](https://github.com/tangoui/tango) · [mpv](https://mpv.io/)

![劇集頻道：篩選列與已匯入的示範劇集](docs/images/catalog.webp)

- **隨選播放**：匯入 TVBox 單倉或多倉設定檔，瀏覽 CMS 站點的分類、跨站搜尋、選集及切換線路。可為各頻道設定篩選條件。
- **直播與電台**：匯入 M3U 或 TXT 清單，依群組收看電視及收聽網路電台。
- **本機媒體**：開啟或拖入音訊及視訊檔案，支援同名外掛字幕、播放速度調整及迷你視窗。
- **本機紀錄**：儲存播放進度、追劇清單與偏好設定，支援 JSON 備份及還原。

![播放本機 FLAC 時的曲目名稱與播放控制](docs/images/audio.webp)

## 開始使用

本頁說明目前原始碼中的功能。可從原始碼建置，或到專案發行頁面找出符合系統與處理器架構的安裝套件，並參閱該版本的說明。首次啟動時，可直接開啟本機檔案，或在歡迎畫面匯入自己的片源。影匣的片源清單起初是空的，請只使用你有權存取的內容。[發行頁面](https://github.com/tangoui/yingxia-player/releases) · [安裝與建置](docs/libmpv.zh-Hant.md) · [使用指南](docs/guide.zh-Hant.md)

在「設定 → 通用 → 語言」切換简体中文、繁體中文和 English。視訊播放器支援本機彈幕輸入與自訂 XML 彈幕。

## 試用示範片源

在執行影匣的同一部電腦上，從原始碼根目錄啟動示範服務。

```sh
go run ./cmd/yingxia-demo-source
```

在「片源管理 → 導入配置」分別匯入兩個網址。

| 匯入類型 | 網址 |
| --- | --- |
| 點播配置 | `http://127.0.0.1:18180/config.json` |
| 直播列表 | `http://127.0.0.1:18180/live.m3u` |

瀏覽隨選影片或重新讀取直播清單時，請讓示範服務繼續執行。影匣會直接向外部來源要求媒體，各來源有自己的供應情況、地區限制和使用條件。[匯入步驟](docs/guide.zh-Hant.md) · [示範資源署名與使用條件](docs/demo-attribution.zh-Hant.md)

## 說明與授權

查看播放疑難、片源相容性和目前版本的功能限制。[疑難排解與已知限制](docs/known-issues.zh-Hant.md)

影匣由 tango 與貢獻者開發，採用 GNU Affero General Public License v3.0 發行。libmpv 與示範資源各有適用的授權或使用條件。[專案貢獻紀錄](https://github.com/tangoui/yingxia-player/graphs/contributors) · [AGPL-3.0 原文](LICENSE) · [libmpv 散布說明](docs/libmpv.zh-Hant.md) · [示範資源署名與使用條件](docs/demo-attribution.zh-Hant.md)
