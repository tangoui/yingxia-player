package appui

import (
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/media"
	"github.com/tangoui/yingxia-player/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/icon"
	"github.com/tangoui/tango/ui/icon/lucide"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/paint"
	"github.com/tangoui/tango/ui/text"
	"github.com/tangoui/tango/ui/theme"
)

const (
	searchPanelWidth  = 640
	notificationWidth = 368
	notificationRight = 120
	notificationTop   = 54
)

func (a *App) notificationInset(c *ui.Context) float32 {
	if !a.DesktopCaption {
		return notificationRight
	}
	tokens := c.ThemeFor(theme.CompTitleBar).Components.TitleBar
	return notificationRight + 3*tokens.ControlWidth + tokens.Gap - pageInset
}

func (a *App) closedOverlayFrames(c *ui.Context) {
	if !a.SearchOpen {
		width := min(float32(searchPanelWidth), c.Size().W-36)
		left := sideWidth + (c.Size().W-sideWidth-width)/2
		a.measuredBox(c, ".sbox", layout.Abs(left, 62, layout.Unset, layout.Unset), layout.Size(width, 92)).
			Scale(.98).Opacity(0)
	}
	if !a.Notifications {
		a.measuredBox(c, ".ntf", layout.Abs(layout.Unset, notificationTop-6, a.notificationInset(c), layout.Unset),
			layout.Size(notificationWidth, 2)).Opacity(0)
	}
}

func (a *App) overlay(c *ui.Context, width float32, top bool, close func(), content func()) {
	layer := ui.Overlay(c, ui.OverlayOptions{Place: ui.ScreenFill}, func() {
		left := float32(0)
		if top {
			left = sideWidth
		}
		bounds := layout.Abs(left, 0, 0, 0)
		b := ui.Div(c, bounds)
		motion := c.AnimFrom(b.ID(), "veil", 0, 1, veilTransition)
		b.Paint(func(l *paint.List, r geom.Rect) {
			l.BackdropBlur(r, geom.Radii{}, 6*motion)
			l.Fill(r, geom.Radii{}, opacity(veil, uint8(140*motion)))
		})
		if b.Clicked() {
			close()
			c.Invalidate()
		}
		place := layout.Center()
		if top {
			place = layout.JustifyContent(layout.JustifyStart)
		}
		ui.Column(c, func() {
			selector := ".mdbox"
			if top {
				selector = ".sbox"
			}
			panel := a.measuredBox(c, selector, layout.W(min(c.Size().W-36, width)), layout.Shrink(0)).Bg(a.p.panel).Radius(18).Border(1, a.p.border).
				Shadow([]paint.Shadow{{Y: 30, Blur: 80, Color: opacity(black, 130)}})
			panel.Interact(0)
			motion := c.AnimFrom(panel.ID(), "open", 0, 1, overlayTransition)
			y := 8 * (1 - motion)
			if top {
				y = -y
			}
			panel.Transform(geom.Translate(0, y)).Body(func() {
				wrapper := ui.Div(c)
				wrapper.Scale(.98 + .02*motion).Body(content)
			})
		}, bounds, place, layout.Middle(), layout.Padding(geom.Insets{Top: map[bool]float32{true: 70}[top]}))
	}, layout.Dir(layout.Stack))
	if c.EscapeAt(layer.ID()) {
		close()
		c.Invalidate()
	}
}

func (a *App) modal(c *ui.Context) {
	a.overlay(c, 520, false, a.closeModal, func() {
		ui.Column(c, func() {
			switch a.Modal {
			case "import":
				a.importDialog(c)
			case "link":
				a.linkDialog(c)
			case "history", "remove":
				a.confirmDialog(c)
			}
		}, layout.PadVH(23, 25))
	})
}

func (a *App) dialogHeading(c *ui.Context, ic *icon.Icon, title, subtitle string) {
	margin := float32(18)
	if a.Modal == "link" {
		margin = 16
	}
	ui.Row(c, func() {
		ui.Div(c, layout.Size(40, 40), layout.Center()).Radius(12).Bg(opacity(a.p.accent, 38)).Body(func() { ui.Icon(c, ic).Size(20).Color(a.p.accent) })
		ui.Column(c, func() { heading(c, tr(c, title), 17, a.p.text); label(c, tr(c, subtitle), 12, a.p.subtle) }, layout.Fill(), layout.Gap(3))
		if a.iconButton(c, iconClose, "关闭", 34, a.p.muted) {
			a.closeModal()
			c.Invalidate()
		}
	}, layout.Middle(), layout.Gap(12), layout.Padding(geom.Insets{Bottom: margin}))
}

