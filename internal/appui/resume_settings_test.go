package appui

import (
	"path/filepath"
	"testing"

	"github.com/tangoui/yingxia-player/internal/playback"
	"github.com/tangoui/yingxia-player/internal/store"
)

func TestRememberPlaybackProgress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	data, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	entry := store.Entry{Key: "show", Episode: 1, EpisodeName: "E2", Position: 35, Duration: 120}
	if err := data.Update(func(s *store.State) { s.History = []store.Entry{entry} }); err != nil {
		t.Fatal(err)
	}
	movie := Movie{Key: "show", Routes: []Route{{Episodes: []Episode{{Name: "E1"}, {Name: "E2"}}}}}
	view := New(data)
	view.Video = &playback.Engine{}
	view.OpenMovie(movie)
	if view.Player.episode != 1 || view.Player.position != 35 {
		t.Fatalf("enabled: episode %d position %v", view.Player.episode, view.Player.position)
	}
	view.SetOption("记住播放进度", "false")
	view.OpenMovie(movie)
	if view.Player.episode != 0 || view.Player.position != 0 {
		t.Errorf("disabled, warm: episode %d position %v", view.Player.episode, view.Player.position)
	}
	data, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	view = New(data)
	view.Video = &playback.Engine{}
	view.OpenMovie(movie)
	if view.Player.episode != 0 || view.Player.position != 0 {
		t.Errorf("disabled, cold: episode %d position %v", view.Player.episode, view.Player.position)
	}
	view.Navigate("history")
	view.openEntry(movie, entry)
	if view.Player.episode != 0 || view.Player.position != 0 {
		t.Errorf("disabled, history page: episode %d position %v", view.Player.episode, view.Player.position)
	}
	if got := view.playbackHistory(entry.Key); got != entry {
		t.Errorf("history changed: %+v", got)
	}
	view.SetOption("记住播放进度", "true")
	movie.Category = "直播"
	view.OpenMovie(movie)
	if view.Player.episode != 0 || view.Player.position != 0 {
		t.Errorf("live: episode %d position %v", view.Player.episode, view.Player.position)
	}
}

func TestRememberLocalAudio(t *testing.T) {
	data, err := store.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	view := New(data)
	view.Video = &playback.Engine{}
	movie := LocalMovie(filepath.Join(t.TempDir(), "test.mp3"), "test")
	for _, duration := range []float64{180, 600, 601} {
		view.Update(func(s *store.State) {
			s.History = []store.Entry{{Key: movie.Key, Duration: duration, Position: 30}}
		})
		view.SetOption("记住播放进度", "true")
		view.OpenMovie(movie)
		want := float64(0)
		if duration > 600 {
			want = 30
		}
		if view.Player.position != want {
			t.Errorf("duration %v, enabled: position %v, want %v", duration, view.Player.position, want)
		}
		view.SetOption("记住播放进度", "false")
		view.OpenMovie(movie)
		if view.Player.position != 0 {
			t.Errorf("duration %v, disabled: position %v", duration, view.Player.position)
		}
	}
}
