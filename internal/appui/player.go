package appui

import (
	"context"
	"fmt"
	"image"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/playback"
	"github.com/tangoui/yingxia-player/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/a11y"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/icon"
	"github.com/tangoui/tango/ui/input"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/paint"
	"github.com/tangoui/tango/ui/text"
	"github.com/tangoui/tango/ui/theme"
	"github.com/tangoui/tango/video"
)

type playerState struct {
	movie                                       Movie
	episode, route, episodeRange, dmColor       int
	descending, sideHidden                      bool
	quality                                     string
	position, volume, sourceTipPosition         float64
	playing, muted, danmaku, mini, wide, failed bool
	tab, menu, message, comment                 string
	headers                                     map[string]string
	lastMotion, clickAt                         time.Time
	lastPointer                                 geom.Point
	playbackState                               playback.Snapshot
	opened, ready, ended, seekPressed           bool
	deadline                                    time.Time
	qualityResult                               <-chan []byte
	cancelQuality                               context.CancelFunc
	subtitleTrack                               int64
	resumeName                                  string
	resumePosition                              float64
	comments, onlineComments                    []playback.Comment
	danmakuResult                               <-chan danmakuResult
	cancelDanmaku                               context.CancelFunc
	danmakuEndpoint, danmakuStatus              string
	localAudio                                  []Episode
	audioInfo                                   playback.AudioInfo
	audioTags                                   <-chan playback.AudioInfo
	audioCover                                  <-chan image.Image
	coverRequested                              bool
}

func (a *App) OpenMovie(m Movie) {
	if a.Player != nil {
		a.Player.stopQualityProbe()
		a.Player.stopDanmaku()
	}
	if engine := a.engine(); engine != nil {
		a.savePlayback(time.Now(), true)
		engine.Close()
	}
	if a.PlaybackClose != nil {
		a.PlaybackClose()
	}
	a.DetailBusy = false
	a.playbackGeneration++
	vol, err := strconv.ParseFloat(a.option("默认音量", "80"), 64)
	if err != nil || !(vol >= 0 && vol <= 100) {
		vol = 80
	}
	a.Player = &playerState{movie: m, tab: "episodes", playing: true, volume: vol / 100, quality: "1080P",
		danmaku: a.option("进入播放时显示弹幕", "false") == "true"}
	a.DetailStatus = ""
	a.Player.openAudioPlaylist()
	if a.engine() != nil && a.rememberProgress() && m.Category != "直播" {
		entry := a.playbackHistory(m.Key)
		if len(a.Player.localAudio) > 0 {
			a.Player.restoreAudio(entry)
		} else if entry.Key != "" {
			a.Player.restore(entry)
		}
	}
	if a.Actions.Detail != nil && m.ID != "" {
		a.Actions.Detail(m)
	}
}

func (a *App) PlaybackGeneration() uint64 { return a.playbackGeneration }

func (a *App) ApplyDetail(generation uint64, m Movie, message string) {
	if a.Player != nil && generation == a.playbackGeneration {
		a.Player.movie = m
		if a.engine() != nil {
			a.Player.restoreEpisode()
		}
		a.Player.clamp()
		a.DetailBusy = false
		a.DetailStatus = message
	}
}

func (a *App) ClosePlayer() {
	if a.Player != nil {
		a.Player.stopQualityProbe()
		a.Player.stopDanmaku()
	}
	if engine := a.engine(); engine != nil {
		a.savePlayback(time.Now(), true)
		engine.Close()
	}
	if a.Player != nil && a.Player.wide && a.Actions.FullScreen != nil {
		a.Actions.FullScreen(false)
	}
	a.playbackGeneration++
	if a.PlaybackClose != nil {
		a.PlaybackClose()
	}
	a.Player = nil
	a.DetailBusy = false
}

func (p *playerState) clamp() {
	if p.route >= len(p.movie.Routes) {
		p.route = 0
	}
	if p.episode >= len(p.episodes()) {
		p.episode = 0
	}
}

func (p *playerState) episodes() []Episode {
	if len(p.localAudio) > 0 {
		return p.localAudio
	}
	if len(p.movie.Routes) == 0 {
		return nil
	}
	return p.movie.Routes[p.route].Episodes
}

func (p *playerState) request() PlaybackRequest {
	req := PlaybackRequest{Position: p.position}
	if es := p.episodes(); p.episode < len(es) {
		req.Address = es[p.episode].Address
		for name, value := range es[p.episode].Headers {
			if req.Headers == nil {
				req.Headers = make(map[string]string)
			}
			req.Headers[http.CanonicalHeaderKey(name)] = value
		}
	}
	if len(p.headers) > 0 {
		if req.Headers == nil {
			req.Headers = make(map[string]string)
		}
		for name, value := range p.headers {
			req.Headers[http.CanonicalHeaderKey(name)] = value
		}
	}
	return req
}

func (a *App) OpenLocal(path, name string) {
	a.OpenMovie(LocalMovie(path, name))
}

func (a *App) toggleWide() {
	if a.Player == nil {
		return
	}
	p := a.Player
	p.mini = false
	p.wide = !p.wide
	if a.Actions.FullScreen != nil {
		a.Actions.FullScreen(p.wide)
	}
}

func (a *App) toggleMini() {
	if a.Player == nil {
		return
	}
	p := a.Player
	if p.wide {
		a.toggleWide()
	}
	p.mini = !p.mini
}

func (a *App) Shortcut(action string) {
	if action == "search" {
		a.OpenSearch()
		return
	}
	if action == "open" {
		if a.Player != nil && !a.Player.mini {
			a.toggleMini()
		}
		a.Navigate("local")
		a.choose("video")
		return
	}
	if a.Player == nil || a.Modal != "" || a.SearchOpen {
		return
	}
	p := a.Player
	switch action {
	case "toggle":
		a.togglePlayback(p)
	case "back":
		a.seekPlayback(p, p.position-10)
	case "seek":
		a.seekPlayback(p, p.position+10)
	case "up":
		p.volume = min(1, p.volume+.1)
		p.muted = false
		a.setPlaybackAudio(p)
	case "down":
		p.volume = max(0, p.volume-.1)
		p.muted = false
		a.setPlaybackAudio(p)
	case "fullscreen":
		a.toggleWide()
	case "danmaku":
		if !p.audioOnly() {
			p.danmaku = !p.danmaku
		}
	case "mini":
		a.toggleMini()
	case "top":
		if a.Actions.Pin != nil {
			a.Actions.Pin()
		}
	case "prev":
		if p.episode > 0 {
			a.selectEpisode(p.episode - 1)
		}
	case "next":
		if p.episode+1 < len(p.episodes()) {
			a.selectEpisode(p.episode + 1)
		}
	case "shot":
		if engine := a.engine(); engine != nil {
			path := filepath.Join(os.TempDir(), "yingxia-"+time.Now().Format("20060102-150405")+".png")
			if err := engine.Screenshot(path); err != nil {
				a.runPlaybackCommand(err)
			} else {
				a.Message(path)
			}
		}
	case "mute":
		p.muted = !p.muted
		a.setPlaybackAudio(p)
	}
}

func (a *App) selectEpisode(index int) {
	p := a.Player
	if index < 0 || index >= len(p.episodes()) {
		return
	}
	if a.engine() != nil {
		a.reloadPlayback(p)
		p.comments = nil
	}
	p.episode, p.position, p.failed = index, 0, false
	if len(p.localAudio) > 0 {
		track := p.localAudio[index]
		p.movie = LocalMovie(track.Address, track.Name)
		if a.rememberProgress() {
			p.restoreAudio(a.playbackHistory(p.movie.Key))
		}
	}
}

func (a *App) selectRoute(index int) {
	p := a.Player
	if index < 0 || index >= len(p.movie.Routes) {
		return
	}
	if a.engine() != nil {
		if p.ended {
			p.position = 0
		}
		a.reloadPlayback(p)
	}
	if len(p.episodes()) > p.episode {
		name := p.episodes()[p.episode].Name
		for i, e := range p.movie.Routes[index].Episodes {
			if e.Name == name {
				p.episode = i
				break
			}
		}
	}
	p.route, p.failed = index, false
	p.clamp()
}

func (a *App) player(c *ui.Context) {
	p := a.Player
	if a.Modal == "" && !a.SearchOpen && !a.Notifications {
		if !p.mini && c.Escape() {
			if p.wide {
				a.toggleWide()
			} else {
				a.ClosePlayer()
			}
			c.Invalidate()
			return
		}
		for _, key := range c.KeysFor(0) {
			if !key.Down {
				continue
			}
			name := key.Key.String()
			if key.Mods.Has(input.ModShift) {
				name = "Shift+" + name
			}
			if key.Mods.Has(input.ModAlt) {
				name = "Alt+" + name
			}
			if key.Mods.Shortcut() {
				name = "CmdOrCtrl+" + name
			}
			for _, binding := range bindings {
				if strings.EqualFold(a.binding(binding), name) {
					if a.Actions.Keys == nil || binding.id != "search" && binding.id != "open" {
						a.Shortcut(binding.id)
						c.Invalidate()
					}
					break
				}
			}
		}
	}
	a.syncPlayback(c, p)
	if p.mini {
		a.mini(c, p)
		return
	}
	bounds := fillBounds()
	if a.DesktopCaption {
		a.desktopPlayerTitleBar(c, p)
		bounds = layout.Abs(0, topHeight, 0, 0)
	}
	frame := ui.Div(c, bounds, layout.Dir(layout.Row)).Bg(stage)
	frame.Opacity(c.AnimFrom(frame.ID(), "open", 0, 1, playerTransition)).Body(func() {
		ui.Column(c, func() {
			a.stage(c, p)
			if !p.audioOnly() {
				a.danmakuBar(c, p)
			}
		}, layout.Fill())
		if !p.wide && !p.sideHidden && c.Size().W >= 750 {
			a.playerSidebar(c, p)
		}
	})
}

