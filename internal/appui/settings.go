package appui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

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
)

var settingsPages = []navItem{
	{"general", "通用", iconSettings}, {"play", "播放", iconPlay}, {"dm", "弹幕", iconFlame},
	{"subt", "字幕", iconSubtitles}, {"net", "片源与网络", iconDatabase},
	{"keys", "快捷键", iconKeyboard}, {"store", "存储与数据", iconFolder}, {"about", "关于", iconInfo},
	{channelFiltersPage, "频道与筛选", iconSettings},
}

type keyBinding struct{ id, label, value string }

var bindings = []keyBinding{
	{"toggle", "播放 / 暂停", "Space"}, {"back", "快退 10 秒", "Left"}, {"seek", "快进 10 秒", "Right"},
	{"up", "音量加", "Up"}, {"down", "音量减", "Down"}, {"fullscreen", "全屏", "F"},
	{"danmaku", "弹幕开关", "D"}, {"mini", "迷你小窗", "T"}, {"top", "窗口置顶", "P"},
	{"next", "下一集", "N"}, {"shot", "截图", "S"}, {"mute", "静音", "M"},
	{"search", "全局搜索", "CmdOrCtrl+K"}, {"open", "打开文件", "CmdOrCtrl+O"},
}

func (a *App) binding(k keyBinding) string {
	if custom, ok := a.State.Preferences.Keys[k.id]; ok {
		return custom
	}
	return k.value
}

func (a *App) settings(c *ui.Context) {
	ui.StackBox(c, func() {
		anchors := make(map[string]ui.ID, len(settingsPages))
		scroll := ui.Scroll(c, func() {
			a.observeBounds(".page", ui.Column(c, func() {
				a.pageHead(c, "设置", "所有设置只保存在本机", nil)
				ui.Row(c, func() {
					ui.Div(c, layout.W(190), layout.Shrink(0))
					ui.Column(c, func() {
						sections := settingsPages[:len(settingsPages)-1]
						if a.Settings == channelFiltersPage {
							sections = settingsPages[len(settingsPages)-1:]
						}
						for _, item := range sections {
							ui.Key(c, item.page, func() {
								section := a.measuredBox(c, ".stsec", layout.Margin(geom.Insets{Bottom: 30}))
								anchors[item.page] = section.ID()
								section.Body(func() {
									heading(c, tr(c, item.title), 15, a.p.text).LineHeight(21).
										Layout(layout.Margin(geom.Insets{Left: 4, Bottom: 10}))
									a.measuredBox(c, ".stcard", layout.PadVH(1, 19)).Radius(14).Border(1, a.p.line).Bg(a.p.panel).
										Body(func() { a.settingBody(c, item.page) })
								})
							})
						}
					}, layout.Fill(), layout.MaxW(780), layout.MinW(0))
				}, layout.Gap(28), layout.Padding(geom.Insets{Top: 14}))
			}, layout.Padding(geom.Insets{Top: 4, Left: pageInset, Right: pageInset, Bottom: 40})))
		}, fillBounds()).Always()
		_, offset := scroll.Offset()
		_, painted := scroll.PaintedOffset()
		scrolled := offset > 4
		if a.settingsScrolled != scrolled {
			a.settingsScrolled = scrolled
			c.Invalidate()
		}
		a.observeBounds(".stnav", ui.Column(c, func() {
			for _, item := range settingsPages {
				ui.Key(c, item.page, func() {
					b := ui.Div(c, layout.Dir(layout.Row), layout.H(36), layout.Middle(), layout.PadVH(0, 12), layout.Gap(10)).Radius(9)
					hit := buttonBox(b, tr(c, item.title))
					iconColor, color, weight := a.p.muted, a.p.muted, text.Regular
					if a.Settings == item.page {
						b.Bg(a.p.panel).Border(1, a.p.line)
						iconColor, color, weight = a.p.accent, a.p.text, text.Semibold
					} else if hit.Hovered || hit.FocusVisible {
						b.Bg(a.p.hover)
						color = a.p.text
					}
					b.Body(func() {
						ui.Icon(c, item.icon).Size(16).Color(iconColor)
						label(c, tr(c, item.title), 13, color).Weight(weight).NoWrap()
					})
					if hit.Clicked {
						a.Settings, a.settingsJump = item.page, item.page
					}
				})
			}
		}, layout.Abs(pageInset, max(8, 59-float32(offset)), layout.Unset, layout.Unset), layout.W(190), layout.Gap(2)))
		if a.settingsJump != "" {
			if target, ok := c.RectOf(anchors[a.settingsJump]); ok {
				top := scroll.Rect().Y + 2
				_, limit := scroll.MaxOffset()
				scroll.ScrollTo(0, min(limit, max(0, painted+float64(target.Y-top))))
				a.settingsJump = ""
				c.Invalidate()
			} else {
				c.Invalidate()
			}
		}
	}, layout.Fill())
}

