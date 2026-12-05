package appui

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/playback"
	"github.com/tangoui/yingxia-player/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/text"
	"github.com/tangoui/tango/video"
)

func (a *App) engine() *playback.Engine {
	engine, _ := a.Video.(*playback.Engine)
	return engine
}

func (a *App) AddSubtitle(path string) {
	if engine := a.engine(); engine != nil {
		if err := engine.AddSubtitle(path); err != nil {
			a.runPlaybackCommand(err)
		} else {
			a.SetOption("字幕语言", "自动选择字幕")
			if a.Player != nil {
				a.Player.subtitleTrack = engine.SubtitleSelection()
			}
		}
	}
}

func (a *App) syncPlayback(c *ui.Context, p *playerState) {
	engine := a.engine()
	if engine == nil || a.DetailBusy {
		return
	}
	if !p.opened {
		req := p.request()
		if playback.IsHLS(req.Address) {
			if p.qualityResult == nil {
				p.probeQuality(req, a.option("默认清晰度", "最高可用"))
			}
			select {
			case req.HLSMaster = <-p.qualityResult:
				p.stopQualityProbe()
			default:
				c.WakeAt(c.Now().Add(50 * time.Millisecond))
				return
			}
		}
		p.opened = true
		req.Entry = store.Entry{Key: p.movie.Key, Title: p.movie.Title, SiteID: p.movie.Site, VideoID: p.movie.ID, Poster: p.movie.Poster, Episode: p.episode}
		if episodes := p.episodes(); p.episode < len(episodes) {
			req.Entry.EpisodeName = episodes[p.episode].Name
		}
		req.Speed = playbackSpeed(a.option("默认倍速", "1.0x"))
		req.Volume, req.Muted = p.volume, p.muted
		req.Local, req.Live = p.movie.Category == "本地", p.movie.Category == "直播"
		req.Subtitles = a.option("自动加载同名字幕", "true") == "true"
		req.OpenNoticeAfter = playbackNoticeAfter(a.option("起播超时", "30 秒"))
		switch a.option("硬件解码", "自动") {
		case "开启":
			req.Hardware = video.HardwareOn
		case "关闭":
			req.Hardware = video.HardwareOff
		}
		if req.Position > 0 {
			req.Entry.Duration = a.playbackHistory(req.Entry.Key).Duration
		}
		if len(p.localAudio) > 0 {
			req.Entry.Episode = 0
			p.loadAudioTags(req.Address)
		}
		engine.Open(c.Now(), req)
		p.deadline = c.Now().Add(req.OpenNoticeAfter)
	}
	engine.SetKeepAwake(a.option("播放时阻止系统睡眠", "true") == "true")
	var skip store.Skip
	if a.option("跳过片头片尾", "true") == "true" {
		skip = a.State.Skip[p.movie.Key]
	}
	state := engine.Poll(c.Now(), skip)
	p.playbackState = state
	p.failed = state.Phase == video.Failed
	a.syncAudio(c, p)
	switch state.Phase {
	case video.Loading:
		if c.Now().Before(p.deadline) {
			c.WakeAt(p.deadline)
		}
	case video.Ready:
		if !p.ready {
			p.ready = true
			if !p.audioOnly() {
				p.subtitleTrack = -1
				a.runPlaybackCommand(engine.SetSubtitleAppearance(a.subtitleSize(), a.option("样式", "描边")))
				a.runPlaybackCommand(engine.SetSubtitlePreference(a.option("字幕语言", "") != "关闭字幕", a.option("首选语言", "简体中文")))
			}
		}
		if state.Width == 0 && !p.audioOnly() {
			next := c.Now().Add(time.Second)
			if c.Now().Before(p.deadline) {
				next = minTime(p.deadline, next)
			}
			c.WakeAt(next)
		}
		if !p.seekPressed {
			p.position = state.Position.Seconds()
		}
		p.playing = !state.Paused
	case video.Ended:
		p.position, p.playing = state.Duration.Seconds(), false
		if !p.ended {
			p.ended = true
			a.savePlayback(c.Now(), true)
			if a.option("自动连播", "true") == "true" && p.movie.Category != "直播" && p.episode+1 < len(p.episodes()) {
				a.selectEpisode(p.episode + 1)
				c.Invalidate()
			}
		}
	}
	a.savePlayback(c.Now(), false)
}