func (a *App) stage(c *ui.Context, p *playerState) {
	scene := a.measuredBox(c, ".vid", layout.Fill(), layout.Dir(layout.Stack)).Bg(stage).Clip()
	hit := scene.Interact(input.CursorDefault)
	point, in := c.Pointer()
	if p.lastMotion.IsZero() || in && p.lastPointer != point {
		p.lastMotion = c.Now()
		p.lastPointer = point
	}
	if hit.Clicked && !p.failed {
		if hit.Clicks >= 2 {
			p.clickAt = time.Time{}
			a.toggleWide()
			c.Invalidate()
		} else {
			p.clickAt = c.Now().Add(270 * time.Millisecond)
		}
	}
	if !p.clickAt.IsZero() {
		if !c.Now().Before(p.clickAt) {
			a.togglePlayback(p)
			p.clickAt = time.Time{}
		} else {
			c.WakeAt(p.clickAt)
		}
	}
	showControls := p.failed || p.playbackState.StartupNotice != 0 || !p.playing || p.menu != "" || c.Now().Before(p.lastMotion.Add(controlsIdle))
	target := float32(0)
	if showControls {
		target = 1
	}
	controlsOpacity := c.Anim(scene.ID(), "controls", target, 300*time.Millisecond)
	if deadline := p.lastMotion.Add(controlsIdle); c.Now().Before(deadline) {
		c.WakeAt(deadline)
	}
	scene.Body(func() {
		a.drawPlayback(c, p, 0, func() {
			if a.Preview {
				a.previewScene(c, p.movie.Hue+p.episode*13, p.movie.Art == "moon")
				a.previewSubtitle(c, p, controlsOpacity, false)
			} else {
				ui.Div(c, fillBounds(), layout.Center()).Body(func() {
					heading(c, p.movie.Title, 24, opacity(white, 116)).Ellipsis()
				})
			}
		}, func() {
			if p.audioOnly() && p.playbackState.Phase != video.Loading {
				a.audioStage(c, p, false)
			}
			if a.engine() != nil {
				a.playbackOverlay(c, p, controlsOpacity, false)
			}
			if a.engine() == nil && !p.audioOnly() && p.danmaku && p.comment != "" {
				for i, t := range []string{p.comment, "前方高能！！", "这一帧可以当壁纸"} {
					if t == "" || i > 0 && !a.Preview {
						continue
					}
					color := danmakuColors[p.dmColor]
					if i > 0 {
						color = danmakuColors[i]
					}
					label(c, t, 19, opacity(color, 235)).Weight(text.Semibold).Shadows(danmakuShadows(opacity(black, 204))...).
						Layout(layout.Abs(20+float32(i)*115, 62+float32(i)*34, layout.Unset, layout.Unset))
				}
			}
			if p.failed || p.playbackState.StartupNotice != 0 {
				a.failure(c, p)
			}
			if controlsOpacity > 0 {
				chrome := ui.Div(c, fillBounds(), layout.Dir(layout.Stack)).Opacity(controlsOpacity)
				chrome.Body(func() {
					ui.Disabled(c, !showControls, func() {
						a.playerChrome(c, p)
					})
				})
			}
			if a.Preview && !a.DesktopCaption {
				ui.Row(c, func() { windowLights(c) }, layout.Abs(16, 16, layout.Unset, layout.Unset), layout.Gap(8))
			}
			if !p.playing && !p.failed {
				ui.Div(c, fillBounds(), layout.Center()).Body(func() {
					ui.Div(c, layout.Size(76, 76), layout.Center()).Radius(38).Bg(opacity(black, 120)).Border(1, opacity(white, 38)).
						Body(func() { ui.Icon(c, iconPlay).Size(30).Color(white) })
				})
			}
		})
	})
}

func (a *App) desktopPlayerTitleBar(c *ui.Context, p *playerState) {
	ui.ConfigProvider(c).Components(theme.Components{TitleBar: theme.TitleBarToken{
		Bg: stage, ControlColor: opacity(white, 218), ControlInactive: opacity(white, 140),
		ControlHoverBg: opacity(white, 31), ControlActiveBg: opacity(white, 50),
	}}).Body(func() {
		a.desktopTitleBar(c).Menu(func() { a.playerTitle(c, p) }).
			Tools(func() { ui.Row(c, func() { a.playerSourceLabel(c, p) }, layout.Middle(), layout.Gap(8)) }).
			Layout(layout.Abs(0, 0, 0, layout.Unset)).Action()
	})
}

func (a *App) playerChrome(c *ui.Context, p *playerState) {
	if !a.DesktopCaption {
		ui.Div(c, layout.Abs(0, 0, 0, layout.Unset), layout.H(86)).Paint(func(l *paint.List, r geom.Rect) {
			l.LinearStops(r, geom.Radii{}, geom.Pt(r.X, r.Y), geom.Pt(r.X, r.Bottom()),
				paint.Stop{Offset: 0, Color: opacity(black, 166)}, paint.Stop{Offset: 1, Color: opacity(black, 0)})
		})
		ui.Row(c, func() {
			a.playerTitle(c, p)
			ui.Spacer(c)
			a.playerSourceLabel(c, p)
		}, layout.Abs(84, 14, 18, layout.Unset), layout.Middle(), layout.Gap(12))
	}
	a.controls(c, p, false)
}

func (a *App) playerTitle(c *ui.Context, p *playerState) {
	back := ui.Div(c, layout.Size(32, 32), layout.Center()).Radius(16).Bg(opacity(white, 26))
	hit := buttonBox(back, tr(c, "返回"))
	if hit.Hovered {
		back.Bg(opacity(white, 51))
	}
	back.Body(func() { ui.Icon(c, iconLeft).Size(18).Color(white) })
	if hit.Clicked {
		c.SetFocus(0)
		a.ClosePlayer()
		c.Invalidate()
	}
	ui.Row(c, func() {
		label(c, p.movie.Title, 16, white).Weight(text.Semibold).Ellipsis()
		if !p.audioOnly() {
			label(c, p.episodeName(), 13, opacity(white, 153)).Ellipsis()
		}
	}, layout.Gap(8), layout.Middle())
}

func (a *App) playerSourceLabel(c *ui.Context, p *playerState) {
	if quality := a.playbackQuality(p); quality != "" {
		ui.Div(c, layout.PadVH(3, 6), layout.Center()).Radius(5).Border(1, opacity(white, 77)).
			Body(func() { heading(c, quality, 10.5, white).LetterSpacing(.5).NoWrap() })
	}
	if p.route < len(p.movie.Routes) {
		route := p.movie.Routes[p.route]
		label(c, strings.Trim(route.Site+" · "+route.Name, " ·"), 12, opacity(white, 179)).Ellipsis()
	}
}

func (a *App) playbackQuality(p *playerState) string {
	if p.audioOnly() {
		return ""
	}
	if a.engine() == nil {
		return p.quality
	}
	if p.playbackState.Height > 0 {
		return fmt.Sprintf("%dP", p.playbackState.Height)
	}
	return ""
}

func (p *playerState) duration() float64 {
	if p.opened {
		return p.playbackState.Duration.Seconds()
	}
	switch p.movie.Category {
	case "电影":
		return 7680
	case "本地":
		if minutes, seconds, ok := strings.Cut(p.movie.Notes, ":"); ok {
			m, mErr := strconv.Atoi(minutes)
			s, sErr := strconv.Atoi(seconds)
			if mErr == nil && sErr == nil && m*60+s > 0 {
				return float64(m*60 + s)
			}
		}
	}
	return 2700
}

func (p *playerState) episodeName() string {
	if p.episode < len(p.episodes()) {
		name := p.episodes()[p.episode].Name
		if _, err := strconv.Atoi(name); err == nil {
			return "第 " + name + " 集"
		}
		return name
	}
	return ""
}

func playbackTime(seconds float64) string {
	total := max(0, int(seconds))
	if total >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", total/3600, total/60%60, total%60)
	}
	return fmt.Sprintf("%d:%02d", total/60, total%60)
}

func danmakuShadows(col theme.Color) []ui.TextShadow {
	return []ui.TextShadow{{X: 1, Blur: 1, Color: col}, {X: -1, Blur: 1, Color: col},
		{Y: 1, Blur: 1, Color: col}, {Y: -1, Blur: 1, Color: col}}
}

