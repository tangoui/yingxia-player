package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"yingxia/internal/appui"
	"yingxia/internal/store"
)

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