func (a *App) field(c *ui.Context, name, placeholder string, value *string, focus bool) (submitted bool) {
	ui.Column(c, func() {
		label(c, tr(c, name), 12, a.p.muted)
		in := ui.Input(c, value).Placeholder(tr(c, placeholder)).A11yLabel(tr(c, name)).Layout(layout.H(40))
		if focus && a.focusDialog {
			in.Focus()
			a.focusDialog = false
		}
		submitted = in.Submitted()
	}, layout.Gap(7), layout.Padding(geom.Insets{Bottom: 14}))
	return
}

func (a *App) importDialog(c *ui.Context) {
	a.dialogHeading(c, iconDatabase, "导入片源", "配置只保存在本机，影匣不内置任何片源")
	current := "点播配置"
	if a.ImportKind == "live" {
		current = "直播列表"
	}
	a.importTabs(c, current)
	if !a.ImportBusy && !a.ImportDone {
		key, placeholder := "配置地址（TVBox 单仓或多仓 JSON）", "https://…/config.json"
		if a.ImportKind == "live" {
			key, placeholder = "频道列表地址（M3U / TXT）", "https://…/live.m3u"
		}
		submitted := a.field(c, key, placeholder, &a.Address, true)
		nameHint := "例如：我的点播配置"
		if a.ImportKind == "live" {
			nameHint = "例如：家庭 IPTV"
		}
		a.field(c, "名称（可选）", nameHint, &a.SourceName, false)
		if submitted {
			a.importStart(c)
		}
	}
	if a.ImportBusy || a.ImportDone {
		a.importProgress(c)
	}
	if a.ImportStatus != "" && (!a.Preview || !a.ImportBusy && !a.ImportDone) {
		label(c, a.ImportStatus, 12, a.p.muted).Lines(3)
	}
	ui.Row(c, func() {
		ui.Row(c, func() {
			label(c, tr(c, "也可以"), 12, a.p.subtle).NoWrap()
			link := ui.Link(c, tr(c, "选择本地文件"))
			link.Size(12).Color(a.p.accent)
			if link.Clicked() && !a.ImportBusy && !a.ImportDone {
				a.choose("config")
			}
		}, layout.Gap(4), layout.Middle())
		ui.Spacer(c)
		if a.action(c, "取消", nil, false) {
			a.closeModal()
			c.Invalidate()
		}
		switch {
		case a.ImportDone:
			if a.action(c, "完成", nil, true) {
				a.closeModal()
				a.Navigate("sources")
				c.Invalidate()
			}
		case a.ImportBusy:
			a.styledAction(c, "导入中…", nil, primaryButton, false, true)
		default:
			if a.action(c, "导入", nil, true) {
				a.importStart(c)
			}
		}
	}, layout.Middle(), layout.Gap(10), layout.Padding(geom.Insets{Top: 10}))
}

func (a *App) importTabs(c *ui.Context, current string) {
	ui.Div(c, layout.Dir(layout.Row), layout.Gap(4), layout.Pad(3), layout.Margin(geom.Insets{Bottom: 18})).Radius(10).Bg(a.p.field).Body(func() {
		for _, title := range []string{"点播配置", "直播列表"} {
			b := ui.Div(c, layout.H(30), layout.Fill(), layout.Center()).Radius(8)
			color, weight := a.p.muted, text.Regular
			if title == current {
				background := a.p.side
				if a.p.bg == hex(0x0c0d10) {
					background = hex(0x2a2e38)
				}
				b.Bg(background).Shadow([]paint.Shadow{{Y: 1, Blur: 3, Color: opacity(black, 51)}})
				color, weight = a.p.text, text.Semibold
			}
			hit := buttonBox(b, tr(c, title))
			b.Body(func() { label(c, tr(c, title), 12.5, color).Weight(weight).NoWrap() })
			if hit.Clicked && !a.ImportBusy && !a.ImportDone {
				a.ImportKind = "vod"
				if title == "直播列表" {
					a.ImportKind = "live"
				}
				a.Address, a.ImportStatus, a.focusDialog = "", "", true
				c.Invalidate()
			}
		}
	})
}