func (a *App) row(c *ui.Context, title, desc string, control func()) {
	topPad := float32(12)
	first := slices.Contains([]string{"外观", "默认清晰度", "进入播放时显示弹幕", "自动加载同名字幕", "同时搜索的站点数", "海报与图片缓存"}, title)
	if !first {
		topPad++
	}
	b := a.measuredBox(c, ".srow", layout.Dir(layout.Row), layout.MinH(58), layout.Middle(),
		layout.Padding(geom.Insets{Top: topPad, Bottom: 12}), layout.Gap(20))
	if !first {
		b.Paint(func(l *paint.List, r geom.Rect) {
			l.Fill(geom.R(r.X, r.Y, r.W, 1), geom.Radii{}, a.p.line)
		})
	}
	b.Body(func() {
		ui.Column(c, func() {
			label(c, tr(c, title), 13.5, a.p.text).Weight(text.Medium).LineHeight(19)
			if desc != "" {
				label(c, tr(c, desc), 12, a.p.subtle).Lines(2).LineHeight(18.6)
			}
		}, layout.Grow(1), layout.MinW(0), layout.Gap(4))
		if control != nil {
			control()
		}
	})
}

func (a *App) option(key, fallback string) string {
	if v := a.State.Preferences.Options[key]; v != "" {
		return v
	}
	return fallback
}

func (a *App) SetOption(key, value string) {
	if !a.Update(func(s *store.State) { s.Preferences.Options[key] = value }) {
		return
	}
	if key == "追剧更新通知" && a.Actions.Follow != nil {
		a.Actions.Follow()
	}
	if (key == "更新渠道" || key == "自动下载更新") && a.Actions.CheckUpdate != nil {
		a.Actions.CheckUpdate(false)
	}
}

func (a *App) toggle(c *ui.Context, title, desc string, initial bool) {
	a.row(c, title, desc, func() {
		value := a.option(title, strconv.FormatBool(initial)) == "true"
		if a.toggleSwitch(c, title, &value, a.p.border) {
			a.SetOption(title, strconv.FormatBool(value))
		}
	})
}

func (a *App) choices(c *ui.Context, title, desc string, segmented bool, options ...string) {
	a.row(c, title, desc, func() {
		value := a.option(title, options[0])
		if segmented {
			a.segment(c, value, options, func(v string) { a.SetOption(title, v) })
			return
		}
		var width float32
		style := c.TextStyle(12.5, text.Regular)
		items := make([]ui.Option, 0, len(options))
		for _, option := range options {
			label := tr(c, option)
			items = append(items, ui.Option{Value: option, Label: label})
			width = max(width, text.Width(label, style))
		}
		if ui.Select(c, &value, items).A11yLabel(tr(c, title)).Width(float32(math.Ceil(float64(width))) + 44).Changed() {
			a.SetOption(title, value)
		}
	})
}

func (a *App) segment(c *ui.Context, value string, options []string, change func(string)) {
	ui.Div(c, layout.Dir(layout.Row), layout.Gap(3), layout.Pad(3)).Bg(a.p.field).Radius(9).Body(func() {
		for _, s := range options {
			b := ui.Div(c, layout.H(28), layout.Center(), layout.PadVH(0, 12)).Radius(7)
			col, weight := a.p.muted, text.Regular
			hit := buttonBox(b, tr(c, s))
			if s == value {
				bg := a.p.side
				if a.p.bg == hex(0x0c0d10) {
					bg = hex(0x2a2e38)
				}
				b.Bg(bg).Shadow([]paint.Shadow{{Y: 1, Blur: 3, Color: opacity(black, 64)}})
				col, weight = a.p.text, text.Semibold
			}
			b.Body(func() { label(c, tr(c, s), 12.5, col).Weight(weight).NoWrap() })
			if hit.Clicked {
				change(s)
				c.Invalidate()
			}
		}
	})
}

