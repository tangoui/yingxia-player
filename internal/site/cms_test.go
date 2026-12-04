package site

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"yingxia/internal/tvbox"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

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