func (a *App) importProgress(c *ui.Context) {
	steps := [][2]string{{"下载配置文件", "86 KB"}, {"解析站点", "38 个站点"}, {"并发测速", "32 / 38 可用"}, {"汇集首页推荐", "完成"}}
	if a.ImportKind == "live" {
		steps = [][2]string{{"下载频道列表", "1.2 MB"}, {"解析分组与频道", "126 个频道"}, {"检测频道可用性", "120 / 126 可用"}, {"匹配节目单", "XMLTV 已匹配"}}
	}
	ui.Column(c, func() {
		for index, step := range steps {
			ui.Row(c, func() {
				icon := ui.Div(c, layout.Size(22, 22), layout.Center()).Radius(11).Border(2, a.p.border)
				color := a.p.subtle
				switch {
				case a.ImportDone:
					color = a.p.text
					icon.Bg(hex(0x2fbf86)).Border(2, hex(0x2fbf86)).
						Body(func() { ui.Icon(c, iconCheck).Size(13).Color(white) })
				case index == 0:
					color = a.p.text
					icon.Body(func() { ui.Icon(c, lucide.LoaderCircle).Size(20).Color(a.p.accent) })
				}
				label(c, step[0], 13, color).NoWrap()
				ui.Spacer(c)
				if a.ImportDone && a.Preview {
					label(c, step[1], 12, a.p.subtle).NoWrap()
				}
			}, layout.H(22), layout.Gap(12), layout.Middle())
		}
	}, layout.Gap(14), layout.Padding(geom.Insets{Top: 6, Bottom: 4}))
}

func (a *App) importStart(c *ui.Context) {
	if strings.TrimSpace(a.Address) == "" {
		a.ImportStatus = "请输入配置地址"
		a.focusDialog = true
		c.Invalidate()
		return
	}
	if a.Actions.Import != nil {
		a.Actions.Import(a.ImportKind, a.Address, a.SourceName)
	}
	c.Invalidate()
}

func detectLink(raw string) (string, *url.URL) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https" {
		return "", nil
	}
	host := strings.ToLower(u.Hostname())
	switch {
	case host == "alipan.com" || strings.HasSuffix(host, ".alipan.com") || host == "aliyundrive.com" || strings.HasSuffix(host, ".aliyundrive.com"):
		return "阿里云盘分享", u
	case host == "pan.quark.cn":
		return "夸克网盘分享", u
	case host == "pan.baidu.com":
		return "百度网盘分享", u
	case host == "drive.uc.cn":
		return "UC 网盘分享", u
	}
	if strings.EqualFold(path.Ext(u.Path), ".m3u8") {
		return "HLS 视频流", u
	}
	switch media.FileKind(u.Path) {
	case media.Audio:
		return "音频直链", u
	case media.Video:
		return "视频直链", u
	default:
		return "网页地址", u
	}
}