func (a *App) slider(c *ui.Context, key, desc, unit string, low, high, initial int) {
	a.row(c, key, desc, func() {
		n, _ := strconv.Atoi(a.option(key, strconv.Itoa(initial)))
		n = min(high, max(low, n))
		v := float64(n)
		ui.Row(c, func() {
			if ui.Slider(c, &v, float64(low), float64(high)).Layout(layout.W(180)).Changed() {
				a.SetOption(key, strconv.Itoa(int(v)))
			}
			label(c, fmt.Sprintf("%d%s", int(v), unit), 12, a.p.muted).Align(ui.AlignRight).Layout(layout.W(52))
		}, layout.Middle(), layout.Gap(10))
	})
}

func (a *App) settingBody(c *ui.Context, page string) {
	switch page {
	case "general":
		a.row(c, "外观", "深色更适合观影", func() {
			modes := []string{"跟随系统", "深色", "浅色"}
			names := map[string]string{"system": modes[0], "dark": modes[1], "light": modes[2]}
			a.segment(c, names[a.State.Preferences.Theme], modes, func(v string) {
				for key, name := range names {
					if name == v {
						a.Update(func(s *store.State) { s.Preferences.Theme = key })
					}
				}
				a.Refresh()
			})
		})
		a.row(c, "主题色", "按钮、进度条和选中状态的颜色", func() {
			ui.Row(c, func() {
				for _, name := range accents {
					p := colors(false, name)
					b := ui.Div(c, layout.Size(22, 22)).Radius(11).Paint(func(l *paint.List, r geom.Rect) {
						gradient(l, r, 11, p.accent, p.glow)
					})
					if name == a.State.Preferences.Accent {
						b.Shadow([]paint.Shadow{{Spread: 4, Color: p.accent}, {Spread: 2, Color: a.p.panel}})
					}
					if b.Clicked() {
						a.Update(func(s *store.State) { s.Preferences.Accent = name })
						a.Refresh()
						c.Invalidate()
					}
				}
			}, layout.Gap(12))
		})
		a.choices(c, "启动时打开", "", false, "精选首页", "上次离开的页面", "本地视频", "直播")
		a.row(c, "关闭主窗口时", "", func() {
			fallback := "退出应用"
			if a.Preview {
				fallback = "隐藏到托盘"
			}
			a.segment(c, a.option("关闭主窗口时", fallback), []string{"隐藏到托盘", "退出应用"}, func(value string) {
				a.SetOption("关闭主窗口时", value)
			})
		})
		a.settingsLogin(c)
		a.toggle(c, "追剧更新通知", "有新集时发系统通知，点击直接打开该剧", true)
		a.settingsLanguage(c)
	case "play":
		a.choices(c, "默认清晰度", "片源没有该清晰度时，自动选最接近的", false, "最高可用", "4K", "1080P", "720P")
		a.choices(c, "默认倍速", "", false, "1.0x", "1.25x", "1.5x", "2.0x")
		a.slider(c, "默认音量", "", "%", 0, 100, 80)
		a.toggle(c, "自动连播", "播完自动播放下一集", true)
		a.toggle(c, "跳过片头片尾", "新剧默认开启，每部剧可以在播放页单独设置时长", true)
		a.toggle(c, "记住播放进度", "再次打开时从上次的位置继续", true)
		a.toggle(c, "播放时阻止系统睡眠", "暂停或退出播放后恢复", true)
		a.choices(c, "硬件解码", "遇到花屏或黑屏时可以改为关闭", true, "自动", "开启", "关闭")
		a.choices(c, "起播超时", "超过这个时间仍没有画面，提示重试或换源", false, "30 秒", "15 秒", "60 秒", "不提示")
	case "dm":
		a.settingsPreview(c, true)
		a.toggle(c, "进入播放时显示弹幕", "", false)
		a.slider(c, "字号", "", "px", 14, 36, 22)
		a.slider(c, "不透明度", "", "%", 20, 100, 90)
		a.orderedSegment(c, "滚动速度", "", "标准", "慢", "标准", "快")
		a.orderedSegment(c, "显示区域", "", "半屏", "1/4 屏", "半屏", "3/4 屏", "全屏")
		a.orderedSegment(c, "密度", "", "适中", "稀疏", "适中", "密集")
		a.row(c, "屏蔽类型", "", func() {
			for _, kind := range []string{"顶部", "底部", "彩色", "重复刷屏"} {
				on := a.option("屏蔽"+kind, strconv.FormatBool(kind == "重复刷屏")) == "true"
				if a.chip(c, kind, on) {
					a.SetOption("屏蔽"+kind, strconv.FormatBool(!on))
					c.Invalidate()
				}
			}
		})
		a.keywords(c)
		a.toggle(c, "防挡字幕", "字幕所在区域不显示弹幕", true)
		serviceStatus := "公共服务尚未配置授权"
		if a.Preview {
			serviceStatus = "默认使用开源公共服务，服务方会收到片名和集数"
		}
		a.choices(c, "弹幕服务", serviceStatus, true, "公共服务", "自定义地址")
		if a.option("弹幕服务", "公共服务") == "自定义地址" {
			description := "返回 Bilibili XML。查询参数可使用 {title} 和 {episode}"
			if a.Preview {
				description = ""
			}
			a.optionInput(c, "弹幕服务地址", description, "https://…")
		}
	case "subt":
		a.settingsPreview(c, false)
		a.toggle(c, "自动加载同名字幕", "本地视频同目录下的 .srt / .ass 文件", true)
		onlineStatus := "在线字幕服务尚未配置授权"
		if a.Preview {
			onlineStatus = "没有字幕时按文件名在线搜索"
		}
		a.toggle(c, "在线匹配字幕", onlineStatus, false)
		a.choices(c, "首选语言", "", false, "简体中文", "中英双语", "繁體中文", "英文")
		a.slider(c, "字幕字号", "", "px", 16, 40, 24)
		a.choices(c, "样式", "", true, "描边", "阴影", "底框")
	case "net":
		a.slider(c, "同时搜索的站点数", "越大越快，但更占网络", " 个", 2, 16, 6)
		a.choices(c, "单站超时", "", false, "8 秒", "5 秒", "15 秒")
		a.toggle(c, "自动跳过失效站点", "", true)
		a.toggle(c, "合并同名影片", "多个来源的同一部影片显示为一项", true)
		a.orderedSegment(c, "网络代理", "", "系统代理", "不使用", "系统代理", "自定义")
		if a.option("网络代理", "系统代理") == "自定义" {
			a.optionInput(c, "代理地址", "", "http://…")
		}
		a.optionInput(c, "自定义 User-Agent", "部分片源需要，留空使用默认值", "Mozilla/5.0 …")
		if !a.Preview {
			a.row(c, "豆瓣榜单", "豆瓣数据服务尚未配置授权", func() {
				value := a.State.Preferences.Douban
				if a.toggleSwitch(c, "豆瓣榜单", &value, a.p.border) {
					a.Update(func(s *store.State) { s.Preferences.Douban = value })
				}
			})
		}
		a.row(c, "片源管理", "导入、切换和测速点播配置与直播列表", func() {
			if a.action(c, "打开片源管理", iconRight, false) {
				a.Navigate("sources")
				c.Invalidate()
			}
		})
	case channelFiltersPage:
		a.settingsFilters(c)
	case "keys":
		a.settingsKeys(c)
	case "store":
		if a.Preview {
			a.storagePreview(c)
		}
		a.row(c, "海报与图片缓存", "清除后浏览时会重新下载", func() {
			if a.action(c, "清除", nil, false) {
				clear(a.Posters)
				if a.Actions.ClearImages != nil {
					a.Actions.ClearImages()
				}
				a.Message("已清除图片缓存")
				c.Invalidate()
			}
		})
		if a.Preview {
			a.row(c, "播放缓存", "", func() { a.action(c, "清除", nil, false) })
		} else {
			a.row(c, "播放缓存", "清除当前串流的缓冲并重新打开", func() {
				if !a.action(c, "清除", nil, false) {
					return
				}
				if p := a.Player; a.engine() != nil && p != nil && p.opened && p.movie.Category != "本地" {
					a.reloadPlayback(p)
					a.Message("正在重新缓冲…")
				} else {
					a.Message("当前没有串流缓冲")
				}
				c.Invalidate()
			})
		}
		a.row(c, "观看历史", a.Format("共 %d 条记录", len(a.State.History)), func() {
			if a.action(c, "清空", nil, false) {
				a.openModal("history")
				c.Invalidate()
			}
		})
		a.row(c, "备份与恢复", "导出或恢复片源配置、历史、追剧和偏好", func() {
			if a.action(c, "导出", nil, false) && a.Actions.Backup != nil {
				a.Actions.Backup(false)
			}
			if a.action(c, "导入", nil, false) && a.Actions.Backup != nil {
				a.Actions.Backup(true)
			}
		})
		if a.Preview {
			a.row(c, "数据目录", "", func() {
				label(c, "~/Library/Application Support/Yingxia", 12, a.p.muted).FontFamily("Menlo, monospace").NoWrap()
				a.action(c, "打开", nil, false)
			})
		} else {
			a.row(c, "数据目录", a.DataDirectory, func() {
				if a.action(c, "打开", nil, false) && a.Actions.OpenData != nil {
					if err := a.Actions.OpenData(); err != nil {
						a.Message(err.Error())
					}
					c.Invalidate()
				}
			})
		}
	case "about":
		ui.Row(c, func() {
			a.mark(c, 64, 18)
			ui.Column(c, func() {
				label(c, tr(c, "影匣"), 20, a.p.text).LetterSpacing(2).LineHeight(28).Weight(text.Weight(800))
				version := "版本 0.1.0"
				if a.Preview {
					version += "（2026.12.03）· macOS · Apple 芯片"
				}
				label(c, version, 12, a.p.subtle).LineHeight(16.8)
				ui.Div(c, layout.Dir(layout.Row), layout.NoStretch(), layout.PadVH(3, 10), layout.Gap(6), layout.Middle(),
					layout.Margin(geom.Insets{Top: 5})).Radius(12).Bg(a.p.field).Body(func() {
					ui.Div(c, layout.Size(8, 8)).Radius(4).Paint(func(l *paint.List, r geom.Rect) {
						gradient(l, r, 4, hex(0xff6a3d), hex(0x8b7bff))
					})
					label(c, tr(c, "基于 Tango 构建 · 原生自绘界面"), 11.5, a.p.muted).LineHeight(16).NoWrap()
				})
			}, layout.Gap(4), layout.Fill())
			if a.Preview {
				ui.Column(c, func() {
					a.action(c, "检查更新", nil, true)
					label(c, tr(c, "上次检查：今天 09:12"), 12, a.p.subtle)
				}, layout.AlignItems(layout.AlignEnd), layout.Gap(8))
			}
		}, layout.Middle(), layout.Gap(18), layout.PadVH(21.6, 0))
		a.choices(c, "更新渠道", "", true, "正式版", "预览版")
		if a.Preview {
			a.toggle(c, "自动下载更新", "下载完成后，下次启动时安装", true)
		} else {
			a.toggle(c, "自动下载更新", "验签后下载适用于本机的更新包", true)
			a.row(c, "检查更新", a.UpdateStatus, func() {
				if a.styledAction(c, "检查更新", nil, ghostButton, false, a.UpdateBusy) && a.Actions.CheckUpdate != nil {
					a.Actions.CheckUpdate(true)
					c.Invalidate()
				}
			})
		}
		a.row(c, "开源许可", "界面框架 Tango 与图标库 Lucide", nil)
		a.row(c, "免责声明", "影匣是桌面播放器。片源由使用者提供，请只使用你有权访问的内容。", nil)
	}
}

