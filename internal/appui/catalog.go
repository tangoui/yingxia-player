package appui

import (
	"fmt"
	"hash/fnv"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"yingxia/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/a11y"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/icon/lucide"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/paint"
	"github.com/tangoui/tango/ui/text"
	"github.com/tangoui/tango/ui/theme"
)

var categories = []string{"剧集", "电影", "综艺", "动漫", "纪录片", "短剧"}

func (a *App) matches(q string) []Movie {
	var result []Movie
	for _, m := range a.allMovies() {
		if strings.Contains(m.Title+m.Tags+m.Cast, q) {
			result = append(result, m)
		}
	}
	return result
}

func (a *App) allMovies() []Movie {
	if a.Preview {
		return slices.Clone(a.Latest)
	}
	result := slices.Clone(a.Recommended)
	seen := make(map[string]bool, len(result))
	for _, m := range result {
		seen[m.Key] = true
	}
	for _, m := range a.Latest {
		if !seen[m.Key] {
			result = append(result, m)
			seen[m.Key] = true
		}
	}
	return result
}

func movieMeta(m Movie) string {
	var parts []string
	for _, p := range []string{m.Year, m.Area, m.Tags} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " · ")
}

func (a *App) section(c *ui.Context, title, sub string, tools func()) {
	ui.Row(c, func() {
		heading(c, title, 18, a.p.text)
		label(c, sub, 12, a.p.subtle)
		ui.Spacer(c)
		if tools != nil {
			tools()
		}
	}, layout.Gap(12), layout.Middle(), layout.MinH(69), layout.Padding(geom.Insets{Top: 30, Bottom: 14}))
}

func (a *App) home(c *ui.Context) {
	featured := a.Recommended
	if len(featured) == 0 {
		featured = a.Latest
	}
	if len(featured) == 0 {
		a.pageHead(c, "精选", "", nil)
		if a.HomeBusy {
			a.empty(c, "正在读取片源首页…")
			return
		}
		if a.HomeStatus != "" {
			a.empty(c, a.HomeStatus)
		}
		ui.Div(c, layout.H(360), layout.Center(), layout.Gap(14)).Radius(16).Bg(a.p.panel).Body(func() {
			heading(c, "从你的片源发现影片", 24, a.p.text)
			if a.action(c, "导入片源", lucide.Plus, true) {
				a.openModal("import")
				c.Invalidate()
			}
		})
		return
	}
	a.heroView(c, featured[:min(6, len(featured))])
	if len(a.State.History) > 0 {
		var continued []Movie
		for index, e := range a.State.History {
			movie := a.movieForEntry(e)
			if a.Preview && index < 4 {
				position := []string{"31:04", "7:40", "1:43:12", "9:30"}[index]
				movie.Notes = fmt.Sprintf("第 %d 集 · 看到 %s", e.Episode, position)
				movie.Description = fmt.Sprintf("更新至第 %d 集", lenRoutesEpisodes(movie))
				if movie.Category == "电影" {
					movie.Notes, movie.Description = "看到 "+position, "剩余 24 分钟"
				}
			}
			continued = append(continued, movie)
		}
		if a.Preview {
			continued = continued[:min(4, len(continued))]
		}
		a.rail(c, "继续观看", "记录只保存在本机", continued, true, "history")
	}
	if a.Preview {
		ui.Row(c, func() {
			ui.Column(c, func() {
				a.rail(c, "热播剧集", "今日更新 6 部", a.inCategory("剧集"), false, "剧集")
				a.rail(c, "院线电影", "高分佳片", a.inCategory("电影"), false, "电影")
				a.rail(c, "综艺 · 动漫", "周末必看", append(a.inCategory("综艺"), a.inCategory("动漫")...), false, "综艺")
			}, layout.Fill(), layout.MinW(0))
			if c.Size().W >= 1050 {
				ui.Column(c, func() { a.ranking(c) }, layout.W(300), layout.Shrink(0))
			}
		}, layout.Gap(26))
	} else {
		a.rail(c, "片源推荐", "", a.Recommended, false, "")
		a.rail(c, "最近更新", "", a.Latest, false, "")
	}
}

