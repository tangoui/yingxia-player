// Package appui builds Yingxia's application pages with native Tango widgets.
package appui

import (
	"image"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/filters"
	"github.com/tangoui/yingxia-player/internal/iptv"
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
)

type Movie struct {
	Progress                                                                 float32
	References                                                               []Reference
	Key, Title, Category, Year, Area, Tags, Notes, Description, Cast, Poster string
	Site, ID, EpisodeStatus                                                  string
	EpisodeCount                                                             int
	Score                                                                    float64
	Hue                                                                      int
	Art                                                                      string
	Routes                                                                   []Route
}

type Reference struct {
	SiteID, VideoID, SiteName string
}

type Route struct {
	Site, Name string
	Episodes   []Episode
}

type Episode struct {
	Name, Address string
	Headers       map[string]string
}

type PlaybackRequest = playback.Request

// PlayerSurface is the injection point for the Tango video component in P5.
type PlayerSurface interface {
	Draw(*ui.Context, PlaybackRequest, ...layout.Option)
}

type Actions struct {
	Copy         func(value string) error
	Channel      func(string)
	ClearImages  func()
	Keys         func()
	Pin          func()
	Import       func(kind, address, name string)
	CancelImport func()
	Reload       func()
	Search       func(string)
	CancelSearch func()
	Detail       func(Movie)
	Backup       func(importing bool)
	Choose       func(kind string)
	FullScreen   func(bool)
	Theme        func(light bool, accent string)
	CloseWindow  func()
	LoginStatus  func() (bool, error)
	Login        func(bool) error
	HTTPClient   func() (*http.Client, error)
	Follow       func()
	Language     func()
	OpenData     func() error
	CheckUpdate  func(manual bool)
}

type SourceHealth struct {
	OK, Total int
	Error     string
}

type App struct {
	LiveChannels                                                []iptv.Channel
	LiveBusy                                                    bool
	LiveStatus                                                  string
	liveListGroup                                               string
	ChannelBusy                                                 bool
	ChannelRemote, ChannelRemoteSort                            bool
	ChannelStatus                                               string
	ChannelFiltered                                             []Movie
	ChannelDimensions                                           map[string][]filters.Dimension
	Channels                                                    map[string][]Movie
	LocalFolder                                                 string
	DataDirectory                                               string
	UpdateStatus                                                string
	UpdateBusy                                                  bool
	searchAt                                                    time.Time
	PlaybackClose                                               func()
	Store                                                       *store.Store
	Actions                                                     Actions
	Video                                                       PlayerSurface
	State                                                       store.State
	Page, Settings                                              string
	Modal, ImportKind                                           string
	Address, SourceName, Link, Referer, UserAgent               string
	ImportBusy, ImportDone, Advanced, SearchOpen, Notifications bool
	Unread                                                      bool
	Query, QueryDone                                            string
	Results                                                     []Movie
	SearchBusy, HomeBusy, DetailBusy                            bool
	SearchStatus, HomeStatus, DetailStatus, ImportStatus        string
	Recommended, Latest, Local                                  []Movie
	Health                                                      map[string]SourceHealth
	PosterFrame                                                 func()
	Poster                                                      func(string) image.Image
	Preview, DesktopCaption                                     bool
	Toast                                                       string
	Player                                                      *playerState

	previewArt                      func(Movie, posterVariant) image.Image
	previewFrame                    image.Image
	captionFrame                    ui.WindowFrame
	hiddenContinue                  map[string]bool
	visualBounds                    func(string, ui.ID)
	settingsJump, keyword           string
	settingsScrolled                bool
	p                               palette
	navBack, navForward             []string
	filter                          filters.Selection
	filterEditor                    filterEditor
	focusSearch, focusDialog        bool
	hero                            int
	heroAt, heroPausedAt            time.Time
	liveChannel, liveGroup, liveDay int
	liveQuery                       string
	liveStars                       map[int]bool
	toastUntil                      time.Time
	resultCategory, rankCategory    string
	playbackGeneration              uint64
	loginStatus                     *bool
}