func (a *App) linkDialog(c *ui.Context) {
	a.dialogHeading(c, iconLink, "打开链接", "视频直链、m3u8，或网盘分享链接")
	submitted := false
	field := a.measuredBox(c, ".fld", layout.Margin(geom.Insets{Bottom: 14}))
	var kind string
	var address *url.URL
	field.Body(func() {
		ui.Column(c, func() {
			label(c, tr(c, "链接"), 12, a.p.muted).LineHeight(17)
			in := ui.Input(c, &a.Link).Placeholder(tr(c, "粘贴链接，例如 https://…/index.m3u8")).A11yLabel(tr(c, "链接")).Size(ui.Large)
			if a.focusDialog {
				in.Focus()
				a.focusDialog = false
			}
			submitted = in.Submitted()
		}, layout.Gap(7))
		kind, address = detectLink(a.Link)
		message := "等待粘贴链接"
		if kind != "" {
			message = a.Format("识别为：%s", tr(c, kind))
		} else if a.Link != "" {
			message = "请输入有效的 HTTP 或 HTTPS 链接"
		}
		color, background, ic := a.p.subtle, a.p.field, iconInfo
		if kind != "" {
			color, background, ic = hex(0x2fbf86), opacity(hex(0x2fbf86), 38), iconCheck
		}
		ui.Div(c, layout.Dir(layout.Row), layout.NoStretch(), layout.PadVH(3, 10), layout.Middle(), layout.Gap(6),
			layout.Margin(geom.Insets{Top: 9}), layout.H(23)).Radius(12).Bg(background).Body(func() {
			ui.Icon(c, ic).Size(14).Color(color)
			label(c, tr(c, message), 12, color).LineHeight(17).NoWrap()
		})
	})
	advanced := ui.Div(c, layout.Dir(layout.Row), layout.NoStretch(), layout.H(18), layout.Middle(), layout.Gap(4),
		layout.Margin(geom.Insets{Bottom: 11}))
	hit := buttonBox(advanced, tr(c, "高级：自定义请求头"))
	advanced.Body(func() {
		icon := iconRight
		if a.Advanced {
			icon = lucide.ChevronDown
		}
		ui.Icon(c, icon).Size(14).Color(a.p.muted)
		label(c, tr(c, "高级：自定义请求头"), 12, a.p.muted).NoWrap()
	})
	if hit.Clicked {
		a.Advanced = !a.Advanced
		c.Invalidate()
	}
	if a.Advanced {
		ui.Gap(c, 10)
		a.field(c, "Referer", "可选", &a.Referer, false)
		a.field(c, "User-Agent", "可选", &a.UserAgent, false)
	}
	play := func() {
		if address == nil {
			a.focusDialog = true
			c.Invalidate()
			return
		}
		if strings.HasSuffix(kind, "网盘分享") {
			a.Message("网盘分享将在后续版本提供")
			c.Invalidate()
			return
		}
		m := Movie{Key: "link:" + address.String(), Title: address.Host, Routes: []Route{{Name: "直链", Episodes: []Episode{{Name: "正片", Address: address.String()}}}}}
		if name := path.Base(address.Path); name != "." && name != "/" {
			m.Title = name
		}
		a.OpenMovie(m)
		a.Player.headers = map[string]string{}
		if a.Referer != "" {
			a.Player.headers["Referer"] = a.Referer
		}
		if a.UserAgent != "" {
			a.Player.headers["User-Agent"] = a.UserAgent
		}
		a.closeModal()
		c.Invalidate()
	}
	if submitted {
		play()
	}
	ui.Row(c, func() {
		ui.Spacer(c)
		if a.action(c, "取消", nil, false) {
			a.closeModal()
			c.Invalidate()
		}
		if a.action(c, "播放", iconPlay, true) {
			play()
		}
	}, layout.Gap(10), layout.Padding(geom.Insets{Top: 22}))
}

func (a *App) confirmDialog(c *ui.Context) {
	title, subtitle := "清空观看历史", "此操作会删除本机的观看记录。"
	if a.Modal == "remove" {
		title, subtitle = "移除片源", a.Format("移除 %s 的配置。", a.SourceName)
	}
	a.dialogHeading(c, lucide.Trash2, title, subtitle)
	ui.Row(c, func() {
		ui.Spacer(c)
		if a.action(c, "取消", nil, false) {
			a.closeModal()
			c.Invalidate()
		}
		if a.action(c, "确认", nil, true) {
			if a.Modal == "remove" {
				id := a.Address
				if a.Update(func(s *store.State) {
					s.Sources = slices.DeleteFunc(s.Sources, func(src store.Source) bool { return src.ID == id })
				}) && a.Actions.Reload != nil {
					a.Actions.Reload()
				}
			} else {
				a.Update(func(s *store.State) { s.History = nil })
			}
			a.closeModal()
			c.Invalidate()
		}
	}, layout.Gap(10), layout.Padding(geom.Insets{Top: 22}))
}