func lenRoutesEpisodes(movie Movie) int {
	if len(movie.Routes) > 0 {
		return len(movie.Routes[0].Episodes)
	}
	return 0
}

func (a *App) ranking(c *ui.Context) {
	a.section(c, "热度榜", "豆瓣 · 6 小时前更新", nil)
	ui.Div(c, layout.Padding(geom.Insets{Top: 16, Left: 14, Right: 14, Bottom: 10}), layout.Gap(10)).
		Radius(14).Bg(a.p.panel).Border(1, a.p.line).Body(func() {
		if a.rankCategory == "" {
			a.rankCategory = "综合"
		}
		a.segment(c, a.rankCategory, []string{"综合", "剧集", "电影", "综艺"}, func(category string) {
			a.rankCategory = category
			c.Invalidate()
		})
		movies := a.allMovies()
		if a.rankCategory != "综合" {
			movies = a.inCategory(a.rankCategory)
		}
		slices.SortStableFunc(movies, func(x, y Movie) int { return int((y.Score - x.Score) * 100) })
		for index, m := range movies[:min(10, len(movies))] {
			ui.Key(c, m.Key, func() {
				row := ui.Div(c, layout.Dir(layout.Row), layout.PadVH(8, 6), layout.Middle(), layout.Gap(12)).Radius(9)
				hit := buttonBox(row, m.Title)
				if hit.Hovered {
					row.Bg(a.p.hover)
				}
				row.Body(func() {
					color := a.p.subtle
					if index < 3 {
						color = []theme.Color{hex(0xff4d4f), hex(0xff8a3d), hex(0xffbf3c)}[index]
					}
					label(c, strconv.Itoa(index+1), 20, color).Weight(text.Weight(900)).Italic().Align(ui.AlignCenter).Layout(layout.W(22))
					a.art(c, m, false, false, layout.Size(40, 54))
					ui.Column(c, func() {
						label(c, m.Title, 13, a.p.text).Weight(text.Semibold).Ellipsis()
						label(c, m.Category+" · "+strings.Split(m.Tags, " · ")[0], 11, a.p.subtle).Ellipsis()
					}, layout.Fill(), layout.Gap(3))
					label(c, fmt.Sprintf("%.1f万", 98-float64(index)*7.3), 11, a.p.subtle).NoWrap()
				})
				if hit.Clicked {
					a.OpenMovie(m)
					c.Invalidate()
				}
			})
		}
	})
}

