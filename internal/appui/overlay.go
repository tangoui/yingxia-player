package appui

import (
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"yingxia/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/icon"
	"github.com/tangoui/tango/ui/icon/lucide"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/paint"
	"github.com/tangoui/tango/ui/text"
	"github.com/tangoui/tango/ui/theme"
)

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
			panel := ui.Div(c, layout.W(min(c.Size().W-36, width)), layout.Shrink(0)).Bg(a.p.panel).Radius(18).Border(1, a.p.border).
				Shadow([]paint.Shadow{{Y: 30, Blur: 80, Color: opacity(black, 130)}})
			panel.Interact(0)
			motion := c.AnimFrom(panel.ID(), "open", 0, 1, overlayTransition)
			y := 8 * (1 - motion)
			if top {
				y = -y
			}
			panel.Transform(geom.Translate(0, y)).Body(content)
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
		}, layout.PadVH(22, 24))
	})
}

func (a *App) dialogHeading(c *ui.Context, ic *icon.Icon, title, subtitle string) {
	ui.Row(c, func() {
		ui.Div(c, layout.Size(40, 40), layout.Center()).Radius(12).Bg(opacity(a.p.accent, 38)).Body(func() { ui.Icon(c, ic).Size(20).Color(a.p.accent) })
		ui.Column(c, func() { heading(c, title, 17, a.p.text); label(c, subtitle, 12, a.p.subtle) }, layout.Fill(), layout.Gap(3))
		if a.iconButton(c, lucide.X, "关闭", 34, a.p.muted) {
			a.closeModal()
			c.Invalidate()
		}
	}, layout.Middle(), layout.Gap(12), layout.Padding(geom.Insets{Bottom: 18}))
}

func (a *App) field(c *ui.Context, name, placeholder string, value *string, focus bool) (submitted bool) {
	ui.Column(c, func() {
		label(c, name, 12, a.p.muted)
		in := ui.Input(c, value).Placeholder(placeholder).A11yLabel(name).Layout(layout.H(40))
		if focus && a.focusDialog {
			in.Focus()
			a.focusDialog = false
		}
		submitted = in.Submitted()
	}, layout.Gap(7), layout.Padding(geom.Insets{Bottom: 14}))
	return
}

func (a *App) importDialog(c *ui.Context) {
	a.dialogHeading(c, lucide.Database, "导入片源", "配置只保存在本机")
	current := "点播配置"
	if a.ImportKind == "live" {
		current = "直播列表"
	}
	if !a.ImportBusy && !a.ImportDone {
		a.segment(c, current, []string{"点播配置", "直播列表"}, func(s string) {
			a.ImportKind = "vod"
			if s == "直播列表" {
				a.ImportKind = "live"
			}
			a.Address, a.ImportStatus = "", ""
		})
		ui.Gap(c, 18)
		key, placeholder := "配置地址（TVBox 单仓或多仓 JSON）", "https://…/config.json"
		if a.ImportKind == "live" {
			key, placeholder = "频道列表地址（M3U / TXT）", "https://…/live.m3u"
		}
		submitted := a.field(c, key, placeholder, &a.Address, true)
		a.field(c, "名称（可选）", "例如：我的配置", &a.SourceName, false)
		if submitted {
			a.importStart(c)
		}
	}
	if a.ImportBusy || a.ImportDone {
		progress := []string{"读取配置", "识别片源", "保存到本机"}
		for _, step := range progress {
			ui.Row(c, func() {
				ic := lucide.LoaderCircle
				if a.ImportDone {
					ic = lucide.CircleCheck
				}
				ui.Icon(c, ic).Size(22).Color(a.p.accent)
				label(c, step, 13, a.p.text)
			}, layout.Middle(), layout.Gap(12), layout.H(36))
		}
	}
	if a.ImportStatus != "" {
		label(c, a.ImportStatus, 12, a.p.muted).Lines(3)
	}
	ui.Row(c, func() {
		if !a.ImportBusy && !a.ImportDone && a.action(c, "选择本地文件", lucide.Folder, false) {
			a.choose("config")
		}
		ui.Spacer(c)
		if !a.ImportDone && a.action(c, "取消", nil, false) {
			a.closeModal()
			c.Invalidate()
		}
		if a.ImportDone {
			if a.action(c, "完成", nil, true) {
				a.closeModal()
				a.Navigate("sources")
				c.Invalidate()
			}
		} else if !a.ImportBusy && a.action(c, "导入", nil, true) {
			a.importStart(c)
		}
	}, layout.Middle(), layout.Gap(10), layout.Padding(geom.Insets{Top: 22}))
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
	switch strings.ToLower(path.Ext(u.Path)) {
	case ".m3u8":
		return "HLS 视频流", u
	case ".mp4", ".mkv", ".mov", ".flv", ".webm", ".avi", ".ts", ".m4v":
		return "视频直链", u
	default:
		return "网页地址", u
	}
}

