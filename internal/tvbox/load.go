// Package tvbox reads user-provided TVBox configuration and repository lists.
package tvbox

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/tangoui/yingxia-player/internal/netget"
)

const MaxConfig = 16 << 20
const maxRepositories = 32

type Site struct {
	Key        string          `json:"key"`
	Name       string          `json:"name"`
	Type       int             `json:"type"`
	API        string          `json:"api"`
	Searchable json.RawMessage `json:"searchable"`
	Ext        json.RawMessage `json:"ext"`
	Origin     string          `json:"-"`
	Categories []string        `json:"categories"`
	Headers    json.RawMessage `json:"headers"`
	UserAgent  string          `json:"userAgent"`
	Referer    string          `json:"referer"`
}

func (s Site) AllowSearch() bool {
	switch strings.TrimSpace(string(s.Searchable)) {
	case "false", "0", `"0"`, `"false"`:
		return false
	default:
		return true
	}
}

type Live struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	EPG  string `json:"epg"`
	Logo string `json:"logo"`
}

type Repository struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Config struct {
	Sites     []Site       `json:"sites"`
	Lives     []Live       `json:"lives"`
	URLs      []Repository `json:"urls"`
	Wallpaper string       `json:"wallpaper"`
	Warnings  []string     `json:"-"`
}

func Load(ctx context.Context, client *http.Client, address string) (Config, error) {
	return LoadWithAgent(ctx, client, address, "")
}

func LoadWithAgent(ctx context.Context, client *http.Client, address, agent string) (Config, error) {
	l := loader{client: client, agent: agent, states: make(map[string]bool), sites: make(map[string]bool)}
	cfg, err := l.load(ctx, strings.TrimSpace(address), 0)
	if err == nil && len(cfg.Sites) == 0 && len(cfg.Lives) == 0 {
		err = fmt.Errorf("配置没有片源站点或直播列表")
		if len(cfg.Warnings) > 0 {
			err = errors.Join(err, errors.New(strings.Join(cfg.Warnings, "；")))
		}
	}
	return cfg, err
}

type loader struct {
	client *http.Client
	agent  string
	states map[string]bool
	sites  map[string]bool
}

func (l *loader) load(ctx context.Context, address string, depth int) (Config, error) {
	if err := ctx.Err(); err != nil {
		return Config{}, err
	}
	if depth > 8 || len(l.states) >= maxRepositories {
		return Config{}, fmt.Errorf("仓库列表超出加载限制")
	}
	if address == "" {
		return Config{}, fmt.Errorf("配置地址为空")
	}
	base, err := configURL(address)
	if err != nil {
		return Config{}, err
	}
	if l.states[base.String()] {
		return Config{}, nil
	}
	l.states[base.String()] = true
	var data []byte
	if base.Scheme == "file" {
		path := filepath.FromSlash(base.Path)
		if len(path) > 3 && path[0] == '/' && path[2] == ':' {
			path = path[1:]
		}
		file, e := os.Open(path)
		if e != nil {
			return Config{}, e
		}
		data, err = netget.Read(file, MaxConfig)
		file.Close()
	} else {
		data, base, err = netget.Get(ctx, l.client, base.String(), l.agent, MaxConfig)
	}
	if err != nil {
		return Config{}, err
	}
	cfg, err := Parse(data)
	if err != nil {
		return Config{}, err
	}
	cfg.Wallpaper = resolve(base, cfg.Wallpaper)
	sites := cfg.Sites[:0]
	for _, s := range cfg.Sites {
		s.Origin = base.String()
		if s.Name == "" {
			s.Name = s.Key
		}
		if s.Type == 0 || s.Type == 1 || looksRelative(s.API) {
			s.API = resolve(base, s.API)
		}
		if s.API == "" && (s.Type == 0 || s.Type == 1) {
			continue
		}
		if len(s.Ext) > 2 && s.Ext[0] == '"' {
			var ext string
			if json.Unmarshal(s.Ext, &ext) == nil && looksRelative(ext) {
				s.Ext, _ = json.Marshal(resolve(base, ext))
			}
		}
		key := s.API + "\x00" + s.Key
		if !l.sites[key] {
			sites = append(sites, s)
			l.sites[key] = true
		}
	}
	cfg.Sites = sites
	for i := range cfg.Lives {
		entry := &cfg.Lives[i]
		entry.URL, entry.EPG, entry.Logo = resolve(base, entry.URL), resolve(base, entry.EPG), resolve(base, entry.Logo)
	}
	for i := range cfg.URLs {
		entry := &cfg.URLs[i]
		entry.URL = resolve(base, entry.URL)
		u, _ := url.Parse(entry.URL)
		if !netget.IsHTTP(u) && (base.Scheme != "file" || u == nil || u.Scheme != "file") {
			cfg.Warnings = append(cfg.Warnings, entry.Name+"：仓库地址不可用")
			continue
		}
		child, e := l.load(ctx, entry.URL, depth+1)
		if ctx.Err() != nil {
			return Config{}, ctx.Err()
		}
		if e != nil {
			name := entry.Name
			if name == "" {
				name = "子仓库"
			}
			cfg.Warnings = append(cfg.Warnings, name+"："+e.Error())
			continue
		}
		cfg.Sites = append(cfg.Sites, child.Sites...)
		cfg.Lives = append(cfg.Lives, child.Lives...)
		cfg.Warnings = append(cfg.Warnings, child.Warnings...)
		if cfg.Wallpaper == "" {
			cfg.Wallpaper = child.Wallpaper
		}
	}
	return cfg, nil
}

