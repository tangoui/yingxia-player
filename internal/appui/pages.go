package appui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"yingxia/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/icon"
	"github.com/tangoui/tango/ui/icon/lucide"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/theme"
)

func (a *App) welcome(c *ui.Context) {
	ui.Column(c, func() {
		a.mark(c, 84, 24)
		heading(c, "欢迎使用影匣", 32, a.p.text).Layout(layout.Margin(geom.Insets{Top: 26}))
		label(c, "导入你自己的片源，即可浏览和跨站搜索。", 14, a.p.muted).
			Layout(layout.Margin(geom.Insets{Top: 12}))
		type card struct {
			title, desc, button, kind string
			ic                        *icon.Icon
			color                     theme.Color
		}
		cards := []card{
			{"打开本地视频", "选择电脑上的视频文件", "选择文件", "local", lucide.Folder, hex(0x3b82f6)},
			{"导入点播配置", "支持 TVBox 单仓和多仓配置", "导入配置", "vod", lucide.Database, hex(0xf59e0b)},
			{"添加直播列表", "添加自己的 M3U / TXT 频道表", "添加列表", "live", lucide.Radio, hex(0xef4444)},
		}
		ui.Row(c, func() {
			for _, item := range cards {
				b := ui.Div(c, layout.W(min(232, (c.Size().W-sideWidth-94)/3)), layout.PadVH(22, 20), layout.Gap(6)).Radius(16).Border(1, a.p.line).Bg(a.p.panel)
				if b.Hovered() {
					b.Border(1, a.p.accent)
				}
				b.Body(func() {
					ui.Div(c, layout.Size(44, 44), layout.Center()).Bg(item.color).Radius(12).Body(func() { ui.Icon(c, item.ic).Size(22).Color(white) })
					heading(c, item.title, 15, a.p.text).Layout(layout.Margin(geom.Insets{Top: 10}))
					label(c, item.desc, 12.5, a.p.subtle).Layout(layout.MinH(40))
					heading(c, item.button+"  ›", 12.5, a.p.accent).Layout(layout.Margin(geom.Insets{Top: 8}))
				})
				if b.Clicked() {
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
		}, layout.Gap(16), layout.Padding(geom.Insets{Top: 38}))
		label(c, "配置、历史和追剧只保存在本机", 12, a.p.subtle).Layout(layout.Margin(geom.Insets{Top: 36, Bottom: 14}))
		if a.action(c, "稍后再说，先逛逛首页", nil, false) {
			a.Navigate("home")
			c.Invalidate()
		}
	}, layout.Center(), layout.MinH(700), layout.Pad(30))
}

func (a *App) choose(kind string) {
	if a.Actions.Choose != nil {
		a.Actions.Choose(kind)
	}
}

func (a *App) collection(c *ui.Context) {
	history := a.Page == "history"
	title, summary, entries := "追剧", fmt.Sprintf("%d 部", len(a.State.Following)), a.State.Following
	if history {
		title, summary, entries = "观看历史", "只保存在本机", a.State.History
	}
	a.pageHead(c, title, summary, func() {
		if history && len(entries) > 0 && a.action(c, "清空", lucide.Trash2, false) {
			a.openModal("history")
			c.Invalidate()
		}
		if !history && a.Preview && a.action(c, "检查更新", lucide.RefreshCw, false) {
			a.Message("示例记录已更新")
			c.Invalidate()
		}
	})
	if len(entries) == 0 {
		a.empty(c, "暂无"+title+"记录")
		return
	}
	lastDate := ""
	for _, e := range entries {
		if history {
			date := relativeDay(e.Updated, time.Now())
			if date != lastDate {
				heading(c, date, 13, a.p.muted).Layout(layout.Margin(geom.Insets{Top: 22, Bottom: 4}))
				lastDate = date
			}
		}
		m := a.movieForEntry(e)
		ui.Key(c, e.Key, func() {
			row := ui.Div(c, layout.Dir(layout.Row), layout.Middle(), layout.Gap(16), layout.Pad(12), layout.Margin(geom.Insets{Top: 10})).Radius(14).Bg(a.p.panel).Border(1, a.p.line)
			row.Body(func() {
				a.art(c, m, true, true, layout.Size(150, 84))
				ui.Column(c, func() {
					heading(c, e.Title, 15, a.p.text).Ellipsis()
					if e.Episode > 0 || history {
						label(c, fmt.Sprintf("第 %d 集 · %s", e.Episode+1, e.Updated.Format("15:04")), 12, a.p.subtle)
					}
					if m.Progress > 0 {
						ui.Div(c, layout.Size(260, 4), layout.Dir(layout.Stack)).Radius(2).Bg(a.p.field).Body(func() {
							ui.Div(c, layout.Abs(0, 0, layout.Unset, 0), layout.W(m.Progress*260)).Radius(2).Bg(a.p.accent)
						})
					}
				}, layout.Fill(), layout.Gap(6))
				if a.action(c, "继续观看", lucide.Play, false) {
					a.openEntry(m, e)
					c.Invalidate()
				}
				if !history && a.iconButton(c, lucide.X, "取消追剧", 34, a.p.muted) {
					a.toggleFollow(m)
					c.Invalidate()
				}
			})
			if row.Clicked() {
				a.openEntry(m, e)
				c.Invalidate()
			}
		})
	}
}

func relativeDay(t, now time.Time) string {
	switch t.Local().Format(time.DateOnly) {
	case now.Format(time.DateOnly):
		return "今天"
	case now.AddDate(0, 0, -1).Format(time.DateOnly):
		return "昨天"
	default:
		return "更早"
	}
}

func (a *App) toggleFollow(m Movie) {
	a.Update(func(s *store.State) {
		if slices.ContainsFunc(s.Following, func(e store.Entry) bool { return e.Key == m.Key }) {
			s.Following = slices.DeleteFunc(s.Following, func(e store.Entry) bool { return e.Key == m.Key })
			a.Message("已取消追剧")
		} else {
			s.Following = append([]store.Entry{{Key: m.Key, SiteID: m.Site, VideoID: m.ID, Title: m.Title, Poster: m.Poster, Updated: time.Now()}}, s.Following...)
			a.Message("已加入追剧")
		}
	})
}

func (a *App) openEntry(m Movie, e store.Entry) {
	a.OpenMovie(m)
	a.Player.episode, a.Player.position = e.Episode, e.Position
}

func (a *App) sources(c *ui.Context) {
	a.pageHead(c, "片源管理", "点播配置与直播列表", func() {
		if a.action(c, "全部测速", lucide.RefreshCw, false) && a.Actions.Reload != nil {
			a.Actions.Reload()
		}
		if a.action(c, "导入配置", lucide.Plus, true) {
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
			ic, color := lucide.Database, hex(0x3b82f6)
			if src.Kind == "live" {
				ic, color = lucide.Radio, hex(0xef4444)
			}
			ui.Div(c, layout.Dir(layout.Row), layout.Middle(), layout.Pad(16), layout.Gap(16), layout.Margin(geom.Insets{Top: 10})).Radius(14).Bg(a.p.panel).Border(1, a.p.line).Body(func() {
				ui.Div(c, layout.Size(44, 44), layout.Center()).Radius(12).Bg(color).Body(func() { ui.Icon(c, ic).Size(20).Color(white) })
				ui.Column(c, func() {
					ui.Row(c, func() {
						heading(c, src.Name, 14.5, a.p.text).Ellipsis()
						if src.Enabled {
							a.pill(c, "已启用", true)
						}
					}, layout.Gap(8), layout.Middle())
					label(c, src.Address, 12, a.p.subtle).Code().Ellipsis()
					if h.Total > 0 {
						ui.Row(c, func() {
							total := min(h.Total, 40)
							for i := range total {
								cl := hex(0xff6b6b)
								if i*h.Total < total*h.OK {
									cl = hex(0x3fd69b)
								}
								ui.Div(c, layout.Size(6, 14)).Radius(2).Bg(cl)
							}
						}, layout.Gap(2), layout.Padding(geom.Insets{Top: 5}))
					}
				}, layout.Fill(), layout.Gap(4))
				if ok {
					status := fmt.Sprintf("%d/%d 站点可用", h.OK, h.Total)
					if h.Error != "" {
						status = h.Error
					}
					label(c, status, 12, a.p.subtle).Ellipsis().Layout(layout.MaxW(180))
				}
				caption := "启用"
				if src.Enabled {
					caption = "停用"
				}
				if a.action(c, caption, nil, false) {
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
				if a.iconButton(c, lucide.Trash2, "移除 "+src.Name, 34, a.p.muted) {
					a.openModal("remove")
					a.Address, a.SourceName = src.ID, src.Name
					c.Invalidate()
				}
			})
		})
	}
	ui.Div(c, layout.Dir(layout.Row), layout.PadVH(14, 16), layout.Gap(10), layout.Margin(geom.Insets{Top: 16})).Radius(12).Bg(a.p.field).Body(func() {
		ui.Icon(c, lucide.Info).Size(18).Color(a.p.muted)
		label(c, "片源配置、观看历史和追剧数据只保存在本机。请只使用你有权访问的内容。", 12.5, a.p.muted)
	})
}

func (a *App) local(c *ui.Context) {
	a.pageHead(c, "本地视频", "拖进窗口或使用快捷键打开", func() {
		if a.action(c, "打开链接", lucide.Link, false) {
			a.openModal("link")
			c.Invalidate()
		}
		if a.action(c, "打开文件夹", lucide.Folder, false) {
			a.choose("folder")
		}
		if a.action(c, "打开文件", lucide.Plus, true) {
			a.choose("video")
		}
	})
	drop := ui.Div(c, layout.Dir(layout.Row), layout.Middle(), layout.Gap(22), layout.PadVH(26, 28), layout.Margin(geom.Insets{Top: 14})).Radius(16).DashedBorder(1.5, a.p.border)
	drop.Body(func() {
		ui.Div(c, layout.Size(60, 60), layout.Center()).Bg(opacity(a.p.accent, 40)).Radius(18).Body(func() { ui.Icon(c, lucide.FolderOpen).Size(28).Color(a.p.accent) })
		ui.Column(c, func() {
			heading(c, "拖拽视频文件到这里", 16, a.p.text)
			label(c, "MKV、MP4、MOV、WebM 及其他常见容器", 12.5, a.p.subtle)
		}, layout.Gap(6))
	})
	if drop.Clicked() {
		a.choose("video")
	}
	if a.LocalFolder != "" || a.Preview {
		a.section(c, "文件夹", "", nil)
		ui.Row(c, func() {
			folder := filepath.Base(a.LocalFolder)
			if a.Preview {
				folder = "示例视频"
			}
			a.action(c, folder, lucide.Folder, true)
			if a.action(c, "添加文件夹", lucide.Plus, false) {
				a.choose("folder")
			}
		}, layout.Gap(8))
	}
	if len(a.Local) > 0 {
		title := "最近打开"
		if a.LocalFolder != "" {
			title = filepath.Base(a.LocalFolder)
		}
		a.section(c, title, fmt.Sprintf("%d 个视频", len(a.Local)), nil)
		a.grid(c, a.Local, true)
	}
}

var demoChannels = []struct {
	group, title, programme string
	color                   theme.Color
}{
	{"综合", "综合频道", "晚间剧场", hex(0xe5484d)}, {"财经", "财经频道", "对话 · 年度企业家", hex(0xf59e0b)},
	{"综艺", "综艺频道", "周末歌会", hex(0xd946ef)}, {"体育", "体育频道", "篮球联赛 · 半决赛 G3", hex(0x22c55e)},
	{"电影", "电影频道", "经典电影 · 归途千里", hex(0x6366f1)}, {"新闻", "新闻频道", "新闻直播间", hex(0x0ea5e9)},
	{"少儿", "少儿频道", "动画剧场", hex(0xf97316)}, {"纪录", "纪录频道", "天工 · 第 3 集", hex(0x14b8a6)},
	{"江海", "江海卫视", "黄金剧场 · 雾港来信", hex(0x3b82f6)},
}

func (a *App) live(c *ui.Context) {
	groups := []string{"收藏", "央视", "卫视", "地方", "体育", "少儿"}
	if !a.Preview {
		ui.Row(c, func() {
			ui.Div(c, layout.W(150), layout.Shrink(0), layout.Pad(8)).Bg(a.p.panel).Radius(14).Border(1, a.p.line).Body(func() {
				for i, group := range groups {
					if a.chip(c, group, i == a.liveGroup) {
						a.liveGroup = i
						c.Invalidate()
					}
				}
			})
			ui.Div(c, layout.W(260), layout.Shrink(0), layout.Pad(10)).Bg(a.p.panel).Radius(14).Border(1, a.p.line).Body(func() {
				ui.Input(c, &a.liveQuery).Placeholder("搜索频道").Prefix(lucide.Search).Disabled(true).Changed()
				a.empty(c, "暂无频道")
			})
			ui.Div(c, layout.Fill(), layout.Center(), layout.Gap(14)).Bg(a.p.panel).Radius(14).Border(1, a.p.line).Body(func() {
				ui.Icon(c, lucide.Radio).Size(32).Color(a.p.muted)
				heading(c, "直播列表", 18, a.p.text)
				label(c, "节目单与回看将在后续版本提供", 13, a.p.muted)
				if a.action(c, "添加直播列表", lucide.Plus, true) {
					a.openModal("import")
					a.ImportKind = "live"
					c.Invalidate()
				}
			})
		}, layout.Gap(16), layout.MinH(max(510, c.Size().H-86)))
		return
	}
	current := demoChannels[a.liveChannel]
	ui.Row(c, func() {
		ui.Div(c, layout.W(150), layout.Pad(8), layout.Shrink(0), layout.Gap(8)).Radius(14).Bg(a.p.panel).Border(1, a.p.line).Body(func() {
			for i, g := range groups {
				if a.chip(c, g, a.liveGroup == i) {
					a.liveGroup = i
					c.Invalidate()
				}
			}
			ui.Spacer(c)
			label(c, "直播源来自你导入的 M3U 列表", 11, a.p.subtle)
		})
		ui.Div(c, layout.W(260), layout.Pad(10), layout.Shrink(0), layout.Gap(4)).Radius(14).Bg(a.p.panel).Border(1, a.p.line).Body(func() {
			ui.Input(c, &a.liveQuery).Placeholder("搜索频道").Prefix(lucide.Search).A11yLabel("搜索频道").Changed()
			for i, item := range demoChannels {
				if a.liveGroup == 0 && !a.liveStars[i] || !strings.Contains(item.title, a.liveQuery) {
					continue
				}
				row := ui.Div(c, layout.Dir(layout.Row), layout.H(56), layout.Middle(), layout.Gap(10), layout.Pad(8)).Radius(10)
				if i == a.liveChannel {
					row.Bg(opacity(a.p.accent, 31))
				}
				row.Body(func() {
					ui.Div(c, layout.Size(40, 40), layout.Center()).Radius(10).Bg(item.color).Body(func() { heading(c, item.group, 12, white) })
					ui.Column(c, func() {
						heading(c, item.title, 13, a.p.text)
						label(c, item.programme, 11, a.p.subtle).Ellipsis()
					}, layout.Fill())
					if a.iconButton(c, lucide.Star, "收藏 "+item.title, 26, a.p.muted) {
						a.liveStars[i] = !a.liveStars[i]
						c.Invalidate()
					}
				})
				if row.Clicked() {
					a.liveChannel = i
					c.Invalidate()
				}
			}
		})
		ui.Div(c, layout.Fill()).Radius(14).Clip().Bg(a.p.panel).Border(1, a.p.line).Body(func() {
			ui.Div(c, layout.H(max(180, (c.Size().W-sideWidth-2*pageInset-442)*9/16)), layout.Dir(layout.Stack)).Bg(stage).Body(func() {
				ui.Div(c, layout.Abs(14, 14, layout.Unset, layout.Unset), layout.PadVH(3, 8)).Radius(5).Bg(hex(0xff3b30)).Body(func() {
					heading(c, "●  LIVE", 11, white)
				})
				heading(c, current.title+" · "+current.programme, 15, white).Layout(layout.Abs(14, layout.Unset, 14, 12))
			})
			ui.Column(c, func() {
				ui.Row(c, func() {
					for i, day := range []string{"昨天", "今天", "明天"} {
						if a.chip(c, day, a.liveDay == i) {
							a.liveDay = i
							c.Invalidate()
						}
					}
					ui.Spacer(c)
					label(c, "节目单 · XMLTV", 12, a.p.subtle)
				}, layout.Middle(), layout.Gap(6))
				for i, programme := range []string{"整点新闻", "城市之窗", "新闻联播", current.programme, "晚间新闻", "深夜剧场", "重播精选"} {
					b := ui.Div(c, layout.Dir(layout.Row), layout.H(40), layout.Middle(), layout.PadVH(0, 8), layout.Gap(14)).Radius(9)
					if i == 3 {
						b.Bg(opacity(a.p.accent, 26))
					}
					b.Body(func() {
						label(c, []string{"18:00", "18:30", "19:00", "19:35", "21:20", "22:00", "23:30"}[i], 12, a.p.subtle).Layout(layout.W(42))
						label(c, programme, 13, a.p.text)
						ui.Spacer(c)
						if i == 3 {
							a.pill(c, "直播中", true)
						} else {
							a.pill(c, map[bool]string{true: "回看", false: "预约"}[i < 3], false)
						}
					})
				}
			}, layout.PadVH(8, 12), layout.Gap(3))
		})
	}, layout.Gap(16), layout.MinH(max(560, c.Size().H-88)))
}
