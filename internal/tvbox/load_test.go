package tvbox

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type fixtureTransport map[string]string

func (tr fixtureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := tr[req.URL.String()]
	code := http.StatusOK
	if !ok {
		code = http.StatusNotFound
	}
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
}

func TestLoadMultirepositoryImage(t *testing.T) {
	repo, err := os.ReadFile("testdata/repo.json")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := os.ReadFile("testdata/config.json")
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: fixtureTransport{
		"https://example.com/sources/repo.json":   string(repo),
		"https://example.com/sources/encoded.png": "\x89PNG\r\n\x1a\nimage data**" + base64.StdEncoding.EncodeToString(cfg) + "**",
	}}
	got, err := Load(context.Background(), client, "https://example.com/sources/repo.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Sites) != 2 || got.Sites[0].API != "https://example.com/sources/api/xml" ||
		!got.Sites[0].AllowSearch() || got.Sites[1].AllowSearch() || got.Lives[0].URL != "https://example.com/live.m3u" ||
		got.Wallpaper != "https://example.com/sources/art.png" {
		t.Fatalf("unexpected configuration %+v", got)
	}
}
