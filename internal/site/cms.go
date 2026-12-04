package site

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"

	"github.com/tangoui/yingxia-player/internal/netget"
	"github.com/tangoui/yingxia-player/internal/tvbox"
)

const maxResponse = 12 << 20

type CMS struct {
	endpoint    *url.URL
	client      *http.Client
	agent       string
	playHeaders map[string]string
	typ         int
	categories  map[string]bool
}

func NewCMS(config tvbox.Site, client *http.Client, agent string) (*CMS, error) {
	u, err := url.Parse(config.API)
	if err != nil || !netget.IsHTTP(u) {
		return nil, fmt.Errorf("CMS 站点需要有效的 HTTP 或 HTTPS 地址")
	}
	if config.Type != 0 && config.Type != 1 {
		return nil, fmt.Errorf("暂不支持站点类型 %d", config.Type)
	}
	cats := make(map[string]bool)
	for _, cat := range config.Categories {
		cats[cat] = true
	}
	playHeaders := make(map[string]string)
	if agent != "" {
		playHeaders["User-Agent"] = agent
	}
	var headers map[string]string
	if json.Unmarshal(config.Headers, &headers) == nil {
		for key, value := range headers {
			playHeaders[http.CanonicalHeaderKey(key)] = value
		}
	}
	if config.UserAgent != "" {
		playHeaders["User-Agent"] = config.UserAgent
	}
	if config.Referer != "" {
		playHeaders["Referer"] = config.Referer
	}
	return &CMS{client: client, agent: agent, playHeaders: playHeaders, typ: config.Type, endpoint: u, categories: cats}, nil
}

func (s *CMS) Home(ctx context.Context) (Home, error) {
	f, err := s.fetch(ctx, nil)
	if err != nil {
		return Home{}, err
	}
	var categories []Category
	filters := make(map[string][]Filter)
	for _, cat := range f.categories {
		if len(s.categories) == 0 || s.categories[cat.Name] {
			categories = append(categories, cat)
			if len(f.filters[cat.ID]) > 0 {
				filters[cat.ID] = f.filters[cat.ID]
			}
		}
	}
	result := Home{Categories: categories, Filters: filters, Recommended: f.recommended, Latest: f.page.Videos}
	if len(result.Recommended) == 0 {
		result.Recommended = f.page.Videos
	}
	if len(result.Latest) == 0 {
		p, err := s.Category(ctx, "", 1)
		if err != nil && len(result.Categories) == 0 {
			return result, err
		}
		result.Latest = p.Videos
	}
	return result, nil
}

func (s *CMS) Category(ctx context.Context, id string, page int) (Page, error) {
	return s.FilteredCategory(ctx, id, page, nil)
}

func (s *CMS) FilteredCategory(ctx context.Context, id string, page int, filters map[string]string) (Page, error) {
	query := url.Values{"ac": {s.operation(false)}, "pg": {strconv.Itoa(max(1, page))}}
	if len(filters) > 0 {
		data, err := json.Marshal(filters)
		if err != nil {
			return Page{}, err
		}
		query.Set("ext", base64.StdEncoding.EncodeToString(data))
	}
	if id != "" {
		query.Set("t", id)
	}
	f, err := s.fetch(ctx, query)
	return f.page, err
}

func (s *CMS) Search(ctx context.Context, keyword string, page int) (Page, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return Page{}, fmt.Errorf("搜索词为空")
	}
	f, err := s.fetch(ctx, url.Values{"ac": {s.operation(false)}, "wd": {keyword}, "pg": {strconv.Itoa(max(page, 1))}})
	return f.page, err
}

func (s *CMS) Detail(ctx context.Context, id string) (Video, error) {
	if strings.TrimSpace(id) == "" {
		return Video{}, fmt.Errorf("影片 ID 为空")
	}
	f, err := s.fetch(ctx, url.Values{"ac": {s.operation(true)}, "ids": {id}})
	if err != nil {
		return Video{}, err
	}
	for _, v := range f.page.Videos {
		if v.ID == id {
			return v, nil
		}
	}
	return Video{}, fmt.Errorf("未找到影片 %s", id)
}

