# Yingxia user guide

[简体中文](guide.md) · [繁體中文](guide.zh-Hant.md) · **English**

[Project home](../README.en.md) · [Installation and builds](libmpv.en.md) · [Troubleshooting](known-issues.en.md)

## First launch

Yingxia supports macOS, Windows, and Linux. These steps follow the current source tree.

1. Set up the app and libmpv, then launch Yingxia. [Installation and builds](libmpv.en.md)
2. On the welcome screen choose **Open local media** to play an audio or video file. Use the on-demand or live card to import your sources, or choose **Skip to Discover**.
3. To check that playback works, open an MP4 or MP3 you already have. The source list is empty on a fresh install. Import sources to browse online content.

Switch between 简体中文, 繁體中文, and English under **Settings → General → Language**. The change applies immediately and persists across restarts. Titles, channels, groups, user input, and some low-level errors stay in their original language.

![Interface language selector in General settings](images/language-en.webp)

## Import on-demand sources

1. Open **Sources → Import configuration → On-demand sources**.
2. Paste the HTTP(S) URL of a single- or multi-repository TVBox JSON configuration, give it a name if you like, and click **Import**. If you already have the JSON file, choose **Choose a local file**.
3. In **Sources**, check that the entry is marked **In use**. Browse a content section in the sidebar or use the search bar. Open a title and choose an episode in the player’s sidebar. When there are multiple playback sources, use the **Sources** tab.

Yingxia reads TVBox CMS sites marked `type: 0` or `type: 1`. Use **Settings → Channels & Filters** to configure filters for each section. When a site supplies matching `filters`, it applies them on its server. Otherwise, Yingxia filters the video data it has fetched locally. Cross-site search covers enabled sites that support search. [Source compatibility](known-issues.en.md)

![TV catalog with filters and imported demo series (Chinese interface)](images/catalog.webp)

## Import live TV and radio

1. Open **Sources → Import configuration → Live playlist**. Paste the HTTP(S) URL of an M3U or TXT playlist, or select **Choose a local file** to import a local file.
2. Open **Live** in the sidebar. Pick a group or search by channel name, then select a station. Audio-only stations open in the audio player.
3. When a playlist changes, choose **Test all sources** under **Sources** to reload enabled sources. A channel can appear in the list even when its stream is unavailable.

## Try the demo sources

From the source checkout, run this command on the same computer as Yingxia and leave the server running in your terminal.

```sh
go run ./cmd/yingxia-demo-source
```

| Import tab | URL to paste |
| --- | --- |
| On-demand sources | `http://127.0.0.1:18180/config.json` |
| Live playlist | `http://127.0.0.1:18180/live.m3u` |

Import the two URLs separately. Try searching for `Big Buck Bunny`, or open **Live** and choose the international TV group (`海外电视`) or internet radio group (`网络电台`). The demo server supplies the catalogue and playlist locally. Yingxia fetches media directly from external providers, subject to each source’s license, rights, and availability. [Demo credits and terms](demo-attribution.en.md)

## Play local audio and video

- Use **Local media → Open file** or drag a file into the app window. If you drop several files at once, the player opens the first one.
- Use **Local media → Open folder** to browse playable files in that folder’s top level. When you open a local audio file, the player’s **Folder** tab lists the audio files in the same folder.
- Common video extensions include `.mp4`, `.mkv`, `.mov`, and `.webm`. Common audio extensions include `.mp3`, `.flac`, `.m4a`, `.wav`, and `.ogg`. Codec support depends on the libmpv build.
- Try an HTTP(S) direct audio or video URL or an HLS stream under **Local media → Open URL**. If the provider requires a `Referer` or `User-Agent`, enter it in the advanced options.

![Local FLAC player showing the track title and playback controls](images/audio.webp)

## Keyboard shortcuts

In **Settings → Shortcuts**, click a keycap to record a new binding. The table shows the defaults. Use `Cmd` on macOS and `Ctrl` on Windows or Linux. Player shortcuts apply in the playback view.

| Action | Default keys |
| --- | --- |
| Open file / Search across sites | `Cmd/Ctrl+O` / `Cmd/Ctrl+K` |
| Play or pause | `Space` |
| Seek back or forward 10 seconds | `←` / `→` |
| Volume up or down / Mute | `↑` / `↓` · `M` |
| Full screen / Mini player / Keep window on top | `F` / `T` / `P` |
| Next episode, track, or station (when available) | `N` |
| Video screenshot (in the system temporary directory) | `S` |
| Toggle scrolling comments on video | `D` |

## Subtitles

1. Put the subtitle next to the local video with the same base name, such as `movie.mkv` and `movie.srt`. **Settings → Subtitles → Load matching subtitles** is on by default. Supported extensions are `.srt`, `.ass`, `.ssa`, and `.vtt`.
2. To attach a differently named subtitle, open the local video, then choose **Folder → Add subtitle file** in the player’s sidebar and select the file.
3. Use **Subtitles** at the bottom of the player to choose a track, auto-select subtitles, or turn them off. Set the preferred language, subtitle size, and style in **Settings → Subtitles**. [Subtitle troubleshooting](known-issues.en.md)

## Danmaku (scrolling comments)

- While playing a video, type in the danmaku field and choose **Send** or press Enter. The comment appears in the current local playback session. Press `D` to toggle the overlay. Use **Settings → Danmaku** to adjust text size, opacity, coverage, and filters.
- To load comments from a service you have permission to use, choose **Settings → Danmaku → Danmaku service → Custom URL** and enter an HTTP(S) URL that returns Bilibili XML. Query parameter values can contain `{title}` and `{episode}`. These placeholders send the corresponding title or episode name to the provider. The public danmaku service requires authorization. [Feature limits](known-issues.en.md)

## Local data, privacy, and backups

Yingxia stores preferences, source records, watch history, followed shows, search terms, and intro and outro timings in a local file named `yingxia.json`. Loading imported lists, media, and posters or running a search makes network requests to the relevant services. They may receive your IP address, query text, or request headers.

| System | Default file location |
| --- | --- |
| macOS | `~/Library/Application Support/com.yingxia.desktop/yingxia.json` |
| Windows | `%LOCALAPPDATA%\com.yingxia.desktop\yingxia.json` |
| Linux | `$XDG_DATA_HOME/com.yingxia.desktop/yingxia.json`, or `~/.local/share/com.yingxia.desktop/yingxia.json` when unset |

1. Open **Settings → Storage & Data → Backup & restore**. Click **Export** and choose where to save the JSON file. Backups are plain text and may include local file paths and source URLs containing credentials. Store them somewhere private.
2. Export the current data before restoring. Click **Import** on the same row and select an existing backup. Restoring replaces the current data. The import limit is 16 MiB.
3. When moving to another computer, copy local media, subtitles, and source configuration files separately. The backup records their original paths or URLs. If a path changes, reimport the source or reopen the media file.

Clearing **Watch history** deletes playback records and keeps your followed shows. You can clear **Poster and image cache** separately. **Playback cache** clears the current stream’s in-memory buffer and reopens the stream. Choose **Open** by **Data folder** to locate your data in the system file manager.
