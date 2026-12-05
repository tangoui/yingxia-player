package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"testing"
	"time"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/yingxia-player/internal/appui"
	"github.com/tangoui/yingxia-player/internal/store"
)

func posterFixture(t *testing.T, width, height int, rgba64 bool) []byte {
	t.Helper()
	var img image.Image = solidPoster(image.NewNRGBA(image.Rect(0, 0, width, height)))
	if rgba64 {
		img = solidPoster(image.NewNRGBA64(image.Rect(0, 0, width, height)))
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func solidPoster[T interface {
	image.Image
	Set(x, y int, c color.Color)
}](img T) T {
	c := color.NRGBA64{R: 0x20fe, G: 0x8012, B: 0x1020, A: 0xeafc}
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			img.Set(x, y, c)
		}
	}
	return img
}

func receivePoster(t *testing.T, callbacks <-chan func()) {
	t.Helper()
	select {
	case fn := <-callbacks:
		fn()
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for poster worker")
	}
}

func TestPosterCacheByteBudget(t *testing.T) {
	body := posterFixture(t, 720, 720, true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer server.Close()
	callbacks := make(chan func(), 4)
	loader := newPosterLoader(func(fn func()) { callbacks <- fn })
	defer loader.close()
	for i := range 14 {
		address := fmt.Sprintf("%s/%d", server.URL, i)
		loader.get(address)
		receivePoster(t, callbacks)
		if got := loader.get(address); got == nil || got.Bounds().Dx() != 720 {
			t.Fatalf("new poster %d missing or resized", i)
		}
		if loader.get(server.URL+"/0") == nil {
			t.Fatal("recently accessed poster was evicted")
		}
	}
	if _, ok := loader.cache[server.URL+"/1"]; ok {
		t.Fatal("old 16-bit poster survived beyond the 48 MiB pixel budget")
	}
	loader.clear()
	if len(loader.cache) != 0 {
		t.Fatal("clear retained cached posters")
	}
}

func TestPosterCacheKeepsVisibleImages(t *testing.T) {
	callbacks := make(chan func(), 4)
	loader := newPosterLoader(func(fn func()) { callbacks <- fn })
	defer loader.close()
	loader.beginFrame()
	for i := range 14 {
		address := fmt.Sprintf("https://example.invalid/%d", i)
		loader.visible[address] = struct{}{}
		loader.remember(address, image.NewNRGBA64(image.Rect(0, 0, 720, 720)))
	}
	if len(loader.cache) != 14 {
		t.Fatal("visible images were evicted")
	}
	loader.beginFrame()
	loader.beginFrame()
	if loader.cacheBytes > posterCacheBytes {
		t.Fatal("cache remained over budget after all posters left the viewport")
	}
}

func TestPosterClearPreservesNewRequestAndFailureBackoff(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	callbacks := make(chan func(), 4)
	loader := newPosterLoader(func(fn func()) { callbacks <- fn })
	defer loader.close()
	waitForRequest := func() {
		t.Helper()
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatal("poster request did not start")
		}
	}
	loader.get(server.URL)
	waitForRequest()
	loader.get(server.URL)
	if loader.active != 1 {
		t.Fatal("duplicate request started for an existing worker")
	}
	loader.clear()
	loader.get(server.URL)
	waitForRequest()
	close(release)
	receivePoster(t, callbacks)
	receivePoster(t, callbacks)
	entry, ok := loader.cache[server.URL]
	if !ok || entry.image != nil || loader.active != 0 || len(loader.pending) != 0 {
		t.Fatal("stale completion interfered with the new request")
	}
	if loader.get(server.URL) != nil || loader.active != 0 {
		t.Fatal("failed request was immediately retried")
	}
}

// Opt in so regular unit tests do not spend time or memory painting many pages.
func TestPosterPressure(t *testing.T) {
	if os.Getenv("YINGXIA_POSTER_PRESSURE") != "1" {
		t.Skip("set YINGXIA_POSTER_PRESSURE=1 to measure poster memory")
	}
	regular := posterFixture(t, 720, 720, true)
	var large []byte
	if os.Getenv("YINGXIA_POSTER_LARGE") == "1" {
		large = posterFixture(t, 3200, 3200, true)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := regular
		if r.URL.Path == "/large" {
			body = large
		}
		_, _ = w.Write(body)
	}))
	defer server.Close()
	data, err := store.Open(filepath.Join(t.TempDir(), "yingxia.json"))
	if err != nil {
		t.Fatal(err)
	}
	view := appui.New(data)
	view.Page = "results"
	view.Query = "fixture"
	callbacks := make(chan func(), 4)
	catalogue := newCatalogue(view, func(fn func()) { callbacks <- fn })
	defer catalogue.close()
	catalogue.posters.network = nil
	driver := ui.NewDriver(view.Draw, ui.DriverOptions{Width: 1100, Height: 1000})
	defer driver.Runner().Close()
	catalogue.posters.trimRenderer = driver.Runner().TrimCaches
	setPosters := func(addresses []string) {
		view.Results = nil
		for i, address := range addresses {
			view.Results = append(view.Results, appui.Movie{Key: address, Title: fmt.Sprintf("Fixture %d", i), Poster: address})
		}
		driver.Runner().Invalidate()
		driver.Frame()
		for range catalogue.posters.active {
			receivePoster(t, callbacks)
		}
		driver.Runner().Invalidate()
		driver.Frame()
		for _, address := range addresses {
			if entry := catalogue.posters.cache[address]; entry.image == nil {
				t.Fatalf("view did not load visible poster %s", address)
			}
		}
	}
	measure := func(stage string) {
		// A GC here measures reachability at a workload boundary. It does
		// not run during loading, eviction, drawing or application clear.
		runtime.GC()
		samples := []metrics.Sample{{Name: "/gc/heap/live:bytes"}}
		metrics.Read(samples)
		t.Logf("%s heap_live_bytes=%d cache_entries=%d", stage, samples[0].Value.Uint64(), len(catalogue.posters.cache))
	}
	setPosters(nil)
	measure("initial")
	if os.Getenv("YINGXIA_POSTER_LARGE") == "1" {
		setPosters([]string{server.URL + "/large?a", server.URL + "/large?b", server.URL + "/large?c", server.URL + "/large?d"})
		measure("large")
		return
	}
	for page := range 32 {
		addresses := make([]string, 4)
		for i := range addresses {
			addresses[i] = fmt.Sprintf("%s/%d", server.URL, page*len(addresses)+i)
		}
		setPosters(addresses)
		if page == 15 {
			measure("halfway")
		}
	}
	measure("steady")
	view.Actions.ClearImages()
	setPosters(nil)
	measure("cleared")
	runtime.KeepAlive(driver)
}