func (a *App) linkDialog(c *ui.Context) {
	a.dialogHeading(c, lucide.Link, "打开链接", "视频直链、m3u8，或网盘分享链接")
	submitted := a.field(c, "链接", "粘贴链接，例如 https://…/index.m3u8", &a.Link, true)
	kind, address := detectLink(a.Link)
	message := "等待粘贴链接"
	if kind != "" {
		message = "识别为：" + kind
	} else if a.Link != "" {
		message = "请输入有效的 HTTP 或 HTTPS 链接"
	}
	a.pill(c, message, kind != "")
	ui.Gap(c, 12)
	if a.action(c, "高级 · 自定义请求头", lucide.ChevronRight, false) {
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
		if a.action(c, "播放", lucide.Play, true) {
			play()
		}
	}, layout.Gap(10), layout.Padding(geom.Insets{Top: 22}))
}

func (a *App) confirmDialog(c *ui.Context) {
	title, subtitle := "清空观看历史", "此操作会删除本机的观看记录。"
	if a.Modal == "remove" {
		title, subtitle = "移除片源", "移除 "+a.SourceName+" 的配置。"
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
	a.overlay(c, 640, true, a.closeSearch, func() {
		ui.Row(c, func() {
			ui.Icon(c, lucide.Search).Size(20).Color(a.p.subtle)
			in := ui.Input(c, &a.Query).Borderless().Placeholder("搜索影片、演员、类型").A11yLabel("搜索").Layout(layout.Fill(), layout.H(45))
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
			a.keyCap(c, "Esc")
		}, layout.H(58), layout.Middle(), layout.Gap(10), layout.PadVH(0, 18))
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
						label(c, status, 12, a.p.subtle).NoWrap()
						ui.Div(c, layout.H(3), layout.Grow(1)).Radius(2).Bg(a.p.field).Paint(func(l *paint.List, r geom.Rect) {
							if !a.SearchBusy {
								gradient(l, r, 2, a.p.accent, a.p.glow)
							}
						})
					}, layout.Gap(10), layout.Middle(), layout.Margin(geom.Insets{Bottom: 12}))
				}
				for i, m := range result[:min(4, len(result))] {
					a.searchItem(c, m, true, i == 0)
				}
				title := fmt.Sprintf("在结果页按分类查看全部 %d 部", len(result))
				if a.SearchBusy || len(result) == 0 {
					title = "跨站搜索「" + q + "」"
				}
				if a.textButton(c, title, lucide.ChevronRight, 38, a.p.field, a.p.muted) {
					a.runSearch(q)
					c.Invalidate()
				}
			}, layout.Padding(geom.Insets{Top: 14, Left: 18, Right: 18, Bottom: 18}))
		}, layout.MaxH(max(100, c.Size().H-190)))
	})
}

