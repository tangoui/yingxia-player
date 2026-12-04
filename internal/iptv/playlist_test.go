package iptv

import (
	"net/url"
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