func (a *App) heroView(c *ui.Context, movies []Movie) {
	a.hero = min(a.hero, len(movies)-1)
	if a.heroAt.IsZero() {
		a.heroAt = c.Now().Add(heroPeriod)
	}
	m := movies[a.hero]
	hero := ui.Div(c, layout.H(360), layout.Dir(layout.Stack)).Radius(16).Clip()
	hover := hero.Hovered()
	if hover && a.heroPausedAt.IsZero() {
		a.heroPausedAt = c.Now()
	} else if !hover && !a.heroPausedAt.IsZero() {
		a.heroAt = a.heroAt.Add(c.Now().Sub(a.heroPausedAt))
		a.heroPausedAt = time.Time{}
	}
	if !hover && !c.Now().Before(a.heroAt) {
		a.hero = (a.hero + 1) % len(movies)
		a.heroAt = c.Now().Add(heroPeriod)
		m = movies[a.hero]
	}
	if !hover {
		c.WakeAt(a.heroAt)
	}
	infoWidth := min(440, c.Size().W-sideWidth-2*pageInset-80)
	if c.Size().W >= 880 {
		infoWidth = min(440, c.Size().W-sideWidth-2*pageInset-270)
	}
	hero.Body(func() {
		ui.Key(c, m.Key, func() {
			slide := ui.Div(c, fillBounds(), layout.Dir(layout.Stack))
			motion := c.AnimFrom(slide.ID(), "fade", 0, 1, 700*time.Millisecond)
			scale := c.AnimFrom(slide.ID(), "scale", 1.04, 1, heroPeriod)
			slide.Scale(scale).Opacity(motion).Body(func() { a.art(c, m, true, false, fillBounds()) })
		})
		ui.Div(c, fillBounds()).Paint(func(l *paint.List, r geom.Rect) {
			l.LinearStops(r, geom.Radii{}, geom.Pt(r.X, r.Y), geom.Pt(r.Right(), r.Y),
				paint.Stop{Offset: 0, Color: opacity(veil, 224)}, paint.Stop{Offset: .38, Color: opacity(veil, 140)},
				paint.Stop{Offset: .62, Color: opacity(veil, 0)}, paint.Stop{Offset: 1, Color: opacity(veil, 0)})
			l.LinearStops(r, geom.Radii{}, geom.Pt(r.X, r.Bottom()), geom.Pt(r.X, r.Y),
				paint.Stop{Offset: 0, Color: opacity(veil, 179)}, paint.Stop{Offset: .4, Color: opacity(veil, 0)})
		})
		ui.Column(c, func() {
			ui.Row(c, func() {
				ribbon := "全网高分"
				if strings.Contains(m.Notes, "更新") {
					ribbon = "独家热播"
				}
				a.heroPill(c, ribbon, true)
				a.heroPill(c, m.Category, false)
				label(c, m.Tags, 12, opacity(white, 191)).NoWrap().Ellipsis()
			}, layout.Gap(8), layout.Middle(), layout.Margin(geom.Insets{Bottom: 14}))
			ui.Div(c, layout.H(50.6)).Paint(func(l *paint.List, r geom.Rect) {
				serifTitle(l, r, m.Title, 46, 6, false)
			}).A11y(func(node *a11y.Node) { node.Role, node.Name, node.Level = a11y.RoleHeading, m.Title, 1 })
			ui.Row(c, func() {
				if m.Score > 0 {
					heading(c, fmt.Sprintf("%.1f", m.Score), 15, hex(0xffc857))
				}
				label(c, strings.Trim(m.Year+" · "+m.Area+" · "+m.Notes, " ·"), 13, opacity(white, 204)).Ellipsis()
			}, layout.Gap(10), layout.Middle(), layout.Margin(geom.Insets{Top: 12, Bottom: 10}))
			label(c, m.Description, 13, opacity(white, 184)).Lines(2).LineHeight(22.75).
				Layout(layout.Margin(geom.Insets{Bottom: 22}))
			ui.Row(c, func() {
				if a.styledAction(c, "立即播放", lucide.Play, primaryButton, true, false) {
					a.OpenMovie(m)
					c.Invalidate()
				}
				if a.styledAction(c, "追剧", lucide.Plus, glassButton, true, false) {
					a.toggleFollow(m)
					c.Invalidate()
				}
			}, layout.Gap(10))
		}, layout.Abs(40, layout.Unset, layout.Unset, 44), layout.W(infoWidth))
		if c.Size().W >= 880 {
			ui.Div(c, layout.Abs(layout.Unset, 0, 0, 0), layout.W(250)).Paint(func(l *paint.List, r geom.Rect) {
				l.LinearStops(r, geom.Radii{}, geom.Pt(r.X, r.Y), geom.Pt(r.Right(), r.Y),
					paint.Stop{Offset: 0, Color: opacity(veil, 0)}, paint.Stop{Offset: .3, Color: opacity(veil, 140)})
			})
			ui.Column(c, func() {
				for i, item := range movies {
					row := ui.Div(c, layout.Dir(layout.Row), layout.H(47), layout.Middle(), layout.PadVH(0, 10), layout.Gap(10)).Radius(10)
					foreground := opacity(white, 158)
					thumbOpacity := float32(.6)
					if i == a.hero {
						row.Bg(opacity(white, 31))
						foreground, thumbOpacity = white, 1
					}
					if row.Hovered() && i != a.hero {
						a.hero = i
						c.Invalidate()
					}
					row.Body(func() {
						thumb := ui.Div(c, layout.Size(58, 33), layout.Dir(layout.Stack)).Radius(6).Opacity(thumbOpacity)
						if i == a.hero {
							thumb.Shadow([]paint.Shadow{{Spread: 2, Color: a.p.accent}})
						}
						thumb.Body(func() { a.art(c, item, true, false, fillBounds()) })
						ui.Column(c, func() {
							label(c, item.Title, 13, foreground).Weight(text.Semibold).Ellipsis()
							label(c, item.Notes, 11, opacity(foreground, uint8(float32(foreground.A)*.7))).Ellipsis()
						}, layout.Fill())
					})
					if row.Clicked() {
						a.OpenMovie(item)
						c.Invalidate()
					}
				}
			}, layout.Abs(layout.Unset, 18, 14, 18), layout.W(222), layout.Gap(4), layout.JustifyContent(layout.JustifyCenter))
		}
		ui.Row(c, func() {
			for i := range movies {
				w := float32(18)
				active := i == a.hero
				if active {
					w = 36
				}
				indicator := ui.Div(c, layout.Size(w, 3)).Radius(2).Bg(opacity(white, 64))
				if active {
					now := c.Now()
					if hover {
						now = a.heroPausedAt
					}
					progress := min(1, max(0, 1-float32(a.heroAt.Sub(now))/float32(heroPeriod)))
					indicator.Paint(func(l *paint.List, r geom.Rect) {
						l.Fill(geom.R(r.X, r.Y, progress*r.W, r.H), geom.Rad(2), a.p.accent)
					})
					if !hover && !c.ReduceMotion() && !a.Preview {
						c.WakeAt(c.Now().Add(time.Second / 30))
					}
				}
				if indicator.Clicked() {
					a.hero = i
					c.Invalidate()
				}
			}
		}, layout.Abs(40, layout.Unset, layout.Unset, 18), layout.Gap(6))
	})
}