func (a *App) UpdateChannel() string {
	if a.option("更新渠道", "正式版") == "预览版" {
		return "preview"
	}
	return "stable"
}

func (a *App) ShouldDownloadUpdates() bool {
	return a.option("自动下载更新", "true") == "true"
}

func (a *App) HideWhenClosed() bool {
	return a.option("关闭主窗口时", "退出应用") == "隐藏到托盘"
}

func (a *App) settingsLogin(c *ui.Context) {
	const label = "开机自动启动"
	if a.Preview || a.Actions.Login == nil {
		a.toggle(c, label, "", false)
		return
	}
	if a.loginStatus == nil {
		enabled, _ := a.Actions.LoginStatus()
		a.loginStatus = &enabled
	}
	a.row(c, label, "", func() {
		value := *a.loginStatus
		if !a.toggleSwitch(c, label, &value, a.p.border) {
			return
		}
		if err := a.Actions.Login(value); err != nil {
			a.Message(err.Error())
			return
		}
		*a.loginStatus = value
		a.SetOption(label, strconv.FormatBool(value))
		c.Invalidate()
	})
}

func (a *App) optionInput(c *ui.Context, key, desc, placeholder string) {
	a.row(c, key, desc, func() {
		value := a.option(key, "")
		if ui.Input(c, &value).Placeholder(tr(c, placeholder)).A11yLabel(tr(c, key)).Width(260).Changed() {
			a.SetOption(key, value)
		}
	})
}