func (a *App) previewSubtitle(c *ui.Context, p *playerState, controls float32, mini bool) {
	captions := [][2]string{
		{"这案子，不止一条人命。", "This case involves more than one life."},
		{"上元夜的灯，从来没灭过。", "The lanterns of the festival never went out."},
		{"你画的人，三天前就死了。", "The man you painted died three days ago."},
		{"我只信证据，不信鬼神。", "I trust evidence, not ghosts."},
		{"城门落锁之前，必须找到他。", "We must find him before the gates close."},
		{},
		{"二十年前，也是这样一个雪夜。", "Twenty years ago, it was a snowy night like this."},
	}
	if p.movie.Category == "本地" {
		captions = [][2]string{
			{"在阳光照不到的地方，生命依然繁盛。", "Where sunlight never reaches, life still thrives."},
			{"这片珊瑚礁，已经生长了五千年。", "This reef has been growing for five thousand years."},
			{},
			{"每一次潮汐，都是一次迁徙。", "Every tide is a migration."},
		}
	}
	lines := captions[int(p.position/4)%len(captions)]
	if lines[0] == "" {
		return
	}
	// The bilingual prototype leaves one line of space below its English caption.
	bottom, size := 64+50*controls, float32(21)
	if mini {
		bottom, size = 11, 13
	}
	ui.Column(c, func() {
		label(c, lines[0], size, white).LineHeight(size*1.45).Align(ui.AlignCenter).Weight(text.Medium).
			LetterSpacing(1).Shadows(ui.TextShadow{Blur: 3, Color: black}, ui.TextShadow{Blur: 3, Color: black},
			ui.TextShadow{Y: 2, Blur: 6, Color: opacity(black, 204)})
		if !mini {
			label(c, lines[1], 14, opacity(white, 191)).LineHeight(19).Weight(text.Medium).
				LetterSpacing(1).Align(ui.AlignCenter).Shadows(ui.TextShadow{Blur: 3, Color: black})
		}
	}, layout.Abs(0, layout.Unset, 0, bottom), layout.Gap(3))
}

func (a *App) controls(c *ui.Context, p *playerState, mini bool) {
	if mini {
		a.seekBar(c, p, true)
		return
	}
	a.measuredBox(c, ".pbot", layout.Abs(0, layout.Unset, 0, 0), layout.Dir(layout.Stack), layout.H(108)).
		Paint(func(l *paint.List, r geom.Rect) {
			l.LinearStops(r, geom.Radii{}, geom.Pt(r.X, r.Y), geom.Pt(r.X, r.Bottom()),
				paint.Stop{Offset: 0, Color: opacity(black, 0)}, paint.Stop{Offset: 1, Color: opacity(black, 199)})
		}).Body(func() {
		ui.Column(c, func() {
			a.seekBar(c, p, false)
			ui.Row(c, func() {
				ic, name := iconPlay, "播放"
				if p.playing {
					ic, name = iconPause, "暂停"
				}
				a.playButton(c, ic, name, "toggle")
				if p.movie.Category != "电影" {
					if a.engine() != nil && (len(p.episodes()) > 1 || len(p.localAudio) > 0) {
						name := "上一集"
						if p.movie.Category == "直播" {
							name = "上一频道"
						} else if p.audioOnly() {
							name = "上一首"
						}
						a.playButton(c, iconLeft, name, "prev")
					}
					name := "下一集"
					if p.movie.Category == "直播" {
						name = "下一频道"
					} else if p.audioOnly() {
						name = "下一首"
					}
					a.playButton(c, iconNext, name, "next")
				}
				if p.movie.Category == "直播" {
					label(c, tr(c, "直播"), 12.5, white)
				} else {
					ui.RichText(c, ui.Span{Text: playbackTime(p.position) + " ", Color: opacity(white, 217)},
						ui.Span{Text: "/ " + playbackTime(p.duration()), Color: opacity(white, 128)}).Size(12.5)
				}
				ui.Spacer(c)
				if !p.audioOnly() {
					ui.Row(c, func() {
						label(c, tr(c, "弹"), 12.5, opacity(white, 224)).Weight(text.Semibold).NoWrap()
						a.toggleSwitch(c, "弹幕", &p.danmaku, opacity(white, 64))
					}, layout.H(34), layout.Middle(), layout.PadVH(0, 8), layout.Gap(5))
					if a.engine() == nil {
						a.playerMenu(c, p, "quality", p.quality, nil, []string{"4K", "1080P", "720P", "480P"}, p.quality, func(value string) { p.quality = value })
					} else if quality := a.playbackQuality(p); quality != "" {
						label(c, quality, 12, opacity(white, 217)).NoWrap()
					}
				}
				speed := a.option("默认倍速", "1.0x")
				rateLabel := speed
				if speed == "1.0x" {
					rateLabel = "倍速"
				}
				a.playerMenu(c, p, "speed", rateLabel, nil, []string{"3x", "2x", "1.5x", "1.25x", "1.0x", "0.75x", "0.5x"}, speed,
					func(value string) {
						a.SetOption("默认倍速", value)
						if engine := a.engine(); engine != nil {
							a.runPlaybackCommand(engine.SetSpeed(playbackSpeed(value)))
						}
					})
				if !p.audioOnly() {
					if engine := a.engine(); engine != nil {
						a.playbackSubtitleMenu(c, p, engine)
					} else {
						a.playerMenu(c, p, "subtitles", "字幕与音轨", iconSubtitles, []string{"中英双语", "简体中文", "关闭字幕"}, a.option("字幕语言", "中英双语"),
							func(value string) { a.SetOption("字幕语言", value) })
					}
				}
				a.playerVolume(c, p)
				a.playButton(c, iconMini, "迷你小窗", "mini")
				if a.controlButton(c, iconSidebar, "收起或展开侧栏", 34) {
					p.sideHidden = !p.sideHidden
					c.Invalidate()
				}
				a.playButton(c, iconFullScreen, "全屏", "fullscreen")
			}, layout.Middle(), layout.Gap(6))
		}, layout.Abs(18, 40, 18, 12), layout.Gap(4))
	})
}

func (a *App) seekBar(c *ui.Context, p *playerState, mini bool) {
	if a.engine() != nil && (p.movie.Category == "直播" || p.duration() <= 0) {
		return
	}
	height := float32(18)
	options := []layout.Option{layout.H(height)}
	if mini {
		height = 6
		options = []layout.Option{layout.H(height), layout.Abs(0, layout.Unset, 0, 0)}
	}
	bar := ui.Div(c, options...)
	hit := bar.Interact(input.CursorPointer)
	at, _ := c.Pointer()
	if hit.Pressed || hit.Clicked || p.seekPressed {
		if rect := bar.Rect(); rect.W > 0 {
			position := float64(min(1, max(0, (at.X-rect.X)/rect.W))) * p.duration()
			if a.engine() == nil || hit.Clicked || !hit.Pressed {
				a.seekPlayback(p, position)
			} else {
				p.position = position
			}
			c.Invalidate()
		}
	}
	p.seekPressed = hit.Pressed
	position := float32(max(0, min(1, p.position/p.duration())))
	bar.Paint(func(l *paint.List, r geom.Rect) {
		thickness, radius := float32(4), float32(2)
		if mini {
			thickness, radius = 3, 0
		} else if hit.Hovered || hit.Pressed {
			thickness = 6
		}
		if a.Preview && !mini && hit.Hovered {
			a.seekHeatmap(l, r)
		}
		track := geom.R(r.X, r.Y+(height-thickness)/2, r.W, thickness)
		l.Fill(track, geom.Rad(radius), opacity(white, 51))
		buffer := position
		if a.engine() == nil {
			buffer = min(position+.12, 1)
		}
		l.Fill(geom.R(track.X, track.Y, track.W*buffer, track.H), geom.Rad(radius), opacity(white, 77))
		elapsed := geom.R(track.X, track.Y, track.W*position, track.H)
		l.LinearStops(elapsed, geom.Rad(radius), geom.Pt(track.X, track.Y), geom.Pt(track.Right(), track.Y),
			paint.Stop{Offset: 0, Color: a.p.accent}, paint.Stop{Offset: 1, Color: a.p.glow})
		if mini {
			return
		}
		skip := a.State.Skip[p.movie.Key]
		if a.Preview && p.movie.Category == "本地" {
			skip.Intro = int(p.duration() * .033)
			skip.Outro = int(p.duration() * .05)
		}
		for _, marker := range []float64{float64(skip.Intro), p.duration() - float64(skip.Outro)} {
			if marker > 0 && marker < p.duration() {
				l.Fill(geom.R(track.X+track.W*float32(marker/p.duration()), track.Y-1, 3, track.H+2), geom.Rad(1), hex(0xffd166))
			}
		}
		if hit.Hovered || hit.Pressed {
			x := track.X + track.W*position
			l.Fill(geom.R(x-11, r.Y-2, 22, 22), geom.Rad(11), opacity(a.p.accent, 102))
			l.Fill(geom.R(x-7, r.Y+2, 14, 14), geom.Rad(7), white)
		}
	})
	if !mini && hit.Hovered && bar.Rect().W >= 170 {
		offset := min(bar.Rect().W-85, max(85, at.X-bar.Rect().X))
		at := max(0, min(1, (at.X-bar.Rect().X)/bar.Rect().W))
		bar.Style(layout.Dir(layout.Stack))
		bar.Body(func() {
			ui.Column(c, func() {
				ui.Div(c, layout.Size(170, 96), layout.Dir(layout.Stack)).Radius(8).Border(2, opacity(white, 230)).Clip().
					Body(func() { a.art(c, p.movie, true, false, fillBounds()) })
				label(c, playbackTime(float64(at)*p.duration()), 12, white).Align(ui.AlignCenter).Weight(text.Semibold).
					Shadows(ui.TextShadow{Y: 1, Blur: 4, Color: black})
			}, layout.Abs(offset-85, layout.Unset, layout.Unset, 26), layout.W(170), layout.Gap(6))
		})
	}
}

