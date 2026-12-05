package playback

import (
	"context"
	"encoding/xml"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tangoui/yingxia-player/internal/netget"
)

type DanmakuMode uint8

const (
	DanmakuScroll DanmakuMode = iota
	DanmakuTop
	DanmakuBottom
)

type Comment struct {
	Position float64
	Mode     DanmakuMode
	Color    uint32
	Text     string
}

func FetchDanmaku(ctx context.Context, client *http.Client, address, title, episode string) ([]Comment, error) {
	u, err := url.Parse(address)
	if err != nil || !netget.IsHTTP(u) {
		return nil, fmt.Errorf("弹幕地址需要 HTTP 或 HTTPS URL")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, fmt.Errorf("弹幕地址的查询参数无效")
	}
	for _, values := range query {
		for i, value := range values {
			values[i] = strings.NewReplacer("{title}", title, "{episode}", episode).Replace(value)
		}
	}
	u.RawQuery = query.Encode()
	data, _, err := netget.Get(ctx, client, u.String(), "", 4<<20)
	if err != nil {
		return nil, err
	}
	var document struct {
		XMLName xml.Name `xml:"i"`
		Items   []struct {
			Attributes string `xml:"p,attr"`
			Text       string `xml:",chardata"`
		} `xml:"d"`
	}
	if err := xml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("弹幕服务未返回有效的 XML")
	}
	comments := make([]Comment, 0, min(20000, len(document.Items)))
	for _, item := range document.Items {
		p := strings.SplitN(item.Attributes, ",", 5)
		message := strings.TrimSpace(item.Text)
		if len(p) < 4 || message == "" || utf8.RuneCountInString(message) > 200 {
			continue
		}
		position, posErr := strconv.ParseFloat(p[0], 64)
		rgb, colorErr := strconv.ParseUint(p[3], 10, 24)
		if posErr != nil || colorErr != nil || math.IsNaN(position) || math.IsInf(position, 0) || position < 0 {
			continue
		}
		var mode DanmakuMode
		switch p[1] {
		case "1", "2", "3":
			mode = DanmakuScroll
		case "4":
			mode = DanmakuBottom
		case "5":
			mode = DanmakuTop
		default:
			continue
		}
		comments = append(comments, Comment{position, mode, uint32(rgb), message})
		if len(comments) == 20000 {
			break
		}
	}
	SortComments(comments)
	return comments, nil
}

func SortComments(comments []Comment) {
	slices.SortStableFunc(comments, func(a, b Comment) int {
		if a.Position < b.Position {
			return -1
		}
		if a.Position > b.Position {
			return 1
		}
		return 0
	})
}