func New(s *store.Store) *App {
	a := &App{Store: s, State: s.Snapshot(), Page: "home", Settings: "general",
		Health: map[string]SourceHealth{}, liveStars: map[int]bool{},
		filter: filters.Selection{}, resultCategory: "全部"}
	if !a.State.Preferences.Started {
		a.Page = "welcome"
	} else {
		switch a.State.Preferences.Options["启动时打开"] {
		case "本地视频":
			a.Page = "local"
		case "直播":
			a.Page = "live"
		case "上次离开的页面":
			if last := a.State.Preferences.Options["lastPage"]; last != "" {
				a.Page = last
			}
		}
	}
	return a
}

func (a *App) Refresh() {
	a.State = a.Store.Snapshot()
	if a.Actions.Theme != nil {
		a.Actions.Theme(a.State.Preferences.Theme == "light", a.State.Preferences.Accent)
	}
}

func (a *App) Update(fn func(*store.State)) bool {
	if err := a.Store.Update(fn); err != nil {
		a.Message(err.Error())
		return false
	}
	a.State = a.Store.Snapshot()
	return true
}

func (a *App) Message(s string) {
	a.Toast, a.toastUntil = s, time.Now().Add(2600*time.Millisecond)
}

func (a *App) Navigate(page string) {
	if a.Page != page {
		a.navBack = append(a.navBack, a.Page)
		a.navForward = nil
		a.show(page)
	}
}

func (a *App) show(page string) {
	a.Page, a.Notifications, a.hero = page, false, 0
	if page == "settings" {
		a.settingsJump = ""
		if a.Settings != "general" {
			a.settingsJump = a.Settings
		}
		a.settingsScrolled = false
	}
	a.heroAt, a.heroPausedAt = time.Time{}, time.Time{}
	clear(a.filter)
	if a.Actions.Channel != nil {
		a.Actions.Channel(page)
	}
	if !a.State.Preferences.Started || a.State.Preferences.Options["启动时打开"] == "上次离开的页面" {
		a.Update(func(s *store.State) {
			s.Preferences.Started = true
			if page != "results" && page != "welcome" {
				s.Preferences.Options["lastPage"] = page
			}
		})
	}
}

func (a *App) move(back bool) {
	from, to := &a.navBack, &a.navForward
	if !back {
		from, to = to, from
	}
	if n := len(*from); n > 0 {
		page := (*from)[n-1]
		*from, *to = (*from)[:n-1], append(*to, a.Page)
		a.show(page)
	}
}

func (a *App) OpenSearch() {
	a.SearchOpen, a.focusSearch = true, true
	a.Notifications = false
}

func (a *App) openModal(kind string) {
	a.Modal, a.focusDialog = kind, true
	a.ImportBusy, a.ImportDone, a.Advanced = false, false, false
	a.Address, a.SourceName, a.Link, a.Referer, a.UserAgent, a.ImportStatus = "", "", "", "", "", ""
	a.ImportKind = "vod"
}

func (a *App) closeModal() {
	if a.Modal == "import" && a.ImportBusy && a.Actions.CancelImport != nil {
		a.Actions.CancelImport()
	}
	a.Modal, a.ImportBusy = "", false
}

func (a *App) runSearch(q string) {
	q = strings.TrimSpace(q)
	if q == "" {
		return
	}
	a.Query = q
	a.SearchOpen = false
	a.searchAt = time.Time{}
	a.resultCategory = "全部"
	a.Navigate("results")
	a.Update(func(s *store.State) {
		s.Queries = slices.DeleteFunc(s.Queries, func(value string) bool { return value == q })
		s.Queries = append([]string{q}, s.Queries...)
		s.Queries = s.Queries[:min(10, len(s.Queries))]
	})
	if a.Preview {
		a.Results = a.matches(q)
		a.QueryDone = q
	} else if a.Actions.Search != nil && (a.QueryDone != q || a.SearchBusy) {
		a.Actions.Search(q)
	}
}

func (a *App) Draw(c *ui.Context) {
	if a.PosterFrame != nil {
		a.PosterFrame()
	}
	ui.ConfigProvider(c).Locale(a.Locale()).Body(func() { a.draw(c) })
}

