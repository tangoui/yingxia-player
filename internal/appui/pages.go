package appui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/media"
	"github.com/tangoui/yingxia-player/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/icon"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/paint"
	"github.com/tangoui/tango/ui/text"
	"github.com/tangoui/tango/ui/theme"
)

func (a *App) welcome(c *ui.Context) {
	a.observeBounds(".welcome", ui.Column(c, func() {
		a.mark(c, 84, 24)
		label(c, tr(c, "欢迎使用影匣"), 32, a.p.text).Weight(text.Weight(800)).LineHeight(45).Layout(layout.Margin(geom.Insets{Top: 26}))
		intro := "本地视频即开即播。导入你自己的片源后，可以跨站搜索、追剧和看直播。"
		label(c, intro, 14, a.p.muted).LineHeight(23.8).
			Layout(layout.Margin(geom.Insets{Top: 12}))
		type card struct {
			title, desc, button, kind string
			ic                        *icon.Icon
			color                     theme.Color
		}
		cards := []card{
			{"打开本地视频", "MKV、MP4 等视频，支持同名字幕", "选择文件", "local", iconFolder, hex(0x3b82f6)},
			{"导入点播配置", "支持 TVBox 单仓和多仓配置", "导入配置", "vod", iconDatabase, hex(0xf59e0b)},
			{"添加直播列表", "M3U / TXT 频道表，带节目单和回看", "添加列表", "live", iconLive, hex(0xef4444)},
		}
		ui.Gap(c, 42)
		a.observeBounds(".wcards", ui.Row(c, func() {
			for _, item := range cards {
				b := ui.Div(c, layout.Size(min(232, (c.Size().W-sideWidth-94)/3), 204), layout.PadVH(23, 21)).Radius(16).Border(1, a.p.line).Bg(a.p.panel)
				hit := buttonBox(b, item.title)
				y := float32(0)
				if hit.Hovered || hit.FocusVisible {
					b.Border(1, a.p.accent).Shadow([]paint.Shadow{{Y: 14, Blur: 30, Color: opacity(black, 64)}})
					y = -3
				}
				b.Transform(geom.Translate(0, c.Anim(b.ID(), "hover", y, overlayTransition)))
				b.Body(func() {
					ui.Div(c, layout.Size(44, 44), layout.Center()).Bg(item.color).Radius(12).Body(func() { ui.Icon(c, item.ic).Size(18).Color(white) })
					heading(c, item.title, 15, a.p.text).Layout(layout.Margin(geom.Insets{Top: 16}))
					label(c, item.desc, 12.5, a.p.subtle).LineHeight(20).Layout(layout.MinH(40), layout.Margin(geom.Insets{Top: 6}))
					ui.Row(c, func() {
						label(c, item.button, 12.5, a.p.accent).Weight(text.Semibold)
						ui.Icon(c, iconRight).Size(15).Color(a.p.accent)
					}, layout.Gap(2), layout.Middle(), layout.Margin(geom.Insets{Top: 14}))
				})
				if hit.Clicked {
					if item.kind == "local" {
						a.Navigate("local")
						a.choose("video")
					} else {
						a.openModal("import")
						a.ImportKind = item.kind
					}
					c.Invalidate()
				}
			}
		}, layout.Gap(16)))
		ui.Row(c, func() {
			ui.Icon(c, iconShield).Size(15).Color(a.p.subtle)
			label(c, tr(c, "影匣不内置任何片源，配置、历史和追剧只保存在本机"), 12, a.p.subtle).NoWrap()
		}, layout.Gap(6), layout.Middle(), layout.Margin(geom.Insets{Top: 36, Bottom: 14}))
		skip := ui.Link(c, tr(c, "稍后再说，先逛逛首页"))
		skip.Size(13).Color(a.p.muted).Underline()
		if skip.Clicked() {
			a.Navigate("home")
			c.Invalidate()
		}
	}, layout.Center(), layout.MinH(700), layout.Pad(30)))
}

func (a *App) choose(kind string) {
	if a.Actions.Choose != nil {
		a.Actions.Choose(kind)
	}
}

