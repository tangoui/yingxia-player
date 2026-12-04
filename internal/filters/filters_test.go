package filters

import (
	"reflect"
	"testing"
	"time"

	"github.com/tangoui/yingxia-player/internal/site"
)

func TestMergeAndResolveCategoryFilters(t *testing.T) {
	a := []site.Filter{
		{Key: "cate", Name: "类型", Values: []site.FilterValue{{Name: "科幻", Value: "sf"}, {Name: "公路", Value: "road"}}},
		{Key: "audio", Name: "配音", Values: []site.FilterValue{{Name: "国语", Value: "cn"}}},
	}
	b := []site.Filter{{Key: "genre", Name: "题材", Values: []site.FilterValue{{Name: "科幻", Value: "fiction"}}}}
	dims := Merge(Defaults("电影", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)), a, b)
	rules := []Rule{{Key: "source:audio", Hidden: true}, {Key: Year}, {Key: Genre, Values: []string{"公路", "科幻"}}}
	dims = Apply(dims, rules)
	if dims[0].Key != "source:audio" || !dims[0].Hidden || dims[1].Key != Year ||
		!reflect.DeepEqual(dims[2].Values, []string{"公路", "科幻"}) {
		t.Fatalf("configured filters: %+v", dims)
	}

	selected := Selection{Genre: "科幻", Area: "日本"}
	for _, tt := range []struct {
		source []site.Filter
		remote map[string]string
	}{
		{a, map[string]string{"cate": "sf"}},
		{b, map[string]string{"genre": "fiction"}},
	} {
		remote, local, ok := Resolve(selected, tt.source)
		if !ok || !reflect.DeepEqual(remote, tt.remote) || !reflect.DeepEqual(local, Selection{Area: "日本"}) {
			t.Fatalf("routing: %+v %+v %v", remote, local, ok)
		}
	}
	if _, _, ok := Resolve(Selection{"source:audio": "国语"}, b); ok {
		t.Fatal("category without selected source-only filter was included")
	}
}

func TestLocalMetadataFilters(t *testing.T) {
	for _, tt := range []struct {
		metadata Metadata
		selected Selection
		want     bool
	}{
		{Metadata{Year: "2018"}, Selection{Year: "2010 年代"}, true},
		{Metadata{Year: "2020"}, Selection{Year: "2010 年代"}, false},
		{Metadata{Year: "1998"}, Selection{Year: "更早"}, true},
		{Metadata{Year: "未知"}, Selection{Year: "更早"}, false},
		{Metadata{Area: "中国大陆 / 日本"}, Selection{Area: "国产"}, true},
		{Metadata{Area: "美国,英国"}, Selection{Area: "欧美"}, true},
		{Metadata{Area: "英国"}, Selection{Area: "欧洲"}, true},
		{Metadata{Genre: "真人秀 / 访谈"}, Selection{Genre: "访谈"}, true},
		{Metadata{Genre: "浪漫喜剧"}, Selection{Genre: "浪漫"}, false},
		{Metadata{Remarks: "更新至 12 / 24 集", Listed: 12}, Selection{Status: "连载中", Episodes: "21–40 集"}, true},
		{Metadata{Remarks: "更新至 12 / 24 集", Listed: 12}, Selection{Status: "已完结"}, false},
		{Metadata{Remarks: "全24集"}, Selection{Status: "已完结", Episodes: "21–40 集"}, true},
		{Metadata{Remarks: "更新至第 12 集", Listed: 12}, Selection{Episodes: "1–20 集"}, false},
		{Metadata{Explicit: "已完结", Episodes: 61}, Selection{Episodes: "61+ 集"}, true},
	} {
		if got := Matches(tt.metadata, tt.selected); got != tt.want {
			t.Errorf("Matches(%+v, %+v) = %v, want %v", tt.metadata, tt.selected, got, tt.want)
		}
	}
}
