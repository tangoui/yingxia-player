package filters

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Metadata struct {
	Genre, Area, Year, Remarks, Explicit string
	Episodes, Listed                     int
}

var (
	yearPattern     = regexp.MustCompile(`^\d{4}`)
	progressPattern = regexp.MustCompile(`(\d+)\s*/\s*(\d+)\s*集`)
	totalPattern    = regexp.MustCompile(`(?:全|共)\s*(\d+)\s*集`)
	rangePattern    = regexp.MustCompile(`^(\d+)(?:\s*[-–—至~]\s*(\d+)|(\+))?\s*集?$`)
	europe          = []string{"英国", "法国", "德国", "意大利", "西班牙", "荷兰", "瑞典", "丹麦", "挪威", "芬兰", "冰岛", "波兰", "俄罗斯", "瑞士", "欧洲"}
)

func Matches(item Metadata, selected Selection) bool {
	for key, value := range selected {
		switch key {
		case Genre:
			if !slices.ContainsFunc(terms(item.Genre), func(term string) bool { return genreMatches(term, value) }) {
				return false
			}
		case Area:
			if !slices.ContainsFunc(terms(item.Area), func(term string) bool { return areaMatches(term, value) }) {
				return false
			}
		case Year:
			if !yearMatches(item.Year, value) {
				return false
			}
		case Status:
			status, _ := episodeMetadata(item)
			if status != value {
				return false
			}
		case Episodes:
			_, count := episodeMetadata(item)
			if !episodeRangeMatches(count, value) {
				return false
			}
		case Sort:
		default:
			return false
		}
	}
	return true
}

func terms(value string) []string {
	parts := strings.FieldsFunc(value, func(r rune) bool { return strings.ContainsRune(",，/／·、|;；", r) })
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func genreMatches(term, value string) bool {
	if strings.EqualFold(term, value) || strings.EqualFold(strings.TrimSuffix(term, "片"), value) {
		return true
	}
	switch value {
	case "古风":
		return term == "古装"
	case "言情":
		return term == "爱情"
	case "恋爱":
		return term == "爱情"
	case "搞笑":
		return term == "喜剧"
	}
	return false
}

func normalizedArea(area string) string {
	switch strings.TrimPrefix(area, "中国") {
	case "", "大陆", "内地", "国产":
		if area != "" {
			return "内地"
		}
	case "香港", "台湾":
		return strings.TrimPrefix(area, "中国")
	}
	return area
}

func areaMatches(term, value string) bool {
	term, value = normalizedArea(term), normalizedArea(value)
	if strings.EqualFold(term, value) {
		return true
	}
	switch value {
	case "港台":
		return term == "香港" || term == "台湾"
	case "欧洲":
		return slices.Contains(europe, term)
	case "欧美":
		return term == "美国" || term == "加拿大" || slices.Contains(europe, term)
	}
	return false
}

func yearMatches(raw, value string) bool {
	year, err := strconv.Atoi(yearPattern.FindString(strings.TrimSpace(raw)))
	if err != nil || year <= 0 {
		return false
	}
	if value == "更早" {
		return year < 2000
	}
	if decade, ok := strings.CutSuffix(value, "年代"); ok {
		start, err := strconv.Atoi(strings.TrimSpace(decade))
		return err == nil && year >= start && year-start < 10
	}
	choice, err := strconv.Atoi(value)
	return err == nil && year == choice
}

func episodeMetadata(item Metadata) (string, int) {
	status, count := item.Explicit, item.Episodes
	if p := progressPattern.FindStringSubmatch(item.Remarks); len(p) > 0 {
		current, _ := strconv.Atoi(p[1])
		total, _ := strconv.Atoi(p[2])
		if status == "" {
			status = "连载中"
			if current >= total {
				status = "已完结"
			}
		}
		return status, max(count, total)
	}
	if p := totalPattern.FindStringSubmatch(item.Remarks); len(p) > 0 {
		total, _ := strconv.Atoi(p[1])
		count = max(count, total)
		if status == "" && strings.HasPrefix(p[0], "全") {
			status = "已完结"
		}
	}
	if status == "" {
		switch {
		case strings.Contains(item.Remarks, "完结") || strings.Contains(item.Remarks, "已完") || strings.Contains(item.Remarks, "全集"):
			status = "已完结"
		case strings.Contains(item.Remarks, "更新") || strings.Contains(item.Remarks, "连载"):
			status = "连载中"
		}
	}
	if count == 0 && status != "连载中" {
		count = item.Listed
	}
	return status, count
}

func episodeRangeMatches(count int, value string) bool {
	p := rangePattern.FindStringSubmatch(value)
	if count <= 0 || len(p) == 0 {
		return false
	}
	start, err := strconv.Atoi(p[1])
	if err != nil || count < start {
		return false
	}
	if p[3] == "+" {
		return true
	}
	if p[2] == "" {
		return count == start
	}
	end, err := strconv.Atoi(p[2])
	return err == nil && count <= end
}