func (a *App) draw(c *ui.Context) {
	prefs := a.State.Preferences
	light := prefs.Theme == "light" || prefs.Theme == "system" && !c.Theme.Dark
	a.p = colors(light, prefs.Accent)
	ui.StackBox(c, func() {
		if a.Player == nil || a.Player.mini {
			ui.Row(c, func() {
				a.sidebar(c)
				ui.Column(c, func() {
					a.top(c)
					ui.Key(c, a.Page, func() {
						if a.Page == "settings" {
							a.settings(c)
							return
						}
						ui.Scroll(c, func() {
							if a.Page == "welcome" {
								a.welcome(c)
								return
							}
							bottom := float32(40)
							switch a.Page {
							case "live":
								bottom = 22
							}
							page := a.measuredBox(c, ".page", layout.Padding(geom.Insets{Top: 4, Left: pageInset, Right: pageInset, Bottom: bottom}))
							motion := c.AnimFrom(page.ID(), "open", 0, 1, pageTransition)
							page.Opacity(motion).Transform(geom.Translate(0, 6*(1-motion))).Body(func() { a.renderPage(c) })
						}, layout.Fill())
					})
				}, layout.Fill())
			}, fillBounds())
		}
		if a.Player != nil {
			a.player(c)
		}
		a.closedOverlayFrames(c)
	}, layout.Fill()).Bg(a.p.bg)
	if a.Notifications {
		a.notificationPanel(c)
	}
	if a.SearchOpen {
		a.searchOverlay(c)
	}
	if a.Modal != "" {
		a.modal(c)
	}
	if a.Toast != "" {
		if c.Now().Before(a.toastUntil) {
			ui.Overlay(c, ui.OverlayOptions{Place: ui.ScreenCenter, ShiftY: c.Size().H/2 - 54}, func() {
				ui.Div(c, layout.PadVH(11, 18)).Radius(12).Bg(hex(0x181a20)).Border(1, opacity(white, 20)).Body(func() {
					label(c, tr(c, a.Toast), 13, white)
				})
			})
			c.WakeAt(a.toastUntil)
		} else {
			a.Toast = ""
		}
	}
}

type navItem struct {
	page, title string
	icon        *icon.Icon
}

var nav = []navItem{
	{"home", "精选", iconHome}, {"剧集", "电视剧", iconTV},
	{"电影", "电影", iconFilm}, {"综艺", "综艺", iconMic},
	{"动漫", "动漫", iconSparkles}, {"纪录片", "纪录片", iconGlobe},
	{"短剧", "短剧", iconBolt}, {"", "我的", nil}, {"live", "直播", iconLive},
	{"follow", "追剧", iconBookmark}, {"history", "观看历史", iconClock},
}

var navFoot = []navItem{
	{"sources", "片源管理", iconDatabase}, {"local", "本地视频", iconFolder},
	{"settings", "设置", iconSettings},
}

func fillBounds() layout.Option { return layout.Abs(0, 0, 0, 0) }

func label(c *ui.Context, s string, size float32, col theme.Color) *ui.Label {
	return ui.Text(c, s).Size(size).Color(col)
}

func heading(c *ui.Context, s string, size float32, col theme.Color) *ui.Label {
	return label(c, s, size, col).Weight(text.Bold)
}

func gradient(l *paint.List, r geom.Rect, radius float32, from, to theme.Color) {
	// A 135-degree CSS gradient projects both opposing corners onto a
	// 45-degree line through the center, including for a wide rectangle.
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	extent := (r.W + r.H) / 4
	l.LinearStops(r, geom.Rad(radius), geom.Pt(cx-extent, cy-extent), geom.Pt(cx+extent, cy+extent),
		paint.Stop{Offset: 0, Color: from}, paint.Stop{Offset: 1, Color: to})
}

func (a *App) mark(c *ui.Context, size, radius float32) {
	ui.Div(c, layout.Size(size, size)).Paint(func(l *paint.List, r geom.Rect) {
		l.DrawImage(lightboxLogo, r, geom.Rad(radius))
	})
}

type actionKind uint8

const (
	ghostButton actionKind = iota
	primaryButton
	glassButton
)

func (a *App) action(c *ui.Context, s string, ic *icon.Icon, primary bool) bool {
	kind := ghostButton
	if primary {
		kind = primaryButton
	}
	return a.styledAction(c, s, ic, kind, false, false)
}

