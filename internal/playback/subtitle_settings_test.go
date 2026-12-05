package playback

import (
	"testing"

	"github.com/tangoui/tango/video"
)

func TestPreferredSubtitleTrack(t *testing.T) {
	tracks := []video.Track{
		{ID: 1, Kind: video.Audio, Language: "eng"},
		{ID: 1, Kind: video.Subtitle, Language: "eng", Default: true},
		{ID: 2, Kind: video.Subtitle, Language: "chi", Title: "繁體中文"},
		{ID: 3, Kind: video.Subtitle, Language: "zh-Hans"},
		{ID: 4, Kind: video.Subtitle, Title: "简中英双语"},
	}
	for _, tc := range []struct {
		language string
		id       int64
	}{{"简体中文", 3}, {"中英双语", 4}, {"繁體中文", 2}, {"英文", 1}, {"", 1}} {
		if got := preferredSubtitleTrack(tracks, tc.language); got != tc.id {
			t.Errorf("%s: got %d, want %d", tc.language, got, tc.id)
		}
	}
	if got := preferredSubtitleTrack(tracks[:1], "英文"); got != -1 {
		t.Errorf("missing subtitle should retain mpv auto, got %d", got)
	}
}