// seekHeatmap is the deterministic viewing-activity curve for preview media.
func (a *App) seekHeatmap(l *paint.List, r geom.Rect) {
	bottom := r.Bottom() - 6
	path := paint.NewPath().MoveTo(r.X, bottom)
	seed := uint32(42)
	for x := 0; x <= 400; x += 8 {
		seed = 1664525*seed + 1013904223
		sample := float64(x)
		peak := 11.0
		if x > 240 && x < 300 {
			peak = 20
		}
		height := (math.Sin(sample*.05)*.3 + .5 + math.Sin(sample*.013+1)*.4) * peak
		height += 3 * float64(seed) / (1 << 32)
		path.LineTo(r.X+r.W*float32(x)/400, bottom-float32(min(21, height)))
	}
	path.LineTo(r.Right(), bottom).Close()
	l.Path(path, opacity(a.p.accent, 80))
	l.StrokePath(path, paint.StrokeStyle{Width: 1}, opacity(a.p.accent, 230))
}

func (a *App) toggleSwitch(c *ui.Context, name string, value *bool, inactive theme.Color) bool {
	name = tr(c, name)
	track := ui.Div(c, layout.Size(30, 17), layout.Shrink(0)).Radius(9)
	hit := track.Focusable(input.CursorPointer)
	if hit.Clicked {
		*value = !*value
		c.Invalidate()
	}
	track.A11y(func(node *a11y.Node) {
		node.Role, node.Name = a11y.RoleSwitch, name
		node.Actions |= a11y.Press | a11y.Focus
		if *value {
			node.States |= a11y.Checked
		}
	})
	bg, shift := inactive, float32(0)
	if *value {
		bg, shift = a.p.accent, 13
	}
	shift = c.Anim(track.ID(), "thumb", shift, overlayTransition)
	track.Bg(bg).Paint(func(l *paint.List, r geom.Rect) {
		l.Fill(geom.R(r.X+2+shift, r.Y+2, 13, 13), geom.Rad(6.5), white)
		if hit.FocusVisible {
			l.Stroke(r, geom.Rad(9), 1, a.p.accent)
		}
	})
	return hit.Clicked
}

func (a *App) controlButton(c *ui.Context, ic *icon.Icon, name string, width float32) bool {
	name = tr(c, name)
	b := ui.Div(c, layout.H(34), layout.MinW(width), layout.PadVH(0, 8), layout.Center(), layout.Shrink(0)).Radius(8)
	hit := buttonBox(b, name)
	if hit.Hovered || hit.FocusVisible {
		b.Bg(opacity(white, 31))
	}
	b.Body(func() {
		if ic != nil {
			ui.Icon(c, ic).Size(20).Color(opacity(white, 224))
		} else {
			label(c, name, 12.5, opacity(white, 224)).Weight(text.Semibold).NoWrap()
		}
	})
	return hit.Clicked
}

func (a *App) playerMenu(c *ui.Context, p *playerState, id, name string, ic *icon.Icon, options []string, active string, update func(string)) {
	ui.Div(c, layout.Dir(layout.Stack), layout.Shrink(0)).Body(func() {
		if a.controlButton(c, ic, name, 34) {
			if p.menu == id {
				p.menu = ""
			} else {
				p.menu = id
			}
			c.SetFocus(0)
			c.Invalidate()
		}
		if p.menu != id {
			return
		}
		width := float32(120)
		style := c.TextStyle(12, text.Regular)
		for _, value := range options {
			width = max(width, min(320, text.Width(tr(c, value), style)+32))
		}
		ui.Div(c, layout.Abs(layout.Unset, layout.Unset, 0, 44), layout.W(width), layout.Pad(6)).Radius(12).
			Border(1, opacity(white, 26)).Shadow([]paint.Shadow{{Y: 12, Blur: 40, Color: opacity(black, 128)}}).
			Paint(func(l *paint.List, r geom.Rect) {
				l.BackdropBlur(r, geom.Rad(12), 16)
				l.Fill(r, geom.Rad(12), opacity(hex(0x16181e), 235))
			}).Body(func() {
			for _, value := range options {
				row := ui.Div(c, layout.H(30), layout.PadVH(0, 10), layout.Middle()).Radius(6)
				display := tr(c, value)
				hit := buttonBox(row, display)
				col := white
				if value == active || hit.Hovered {
					row.Bg(opacity(white, 26))
				}
				if value == active {
					col = a.p.accent
				}
				row.Body(func() { label(c, display, 12, col).Ellipsis() })
				if hit.Clicked {
					update(value)
					p.menu = ""
					c.Invalidate()
				}
			}
		})
	})
}

func (a *App) playerVolume(c *ui.Context, p *playerState) {
	volume := ui.Div(c, layout.Dir(layout.Row), layout.Middle(), layout.Shrink(0))
	point, inside := c.Pointer()
	show := inside && volume.Rect().Contains(point)
	volume.Body(func() {
		ic := iconVolume
		if p.muted || p.volume == 0 {
			ic = iconMute
		}
		a.playButton(c, ic, "静音", "mute")
		if show {
			if ui.Slider(c, &p.volume, 0, 1).Layout(layout.W(84)).Changed() {
				p.muted = false
				a.setPlaybackAudio(p)
				c.Invalidate()
			}
		}
	}).Cursor(input.CursorDefault)
}

func (a *App) playButton(c *ui.Context, ic *icon.Icon, label, action string) {
	if a.controlButton(c, ic, label, 34) {
		a.Shortcut(action)
		c.SetFocus(0)
		c.Invalidate()
	}
}

var danmakuColors = []theme.Color{white, hex(0xffd166), hex(0x7bdff2), hex(0xff8fa3), hex(0xb8f2a0)}

func (a *App) danmakuBar(c *ui.Context, p *playerState) {
	a.measuredBox(c, ".dmbar", layout.Dir(layout.Row), layout.H(56), layout.Shrink(0), layout.Middle(), layout.PadVH(0, 18), layout.Gap(12)).
		Bg(hex(0x0d0e12)).Paint(func(l *paint.List, r geom.Rect) {
		l.Fill(geom.R(r.X, r.Y, r.W, 1), geom.Radii{}, opacity(white, 15))
	}).Body(func() {
		ui.Row(c, func() {
			ui.Icon(c, iconFlame).Size(18).Color(opacity(white, 140))
			if a.Preview {
				label(c, "2,318", 12, white).Weight(text.Semibold).NoWrap()
				viewers := a.Format("条弹幕 · %.1f 万人在看", p.movie.Score*1.3)
				if p.movie.Category == "本地" {
					viewers = "条弹幕 · 已按文件名自动匹配"
				}
				label(c, viewers, 12, opacity(white, 140)).NoWrap()
			} else {
				label(c, tr(c, "弹幕"), 12, opacity(white, 140)).NoWrap()
				if p.danmakuStatus != "" {
					label(c, tr(c, p.danmakuStatus), 12, opacity(white, 140)).NoWrap()
				}
			}
		}, layout.Gap(8), layout.Middle())
		protect := a.option("防挡字幕", "true") == "true"
		protectColor := opacity(white, 165)
		if protect {
			protectColor = a.p.accent
		}
		if a.textButton(c, "防挡字幕", nil, 34, theme.Color{}, protectColor) {
			a.SetOption("防挡字幕", strconv.FormatBool(!protect))
		}
		if a.controlButton(c, iconSettings, "弹幕设置", 34) {
			a.toggleMini()
			a.Settings = "dm"
			a.Navigate("settings")
			c.Invalidate()
		}
		ui.Spacer(c)
		ui.Div(c, layout.Dir(layout.Row), layout.H(36), layout.Middle(), layout.W(520), layout.Shrink(1), layout.MinW(35), layout.PadSE(0, 14, 4)).
			Radius(18).Bg(opacity(white, 18)).Border(1, opacity(white, 20)).Body(func() {
			ui.Row(c, func() {
				for i, color := range danmakuColors {
					b := ui.Div(c, layout.Size(14, 14)).Radius(7).Bg(color)
					outline, width := opacity(white, 38), float32(1.5)
					if i == p.dmColor {
						outline, width = white, 2
					}
					b.Shadow([]paint.Shadow{{Spread: width, Color: outline}})
					if buttonBox(b, tr(c, []string{"白色", "黄色", "水蓝色", "粉色", "绿色"}[i])).Clicked {
						p.dmColor = i
						c.Invalidate()
					}
				}
			}, layout.Gap(5))
			ui.Gap(c, 8)
			submitted := a.danmakuInput(c, p)
			if a.action(c, "发送", nil, true) || submitted {
				if message := strings.TrimSpace(p.message); message != "" {
					p.comment, p.message, p.danmaku = message, "", true
					if a.engine() != nil {
						color := danmakuColors[p.dmColor]
						rgb := uint32(color.R)<<16 | uint32(color.G)<<8 | uint32(color.B)
						p.comments = append(p.comments, playback.Comment{Position: p.position, Color: rgb, Text: message})
						playback.SortComments(p.comments)
					}
				}
				c.SetFocus(0)
				c.Invalidate()
			}
		})
	})
}