func (a *App) orderedSegment(c *ui.Context, key, description, initial string, choices ...string) {
	a.row(c, key, description, func() {
		a.segment(c, a.option(key, initial), choices, func(value string) { a.SetOption(key, value) })
	})
}

func (a *App) keywords(c *ui.Context) {
	a.row(c, "关键词屏蔽", "包含这些词的弹幕不显示，回车添加", func() {
		ui.Row(c, func() {
			initial := ""
			if a.Preview {
				initial = "剧透,广告"
			}
			keywords := strings.FieldsFunc(a.option("关键词屏蔽", initial), func(r rune) bool { return r == ',' || r == '，' })
			for i, word := range keywords {
				if a.textButton(c, strings.TrimSpace(word), iconClose, 26, a.p.field, a.p.text) {
					a.SetOption("关键词屏蔽", strings.Join(slices.Delete(slices.Clone(keywords), i, i+1), ","))
					c.Invalidate()
				}
			}
			in := ui.Input(c, &a.keyword).Placeholder(tr(c, "+ 添加关键词")).A11yLabel(tr(c, "添加关键词")).Layout(layout.Size(110, 26))
			if in.Submitted() {
				if value := strings.TrimSpace(a.keyword); value != "" && !slices.Contains(keywords, value) {
					a.SetOption("关键词屏蔽", strings.Join(append(keywords, value), ","))
					a.keyword = ""
					c.Invalidate()
				}
			}
		}, layout.WrapItems(), layout.MaxW(380), layout.Gap(6))
	})
}

