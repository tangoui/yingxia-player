package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/tangoui/yingxia-player/internal/site"
	"github.com/tangoui/yingxia-player/internal/tvbox"
)

func testHandler() http.Handler {
	categories := []category{{ID: "1", Name: "电影"}, {ID: "2", Name: "纪录片"}}
	videos := []video{
		{
			videoInfo: videoInfo{ID: "road", CategoryID: "2", Title: "公路故事", Duration: "30:09", Poster: "/road.jpg"},
			Aliases:   []string{"Freedom of the American Road"},
			Recommend: true,
			Routes: []route{
				{Name: "MP4", Episodes: []episode{{"第 1 集", "https://example.com/one.mp4"}, {"第 2 集", "https://example.com/two.mp4"}}},
				{Name: "HLS", Episodes: []episode{{"第 1 集", "https://example.com/one.m3u8"}, {"第 2 集", "https://example.com/two.m3u8"}}},
			},
		},
		{videoInfo: videoInfo{ID: "river", CategoryID: "2", Title: "河流故事"}},
		{videoInfo: videoInfo{ID: "train", CategoryID: "1", Title: "火车"}},
	}
	return newHandler(catalog{Categories: categories, Videos: videos}, 1)
}

func TestTVBoxWorkflow(t *testing.T) {
	server := httptest.NewServer(testHandler())
	defer server.Close()
	ctx := t.Context()

	config, err := tvbox.Load(ctx, server.Client(), server.URL+"/config.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(config.Sites) != 1 || config.Sites[0].API != server.URL+"/cms" ||
		config.Sites[0].Type != 1 || !config.Sites[0].AllowSearch() {
		t.Fatalf("站点配置不正确：%+v", config.Sites)
	}
	cms, err := site.NewCMS(config.Sites[0], server.Client(), "")
	if err != nil {
		t.Fatal(err)
	}
	home, err := cms.Home(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(home.Categories) != 2 || home.Categories[1].Name != "纪录片" ||
		len(home.Recommended) != 1 || home.Recommended[0].ID != "road" || len(home.Latest) != 1 {
		t.Fatalf("首页不正确：%+v", home)
	}
	page, err := cms.Category(ctx, "2", 2)
	if err != nil {
		t.Fatal(err)
	}
	if page.Number != 2 || page.TotalPages != 2 || len(page.Videos) != 1 || page.Videos[0].ID != "river" {
		t.Fatalf("分页不正确：%+v", page)
	}
	for _, keyword := range []string{"公路", "AMERICAN ROAD"} {
		found, err := cms.Search(ctx, keyword, 1)
		if err != nil || len(found.Videos) != 1 || found.Videos[0].ID != "road" {
			t.Fatalf("搜索 %q：%+v，%v", keyword, found, err)
		}
	}
	detail, err := cms.Detail(ctx, "road")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Category != "纪录片" || detail.Remarks != "片长 30:09" || detail.Poster != server.URL+"/road.jpg" {
		t.Fatalf("详情元数据不正确：%+v", detail)
	}
	if len(detail.Routes) != 2 || detail.Routes[1].Name != "HLS" || len(detail.Routes[1].Episodes) != 2 {
		t.Fatalf("播放线路不正确：%+v", detail.Routes)
	}
	selected := detail.Routes[1].Episodes[1]
	playback, err := cms.Play(ctx, detail.Routes[1], selected)
	if err != nil || selected.Name != "第 2 集" || playback.Address != "https://example.com/two.m3u8" {
		t.Fatalf("选择 HLS 第 2 集：%+v，%v", playback, err)
	}
}

func TestCMSQueries(t *testing.T) {
	handler := testHandler()
	for _, tt := range []struct {
		query                  string
		page, pageCount, total int
		ids                    []string
	}{
		{query: "?ac=videolist&t=2&pg=2", page: 2, pageCount: 2, total: 2, ids: []string{"river"}},
		{query: "?ac=videolist&t=2&wd=故事&pg=1", page: 1, pageCount: 2, total: 2, ids: []string{"road"}},
		{query: "?ac=videolist&t=1&wd=故事", page: 1},
		{query: "?ac=videolist&t=2&pg=999999999", page: 999999999, pageCount: 2, total: 2},
		{query: "?ac=videolist&t=unknown&pg=bad", page: 1},
		{query: "?ac=detail&ids=train,unknown,road,road", page: 1, pageCount: 1, total: 2, ids: []string{"train", "road"}},
		{query: "?ac=detail&ids=", page: 1},
		{query: "?wd=不存在", page: 1},
	} {
		t.Run(tt.query, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/cms"+tt.query, nil))
			if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json; charset=utf-8" {
				t.Fatalf("HTTP 响应不正确：%d，%v", response.Code, response.Header())
			}
			var actual feed
			if err := json.Unmarshal(response.Body.Bytes(), &actual); err != nil {
				t.Fatal(err)
			}
			var ids []string
			for _, item := range actual.List {
				ids = append(ids, item.ID)
			}
			if actual.Code != 1 || actual.Page != tt.page || actual.PageCount != tt.pageCount ||
				actual.Total != tt.total || !slices.Equal(ids, tt.ids) || actual.List == nil {
				t.Fatalf("查询响应不正确：%s", response.Body)
			}
			if strings.Contains(tt.query, "ids=train") && actual.List[1].PlayURL == "" {
				t.Fatal("详情缺少播放地址")
			}
		})
	}
}

