package appui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLocalAudioPlaylist(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"03.opus", "01.MP3", "02.flac", "00.mp4", "04.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "05.wav"), 0700); err != nil {
		t.Fatal(err)
	}
	a := fixtureApp(t)
	a.Preview = false
	a.OpenLocal(filepath.Join(dir, "02.flac"), "02.flac")
	p := a.Player
	var names []string
	for _, episode := range p.episodes() {
		names = append(names, episode.Name)
	}
	if !slices.Equal(names, []string{"01.MP3", "02.flac", "03.opus"}) || p.episode != 1 {
		t.Fatalf("playlist %v, selected %d", names, p.episode)
	}
	a.Shortcut("prev")
	if p.episode != 0 || p.movie.Key != "file:"+filepath.Join(dir, "01.MP3") {
		t.Fatalf("previous track: %+v", p.movie)
	}
	a.Shortcut("next")
	a.Shortcut("next")
	a.Shortcut("next")
	if p.episode != 2 || p.movie.Key != "file:"+filepath.Join(dir, "03.opus") {
		t.Fatalf("last track: %+v", p.movie)
	}
}