func (a *App) searchOverlay(c *ui.Context) {
	a.overlay(c, searchPanelWidth, true, a.closeSearch, func() {
		ui.Row(c, func() {
			ui.Icon(c, iconSearch).Size(20).Color(a.p.subtle)
			ui.ConfigProvider(c).Components(theme.Components{Input: theme.InputToken{
				PaddingInline: 1, InputFontSize: 17,
			}}).Body(func() {
				in := ui.Input(c, &a.Query).Borderless().Placeholder(tr(c, "搜索片名、演员，跨所有片源")).
					A11yLabel("搜索").Layout(layout.Grow(1), layout.MinW(0), layout.H(24))
				if a.focusSearch {
					in.Focus()
					a.focusSearch = false
				}
				if in.Changed() && !a.Preview {
					if a.Actions.CancelSearch != nil {
						a.Actions.CancelSearch()
					}
					a.searchAt = c.Now().Add(240 * time.Millisecond)
				}
				if in.Submitted() {
					a.runSearch(a.Query)
					c.Invalidate()
				}
			})
			a.keyCap(c, "ESC")
		}, layout.H(58), layout.Middle(), layout.Gap(10), layout.PadVH(0, 19))
		ui.Div(c, layout.H(1)).Bg(a.p.line)
		ui.Scroll(c, func() {
			ui.Column(c, func() {
				q := strings.TrimSpace(a.Query)
				if !a.searchAt.IsZero() {
					if c.Now().Before(a.searchAt) {
						c.WakeAt(a.searchAt)
					} else {
						a.searchAt = time.Time{}
						if q != "" && a.Actions.Search != nil {
							a.Actions.Search(q)
						}
					}
				}
				if q == "" {
					a.searchSuggestions(c)
					return
				}
				result := a.matches(q)
				if !a.Preview && a.QueryDone == q {
					result = a.Results
				}
				status := a.SearchStatus
				if a.Preview {
					status = "已搜索 18 个站点 · 3 个失效已跳过"
				} else if a.SearchBusy {
					status = "正在搜索片源…"
				}
				if status != "" {
					ui.Row(c, func() {
						label(c, status, 12, a.p.subtle).LineHeight(17).NoWrap()
						ui.Div(c, layout.H(3), layout.Grow(1)).Radius(2).Bg(a.p.field).Paint(func(l *paint.List, r geom.Rect) {
							if !a.SearchBusy {
								l.LinearStops(r, geom.Rad(2), geom.Pt(r.X, r.Y), geom.Pt(r.Right(), r.Y),
									paint.Stop{Offset: 0, Color: a.p.accent}, paint.Stop{Offset: 1, Color: a.p.glow})
							}
						})
					}, layout.Gap(10), layout.Middle(), layout.Margin(geom.Insets{Bottom: 12}))
				}
				for i, m := range result[:min(4, len(result))] {
					a.searchItem(c, m, true, i == 0)
				}
				title := a.Format("在结果页按分类查看全部 %d 部", len(result))
				if a.SearchBusy || len(result) == 0 {
					title = "跨站搜索「" + q + "」"
				}
				ui.Gap(c, 10)
				footer := ui.Div(c, layout.Dir(layout.Row), layout.H(38), layout.Center(), layout.Gap(4)).
					Radius(10).Bg(a.p.field)
				hit := buttonBox(footer, title)
				color := a.p.muted
				if hit.Hovered || hit.FocusVisible {
					color = a.p.accent
				}
				footer.Body(func() {
					label(c, title, 12.5, color).LineHeight(18).NoWrap()
					ui.Icon(c, iconRight).Size(15).Color(color)
				})
				if hit.Clicked {
					a.runSearch(q)
					c.Invalidate()
				}
			}, layout.Padding(geom.Insets{Top: 14, Left: 19, Right: 19, Bottom: 19}))
		}, layout.MaxH(max(100, c.Size().H-190)))
	})
}

func (a *App) searchSuggestions(c *ui.Context) {
	ui.Row(c, func() {
		label(c, tr(c, "搜索历史"), 12, a.p.subtle)
		ui.Spacer(c)
		if len(a.State.Queries) > 0 && a.textButton(c, "清除", nil, 18, theme.Color{}, a.p.subtle) {
			a.Update(func(s *store.State) { s.Queries = nil })
			c.Invalidate()
		}
	}, layout.Middle(), layout.Margin(geom.Insets{Top: 6, Bottom: 10}))
	ui.Row(c, func() {
		for _, entry := range a.State.Queries {
			if a.textButton(c, entry, nil, 28, a.p.field, a.p.muted) {
				a.Query = entry
				a.focusSearch = true
				a.searchAt = c.Now()
				c.Invalidate()
			}
		}
	}, layout.Gap(8), layout.WrapItems(), layout.Margin(geom.Insets{Bottom: 18}))
	movies := a.Recommended[:min(len(a.Recommended), 8)]
	if len(movies) == 0 {
		return
	}
	label(c, tr(c, "热搜榜"), 12, a.p.subtle).Layout(layout.Margin(geom.Insets{Top: 6, Bottom: 10}))
	for start := 0; start < len(movies); start += 2 {
		ui.Row(c, func() {
			for i, m := range movies[start:min(len(movies), start+2)] {
				b := ui.Div(c, layout.Dir(layout.Row), layout.H(36), layout.Fill(), layout.PadVH(0, 8), layout.Middle(), layout.Gap(10)).Radius(8)
				hit := buttonBox(b, m.Title)
				if hit.Hovered {
					b.Bg(a.p.hover)
				}
				b.Body(func() {
					n := start + i
					color := a.p.subtle
					if n < 3 {
						color = []theme.Color{hex(0xff4d4f), hex(0xff8a3d), hex(0xffbf3c)}[n]
					}
					label(c, fmt.Sprint(n+1), 14, color).Italic().Weight(text.Weight(800)).Layout(layout.W(18))
					label(c, m.Title, 13, a.p.text).Ellipsis()
				})
				if hit.Clicked {
					a.Query = m.Title
					a.focusSearch = true
					a.searchAt = c.Now()
					c.Invalidate()
				}
			}
		}, layout.Gap(20), layout.Margin(geom.Insets{Bottom: 2}))
	}
}