func (s *CMS) Play(ctx context.Context, _ Route, e Episode) (Playback, error) {
	if err := ctx.Err(); err != nil {
		return Playback{}, err
	}
	u, err := url.Parse(e.Address)
	if err != nil || !netget.IsHTTP(u) {
		return Playback{}, fmt.Errorf("暂不支持该播放地址")
	}
	play := Playback{Address: u.String()}
	if len(s.playHeaders) > 0 {
		play.Headers = maps.Clone(s.playHeaders)
	}
	return play, nil
}

func (s *CMS) operation(detail bool) string {
	if s.typ == 0 && detail {
		return "videolist"
	}
	if s.typ == 0 {
		return "list"
	}
	return "detail"
}

type feed struct {
	categories  []Category
	filters     map[string][]Filter
	recommended []Video
	page        Page
}

func (s *CMS) fetch(ctx context.Context, q url.Values) (feed, error) {
	u := *s.endpoint
	params := u.Query()
	for key, values := range q {
		params[key] = values
	}
	u.RawQuery = params.Encode()
	data, base, err := netget.Get(ctx, s.client, u.String(), s.agent, maxResponse)
	if err != nil {
		return feed{}, err
	}
	data = bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(data), []byte{0xef, 0xbb, 0xbf}))
	if len(data) > 0 && data[0] == '<' {
		return decodeXML(data, base)
	}
	return decodeJSON(data, base)
}

type scalar string

func (s *scalar) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		*s = ""
		return nil
	}
	if b[0] == '"' {
		var value string
		if err := json.Unmarshal(b, &value); err != nil {
			return err
		}
		*s = scalar(value)
		return nil
	}
	// CMS boxes use both numeric and string IDs, including in the same response.
	if b[0] == '-' || b[0] >= '0' && b[0] <= '9' {
		*s = scalar(b)
	}
	return nil
}

func (s scalar) integer() int { v, _ := strconv.Atoi(string(s)); return v }

type jsonVideo struct {
	ID       scalar `json:"vod_id"`
	Name     scalar `json:"vod_name"`
	Category scalar `json:"type_name"`
	Year     scalar `json:"vod_year"`
	Area     scalar `json:"vod_area"`
	Genre    scalar `json:"vod_class"`
	Poster   scalar `json:"vod_pic"`
	Notes    scalar `json:"vod_remarks"`
	Desc     scalar `json:"vod_content"`
	Actor    scalar `json:"vod_actor"`
	Director scalar `json:"vod_director"`
	Total    scalar `json:"vod_total"`
	IsEnd    scalar `json:"vod_isend"`
	PlayFrom scalar `json:"vod_play_from"`
	PlayURL  scalar `json:"vod_play_url"`
}

