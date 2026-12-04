package appui

import (
	"fmt"
	"maps"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"yingxia/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/icon"
	"github.com/tangoui/tango/ui/icon/lucide"
	"github.com/tangoui/tango/ui/input"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/paint"
	"github.com/tangoui/tango/ui/theme"
)

type playerState struct {
	movie                                       Movie
	episode, route                              int
	position, volume                            float64
	playing, muted, danmaku, mini, wide, failed bool
	tab, menu, message, comment                 string
	headers                                     map[string]string
	lastMotion, clickAt                         time.Time
	lastPointer                                 geom.Point
}

func (a *App) OpenMovie(m Movie) {
	a.playbackGeneration++
	vol, _ := strconv.ParseFloat(a.option("默认音量", "80"), 64)
	a.Player = &playerState{movie: m, tab: "episodes", playing: true, volume: vol / 100,
		danmaku: a.option("进入播放时显示弹幕", "false") == "true"}
	a.DetailStatus = ""
	if a.Actions.Detail != nil && m.ID != "" {
		a.Actions.Detail(m)
	}
}

func (a *App) PlaybackGeneration() uint64 { return a.playbackGeneration }

func (a *App) ApplyDetail(generation uint64, m Movie, message string) {
	if a.Player != nil && generation == a.playbackGeneration {
		a.Player.movie = m
		a.Player.clamp()
		a.DetailBusy = false
		a.DetailStatus = message
	}
}

func (a *App) ClosePlayer() {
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
	if len(p.movie.Routes) == 0 {
		return nil
	}
	return p.movie.Routes[p.route].Episodes
}

func (p *playerState) request() PlaybackRequest {
	req := PlaybackRequest{Position: p.position}
	if es := p.episodes(); p.episode < len(es) {
		req.Address = es[p.episode].Address
		req.Headers = maps.Clone(es[p.episode].Headers)
	}
	if len(p.headers) > 0 {
		if req.Headers == nil {
			req.Headers = make(map[string]string)
		}
		maps.Copy(req.Headers, p.headers)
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
		p.playing = !p.playing
	case "back":
		p.position = max(0, p.position-10)
	case "seek":
		p.position = min(2700, p.position+10)
	case "up":
		p.volume = min(1, p.volume+.1)
		p.muted = false
	case "down":
		p.volume = max(0, p.volume-.1)
		p.muted = false
	case "fullscreen":
		a.toggleWide()
	case "danmaku":
		p.danmaku = !p.danmaku
	case "mini":
		a.toggleMini()
	case "top":
		if a.Actions.Pin != nil {
			a.Actions.Pin()
		}
	case "next":
		if p.episode+1 < len(p.episodes()) {
			a.selectEpisode(p.episode + 1)
		}
	case "shot":
		a.Message("视频帧截图将在播放功能中提供")
	case "mute":
		p.muted = !p.muted
	}
}

func (a *App) selectEpisode(index int) {
	p := a.Player
	p.episode, p.position, p.failed = index, 0, false
}

func (a *App) selectRoute(index int) {
	p := a.Player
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
	if p.mini {
		a.mini(c, p)
		return
	}
	frame := ui.Div(c, fillBounds(), layout.Dir(layout.Row)).Bg(stage)
	frame.Opacity(c.AnimFrom(frame.ID(), "open", 0, 1, playerTransition)).Body(func() {
		ui.Column(c, func() {
			a.stage(c, p)
			a.danmakuBar(c, p)
		}, layout.Fill())
		if !p.wide && c.Size().W >= 750 {
			a.playerSidebar(c, p)
		}
	})
}

