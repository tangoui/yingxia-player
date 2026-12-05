// yingxia-demo-source serves a local TVBox catalogue and an M3U channel list.
package main

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/netget"
	"github.com/tangoui/yingxia-player/internal/site"
)

const pageSize = 6

//go:embed catalog.json
var catalogJSON []byte

//go:embed live.m3u
var livePlaylist []byte

type catalog struct {
	Categories []category `json:"class"`
	Videos     []video    `json:"videos"`
}

type category struct {
	ID   string `json:"type_id"`
	Name string `json:"type_name"`
}

// videoInfo uses CMS field names so the catalogue and API share the metadata.
type videoInfo struct {
	ID          string `json:"vod_id"`
	CategoryID  string `json:"type_id"`
	Title       string `json:"vod_name"`
	Year        string `json:"vod_year"`
	Area        string `json:"vod_area"`
	Genre       string `json:"vod_class"`
	Description string `json:"vod_content"`
	Director    string `json:"vod_director,omitempty"`
	Cast        string `json:"vod_actor,omitempty"`
	Duration    string `json:"vod_duration"`
	Poster      string `json:"vod_pic,omitempty"`
}

type video struct {
	videoInfo
	Aliases   []string `json:"aliases,omitempty"`
	Recommend bool     `json:"recommend,omitempty"`
	Routes    []route  `json:"routes"`
}

type route struct {
	Name     string    `json:"name"`
	Episodes []episode `json:"episodes"`
}

type episode struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type cmsVideo struct {
	videoInfo
	Category string `json:"type_name"`
	Remarks  string `json:"vod_remarks,omitempty"`
	PlayFrom string `json:"vod_play_from,omitempty"`
	PlayURL  string `json:"vod_play_url,omitempty"`
}

type feed struct {
	Code      int                      `json:"code"`
	Page      int                      `json:"page"`
	PageCount int                      `json:"pagecount"`
	Limit     int                      `json:"limit"`
	Total     int                      `json:"total"`
	Class     []category               `json:"class,omitempty"`
	Recommend []cmsVideo               `json:"recommend,omitempty"`
	List      []cmsVideo               `json:"list"`
	Filters   map[string][]site.Filter `json:"filters,omitempty"`
}

func main() {
	address := flag.String("addr", "127.0.0.1:18180", "HTTP listen address")
	flag.Parse()

	data, err := loadCatalog()
	if err != nil {
		log.Fatal(err)
	}
	listener, err := net.Listen("tcp", *address)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Handler:           newHandler(data, pageSize),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("点播配置 http://%s/config.json", listener.Addr())
	log.Printf("直播列表 http://%s/live.m3u", listener.Addr())
	log.Fatal(server.Serve(listener))
}

func loadCatalog() (catalog, error) {
	var data catalog
	if err := json.Unmarshal(catalogJSON, &data); err != nil {
		return catalog{}, fmt.Errorf("catalog.json: %w", err)
	}

	categories := make(map[string]bool)
	for _, c := range data.Categories {
		if c.ID == "" || c.Name == "" || categories[c.ID] {
			return catalog{}, fmt.Errorf("无效或重复的分类 %q", c.ID)
		}
		categories[c.ID] = true
	}

	ids := make(map[string]bool)
	for _, v := range data.Videos {
		if v.ID == "" || ids[v.ID] || v.Title == "" || !categories[v.CategoryID] || len(v.Routes) == 0 {
			return catalog{}, fmt.Errorf("无效或重复的影片 %q", v.ID)
		}
		ids[v.ID] = true
		for _, line := range v.Routes {
			if line.Name == "" || strings.Contains(line.Name, "$$$") || len(line.Episodes) == 0 {
				return catalog{}, fmt.Errorf("影片 %s 的线路 %q 无效", v.ID, line.Name)
			}
			for _, ep := range line.Episodes {
				u, err := url.Parse(ep.URL)
				if err != nil || !netget.IsHTTP(u) || strings.ContainsAny(ep.URL, "$#") ||
					ep.Name == "" || strings.ContainsAny(ep.Name, "$#") {
					return catalog{}, fmt.Errorf("影片 %s 的选集 %q 无效", v.ID, ep.Name)
				}
			}
		}
	}
	return data, nil
}