func decodeJSON(data []byte, base *url.URL) (feed, error) {
	var raw struct {
		Code  scalar `json:"code"`
		Msg   scalar `json:"msg"`
		Page  scalar `json:"page"`
		Total scalar `json:"pagecount"`
		Cats  []struct {
			ID   scalar `json:"type_id"`
			Name scalar `json:"type_name"`
		} `json:"class"`
		List      []jsonVideo     `json:"list"`
		Recommend []jsonVideo     `json:"recommend"`
		Filters   json.RawMessage `json:"filters"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return feed{}, fmt.Errorf("CMS JSON: %w", err)
	}
	if raw.Code != "" && raw.Code != "1" && raw.Code != "200" {
		return feed{}, fmt.Errorf("CMS 返回状态 %s %s", raw.Code, raw.Msg)
	}
	f := feed{page: Page{Number: raw.Page.integer(), TotalPages: raw.Total.integer()}}
	for _, cat := range raw.Cats {
		f.categories = append(f.categories, Category{string(cat.ID), string(cat.Name)})
	}
	f.page.Videos = convertJSON(raw.List, base)
	f.recommended = convertJSON(raw.Recommend, base)
	f.filters = decodeFilters(raw.Filters)
	return f, nil
}

func convertJSON(records []jsonVideo, base *url.URL) []Video {
	var result []Video
	for _, v := range records {
		if v.ID == "" || v.Name == "" {
			continue
		}
		m := Video{ID: string(v.ID), Title: string(v.Name), Category: string(v.Category), Year: string(v.Year),
			Area: string(v.Area), Genre: string(v.Genre), Poster: webAddress(base, string(v.Poster)),
			Remarks: string(v.Notes), Description: plainText(string(v.Desc)), Cast: string(v.Actor), Director: string(v.Director), EpisodeCount: max(0, v.Total.integer())}
		switch v.IsEnd {
		case "1":
			m.Status = "已完结"
		case "0":
			m.Status = "连载中"
		}
		names := strings.Split(string(v.PlayFrom), "$$$")
		for i, value := range strings.Split(string(v.PlayURL), "$$$") {
			name := fmt.Sprintf("线路 %d", i+1)
			if i < len(names) && strings.TrimSpace(names[i]) != "" {
				name = strings.TrimSpace(names[i])
			}
			if route := parseRoute(base, name, value); len(route.Episodes) > 0 {
				m.Routes = append(m.Routes, route)
			}
		}
		result = append(result, m)
	}
	return result
}

func decodeXML(data []byte, base *url.URL) (feed, error) {
	var raw struct {
		XMLName xml.Name `xml:"rss"`
		List    struct {
			Page   int `xml:"page,attr"`
			Total  int `xml:"pagecount,attr"`
			Videos []struct {
				ID       string `xml:"id"`
				Name     string `xml:"name"`
				Category string `xml:"type"`
				Genre    string `xml:"class"`
				Year     string `xml:"year"`
				Area     string `xml:"area"`
				Poster   string `xml:"pic"`
				Notes    string `xml:"note"`
				Desc     string `xml:"des"`
				Actor    string `xml:"actor"`
				Director string `xml:"director"`
				Links    []struct {
					Name string `xml:"flag,attr"`
					Data string `xml:",chardata"`
				} `xml:"dl>dd"`
			} `xml:"video"`
		} `xml:"list"`
		Cats []struct {
			ID   string `xml:"id,attr"`
			Name string `xml:",chardata"`
		} `xml:"class>ty"`
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	d.CharsetReader = charset.NewReaderLabel
	if err := d.Decode(&raw); err != nil {
		return feed{}, fmt.Errorf("CMS XML: %w", err)
	}
	f := feed{page: Page{Number: raw.List.Page, TotalPages: raw.List.Total}}
	for _, cat := range raw.Cats {
		f.categories = append(f.categories, Category{cat.ID, strings.TrimSpace(cat.Name)})
	}
	for _, v := range raw.List.Videos {
		if v.ID == "" || v.Name == "" {
			continue
		}
		m := Video{ID: v.ID, Title: v.Name, Category: v.Category, Year: v.Year, Area: v.Area, Genre: v.Genre, Poster: webAddress(base, v.Poster),
			Remarks: v.Notes, Description: plainText(v.Desc), Cast: v.Actor, Director: v.Director}
		for i, dd := range v.Links {
			name := dd.Name
			if name == "" {
				name = fmt.Sprintf("线路 %d", i+1)
			}
			if route := parseRoute(base, name, dd.Data); len(route.Episodes) > 0 {
				m.Routes = append(m.Routes, route)
			}
		}
		f.page.Videos = append(f.page.Videos, m)
	}
	return f, nil
}

func parseRoute(base *url.URL, name, raw string) Route {
	r := Route{Name: name}
	for _, item := range strings.Split(raw, "#") {
		label, address, hasName := strings.Cut(strings.TrimSpace(item), "$")
		if !hasName {
			label, address = "正片", label
		}
		if label == "" {
			label = fmt.Sprintf("第 %d 集", len(r.Episodes)+1)
		}
		if address = webAddress(base, address); address != "" {
			r.Episodes = append(r.Episodes, Episode{strings.TrimSpace(label), address})
		}
	}
	return r
}

func webAddress(base *url.URL, value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(value))
	if err != nil {
		return ""
	}
	u = base.ResolveReference(u)
	if !netget.IsHTTP(u) {
		return ""
	}
	return u.String()
}

func plainText(value string) string {
	t := html.NewTokenizer(strings.NewReader(value))
	var text strings.Builder
	for {
		switch t.Next() {
		case html.ErrorToken:
			return strings.Join(strings.Fields(text.String()), " ")
		case html.TextToken:
			text.Write(t.Text())
		case html.StartTagToken, html.EndTagToken:
			text.WriteByte(' ')
		}
	}
}