func (a *App) rail(c *ui.Context, title, sub string, movies []Movie, wide bool, more string) {
	if len(movies) == 0 {
		return
	}
	a.section(c, title, sub, func() {
		if more != "" {
			caption := "更多"
			if more == "history" {
				caption = "全部记录"
			}
			if a.textButton(c, caption, lucide.ChevronRight, 25, theme.Color{}, a.p.muted) {
				a.Navigate(more)
				c.Invalidate()
			}
		}
	})
	ui.Key(c, title, func() {
		ui.ScrollH(c, func() {
			ui.Row(c, func() {
				for _, m := range movies[:min(28, len(movies))] {
					a.card(c, m, wide, 0)
				}
			}, layout.Gap(16), layout.Padding(geom.Insets{Bottom: 8}))
		}, layout.H(map[bool]float32{true: 200.75, false: 260}[wide]))
	})
}

func IsChannel(page string) bool { return slices.Contains(categories, page) }

func (a *App) inCategory(category string) []Movie {
	head := slices.DeleteFunc(a.allMovies(), func(m Movie) bool { return m.Category != category })
	seen := map[string]bool{}
	for _, m := range head {
		seen[m.Key] = true
	}
	for _, m := range a.Channels[category] {
		if !seen[m.Key] {
			head = append(head, m)
			seen[m.Key] = true
		}
	}
	return head
}

func (a *App) channel(c *ui.Context) {
	movies := a.inCategory(a.Page)
	title := a.Page
	if title == "剧集" {
		title = "电视剧"
	}
	count := len(a.State.Sources)
	if a.Preview {
		count = 4
	}
	a.pageHead(c, title, fmt.Sprintf("已汇集 %d 个片源", count), nil)
	tags := []string{"全部"}
	for _, m := range movies {
		for _, tag := range strings.Split(m.Tags, " · ") {
			if tag != "" && !slices.Contains(tags, tag) && len(tags) < 24 {
				tags = append(tags, tag)
			}
		}
	}
	ui.Div(c, layout.PadVH(13, 17), layout.Margin(geom.Insets{Top: 8})).Radius(14).Border(1, a.p.line).Bg(a.p.panel).Body(func() {
		a.filterRow(c, "类型", tags)
		a.filterRow(c, "地区", []string{"全部", "内地", "美国", "韩国", "日本", "英国", "台湾"})
		a.filterRow(c, "年份", []string{"全部", "2026", "2025", "2024", "更早"})
		a.filterRow(c, "排序", []string{"综合", "最新", "最热", "评分"})
	})
	movies = slices.DeleteFunc(movies, func(m Movie) bool {
		return a.filter["类型"] != "" && a.filter["类型"] != "全部" && !strings.Contains(m.Tags, a.filter["类型"]) ||
			a.filter["地区"] != "" && a.filter["地区"] != "全部" && m.Area != a.filter["地区"] ||
			a.filter["年份"] != "" && a.filter["年份"] != "全部" && m.Year != a.filter["年份"] &&
				!(a.filter["年份"] == "更早" && m.Year != "" && m.Year < "2024")
	})
	switch a.filter["排序"] {
	case "最新":
		slices.SortStableFunc(movies, func(x, y Movie) int { return strings.Compare(y.Year, x.Year) })
	case "评分", "最热":
		slices.SortStableFunc(movies, func(x, y Movie) int {
			if x.Score > y.Score {
				return -1
			}
			if x.Score < y.Score {
				return 1
			}
			return 0
		})
	}
	if len(movies) == 0 {
		message := "没有符合条件的影片"
		if a.ChannelBusy || a.HomeBusy {
			message = "正在读取分类…"
		}
		a.empty(c, message)
		return
	}
	a.grid(c, movies, false)
}