func (a *App) danmakuInput(c *ui.Context, p *playerState) (submitted bool) {
	local := *c.Theme
	local.Text = hex(0xf8fafc)
	local.Primary.Base = hex(0xa4c7ff)
	local.Components.Input.ContentColor = local.Text
	local.Components.Input.PlaceholderColor = hex(0xbec6d3)
	ui.ConfigProvider(c).Theme(&local).Body(func() {
		in := ui.Input(c, &p.message).Borderless().Placeholder(tr(c, "发个友善的弹幕见证当下")).MaxLength(40).
			A11yLabel(tr(c, "弹幕文字")).Layout(layout.Grow(1), layout.MinW(35), layout.H(32))
		submitted = in.Submitted()
	})
	return submitted
}

func (a *App) playerSidebar(c *ui.Context, p *playerState) {
	type tab struct{ id, label string }
	tabs := []tab{{"episodes", "选集"}, {"sources", "换源"}, {"info", "简介"}}
	switch p.movie.Category {
	case "本地":
		tabs = []tab{{"episodes", "目录"}, {"info", "文件信息"}}
	case "电影":
		tabs[0].label = "播放"
	case "直播":
		tabs = []tab{{"episodes", "频道"}}
	}
	a.measuredBox(c, ".pside", layout.W(340), layout.Shrink(0), layout.Padding(geom.Insets{Left: 1})).Bg(hex(0x121318)).
		Paint(func(l *paint.List, r geom.Rect) { l.Fill(geom.R(r.X, r.Y, 1, r.H), geom.Radii{}, opacity(white, 15)) }).Body(func() {
		a.observeBounds(".ptabs", ui.Row(c, func() {
			for _, tab := range tabs {
				b := ui.Div(c, layout.H(38), layout.Center(), layout.PadVH(0, 12))
				col, weight := opacity(white, 140), text.Regular
				if p.tab == tab.id || p.tab == "skip" && tab.id == "info" {
					col, weight = white, text.Semibold
					b.Paint(func(l *paint.List, r geom.Rect) {
						l.Fill(geom.R(r.X+12, r.Bottom()-1.5, r.W-24, 2.5), geom.Rad(2), a.p.accent)
					})
				}
				hit := buttonBox(b, tr(c, tab.label))
				b.Body(func() { label(c, tr(c, tab.label), 14, col).Weight(weight).NoWrap() })
				if hit.Clicked {
					p.tab = tab.id
					if p.tab == "sources" {
						p.sourceTipPosition = p.position
					}
					c.SetFocus(0)
					c.Invalidate()
				}
			}
		}, layout.Gap(2), layout.Padding(geom.Insets{Top: 14, Left: 16, Right: 16})))
		ui.Div(c, layout.H(1)).Bg(opacity(white, 15))
		ui.Key(c, p.tab, func() {
			a.observeBounds(".pbody", ui.Scroll(c, func() {
				ui.Column(c, func() {
					if p.tab != "sources" && p.movie.Category != "本地" && p.movie.Category != "直播" {
						a.playerHeading(c, p)
					}
					if a.DetailBusy {
						label(c, tr(c, "正在读取详情…"), 13, opacity(white, 160))
					}
					if a.DetailStatus != "" {
						label(c, a.DetailStatus, 13, opacity(white, 160)).Lines(3)
					}
					switch p.tab {
					case "episodes":
						a.episodeList(c, p)
						if p.movie.Category != "本地" && p.movie.Category != "直播" {
							a.episodeOptions(c, p)
						}
					case "sources":
						a.routeList(c, p)
					case "info", "skip":
						a.movieInfo(c, p)
					}
				}, layout.Pad(16))
			}, layout.Fill()).Box)
		})
	})
}

func (a *App) playerHeading(c *ui.Context, p *playerState) {
	a.observeBounds(".pside .shead", ui.Row(c, func() {
		a.art(c, p.movie, false, false, layout.Size(62, 84))
		ui.Column(c, func() {
			heading(c, p.movie.Title, 16, white).Ellipsis()
			ui.RichText(c, ui.Span{Text: fmt.Sprintf("%.1f", p.movie.Score), Color: hex(0xffc857), Bold: true},
				ui.Span{Text: " · " + movieMetaWithGenres(p.movie), Color: opacity(white, 140)}).Size(12).
				Layout(layout.H(19.2), layout.Margin(geom.Insets{Top: 5}))
			status := episodeStatus(p.movie)
			if _, total, ok := strings.Cut(p.movie.Notes, " / "); ok && strings.HasPrefix(status, "更新至第 ") {
				status += " · 共 " + total
			}
			label(c, status, 12, opacity(white, 140)).LineHeight(18.2).Ellipsis()
			ui.Row(c, func() {
				follow := slices.ContainsFunc(a.State.Following, func(e store.Entry) bool { return e.Key == p.movie.Key })
				if a.playerPill(c, iconBookmark, "追剧", follow) {
					a.toggleFollow(p.movie)
					c.Invalidate()
				}
				if a.playerPill(c, iconShare, "分享", false) {
					a.sharePlayback(p)
					c.Invalidate()
				}
			}, layout.Gap(6), layout.Margin(geom.Insets{Top: 8}))
		}, layout.Fill())
	}, layout.Gap(12), layout.Margin(geom.Insets{Bottom: 16})))
}

func (a *App) sharePlayback(p *playerState) {
	address := p.request().Address
	if address == "" || a.Actions.Copy == nil {
		a.Message("当前片源没有可分享的链接")
		return
	}
	if err := a.Actions.Copy(address); err != nil {
		a.Message("无法复制分享链接")
		return
	}
	a.Message("已复制分享链接")
}

func (a *App) playerPill(c *ui.Context, ic *icon.Icon, title string, active bool) bool {
	b := ui.Div(c, layout.Dir(layout.Row), layout.H(26), layout.Middle(), layout.PadVH(0, 10), layout.Gap(4), layout.NoStretch()).Radius(13)
	color, bg := white, opacity(white, 20)
	if active {
		color, bg = a.p.accent, opacity(a.p.accent, 56)
	}
	hit := buttonBox(b, title)
	b.Bg(bg).Body(func() {
		if ic != nil {
			ui.Icon(c, ic).Size(14).Color(color)
		}
		label(c, title, 12, color).NoWrap()
	})
	return hit.Clicked
}

func (a *App) episodeOptions(c *ui.Context, p *playerState) {
	ui.Div(c, layout.PadVH(4, 12), layout.Margin(geom.Insets{Top: 18})).Radius(12).Bg(opacity(white, 10)).Body(func() {
		ui.Row(c, func() {
			label(c, tr(c, "自动连播"), 13, opacity(white, 217)).NoWrap()
			ui.Spacer(c)
			value := a.option("自动连播", "true") == "true"
			if a.toggleSwitch(c, "自动连播", &value, opacity(white, 64)) {
				a.SetOption("自动连播", strconv.FormatBool(value))
			}
		}, layout.H(42), layout.Middle())
		ui.Row(c, func() {
			label(c, tr(c, "跳过片头片尾"), 13, opacity(white, 217)).NoWrap()
			skip := a.State.Skip[p.movie.Key]
			label(c, tr(c, "本剧 ")+playbackTime(float64(skip.Intro))+" / "+playbackTime(float64(skip.Outro)), 11.5, opacity(white, 115)).NoWrap()
			ui.Spacer(c)
			enabled := a.option("跳过片头片尾", "true") == "true"
			if a.toggleSwitch(c, "跳过片头片尾", &enabled, opacity(white, 64)) {
				a.SetOption("跳过片头片尾", strconv.FormatBool(enabled))
				if enabled {
					p.tab = "skip"
				}
			}
		}, layout.H(42), layout.Middle(), layout.Gap(6)).Paint(playerOptionBorder)
		timer := ui.Div(c, layout.Dir(layout.Row), layout.H(42), layout.Middle()).Paint(playerOptionBorder)
		hit := buttonBox(timer, tr(c, "定时关闭"))
		timer.Body(func() {
			label(c, tr(c, "定时关闭"), 13, opacity(white, 217)).NoWrap()
			ui.Spacer(c)
			label(c, tr(c, "不开启 ›"), 11.5, opacity(white, 115)).NoWrap()
		})
		if hit.Clicked {
			a.Message("定时关闭：本集播完后")
			c.Invalidate()
		}
	})
}

