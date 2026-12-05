package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tangoui/yingxia-player/internal/appui"
	"github.com/tangoui/yingxia-player/internal/store"
	"github.com/tangoui/yingxia-player/internal/tvbox"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/a11y"
)

func TestSearchUsesChangedProxyAndUserAgent(t *testing.T) {
	requests := make(chan string, 2)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Host + " " + r.UserAgent()
		_, _ = io.WriteString(w, `{"list":[{"vod_id":"1","vod_name":"Synthetic Movie","vod_year":"2026","type_name":"电影"}]}`)
	}))
	defer proxy.Close()
	data, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	view := appui.New(data)
	jobs := make(chan func(), 4)
	service := newCatalogue(view, func(fn func()) { jobs <- fn })
	defer service.close()
	service.providers = []provider{
		{id: "one", searchable: true, spec: tvbox.Site{API: "http://first.invalid/api", Type: 1}},
		{id: "two", searchable: true, spec: tvbox.Site{API: "http://second.invalid/api", Type: 1}},
	}
	view.SetOption("代理地址", proxy.URL)
	view.SetOption("网络代理", "自定义")
	view.SetOption("自定义 User-Agent", "Synthetic Agent")
	view.SetOption("同时搜索的站点数", "2")
	view.SetOption("单站超时", "5 秒")
	view.SetOption("合并同名影片", "false")
	service.runSearch("Synthetic")
	select {
	case fn := <-jobs:
		fn()
	case <-time.After(6 * time.Second):
		t.Fatal("search did not complete")
	}
	if len(view.Results) != 2 {
		t.Fatalf("expected two results with merging off, got %d (%s)", len(view.Results), view.SearchStatus)
	}
	got := []string{<-requests, <-requests}
	slices.Sort(got)
	if !slices.Equal(got, []string{"first.invalid Synthetic Agent", "second.invalid Synthetic Agent"}) {
		t.Fatalf("proxy saw %q", got)
	}
}

type fixtureHTTP func(*http.Request) (*http.Response, error)

func (fn fixtureHTTP) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}

func TestImportHomeSearchAndDetail(t *testing.T) {
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	config := read("internal/tvbox/testdata/config.json")
	xml := read("internal/site/testdata/list.xml")
	json := read("internal/site/testdata/list.json")
	client := &http.Client{Transport: fixtureHTTP(func(r *http.Request) (*http.Response, error) {
		body := xml
		switch {
		case r.URL.Path == "/sources/config.json":
			body = config
		case r.URL.Hostname() == "example.org":
			body = json
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body)), Request: r}, nil
	})}

	data, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	app := appui.New(data)
	jobs := make(chan func(), 8)
	service := newCatalogue(app, func(fn func()) { jobs <- fn })
	defer service.close()
	service.network = func(store.Preferences) (networkOptions, error) {
		return networkOptions{client: client, limit: 2, timeout: time.Second, merge: true}, nil
	}
	await := func() {
		t.Helper()
		select {
		case fn := <-jobs:
			fn()
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for catalogue response")
		}
	}

	app.Actions.Import("vod", "https://example.com/sources/config.json", "合成片库")
	await()
	if !app.ImportDone || len(app.State.Sources) != 1 {
		t.Fatalf("source not saved: %+v %s", app.State.Sources, app.ImportStatus)
	}
	await()
	if app.HomeBusy || len(app.Recommended) != 2 || len(app.Latest) != 2 {
		t.Fatalf("wrong home results: %v %d %d", app.HomeBusy, len(app.Recommended), len(app.Latest))
	}
	app.Actions.Search("测试")
	await()
	if app.SearchBusy || app.QueryDone != "测试" || len(app.Results) != 1 {
		t.Fatalf("wrong search results: %v %q %d", app.SearchBusy, app.QueryDone, len(app.Results))
	}
	app.OpenMovie(app.Results[0])
	await()
	if app.Player == nil || app.DetailBusy || app.DetailStatus != "" {
		t.Fatalf("wrong detail state: %v %q", app.DetailBusy, app.DetailStatus)
	}
}