func (a *App) searchSuggestions(c *ui.Context) {
	ui.Row(c, func() {
		label(c, "搜索历史", 12, a.p.subtle)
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
	label(c, "热搜榜", 12, a.p.subtle).Layout(layout.Margin(geom.Insets{Top: 6, Bottom: 10}))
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
			b.Bg(a.p.panel).Border(1, a.p.line)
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
				meta := strings.Trim(m.Category+" · "+movieMeta(m), " ·")
				if !compact {
					meta = strings.Trim(meta+" · "+m.Notes, " ·")
				}
				ui.Row(c, func() {
					label(c, meta, 12.5, a.p.subtle).Ellipsis()
					if compact && m.Score > 0 {
						label(c, fmt.Sprintf("%.1f", m.Score), 12, hex(0xffc857)).Weight(text.Bold).NoWrap()
					}
				}, layout.Gap(6), layout.Middle(), layout.Margin(geom.Insets{Top: map[bool]float32{true: 5, false: 7}[compact]}))
				if !compact && m.Description != "" {
					label(c, m.Description, 13, a.p.muted).Lines(2).LineHeight(22.1).
						Layout(layout.Margin(geom.Insets{Top: 10}), layout.MaxW(640))
				}
				if !compact && m.Cast != "" {
					label(c, "主演："+m.Cast, 12.5, a.p.subtle).Ellipsis().Layout(layout.Margin(geom.Insets{Top: 7}))
				}
				a.searchSources(c, m, compact)
				if !compact {
					ui.Row(c, func() {
						if a.action(c, "立即播放", lucide.Play, true) {
							open()
						}
						if a.action(c, "追剧", lucide.Bookmark, false) {
							a.toggleFollow(m)
							c.Invalidate()
						}
					}, layout.Gap(8), layout.Margin(geom.Insets{Top: 14}))
				}
			}, layout.Fill())
			if compact && a.action(c, "播放", lucide.Play, true) {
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
			label(c, fmt.Sprintf("共 %d 个来源已合并", len(sources)), 11, a.p.subtle).NoWrap()
		}
	}, layout.Gap(6), layout.WrapItems(), layout.Margin(geom.Insets{Top: map[bool]float32{true: 8, false: 12}[compact]}))
}

func (a *App) results(c *ui.Context) {
	summary := fmt.Sprintf("共 %d 部", len(a.Results))
	if a.Preview {
		summary += " · 已搜索 18 个站点，跳过 3 个失效站点"
	}
	a.pageHead(c, "“"+a.Query+"”的搜索结果", summary, func() {
		if a.SearchBusy && a.action(c, "取消搜索", lucide.X, false) && a.Actions.CancelSearch != nil {
			a.Actions.CancelSearch()
		}
	})
	if a.SearchBusy {
		label(c, "正在搜索已启用的站点…", 13, a.p.muted)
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
	}, layout.Gap(6), layout.Padding(geom.Insets{Top: 8, Bottom: 12}))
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
	panel := ui.Overlay(c, ui.OverlayOptions{Place: ui.ScreenTopRight, Margin: 54, ShiftX: -66}, func() {
		ui.Div(c, layout.W(368), layout.PadVH(14, 16), layout.Gap(12)).Bg(a.p.panel).Radius(16).Border(1, a.p.border).Body(func() {
			ui.Row(c, func() {
				heading(c, "通知", 14, a.p.text)
				ui.Spacer(c)
				if a.Preview && a.Unread && a.action(c, "全部已读", nil, false) {
					a.Unread = false
					c.Invalidate()
				}
			}, layout.Middle())
			if !a.Preview {
				label(c, "暂无通知", 13, a.p.subtle)
			}
			if a.Preview {
				for i, m := range a.Recommended[:min(4, len(a.Recommended))] {
					row := ui.Div(c, layout.Dir(layout.Row), layout.Middle(), layout.Gap(12))
					row.Body(func() {
						a.art(c, m, true, false, layout.Size(80, 45))
						ui.Column(c, func() {
							heading(c, m.Title, 13, a.p.text)
							label(c, fmt.Sprintf("更新了第 %d 集", 29-i), 12, a.p.muted)
							label(c, "今天", 11, a.p.subtle)
						}, layout.Fill())
						if a.Unread && i < 3 {
							ui.Div(c, layout.Size(7, 7)).Radius(4).Bg(a.p.accent)
						}
					})
					if row.Clicked() {
						a.Notifications = false
						a.OpenMovie(m)
						c.Invalidate()
					}
				}
			}
			if a.action(c, "查看追剧", nil, false) {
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
