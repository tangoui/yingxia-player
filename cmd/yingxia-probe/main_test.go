package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestProbeWorkflow(t *testing.T) {
	config, err := os.ReadFile("../../internal/tvbox/testdata/config.json")
	if err != nil {
		t.Fatal(err)
	}
	feed, err := os.ReadFile("../../internal/site/testdata/list.xml")
	if err != nil {
		t.Fatal(err)
	}
	var operations []string
	http := &http.Client{Transport: fixtureTransport(func(req *http.Request) (*http.Response, error) {
		data := feed
		if req.URL.Path == "/sources/config.json" {
			data = config
		} else {
			operations = append(operations, req.URL.Query().Get("ac"))
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data)), Request: req}, nil
	})}
	var output strings.Builder
	err = run(context.Background(), &output, http, "https://example.com/sources/config.json", 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(operations, []string{"", "list", "videolist"}) {
		t.Fatalf("unexpected requests: %v", operations)
	}
	for _, word := range []string{"首页", "分类", "详情", "播放", "成功 1"} {
		if !strings.Contains(output.String(), word) {
			t.Fatalf("missing %s in %q", word, output.String())
		}
	}
}