func (a *App) collection(c *ui.Context) {
	history := a.Page == "history"
	title, summary, entries := "追剧", a.Format("%d 部", len(a.State.Following)), a.State.Following
	if a.Preview {
		summary += " · 4 部有更新"
	}
	if history {
		title, summary, entries = "观看历史", "只保存在本机", a.State.History
	}
	a.pageHead(c, title, summary, func() {
		if history && len(entries) > 0 && a.action(c, "清空", nil, false) {
			a.openModal("history")
			c.Invalidate()
		}
		if !history && a.Preview && a.action(c, "检查更新", iconRefresh, false) {
			a.Message("示例记录已更新")
			c.Invalidate()
		}
	})
	if len(entries) == 0 {
		a.empty(c, a.Format("暂无%s记录", a.Text(title)))
		return
	}
	lastDate := ""
	for i, e := range entries {
		now := time.Now()
		if a.Preview {
			now = c.Now()
		}
		if history {
			date := relativeDay(e.Updated, now)
			if date != lastDate {
				ui.Div(c, layout.H(40), layout.Padding(geom.Insets{Top: 22})).Body(func() {
					heading(c, date, 13, a.p.muted).LineHeight(18)
				})
				lastDate = date
			}
		}
		m := a.movieForEntry(e)
		ui.Key(c, e.Key, func() {
			row := a.measuredBox(c, ".fitem", layout.Dir(layout.Row), layout.Middle(), layout.Gap(16), layout.Pad(13), layout.Margin(geom.Insets{Top: 10})).Radius(14).Bg(a.p.panel).Border(1, a.p.line)
			hit := buttonBox(row, m.Title)
			if hit.Hovered {
				row.Border(1, a.p.border)
			}
			episode := e.Episode + 1
			unread := 0
			cta := "继续观看"
			detail := a.Format("第 %d 集 · %s", episode, e.Updated.Format("15:04"))
			if a.Preview {
				episode = e.Episode
			}
			if history {
				status := a.Format("看到 %.0f%%", m.Progress*100)
				episodeText := a.Format("第 %d 集", episode)
				if m.Category == "电影" {
					episodeText = "电影"
				}
				cta = "继续"
				if m.Progress >= 1 {
					status, cta = "已看完", "重新观看"
				}
				detail = episodeText + " · " + status + " · " + e.Updated.Format("15:04")
				if a.Preview && lastDate == "更早" {
					detail = episodeText + " · " + status + " · " + []string{"11-28", "11-26"}[i%2]
				}
			} else if a.Preview {
				unread = []int{2, 1, 1, 0, 0}[i%5]
				detail = a.Format("看到第 %d 集 · 更新至第 %.0f 集 · %s", episode, e.Duration,
					[]string{"今天 20:00 更新 2 集", "周四 22:00 更新", "今天 23:30 更新", "已追平", "周六更新"}[i%5])
				if unread > 0 {
					cta = a.Format("看第 %d 集", episode+1)
				}
			} else if e.AvailableEpisodes > 0 {
				detail = a.Format("更新至第 %d 集", e.AvailableEpisodes)
			}
			row.Body(func() {
				a.art(c, m, true, true, layout.Size(150, 84.375))
				ui.Column(c, func() {
					ui.Row(c, func() {
						label(c, e.Title, 15, a.p.text).LineHeight(21).Weight(text.Semibold).Ellipsis()
						if unread > 0 {
							ui.Div(c, layout.PadVH(2, 6)).Bg(hex(0xff4d4f)).Radius(5).Body(func() {
								heading(c, a.Format("+%d 新集", unread), 10.5, white).LineHeight(15).NoWrap()
							})
						}
					}, layout.Gap(8), layout.Middle())
					label(c, tr(c, detail), 12, a.p.subtle).LineHeight(17).Ellipsis()
					ui.Div(c, layout.Size(260, 4), layout.Dir(layout.Stack), layout.Margin(geom.Insets{Top: 4})).Radius(2).Bg(a.p.field).Body(func() {
						ui.Div(c, layout.Abs(0, 0, layout.Unset, 0), layout.W(m.Progress*260)).Radius(2).Bg(a.p.accent)
					})
				}, layout.Grow(1), layout.MinW(0), layout.Gap(6))
				ui.Row(c, func() {
					if a.action(c, cta, iconPlay, unread > 0) {
						a.openEntry(m, e)
						c.Invalidate()
					}
					if !history && a.iconButton(c, iconClose, "取消追剧", 34, a.p.muted) {
						a.toggleFollow(m)
						c.Invalidate()
					}
				}, layout.Gap(8), layout.Middle(), layout.Shrink(0))
			})
			if hit.Clicked {
				a.openEntry(m, e)
				c.Invalidate()
			}
		})
	}
}