func newHandler(data catalog, limit int) http.Handler {
	names := make(map[string]string)
	for _, c := range data.Categories {
		names[c.ID] = c.Name
	}

	type record struct {
		card, detail cmsVideo
		searchText   string
	}
	records := make([]record, 0, len(data.Videos))
	byID := make(map[string]cmsVideo)
	var recommendations []cmsVideo
	for _, v := range data.Videos {
		card := cmsVideo{videoInfo: v.videoInfo, Category: names[v.CategoryID]}
		if v.Duration != "" {
			card.Remarks = "片长 " + v.Duration
		}
		detail := card
		var routeNames, routeURLs []string
		for _, line := range v.Routes {
			routeNames = append(routeNames, line.Name)
			var episodes []string
			for _, ep := range line.Episodes {
				episodes = append(episodes, ep.Name+"$"+ep.URL)
			}
			routeURLs = append(routeURLs, strings.Join(episodes, "#"))
		}
		detail.PlayFrom = strings.Join(routeNames, "$$$")
		detail.PlayURL = strings.Join(routeURLs, "$$$")
		searchFields := []string{v.Title, v.Cast, v.Director, v.Genre, card.Category}
		searchFields = append(searchFields, v.Aliases...)
		records = append(records, record{card: card, detail: detail, searchText: strings.ToLower(strings.Join(searchFields, "\n"))})
		byID[v.ID] = detail
		if v.Recommend {
			recommendations = append(recommendations, card)
		}
	}

	filters := catalogueFilters(data)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /config.json", serveConfig)
	mux.HandleFunc("GET /live.m3u", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/x-mpegurl; charset=utf-8")
		w.Write(livePlaylist)
	})
	mux.HandleFunc("GET /cms", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		result := feed{Code: 1, Page: 1, Limit: limit, List: []cmsVideo{}}
		if query.Has("ids") {
			seen := make(map[string]bool)
			for id := range strings.SplitSeq(query.Get("ids"), ",") {
				id = strings.TrimSpace(id)
				if v, ok := byID[id]; ok && !seen[id] {
					result.List = append(result.List, v)
					seen[id] = true
				}
			}
			result.Total = len(result.List)
			if result.Total > 0 {
				result.PageCount = 1
			}
			writeJSON(w, result)
			return
		}

		kind := query.Get("t")
		selected, err := decodeSelection(query.Get("ext"))
		if err != nil {
			http.Error(w, "无效的 ext 筛选", http.StatusBadRequest)
			return
		}
		allowed := true
		for key, value := range selected {
			allowed = allowed && slices.ContainsFunc(filters[kind], func(dim site.Filter) bool {
				return dim.Key == key && slices.ContainsFunc(dim.Values, func(option site.FilterValue) bool {
					return option.Value == value
				})
			})
		}
		keyword := strings.ToLower(strings.TrimSpace(query.Get("wd")))
		if pg, err := strconv.Atoi(query.Get("pg")); err == nil && pg > 0 {
			result.Page = pg
		}
		operation := query.Get("ac")
		if operation == "" && !query.Has("t") && !query.Has("wd") && !query.Has("pg") {
			result.Class = data.Categories
			result.Recommend = recommendations
			result.Filters = filters
		}

		var matches []cmsVideo
		for _, entry := range records {
			if allowed && (kind == "" || entry.card.CategoryID == kind) &&
				strings.Contains(entry.searchText, keyword) && matchesSelection(entry.card.videoInfo, selected) {
				item := entry.card
				if operation == "detail" || operation == "videolist" {
					item = entry.detail
				}
				matches = append(matches, item)
			}
		}
		result.Total = len(matches)
		result.PageCount = (result.Total + limit - 1) / limit
		if result.Page <= result.PageCount {
			start := (result.Page - 1) * limit
			result.List = matches[start:min(start+limit, result.Total)]
		}
		writeJSON(w, result)
	})
	return mux
}

var demoDimensions = []struct {
	key, name string
	values    func(videoInfo) []string
}{
	{"class", "类型", func(v videoInfo) []string { return strings.Split(v.Genre, ",") }},
	{"area", "地区", func(v videoInfo) []string { return []string{v.Area} }},
	{"year", "年份", func(v videoInfo) []string { return []string{v.Year} }},
	{"duration", "片长", func(v videoInfo) []string { return []string{v.Duration} }},
}

func catalogueFilters(data catalog) map[string][]site.Filter {
	filters := make(map[string][]site.Filter)
	for _, category := range data.Categories {
		for _, dim := range demoDimensions {
			filter := site.Filter{Key: dim.key, Name: dim.name}
			seen := make(map[string]bool)
			for _, item := range data.Videos {
				if item.CategoryID != category.ID {
					continue
				}
				for _, value := range dim.values(item.videoInfo) {
					if value != "" && !seen[value] {
						filter.Values = append(filter.Values, site.FilterValue{Name: value, Value: value})
						seen[value] = true
					}
				}
			}
			if len(filter.Values) > 0 {
				filters[category.ID] = append(filters[category.ID], filter)
			}
		}
	}
	return filters
}

func decodeSelection(value string) (map[string]string, error) {
	if value == "" {
		return nil, nil
	}
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	var selection map[string]string
	err = json.Unmarshal(data, &selection)
	return selection, err
}

func matchesSelection(item videoInfo, selection map[string]string) bool {
	for _, dim := range demoDimensions {
		if value, ok := selection[dim.key]; ok && !slices.Contains(dim.values(item), value) {
			return false
		}
	}
	return true
}

func serveConfig(w http.ResponseWriter, r *http.Request) {
	// Use the import request's address so alternate localhost ports still work.
	endpoint := url.URL{Scheme: "http", Host: r.Host, Path: "/cms"}
	type configSite struct {
		Key        string `json:"key"`
		Name       string `json:"name"`
		Type       int    `json:"type"`
		API        string `json:"api"`
		Searchable int    `json:"searchable"`
	}
	writeJSON(w, map[string][]configSite{"sites": {{
		Key:        "yingxia-demo-source",
		Name:       "影匣开放电影",
		Type:       1,
		API:        endpoint.String(),
		Searchable: 1,
	}}})
}

func writeJSON(w http.ResponseWriter, response any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(response)
}