func (a *App) stage(c *ui.Context, p *playerState) {
	scene := ui.Div(c, layout.Fill(), layout.Dir(layout.Stack)).Bg(stage).Clip()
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
			p.playing = !p.playing
			p.clickAt = time.Time{}
		} else {
			c.WakeAt(p.clickAt)
		}
	}
	showControls := p.failed || !p.playing || p.menu != "" || c.Now().Before(p.lastMotion.Add(controlsIdle))
	if deadline := p.lastMotion.Add(controlsIdle); c.Now().Before(deadline) {
		c.WakeAt(deadline)
	}
	scene.Body(func() {
		if a.Video != nil && p.request().Address != "" {
			a.Video.Draw(c, p.request(), fillBounds())
		} else {
			ui.Div(c, fillBounds(), layout.Center()).Body(func() {
				heading(c, p.movie.Title, 24, opacity(white, 116)).Ellipsis()
			})
		}
		if p.danmaku && (a.Preview || p.comment != "") {
			for i, t := range []string{p.comment, "前方高能！！", "这一帧可以当壁纸"} {
				if t == "" || i > 0 && !a.Preview {
					continue
				}
				label(c, t, 19, []theme.Color{white, hex(0xffd166), hex(0x7bdff2)}[i]).
					Layout(layout.Abs(20+float32(i)*115, 72+float32(i)*37, layout.Unset, layout.Unset))
			}
		}
		if p.failed {
			a.failure(c, p)
		}
		if showControls {
			ui.Div(c, layout.Abs(0, 0, 0, layout.Unset), layout.H(86)).Paint(func(l *paint.List, r geom.Rect) {
				l.LinearStops(r, geom.Radii{}, geom.Pt(r.X, r.Y), geom.Pt(r.X, r.Bottom()),
					paint.Stop{Offset: 0, Color: opacity(black, 166)}, paint.Stop{Offset: 1, Color: opacity(black, 0)})
			})
			ui.Row(c, func() {
				if a.iconButton(c, lucide.ArrowLeft, "返回", 32, white) {
					c.SetFocus(0)
					a.ClosePlayer()
					c.Invalidate()
				}
				heading(c, p.movie.Title, 16, white).Ellipsis()
				if es := p.episodes(); p.episode < len(es) {
					label(c, es[p.episode].Name, 13, opacity(white, 150))
				}
				ui.Spacer(c)
				if a.iconButton(c, lucide.PictureInPicture2, "迷你小窗", 34, white) {
					a.toggleMini()
					c.Invalidate()
				}
			}, layout.Abs(84, 14, 18, layout.Unset), layout.Middle(), layout.Gap(12))
			a.controls(c, p, false)
		}
		if !p.playing && !p.failed {
			ui.Div(c, fillBounds(), layout.Center()).Body(func() {
				ui.Div(c, layout.Size(76, 76), layout.Center()).Radius(38).Bg(opacity(black, 120)).Border(1, opacity(white, 38)).
					Body(func() { ui.Icon(c, lucide.Play).Size(30).Color(white) })
			})
		}
	})
}

func (a *App) controls(c *ui.Context, p *playerState, mini bool) {
	bottom := ui.Div(c, layout.Abs(0, layout.Unset, 0, 0), layout.PadVH(12, 18), layout.Gap(4))
	if mini {
		bottom.Style(layout.Pad(0))
	} else {
		bottom.Paint(func(l *paint.List, r geom.Rect) {
			gradient(l, r, 0, opacity(black, 0), opacity(black, 199))
		})
	}
	bottom.Body(func() {
		height := float32(18)
		if mini {
			height = 6
		}
		b := ui.Div(c, layout.H(height), layout.Dir(layout.Stack))
		if b.Clicked() {
			x, _ := c.Pointer()
			rect := b.Rect()
			if rect.W > 0 {
				p.position = float64(min(1, max(0, (x.X-rect.X)/rect.W))) * 2700
			}
			c.Invalidate()
		}
		b.Body(func() {
			ui.Div(c, layout.Abs(0, map[bool]float32{true: 3, false: 7}[mini], 0, layout.Unset), layout.H(4), layout.Dir(layout.Stack)).Radius(2).Bg(opacity(white, 51)).Body(func() {
				ui.Div(c, layout.Abs(0, 0, layout.Unset, 0), layout.W(float32(p.position/2700)*b.Rect().W)).Radius(2).Bg(a.p.accent)
			})
		})
		if mini {
			return
		}
		ui.Row(c, func() {
			ic, name := lucide.Play, "播放"
			if p.playing {
				ic, name = lucide.Pause, "暂停"
			}
			a.playButton(c, ic, name, "toggle")
			a.playButton(c, lucide.SkipForward, "下一集", "next")
			label(c, fmt.Sprintf("%02d:%02d  /  45:00", int(p.position)/60, int(p.position)%60), 12, opacity(white, 170))
			ui.Spacer(c)
			if a.action(c, "倍速", nil, false) {
				if p.menu == "volume" {
					ui.Row(c, func() {
						ui.Spacer(c)
						a.playButton(c, lucide.VolumeX, "静音", "mute")
						ui.Slider(c, &p.volume, 0, 1).Layout(layout.W(104)).Changed()
						label(c, fmt.Sprintf("%d%%", int(p.volume*100)), 12, white)
					}, layout.Gap(8), layout.Middle())
				}
				if p.menu == "speed" {
					p.menu = ""
				} else {
					p.menu = "speed"
				}
				c.Invalidate()
			}
			if a.iconButton(c, lucide.Volume2, "音量", 34, white) {
				if p.menu == "volume" {
					p.menu = ""
				} else {
					p.menu = "volume"
				}
				c.SetFocus(0)
				c.Invalidate()
			}
			a.playButton(c, lucide.PictureInPicture2, "迷你小窗", "mini")
			a.playButton(c, lucide.Maximize, "全屏", "fullscreen")
		}, layout.Middle(), layout.Gap(8))
		if p.menu == "speed" {
			ui.Row(c, func() {
				ui.Spacer(c)
				for _, speed := range []string{"1.0x", "1.25x", "1.5x", "2.0x"} {
					if a.action(c, speed, nil, a.option("默认倍速", "1.0x") == speed) {
						a.SetOption("默认倍速", speed)
						p.menu = ""
						c.Invalidate()
					}
				}
			}, layout.Gap(8))
		}
	})
}