func relativeDay(t, now time.Time) string {
	switch t.In(now.Location()).Format(time.DateOnly) {
	case now.Format(time.DateOnly):
		return "今天"
	case now.AddDate(0, 0, -1).Format(time.DateOnly):
		return "昨天"
	default:
		return "更早"
	}
}

func (a *App) toggleFollow(m Movie) {
	if a.Update(func(s *store.State) {
		if slices.ContainsFunc(s.Following, func(e store.Entry) bool { return e.Key == m.Key }) {
			s.Following = slices.DeleteFunc(s.Following, func(e store.Entry) bool { return e.Key == m.Key })
			a.Message("已取消追剧")
		} else {
			available := 0
			for _, route := range m.Routes {
				count := 0
				for _, episode := range route.Episodes {
					if episode.Address != "" {
						count++
					}
				}
				available = max(available, count)
			}
			s.Following = append([]store.Entry{{Key: m.Key, SiteID: m.Site, VideoID: m.ID, Title: m.Title, Poster: m.Poster, Updated: time.Now(), AvailableEpisodes: available}}, s.Following...)
			a.Message("已加入追剧")
		}
	}) && a.Actions.Follow != nil {
		a.Actions.Follow()
	}
}

func (a *App) FollowNotificationsEnabled() bool {
	return a.option("追剧更新通知", "true") == "true"
}

func (a *App) OpenFollowing(key string) {
	for _, entry := range a.State.Following {
		if entry.Key == key {
			a.Navigate("follow")
			a.OpenMovie(a.movieForEntry(entry))
			return
		}
	}
}

func (a *App) openEntry(m Movie, e store.Entry) {
	a.OpenMovie(m)
	if a.engine() != nil {
		// The watch list has no playback position of its own.
		if a.rememberProgress() && m.Category != "直播" && !a.Player.audioOnly() && (a.Page == "history" || e.Duration > 0 || e.Position > 0) {
			a.Player.restore(e)
		}
		return
	}
	a.Player.episode, a.Player.position = e.Episode, e.Position
	if a.Preview {
		a.Player.episode = max(0, e.Episode-1)
	}
	a.Player.clamp()
}

