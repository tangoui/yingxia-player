package media

import "testing"

func TestFileKind(t *testing.T) {
	for _, name := range []string{"song.MP3", "a.flac", "a.m4a", "a.aac", "a.wav", "a.ogg", "a.opus", "a.wma", "a.ape"} {
		if got := FileKind(name); got != Audio {
			t.Errorf("FileKind(%q) = %v, want audio", name, got)
		}
	}
	for _, name := range []string{"movie.MKV", "a.ogv", "a.m2ts", "a.rmvb"} {
		if got := FileKind(name); got != Video {
			t.Errorf("FileKind(%q) = %v, want video", name, got)
		}
	}
	for _, name := range []string{"movie", "a.mp3.txt", "a.m3u", "a.jpg"} {
		if got := FileKind(name); got != Unknown {
			t.Errorf("FileKind(%q) = %v, want unknown", name, got)
		}
	}
}