func (a *App) subtitleSize() int {
	size, err := strconv.Atoi(a.option("字幕字号", "24"))
	if err != nil {
		return 24
	}
	return min(40, max(16, size))
}

func (a *App) playbackSubtitleMenu(c *ui.Context, p *playerState, engine *playback.Engine) {
	const auto, off = "自动选择字幕", "关闭字幕"
	active := auto
	if a.option("字幕语言", "") == off {
		active = off
	}
	options := []string{auto, off}
	ids := make(map[string]int64)
	if p.menu == "subtitles" {
		for _, track := range engine.SubtitleTracks() {
			name := strings.TrimSpace(strings.Join([]string{track.Title, track.Language}, " "))
			if name == "" {
				name = "字幕轨"
			}
			name = fmt.Sprintf("%d · %s", track.ID, name)
			options = append(options, name)
			ids[name] = track.ID
			if p.subtitleTrack == track.ID {
				active = name
			}
		}
	}
	a.playerMenu(c, p, "subtitles", "字幕", iconSubtitles, options, active, func(value string) {
		if id, ok := ids[value]; ok {
			a.SetOption("字幕语言", auto)
			p.subtitleTrack = id
			a.runPlaybackCommand(engine.SelectSubtitle(id))
			return
		}
		a.SetOption("字幕语言", value)
		p.subtitleTrack = -1
		a.runPlaybackCommand(engine.SetSubtitlePreference(value != off, a.option("首选语言", "简体中文")))
	})
}

func (p *playerState) probeQuality(req PlaybackRequest, quality string) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	result := make(chan []byte, 1)
	p.qualityResult, p.cancelQuality = result, cancel
	go func() {
		defer cancel()
		body, _ := playback.HLSQuality(ctx, req.Address, req.Headers, quality)
		result <- body
	}()
}

