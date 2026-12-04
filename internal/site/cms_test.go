package site

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/tangoui/yingxia-player/internal/tvbox"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCMSPlaybackHeaders(t *testing.T) {
	s, err := NewCMS(tvbox.Site{
		Type: 1, API: "https://example.com/cms",
		Headers: json.RawMessage(`{"user-agent":"Media-UA","X-Media":"token"}`),
		Referer: "https://example.com/watch",
	}, nil, "Catalogue-UA")
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Play(t.Context(), Route{}, Episode{Address: "https://media.example.com/file.mp4"})
	if err != nil || p.Headers["User-Agent"] != "Media-UA" || p.Headers["X-Media"] != "token" ||
		p.Headers["Referer"] != "https://example.com/watch" {
		t.Fatalf("unexpected playback %+v, %v", p, err)
	}
}

func TestCMS(t *testing.T) {
	for typ, fixture := range []string{"list.xml", "list.json"} {
		t.Run(fixture, func(t *testing.T) {
			data, err := os.ReadFile("testdata/" + fixture)
			if err != nil {
				t.Fatal(err)
			}
			var qs []string
			client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				qs = append(qs, r.URL.RawQuery)
				return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
			})}
			s, err := NewCMS(tvbox.Site{Key: "sample", Name: "测试", Type: typ, API: "https://example.com/cms/feed.php?token=test"}, client, "")
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			h, err := s.Home(ctx)
			if err != nil || len(h.Categories) != 1 || len(h.Recommended) != 1 {
				t.Fatalf("home: %+v %v", h, err)
			}
			c, err := s.Category(ctx, "1", 2)
			if err != nil || len(c.Videos) != 1 {
				t.Fatalf("category: %+v %v", c, err)
			}
			v, err := s.Search(ctx, "测试", 1)
			if err != nil || len(v.Videos) != 1 {
				t.Fatalf("search: %+v %v", v, err)
			}
			d, err := s.Detail(ctx, "42")
			if err != nil || len(d.Routes) == 0 || len(d.Routes[0].Episodes) != 2 {
				t.Fatalf("detail: %+v %v", d, err)
			}
			p, err := s.Play(ctx, d.Routes[0], d.Routes[0].Episodes[0])
			if err != nil || p.Address != "https://example.com/cms/a.m3u8" {
				t.Fatalf("play: %+v %v", p, err)
			}
			for i, want := range []string{"token=test", "t=1", "wd=%E6%B5%8B%E8%AF%95", "ids=42"} {
				if !strings.Contains(qs[i], want) {
					t.Fatalf("query %d: %s", i, qs[i])
				}
			}
		})
	}
}

func TestCMSCategoryFilters(t *testing.T) {
	data := `{"class":[{"type_id":1,"type_name":"电影"},{"type_id":2,"type_name":"剧集"}],
		"filters":{"1":[null,{"key":"g","name":"类型","value":[{"n":"全部","v":""},{"n":"科幻","v":"sf"},{"n":"重复","v":"sf"},{"n":"历史","v":7}]},
			{"key":"invalid","value":{"bad":"metadata"}}],"2":[{"key":"year","name":"年份","value":[{"n":"2025","v":"2025"}]}]},
		"list":[{"vod_id":42,"vod_name":"测试"}]}`
	var queries []string
	client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		queries = append(queries, r.URL.Query().Get("ext"))
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}
	cms, err := NewCMS(tvbox.Site{Type: 1, API: "https://example.com/cms", Categories: []string{"电影"}}, client, "")
	if err != nil {
		t.Fatal(err)
	}
	home, err := cms.Home(t.Context())
	if err != nil || len(home.Filters) != 1 || len(home.Filters["1"]) != 1 {
		t.Fatalf("home filters: %+v, %v", home.Filters, err)
	}
	filter := home.Filters["1"][0]
	if filter.Key != "g" || filter.Name != "类型" || len(filter.Values) != 2 || filter.Values[1].Value != "7" {
		t.Fatalf("parsed filter: %+v", filter)
	}
	_, err = cms.FilteredCategory(t.Context(), "1", 2, map[string]string{"g": "科幻+&"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = cms.Category(t.Context(), "1", 1)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(queries[1])
	var choice map[string]string
	if err != nil || json.Unmarshal(raw, &choice) != nil || choice["g"] != "科幻+&" || len(choice) != 1 || queries[0] != "" || queries[2] != "" {
		t.Fatalf("category ext: %q, %v", queries, err)
	}
}