func looksRelative(s string) bool {
	return strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../") || strings.HasPrefix(s, "/")
}

func resolve(base *url.URL, address string) string {
	address = strings.TrimSpace(address)
	if address == "" {
		return ""
	}
	u, err := url.Parse(address)
	if err != nil {
		return address
	}
	return base.ResolveReference(u).String()
}

func configURL(address string) (*url.URL, error) {
	if u, err := url.Parse(address); err == nil && (netget.IsHTTP(u) || u.Scheme == "file" && u.Host == "") {
		return u, nil
	}
	if strings.Contains(address, "://") {
		return nil, fmt.Errorf("配置地址必须为 HTTP、HTTPS 或本地文件")
	}
	p, err := filepath.Abs(address)
	if err != nil {
		return nil, err
	}
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return &url.URL{Scheme: "file", Path: p}, nil
}

func Parse(data []byte) (Config, error) {
	candidates := [][]byte{data}
	if start := bytes.Index(data, []byte("**")); start >= 0 {
		candidates = append(candidates, bytes.Split(data[start+2:], []byte("**"))...)
	}
	for _, marker := range []string{"base64,", "base64:"} {
		if i := bytes.LastIndex(data, []byte(marker)); i >= 0 {
			candidates = append(candidates, data[i+len(marker):])
		}
	}
	for _, candidate := range candidates {
		b := bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(candidate), []byte{0xef, 0xbb, 0xbf}))
		if cfg, ok := decodeJSON(b); ok {
			return cfg, nil
		}
		encoded := strings.Map(func(r rune) rune {
			switch r {
			case '\n', '\r', '\t', ' ':
				return -1
			default:
				return r
			}
		}, string(b))
		for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
			if decoded, err := enc.DecodeString(encoded); err == nil {
				if cfg, ok := decodeJSON(decoded); ok {
					return cfg, nil
				}
			}
		}
	}
	return Config{}, fmt.Errorf("无法解析 TVBox JSON 配置")
}

func decodeJSON(data []byte) (cfg Config, ok bool) {
	data = bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(data), []byte{0xef, 0xbb, 0xbf}))
	if len(data) == 0 || data[0] != '{' {
		return cfg, false
	}
	err := json.Unmarshal(relaxed(data), &cfg)
	return cfg, err == nil
}

// relaxed removes comments and trailing commas while preserving quoted URLs.
func relaxed(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	pendingComma := -1
	for i := 0; i < len(data); i++ {
		b := data[i]
		if inString {
			out = append(out, b)
			if b == '\\' && i+1 < len(data) {
				i++
				out = append(out, data[i])
			} else if b == '"' {
				inString = false
			}
			continue
		}
		if b == '/' && i+1 < len(data) {
			switch data[i+1] {
			case '/':
				out = append(out, ' ')
				for i += 2; i < len(data) && data[i] != '\n' && data[i] != '\r'; i++ {
				}
				i--
				continue
			case '*':
				end := bytes.Index(data[i+2:], []byte("*/"))
				if end < 0 {
					return data
				}
				out = append(out, ' ')
				i += end + 3
				continue
			}
		}
		switch b {
		case ' ', '\n', '\r', '\t':
		case ']', '}':
			if pendingComma >= 0 {
				out = out[:pendingComma]
				pendingComma = -1
			}
		case ',':
			pendingComma = len(out)
		default:
			pendingComma = -1
			inString = b == '"'
		}
		out = append(out, b)
	}
	return out
}