func (a *App) filterRow(c *ui.Context, name string, values []string) {
	ui.Row(c, func() {
		label(c, name, 12, a.p.subtle).Layout(layout.W(46))
		for i, v := range values {
			if a.chip(c, v, a.filter[name] == v || i == 0 && a.filter[name] == "") {
				a.filter[name] = v
				c.Invalidate()
			}
		}
	}, layout.WrapItems(), layout.Middle(), layout.Gap(6), layout.PadVH(5, 0))
}

func (a *App) chip(c *ui.Context, s string, active bool) bool {
	b := ui.Div(c, layout.H(26), layout.PadVH(0, 11), layout.Center(), layout.Shrink(0)).Radius(13)
	col := a.p.muted
	if active {
		b.Bg(opacity(a.p.accent, 41))
		col = a.p.accent
	} else if b.Hovered() {
		b.Bg(a.p.hover)
	}
	b.Body(func() {
		title := label(c, s, 12, col).NoWrap()
		if active {
			title.Weight(text.Semibold)
		}
	})
	return b.Clicked()
}

func (a *App) pill(c *ui.Context, s string, accent bool) {
	fg, bg := a.p.muted, a.p.field
	if accent {
		fg, bg = a.p.accent, opacity(a.p.accent, 46)
	}
	ui.Div(c, layout.H(22), layout.PadVH(0, 8), layout.Center()).Radius(6).Bg(bg).Body(func() { heading(c, s, 11, fg).NoWrap() })
}

func (a *App) heroPill(c *ui.Context, caption string, active bool) {
	fg, bg := white, opacity(white, 36)
	if active {
		fg, bg = a.p.ink, a.p.accent
	}
	ui.Div(c, layout.H(22), layout.PadVH(0, 8), layout.Center()).Radius(6).Bg(bg).Body(func() {
		label(c, caption, 11, fg).Weight(text.Semibold).NoWrap()
	})
}

func (a *App) grid(c *ui.Context, movies []Movie, wide bool) {
	available := c.Size().W - sideWidth - 2*pageInset
	minWidth := float32(150)
	if wide {
		minWidth = 230
	}
	count := max(1, int((available+18)/(minWidth+18)))
	width := (available - float32(count-1)*18) / float32(count)
	ui.Column(c, func() {
		for start := 0; start < len(movies); start += count {
			ui.Row(c, func() {
				for _, m := range movies[start:min(start+count, len(movies))] {
					a.card(c, m, wide, width)
				}
			}, layout.Gap(18))
		}
	}, layout.Gap(24), layout.Padding(geom.Insets{Top: 22}))
}