func (a *App) localPlaybackOptions(c *ui.Context, p *playerState) {
	ui.Div(c, layout.PadVH(4, 12), layout.Margin(geom.Insets{Top: 18})).Radius(12).Bg(opacity(white, 10)).Body(func() {
		ui.Row(c, func() {
			label(c, tr(c, "播完自动播放下一个"), 13, opacity(white, 217)).NoWrap()
			ui.Spacer(c)
			value := a.option("自动连播", "true") == "true"
			if a.toggleSwitch(c, "播完自动播放下一个", &value, opacity(white, 64)) {
				a.SetOption("自动连播", strconv.FormatBool(value))
			}
		}, layout.H(42), layout.Middle())
		if p.audioOnly() {
			return
		}
		row := ui.Div(c, layout.Dir(layout.Row), layout.H(42), layout.Middle())
		if buttonBox(row, tr(c, "添加外挂字幕")).Clicked {
			a.choose("subtitle")
		}
		row.Paint(playerOptionBorder).Body(func() {
			label(c, tr(c, "添加外挂字幕"), 13, opacity(white, 217)).NoWrap()
			ui.Spacer(c)
			label(c, tr(c, "选择文件 ›"), 11.5, opacity(white, 115)).NoWrap()
		})
	})
}

func playerOptionBorder(l *paint.List, r geom.Rect) {
	l.Fill(geom.R(r.X, r.Y, r.W, 1), geom.Radii{}, opacity(white, 13))
}

func (a *App) episodeList(c *ui.Context, p *playerState) {
	episodes := p.episodes()
	if len(episodes) == 0 {
		label(c, tr(c, "暂无可用选集"), 13, opacity(white, 140))
		return
	}
	if p.movie.Category == "直播" {
		for index, episode := range episodes {
			ui.Key(c, index, func() {
				row := ui.Div(c, layout.H(38), layout.Middle(), layout.PadVH(0, 10)).Radius(8)
				hit := buttonBox(row, episode.Name)
				if index == p.episode {
					row.Bg(opacity(a.p.accent, 44))
				} else if hit.Hovered {
					row.Bg(opacity(white, 20))
				}
				row.Body(func() { label(c, episode.Name, 13, white).Ellipsis() })
				if hit.Clicked {
					a.selectEpisode(index)
					c.Invalidate()
				}
			})
		}
		return
	}
	if p.movie.Category == "本地" {
		a.localEpisodes(c, p)
		a.localPlaybackOptions(c, p)
		return
	}
	if p.movie.Category == "电影" {
		a.episodeButton(c, p, 0, "正片 · "+p.movie.Notes, 0, 52, true, false)
		return
	}
	count := len(episodes)
	if a.Preview {
		_, total, _ := strings.Cut(p.movie.Notes, "/")
		total = strings.TrimSuffix(strings.TrimSpace(total), " 集")
		if value, err := strconv.Atoi(total); err == nil {
			count = max(count, value)
		}
	}
	const pageSize = 30
	p.episodeRange = min(p.episodeRange, (count-1)/pageSize)
	ui.Row(c, func() {
		for start := 0; start < count; start += pageSize {
			end := min(count, start+pageSize)
			page := start / pageSize
			caption := fmt.Sprintf("%d-%d", start+1, end)
			b := ui.Div(c, layout.H(26), layout.PadVH(0, 10), layout.Center()).Radius(7)
			col := opacity(white, 140)
			if page == p.episodeRange {
				b.Bg(opacity(white, 26))
				col = white
			}
			hit := buttonBox(b, caption)
			b.Body(func() { label(c, caption, 12, col).NoWrap() })
			if hit.Clicked {
				p.episodeRange = page
				c.Invalidate()
			}
		}
		ui.Spacer(c)
		sortButton := ui.Div(c, layout.Dir(layout.Row), layout.H(26), layout.Middle(), layout.Gap(6))
		hit := buttonBox(sortButton, tr(c, "排序"))
		sortButton.Body(func() {
			ui.Icon(c, iconSwap).Size(18).Color(opacity(white, 140))
			label(c, tr(c, "排序"), 12, opacity(white, 140)).NoWrap()
		})
		if hit.Clicked {
			p.descending = !p.descending
			c.Invalidate()
		}
	}, layout.H(26), layout.Middle(), layout.Gap(4), layout.Margin(geom.Insets{Bottom: 10}))
	start := p.episodeRange * pageSize
	end := min(count, start+pageSize)
	for row := start; row < end; row += 5 {
		if row > start {
			ui.Gap(c, 8)
		}
		ui.Row(c, func() {
			for column := range 5 {
				index := row + column
				if index >= end {
					ui.Spacer(c)
					continue
				}
				if p.descending {
					index = end - 1 - (index - start)
				}
				caption := strconv.Itoa(index + 1)
				if index < len(episodes) {
					caption = episodes[index].Name
				}
				a.episodeButton(c, p, index, caption, 55, 44, index < len(episodes), index >= len(episodes)-2 && count > len(episodes))
			}
		}, layout.Gap(8))
	}
	if a.Preview && count > len(episodes) {
		ui.Row(c, func() {
			ui.Icon(c, iconClock).Size(18).Color(opacity(white, 102))
			label(c, a.Format("第 %d 集预计今晚 20:00 更新", len(episodes)+1), 11.5, opacity(white, 102)).
				LineHeight(18.4).NoWrap()
		}, layout.Gap(6), layout.Middle(), layout.Margin(geom.Insets{Top: 12, Left: 2, Right: 2}))
	}
}

func (a *App) episodeButton(c *ui.Context, p *playerState, index int, caption string, width, height float32, available, fresh bool) {
	ui.Key(c, index, func() {
		b := ui.Div(c, layout.H(height), layout.Center(), layout.Grow(1)).Radius(9).Bg(opacity(white, 15))
		if width > 0 {
			b.Style(layout.W(width))
		}
		var hit ui.Interaction
		col := opacity(white, 217)
		switch {
		case !available:
			col = opacity(white, 56)
			b.Bg(opacity(white, 8))
			b.A11y(func(n *a11y.Node) { n.Role, n.Name = a11y.RoleButton, caption; n.States |= a11y.Disabled })
		case p.episode == index:
			col = a.p.accent
			b.Bg(opacity(a.p.accent, 46)).Border(1.5, a.p.accent)
			hit = buttonBox(b, caption)
		default:
			if index < p.episode {
				col = opacity(white, 102)
			}
			hit = buttonBox(b, caption)
			if hit.Hovered || hit.FocusVisible {
				col = white
				b.Bg(opacity(white, 31))
			}
		}
		if p.episode == index {
			b.Paint(func(l *paint.List, r geom.Rect) {
				for i, h := range []float32{3, 8, 5} {
					l.Fill(geom.R(r.X+6+float32(i)*3.5, r.Bottom()-6-h, 2, h), geom.Radii{}, a.p.accent)
				}
			})
		}
		b.Body(func() {
			label(c, caption, 14, col).Weight(text.Semibold).Ellipsis()
		})
		if fresh && available {
			b.PaintOver(func(l *paint.List, r geom.Rect) {
				badge := geom.R(r.Right()-17, r.Y, 17, 13)
				l.Fill(badge, geom.Radii{TR: 8, BL: 6}, hex(0xff4d4f))
				shaped := text.Shape("新", text.Style{Size: 9, LineHeight: 12}, text.Options{NoWrap: true})
				l.Glyphs(geom.Pt(badge.X+4, badge.Y), shaped.Glyphs, white)
			})
		}
		if hit.Clicked {
			a.selectEpisode(index)
			c.SetFocus(0)
			c.Invalidate()
		}
	})
}

func (a *App) localEpisodes(c *ui.Context, p *playerState) {
	ui.Row(c, func() {
		ui.Icon(c, iconFolder).Size(14).Color(opacity(white, 115))
		folder := a.LocalFolder
		if (!a.Preview || folder == "") && p.request().Address != "" {
			folder = filepath.Dir(p.request().Address)
		}
		label(c, folder, 11.5, opacity(white, 115)).FontFamily("Menlo, monospace").Ellipsis()
	}, layout.Gap(6), layout.Middle(), layout.Margin(geom.Insets{Bottom: 10}))
	for i, e := range p.episodes() {
		ui.Key(c, i, func() {
			row := ui.Div(c, layout.Dir(layout.Row), layout.Middle(), layout.Pad(8), layout.Gap(10), layout.Margin(geom.Insets{Bottom: 2})).Radius(10)
			hit := buttonBox(row, e.Name)
			if i == p.episode {
				row.Bg(opacity(a.p.accent, 36))
			} else if hit.Hovered {
				row.Bg(opacity(white, 20))
			}
			row.Body(func() {
				movie := p.movie
				if a.Preview && i < len(a.Local) {
					movie = a.Local[i]
				} else if len(p.localAudio) > 0 {
					movie = LocalMovie(e.Address, e.Name)
				}
				a.art(c, movie, true, false, layout.Size(100, 56.25))
				ui.Column(c, func() {
					color := white
					if i == p.episode {
						color = a.p.accent
					}
					label(c, e.Name, 12.5, color).Weight(text.Semibold).Ellipsis()
					if a.Preview {
						details := movie.Notes + " · 4K"
						if i < 4 {
							details += " HDR"
						}
						if movie.Progress == 1 {
							details += " · 已看完"
						} else if movie.Progress > 0 {
							details += a.Format(" · 看到 %.0f%%", movie.Progress*100)
						}
						label(c, details, 11, opacity(white, 115)).LineHeight(15).Ellipsis()
					}
				}, layout.Fill(), layout.Gap(4))
			})
			if hit.Clicked {
				a.selectEpisode(i)
				c.SetFocus(0)
				c.Invalidate()
			}
		})
	}
}

