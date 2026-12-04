package appui

import (
	"fmt"
	"strconv"

	"yingxia/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/icon/lucide"
	"github.com/tangoui/tango/ui/layout"
)

var settingsPages = []navItem{
	{"general", "通用", lucide.Settings}, {"play", "播放", lucide.Play}, {"dm", "弹幕", lucide.Flame},
	{"subt", "字幕", lucide.Captions}, {"net", "片源与网络", lucide.Database},
	{"keys", "快捷键", lucide.Keyboard}, {"store", "存储与数据", lucide.Folder}, {"about", "关于", lucide.Info},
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
	if custom := a.State.Preferences.Keys[k.id]; custom != "" {
		return custom
	}
	return k.value
}

func (a *App) settings(c *ui.Context) {
	a.pageHead(c, "设置", "所有设置只保存在本机", nil)
	ui.Row(c, func() {
		ui.Column(c, func() {
			for _, item := range settingsPages {
				b := ui.Div(c, layout.Dir(layout.Row), layout.H(36), layout.Middle(), layout.PadVH(0, 12), layout.Gap(10)).Radius(9)
				col := a.p.muted
				if a.Settings == item.page {
					b.Bg(a.p.panel).Border(1, a.p.line)
					col = a.p.accent
				}
				b.Body(func() { ui.Icon(c, item.icon).Size(16).Color(col); label(c, item.title, 13, a.p.text) })
				if b.Clicked() {
					a.Settings = item.page
					c.Invalidate()
				}
			}
		}, layout.W(190), layout.Shrink(0), layout.Gap(2))
		ui.Column(c, func() {
			title := "通用"
			for _, item := range settingsPages {
				if item.page == a.Settings {
					title = item.title
				}
			}
			heading(c, title, 15, a.p.text).Layout(layout.Margin(geom.Insets{Left: 4, Bottom: 10}))
			ui.Div(c, layout.PadVH(0, 18)).Radius(14).Border(1, a.p.line).Bg(a.p.panel).Body(func() { a.settingBody(c) })
		}, layout.Fill(), layout.MaxW(780))
	}, layout.Gap(28), layout.AlignItems(layout.AlignStart), layout.Padding(geom.Insets{Top: 14}))
}

func (a *App) row(c *ui.Context, title, desc string, control func()) {
	ui.Div(c, layout.H(1)).Bg(a.p.line)
	ui.Row(c, func() {
		ui.Column(c, func() {
			label(c, title, 13.5, a.p.text)
			if desc != "" {
				label(c, desc, 12, a.p.subtle).Lines(2)
			}
		}, layout.Fill(), layout.Gap(4))
		if control != nil {
			control()
		}
	}, layout.MinH(58), layout.Middle(), layout.PadVH(12, 0), layout.Gap(20))
}

func (a *App) option(key, fallback string) string {
	if v := a.State.Preferences.Options[key]; v != "" {
		return v
	}
	return fallback
}

func (a *App) SetOption(key, value string) {
	a.Update(func(s *store.State) { s.Preferences.Options[key] = value })
}

func (a *App) toggle(c *ui.Context, title, desc string, initial bool) {
	a.row(c, title, desc, func() {
		value := a.option(title, strconv.FormatBool(initial)) == "true"
		if ui.Switch(c, &value).Width(30).Changed() {
			a.SetOption(title, strconv.FormatBool(value))
		}
	})
}

func (a *App) choices(c *ui.Context, title, desc string, segmented bool, options ...string) {
	a.row(c, title, desc, func() {
		value := a.option(title, options[0])
		if segmented {
			a.segment(c, value, options, func(v string) { a.SetOption(title, v) })
		} else if ui.Select(c, &value, ui.Opts(options...)).Width(142).Changed() {
			a.SetOption(title, value)
		}
	})
}