func (a *App) textButton(c *ui.Context, caption string, trailing *icon.Icon, height float32, bg, color theme.Color) bool {
	box := ui.Div(c, layout.Dir(layout.Row), layout.H(height), layout.Center(), layout.PadVH(0, 12), layout.Gap(4)).Radius(min(14, height/2)).Bg(bg)
	hit := buttonBox(box, caption)
	if hit.Hovered || hit.FocusVisible {
		color = a.p.accent
	}
	box.Body(func() {
		label(c, caption, 12.5, color).NoWrap()
		if trailing != nil {
			ui.Icon(c, trailing).Size(15).Color(color)
		}
	})
	return hit.Clicked
}

func (a *App) searchItem(c *ui.Context, m Movie, compact, selected bool) {
	w, h, pad, gap, radius := float32(120), float32(168), float32(17), float32(20), float32(16)
	if compact {
		w, h, pad, gap, radius = 64, 88, 10, 14, 12
	}
	ui.Key(c, m.Key, func() {
		b := ui.Div(c, layout.Dir(layout.Row), layout.Gap(gap), layout.Pad(pad)).Radius(radius)
		if compact {
			b.Style(layout.Middle())
		} else {
			a.observeBounds(".ritem", b).Bg(a.p.panel).Border(1, a.p.line)
		}
		open := func() {
			a.closeSearch()
			a.OpenMovie(m)
			c.Invalidate()
		}
		hit := buttonBox(b, m.Title)
		if compact && (hit.Hovered || selected) {
			b.Bg(a.p.hover)
		} else if hit.Hovered {
			b.Border(1, a.p.border)
		}
		b.Body(func() {
			a.art(c, m, false, true, layout.Size(w, h), layout.Shrink(0))
			textLayout := layout.Fill()
			if compact {
				textLayout = layout.Grow(1)
			}
			ui.Column(c, func() {
				size, weight := float32(19), text.Bold
				if compact {
					size, weight = 15, text.Semibold
				}
				ui.Row(c, func() {
					before, match, after := m.Title, "", ""
					if query := strings.TrimSpace(a.Query); query != "" {
						if left, right, found := strings.Cut(m.Title, query); found {
							before, match, after = left, query, right
						}
					}
					ui.RichText(c, ui.Span{Text: before, Bold: weight >= text.Semibold}, ui.Span{Text: match, Bold: true, Color: a.p.accent},
						ui.Span{Text: after, Bold: weight >= text.Semibold}).Size(size)
					if m.Score > 0 && !compact {
						label(c, fmt.Sprintf("%.1f", m.Score), 16, hex(0xffb020)).Weight(text.Weight(800)).Italic()
					}
				}, layout.Gap(10), layout.Middle())
				meta := strings.Trim(m.Category+" · "+movieMetaWithGenres(m), " ·")
				if !compact {
					meta = strings.Trim(meta+" · "+episodeStatus(m), " ·")
				}
				ui.Row(c, func() {
					if compact && m.Score > 0 {
						ui.RichText(c, ui.Span{Text: meta + " · ", Color: a.p.subtle},
							ui.Span{Text: strconv.FormatFloat(m.Score, 'f', -1, 64), Color: hex(0xffc857), Bold: true}).
							Size(12)
					} else {
						label(c, meta, 12.5, a.p.subtle).Ellipsis()
					}
				}, layout.Gap(6), layout.Middle(), layout.Margin(geom.Insets{Top: map[bool]float32{true: 5, false: 7}[compact]}))
				if !compact && m.Description != "" {
					label(c, m.Description, 13, a.p.muted).Lines(2).LineHeight(22.1).
						Layout(layout.Margin(geom.Insets{Top: 10}), layout.MaxW(640))
				}
				if !compact && m.Cast != "" {
					label(c, tr(c, "主演：")+m.Cast, 12.5, a.p.subtle).Ellipsis().Layout(layout.Margin(geom.Insets{Top: 7}))
				}
				a.searchSources(c, m, compact)
				if !compact {
					ui.Row(c, func() {
						if a.action(c, "立即播放", iconPlay, true) {
							open()
						}
						if a.action(c, "追剧", iconBookmark, false) {
							a.toggleFollow(m)
							c.Invalidate()
						}
					}, layout.Gap(8), layout.Margin(geom.Insets{Top: 14}))
				}
			}, textLayout, layout.MinW(0))
			if compact && a.action(c, "播放", iconPlay, true) {
				open()
			}
		})
		if hit.Clicked {
			open()
		}
	})
}