func (a *App) styledAction(c *ui.Context, s string, ic *icon.Icon, kind actionKind, large, disabled bool) bool {
	s = tr(c, s)
	height, padding, font, iconSize := float32(32), float32(14), float32(12.5), float32(18)
	if large {
		height, padding, font = 42, 22, 14
	}
	if ic == iconPlus && !large {
		iconSize = 15
	}
	col, bg := a.p.text, a.p.hover
	radius := height / 2
	box := ui.Div(c, layout.Dir(layout.Row), layout.H(height), layout.Middle(), layout.Gap(6), layout.PadVH(0, padding), layout.Shrink(0), layout.NoStretch()).Radius(radius)
	var interaction ui.Interaction
	if disabled {
		box.A11y(func(node *a11y.Node) {
			node.Role, node.Name = a11y.RoleButton, s
			node.States |= a11y.Disabled
		})
	} else {
		interaction = buttonBox(box, s)
	}
	hover := interaction.Hovered || interaction.FocusVisible
	switch kind {
	case primaryButton:
		col, bg = a.p.ink, a.p.accent
		box.Shadow([]paint.Shadow{{Y: 6, Blur: 18, Color: opacity(a.p.accent, 89)}})
		box.Paint(func(l *paint.List, r geom.Rect) {
			gradient(l, r, radius, a.p.accent, a.p.glow)
			if hover {
				l.Fill(r, geom.Rad(radius), opacity(white, 20))
			}
		})
	case glassButton:
		col, bg = white, theme.Color{}
		glass := opacity(white, 36)
		if hover {
			glass = opacity(white, 56)
		}
		box.Paint(func(l *paint.List, r geom.Rect) {
			l.BackdropBlur(r, geom.Rad(radius), 10)
			l.Fill(r, geom.Rad(radius), glass)
			l.Stroke(r, geom.Rad(radius), 1, opacity(white, 41))
		})
	default:
		if hover {
			bg = a.p.border
		}
	}
	box.Bg(bg)
	scale := float32(1)
	if interaction.Pressed {
		scale = .97
	}
	scale = c.Anim(box.ID(), "press", scale, 120*time.Millisecond)
	box.Scale(scale)
	if disabled {
		box.Opacity(.6)
	}
	box.Body(func() {
		if ic != nil {
			ui.Icon(c, ic).Size(iconSize).Color(col)
		}
		label(c, s, font, col).Weight(text.Semibold).NoWrap()
	})
	return interaction.Clicked
}

func buttonBox(box *ui.Box, name string) ui.Interaction {
	box.A11y(func(node *a11y.Node) {
		node.Role = a11y.RoleButton
		node.Name = name
		node.Actions |= a11y.Press | a11y.Focus
	})
	return box.Focusable(input.CursorPointer)
}

func (a *App) iconButton(c *ui.Context, ic *icon.Icon, name string, size float32, col theme.Color) bool {
	name = tr(c, name)
	box := ui.Div(c, layout.Size(size, size), layout.Shrink(0), layout.Center()).Radius(10)
	interaction := buttonBox(box, name)
	if interaction.Hovered || interaction.FocusVisible {
		box.Bg(a.p.hover)
	}
	box.Body(func() { ui.Icon(c, ic).Size(min(18, size*.65)).Color(col) })
	return interaction.Clicked
}

func (a *App) navRow(c *ui.Context, item navItem) {
	if item.page == "" {
		ui.Div(c, layout.Padding(geom.Insets{Top: 14, Left: 10, Bottom: 6})).Body(func() { label(c, tr(c, item.title), 11, a.p.subtle).LetterSpacing(1) })
		return
	}
	ui.Key(c, item.page, func() {
		row := a.measuredBox(c, ".nav button", layout.Dir(layout.Row), layout.H(38), layout.Middle(), layout.Gap(11), layout.PadVH(0, 12)).Radius(10)
		col, weight := a.p.muted, text.Regular
		interaction := buttonBox(row, tr(c, item.title))
		if a.Page == item.page {
			col, weight = a.p.accent, text.Semibold
			row.Bg(opacity(col, 36))
			row.Paint(func(l *paint.List, r geom.Rect) {
				l.Fill(geom.R(r.X-12, r.Y+10, 3, r.H-20), geom.Radii{TR: 3, BR: 3}, col)
			})
		} else if interaction.Hovered || interaction.FocusVisible {
			row.Bg(a.p.hover)
			col = a.p.text
		}
		row.Body(func() {
			ui.Icon(c, item.icon).Size(18).Color(col)
			label(c, tr(c, item.title), 13, col).Weight(weight)
			if a.Preview && item.page == "follow" {
				ui.Spacer(c)
				ui.Div(c, layout.Size(18, 18), layout.Center()).Bg(a.p.accent).Radius(9).Body(func() { heading(c, "3", 10, a.p.ink) })
			}
		})
		if interaction.Clicked {
			a.Navigate(item.page)
			c.Invalidate()
		}
	})
}

