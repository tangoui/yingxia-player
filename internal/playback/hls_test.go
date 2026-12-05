package playback

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testMaster = "#EXTM3U\n" +
	"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"a\",NAME=\"English, stereo\",URI=\"audio/index.m3u8\"\n" +
	"#EXT-X-STREAM-INF:BANDWIDTH=900000,RESOLUTION=640x360,AUDIO=\"a\"\nlow.m3u8\n" +
	"#EXT-X-STREAM-INF:BANDWIDTH=2000000,RESOLUTION=1280x720,AUDIO=\"a\"\nmid.m3u8\n" +
	"#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080,AUDIO=\"a\"\nhigh.m3u8\n"

func TestHLSQualitySelection(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test") != "media" {
			http.Error(w, "headers missing", http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(testMaster))
	}))
	defer origin.Close()
	for _, tc := range []struct {
		quality, want string
	}{{"最高可用", "high"}, {"4K", "high"}, {"1080P", "high"}, {"720P", "mid"}} {
		t.Run(tc.quality, func(t *testing.T) {
			body, err := HLSQuality(t.Context(), origin.Client(), origin.URL+"/a/master.m3u8", map[string]string{"X-Test": "media"}, tc.quality)
			if err != nil {
				t.Fatal(err)
			}
			if !containsOnlyVariant(body, origin.URL+"/a/"+tc.want+".m3u8") {
				t.Fatalf("unexpected filtered master: %s", body)
			}
			if !strings.Contains(string(body), "URI=\""+origin.URL+"/a/audio/index.m3u8\"") {
				t.Fatalf("audio rendition was lost: %s", body)
			}
		})
	}
}

func containsOnlyVariant(body []byte, want string) bool {
	var variants []string
	for _, line := range strings.Split(string(body), "\n") {
		if line != "" && !strings.HasPrefix(line, "#") {
			variants = append(variants, line)
		}
	}
	return len(variants) == 1 && variants[0] == want
}