func TestEmbeddedCatalog(t *testing.T) {
	data, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, category := range data.Categories {
		seen[category.Name] = false
		for _, video := range data.Videos {
			if video.CategoryID == category.ID {
				seen[category.Name] = true
			}
		}
	}
	for _, name := range []string{"电影", "纪录片", "动漫", "短剧"} {
		if !seen[name] {
			t.Errorf("内嵌片单的 %s 频道缺少影片", name)
		}
	}
}

func TestCategoryFiltersBeforePagination(t *testing.T) {
	data := catalog{
		Categories: []category{{ID: "1", Name: "电影"}, {ID: "2", Name: "纪录片"}},
		Videos: []video{
			{videoInfo: videoInfo{ID: "1", CategoryID: "1", Title: "公路", Genre: "纪录", Area: "美国"}},
			{videoInfo: videoInfo{ID: "2", CategoryID: "1", Title: "未来", Genre: "科幻,冒险", Area: "日本"}},
			{videoInfo: videoInfo{ID: "3", CategoryID: "2", Title: "深海", Genre: "自然", Area: "日本"}},
		},
	}
	server := httptest.NewServer(newHandler(data, 1))
	defer server.Close()
	cms, err := site.NewCMS(tvbox.Site{Type: 1, API: server.URL + "/cms"}, server.Client(), "")
	if err != nil {
		t.Fatal(err)
	}
	home, err := cms.Home(t.Context())
	if err != nil || len(home.Filters["1"]) < 2 || len(home.Filters["2"]) == 0 {
		t.Fatalf("home filters: %+v, %v", home.Filters, err)
	}
	page, err := cms.FilteredCategory(t.Context(), "1", 1, map[string]string{"class": "冒险", "area": "日本"})
	if err != nil || page.TotalPages != 1 || len(page.Videos) != 1 || page.Videos[0].ID != "2" {
		t.Fatalf("filtered page: %+v, %v", page, err)
	}
	page, err = cms.FilteredCategory(t.Context(), "1", 1, map[string]string{"class": "自然"})
	if err != nil || page.TotalPages != 0 || len(page.Videos) != 0 {
		t.Fatalf("empty filtered page: %+v, %v", page, err)
	}
	result := httptest.NewRecorder()
	newHandler(data, 1).ServeHTTP(result, httptest.NewRequest("GET", "/cms?t=1&ext=invalid!", nil))
	if result.Code != http.StatusBadRequest {
		t.Fatalf("invalid ext status: %d", result.Code)
	}
}
