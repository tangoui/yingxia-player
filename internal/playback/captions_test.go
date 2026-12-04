package playback

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSubtitleBoxFollowsMediaTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "film.srt")
	s := "\ufeff1\r\n00:00:01,000 --> 00:00:02,500\r\n<i>First line</i>\r\n第二行\r\n\r\n2\r\n00:00:04,000 --> 00:00:06,000\r\nLater"
	if err := os.WriteFile(path, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
	e := &Engine{captions: loadCaptionBoxes(path), showCaptions: true}
	for pos, want := range map[time.Duration]string{
		0: "", time.Second: "First line\n第二行", 2500 * time.Millisecond: "", 5 * time.Second: "Later",
	} {
		if got := e.Caption(pos); got != want {
			t.Errorf("caption at %s = %q, want %q", pos, got, want)
		}
	}
}