func (a *App) sources(c *ui.Context) {
	a.pageHead(c, "片源管理", "点播配置与直播列表", func() {
		if a.action(c, "全部测速", iconRefresh, false) && a.Actions.Reload != nil {
			a.Actions.Reload()
		}
		if a.action(c, "导入配置", iconPlus, true) {
			a.openModal("import")
			c.Invalidate()
		}
	})
	if len(a.State.Sources) == 0 {
		a.empty(c, "暂无片源配置")
	}
	for _, src := range a.State.Sources {
		ui.Key(c, src.ID, func() {
			h, ok := a.Health[src.ID]
			ic, color := iconDatabase, hex(0x3b82f6)
			if src.Kind == "live" {
				ic, color = iconLive, hex(0xef4444)
			} else if !src.Enabled {
				color = hex(0x8b5cf6)
			}
			a.measuredBox(c, ".cfg", layout.Dir(layout.Row), layout.Middle(), layout.MinH(96), layout.Pad(17), layout.Gap(16), layout.Margin(geom.Insets{Top: 10})).Radius(14).Bg(a.p.panel).Border(1, a.p.line).Body(func() {
				ui.Div(c, layout.Size(44, 44), layout.Center()).Radius(12).Bg(color).Body(func() { ui.Icon(c, ic).Size(20).Color(white) })
				ui.Column(c, func() {
					ui.Row(c, func() {
						label(c, src.Name, 14.5, a.p.text).LineHeight(19).Weight(text.Semibold).Ellipsis()
						if src.Enabled {
							ui.Div(c, layout.PadVH(2, 7)).Bg(opacity(a.p.accent, 46)).Radius(5).Body(func() {
								heading(c, tr(c, "使用中"), 10.5, a.p.accent).NoWrap()
							})
						}
					}, layout.Gap(8), layout.Middle())
					label(c, src.Address, 12, a.p.subtle).FontFamily("Menlo, monospace").LineHeight(15).Ellipsis()
					if h.Total > 0 {
						ui.Row(c, func() {
							total := min(h.Total, 40)
							for i := range total {
								cl := hex(0xff6b6b)
								if i*h.Total < total*h.OK {
									cl = hex(0x3fd69b)
								} else if i%3 == 0 {
									cl = hex(0xffc14d)
								}
								ui.Div(c, layout.Size(6, 14)).Radius(2).Bg(opacity(cl, 204))
							}
						}, layout.Gap(2), layout.Padding(geom.Insets{Top: 6}))
					}
				}, layout.Fill(), layout.Gap(4))
				if ok {
					unit := "站点"
					if src.Kind == "live" {
						unit = "频道"
					}
					status := a.Format("%d/%d %s可用", h.OK, h.Total, unit)
					if h.Error != "" {
						status = h.Error
					}
					label(c, status, 12, a.p.subtle).Ellipsis().Layout(layout.MaxW(180))
				}
				caption := "设为当前"
				if src.Enabled {
					caption = "停用"
				}
				if (!a.Preview || !src.Enabled) && a.action(c, caption, nil, false) {
					a.Update(func(s *store.State) {
						for i := range s.Sources {
							if s.Sources[i].ID == src.ID {
								s.Sources[i].Enabled = !src.Enabled
							}
						}
					})
					if a.Actions.Reload != nil {
						a.Actions.Reload()
					}
					c.Invalidate()
				}
				if a.iconButton(c, iconSettings, "管理 "+src.Name, 34, a.p.muted) {
					a.openModal("remove")
					a.Address, a.SourceName = src.ID, src.Name
					c.Invalidate()
				}
			})
		})
	}
	ui.Div(c, layout.Dir(layout.Row), layout.PadVH(14, 16), layout.Gap(10), layout.Margin(geom.Insets{Top: 16})).Radius(12).Bg(a.p.field).Body(func() {
		ui.Icon(c, iconInfo).Size(18).Color(a.p.muted)
		label(c, tr(c, "影匣不内置任何片源，也不提供默认配置。导入的配置、观看历史和追剧数据只保存在本机，不会上传。请只使用你有权访问的内容。"), 12.5, a.p.muted).LineHeight(21.25)
	})
}

func (a *App) local(c *ui.Context) {
	a.pageHead(c, "本地视频", a.Format("双击文件、拖进窗口或 %s 都能直接播放", ui.ShortcutLabel(a.Bindings()["open"])), func() {
		if a.action(c, "打开链接", iconLink, false) {
			a.openModal("link")
			c.Invalidate()
		}
		if a.action(c, "打开文件夹", iconFolder, false) {
			a.choose("folder")
		}
		if a.action(c, "打开文件", iconPlus, true) {
			a.choose("video")
		}
	})
	drop := a.measuredBox(c, ".drop", layout.Dir(layout.Row), layout.Middle(), layout.Gap(22), layout.PadVH(26, 28), layout.MinH(122), layout.Margin(geom.Insets{Top: 14})).Radius(16).DashedBorder(1.5, a.p.border)
	drop.Paint(func(l *paint.List, r geom.Rect) {
		x, y := float32(.8660254), float32(.5)
		extent := (x*r.W + y*r.H) / 2
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		l.LinearStops(r, geom.Rad(16), geom.Pt(cx-x*extent, cy-y*extent), geom.Pt(cx+x*extent, cy+y*extent),
			paint.Stop{Offset: 0, Color: opacity(a.p.accent, 18)}, paint.Stop{Offset: .6, Color: opacity(a.p.accent, 0)})
	})
	drop.Body(func() {
		ui.Div(c, layout.Size(60, 60), layout.Center()).Bg(opacity(a.p.accent, 40)).Radius(18).Body(func() { ui.Icon(c, iconDownload).Size(28).Color(a.p.accent) })
		ui.Column(c, func() {
			title, description := "把音频或视频拖到这里开始播放", "支持 MP3、FLAC、WAV、MKV、MP4 等常见格式"
			if a.Preview {
				title = "把视频拖到这里开始播放"
				description = "支持 MKV、MP4、MOV、AVI、RMVB、TS、FLV 等 16 种格式，硬件解码。\n自动加载同名字幕、匹配弹幕，同一文件夹按集数顺序连播。"
			}
			heading(c, title, 16, a.p.text)
			label(c, description, 12.5, a.p.subtle).LineHeight(20)
		}, layout.Gap(6))
	})
	if drop.Clicked() {
		a.choose("video")
	}
	if a.LocalFolder != "" || a.Preview {
		a.section(c, "文件夹", "添加后自动发现新文件", nil)
		a.observeBounds(".fchips", ui.Row(c, func() {
			folder := filepath.Base(a.LocalFolder)
			a.folderChip(c, folder, len(a.Local), true, false)
			if a.Preview {
				a.folderChip(c, "下载", 3, false, false)
				a.folderChip(c, "家庭录像", 3, false, false)
			}
			if a.folderChip(c, "添加文件夹", 0, false, true) {
				a.choose("folder")
			}
		}, layout.Gap(8), layout.WrapItems()))
	}
	if len(a.Local) > 0 {
		title := "最近打开"
		if a.LocalFolder != "" {
			title = filepath.Base(a.LocalFolder)
		}
		a.section(c, title, a.LocalFolder, func() {
			if a.textButton(c, "从头播放", iconRight, 24, theme.Color{}, a.p.muted) {
				a.OpenMovie(a.Local[0])
				c.Invalidate()
			}
		})
		a.localGrid(c)
	}
}