type sourceGroup struct {
	name, quality string
	color         theme.Color
	latency       int
	routes        []int
}

func (a *App) playerSources(p *playerState) []sourceGroup {
	var result []sourceGroup
	index := make(map[string]int)
	for i, route := range p.movie.Routes {
		name := route.Site
		if name == "" {
			name = route.Name
		}
		group, ok := index[name]
		if !ok {
			group = len(result)
			index[name] = group
			colors := []theme.Color{hex(0x3b82f6), hex(0x10b981), hex(0xf59e0b), hex(0x8b5cf6)}
			source := sourceGroup{name: name, color: colors[group%len(colors)]}
			if a.Preview {
				source.latency = []int{86, 142, 310, 860}[group%4]
				source.quality = []string{"4K", "1080P", "1080P", "720P"}[group%4]
			}
			result = append(result, source)
		}
		result[group].routes = append(result[group].routes, i)
	}
	return result
}

func (a *App) routeList(c *ui.Context, p *playerState) {
	groups := a.playerSources(p)
	if len(groups) == 0 {
		label(c, tr(c, "暂无可用线路"), 13, opacity(white, 140))
		return
	}
	ending := " 接着播。"
	if a.Preview {
		ending = " 接着\n播。"
	}
	ui.Row(c, func() {
		ui.Icon(c, iconInfo).Size(18).Color(opacity(white, 102))
		ui.RichText(c,
			ui.Span{Text: a.Format("同名影片已从 %d 个来源合并。切换后从 ", len(groups)), Color: opacity(white, 102)},
			ui.Span{Text: playbackTime(p.sourceTipPosition), Color: white, Bold: true},
			ui.Span{Text: ending, Color: opacity(white, 102)}).
			Size(11.5).Layout(layout.Fill(), layout.H(36.8))
	}, layout.Gap(6), layout.Padding(geom.Insets{Top: 4, Left: 2, Right: 2, Bottom: 12}))
	for sourceIndex, source := range groups {
		ui.Key(c, source.name, func() {
			active := slices.Contains(source.routes, p.route)
			box := ui.Div(c, layout.Margin(geom.Insets{Bottom: 10}), layout.Pad(1)).Radius(12).Bg(opacity(white, 10))
			if active {
				box.Bg(opacity(a.p.accent, 18)).Border(1, opacity(a.p.accent, 153))
			}
			selectRoute := func(index int) {
				a.selectRoute(index)
				p.sourceTipPosition = p.position
				c.SetFocus(0)
				c.Invalidate()
			}
			box.Body(func() {
				head := ui.Div(c, layout.Dir(layout.Row), layout.Middle(), layout.Gap(10), layout.Pad(12))
				hit := buttonBox(head, source.name)
				head.Body(func() {
					ui.Div(c, layout.Size(30, 30), layout.Center()).Radius(8).Bg(source.color).Body(func() {
						if chars := []rune(source.name); len(chars) > 0 {
							label(c, string(chars[0]), 13, white).Weight(text.Weight(800))
						}
					})
					ui.Column(c, func() {
						heading(c, source.name, 13.5, white).LineHeight(19).Ellipsis()
						details := a.Format("%d 条线路", len(source.routes))
						if source.quality != "" {
							details = source.quality + " · " + details
						}
						if a.Preview && sourceIndex == 0 {
							details += " · 上次播放成功"
						}
						label(c, details, 11, opacity(white, 115)).LineHeight(15).Ellipsis()
					}, layout.Fill(), layout.Gap(2))
					if source.latency > 0 {
						color := hex(0x3fd69b)
						if source.latency >= 500 {
							color = hex(0xff6b6b)
						} else if source.latency >= 200 {
							color = hex(0xffc14d)
						}
						ui.Row(c, func() {
							dot := ui.Div(c, layout.Size(7, 7)).Radius(3.5).Bg(color)
							if source.latency < 200 {
								dot.Shadow([]paint.Shadow{{Blur: 6, Color: color}})
							}
							label(c, fmt.Sprintf("%d ms", source.latency), 11, color).Weight(text.Semibold).NoWrap()
						}, layout.Gap(5), layout.Middle())
					}
				})
				if hit.Clicked {
					selectRoute(source.routes[0])
				}
				if active {
					ui.Row(c, func() {
						for _, i := range source.routes {
							caption := p.movie.Routes[i].Name
							b := ui.Div(c, layout.H(26), layout.PadVH(0, 10), layout.Center()).Radius(7).Bg(opacity(white, 18))
							hit := buttonBox(b, caption)
							color := opacity(white, 191)
							if i == p.route {
								color = a.p.ink
								b.Bg(a.p.accent)
							} else if hit.Hovered {
								b.Bg(opacity(white, 36))
							}
							b.Body(func() { label(c, caption, 12, color).NoWrap() })
							if hit.Clicked {
								selectRoute(i)
							}
						}
					}, layout.Gap(6), layout.WrapItems(), layout.Padding(geom.Insets{Left: 12, Right: 12, Bottom: 12}))
				}
			})
		})
	}
	ui.Gap(c, 4)
	retest := ui.Div(c, layout.Dir(layout.Row), layout.H(32), layout.Center(), layout.Gap(6)).
		Radius(16).Bg(opacity(white, 18))
	hit := buttonBox(retest, tr(c, "重新测速"))
	if hit.Hovered || hit.FocusVisible {
		retest.Bg(opacity(white, 31))
	}
	retest.Body(func() {
		ui.Icon(c, iconRefresh).Size(18).Color(white)
		label(c, tr(c, "重新测速"), 12.5, white).Weight(text.Semibold).NoWrap()
	})
	if hit.Clicked {
		if a.Actions.Reload != nil {
			a.Actions.Reload()
		}
		a.Message("正在重新测速…")
		c.Invalidate()
	}
}

func (a *App) movieInfo(c *ui.Context, p *playerState) {
	if p.movie.Category == "本地" {
		a.localFileInfo(c, p)
		return
	}
	ui.Row(c, func() {
		for _, value := range append(strings.Split(p.movie.Tags, " · "), p.movie.Area, p.movie.Year) {
			if value == "" {
				continue
			}
			ui.Div(c, layout.H(24), layout.PadVH(0, 9), layout.Center()).Radius(6).Bg(opacity(white, 18)).
				Body(func() { label(c, value, 11.5, opacity(white, 179)).NoWrap() })
		}
	}, layout.WrapItems(), layout.Gap(6), layout.Margin(geom.Insets{Bottom: 20}))
	if p.movie.Description != "" {
		description := p.movie.Description
		if a.Preview {
			description += description
		}
		label(c, description, 13, opacity(white, 184)).LineHeight(24.05)
	}
	fields := [][2]string{{"主演", p.movie.Cast}, {"来源", p.movie.Site}}
	if a.Preview {
		fields = [][2]string{{"主演", p.movie.Cast}, {"导演", "林望舒"}, {"来源", "豆瓣 · 片库合并"}}
	}
	a.playerDetails(c, 48, fields, false)
	if p.tab == "info" {
		movies := slices.DeleteFunc(a.inCategory(p.movie.Category), func(m Movie) bool { return m.Key == p.movie.Key })
		a.relatedMovies(c, movies[:min(6, len(movies))])
	}
	skip := a.State.Skip[p.movie.Key]
	a.row(c, "片头 / 片尾", a.Format("%d 秒 / %d 秒", skip.Intro, skip.Outro), func() {
		if a.action(c, "设置", iconSettings, false) {
			p.tab = "skip"
			c.Invalidate()
		}
	})
	if p.tab == "skip" {
		for i, part := range []string{"片头", "片尾"} {
			v := float64(skip.Intro)
			if i == 1 {
				v = float64(skip.Outro)
			}
			a.row(c, part, "", func() {
				if ui.Slider(c, &v, 0, 180).Layout(layout.W(150)).Changed() {
					if i == 0 {
						skip.Intro = int(v)
					} else {
						skip.Outro = int(v)
					}
					a.Update(func(s *store.State) { s.Skip[p.movie.Key] = skip })
				}
			})
		}
	}
}

