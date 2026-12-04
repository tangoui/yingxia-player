package filters

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const Version = 1

type Preferences struct {
	Version  int               `json:"version"`
	Channels map[string][]Rule `json:"channels,omitempty"`
}

type Rule struct {
	Key    string `json:"key"`
	Hidden bool   `json:"hidden,omitempty"`
	// nil inherits current defaults and source options. An empty list is intentional.
	Values []string `json:"values"`
}

func (p Preferences) Clone() Preferences {
	p.Channels = maps.Clone(p.Channels)
	for channel, rules := range p.Channels {
		rules = slices.Clone(rules)
		for i := range rules {
			rules[i].Values = slices.Clone(rules[i].Values)
		}
		p.Channels[channel] = rules
	}
	return p
}

func (p Preferences) Validate() error {
	if p.Version == 0 && len(p.Channels) == 0 {
		return nil
	}
	if p.Version != Version {
		return fmt.Errorf("不支持的频道筛选设置版本 %d", p.Version)
	}
	for channel, rules := range p.Channels {
		if _, ok := channelDefaults[channel]; !ok || len(rules) > 256 {
			return fmt.Errorf("无效的筛选频道 %q", channel)
		}
		keys := make(map[string]bool)
		for _, rule := range rules {
			if keys[rule.Key] || !validKey(rule.Key) || len(rule.Values) > 512 {
				return fmt.Errorf("无效或重复的筛选维度 %q", rule.Key)
			}
			keys[rule.Key] = true
			values := make(map[string]bool)
			for _, value := range rule.Values {
				key := optionKey(rule.Key, value)
				if !validText(value, 40) || value == "全部" || value == "不限" || rule.Key == Sort && value == "综合" || values[key] {
					return fmt.Errorf("无效或重复的筛选值 %q", value)
				}
				values[key] = true
			}
		}
	}
	return nil
}

func validKey(key string) bool {
	if slices.Contains(knownKeys, key) {
		return true
	}
	source, ok := strings.CutPrefix(key, "source:")
	return ok && validText(source, 80)
}

func validText(value string, length int) bool {
	return value != "" && strings.TrimSpace(value) == value && utf8.RuneCountInString(value) <= length &&
		strings.IndexFunc(value, unicode.IsControl) < 0
}

func Apply(dims []Dimension, rules []Rule) []Dimension {
	result := make([]Dimension, 0, len(dims))
	ordered := make(map[string]bool, len(rules))
	for _, rule := range rules {
		i := slices.IndexFunc(dims, func(dim Dimension) bool { return dim.Key == rule.Key })
		if i < 0 {
			continue
		}
		dim := dims[i]
		dim.Hidden = rule.Hidden
		if rule.Values != nil {
			dim.Values = rule.Values
		}
		result = append(result, dim)
		ordered[rule.Key] = true
	}
	for _, dim := range dims {
		if !ordered[dim.Key] {
			result = append(result, dim)
		}
	}
	return result
}