func (a *App) card(c *ui.Context, m Movie, wide bool, width float32) {
	if width < 1 {
		width = 150
		if wide {
			width = 268
		}
	}
	height := width * 1.4
	if wide {
		height = width * 9 / 16
	}
	ui.Key(c, m.Key, func() {
		b := ui.Div(c, layout.W(width), layout.Shrink(0))
		interaction := buttonBox(b, m.Title)
		hover, clicked := interaction.Hovered, interaction.Clicked
		b.Body(func() {
			pic := ui.Div(c, layout.Size(width, height), layout.Dir(layout.Stack)).Radius(10).Clip()
			raise, zoom := float32(0), float32(1)
			shadows := []paint.Shadow{{Spread: 1, Color: a.p.line}}
			if hover {
				raise, zoom = -4, 1.06
				shadows = []paint.Shadow{{Y: 14, Blur: 30, Color: opacity(black, 115)}, {Spread: 1, Color: a.p.border}}
			}
			pic.Transform(geom.Translate(0, c.Anim(pic.ID(), "raise", raise, 250*time.Millisecond))).Shadow(shadows)
			pic.Body(func() {
				img := ui.Div(c, fillBounds(), layout.Dir(layout.Stack))
				img.Scale(c.Anim(img.ID(), "zoom", zoom, 500*time.Millisecond)).Body(func() { a.art(c, m, wide, true, fillBounds()) })
				badge := ""
				from, to := hex(0xff5a36), hex(0xff9a3c)
				switch {
				case m.Score >= 9:
					badge = "爆款"
				case a.Preview && strings.HasPrefix(m.Key, "preview:") && strings.Contains(m.Notes, "更新"):
					id, _ := strconv.Atoi(strings.TrimPrefix(m.Key, "preview:"))
					before, after, ok := strings.Cut(m.Notes, "/")
					if ok && id%3 == 0 && strings.TrimPrefix(strings.TrimSpace(before), "更新至 ") != strings.TrimSuffix(strings.TrimSpace(after), " 集") {
						badge, from, to = "今日更新", hex(0x19b37a), hex(0x3fd69b)
					}
				}
				if badge != "" && !wide && m.Category != "本地" {
					ui.Div(c, layout.Abs(6, 6, layout.Unset, layout.Unset), layout.H(19), layout.PadVH(0, 6), layout.Center()).
						Radius(5).Paint(func(l *paint.List, r geom.Rect) { gradient(l, r, 5, from, to) }).
						Body(func() { heading(c, badge, 10.5, white).NoWrap() })
				}
				if m.Notes != "" && wide {
					ui.Div(c, layout.Abs(10, layout.Unset, layout.Unset, 10), layout.H(44)).Radius(9).Bg(opacity(white, 15)).Body(func() {
						label(c, m.Notes, 11.5, white).Stroke(.7, opacity(black, 161)).Ellipsis()
					})
				} else if m.Notes != "" {
					ui.Div(c, layout.Abs(0, layout.Unset, 0, 0), layout.Padding(geom.Insets{Top: 22, Right: 8, Bottom: 7, Left: 8})).Paint(func(l *paint.List, r geom.Rect) {
						l.LinearStops(r, geom.Radii{}, geom.Pt(r.X, r.Y), geom.Pt(r.X, r.Bottom()),
							paint.Stop{Offset: 0, Color: opacity(black, 0)}, paint.Stop{Offset: 1, Color: opacity(black, 191)})
					}).Body(func() {
						label(c, m.Notes, 11, opacity(white, 224)).Ellipsis()
					})
				}
				if wide && m.Progress > 0 {
					ui.Div(c, layout.Abs(0, layout.Unset, 0, 0), layout.H(3), layout.Dir(layout.Stack)).Bg(opacity(white, 46)).Body(func() {
						ui.Div(c, layout.Abs(0, 0, layout.Unset, 0), layout.W(width*m.Progress)).Bg(a.p.accent)
					})
				}
				if m.Score > 0 && !wide {
					heading(c, fmt.Sprintf("%.1f", m.Score), 15, hex(0xffc857)).Weight(text.Weight(800)).LineHeight(15).Italic().Layout(layout.Abs(layout.Unset, layout.Unset, 6, 4))
				}
				if hover {
					ui.Div(c, fillBounds(), layout.Center()).Bg(opacity(black, 46)).Body(func() {
						ui.Div(c, layout.Size(44, 44), layout.Center()).Radius(22).Bg(a.p.accent).Body(func() { ui.Icon(c, lucide.Play).Size(20).Color(a.p.ink) })
					})
				}
			})
			col := a.p.text
			if hover {
				col = a.p.accent
			}
			label(c, m.Title, 13.5, col).Weight(text.Semibold).Ellipsis().Layout(layout.Margin(geom.Insets{Top: 9, Bottom: 3}))
			desc := m.Description
			if desc == "" || wide && !a.Preview {
				desc = movieMeta(m)
			}
			label(c, desc, 11.5, a.p.subtle).Ellipsis()
		})
		if clicked {
			a.OpenMovie(m)
			c.Invalidate()
		}
	})
}