func (a *App) playButton(c *ui.Context, ic *icon.Icon, label, action string) {
	if a.iconButton(c, ic, label, 34, white) {
		a.Shortcut(action)
		c.SetFocus(0)
		c.Invalidate()
	}
}

func (a *App) danmakuBar(c *ui.Context, p *playerState) {
	ui.Div(c, layout.Dir(layout.Row), layout.H(56), layout.Shrink(0), layout.Middle(), layout.PadVH(0, 18), layout.Gap(12)).Bg(hex(0x0d0e12)).Body(func() {
		ui.Icon(c, lucide.MessageSquare).Size(16).Color(opacity(white, 150))
		label(c, "弹幕", 12, opacity(white, 150))
		if ui.Switch(c, &p.danmaku).Width(30).Changed() {
			c.Invalidate()
		}
		ui.Spacer(c)
		in := ui.Input(c, &p.message).Placeholder("发条弹幕…").A11yLabel("弹幕文字").Layout(layout.Grow(1), layout.MaxW(520))
		submitted := in.Submitted()
		if a.action(c, "发送", nil, true) || submitted {
			if strings.TrimSpace(p.message) != "" {
				p.comment, p.message, p.danmaku = strings.TrimSpace(p.message), "", true
			}
			c.SetFocus(0)
			c.Invalidate()
		}
	})
}

func (a *App) playerSidebar(c *ui.Context, p *playerState) {
	ui.Div(c, layout.W(340), layout.Shrink(0)).Bg(hex(0x121318)).Body(func() {
		ui.Row(c, func() {
			for _, tab := range []struct{ id, label string }{{"episodes", "选集"}, {"sources", "换源"}, {"info", "简介"}} {
				title := tab.label
				if tab.id == "episodes" && p.movie.Category == "本地" {
					title = "文件列表"
				}
				b := ui.Div(c, layout.H(38), layout.Center(), layout.PadVH(0, 12))
				col := opacity(white, 140)
				if p.tab == tab.id {
					col = white
				}
				b.Body(func() { label(c, title, 14, col) })
				if b.Clicked() {
					p.tab = tab.id
					c.SetFocus(0)
					c.Invalidate()
				}
			}
		}, layout.Gap(2), layout.Padding(geom.Insets{Top: 14, Left: 16, Right: 16}))
		ui.Div(c, layout.H(1)).Bg(opacity(white, 15))
		ui.Key(c, p.tab, func() {
			ui.Scroll(c, func() {
				ui.Column(c, func() {
					ui.Row(c, func() {
						a.art(c, p.movie, false, true, layout.Size(62, 84))
						ui.Column(c, func() {
							heading(c, p.movie.Title, 16, white).Ellipsis()
							label(c, movieMeta(p.movie), 12, opacity(white, 150)).Lines(2)
							if a.action(c, "追剧", lucide.Bookmark, false) {
								a.toggleFollow(p.movie)
								c.Invalidate()
							}
						}, layout.Fill(), layout.Gap(5))
					}, layout.Gap(12), layout.Padding(geom.Insets{Bottom: 16}))
					if a.DetailBusy {
						label(c, "正在读取详情…", 13, opacity(white, 160))
					}
					if a.DetailStatus != "" {
						label(c, a.DetailStatus, 13, opacity(white, 160)).Lines(3)
					}
					switch p.tab {
					case "episodes":
						a.episodeList(c, p)
						a.episodeOptions(c, p)
					case "sources":
						a.routeList(c, p)
					case "info", "skip":
						a.movieInfo(c, p)
					}
				}, layout.Pad(16), layout.Gap(5))
			}, layout.Fill())
		})
	})
}