func (a *App) folderChip(c *ui.Context, caption string, count int, active, add bool) bool {
	b := ui.Div(c, layout.Dir(layout.Row), layout.H(36), layout.PadVH(0, 14), layout.Middle(), layout.Gap(8)).Radius(10).
		Bg(a.p.panel).Border(1, a.p.line)
	color, ic := a.p.muted, iconFolder
	if active {
		color = a.p.text
		b.Bg(a.p.panel).Border(1, a.p.accent).Paint(func(l *paint.List, r geom.Rect) {
			l.Fill(geom.R(r.X+1, r.Y+1, r.W-2, r.H-2), geom.Rad(9), opacity(a.p.accent, 20))
		})
	}
	if add {
		ic = iconPlus
		b.Bg(theme.Color{}).DashedBorder(1, a.p.line)
	}
	hit := buttonBox(b, caption)
	b.Body(func() {
		iconColor := color
		if active {
			iconColor = a.p.accent
		}
		ui.Icon(c, ic).Size(16).Color(iconColor)
		label(c, caption, 12.5, color).NoWrap()
		if count > 0 {
			label(c, fmt.Sprint(count), 11, a.p.subtle).NoWrap()
		}
	})
	return hit.Clicked
}

func (a *App) localGrid(c *ui.Context) {
	available := c.Size().W - sideWidth - 2*pageInset
	cols := max(1, int((available+16)/246))
	width := (available - 16*float32(cols-1)) / float32(cols)
	a.observeBounds(".lgrid", ui.Column(c, func() {
		for start := 0; start < len(a.Local); start += cols {
			ui.Row(c, func() {
				for i := start; i < min(start+cols, len(a.Local)); i++ {
					a.localCard(c, i, width)
				}
			}, layout.Gap(16))
		}
	}, layout.Gap(22)))
}