func (a *App) settingsPreview(c *ui.Context, dm bool) {
	height := float32(108)
	palette := []theme.Color{hex(0x21304a), hex(0x475a6a), hex(0x8a7a5a)}
	if dm {
		height = 118
		palette = []theme.Color{hex(0x1d2440), hex(0x3a2a4a), hex(0x6a3d4a)}
	}
	b := ui.Div(c, layout.Dir(layout.Stack), layout.H(height), layout.Margin(geom.Insets{Top: 16, Bottom: 4})).Radius(12).Clip()
	b.Paint(func(l *paint.List, r geom.Rect) {
		x, y := float32(math.Sin(160*math.Pi/180)), float32(-math.Cos(160*math.Pi/180))
		span := (absFloat(x)*r.W + absFloat(y)*r.H) / 2
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		l.LinearStops(r, geom.Rad(12), geom.Pt(cx-x*span, cy-y*span), geom.Pt(cx+x*span, cy+y*span),
			paint.Stop{Offset: 0, Color: palette[0]}, paint.Stop{Offset: .6, Color: palette[1]}, paint.Stop{Offset: 1, Color: palette[2]})
	})
	b.Body(func() {
		if dm {
			size, _ := strconv.Atoi(a.option("字号", "22"))
			value, _ := strconv.Atoi(a.option("不透明度", "90"))
			base := ui.State[time.Time](c, b.ID(), c.Now)
			elapsed := c.Now().Sub(*base).Seconds()
			for index, message := range []string{"前方高能！！", "这一帧可以当壁纸", "细节控狂喜", "名场面来了"} {
				offset := []float64{0, 2.3, 4.6, 5.6}[index]
				speed := math.Mod(elapsed+offset, 7) / 7
				width := max(float32(742), b.Rect().W)
				style := c.TextStyle(float32(size), text.Semibold)
				advance := text.Width(message, style)
				left := width - (advance+820)*float32(speed)
				label(c, message, float32(size), opacity(danmakuColors[index%3], uint8(min(100, max(0, value))*255/100))).
					Weight(text.Semibold).Shadows(danmakuShadows(black)...).NoWrap().
					Layout(layout.Abs(left, []float32{12, 46, 80, 28}[index], layout.Unset, layout.Unset))
			}
			label(c, tr(c, "实时预览"), 11, opacity(white, 128)).NoWrap().Layout(layout.Abs(layout.Unset, layout.Unset, 10, 8))
			if !a.Preview && !c.ReduceMotion() && a.Settings == "dm" {
				c.WakeAt(c.Now().Add(time.Second / 30))
			}
		} else {
			size, _ := strconv.Atoi(a.option("字幕字号", "24"))
			const caption = "二十年前，也是这样一个雪夜。"
			style := a.option("样式", "描边")
			if style == "底框" {
				ui.Div(c, layout.Abs(0, layout.Unset, 0, 16), layout.Middle()).Body(func() {
					ui.Div(c, layout.NoStretch(), layout.PadVH(2, 12)).Bg(opacity(black, 158)).Radius(5).Body(func() {
						label(c, caption, float32(size), white).Weight(text.Medium).LetterSpacing(1).NoWrap()
					})
				})
				return
			}
			sub := label(c, caption, float32(size), white).Weight(text.Medium).
				LetterSpacing(1).Align(ui.AlignCenter).Layout(layout.Abs(0, layout.Unset, 0, 16))
			switch style {
			case "描边":
				sub.Shadows(ui.TextShadow{Blur: 3, Color: black}, ui.TextShadow{Blur: 3, Color: black}, ui.TextShadow{Blur: 2, Color: black})
			case "阴影":
				sub.Shadows(ui.TextShadow{Y: 3, Blur: 12, Color: opacity(black, 242)})
			}
		}
	})
}

