//go:build mpvlive

package playback

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tangoui/yingxia-player/internal/store"

	"github.com/tangoui/tango"
	"github.com/tangoui/tango/video"
)

func TestMPVLocalAndDemo(t *testing.T) {
	local := os.Getenv("YINGXIA_TEST_MEDIA")
	demo := strings.TrimRight(os.Getenv("YINGXIA_TEST_DEMO"), "/")
	if local == "" || demo == "" {
		t.Skip("set YINGXIA_TEST_MEDIA to the P0 video and YINGXIA_TEST_DEMO to cmd/yingxia-demo-source's address")
	}
	client := http.Client{Timeout: 10 * time.Second}
	response, err := client.Get(demo + "/cms?ac=detail&ids=301")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var detail struct {
		List []struct {
			Play string `json:"vod_play_url"`
		}
	}
	if response.StatusCode != 200 {
		t.Fatalf("demo CMS HTTP %d", response.StatusCode)
	}
	if err := json.NewDecoder(response.Body).Decode(&detail); err != nil || len(detail.List) == 0 {
		t.Fatalf("demo CMS detail: %+v (%v)", detail, err)
	}
	routes := strings.Split(detail.List[0].Play, "$$$")
	if len(routes) < 2 {
		t.Fatalf("demo CMS did not return both MP4 and HLS routes: %+v", detail)
	}
	for _, route := range routes {
		_, address, ok := strings.Cut(route, "$")
		if !ok || address == "" {
			t.Fatalf("demo CMS returned an invalid route %q", route)
		}
		t.Run(address, func(t *testing.T) { verifyMPV(t, Request{Address: address}) })
	}
	t.Run("P0-local", func(t *testing.T) { verifyMPV(t, Request{Address: local, Local: true}) })
	t.Run("P0-HTTP-headers", func(t *testing.T) {
		headers := map[string]string{
			"User-Agent":      "Yingxia mpvlive",
			"Referer":         "https://example.com/watch",
			"X-Yingxia-Media": "p0",
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for name, value := range headers {
				if r.Header.Get(name) != value {
					http.Error(w, "missing "+name, http.StatusForbidden)
					return
				}
			}
			http.ServeFile(w, r, local)
		}))
		defer server.Close()
		verifyMPV(t, Request{Address: server.URL + "/sample.mp4", Headers: headers})
	})
}

func verifyMPV(t *testing.T, request Request) {
	app := tango.New(tango.Options{Name: "Yingxia mpvlive"})
	engine := &Engine{create: func(_ func(video.Event)) (backend, error) {
		return video.New(app, video.Options{})
	}}
	defer engine.Close()
	request.Speed = 1
	engine.Open(time.Now(), request)
	wait := func(predicate func(Snapshot) bool) Snapshot {
		deadline := time.Now().Add(18 * time.Second)
		var state Snapshot
		for time.Now().Before(deadline) {
			state = engine.Poll(time.Now(), store.Skip{})
			if predicate(state) || state.Err != nil {
				return state
			}
			time.Sleep(50 * time.Millisecond)
		}
		return state
	}
	if state := wait(func(s Snapshot) bool { return s.Phase == video.Ready && s.Duration > 0 && s.Position > 0 }); state.Err != nil || state.Phase != video.Ready || state.Position <= 0 {
		t.Fatalf("no advancing playback state for %s: %+v", request.Address, state)
	}
	if err := engine.SetPaused(true); err != nil {
		t.Fatal(err)
	}
	if state := wait(func(s Snapshot) bool { return s.Paused }); !state.Paused {
		t.Fatalf("pause did not take effect: %+v", state)
	}
	if err := engine.Seek(8); err != nil {
		t.Fatal(err)
	}
	if state := wait(func(s Snapshot) bool { return s.Position >= 7*time.Second }); state.Position < 7*time.Second {
		t.Fatalf("seek did not take effect: %+v", state)
	}
}
