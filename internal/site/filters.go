package site

import (
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A malformed optional filter should not make the rest of the catalogue unreadable.
func decodeFilters(data json.RawMessage) map[string][]Filter {
	var categories map[string]json.RawMessage
	if json.Unmarshal(data, &categories) != nil {
		return nil
	}
	filters := make(map[string][]Filter)
	for id, raw := range categories {
		var dimensions []json.RawMessage
		if json.Unmarshal(raw, &dimensions) != nil {
			continue
		}
		keys := make(map[string]bool)
		for _, item := range dimensions {
			var dim struct {
				Key    string            `json:"key"`
				Name   string            `json:"name"`
				Values []json.RawMessage `json:"value"`
			}
			if json.Unmarshal(item, &dim) != nil {
				continue
			}
			key, name := strings.TrimSpace(dim.Key), strings.TrimSpace(dim.Name)
			if !filterText(key, 80) || !filterText(name, 32) || keys[key] {
				continue
			}
			filter := Filter{Key: key, Name: name}
			seen := make(map[string]bool)
			for _, raw := range dim.Values {
				var value struct {
					Name  string `json:"n"`
					Value scalar `json:"v"`
				}
				if json.Unmarshal(raw, &value) != nil {
					continue
				}
				label, code := strings.TrimSpace(value.Name), string(value.Value)
				if label == "全部" || label == "不限" || !filterText(label, 40) || !filterText(code, 160) || seen[code] {
					continue
				}
				filter.Values = append(filter.Values, FilterValue{Name: label, Value: code})
				seen[code] = true
			}
			if len(filter.Values) != 0 {
				filters[id] = append(filters[id], filter)
				keys[key] = true
			}
		}
	}
	return filters
}

func filterText(value string, maxRunes int) bool {
	return strings.TrimSpace(value) != "" && utf8.RuneCountInString(value) <= maxRunes &&
		strings.IndexFunc(value, unicode.IsControl) < 0
}
