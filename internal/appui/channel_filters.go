package appui

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/filters"
)

func (a *App) defaultChannelDimensions(channel string) []filters.Dimension {
	if dims := a.ChannelDimensions[channel]; dims != nil {
		return dims
	}
	return filters.Defaults(channel, time.Now())
}

func (a *App) channelDimensions(channel string) []filters.Dimension {
	return filters.Apply(a.defaultChannelDimensions(channel), a.State.Preferences.ChannelFilters.Channels[channel])
}

func (a *App) ChannelSelection() filters.Selection {
	selected := make(filters.Selection)
	if len(a.filter) == 0 {
		return selected
	}
	for _, dim := range a.channelDimensions(a.Page) {
		if value := a.filter[dim.Key]; !dim.Hidden && slices.Contains(dim.Values, value) {
			selected[dim.Key] = value
		}
	}
	return selected
}

func (m Movie) MatchesFilters(selected filters.Selection) bool {
	listed := 0
	for _, route := range m.Routes {
		listed = max(listed, len(route.Episodes))
	}
	return filters.Matches(filters.Metadata{
		Genre: m.Tags, Area: m.Area, Year: m.Year, Remarks: m.Notes, Explicit: m.EpisodeStatus,
		Episodes: m.EpisodeCount, Listed: listed,
	}, selected)
}

func SortChannelMovies(movies []Movie, sort string) {
	switch sort {
	case "最新":
		slices.SortStableFunc(movies, func(x, y Movie) int { return strings.Compare(y.Year, x.Year) })
	case "最早":
		slices.SortStableFunc(movies, func(x, y Movie) int { return strings.Compare(x.Year, y.Year) })
	case "最热", "评分":
		slices.SortStableFunc(movies, func(x, y Movie) int { return cmp.Compare(y.Score, x.Score) })
	case "片名":
		slices.SortStableFunc(movies, func(x, y Movie) int { return strings.Compare(x.Title, y.Title) })
	}
}