func (a *App) sidebar(c *ui.Context) {
	a.measuredBox(c, ".side", layout.W(sideWidth), layout.Shrink(0), layout.Gap(2), layout.Padding(geom.Insets{Top: 14, Left: 12, Right: 13, Bottom: 12})).
		Bg(a.p.side).Paint(func(l *paint.List, r geom.Rect) { l.Fill(geom.R(r.Right()-1, r.Y, 1, r.H), geom.Radii{}, a.p.line) }).Body(func() {
		if a.Preview && !a.DesktopCaption {
			ui.Row(c, func() { windowLights(c) }, layout.H(30), layout.Gap(8), layout.Padding(geom.Insets{Top: 2, Left: 4}))
		} else if !a.DesktopCaption {
			// Reserve the macOS traffic-light strip; Windows and Linux draw their
			// caption buttons on the right, so the brand sits at the top there.
			ui.Gap(c, 30)
		}
		a.observeBounds(".brand", ui.Row(c, func() {
			a.mark(c, 30, 9)
			ui.Column(c, func() {
				heading(c, tr(c, "影匣"), 17, a.p.text).LetterSpacing(2).LineHeight(23)
				label(c, "YINGXIA", 10, a.p.subtle).LetterSpacing(1).LineHeight(13).Layout(layout.Margin(geom.Insets{Top: 1}))
			})
		}, layout.Middle(), layout.Gap(10), layout.Padding(geom.Insets{Left: 8, Bottom: 16})))
		for _, item := range nav {
			a.navRow(c, item)
		}
		ui.Spacer(c)
		for _, item := range navFoot {
			a.navRow(c, item)
		}
	})
}

func windowLights(c *ui.Context) {
	for _, color := range []theme.Color{hex(0xff5f57), hex(0xfebc2e), hex(0x28c840)} {
		ui.Div(c, layout.Size(12, 12)).Radius(6).Bg(color)
	}
}

func (a *App) top(c *ui.Context) {
	if a.DesktopCaption {
		a.desktopTitleBar(c).Menu(func() { a.topNavigation(c) }).
			Center(func() { a.topSearch(c) }).
			Tools(func() { ui.Row(c, func() { a.topActions(c) }, layout.Middle(), layout.Gap(8)) }).
			Layout(layout.Shrink(0)).Action()
		return
	}
	bar := a.measuredBox(c, ".top", layout.Dir(layout.Row), layout.H(topHeight), layout.PadVH(0, pageInset), layout.Middle(), layout.Gap(8), layout.Shrink(0))
	if a.Page == "settings" && a.settingsScrolled {
		bar.Paint(func(l *paint.List, r geom.Rect) {
			l.Fill(geom.R(r.X, r.Bottom()-1, r.W, 1), geom.Radii{}, a.p.line)
		})
	}
	bar.Body(func() {
		a.topNavigation(c)
		ui.Spacer(c)
		a.topSearch(c)
		ui.Spacer(c)
		a.topActions(c)
	})
}

func (a *App) desktopTitleBar(c *ui.Context) *ui.TitleBarW {
	bar := ui.TitleBar(c).Controls(ui.WindowControlsCaption)
	if a.captionFrame != nil {
		bar.Frame(a.captionFrame)
	} else if frame, ok := c.Window().(ui.WindowFrame); ok && a.Actions.CloseWindow != nil {
		bar.Frame(closeWindowFrame{WindowFrame: frame, close: a.Actions.CloseWindow})
	}
	return bar
}

type closeWindowFrame struct {
	ui.WindowFrame
	close func()
}

func (f closeWindowFrame) CloseWindow() { f.close() }

func (a *App) topNavigation(c *ui.Context) {
	ui.Row(c, func() {
		if a.iconButton(c, iconLeft, "上一页", 30, a.p.muted) {
			a.move(true)
		}
		if a.iconButton(c, iconRight, "下一页", 30, a.p.muted) {
			a.move(false)
		}
		if a.iconButton(c, iconRefresh, "刷新", 30, a.p.muted) && a.Actions.Reload != nil {
			a.Actions.Reload()
		}
	}, layout.Gap(4))
}

