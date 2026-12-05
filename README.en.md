# Yingxia (影匣)

[简体中文](README.md) · [繁體中文](README.zh-Hant.md) · **English** · [Documentation site](https://tangoui.github.io/yingxia-player/en/) · [GitHub repository](https://github.com/tangoui/yingxia-player)

Yingxia is an open-source desktop media player for macOS, Windows, and Linux. Tango provides its interface and libmpv handles playback. [Tango](https://github.com/tangoui/tango) · [mpv](https://mpv.io/)

![TV catalog with filters and imported demo series (Chinese interface)](docs/images/catalog.webp)

- **On demand** — Import single- or multi-repository TVBox configurations, browse CMS sites by category, search across sites, and switch episodes and playback sources. Set filters for each content section.
- **Live TV and radio** — Import M3U or TXT playlists and browse stations by group.
- **Local media** — Open or drag in audio and video files. Play with matching external subtitles, adjustable speed, and a mini player.
- **Local records** — Keep playback progress, followed shows, and preferences on your device. Export or restore a JSON backup.

![Local FLAC player showing the track title and playback controls](docs/images/audio.webp)

## Get started

These docs describe the current source tree. Build from source, or check Releases for a package that matches your system and processor and read its release notes. On first launch, open a local file or use the welcome screen to import your own sources. The app starts with an empty source list. Use content you have permission to access. [Releases](https://github.com/tangoui/yingxia-player/releases) · [Installation and builds](docs/libmpv.en.md) · [User guide](docs/guide.en.md)

Switch between 简体中文, 繁體中文, and English in **Settings → General → Language**. The video player supports local danmaku input and custom XML feeds.

## Try the demo sources

From the source checkout, run the demo server on the same computer as Yingxia.

```sh
go run ./cmd/yingxia-demo-source
```

In **Sources → Import configuration**, import the two URLs separately.

| Import type | URL |
| --- | --- |
| On-demand sources | `http://127.0.0.1:18180/config.json` |
| Live playlist | `http://127.0.0.1:18180/live.m3u` |

Keep the server running while browsing the on-demand catalogue or reloading the live playlist. Yingxia requests media directly from external providers, which determine availability, regional restrictions, and terms of use. [Import steps](docs/guide.en.md) · [Demo credits and terms](docs/demo-attribution.en.md)

## Help and licensing

Find playback help, source compatibility details, and current feature limits. [Troubleshooting and known limitations](docs/known-issues.en.md)

Yingxia is developed by tango and contributors and is released under the GNU Affero General Public License v3.0. libmpv and the demo resources each have their own licenses or terms of use. [Project contributors](https://github.com/tangoui/yingxia-player/graphs/contributors) · [AGPL-3.0 license text](LICENSE) · [libmpv distribution](docs/libmpv.en.md) · [Demo credits and terms](docs/demo-attribution.en.md)