func (a *App) localCard(c *ui.Context, index int, width float32) {
	movie := a.Local[index]
	ui.Key(c, movie.Key, func() {
		b := ui.Div(c, layout.W(width), layout.Shrink(0))
		hit := buttonBox(b, movie.Title)
		b.Body(func() {
			pic := a.measuredBox(c, ".card .pic", layout.Size(width, width*9/16), layout.Dir(layout.Stack)).Clip().Radius(10)
			raise, zoom := float32(0), float32(1)
			shadows := []paint.Shadow{{Spread: 1, Color: a.p.line}}
			if hit.Hovered {
				raise, zoom = -4, 1.06
				shadows = []paint.Shadow{{Y: 14, Blur: 30, Color: opacity(black, 115)}, {Spread: 1, Color: a.p.border}}
			}
			pic.Transform(geom.Translate(0, c.Anim(pic.ID(), "raise", raise, 250*time.Millisecond))).Shadow(shadows).Body(func() {
				art := ui.Div(c, fillBounds(), layout.Dir(layout.Stack))
				art.Scale(c.Anim(art.ID(), "zoom", zoom, 500*time.Millisecond)).Body(func() {
					a.art(c, movie, true, false, fillBounds())
				})
				if a.Preview {
					ui.Row(c, func() {
						a.localBadge(c, "4K", false)
						if index < 4 {
							a.localBadge(c, "HDR", true)
						}
						if index != 3 {
							a.localBadge(c, "字幕", false)
						}
					}, layout.Abs(6, 6, layout.Unset, layout.Unset), layout.Gap(4))
				}
				if !a.Preview {
					if path, ok := strings.CutPrefix(movie.Key, "file:"); ok {
						kind := "视频"
						if media.FileKind(path) == media.Audio {
							kind = "音频"
						}
						ui.Div(c, layout.Abs(6, 6, layout.Unset, layout.Unset)).Body(func() { a.localBadge(c, kind, false) })
					}
				}
				if movie.Notes != "" {
					ui.Div(c, layout.Abs(layout.Unset, layout.Unset, 6, 8), layout.PadVH(2, 6)).Radius(5).Bg(opacity(black, 166)).
						Body(func() { label(c, movie.Notes, 11, white).Weight(text.Semibold).NoWrap() })
				}
				if movie.Progress > 0 {
					ui.Div(c, layout.Abs(0, layout.Unset, 0, 0), layout.H(3)).Bg(opacity(white, 51)).Paint(func(l *paint.List, r geom.Rect) {
						l.Fill(geom.R(r.X, r.Y, r.W*movie.Progress, r.H), geom.Rad(1.5), a.p.accent)
					})
				}
				if hit.Hovered {
					a.cardPlayOverlay(c)
				}
			})
			color := a.p.text
			if hit.Hovered {
				color = a.p.accent
			}
			label(c, movie.Title, 13.5, color).LineHeight(19).Weight(text.Semibold).Ellipsis().
				Layout(layout.Margin(geom.Insets{Top: 9, Bottom: 3}))
			details := movieMeta(movie)
			if a.Preview {
				sizes := []string{"8.2 GB", "7.9 GB", "8.0 GB", "8.1 GB", "7.6 GB", "8.4 GB"}
				if index < len(sizes) {
					status := "未观看"
					if movie.Progress >= 1 {
						status = "已看完"
					} else if movie.Progress > 0 {
						status = a.Format("看到 %.0f%%", movie.Progress*100)
					}
					details = sizes[index] + " · " + status
					if index != 3 {
						details += " · 中英字幕"
					}
				}
			}
			label(c, details, 11.5, a.p.subtle).LineHeight(16).Ellipsis()
		})
		if hit.Clicked {
			a.OpenMovie(movie)
			c.Invalidate()
		}
	})
}

func (a *App) localBadge(c *ui.Context, caption string, hdr bool) {
	b := ui.Div(c, layout.PadVH(2, 5)).Radius(4).Bg(opacity(black, 153))
	color := white
	if hdr {
		color = hex(0x3a2000)
		b.Paint(func(l *paint.List, r geom.Rect) { gradient(l, r, 4, hex(0xffd479), hex(0xffae3c)) })
	}
	b.Body(func() { label(c, caption, 10, color).Weight(text.Weight(800)).NoWrap() })
}

var demoChannels = []struct {
	group, title, programme string
	color                   theme.Color
}{
	{"综合", "综合频道", "新闻之后 · 晚间剧场", hex(0xe5484d)}, {"财经", "财经频道", "对话 · 年度企业家", hex(0xf59e0b)},
	{"综艺", "综艺频道", "周末歌会", hex(0xd946ef)}, {"体育", "体育频道", "篮球联赛 · 半决赛 G3", hex(0x22c55e)},
	{"电影", "电影频道", "经典电影 · 归途千里", hex(0x6366f1)}, {"新闻", "新闻频道", "新闻直播间", hex(0x0ea5e9)},
	{"少儿", "少儿频道", "动画剧场", hex(0xf97316)}, {"纪录", "纪录频道", "天工 · 第 3 集", hex(0x14b8a6)},
	{"东方", "东方卫视", "大型纪实节目", hex(0xef4444)}, {"江海", "江海卫视", "黄金剧场 · 雾港来信", hex(0x3b82f6)},
	{"湖光", "湖光卫视", "周末综艺", hex(0xeab308)}, {"南国", "南国卫视", "南国新闻", hex(0x10b981)},
}