func absFloat(value float32) float32 { return max(value, -value) }

func (a *App) storagePreview(c *ui.Context) {
	ui.Div(c, layout.H(10), layout.Margin(geom.Insets{Top: 18, Bottom: 10})).Radius(5).Bg(a.p.field).
		Paint(func(l *paint.List, r geom.Rect) {
			l.Clip(r, geom.Rad(5))
			defer l.Pop()
			x := r.X
			for i, item := range []float32{.52, .15, .02} {
				l.Fill(geom.R(x, r.Y, r.W*item, r.H), geom.Radii{}, []theme.Color{a.p.accent, hex(0x3b82f6), hex(0x22c55e)}[i])
				x += r.W*item + 2
			}
		})
	ui.Row(c, func() {
		for i, info := range []string{"海报与图片 1.2 GB", "播放缓存 340 MB", "配置与历史 2.1 MB"} {
			ui.Row(c, func() {
				ui.Div(c, layout.Size(8, 8)).Radius(2).Bg([]theme.Color{a.p.accent, hex(0x3b82f6), hex(0x22c55e)}[i])
				label(c, info, 12, a.p.muted).NoWrap()
			}, layout.Gap(6), layout.Middle())
		}
	}, layout.Gap(18), layout.Margin(geom.Insets{Bottom: 5}))
}

func (a *App) settingsKeys(c *ui.Context) {
	type shortcutRow struct {
		title string
		keys  []keyBinding
	}
	rows := []shortcutRow{
		{bindings[0].label, bindings[0:1]}, {"快退 / 快进 10 秒", bindings[1:3]},
		{"音量加减", bindings[3:5]},
	}
	for _, binding := range bindings[5:] {
		rows = append(rows, shortcutRow{binding.label, []keyBinding{binding}})
	}
	ui.Column(c, func() {
		for start := 0; start < len(rows); start += 2 {
			ui.Row(c, func() {
				for _, item := range rows[start:min(start+2, len(rows))] {
					ui.Key(c, item.title, func() {
						row := ui.Div(c, layout.Dir(layout.Row), layout.Fill(), layout.H(46), layout.Middle(), layout.Gap(4))
						hover := row.Hovered()
						if start < len(rows)-2 {
							row.Paint(func(l *paint.List, r geom.Rect) {
								l.Fill(geom.R(r.X, r.Bottom()-1, r.W, 1), geom.Radii{}, a.p.line)
							})
						}
						row.Body(func() {
							label(c, tr(c, item.title), 13, a.p.text).Ellipsis()
							ui.Spacer(c)
							for _, binding := range item.keys {
								ui.Key(c, binding.id, func() { a.shortcutInput(c, binding) })
							}
							foreground := theme.Color{}
							if hover {
								foreground = a.p.accent
							}
							label(c, tr(c, "修改"), 11.5, foreground).NoWrap().
								Layout(layout.W(24), layout.Margin(geom.Insets{Left: 6}))
						})
					})
				}
			}, layout.Gap(28))
		}
	}, layout.Padding(geom.Insets{Top: 4, Bottom: 6}))
}