func (a *App) art(c *ui.Context, m Movie, land, title bool, opts ...layout.Option) {
	var shared image.Image
	if a.previewArt != nil {
		shared = a.previewArt(m, land, title)
	}
	ui.Div(c, append(opts, layout.Dir(layout.Stack))...).Radius(7).Clip().Paint(func(l *paint.List, r geom.Rect) {
		remote := shared
		if remote == nil {
			remote = a.Posters[m.Poster]
		}
		if remote == nil && m.Poster != "" && a.Poster != nil {
			remote = a.Poster(m.Poster)
		}
		if remote != nil {
			src := remote.Bounds()
			scale := max(r.W/float32(src.Dx()), r.H/float32(src.Dy()))
			w, h := float32(src.Dx())*scale, float32(src.Dy())*scale
			l.Clip(r, geom.Rad(7))
			l.DrawImage(remote, geom.R(r.X+(r.W-w)/2, r.Y+(r.H-h)/2, w, h), geom.Radii{})
			l.Pop()
			return
		}
		drawPoster(l, r, m)
	}).Body(func() {
		if title && shared == nil && (a.Preview || m.Poster == "") {
			t := m.Title
			if !land {
				chars := []rune(t)
				if len(chars) > 6 {
					chars = chars[:6]
				}
				lines := make([]string, len(chars))
				for i, ch := range chars {
					lines[i] = string(ch)
				}
				t = strings.Join(lines, "\n")
				heading(c, t, 19, white).LineHeight(21).Layout(layout.Abs(layout.Unset, 22, 12, layout.Unset))
			} else {
				heading(c, t, 22, white).Ellipsis().Layout(layout.Abs(12, layout.Unset, 12, 23))
			}
		}
	})
}

// serifTitle draws the prototype's display face and tracking using Tango's text shaper.
func serifTitle(l *paint.List, r geom.Rect, title string, size, tracking float32, right bool) {
	style := text.Style{Size: size, LineHeight: size * 1.1, Weight: text.Weight(900), FontFamily: "Songti SC, STSong, Noto Serif SC, SimSun, serif"}
	shaped := text.Shape(title, style, text.Options{NoWrap: true})
	width := shaped.Width + tracking*float32(len(shaped.Glyphs))
	x := r.X
	if right {
		x = r.Right() - width
	}
	l.Clip(r, geom.Radii{})
	defer l.Pop()
	for i, glyph := range shaped.Glyphs {
		offset := x + float32(i)*tracking
		l.Glyphs(geom.Pt(offset, r.Y), []paint.Glyph{glyph}, white)
	}
}

