package filters

import (
	"slices"
	"strconv"
	"time"
)

const (
	Genre    = "genre"
	Area     = "area"
	Year     = "year"
	Status   = "status"
	Episodes = "episodes"
	Sort     = "sort"
)

type Dimension struct {
	Key, Name string
	Values    []string
	Hidden    bool
}

var channelDefaults = map[string][]Dimension{
	"剧集": {
		{Key: Genre, Name: "类型", Values: []string{"古装", "都市", "悬疑", "言情", "青春", "年代", "职场", "家庭", "武侠", "仙侠", "战争", "犯罪"}},
		{Key: Area, Name: "地区", Values: []string{"内地", "香港", "台湾", "韩国", "日本", "美国", "英国", "泰国"}},
		{Key: Year, Name: "年份"},
		{Key: Status, Name: "状态", Values: []string{"连载中", "已完结"}},
	},
	"电影": {
		{Key: Genre, Name: "类型", Values: []string{"剧情", "喜剧", "动作", "爱情", "科幻", "悬疑", "动画", "冒险", "犯罪", "恐怖", "战争", "奇幻"}},
		{Key: Area, Name: "地区", Values: []string{"内地", "香港", "台湾", "美国", "欧洲", "日本", "韩国", "印度"}},
		{Key: Year, Name: "年份"},
	},
	"综艺": {
		{Key: Genre, Name: "类型", Values: []string{"真人秀", "脱口秀", "音乐", "访谈", "舞蹈", "选秀", "喜剧", "美食", "旅行", "竞技"}},
		{Key: Area, Name: "地区", Values: []string{"内地", "港台", "韩国", "日本", "欧美"}},
		{Key: Year, Name: "年份"},
	},
	"动漫": {
		{Key: Genre, Name: "类型", Values: []string{"热血", "冒险", "搞笑", "恋爱", "奇幻", "科幻", "校园", "治愈", "推理", "机甲"}},
		{Key: Area, Name: "地区", Values: []string{"国产", "日本", "欧美"}},
		{Key: Status, Name: "状态", Values: []string{"连载中", "已完结"}},
		{Key: Year, Name: "年份"},
	},
	"纪录片": {
		{Key: Genre, Name: "题材", Values: []string{"自然", "历史", "人文", "科技", "美食", "军事", "地理", "人物", "社会", "艺术"}},
		{Key: Area, Name: "地区", Values: []string{"内地", "港台", "英国", "美国", "欧洲", "日本"}},
		{Key: Year, Name: "年份"},
	},
	"短剧": {
		{Key: Genre, Name: "题材", Values: []string{"甜宠", "逆袭", "悬疑", "古风", "都市", "重生", "爽剧", "奇幻", "喜剧", "家庭"}},
		{Key: Episodes, Name: "集数", Values: []string{"1–20 集", "21–40 集", "41–60 集", "61+ 集"}},
	},
}

func Defaults(channel string, now time.Time) []Dimension {
	dims, ok := channelDefaults[channel]
	if !ok {
		return nil
	}
	result := slices.Clone(dims)
	for i := range result {
		if result[i].Key == Year {
			current := now.Year()
			for year := current; year >= max(2020, current-6); year-- {
				result[i].Values = append(result[i].Values, strconv.Itoa(year))
			}
			for decade := (current - 7) / 10 * 10; decade >= 2020; decade -= 10 {
				result[i].Values = append(result[i].Values, strconv.Itoa(decade)+" 年代")
			}
			result[i].Values = append(result[i].Values, "2010 年代", "2000 年代", "更早")
		} else {
			result[i].Values = slices.Clone(result[i].Values)
		}
	}
	return append(result, Dimension{Key: Sort, Name: "排序", Values: []string{"最新", "最热", "评分"}})
}

var knownKeys = []string{Genre, Area, Year, Status, Episodes, Sort}
