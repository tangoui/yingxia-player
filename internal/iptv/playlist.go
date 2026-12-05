// Package iptv reads the user-selected M3U and TXT channel lists.
package iptv

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tangoui/yingxia-player/internal/netget"
)

const maxPlaylist = 8 << 20

type Channel struct {
	Name, Group, Address string
	Headers              map[string]string
}

func Load(ctx context.Context, client *http.Client, address, name, agent string) ([]Channel, error) {
	base, err := url.Parse(address)
	if err != nil && strings.Contains(address, "://") {
		return nil, err
	}
	var body []byte
	if netget.IsHTTP(base) {
		body, base, err = netget.Get(ctx, client, address, agent, maxPlaylist)
	} else {
		if strings.Contains(address, "://") {
			if base == nil || base.Scheme != "file" || base.Host != "" && base.Host != "localhost" {
				return nil, fmt.Errorf("直播列表需要 HTTP(S) 地址或本地文件")
			}
			address = filepath.FromSlash(base.Path)
			if len(address) > 2 && address[2] == ':' {
				address = address[1:]
			}
		}
		f, openErr := os.Open(address)
		if openErr != nil {
			return nil, openErr
		}
		defer f.Close()
		body, err = netget.Read(f, maxPlaylist)
		base = nil
	}
	if err != nil {
		return nil, err
	}
	channels, err := parse(body, base, name)
	for i := range channels {
		channel := &channels[i]
		if channel.Headers["User-Agent"] == "" && agent != "" {
			if channel.Headers == nil {
				channel.Headers = map[string]string{}
			}
			channel.Headers["User-Agent"] = agent
		}
	}
	return channels, err
}

var groupTitle = regexp.MustCompile(`(?:^|\s)group-title="([^"]*)"`)

func parse(body []byte, base *url.URL, name string) ([]Channel, error) {
	body = bytes.TrimPrefix(body, []byte{0xef, 0xbb, 0xbf})
	if netget.IsHTTP(base) && bytes.HasPrefix(bytes.TrimSpace(body), []byte("#EXTM3U")) &&
		(bytes.Contains(body, []byte("#EXT-X-TARGETDURATION:")) || bytes.Contains(body, []byte("#EXT-X-STREAM-INF:"))) {
		return []Channel{{Name: name, Group: name, Address: base.String()}}, nil
	}
	var channels []Channel
	group := ""
	pending := Channel{}
	scan := bufio.NewScanner(bytes.NewReader(body))
	scan.Buffer(make([]byte, 4096), maxPlaylist)
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		switch {
		case line == "":
		case strings.HasPrefix(line, "#EXTINF:"):
			pending = Channel{}
			var quoted bool
			for i, ch := range line {
				if ch == '"' {
					quoted = !quoted
				}
				if ch == ',' && !quoted {
					pending.Name = strings.TrimSpace(line[i+1:])
					if m := groupTitle.FindStringSubmatch(line[:i]); len(m) > 1 {
						pending.Group = m[1]
					}
					break
				}
			}
		case strings.HasPrefix(line, "#EXTGRP:"):
			pending.Group = strings.TrimSpace(strings.TrimPrefix(line, "#EXTGRP:"))
		case strings.HasPrefix(line, "#EXTVLCOPT:"):
			key, value, _ := strings.Cut(strings.TrimPrefix(line, "#EXTVLCOPT:"), "=")
			switch key {
			case "http-user-agent":
				pending.setHeader("User-Agent", value)
			case "http-referrer", "http-referer":
				pending.setHeader("Referer", value)
			}
		case strings.HasPrefix(line, "#EXTHTTP:"):
			var headers map[string]string
			if json.Unmarshal([]byte(strings.TrimPrefix(line, "#EXTHTTP:")), &headers) == nil {
				for key, value := range headers {
					pending.setHeader(key, value)
				}
			}
		case strings.HasPrefix(line, "#"):
		default:
			address := line
			if pending.Name == "" {
				if title, value, ok := strings.Cut(line, ","); ok && !strings.Contains(title, "://") {
					if strings.EqualFold(strings.TrimSpace(value), "#genre#") {
						group = strings.TrimSpace(title)
						pending = Channel{}
						continue
					}
					pending.Name, address = strings.TrimSpace(title), strings.TrimSpace(value)
				}
			}
			if addr := streamURL(base, address); addr != "" {
				pending.Address = addr
				if pending.Name == "" {
					pending.Name = addr
				}
				if pending.Group == "" {
					pending.Group = group
				}
				if pending.Group == "" {
					pending.Group = name
				}
				// Resetting pending after the append hands its headers to this channel.
				channels = append(channels, pending)
			}
			pending = Channel{}
		}
	}
	if err := scan.Err(); err != nil {
		return nil, err
	}
	if len(channels) == 0 {
		return nil, fmt.Errorf("直播列表中没有可播放的频道")
	}
	return channels, nil
}

func (c *Channel) setHeader(key, value string) {
	if c.Headers == nil {
		c.Headers = make(map[string]string)
	}
	c.Headers[http.CanonicalHeaderKey(key)] = strings.TrimSpace(value)
}

func streamURL(base *url.URL, address string) string {
	u, err := url.Parse(address)
	if err != nil || address == "" {
		return ""
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	if u.Host == "" {
		return ""
	}
	switch u.Scheme {
	case "http", "https", "rtsp", "rtmp", "rtmps", "udp", "rtp", "srt":
		return u.String()
	}
	return ""
}