func (a *App) searchSources(c *ui.Context, m Movie, compact bool) {
	var sources []string
	for _, ref := range m.References {
		if ref.SiteName != "" && !slices.Contains(sources, ref.SiteName) {
			sources = append(sources, ref.SiteName)
		}
	}
	for _, route := range m.Routes {
		if route.Site != "" && !slices.Contains(sources, route.Site) {
			sources = append(sources, route.Site)
		}
	}
	if a.Preview {
		id, _ := strconv.Atoi(strings.TrimPrefix(m.Key, "preview:"))
		sources = []string{"青岚资源", "飞雪影视", "橘子云", "夜航 CMS"}[:2+id%3]
	}
	if len(sources) == 0 {
		return
	}
	ui.Row(c, func() {
		for i, source := range sources[:min(len(sources), 4)] {
			paddingY, paddingX, font := float32(3), float32(9), float32(11.5)
			if compact {
				paddingY, paddingX, font = 2, 7, 11
			}
			ui.Div(c, layout.Dir(layout.Row), layout.PadVH(paddingY, paddingX), layout.Middle(), layout.Gap(5)).Radius(6).Bg(a.p.field).Body(func() {
				if !compact {
					color := []theme.Color{hex(0x3b82f6), hex(0x10b981), hex(0xf59e0b), hex(0x8b5cf6)}[i]
					ui.Div(c, layout.Size(6, 6)).Radius(3).Bg(color)
					if a.Preview {
						source += " · " + []string{"4K", "1080P", "1080P", "720P"}[i]
					}
				}
				label(c, source, font, a.p.muted).NoWrap()
			})
		}
		if compact {
			label(c, a.Format("共 %d 个来源已合并", len(sources)), 11, a.p.subtle).NoWrap()
		}
	}, layout.Gap(map[bool]float32{true: 5, false: 6}[compact]), layout.WrapItems(),
		layout.Margin(geom.Insets{Top: map[bool]float32{true: 8, false: 12}[compact]}))
}

func (a *App) results(c *ui.Context) {
	summary := a.Format("共 %d 部", len(a.Results))
	if a.Preview {
		summary += " · 已搜索 18 个站点，跳过 3 个失效站点"
	}
	a.pageHead(c, a.Format("“%s”的搜索结果", a.Query), summary, func() {
		if a.SearchBusy && a.action(c, "取消搜索", iconClose, false) && a.Actions.CancelSearch != nil {
			a.Actions.CancelSearch()
		}
	})
	if a.SearchBusy {
		label(c, tr(c, "正在搜索已启用的站点…"), 13, a.p.muted)
	}
	if a.SearchStatus != "" {
		label(c, a.SearchStatus, 13, a.p.muted)
	}
	if len(a.Results) == 0 && !a.SearchBusy {
		a.empty(c, "没有找到匹配的影片")
		return
	}
	ui.Row(c, func() {
		for _, cat := range append([]string{"全部"}, categories...) {
			if cat != "全部" && !slices.ContainsFunc(a.Results, func(m Movie) bool { return m.Category == cat }) {
				continue
			}
			caption := cat
			if cat != "全部" {
				count := 0
				for _, m := range a.Results {
					if m.Category == cat {
						count++
					}
				}
				caption += fmt.Sprintf(" %d", count)
			}
			if a.chip(c, caption, a.resultCategory == cat) {
				a.resultCategory = cat
				c.Invalidate()
			}
		}
	}, layout.Gap(6), layout.Padding(geom.Insets{Top: 16, Bottom: 12}))
	ui.Column(c, func() {
		for _, m := range a.Results {
			if a.resultCategory == "全部" || m.Category == a.resultCategory {
				a.searchItem(c, m, false, false)
			}
		}
	}, layout.Gap(12))
	if a.Preview {
		rec := slices.DeleteFunc(a.allMovies(), func(m Movie) bool {
			return slices.ContainsFunc(a.Results, func(result Movie) bool { return result.Key == m.Key })
		})
		a.rail(c, "你可能也想看", "", rec[:min(8, len(rec))], false, "")
	}
}