func (a *App) relatedMovies(c *ui.Context, movies []Movie) {
	if len(movies) == 0 {
		return
	}
	h := heading(c, tr(c, "相关推荐"), 15, white).LineHeight(21).
		Layout(layout.Margin(geom.Insets{Top: 0, Bottom: 9}))
	a.observeID(".sech", h.ID())
	const columns = 3
	widths := [columns]float32{95.5, 95.5, 95.5}
	style := c.TextStyle(11.75, text.Regular)
	for index, movie := range movies {
		widths[index%columns] = max(widths[index%columns], text.Width(movie.Description, style))
	}
	for row := 0; row < len(movies); row += columns {
		ui.Row(c, func() {
			for column, related := range movies[row:min(row+columns, len(movies))] {
				a.card(c, related, false, widths[column])
			}
		}, layout.Gap(10), layout.Margin(geom.Insets{Bottom: 10}))
	}
}

func (a *App) playerDetails(c *ui.Context, firstWidth float32, fields [][2]string, local bool) {
	ui.Column(c, func() {
		for _, field := range fields {
			if field[1] == "" {
				continue
			}
			ui.Row(c, func() {
				title := label(c, field[0], 12.5, opacity(white, 102)).NoWrap().Layout(layout.W(firstWidth))
				value := label(c, field[1], 12.5, opacity(white, 217)).Layout(layout.Fill())
				if local {
					title.LineHeight(20)
					value.LineHeight(20)
					switch field[0] {
					case "文件名":
						value.FontFamily("Menlo, monospace").Color(white)
					case "位置":
						value.FontFamily("Menlo, monospace").Color(opacity(white, 179))
					case "解码":
						value.Color(hex(0x3fd69b))
					}
				}
			}, layout.Gap(10))
		}
	}, layout.Gap(8), layout.Margin(geom.Insets{Top: 14, Bottom: 18}))
}

func (a *App) localFileInfo(c *ui.Context, p *playerState) {
	media := p.request().Address
	fields := [][2]string{{"文件名", p.episodeName()}, {"位置", filepath.Dir(media)}}
	if a.Preview {
		fields = [][2]string{
			{"文件名", "深海之下.S01E02.2160p.HDR.mkv"}, {"位置", a.LocalFolder}, {"大小", "7.9 GB"}, {"时长", "49:32"},
			{"视频", "HEVC Main 10 · 3840×2160 · HDR10 · 23.976 fps"}, {"解码", "硬件解码 · VideoToolbox"},
			{"音频", "E-AC3 5.1 · 国语\nAAC 2.0 · 英语"}, {"字幕", "内嵌：简体中文、英文\n外挂：同名 .ass（已自动加载）"},
		}
	}
	a.playerDetails(c, 56, fields, true)
	if a.Preview {
		ui.Row(c, func() {
			if a.styledAction(c, "在访达中显示", iconFolder, glassButton, false, false) {
				a.Message("已在访达中显示")
			}
			if a.styledAction(c, "在线匹配字幕", iconSubtitles, glassButton, false, false) {
				a.Message("正在在线匹配字幕…")
			}
		}, layout.Gap(8))
	}
}

func miniRect(size geom.Size) geom.Rect {
	return geom.R(size.W-442, size.H-258, 420, 236)
}

func (a *App) mini(c *ui.Context, p *playerState) {
	box := a.observeBounds(".vid", a.measuredBox(c, ".player.mini", layout.Abs(layout.Unset, layout.Unset, 22, 22), layout.Size(420, 236), layout.Dir(layout.Stack))).
		Bg(stage).Radius(14).Clip().Shadow([]paint.Shadow{{Y: 24, Blur: 60, Color: opacity(black, 153)}, {Spread: 1, Color: opacity(white, 31)}})
	point, inside := c.Pointer()
	hover := inside && box.Rect().Contains(point)
	hit := box.Interact(input.CursorDefault)
	if hit.Clicked && hit.Clicks >= 2 {
		a.toggleMini()
		c.Invalidate()
	}
	box.Body(func() {
		a.drawPlayback(c, p, 14, func() {
			if a.Preview {
				a.previewScene(c, p.movie.Hue+p.episode*13, p.movie.Art == "moon")
				a.previewSubtitle(c, p, 0, true)
			} else {
				ui.Div(c, fillBounds(), layout.Center()).Body(func() { heading(c, p.movie.Title, 18, opacity(white, 160)) })
			}
		}, func() {
			if p.audioOnly() && p.playbackState.Phase != video.Loading {
				a.audioStage(c, p, true)
			}
			if a.engine() != nil {
				a.playbackOverlay(c, p, 0, true)
				if p.failed || p.playbackState.StartupNotice != 0 {
					a.failure(c, p)
				}
			}
			a.measuredBox(c, ".pbot", layout.Abs(0, layout.Unset, 0, 0), layout.H(6), layout.Dir(layout.Stack)).
				Body(func() { a.controls(c, p, true) })
			if !hover {
				return
			}
			ui.Div(c, fillBounds(), layout.Center()).Bg(opacity(black, 102)).Body(func() {
				ic := iconPlay
				if p.playing {
					ic = iconPause
				}
				if miniButton(c, ic, "播放 / 暂停", 44) {
					a.Shortcut("toggle")
					c.Invalidate()
				}
			})
			if !p.audioOnly() {
				label(c, p.movie.Title+" · "+p.episodeName(), 12, white).Align(ui.AlignCenter).Weight(text.Semibold).Ellipsis().
					Layout(layout.Abs(48, 14, 48, layout.Unset))
			}
			ui.Row(c, func() {
				if miniButton(c, iconFullScreen, "恢复播放页", 30) {
					a.toggleMini()
					c.Invalidate()
				}
				ui.Spacer(c)
				if miniButton(c, iconClose, "关闭小窗", 30) {
					a.ClosePlayer()
					c.Invalidate()
				}
			}, layout.Abs(8, 8, 8, layout.Unset))
		})
	})
}

func miniButton(c *ui.Context, ic *icon.Icon, name string, size float32) bool {
	b := ui.Div(c, layout.Size(size, size), layout.Center()).Radius(size / 2)
	hit := buttonBox(b, name)
	alpha := uint8(41)
	if hit.Hovered {
		alpha = 71
	}
	b.Paint(func(l *paint.List, r geom.Rect) {
		l.BackdropBlur(r, geom.Rad(size/2), 8)
		l.Fill(r, geom.Rad(size/2), opacity(white, alpha))
	}).Body(func() { ui.Icon(c, ic).Size(15).Color(white) })
	return hit.Clicked
}

func (a *App) failure(c *ui.Context, p *playerState) {
	veil := a.measuredBox(c, ".pfail", fillBounds(), layout.Center(), layout.Gap(8)).Paint(func(l *paint.List, r geom.Rect) {
		l.BackdropBlur(r, geom.Radii{}, 12)
		l.Fill(r, geom.Radii{}, opacity(stage, 199))
	})
	veil.Interact(input.CursorDefault)
	veil.Body(func() {
		ui.Div(c, layout.Size(56, 56), layout.Center(), layout.Margin(geom.Insets{Bottom: 8})).
			Radius(28).Bg(opacity(hex(0xff6b6b), 38)).Body(func() { ui.Icon(c, iconAlert).Size(28).Color(hex(0xff6b6b)) })
		title := "片源响应超时"
		if p.route < len(p.movie.Routes) && p.movie.Routes[p.route].Site != "" {
			title = a.Format("%s 响应超时", p.movie.Routes[p.route].Site)
		}
		message := "已等待 30 秒仍没有画面，可能是线路失效或网络较慢"
		if timeout := p.playbackState.StartupNotice; timeout != 0 {
			message = a.Format("已等待 %d 秒，仍未开始播放。可以重试或切换线路。", int(timeout.Seconds()))
		}
		if p.playbackState.Err != nil {
			title, message = "播放失败", p.playbackState.Err.Error()
			if a.DetailStatus != "" && p.request().Address == "" {
				message = a.DetailStatus
			}
		}
		heading(c, tr(c, title), 17, white)
		label(c, tr(c, message), 13, opacity(white, 153)).Layout(layout.MaxW(540))
		ui.Row(c, func() {
			if a.styledAction(c, "重试", iconRefresh, glassButton, false, false) {
				if a.engine() != nil {
					a.reloadPlayback(p)
					if p.request().Address == "" && a.Actions.Detail != nil && p.movie.ID != "" {
						a.Actions.Detail(p.movie)
					}
				}
				p.failed, p.playing = false, true
				c.Invalidate()
			}
			next := (p.route + 1) % max(1, len(p.movie.Routes))
			caption := "切换线路"
			if a.Preview && len(p.movie.Routes) > 1 {
				next, caption = 0, "换到 "+p.movie.Routes[0].Site+"（86 ms）"
			}
			if len(p.movie.Routes) > 1 && a.action(c, caption, iconSwap, true) {
				a.selectRoute(next)
				p.playing = true
				c.Invalidate()
			}
		}, layout.Gap(10), layout.Padding(geom.Insets{Top: 14}))
	})
}

func LocalMovie(path, name string) Movie {
	return Movie{Key: "file:" + path, Title: name, Category: "本地", Routes: []Route{{Name: "本地文件", Episodes: []Episode{{Name: name, Address: path}}}}}
}