func (a *App) episodeOptions(c *ui.Context, p *playerState) {
	ui.Div(c, layout.PadVH(4, 12), layout.Margin(geom.Insets{Top: 18})).Radius(12).Bg(opacity(white, 10)).Body(func() {
		a.row(c, "自动下一集", "", func() {
			value := a.option("自动连播", "true") == "true"
			if ui.Switch(c, &value).Width(30).Changed() {
				a.SetOption("自动连播", strconv.FormatBool(value))
			}
		})
		skip := a.State.Skip[p.movie.Key]
		a.row(c, "跳过片头片尾", fmt.Sprintf("%d 秒 / %d 秒", skip.Intro, skip.Outro), func() {
			if a.action(c, "设置", nil, false) {
				p.tab = "skip"
				c.Invalidate()
			}
		})
	})
}

func (a *App) episodeList(c *ui.Context, p *playerState) {
	episodes := p.episodes()
	if len(episodes) == 0 {
		label(c, "暂无可用选集", 13, opacity(white, 140))
		return
	}
	if p.movie.Category == "本地" {
		for i, e := range episodes {
			row := ui.Div(c, layout.Dir(layout.Row), layout.Middle(), layout.Pad(8), layout.Gap(10)).Radius(10)
			selected := i == p.episode
			if selected {
				row.Bg(opacity(a.p.accent, 36))
			}
			action := buttonBox(row, e.Name)
			row.Body(func() {
				a.art(c, p.movie, true, false, layout.Size(100, 56))
				label(c, e.Name, 12.5, white).Ellipsis()
			})
			if action.Clicked {
				a.selectEpisode(i)
				c.SetFocus(0)
				c.Invalidate()
			}
		}
		return
	}
	ui.Row(c, func() {
		heading(c, "选集", 14, white)
		ui.Spacer(c)
		label(c, fmt.Sprintf("共 %d 项", len(episodes)), 12, opacity(white, 150))
	}, layout.Middle(), layout.Padding(geom.Insets{Bottom: 8}))
	ui.Row(c, func() {
		for i, episode := range episodes {
			width := float32(44)
			if len([]rune(episode.Name)) > 3 {
				width = 94
			}
			b := ui.Div(c, layout.Size(width, 36), layout.Center()).Radius(8).Bg(opacity(white, 18))
			col := opacity(white, 185)
			if i == p.episode {
				col = a.p.accent
				b.Bg(opacity(a.p.accent, 38))
			}
			b.Body(func() { label(c, episode.Name, 12, col).Ellipsis() })
			if b.Clicked() {
				a.selectEpisode(i)
				c.SetFocus(0)
				c.Invalidate()
			}
		}
	}, layout.Gap(8), layout.WrapItems())
}

func (a *App) routeList(c *ui.Context, p *playerState) {
	if len(p.movie.Routes) > 1 {
		label(c, "切换线路后保留当前集数和进度。", 11.5, opacity(white, 125)).Layout(layout.Margin(geom.Insets{Top: 4, Bottom: 8}))
	}
	for i, route := range p.movie.Routes {
		b := ui.Div(c, layout.Dir(layout.Row), layout.MinH(55), layout.Middle(), layout.Pad(8), layout.Gap(8)).
			Bg(opacity(white, 14)).Radius(10)
		if i == p.route {
			b.Bg(opacity(a.p.accent, 18)).Border(1, opacity(a.p.accent, 153))
		}
		b.Body(func() {
			ui.Div(c, layout.Size(30, 30), layout.Center()).Radius(8).Bg(opacity(a.p.accent, 52)).Body(func() {
				text := route.Site
				if text == "" {
					text = route.Name
				}
				chars := []rune(text)
				if len(chars) > 0 {
					heading(c, string(chars[0]), 13, white)
				}
			})
			ui.Column(c, func() {
				heading(c, route.Name, 13, white).Ellipsis()
				label(c, fmt.Sprintf("%s · %d 集", route.Site, len(route.Episodes)), 11, opacity(white, 140)).Ellipsis()
			}, layout.Fill())
		})
		if b.Clicked() {
			a.selectRoute(i)
			c.SetFocus(0)
			c.Invalidate()
		}
	}
	if len(p.movie.Routes) == 0 {
		label(c, "暂无可用线路", 13, opacity(white, 140))
	}
}

