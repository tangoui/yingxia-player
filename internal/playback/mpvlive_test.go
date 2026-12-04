//go:build mpvlive

package playback

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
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
	engine := &Engine{create: func(_ bool, _ func(video.Event)) (backend, error) {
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

func TestMPVAudio(t *testing.T) {
	dir := t.TempDir()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal("mpvlive audio fixtures require ffmpeg:", err)
	}
	runFFmpeg := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), ffmpeg, append([]string{"-nostdin", "-loglevel", "error"}, args...)...)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("ffmpeg: %v: %s", err, output)
		}
	}

	tone := "sine=frequency=440:duration=12"
	withCover := filepath.Join(dir, "01.mp3")
	withoutCover := filepath.Join(dir, "02.flac")
	cover := filepath.Join(t.TempDir(), "cover.jpg")
	runFFmpeg("-f", "lavfi", "-i", "color=c=0xca401a:s=192x192", "-frames:v", "1", cover)
	runFFmpeg("-f", "lavfi", "-i", tone, "-i", cover,
		"-map", "0:a", "-map", "1:v", "-c:a", "libmp3lame", "-c:v", "copy", "-disposition:v", "attached_pic",
		"-metadata", "title=Test Title", "-metadata", "artist=Test Artist", "-metadata", "album=Test Album", withCover)
	runFFmpeg("-f", "lavfi", "-i", tone, withoutCover)
	runFFmpeg("-f", "lavfi", "-i", tone, "-c:a", "aac", "-hls_time", "2", "-hls_list_size", "0", filepath.Join(dir, "radio.m3u8"))

	server := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer server.Close()
	app := tango.New(tango.Options{Name: "Yingxia audio mpvlive"})
	e := &Engine{create: func(_ bool, _ func(video.Event)) (backend, error) {
		return video.New(app, video.Options{})
	}}
	defer e.Close()

	for _, tc := range []struct {
		name, path     string
		embedded, live bool
	}{
		{"embedded MP3", withCover, true, false},
		{"untagged FLAC", withoutCover, false, false},
		{"HLS radio", server.URL + "/radio.m3u8", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := Request{Address: tc.path, Local: !tc.live, Live: tc.live, Speed: 1}
			e.Open(time.Now(), req)
			wait := func(predicate func(Snapshot) bool) Snapshot {
				t.Helper()
				deadline := time.Now().Add(8 * time.Second)
				for time.Now().Before(deadline) {
					state := e.Poll(time.Now(), store.Skip{})
					if state.Err != nil {
						t.Fatal(state.Err)
					}
					if predicate(state) {
						return state
					}
					time.Sleep(40 * time.Millisecond)
				}
				t.Fatalf("audio did not reach expected state: %+v", e.Poll(time.Now(), store.Skip{}))
				return Snapshot{}
			}
			state := wait(func(s Snapshot) bool { return s.AudioOnly && s.Phase == video.Ready && s.Position > 0 })
			if !tc.embedded && (state.Width != 0 || state.Height != 0) {
				t.Fatalf("unexpected video dimensions: %+v", state)
			}
			if tc.embedded {
				info := ReadAudioInfo(tc.path)
				if info.Title != "Test Title" || info.Artist != "Test Artist" || info.Album != "Test Album" || info.Cover == nil {
					t.Fatalf("local tags: %+v", info)
				}
				if img := captureAudioCover(e.player); img != nil {
					t.Logf("Tango exported the attached picture at %s from libmpv", img.Bounds())
				} else {
					t.Log("Tango with null video output could not export an attached picture")
				}
			} else if !tc.live {
				info := ReadAudioInfo(tc.path).WithFallback(filepath.Base(tc.path))
				if info.Title != "02.flac" || info.Cover != nil || info.Artist != "" || info.Album != "" {
					t.Fatalf("untagged audio fallback: %+v", info)
				}
			}
			if err := e.SetPaused(true); err != nil {
				t.Fatal(err)
			}
			wait(func(s Snapshot) bool { return s.Paused })
			if !tc.live {
				if err := e.Seek(5); err != nil {
					t.Fatal(err)
				}
				wait(func(s Snapshot) bool { return s.Position >= 4*time.Second })
			}
		})
	}
}