func (p *playerState) stopQualityProbe() {
	if p.cancelQuality != nil {
		p.cancelQuality()
		p.cancelQuality, p.qualityResult = nil, nil
	}
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func (a *App) savePlayback(now time.Time, force bool) {
	if engine := a.engine(); engine != nil {
		if entry := engine.Checkpoint(now, force); entry != nil {
			a.Update(func(s *store.State) {
				if !a.rememberProgress() {
					entry.Position = 0
					for _, previous := range s.History {
						if previous.Key == entry.Key && previous.Episode == entry.Episode && previous.EpisodeName == entry.EpisodeName {
							entry.Position = previous.Position
							entry.Duration = previous.Duration
							break
						}
					}
				}
				s.History = slices.DeleteFunc(s.History, func(e store.Entry) bool { return e.Key == entry.Key })
				s.History = append([]store.Entry{*entry}, s.History...)
			})
		}
	}
}

func (a *App) resetPlayback(p *playerState) {
	p.stopQualityProbe()
	p.opened, p.ready, p.failed, p.ended, p.seekPressed = false, false, false, false, false
	p.playing = true
	p.playbackState = playback.Snapshot{}
	p.audioInfo = playback.AudioInfo{}
	p.audioTags, p.audioCover, p.coverRequested = nil, nil, false
}

func (a *App) reloadPlayback(p *playerState) {
	a.savePlayback(time.Now(), true)
	a.engine().Close()
	a.resetPlayback(p)
}

func (a *App) rememberProgress() bool {
	return a.option("记住播放进度", "true") == "true"
}

func playbackNoticeAfter(value string) time.Duration {
	switch value {
	case "15 秒":
		return 15 * time.Second
	case "60 秒":
		return 60 * time.Second
	case "不提示":
		return -1
	default:
		return playback.OpenTimeout
	}
}

func playbackSpeed(value string) float64 {
	rate, err := strconv.ParseFloat(strings.TrimSuffix(value, "x"), 64)
	if err != nil || !(rate >= .25 && rate <= 4) {
		return 1
	}
	return rate
}

func (a *App) runPlaybackCommand(err error) {
	if err != nil {
		a.Message(err.Error())
	}
}

func (a *App) togglePlayback(p *playerState) {
	if engine := a.engine(); engine != nil {
		if p.ended {
			p.position = 0
			a.reloadPlayback(p)
			return
		}
		if p.playbackState.Phase != video.Ready {
			return
		}
		a.runPlaybackCommand(engine.SetPaused(p.playing))
	}
	p.playing = !p.playing
}

func (a *App) seekPlayback(p *playerState, position float64) {
	p.position = min(p.duration(), max(0, position))
	if engine := a.engine(); engine != nil {
		a.runPlaybackCommand(engine.Seek(p.position))
	}
}

func (a *App) setPlaybackAudio(p *playerState) {
	if engine := a.engine(); engine != nil {
		a.runPlaybackCommand(engine.SetAudio(p.volume, p.muted))
	}
}

func (a *App) drawPlayback(c *ui.Context, p *playerState, radius float32, fallback, overlay func()) {
	if a.Video != nil && (p.opened || p.request().Address != "") {
		req := p.request()
		req.Overlay, req.Placeholder, req.Radius = overlay, stage, radius
		a.Video.Draw(c, req, fillBounds())
		if a.engine() == nil {
			overlay()
		}
		return
	}
	fallback()
	overlay()
}

func (p *playerState) restore(entry store.Entry) {
	p.episode, p.resumeName, p.resumePosition = max(0, entry.Episode), entry.EpisodeName, entry.Position
	if entry.Duration > 0 && entry.Position >= entry.Duration {
		p.resumePosition = 0
	}
	p.restoreEpisode()
}

func (p *playerState) restoreEpisode() {
	if p.resumeName != "" {
		for i, e := range p.episodes() {
			if e.Name == p.resumeName {
				p.episode = i
				break
			}
		}
	}
	p.position = p.resumePosition
}

type timedComment struct {
	position float64
	color    int
	text     string
}

func (a *App) playbackOverlay(c *ui.Context, p *playerState, controls float32, mini bool) {
	state := p.playbackState
	if !p.failed && state.StartupNotice == 0 && (a.DetailBusy || p.qualityResult != nil || state.Phase == video.Loading || state.Buffering) {
		message := "正在打开视频…"
		if p.audioOnly() {
			message = "正在打开音频…"
		}
		if state.Buffering {
			message = "正在缓冲…"
			if state.BufferPercent > 0 {
				message = "正在缓冲 · " + strconv.Itoa(int(state.BufferPercent)) + "%"
			}
		}
		ui.Div(c, fillBounds(), layout.Center()).Body(func() {
			label(c, message, 14, white).Shadows(danmakuShadows(black)...)
		})
	}
	if p.audioOnly() {
		return
	}
	if caption := a.engine().Caption(state.Position); !p.failed && caption != "" {
		fontSize := float32(a.subtitleSize())
		boxed := a.option("样式", "描边") == "底框"
		bottom := 22 + 86*controls
		if mini {
			fontSize, bottom = 13, 12
		}
		ui.Div(c, layout.Abs(15, layout.Unset, 15, bottom), layout.Middle()).Body(func() {
			box := ui.Div(c, layout.NoStretch(), layout.PadVH(2, 12))
			if boxed {
				box.Bg(opacity(black, 158)).Radius(5)
			}
			box.Body(func() {
				line := label(c, caption, fontSize, white).Align(ui.AlignCenter).Weight(text.Medium)
				if !boxed {
					line.Shadows(danmakuShadows(black)...)
				}
			})
		})
	}
	if !p.danmaku || state.Phase != video.Ready {
		return
	}
	width, y, fontSize := c.Size().W, float32(62), float32(19)
	if a.DesktopCaption {
		y = 30
	}
	if !p.sideHidden && !p.wide && c.Size().W >= 750 {
		width -= 340
	}
	if mini {
		width, y, fontSize = 420, 40, 13
	}
	for i, comment := range p.comments {
		age := state.Position.Seconds() - comment.position
		if age < 0 || age >= 7 {
			continue
		}
		x := width - float32(age/7)*(width+fontSize*float32(len([]rune(comment.text))))
		label(c, comment.text, fontSize, danmakuColors[comment.color]).Weight(text.Semibold).
			Shadows(danmakuShadows(opacity(black, 204))...).Layout(layout.Abs(x, y+float32(i%4)*(fontSize+4), layout.Unset, layout.Unset))
	}
}

func startupNoticeMessage(timeout time.Duration) string {
	return fmt.Sprintf("已等待 %d 秒，仍未开始播放。可以重试或切换线路。", int(timeout.Seconds()))
}
