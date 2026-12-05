package iptv

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestPlaylistFormats(t *testing.T) {
	base, _ := url.Parse("https://example.com/list/live.m3u")
	m3u := "\ufeff#EXTM3U\r\n#EXTINF:-1 group-title=\"News, Local\",Channel One\r\n#EXTVLCOPT:http-referrer=https://example.com/\r\n#EXTHTTP:{\"X-Channel\":\"one\",\"User-Agent\":\"Player\"}\r\nstreams/one.m3u8\r\n"
	channels, err := parse([]byte(m3u), base, "fixture")
	if err != nil || len(channels) != 1 {
		t.Fatalf("M3U %v, %v", channels, err)
	}
	c := channels[0]
	if c.Name != "Channel One" || c.Group != "News, Local" || c.Address != "https://example.com/list/streams/one.m3u8" ||
		c.Headers["Referer"] != "https://example.com/" || c.Headers["X-Channel"] != "one" || c.Headers["User-Agent"] != "Player" {
		t.Fatalf("channel %+v", c)
	}
	txt := "TV,#genre#\nTwo,https://example.com/two.m3u8\nThree,rtsp://example.com/three\n"
	channels, err = parse([]byte(txt), base, "fixture")
	if err != nil || len(channels) != 2 || channels[0].Group != "TV" || channels[1].Name != "Three" {
		t.Fatalf("TXT %v, %v", channels, err)
	}
}

func TestPlaylistChannelHeadersAreIndependent(t *testing.T) {
	list := `#EXTM3U
#EXTINF:-1,First
#EXTHTTP:{"x-channel":"first","User-Agent":"Custom"}
https://example.invalid/first
#EXTINF:-1,Second
#EXTVLCOPT:http-user-agent=SecondPlayer
#EXTHTTP:{"X-Channel":"second"}
https://example.invalid/second
#EXTINF:-1,No headers
https://example.invalid/third
`
	channels, err := parse([]byte(list), nil, "fixture")
	if err != nil || len(channels) != 3 {
		t.Fatalf("parse returned %v, %v", channels, err)
	}
	first, second, third := channels[0], channels[1], channels[2]
	if first.Headers["X-Channel"] != "first" || second.Headers["X-Channel"] != "second" ||
		second.Headers["User-Agent"] != "SecondPlayer" || third.Headers != nil {
		t.Fatalf("headers leaked between channels: %v", channels)
	}
	first.Headers["X-Channel"] = "edited"
	second.Headers["User-Agent"] = "edited"
	if second.Headers["X-Channel"] != "second" || first.Headers["User-Agent"] != "Custom" || third.Headers != nil {
		t.Fatalf("editing headers affected another channel: %v", channels)
	}
}

func BenchmarkPlaylist5000(b *testing.B) {
	for _, variant := range []struct{ name, headers string }{
		{name: "no_headers"},
		{name: "multiple_headers", headers: "#EXTVLCOPT:http-user-agent=DemoPlayer\n#EXTVLCOPT:http-referrer=https://example.invalid/\n#EXTHTTP:{\"X-Channel\":\"fixture\"}\n"},
	} {
		b.Run(variant.name, func(b *testing.B) {
			var playlist strings.Builder
			playlist.WriteString("#EXTM3U\n")
			for i := range 5000 {
				fmt.Fprintf(&playlist, "#EXTINF:-1 group-title=\"News\",Channel %d\n%shttps://example.invalid/%d.m3u8\n", i, variant.headers, i)
			}
			body := []byte(playlist.String())
			b.ReportAllocs()
			for b.Loop() {
				channels, err := parse(body, nil, "Demo")
				if err != nil || len(channels) != 5000 {
					b.Fatalf("parse returned %d channels, %v", len(channels), err)
				}
			}
		})
	}
}
