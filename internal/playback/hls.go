package playback

import (
	"context"
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/netget"
)

func IsHLS(address string) bool {
	u, err := url.Parse(address)
	return err == nil && netget.IsHTTP(u) && strings.EqualFold(path.Ext(u.Path), ".m3u8")
}

func HLSQuality(ctx context.Context, address string, headers map[string]string, quality string) ([]byte, error) {
	return hlsQuality(ctx, http.DefaultClient, address, headers, quality)
}

func hlsQuality(ctx context.Context, client *http.Client, address string, headers map[string]string, quality string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil || !netget.IsHTTP(req.URL) {
		return nil, fmt.Errorf("无效的 HLS 地址")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HLS HTTP %d", resp.StatusCode)
	}
	data, err := netget.Read(resp.Body, 1<<20)
	if err != nil {
		return nil, err
	}
	return filterHLSMaster(string(data), resp.Request.URL, quality), nil
}

type hlsVariant struct {
	tag, uri          string
	height, bandwidth int
}

func filterHLSMaster(body string, base *url.URL, quality string) []byte {
	lines := strings.Split(body, "\n")
	if strings.TrimSpace(lines[0]) != "#EXTM3U" {
		return nil
	}
	target := map[string]int{"4K": 2160, "1080P": 1080, "720P": 720}[quality]
	common := []string{"#EXTM3U"}
	var best hlsVariant
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		switch {
		case strings.HasPrefix(line, "#EXT-X-STREAM-INF:"):
			tag := line
			if i+1 == len(lines) {
				return nil
			}
			i++
			uri := absoluteHLSURI(base, strings.TrimSpace(lines[i]))
			attrs := hlsAttributes(tag)
			_, height, _ := strings.Cut(attrs["RESOLUTION"], "x")
			h, _ := strconv.Atoi(height)
			bandwidth, _ := strconv.Atoi(attrs["BANDWIDTH"])
			variant := hlsVariant{tag, uri, h, bandwidth}
			if uri != "" && h > 0 && betterHLSVariant(variant, best, target) {
				best = variant
			}
		case strings.HasPrefix(line, "#EXT-X-MEDIA:"), strings.HasPrefix(line, "#EXT-X-SESSION-KEY:"):
			if uri := hlsAttributes(line)["URI"]; uri != "" {
				absolute := absoluteHLSURI(base, uri)
				if absolute == "" {
					return nil
				}
				line = strings.Replace(line, "URI=\""+uri+"\"", "URI=\""+absolute+"\"", 1)
			}
			common = append(common, line)
		case strings.HasPrefix(line, "#EXT-X-VERSION:"), line == "#EXT-X-INDEPENDENT-SEGMENTS":
			common = append(common, line)
		case strings.HasPrefix(line, "#EXT-X-DEFINE:"):
			// Query and parent imports need the original manifest URL.
			return nil
		}
	}
	if best.uri == "" {
		return nil
	}
	return []byte(strings.Join(append(common, best.tag, best.uri, ""), "\n"))
}

func hlsAttributes(line string) map[string]string {
	_, rest, _ := strings.Cut(line, ":")
	attrs := make(map[string]string)
	for rest != "" {
		key, value, found := strings.Cut(rest, "=")
		if !found {
			break
		}
		if strings.HasPrefix(value, "\"") {
			value, rest, found = strings.Cut(value[1:], "\"")
			if !found {
				break
			}
			rest = strings.TrimPrefix(rest, ",")
		} else {
			value, rest, _ = strings.Cut(value, ",")
		}
		attrs[strings.TrimSpace(key)] = value
	}
	return attrs
}

func absoluteHLSURI(base *url.URL, uri string) string {
	if uri == "" || strings.HasPrefix(uri, "#") || strings.Contains(uri, "{") {
		return ""
	}
	u, err := base.Parse(uri)
	if err != nil || !netget.IsHTTP(u) {
		return ""
	}
	return u.String()
}

func betterHLSVariant(a, b hlsVariant, target int) bool {
	if b.height == 0 {
		return true
	}
	if target != 0 {
		da, db := max(a.height-target, target-a.height), max(b.height-target, target-b.height)
		if da != db {
			return da < db
		}
	}
	if a.height != b.height {
		return a.height > b.height
	}
	return a.bandwidth > b.bandwidth
}

func serveHLSMaster(body []byte) (string, func(), error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	route := "/" + rand.Text() + "/master.m3u8"
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		_, _ = w.Write(body)
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 2 * time.Second, WriteTimeout: 2 * time.Second, IdleTimeout: 2 * time.Second}
	go func() { _ = server.Serve(listener) }()
	return "http://" + listener.Addr().String() + route, func() { _ = server.Close() }, nil
}
