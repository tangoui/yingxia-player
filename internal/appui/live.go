package appui

import (
	"slices"
	"strings"

	"github.com/tangoui/yingxia-player/internal/iptv"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/layout"
)

func (a *App) liveChannels(c *ui.Context) {
	groups := []string{}
	for _, ch := range a.LiveChannels {
		if !slices.Contains(groups, ch.Group) {
			groups = append(groups, ch.Group)
		}
	}
	if a.liveListGroup != "" && !slices.Contains(groups, a.liveListGroup) {
		a.liveListGroup = ""
	}
	ui.Row(c, func() {
		ui.Div(c, layout.W(150), layout.Shrink(0), layout.Pad(8)).Bg(a.p.panel).Radius(14).Border(1, a.p.line).Body(func() {
			ui.Scroll(c, func() {
				if a.chip(c, "全部", a.liveListGroup == "") {
					a.liveListGroup = ""
					c.Invalidate()
				}
				for _, group := range groups {
					ui.Key(c, group, func() {
						if a.chip(c, group, a.liveListGroup == group) {
							a.liveListGroup = group
							c.Invalidate()
						}
					})
				}
			}, layout.Fill())
		})
		ui.Div(c, layout.W(260), layout.Shrink(0), layout.Pad(10)).Bg(a.p.panel).Radius(14).Border(1, a.p.line).Body(func() {
			ui.Input(c, &a.liveQuery).Placeholder(tr(c, "搜索频道")).A11yLabel(tr(c, "搜索频道")).Prefix(iconSearch).Changed()
			query := strings.ToLower(strings.TrimSpace(a.liveQuery))
			channels := slices.DeleteFunc(slices.Clone(a.LiveChannels), func(ch iptv.Channel) bool {
				return (a.liveListGroup != "" && a.liveListGroup != ch.Group) || !strings.Contains(strings.ToLower(ch.Name), query)
			})
			if len(channels) == 0 {
				message := "暂无频道"
				if a.LiveBusy {
					message = "正在读取直播列表…"
				} else if a.LiveStatus != "" {
					message = a.LiveStatus
				}
				a.empty(c, message)
			}
			ui.Scroll(c, func() {
				for i, ch := range channels {
					ui.Key(c, i, func() {
						row := ui.Div(c, layout.H(40), layout.Middle(), layout.PadVH(0, 8)).Radius(8)
						hit := buttonBox(row, ch.Name)
						if hit.Hovered {
							row.Bg(a.p.hover)
						}
						row.Body(func() { label(c, ch.Name, 13, a.p.text).Ellipsis() })
						if hit.Clicked {
							a.openChannel(channels, i)
							c.Invalidate()
						}
					})
				}
			}, layout.Fill())
		})
		ui.Div(c, layout.Fill(), layout.Center(), layout.Gap(14)).Bg(a.p.panel).Radius(14).Border(1, a.p.line).Body(func() {
			ui.Icon(c, iconLive).Size(32).Color(a.p.muted)
			heading(c, tr(c, "直播列表"), 18, a.p.text)
			if a.action(c, "添加直播列表", iconPlus, true) {
				a.openModal("import")
				a.ImportKind = "live"
				c.Invalidate()
			}
		})
	}, layout.Gap(16), layout.H(max(510, c.Size().H-86)))
}

func (a *App) openChannel(channels []iptv.Channel, index int) {
	ch := channels[index]
	episodes := make([]Episode, len(channels))
	for i, item := range channels {
		episodes[i] = Episode{Name: item.Name, Address: item.Address, Headers: item.Headers}
	}
	a.OpenMovie(Movie{Key: "live:" + ch.Address, Title: "直播", Category: "直播", Routes: []Route{{Name: ch.Group, Episodes: episodes}}})
	a.Player.episode = index
}