func drawPoster(l *paint.List, r geom.Rect, m Movie) {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(m.Key + m.Title))
	seed := int(hash.Sum32() % 233280)
	rnd := func() float32 { seed = (seed*9301 + 49297) % 233280; return float32(seed) / 233280 }
	hue := m.Hue
	if hue == 0 {
		hue = int(hash.Sum32() % 360)
	}
	kind := m.Art
	if kind == "" {
		kind = []string{"moon", "mount", "city", "wave", "bloom"}[hash.Sum32()%5]
	}
	top, mid, end := 22, 48, 66
	if kind == "moon" {
		top, mid, end = 10, 24, 34
	}
	y0 := geom.Pt(r.X, r.Y)
	y1 := geom.Pt(r.X, r.Bottom())
	l.Clip(r, geom.Rad(7))
	defer l.Pop()
	l.LinearStops(r, geom.Radii{}, y0, y1, paint.Stop{Offset: 0, Color: hsl(hue, 55, top)},
		paint.Stop{Offset: .65, Color: hsl(hue+25, 60, mid)}, paint.Stop{Offset: 1, Color: hsl(hue+50, 70, end)})
	sx, sy := r.X+r.W*(.25+rnd()*.5), r.Y+r.H*(.18+rnd()*.22)
	sr := min(r.W, r.H) * (.13 + rnd()*.06)
	if kind == "moon" {
		for range 40 {
			x, y := r.X+rnd()*r.W, r.Y+rnd()*r.H*.6
			l.Fill(geom.R(x, y, 1.3, 1.3), geom.Rad(.7), opacity(white, uint8(70+rnd()*150)))
		}
	}
	for i := 12; i > 0; i-- {
		radius := sr * 2.4 * float32(i) / 12
		l.Fill(geom.R(sx-radius, sy-radius, 2*radius, 2*radius), geom.Rad(radius), opacity(hsl(hue+40, 100, 74), uint8(4+(12-i)*2)))
	}
	if kind == "moon" || kind == "mount" {
		l.Fill(geom.R(sx-sr, sy-sr, 2*sr, 2*sr), geom.Rad(sr), hsl(hue+40, 80, 90))
	}
	switch kind {
	case "moon", "city":
		for row := range 2 {
			for x := r.X; x < r.Right(); {
				w, h := r.W*(.035+rnd()*.075), r.H*(.14+rnd()*.34)
				y := r.Bottom() - h - float32(1-row)*r.H*.08
				l.Fill(geom.R(x, y, w, r.Bottom()-y), geom.Radii{}, hsl(hue, 35, 15-7*row))
				if row == 1 {
					for wy := y + 5; wy < r.Bottom()*.999; wy += 8 {
						for wx := x + 3; wx < x+w-2; wx += 6 {
							if rnd() > .66 {
								l.Fill(geom.R(wx, wy, 2, 3), geom.Radii{}, opacity(hsl(hue+45, 100, 72), 152))
							}
						}
					}
				}
				x += w + 2
			}
		}
	case "bloom":
		for range 32 {
			d := 3 + min(r.W, r.H)*rnd()*.24
			x, y := r.X+rnd()*r.W, r.Y+rnd()*r.H
			l.Fill(geom.R(x, y, d, d), geom.Rad(d/2), opacity(hsl(hue+int(rnd()*60)-30, 90, 75), uint8(20+rnd()*85)))
		}
	default:
		for k := range 5 {
			base := r.Y + r.H*(.5+float32(k)*.105)
			p := paint.NewPath().MoveTo(r.X, r.Bottom()).LineTo(r.X, base)
			for i := 1; i <= 24; i++ {
				y := base - r.H*rnd()*.22
				if kind == "wave" {
					y = base + r.H*.055*float32(math.Sin(float64(i)*.47+float64(k)))
				}
				p.LineTo(r.X+r.W*float32(i)/24, y)
			}
			p.LineTo(r.Right(), r.Bottom()).Close()
			l.Path(p, opacity(hsl(hue+k*5, 52, 44-k*8), uint8(95+k*35)))
		}
	}
	l.LinearStops(r, geom.Radii{}, y0, y1, paint.Stop{Offset: .55, Color: opacity(black, 0)}, paint.Stop{Offset: 1, Color: opacity(black, 166)})
}

func hsl(h, s, l int) theme.Color {
	h = (h%360 + 360) % 360
	sat, lit := float64(s)/100, float64(l)/100
	f := func(n float64) uint8 {
		k := math.Mod(n+float64(h)/30, 12)
		a := sat * min(lit, 1-lit)
		return uint8(math.Round(255 * (lit - a*max(-1, min(k-3, 9-k, 1)))))
	}
	return theme.Color{R: f(0), G: f(8), B: f(4), A: 255}
}

func (a *App) movieForEntry(e store.Entry) Movie {
	movie := Movie{Key: e.Key, Title: e.Title, Site: e.SiteID, ID: e.VideoID, Poster: e.Poster, Notes: "第 " + strconv.Itoa(e.Episode+1) + " 集"}
	for _, item := range a.allMovies() {
		if item.Key == e.Key {
			movie = item
			break
		}
	}
	if e.Duration > 0 {
		movie.Progress = float32(min(1, max(0, e.Position/e.Duration)))
	}
	return movie
}
