package filters

import (
	"slices"
	"strings"

	"github.com/tangoui/yingxia-player/internal/site"
)

type Selection map[string]string

func dimensionKey(filter site.Filter) string {
	for _, field := range []string{filter.Key, filter.Name} {
		switch strings.ToLower(field) {
		case "type", "class", "genre", "category", "类型", "题材", "剧情":
			return Genre
		case "area", "region", "country", "地区", "区域", "国家":
			return Area
		case "year", "release_year", "年份", "年代":
			return Year
		case "status", "state", "状态", "更新状态":
			return Status
		case "episodes", "episode_count", "集数":
			return Episodes
		case "sort", "order", "排序":
			return Sort
		}
	}
	return "source:" + strings.ToLower(filter.Key)
}

func optionKey(key, value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if key == Area {
		return normalizedArea(value)
	}
	return value
}

// Merge retains the channel order and appends source-only dimensions and values in source order.
func Merge(defaults []Dimension, sources ...[]site.Filter) []Dimension {
	dims := slices.Clone(defaults)
	for i := range dims {
		dims[i].Values = slices.Clone(dims[i].Values)
	}
	for _, source := range sources {
		for _, filter := range source {
			key := dimensionKey(filter)
			i := slices.IndexFunc(dims, func(dim Dimension) bool { return dim.Key == key })
			if i < 0 {
				i = len(dims)
				dims = append(dims, Dimension{Key: key, Name: filter.Name})
			}
			for _, option := range filter.Values {
				if key == Sort && option.Name == "综合" {
					continue
				}
				if !slices.ContainsFunc(dims[i].Values, func(value string) bool {
					return optionKey(key, value) == optionKey(key, option.Name)
				}) {
					dims[i].Values = append(dims[i].Values, option.Name)
				}
			}
		}
	}
	return dims
}

// Resolve returns wire values and the local predicates for one provider category.
// A source-only condition excludes categories that do not offer that dimension.
func Resolve(selected Selection, source []site.Filter) (remote map[string]string, local Selection, include bool) {
	for key, value := range selected {
		if value == "" {
			continue
		}
		field, code := sourceValue(key, value, source)
		if field != "" {
			if remote == nil {
				remote = make(map[string]string)
			}
			remote[field] = code
			continue
		}
		if strings.HasPrefix(key, "source:") {
			return nil, nil, false
		}
		if key != Sort {
			if local == nil {
				local = make(Selection)
			}
			local[key] = value
		}
	}
	return remote, local, true
}

func sourceValue(key, value string, source []site.Filter) (string, string) {
	var field, matchingCodeField string
	for _, dim := range source {
		if dimensionKey(dim) != key {
			continue
		}
		if field == "" {
			field = dim.Key
		}
		for _, option := range dim.Values {
			if optionKey(key, option.Name) == optionKey(key, value) {
				return dim.Key, option.Value
			}
			if matchingCodeField == "" && option.Value == value {
				matchingCodeField = dim.Key
			}
		}
	}
	if matchingCodeField != "" {
		return matchingCodeField, value
	}
	if strings.HasPrefix(key, "source:") {
		return field, value
	}
	return "", ""
}