func TestChannelCombinesServerAndMetadataFilters(t *testing.T) {
	const address = "https://example.test/config.json"
	const rows = `{"list":[
		{"vod_id":"1","vod_name":"首页独有","type_name":"电影","vod_class":"科幻","vod_area":"日本"}
	]}`
	var remoteCalls []string
	client := &http.Client{Transport: fixtureHTTP(func(r *http.Request) (*http.Response, error) {
		body := rows
		switch {
		case r.URL.Path == "/config.json":
			body = `{"sites":[{"key":"a","name":"服务端","type":1,"api":"https://example.test/a"},
				{"key":"b","name":"本地","type":1,"api":"https://example.test/b"}]}`
		case !r.URL.Query().Has("ac"):
			body = `{"class":[{"type_id":"1","type_name":"电影"}],` + rows[1:]
			if r.URL.Path == "/a" {
				body = `{"filters":{"1":[{"key":"class","name":"类型","value":[{"n":"科幻","v":"sf"}]}]},` + body[1:]
			}
		case r.URL.Path == "/a" && r.URL.Query().Has("ext"):
			wire := r.URL.Query().Get("ext")
			raw, err := base64.StdEncoding.DecodeString(wire)
			if err != nil {
				return nil, err
			}
			var selected map[string]string
			if err := json.Unmarshal(raw, &selected); err != nil || selected["class"] != "sf" || len(selected) != 1 {
				return nil, fmt.Errorf("unexpected ext: %s", raw)
			}
			remoteCalls = append(remoteCalls, string(raw))
			body = `{"list":[
				{"vod_id":"2","vod_name":"服务端入选","type_name":"电影","vod_area":"日本"},
				{"vod_id":"3","vod_name":"本地条件排除","type_name":"电影","vod_area":"美国"}
			]}`
		case r.URL.Path == "/b":
			if r.URL.Query().Has("ext") {
				return nil, fmt.Errorf("ext sent to a provider without filters")
			}
			body = `{"list":[
				{"vod_id":"2","vod_name":"本地入选","type_name":"电影","vod_class":"科幻","vod_area":"日本"},
				{"vod_id":"3","vod_name":"本地类型排除","type_name":"电影","vod_class":"剧情","vod_area":"日本"}
			]}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	data, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	app := appui.New(data)
	jobs := make(chan func(), 8)
	service := newCatalogue(app, func(fn func()) { jobs <- fn })
	defer service.close()
	service.network = func(store.Preferences) (networkOptions, error) {
		return networkOptions{client: client, limit: 2, timeout: time.Second}, nil
	}
	await := func() {
		t.Helper()
		select {
		case fn := <-jobs:
			fn()
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for catalogue")
		}
	}
	app.Actions.Import("vod", address, "合成片库")
	await()
	await()
	app.Navigate("电影")
	await()
	d := ui.NewDriver(app.Draw, ui.DriverOptions{Width: 1000, Height: 680})
	d.EnableAccessibility()
	for _, choice := range []string{"地区：日本", "类型：科幻"} {
		if err := d.A11yPerform(a11y.RoleButton, choice, a11y.Press, ""); err != nil {
			t.Fatal(err)
		}
		d.Frame()
	}
	await()
	var titles []string
	for _, m := range app.ChannelFiltered {
		titles = append(titles, m.Title)
	}
	if !app.ChannelRemote || app.ChannelBusy || !slices.Equal(titles, []string{"服务端入选", "本地入选"}) || len(remoteCalls) != 1 {
		t.Fatalf("channel: remote=%v busy=%v results=%v ext=%v", app.ChannelRemote, app.ChannelBusy, titles, remoteCalls)
	}
	if err := d.A11yPerform(a11y.RoleButton, "类型：全部", a11y.Press, ""); err != nil {
		t.Fatal(err)
	}
	d.Frame()
	if app.ChannelRemote || app.ChannelBusy || len(app.ChannelFiltered) != 0 {
		t.Fatal("clearing the server filter did not return to the local cache")
	}
}