func (a *App) topSearch(c *ui.Context) {
	bar := a.measuredBox(c, ".search", layout.Dir(layout.Row), layout.Size(420, 36), layout.Shrink(1), layout.Middle(), layout.PadSE(0, 15, 7), layout.Gap(8)).Radius(18).Bg(a.p.field).Border(1, a.p.line)
	hit := buttonBox(bar, tr(c, "搜索影片、演员、类型"))
	if hit.Hovered || hit.FocusVisible {
		bar.Border(1, a.p.border)
	}
	bar.Body(func() {
		ui.Icon(c, iconSearch).Size(18).Color(a.p.subtle)
		hint := "长安夜行录"
		if len(a.Recommended) > 0 {
			hint = a.Recommended[a.hero%len(a.Recommended)].Title
		} else if !a.Preview {
			hint = tr(c, "影片、演员、类型")
		}
		ui.RichText(c, ui.Span{Text: tr(c, "搜索 "), Color: a.p.subtle}, ui.Span{Text: hint, Color: a.p.muted}).Size(13)
		ui.Spacer(c)
		key := strings.Replace(ui.ShortcutLabel(a.binding(keyBinding{id: "search", value: "CmdOrCtrl+K"})), "⌘K", "⌘ K", 1)
		if a.DesktopCaption && a.captionFrame != nil {
			key = strings.ReplaceAll(key, "⌘", "Ctrl+")
			key = strings.ReplaceAll(key, " ", "")
		}
		a.keyCap(c, key)
	})
	if hit.Clicked {
		a.OpenSearch()
		c.Invalidate()
	}
}

func (a *App) topActions(c *ui.Context) {
	if a.iconButton(c, iconFolder, "本地视频", 34, a.p.muted) {
		a.Navigate("local")
	}
	bell := ui.Div(c, layout.Size(34, 34), layout.Dir(layout.Stack)).Radius(10)
	bellHit := buttonBox(bell, tr(c, "通知"))
	if bellHit.Hovered || bellHit.FocusVisible {
		bell.Bg(a.p.hover)
	}
	bell.Body(func() {
		ui.Div(c, fillBounds(), layout.Center()).Body(func() { ui.Icon(c, iconBell).Size(18).Color(a.p.muted) })
		if a.Unread {
			ui.Div(c, layout.Abs(layout.Unset, 7, 7, layout.Unset), layout.Size(7, 7)).Radius(4).Bg(hex(0xff4d4f))
		}
	})
	if bellHit.Clicked {
		a.Notifications = !a.Notifications
		c.Invalidate()
	}
	if a.action(c, "导入片源", iconPlus, true) {
		a.openModal("import")
		c.Invalidate()
	}
}

func (a *App) keyCap(c *ui.Context, key string) {
	ui.Div(c, layout.PadVH(2, 5), layout.Center()).Radius(5).Bg(a.p.panel).Border(1, a.p.border).Body(func() {
		label(c, key, 10, a.p.subtle).Weight(text.Semibold).NoWrap()
	})
}

func (a *App) pageHead(c *ui.Context, title, sub string, tools func()) {
	ui.Row(c, func() {
		heading(c, tr(c, title), 24, a.p.text).LetterSpacing(1).Weight(text.Weight(800)).LineHeight(33).NoWrap()
		if sub != "" {
			label(c, tr(c, sub), 13, a.p.subtle).Ellipsis().Layout(layout.Shrink(1))
		}
		ui.Spacer(c)
		if tools != nil {
			tools()
		}
	}, layout.Middle(), layout.Gap(12), layout.Padding(geom.Insets{Top: 8}))
}

func (a *App) empty(c *ui.Context, message string) {
	ui.Div(c, layout.Center(), layout.PadVH(80, 12)).Body(func() { label(c, tr(c, message), 13, a.p.subtle) })
}

func (a *App) renderPage(c *ui.Context) {
	switch a.Page {
	case "home":
		a.home(c)
	case "live":
		a.live(c)
	case "history", "follow":
		a.collection(c)
	case "sources":
		a.sources(c)
	case "local":
		a.local(c)
	case "welcome":
		a.welcome(c)
	case "results":
		a.results(c)
	default:
		a.channel(c)
	}
}
