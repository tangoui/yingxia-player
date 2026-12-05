# Yingxia troubleshooting and known limitations

[简体中文](known-issues.md) · [繁體中文](known-issues.zh-Hant.md) · **English**

[Project home](../README.en.md) · [User guide](guide.en.md) · [Installation and builds](libmpv.en.md)

Yingxia supports macOS, Windows, and Linux. The notes below cover specific dependencies and feature limits.

## Playback fails or libmpv cannot initialize

1. Open a known-good local MP4 or MP3 to check playback. If Yingxia reports that it cannot initialize libmpv (`无法初始化 libmpv`), check the library’s filename, location, and architecture. [Runtime dependencies](libmpv.en.md)
2. If local files play but online content fails, check that the source is enabled in **Sources** (`片源管理`). Try a different playback source for on-demand titles. A live playlist can load even when a station is offline, requires authentication, or is restricted in your region.
3. If demo import fails, check that the server is running on the same computer at the default address `127.0.0.1:18180`, then import the on-demand and live URLs separately. The commands below check the local catalogue configuration and playlist. Playback also requires access to the external media. [Demo import steps](guide.en.md)

```sh
curl -fsS http://127.0.0.1:18180/config.json
curl -fsS http://127.0.0.1:18180/live.m3u
```

## No titles appear after importing on-demand sources

- Check the import results under **Sources** (`片源管理`). A single- or multi-repository TVBox configuration may list several site types. Yingxia loads CMS sites (`type: 0` or `type: 1`) with a usable HTTP(S) API. Working sites can still load if other repositories fail.
- Sites that require scripts, media detection in web pages, or third-party resolvers are outside the current CMS workflow. Use a direct media URL or HLS stream in **Open link** (`打开链接`). Cloud-drive share link resolution is pending.
- Once the source is enabled, try clearing filters in the current section or running the source probe. Sites may offer different categories, filter fields, search support, or playback sources. [Run the probe](libmpv.en.md)

## Subtitles are missing or styling stays the same

- Choose **Auto-select subtitles** in the player’s **Subtitles** menu. Matching external subtitles must be in the same folder as the local video and share its exact base name.
- Attach an external subtitle from the player’s **Folder** tab. Try a UTF-8 SRT file if characters display incorrectly.
- Embedded text subtitles support font size and outline. Tango’s current API limits box backgrounds and separate shadows for embedded tracks. External UTF-8 SRT files up to 4 MiB support outline, shadow, and box styles. libmpv renders subtitles Yingxia cannot parse. Online matching requires provider authorization. [Subtitle controls](guide.en.md)

## Current feature limits

- **Live playback and quality.** Programme guides and catch-up are pending. Default quality applies to recognizable HTTP(S) HLS master playlists that advertise resolution. Direct media, single variants, and unrecognized playlists use the original URL.
- **Network.** The app’s proxy covers source configuration, CMS, channel lists, posters, HLS inspection, and custom danmaku. libmpv can use a configured User-Agent on media requests. The app’s proxy setting does not control libmpv segment requests.
- **External services.** Custom XML danmaku works. The public danmaku service requires approved application credentials. Online subtitles and Douban charts also need authorized providers and credentials. Danmaku text and selection were verified in light and dark themes. Native IME composition still needs testing.
- **Desktop integration.** The Linux tray needs a StatusNotifier host. Without one, the app closes normally. Followed-show notifications need OS permission. Windows and Linux tray interaction, notifications, and real sleep inhibition still need on-device testing. macOS login-item settings were verified, while real sign-in, notification permission, and sleep cycles remain to be tested. The player receives the hardware decoding policy. The actual decoder depends on the system, drivers, and libmpv.
- **Updates.** **Settings → About → Check for updates** requires a publisher-configured HTTPS index and Ed25519 public key. The app can then verify and download a package for the current operating system and architecture. Automatic installation still needs signed packages and a platform-specific installer flow. [Project releases](https://github.com/tangoui/yingxia-player/releases)
- **Local media and cache.** Folder browsing covers the top level. Full library scanning is pending. Posters use a bounded in-memory cache. The playback cache is the active stream’s in-memory buffer.