func (a *App) live(c *ui.Context) {
	groups := []string{"收藏", "央视", "卫视", "地方", "体育", "少儿"}
	if !a.Preview {
		a.liveChannels(c)
		return
	}
	current := demoChannels[a.liveChannel]
	a.observeBounds(".live", ui.Row(c, func() {
		a.measuredBox(c, ".lgroups", layout.W(150), layout.Pad(9), layout.Shrink(0)).Radius(14).Bg(a.p.panel).Border(1, a.p.line).Body(func() {
			for i, group := range groups {
				b := ui.Div(c, layout.Dir(layout.Row), layout.H(36), layout.PadVH(0, 12), layout.Middle()).Radius(9)
				color, weight := a.p.muted, text.Regular
				if a.liveGroup == i {
					b.Bg(opacity(a.p.accent, 36))
					color, weight = a.p.accent, text.Semibold
				}
				hit := buttonBox(b, group)
				b.Body(func() {
					label(c, group, 13, color).Weight(weight).NoWrap()
					ui.Spacer(c)
					label(c, fmt.Sprint([]int{4, 18, 36, 52, 9, 6}[i]), 11, a.p.subtle).NoWrap()
				})
				if hit.Clicked {
					a.liveGroup = i
					c.Invalidate()
				}
			}
			ui.Spacer(c)
			label(c, tr(c, "直播源来自你导入的 M3U 列表"), 11, a.p.subtle).LineHeight(17.6).Layout(layout.Margin(geom.Insets{Left: 6, Right: 6, Top: 10, Bottom: 10}))
		})
		a.measuredBox(c, ".lchans", layout.W(260), layout.Padding(geom.Insets{Top: 11, Left: 9, Right: 9, Bottom: 9}),
			layout.Shrink(0), layout.Gap(10)).Radius(14).Bg(a.p.panel).Border(1, a.p.line).Body(func() {
			ui.Input(c, &a.liveQuery).Placeholder(tr(c, "搜索频道")).Prefix(iconSearch).A11yLabel(tr(c, "搜索频道")).NoBorder().
				Layout(layout.H(32), layout.Margin(geom.Insets{Left: 2, Right: 2})).Changed()
			ui.Scroll(c, func() {
				for i, item := range demoChannels {
					if a.liveGroup == 0 && !a.liveStars[i] || !strings.Contains(item.title, a.liveQuery) {
						continue
					}
					row := ui.Div(c, layout.Dir(layout.Row), layout.H(56), layout.Middle(), layout.Gap(10), layout.Pad(8)).Radius(10)
					hit := buttonBox(row, item.title)
					if i == a.liveChannel {
						row.Bg(opacity(a.p.accent, 31))
					} else if hit.Hovered {
						row.Bg(a.p.hover)
					}
					row.Body(func() {
						ui.Div(c, layout.Size(40, 40), layout.Center()).Radius(10).Paint(func(l *paint.List, r geom.Rect) {
							gradient(l, r, 10, item.color, opacity(item.color, 170))
						}).Body(func() { label(c, item.group, 12, white).Weight(text.Weight(800)) })
						ui.Column(c, func() {
							heading(c, item.title, 13, a.p.text).LineHeight(18)
							label(c, tr(c, "正在播：")+item.programme, 11, a.p.subtle).LineHeight(15).
								Ellipsis().Layout(layout.MaxW(150), layout.Margin(geom.Insets{Top: 3}))
						}, layout.Grow(1), layout.MinW(0))
						star := ui.Div(c, layout.Size(18, 18), layout.Center(), layout.Shrink(0))
						if hit.Hovered || a.liveStars[i] {
							color := a.p.muted
							if a.liveStars[i] {
								color = hex(0xffc14d)
							}
							star.Body(func() { ui.Icon(c, iconStar).Size(18).Color(color) })
							if buttonBox(star, tr(c, "收藏 ")+item.title).Clicked {
								a.liveStars[i] = !a.liveStars[i]
								c.Invalidate()
							}
						}
					})
					if hit.Clicked {
						a.liveChannel = i
						c.Invalidate()
					}
				}
			}, layout.Fill())
		})
		ui.Div(c, layout.Fill(), layout.Pad(1)).Radius(14).Clip().Bg(a.p.panel).Border(1, a.p.line).Body(func() {
			a.measuredBox(c, ".lv", layout.H(max(180, (c.Size().W-sideWidth-2*pageInset-444)*9/16)), layout.Dir(layout.Stack)).Bg(stage).Body(func() {
				if len(a.Latest) > 0 {
					m := a.Latest[(a.liveChannel*5)%len(a.Latest)]
					a.previewScene(c, m.Hue, m.Art == "moon")
				}
				ui.Div(c, layout.Abs(14, 14, layout.Unset, layout.Unset), layout.Dir(layout.Row), layout.Middle(), layout.Gap(6), layout.PadVH(3, 8)).
					Radius(5).Bg(hex(0xff3b30)).Body(func() {
					ui.Div(c, layout.Size(6, 6)).Radius(3).Bg(opacity(white, 153))
					heading(c, "LIVE", 11, white).LineHeight(15)
				})
				heading(c, current.title+" · "+current.programme, 15, white).
					Shadows(ui.TextShadow{Y: 2, Blur: 8, Color: black}).Layout(layout.Abs(14, layout.Unset, 14, 12))
			})
			a.observeBounds(".epg", ui.Column(c, func() {
				ui.Row(c, func() {
					for i, day := range []string{"昨天", "今天", "明天"} {
						background, color := theme.Color{}, a.p.muted
						if a.liveDay == i {
							background, color = a.p.field, a.p.text
						}
						if a.textButton(c, day, nil, 24, background, color) {
							a.liveDay = i
							c.Invalidate()
						}
					}
					ui.Spacer(c)
					label(c, tr(c, "节目单 · XMLTV"), 12, a.p.subtle)
				}, layout.Middle(), layout.Gap(6), layout.PadVH(8, 4))
				for i, programme := range []string{"整点新闻", "城市之窗", "新闻联播", current.programme, "晚间新闻", "深夜剧场", "重播精选"} {
					b := ui.Div(c, layout.Dir(layout.Row), layout.H(40), layout.Middle(), layout.PadVH(0, 8), layout.Gap(14)).Radius(9)
					if i == 3 {
						b.Bg(opacity(a.p.accent, 26))
					}
					b.Body(func() {
						label(c, []string{"18:00", "18:30", "19:00", "19:35", "21:20", "22:00", "23:30"}[i], 12, a.p.subtle).Layout(layout.W(42))
						ui.Column(c, func() {
							color := a.p.text
							if i < 3 {
								color = a.p.muted
							} else if i == 3 {
								color = a.p.accent
							}
							label(c, programme, 13, color)
							if i == 3 {
								ui.Div(c, layout.H(3)).Radius(2).Bg(a.p.field).Paint(func(l *paint.List, r geom.Rect) {
									l.Fill(geom.R(r.X, r.Y, r.W*.46, r.H), geom.Radii{}, a.p.accent)
								})
							}
						}, layout.Gap(6), layout.Grow(1), layout.MinW(0))
						if i == 3 {
							ui.Div(c, layout.PadVH(2, 6)).Radius(4).Bg(a.p.accent).Body(func() { heading(c, tr(c, "直播中"), 10, a.p.ink).NoWrap() })
						} else {
							caption := map[bool]string{true: "回看", false: "预约"}[i < 3]
							b := ui.Div(c, layout.PadVH(2, 8)).Border(1, a.p.border).Radius(5)
							hit := buttonBox(b, caption)
							b.Body(func() { label(c, caption, 11, a.p.subtle).NoWrap() })
							if hit.Clicked {
								a.Message(caption + " · " + programme)
							}
						}
					})
				}
			}, layout.PadVH(8, 12), layout.Gap(3), layout.Fill()))
		})
	}, layout.Gap(16), layout.H(max(560, c.Size().H-126))))
}