func (a *App) shortcutInput(c *ui.Context, binding keyBinding) {
	key := a.binding(binding)
	caps := ui.ShortcutKeys(key)
	style := c.TextStyle(c.Theme.FontSizeSM, text.Medium)
	const padding, gap, clearSize = 3, 4, 18
	width := float32(2 * padding)
	for i, cap := range caps {
		if i > 0 {
			width += gap
		}
		width += max(20, float32(math.Ceil(float64(text.Width(cap, style))))+8)
	}
	group := ui.Div(c, layout.Dir(layout.Row), layout.Middle(), layout.Shrink(0))
	hovered := group.Hovered()
	group.Body(func() {
		field := ui.Div(c, layout.Dir(layout.Stack), layout.Shrink(0)).Semantics(a11y.RoleTextbox, binding.label)
		field.A11y(func(n *a11y.Node) {
			n.Value = ui.ShortcutLabel(key)
			n.States |= a11y.Focusable | a11y.ReadOnly
			n.Actions |= a11y.Focus
			if key == "" {
				n.Placeholder = "未设置"
			}
		})
		var recorder *ui.HotkeyInputW
		var recorded string
		field.Body(func() {
			// Keep the recorder's value transient. The settings page owns the
			// displayed binding and the clear button, while Tango captures keys.
			ui.Div(c).A11yHidden().Body(func() {
				ui.ConfigProvider(c).Components(theme.Components{
					Input: theme.InputToken{
						Alias: theme.Alias{ColorBorder: theme.Transparent},
						Bg:    theme.Transparent, HoverBg: theme.Transparent, ActiveBg: a.p.panel,
						HoverBorderColor: theme.Transparent, ActiveBorderColor: a.p.accent,
					},
				}).Body(func() {
					placeholder := " "
					if key == "" {
						placeholder = "—"
					}
					recorder = ui.HotkeyInput(c, &recorded).Size(ui.Small).Width(max(26, width)).AllowBare(true).Placeholder(placeholder)
				})
			})
			// Build inside the hidden subtree above before adding the keycaps.
			if !recorder.Recording() {
				ui.Row(c, func() {
					for _, cap := range caps {
						ui.Kbd(c, cap).A11yHidden()
					}
				}, layout.Abs(padding, 0, layout.Unset, 0), layout.Middle(), layout.Gap(gap))
			}
		})
		id := recorder.ID()
		if action, _, ok := c.A11yAction(field.ID()); ok && action == a11y.Focus {
			c.SetFocus(id)
		}
		if recorder.Changed() {
			a.setShortcut(binding, recorded)
		} else if c.WindowFocused() && key != "" {
			for _, event := range c.EventsFor(id) {
				if k, ok := event.(input.KeyEvent); ok && k.Down && k.Mods == 0 && (k.Key == input.KeyBackspace || k.Key == input.KeyDelete) {
					a.setShortcut(binding, "")
					c.Invalidate()
					break
				}
			}
		}
		clear := ui.Div(c, layout.Size(clearSize, clearSize), layout.Shrink(0), layout.Center()).Radius(4)
		focused := c.WindowFocused() && (c.Focused() == id || c.Focused() == clear.ID())
		if key != "" && (hovered || focused) {
			hit := buttonBox(clear, tr(c, "清除快捷键（")+binding.label+"）")
			if hit.FocusVisible {
				clear.Border(1, a.p.accent)
			}
			clear.Body(func() { ui.Icon(c, icon.CloseFilled).Size(12).Color(a.p.subtle) })
			if hit.Clicked {
				a.setShortcut(binding, "")
				c.SetFocus(id)
			}
		}
	})
}

func (a *App) setShortcut(binding keyBinding, key string) {
	if a.binding(binding) == key {
		return
	}
	if a.Update(func(s *store.State) { s.Preferences.Keys[binding.id] = key }) && a.Actions.Keys != nil {
		a.Actions.Keys()
	}
}

func (a *App) Bindings() map[string]string {
	result := make(map[string]string, len(bindings))
	for _, k := range bindings {
		result[k.id] = a.binding(k)
	}
	return result
}