func (a *App) movieInfo(c *ui.Context, p *playerState) {
	for _, field := range []struct{ name, value string }{
		{"类别", p.movie.Category}, {"年份", p.movie.Year}, {"地区", p.movie.Area}, {"演员", p.movie.Cast}, {"简介", p.movie.Description},
	} {
		if field.value != "" {
			label(c, field.name, 12, opacity(white, 140))
			label(c, field.value, 13, opacity(white, 210)).LineHeight(22).Layout(layout.Margin(geom.Insets{Bottom: 7}))
		}
	}
	skip := a.State.Skip[p.movie.Key]
	a.row(c, "片头 / 片尾", fmt.Sprintf("%d 秒 / %d 秒", skip.Intro, skip.Outro), func() {
		if a.action(c, "设置", lucide.Settings, false) {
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

func (a *App) mini(c *ui.Context, p *playerState) {
	box := ui.Div(c, layout.Abs(layout.Unset, layout.Unset, 22, 22), layout.Size(420, 236), layout.Dir(layout.Stack)).Bg(stage).Radius(14).Clip().Border(1, opacity(white, 31))
	hover := box.Hovered()
	box.Body(func() {
		if a.Video != nil && p.request().Address != "" {
			a.Video.Draw(c, p.request(), fillBounds())
		} else {
			ui.Div(c, fillBounds(), layout.Center()).Body(func() { heading(c, p.movie.Title, 18, opacity(white, 160)) })
		}
		a.controls(c, p, true)
		if !hover {
			return
		}
		ui.Div(c, fillBounds(), layout.Center()).Bg(opacity(black, 102)).Body(func() {
			ui.Row(c, func() {
				a.playButton(c, lucide.Pause, "播放 / 暂停", "toggle")
				a.playButton(c, lucide.SkipForward, "下一集", "next")
			}, layout.Gap(16))
		})
		ui.Row(c, func() {
			a.playButton(c, lucide.Maximize2, "恢复播放页", "mini")
			ui.Spacer(c)
			if a.iconButton(c, lucide.X, "关闭小窗", 30, white) {
				a.ClosePlayer()
				c.Invalidate()
			}
		}, layout.Abs(8, 8, 8, layout.Unset))
	})
}

func (a *App) failure(c *ui.Context, p *playerState) {
	ui.Div(c, fillBounds(), layout.Center(), layout.Gap(8)).Bg(opacity(stage, 199)).Body(func() {
		ui.Div(c, layout.Size(56, 56), layout.Center()).Radius(28).Bg(opacity(hex(0xff6b6b), 38)).Body(func() {
			ui.Icon(c, lucide.TriangleAlert).Size(28).Color(hex(0xff6b6b))
		})
		heading(c, "片源响应超时", 17, white)
		label(c, "已等待 30 秒仍没有画面", 13, opacity(white, 153))
		ui.Row(c, func() {
			if a.action(c, "重试", lucide.RefreshCw, false) {
				p.failed = false
				c.Invalidate()
			}
			if len(p.movie.Routes) > 1 && a.action(c, "切换线路", lucide.ArrowLeftRight, true) {
				a.selectRoute((p.route + 1) % len(p.movie.Routes))
				c.Invalidate()
			}
		}, layout.Gap(10), layout.Padding(geom.Insets{Top: 14}))
	})
}

func LocalMovie(path, name string) Movie {
	return Movie{Key: "file:" + path, Title: name, Category: "本地", Routes: []Route{{Name: "本地文件", Episodes: []Episode{{Name: name, Address: path}}}}}
}

func VideoFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mkv", ".mp4", ".mov", ".avi", ".webm", ".flv", ".wmv", ".m4v", ".mpg", ".mpeg", ".ts", ".m2ts", ".rmvb", ".ogv":
		return true
	}
	return false
}