func (a *App) segment(c *ui.Context, value string, options []string, change func(string)) {
	ui.Div(c, layout.Dir(layout.Row), layout.Gap(3), layout.Pad(3)).Bg(a.p.field).Radius(9).Body(func() {
		for _, s := range options {
			b := ui.Div(c, layout.H(28), layout.Center(), layout.PadVH(0, 12)).Radius(7)
			col := a.p.muted
			if s == value {
				b.Bg(a.p.side)
				col = a.p.text
			}
			b.Body(func() { label(c, s, 12.5, col).NoWrap() })
			if b.Clicked() {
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
		if ui.Slider(c, &v, float64(low), float64(high)).Layout(layout.W(180)).Changed() {
			a.SetOption(key, strconv.Itoa(int(v)))
		}
		label(c, fmt.Sprintf("%d%s", int(v), unit), 12, a.p.muted).Layout(layout.W(52))
	})
}

func (a *App) settingBody(c *ui.Context) {
	switch a.Settings {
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
					b := ui.Div(c, layout.Size(22, 22)).Radius(11).Bg(p.accent)
					if name == a.State.Preferences.Accent {
						b.Border(2, a.p.text)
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
		a.choices(c, "关闭主窗口时", "", true, "退出应用", "隐藏到托盘")
		a.toggle(c, "开机自动启动", "", false)
		a.toggle(c, "追剧更新通知", "有新集时发系统通知", true)
		a.choices(c, "语言", "", false, "简体中文", "繁體中文", "English")
	case "play":
		a.choices(c, "默认清晰度", "按片源提供的清晰度选择", false, "最高可用", "4K", "1080P", "720P")
		a.choices(c, "默认倍速", "", false, "1.0x", "1.25x", "1.5x", "2.0x")
		a.slider(c, "默认音量", "", "%", 0, 100, 80)
		a.toggle(c, "自动连播", "播完自动播放下一集", true)
		a.toggle(c, "跳过片头片尾", "可在播放页设置每部剧的时长", true)
		a.toggle(c, "记住播放进度", "从上次的位置继续", true)
		a.toggle(c, "播放时阻止系统睡眠", "暂停或退出播放后恢复", true)
		a.choices(c, "硬件解码", "", true, "自动", "开启", "关闭")
		a.choices(c, "起播超时", "超时后提示重试或换源", false, "30 秒", "15 秒", "60 秒", "不提示")
	case "dm":
		a.settingsPreview(c, true)
		a.toggle(c, "进入播放时显示弹幕", "", false)
		a.slider(c, "字号", "弹幕字号", "px", 14, 36, 22)
		a.slider(c, "不透明度", "", "%", 20, 100, 90)
		a.choices(c, "滚动速度", "", true, "标准", "慢", "快")
		a.choices(c, "显示区域", "", true, "半屏", "1/4 屏", "3/4 屏", "全屏")
		a.choices(c, "密度", "", true, "适中", "稀疏", "密集")
		a.row(c, "屏蔽类型", "", func() {
			for _, kind := range []string{"顶部", "底部", "彩色", "重复刷屏"} {
				on := a.option("屏蔽"+kind, strconv.FormatBool(kind == "重复刷屏")) == "true"
				if a.chip(c, kind, on) {
					a.SetOption("屏蔽"+kind, strconv.FormatBool(!on))
					c.Invalidate()
				}
			}
		})
		a.optionInput(c, "关键词屏蔽", "使用逗号分隔", "添加关键词")
		a.toggle(c, "防挡字幕", "字幕所在区域不显示弹幕", true)
		a.choices(c, "弹幕服务", "", true, "公共服务", "自定义地址")
		if a.option("弹幕服务", "公共服务") == "自定义地址" {
			a.optionInput(c, "弹幕服务地址", "", "https://…")
		}
	case "subt":
		a.settingsPreview(c, false)
		a.toggle(c, "自动加载同名字幕", "本地视频同目录下的 .srt / .ass 文件", true)
		a.toggle(c, "在线匹配字幕", "按文件名在线搜索", false)
		a.choices(c, "首选语言", "", false, "简体中文", "中英双语", "繁體中文", "英文")
		a.slider(c, "字幕字号", "", "px", 16, 40, 24)
		a.choices(c, "样式", "", true, "描边", "阴影", "底框")
	case "net":
		a.slider(c, "同时搜索的站点数", "越大越快，但更占网络", " 个", 2, 16, 6)
		a.choices(c, "单站超时", "", false, "8 秒", "5 秒", "15 秒")
		a.toggle(c, "自动跳过失效站点", "", true)
		a.toggle(c, "合并同名影片", "多个来源的同一部影片显示为一项", true)
		a.choices(c, "网络代理", "", true, "系统代理", "不使用", "自定义")
		if a.option("网络代理", "系统代理") == "自定义" {
			a.optionInput(c, "代理地址", "", "http://…")
		}
		a.optionInput(c, "自定义 User-Agent", "部分片源需要，留空使用默认值", "Mozilla/5.0 …")
		a.row(c, "豆瓣榜单", "后续版本提供", func() {
			value := a.State.Preferences.Douban
			if ui.Switch(c, &value).Width(30).Changed() {
				a.Update(func(s *store.State) { s.Preferences.Douban = value })
			}
		})
		a.row(c, "片源管理", "导入、切换和测速点播配置与直播列表", func() {
			if a.action(c, "打开片源管理", lucide.ChevronRight, false) {
				a.Navigate("sources")
				c.Invalidate()
			}
		})
	case "keys":
		a.settingsKeys(c)
	case "store":
		a.row(c, "海报与图片缓存", "重新浏览时会重新载入", func() {
			if a.action(c, "清除", nil, false) {
				clear(a.Posters)
				if a.Actions.ClearImages != nil {
					a.Actions.ClearImages()
				}
				a.Message("已清除图片缓存")
				c.Invalidate()
			}
		})
		a.row(c, "观看历史", fmt.Sprintf("共 %d 条记录", len(a.State.History)), func() {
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
	case "about":
		ui.Row(c, func() {
			a.mark(c, 64, 18)
			ui.Column(c, func() {
				heading(c, "影匣", 20, a.p.text)
				label(c, "版本 0.1.0", 12, a.p.subtle)
				a.pill(c, "基于 Tango 构建 · 原生自绘界面", false)
			}, layout.Gap(4))
		}, layout.Middle(), layout.Gap(18), layout.PadVH(22, 0))
		a.choices(c, "更新渠道", "", true, "正式版", "预览版")
		a.toggle(c, "自动下载更新", "", true)
		a.row(c, "开源许可", "界面框架 Tango 与图标库 Lucide", nil)
		a.row(c, "免责声明", "影匣是桌面播放器。片源由使用者提供，请只使用你有权访问的内容。", nil)
	}
}

func (a *App) optionInput(c *ui.Context, key, desc, placeholder string) {
	a.row(c, key, desc, func() {
		value := a.option(key, "")
		if ui.Input(c, &value).Placeholder(placeholder).A11yLabel(key).Width(260).Changed() {
			a.SetOption(key, value)
		}
	})
}

func (a *App) settingsPreview(c *ui.Context, dm bool) {
	bg := hex(0x21304a)
	title := "二十年前，也是这样一个雪夜。"
	height := float32(108)
	if dm {
		bg = hex(0x101b27)
		title = "前方高能！！          这一帧可以当壁纸"
		height = 124
	}
	ui.Div(c, layout.H(height), layout.Center(), layout.Margin(geom.Insets{Top: 16, Bottom: 4})).Bg(bg).Radius(12).Body(func() {
		heading(c, title, 22, white)
	})
}

func (a *App) settingsKeys(c *ui.Context) {
	for start := 0; start < len(bindings); start += 2 {
		ui.Row(c, func() {
			for _, k := range bindings[start:min(start+2, len(bindings))] {
				ui.Row(c, func() {
					label(c, k.label, 13, a.p.text).Ellipsis()
					ui.Spacer(c)
					key := a.binding(k)
					if ui.HotkeyInput(c, &key).Width(128).AllowBare(true).A11yLabel(k.label).Changed() {
						a.Update(func(s *store.State) { s.Preferences.Keys[k.id] = key })
						if a.Actions.Keys != nil {
							a.Actions.Keys()
						}
					}
				}, layout.Fill(), layout.H(46), layout.Middle(), layout.Gap(8))
			}
		}, layout.Gap(28))
	}
}

func (a *App) Bindings() map[string]string {
	result := make(map[string]string, len(bindings))
	for _, k := range bindings {
		result[k.id] = a.binding(k)
	}
	return result
}