func (a *App) notificationPanel(c *ui.Context) {
	panel := ui.Overlay(c, ui.OverlayOptions{Place: ui.ScreenTopRight, Margin: notificationTop, ShiftX: notificationTop - a.notificationInset(c)}, func() {
		b := a.measuredBox(c, ".ntf", layout.W(notificationWidth), layout.Pad(1)).Bg(a.p.panel).Radius(16).Border(1, a.p.border).
			Shadow([]paint.Shadow{{Y: 20, Blur: 60, Color: opacity(black, 115)}})
		motion := c.AnimFrom(b.ID(), "enter", 0, 1, veilTransition)
		b.Transform(geom.Translate(0, -6*(1-motion))).Opacity(motion).Body(func() {
			ui.Row(c, func() {
				heading(c, tr(c, "通知"), 14, a.p.text)
				ui.Spacer(c)
				if a.Unread && a.textButton(c, "全部标为已读", nil, 20, theme.Color{}, a.p.subtle) {
					a.Unread = false
					c.Invalidate()
				}
			}, layout.Middle(), layout.Padding(geom.Insets{Top: 14, Left: 16, Right: 5, Bottom: 8}))
			if !a.Preview {
				label(c, tr(c, "暂无通知"), 13, a.p.subtle).Layout(layout.Margin(geom.Insets{Top: 8, Left: 16, Bottom: 14}))
			} else {
				for i, item := range []struct {
					movie, message, updated string
					episode                 int
				}{
					{"长安夜行录", "更新了第 29、30 集", "10 分钟前", 27},
					{"少年漫游记", "更新了第 21 集", "1 小时前", 19},
					{"第七号码头", "更新了第 19 集", "昨天 22:00", 17},
					{"江湖小厨", "第 10 期周六 20:00 更新", "昨天", 8},
					{"应用更新", "影匣 0.1.1 已下载，重启后完成更新", "2 天前", 0},
				} {
					matches := a.matches(item.movie)
					row := ui.Div(c, layout.Dir(layout.Row), layout.Gap(12), layout.PadVH(10, 16), layout.MinH(78))
					hit := buttonBox(row, item.movie)
					if hit.Hovered {
						row.Bg(a.p.hover)
					}
					row.Body(func() {
						if len(matches) > 0 {
							a.artVariant(c, matches[0], posterVariant{landscape: true, seed: 2}, layout.Size(80, 58), layout.Shrink(0))
						} else {
							ui.Div(c, layout.Size(80, 45), layout.Center(), layout.Shrink(0)).Radius(7).
								Paint(func(l *paint.List, r geom.Rect) { gradient(l, r, 7, a.p.accent, a.p.glow) }).
								Body(func() { ui.Icon(c, iconDownload).Size(58).Color(white) })
						}
						ui.Column(c, func() {
							label(c, item.movie, 13, a.p.text).LineHeight(18).Weight(text.Semibold)
							label(c, item.message, 12, a.p.muted).LineHeight(17).Layout(layout.Margin(geom.Insets{Top: 3}))
							label(c, item.updated, 11, a.p.subtle).LineHeight(15).Layout(layout.Margin(geom.Insets{Top: 4}))
						}, layout.Fill())
					})
					if a.Unread && i < 3 {
						row.PaintOver(func(l *paint.List, r geom.Rect) {
							l.Fill(geom.R(r.Right()-23, r.Y+16, 7, 7), geom.Rad(3.5), a.p.accent)
						})
					}
					if hit.Clicked {
						a.Notifications = false
						if len(matches) > 0 {
							a.OpenMovie(matches[0])
							a.Player.episode = item.episode
							a.Player.clamp()
						} else {
							a.Message("将在下次启动时完成更新")
						}
						c.Invalidate()
					}
				}
			}
			ui.Div(c, layout.H(1)).Bg(a.p.line)
			if a.textButton(c, "查看全部追剧", nil, 39, theme.Color{}, a.p.muted) {
				a.Navigate("follow")
				a.Notifications = false
				c.Invalidate()
			}
		})
	})
	if c.Dismissed(panel.ID()) {
		a.Notifications = false
		c.Invalidate()
	}
}

func (a *App) closeSearch() {
	a.SearchOpen = false
	a.searchAt = time.Time{}
	if a.Actions.CancelSearch != nil && a.Page != "results" {
		a.Actions.CancelSearch()
	}
}
