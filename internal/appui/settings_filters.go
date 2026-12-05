package appui

import (
	"slices"
	"strings"

	"github.com/tangoui/yingxia-player/internal/filters"
	"github.com/tangoui/yingxia-player/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/layout"
)

const channelFiltersPage = "channel-filters"

type filterEditor struct {
	channel, dimension, value, draft string
}

func (a *App) settingsFilters(c *ui.Context) {
	editor := &a.filterEditor
	if editor.channel == "" {
		editor.channel = categories[0]
	}
	channel := editor.channel
	ui.Row(c, func() {
		for _, candidate := range categories {
			ui.Key(c, candidate, func() {
				title := candidate
				if title == "剧集" {
					title = "电视剧"
				}
				if a.namedChip(c, title, candidate == channel, "编辑"+title+"筛选") && candidate != channel {
					*editor = filterEditor{channel: candidate}
					c.Invalidate()
				}
			})
		}
		ui.Spacer(c)
		if a.textButton(c, "恢复默认", nil, 28, a.p.field, a.p.text) {
			if a.Update(func(s *store.State) {
				prefs := &s.Preferences.ChannelFilters
				delete(prefs.Channels, channel)
				if len(prefs.Channels) == 0 {
					*prefs = filters.Preferences{}
				}
			}) {
				*editor = filterEditor{channel: channel}
				a.Message("已恢复当前频道的默认筛选")
				c.Invalidate()
			}
		}
	}, layout.Gap(6), layout.Middle(), layout.WrapItems(), layout.PadVH(12, 0))

	dims := a.channelDimensions(channel)
	rules := a.channelFilterRules(channel, dims)
	for index, dim := range dims {
		ui.Key(c, dim.Key, func() {
			a.row(c, dim.Name, "", func() {
				ui.Row(c, func() {
					if a.textButton(c, dimAction(editor.dimension == dim.Key), nil, 28, a.p.field, a.p.text) {
						next := dim.Key
						if editor.dimension == dim.Key {
							next = ""
						}
						*editor = filterEditor{channel: channel, dimension: next}
						c.Invalidate()
					}
					if target := a.moveFilter(c, dim.Name, index, len(dims)); target != index {
						rules[index], rules[target] = rules[target], rules[index]
						a.saveChannelFilters(c, channel, rules)
					}
					visible := !dim.Hidden
					if a.toggleSwitch(c, "显示"+dim.Name, &visible, a.p.border) {
						rules[index].Hidden = !visible
						a.saveChannelFilters(c, channel, rules)
					}
				}, layout.WrapItems(), layout.Middle(), layout.Gap(6))
			})
			if editor.dimension == dim.Key {
				a.settingsFilterValues(c, dim, func(values []string) bool {
					rules[index].Values = values
					return a.saveChannelFilters(c, channel, rules)
				})
			}
		})
	}
}

func dimAction(open bool) string {
	if open {
		return "收起取值"
	}
	return "编辑取值"
}

func (a *App) channelFilterRules(channel string, dims []filters.Dimension) []filters.Rule {
	saved := a.State.Preferences.ChannelFilters.Channels[channel]
	rules := make([]filters.Rule, 0, max(len(dims), len(saved)))
	for _, dim := range dims {
		rule := filters.Rule{Key: dim.Key, Hidden: dim.Hidden}
		if i := slices.IndexFunc(saved, func(rule filters.Rule) bool { return rule.Key == dim.Key }); i >= 0 {
			rule.Values = saved[i].Values
		}
		rules = append(rules, rule)
	}
	for _, rule := range saved {
		if !slices.ContainsFunc(dims, func(dim filters.Dimension) bool { return dim.Key == rule.Key }) {
			rules = append(rules, rule)
		}
	}
	return rules
}

func (a *App) saveChannelFilters(c *ui.Context, channel string, rules []filters.Rule) bool {
	saved := a.Update(func(s *store.State) {
		prefs := &s.Preferences.ChannelFilters
		prefs.Version = filters.Version
		if prefs.Channels == nil {
			prefs.Channels = make(map[string][]filters.Rule)
		}
		prefs.Channels[channel] = rules
	})
	c.Invalidate()
	return saved
}

func (a *App) moveFilter(c *ui.Context, name string, index, count int) int {
	target := index
	for _, step := range []struct {
		caption string
		delta   int
	}{{"上移", -1}, {"下移", 1}} {
		next := index + step.delta
		button := ui.Div(c, layout.H(28), layout.PadVH(0, 9), layout.Center()).Radius(9).Bg(a.p.field)
		color := a.p.subtle
		if next >= 0 && next < count {
			color = a.p.text
			hit := buttonBox(button, step.caption+name)
			if hit.Hovered || hit.FocusVisible {
				color = a.p.accent
			}
			if hit.Clicked {
				target = next
			}
		}
		button.Body(func() { label(c, step.caption, 12, color).NoWrap() })
	}
	return target
}

func (a *App) settingsFilterValues(c *ui.Context, dim filters.Dimension, save func([]string) bool) {
	editor := &a.filterEditor
	ui.Div(c, layout.PadVH(11, 12), layout.Gap(9), layout.MinW(0)).Radius(10).Bg(a.p.field).Body(func() {
		ui.Row(c, func() {
			for _, value := range dim.Values {
				ui.Key(c, value, func() {
					if a.namedChip(c, value, editor.value == value, "选择取值"+value) {
						editor.value = value
						c.Invalidate()
					}
				})
			}
			if len(dim.Values) == 0 {
				label(c, tr(c, "暂无取值"), 12, a.p.subtle)
			}
		}, layout.WrapItems(), layout.Gap(5), layout.Middle())
		ui.Row(c, func() {
			input := ui.Input(c, &editor.draft).Placeholder(tr(c, "新增取值")).A11yLabel(tr(c, "新增")+dim.Name+"取值").MaxLength(40).
				Layout(layout.W(130), layout.H(28))
			if a.textButton(c, "添加", nil, 28, a.p.panel, a.p.text) || input.Submitted() {
				value := strings.TrimSpace(editor.draft)
				if value != "" && save(append(slices.Clone(dim.Values), value)) {
					editor.draft, editor.value = "", value
				}
			}
			index := slices.Index(dim.Values, editor.value)
			if index < 0 {
				return
			}
			if target := a.moveFilter(c, editor.value, index, len(dim.Values)); target != index {
				values := slices.Clone(dim.Values)
				values[index], values[target] = values[target], values[index]
				save(values)
			}
			if a.textButton(c, "移除取值", nil, 28, a.p.panel, a.p.text) {
				values := slices.Delete(append([]string{}, dim.Values...), index, index+1)
				if save(values) {
					editor.value = ""
				}
			}
		}, layout.WrapItems(), layout.Gap(6), layout.Middle())
	})
}
