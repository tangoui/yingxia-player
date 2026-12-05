package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tangoui/yingxia-player/internal/appui"
	"github.com/tangoui/yingxia-player/internal/discover"
	"github.com/tangoui/yingxia-player/internal/filters"
	"github.com/tangoui/yingxia-player/internal/iptv"
	"github.com/tangoui/yingxia-player/internal/netget"
	"github.com/tangoui/yingxia-player/internal/search"
	"github.com/tangoui/yingxia-player/internal/site"
	"github.com/tangoui/yingxia-player/internal/store"
	"github.com/tangoui/yingxia-player/internal/tvbox"
)

type provider struct {
	categories         []site.Category
	filters            map[string][]site.Filter
	configID, id, name string
	searchable         bool
	api                site.Provider
	spec               tvbox.Site
}

func (p provider) usingNetwork(options networkOptions) provider {
	if p.spec.API != "" {
		if api, err := site.NewCMS(p.spec, options.client, options.agent); err == nil {
			p.api = api
		}
	}
	return p
}

type catalogue struct {
	channelStop                                    context.CancelFunc
	channelID                                      uint64
	network                                        func(store.Preferences) (networkOptions, error)
	view                                           *appui.App
	post                                           func(func())
	engine                                         *search.Engine
	providers                                      []provider
	reloadStop, searchStop, importStop, detailStop context.CancelFunc
	reloadID, searchID, importID                   uint64
	posters                                        *posterLoader
	followStop                                     context.CancelFunc
	followTimer                                    *time.Timer
	notifyFollowing                                func(store.Entry, int) error
	openFollowAfterReload                          string
	closed                                         bool
}

func newCatalogue(view *appui.App, post func(func())) *catalogue {
	c := &catalogue{view: view, post: post, engine: search.New(), posters: newPosterLoader(post), network: networkConfig}
	view.Actions.Import = c.importSource
	view.Actions.CancelImport = c.cancelImport
	view.Actions.Reload = c.reload
	view.Actions.Channel = c.channel
	view.Actions.Search = c.runSearch
	view.Actions.CancelSearch = c.cancelSearch
	view.Actions.Detail = c.detail
	view.Actions.Follow = c.checkFollowing
	view.PlaybackClose = func() {
		if c.detailStop != nil {
			c.detailStop()
		}
	}
	view.Actions.ClearImages = c.posters.clear
	view.Actions.HTTPClient = func() (*http.Client, error) {
		options, err := c.network(view.State.Preferences)
		return options.client, err
	}
	c.posters.network = func() (networkOptions, error) { return c.network(view.State.Preferences) }
	view.PosterFrame = c.posters.beginFrame
	view.Poster = c.posters.get
	return c
}

func (c *catalogue) close() {
	c.closed = true
	if c.followTimer != nil {
		c.followTimer.Stop()
	}
	for _, cancel := range []context.CancelFunc{c.reloadStop, c.searchStop, c.importStop, c.detailStop, c.channelStop, c.followStop} {
		if cancel != nil {
			cancel()
		}
	}
	c.posters.close()
}

type networkOptions struct {
	client            *http.Client
	agent             string
	limit             int
	timeout           time.Duration
	skipFailed, merge bool
}

func networkConfig(p store.Preferences) (networkOptions, error) {
	opts := p.Options
	limit, _ := strconv.Atoi(opts["同时搜索的站点数"])
	if limit < 2 || limit > 16 {
		limit = 6
	}
	seconds := 8
	if fields := strings.Fields(opts["单站超时"]); len(fields) > 0 {
		if n, err := strconv.Atoi(fields[0]); err == nil && n > 0 && n <= 60 {
			seconds = n
		}
	}
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2: true, MaxIdleConns: 24, IdleConnTimeout: 30 * time.Second, TLSHandshakeTimeout: 5 * time.Second}
	switch opts["网络代理"] {
	case "不使用":
		transport.Proxy = nil
	case "自定义":
		u, err := url.Parse(opts["代理地址"])
		if err != nil || !netget.IsHTTP(u) {
			return networkOptions{}, fmt.Errorf("代理地址需要有效的 HTTP 或 HTTPS URL")
		}
		transport.Proxy = http.ProxyURL(u)
	}
	n := networkOptions{client: &http.Client{Transport: transport, Timeout: time.Duration(seconds) * time.Second},
		agent: opts["自定义 User-Agent"], limit: limit, timeout: time.Duration(seconds) * time.Second,
		skipFailed: opts["自动跳过失效站点"] != "false", merge: opts["合并同名影片"] != "false"}
	return n, nil
}

func (c *catalogue) cancelImport() {
	if c.importStop != nil {
		c.importStop()
	}
	c.importID++
	c.view.ImportBusy = false
}

func (c *catalogue) importSource(kind, address, name string) {
	c.cancelImport()
	token := c.importID
	address, name = strings.TrimSpace(address), strings.TrimSpace(name)
	n, err := c.network(c.view.State.Preferences)
	if err != nil {
		c.view.ImportStatus = err.Error()
		return
	}
	parsed, _ := url.Parse(address)
	if !netget.IsHTTP(parsed) && !strings.Contains(address, "://") && (parsed == nil || parsed.Scheme != "file") {
		if local, e := filepath.Abs(address); e == nil {
			address = local
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	c.importStop = cancel
	c.view.ImportBusy, c.view.ImportStatus = true, ""
	go func() {
		defer cancel()
		var cfg tvbox.Config
		var err error
		if kind == "live" {
			_, err = iptv.Load(ctx, n.client, address, name, n.agent)
		} else {
			cfg, err = tvbox.LoadWithAgent(ctx, n.client, address, n.agent)
		}
		c.post(func() {
			if token != c.importID {
				return
			}
			c.view.ImportBusy = false
			if err != nil {
				c.view.ImportStatus = "导入失败 · " + err.Error()
				return
			}
			if name == "" {
				name = "点播配置"
				if kind == "live" {
					name = "直播列表"
				}
				if netget.IsHTTP(parsed) {
					name += " · " + parsed.Hostname()
				}
			}
			item := store.Source{ID: stableID(kind, address), Address: address, Name: name, Kind: kind, Enabled: true}
			if !c.view.Update(func(s *store.State) {
				for i, source := range s.Sources {
					if source.ID == item.ID {
						s.Sources[i] = item
						return
					}
				}
				s.Sources = append(s.Sources, item)
				s.Preferences.Started = true
			}) {
				return
			}
			c.view.ImportDone = true
			c.view.ImportStatus = "已保存到本机"
			if kind == "vod" {
				count := 0
				for _, spec := range cfg.Sites {
					if spec.Type == 0 || spec.Type == 1 {
						count++
					}
				}
				c.view.ImportStatus = fmt.Sprintf("导入 %d 个 CMS 站点", count)
				if len(cfg.Warnings) > 0 {
					c.view.ImportStatus += fmt.Sprintf(" · %d 个仓库读取失败", len(cfg.Warnings))
				}
				if count < len(cfg.Sites) {
					c.view.ImportStatus += fmt.Sprintf(" · %d 个站点类型待支持", len(cfg.Sites)-count)
				}
			}
			c.reload()
		})
	}()
}

func stableID(a, b string) string {
	hash := sha256.Sum256([]byte(a + "\x00" + b))
	return fmt.Sprintf("%x", hash[:12])
}

func (c *catalogue) reload() {
	if c.reloadStop != nil {
		c.reloadStop()
	}
	c.cancelSearch()
	c.cancelChannel()
	if c.followStop != nil {
		c.followStop()
	}
	c.view.Channels, c.view.ChannelDimensions = nil, nil
	c.reloadID++
	token := c.reloadID
	n, err := c.network(c.view.State.Preferences)
	if err != nil {
		c.view.HomeBusy = false
		c.view.HomeStatus = err.Error()
		return
	}
	sources := slices.Clone(c.view.State.Sources)
	c.providers = nil
	c.view.HomeBusy, c.view.HomeStatus = true, ""
	c.view.Recommended, c.view.Latest = nil, nil
	c.view.Results, c.view.QueryDone = nil, ""
	c.view.Health = map[string]appui.SourceHealth{}
	c.view.LiveBusy = slices.ContainsFunc(sources, func(source store.Source) bool {
		return source.Enabled && source.Kind == "live"
	})
	c.view.LiveStatus = ""
	ctx, cancel := context.WithCancel(context.Background())
	c.reloadStop = cancel
	if c.view.LiveBusy {
		go c.loadLive(ctx, token, n, sources)
	} else {
		c.view.LiveChannels = nil
	}
	go func() {
		var providers []provider
		health := make(map[string]appui.SourceHealth)
		for _, source := range sources {
			if ctx.Err() != nil {
				return
			}
			if !source.Enabled || source.Kind != "vod" {
				continue
			}
			child, stop := context.WithTimeout(ctx, 35*time.Second)
			cfg, err := tvbox.LoadWithAgent(child, n.client, source.Address, n.agent)
			stop()
			if err != nil {
				health[source.ID] = appui.SourceHealth{Error: err.Error()}
				continue
			}
			total := 0
			used := map[string]bool{}
			for _, spec := range cfg.Sites {
				api, err := site.NewCMS(spec, n.client, n.agent)
				if err != nil {
					continue
				}
				id := stableID(source.ID, spec.API+"\x00"+spec.Key)
				if used[id] {
					continue
				}
				used[id] = true
				providers = append(providers, provider{configID: source.ID, id: id, name: spec.Name, searchable: spec.AllowSearch(), api: api, spec: spec})
				total++
			}
			message := ""
			if total == 0 {
				message = "没有可用的 CMS 站点"
			}
			health[source.ID] = appui.SourceHealth{Total: total, Error: message}
		}
		homes := parallel(ctx, len(providers), n.limit, func(ctx context.Context, i int) site.Home {
			p := providers[i]
			child, stop := context.WithTimeout(ctx, n.timeout)
			defer stop()
			start := time.Now()
			home, err := p.api.Home(child)
			if ctx.Err() == nil {
				c.engine.Record(p.id, start, time.Since(start), err)
			}
			return home
		})
		if ctx.Err() != nil {
			return
		}
		var recommended, latest []appui.Movie
		channelFilters := make(map[string][][]site.Filter)
		for i, home := range homes {
			p := providers[i]
			providers[i].categories, providers[i].filters = home.Categories, home.Filters
			for _, cat := range home.Categories {
				channel := category(cat.Name, "")
				if dims := home.Filters[cat.ID]; appui.IsChannel(channel) && len(dims) != 0 {
					channelFilters[channel] = append(channelFilters[channel], dims)
				}
			}
			status := health[p.configID]
			if c.engine.Health(p.id).Err == nil {
				status.OK++
			}
			health[p.configID] = status
			for _, video := range home.Recommended[:min(20, len(home.Recommended))] {
				recommended = append(recommended, toMovie(p, video))
			}
			for _, video := range home.Latest[:min(30, len(home.Latest))] {
				latest = append(latest, toMovie(p, video))
			}
		}
		c.post(func() {
			if token != c.reloadID {
				return
			}
			c.providers = providers
			c.view.Recommended = uniqueMovies(recommended)
			c.view.Latest = uniqueMovies(latest)
			for id, status := range health {
				c.view.Health[id] = status
			}
			c.view.HomeBusy = false
			if c.openFollowAfterReload != "" {
				c.view.OpenFollowing(c.openFollowAfterReload)
				c.openFollowAfterReload = ""
			}
			if c.notifyFollowing != nil {
				c.checkFollowing()
			}
			c.view.ChannelDimensions = make(map[string][]filters.Dimension, len(channelFilters))
			for channel, sources := range channelFilters {
				c.view.ChannelDimensions[channel] = filters.Merge(filters.Defaults(channel, time.Now()), sources...)
			}
			if len(providers) == 0 && len(health) > 0 {
				c.view.HomeStatus = "没有读取到 CMS 站点，可在片源管理查看状态"
			}
			c.channel(c.view.Page)
			if c.view.Page == "results" && strings.TrimSpace(c.view.Query) != "" {
				c.runSearch(c.view.Query)
			}
		})
	}()
}

func (c *catalogue) cancelChannel() {
	if c.channelStop != nil {
		c.channelStop()
		c.channelStop = nil
	}
	c.channelID++
	c.view.ChannelBusy, c.view.ChannelRemote, c.view.ChannelRemoteSort = false, false, false
	c.view.ChannelFiltered, c.view.ChannelStatus = nil, ""
}

type categoryRequest struct {
	provider   provider
	categoryID string
	remote     map[string]string
	local      filters.Selection
	remoteSort bool
}

func (c *catalogue) channel(channel string) {
	c.cancelChannel()
	if !appui.IsChannel(channel) {
		return
	}
	selected := c.view.ChannelSelection()
	var requests []categoryRequest
	var requiresServer, remoteSort bool
	queryable := make(map[string]bool)
	for _, p := range c.providers {
		for _, cat := range p.categories {
			if category(cat.Name, "") != channel {
				continue
			}
			queryable[p.id] = true
			source := p.filters[cat.ID]
			remote, local, include := filters.Resolve(selected, source)
			if !include {
				requiresServer = true
				continue
			}
			sortValues, _, _ := filters.Resolve(filters.Selection{filters.Sort: selected[filters.Sort]}, source)
			sortedBySource := selected[filters.Sort] != "" && len(sortValues) != 0
			requiresServer = requiresServer || len(remote) > 0
			remoteSort = remoteSort || sortedBySource
			requests = append(requests, categoryRequest{p, cat.ID, remote, local, sortedBySource})
		}
	}
	c.view.ChannelRemote, c.view.ChannelRemoteSort = requiresServer, remoteSort
	if !requiresServer && c.view.Channels[channel] != nil {
		return
	}
	if len(requests) == 0 {
		return
	}
	var fallback []appui.Movie
	if requiresServer {
		// Providers without a matching category can still contribute homepage
		// entries where the selected dimensions are available in local metadata.
		_, local, include := filters.Resolve(selected, nil)
		if include {
			for _, group := range [][]appui.Movie{c.view.Recommended, c.view.Latest} {
				for _, m := range group {
					if m.Category == channel && !queryable[m.Site] && m.MatchesFilters(local) {
						fallback = append(fallback, m)
					}
				}
			}
			appui.SortChannelMovies(fallback, selected[filters.Sort])
			c.view.ChannelFiltered = uniqueMovies(slices.Clone(fallback))
		}
	} else {
		// Cache the unfiltered page. The view applies local predicates immediately,
		// including changes made while that request is in flight.
		for i := range requests {
			requests[i].local = nil
		}
	}
	n, err := c.network(c.view.State.Preferences)
	if err != nil {
		c.view.ChannelStatus = err.Error()
		return
	}
	token := c.channelID
	ctx, cancel := context.WithCancel(context.Background())
	c.channelStop = cancel
	c.view.ChannelBusy = true
	go func() {
		defer cancel()
		type categoryResult struct {
			movies []appui.Movie
			err    error
		}
		results := parallel(ctx, len(requests), n.limit, func(ctx context.Context, i int) categoryResult {
			req := requests[i]
			req.provider = req.provider.usingNetwork(n)
			child, stop := context.WithTimeout(ctx, n.timeout)
			defer stop()
			page, err := req.provider.api.FilteredCategory(child, req.categoryID, 1, req.remote)
			if err != nil {
				return categoryResult{err: err}
			}
			var movies []appui.Movie
			for _, item := range page.Videos {
				m := toMovie(req.provider, item)
				m.Category = channel
				if m.MatchesFilters(req.local) {
					movies = append(movies, m)
				}
			}
			if remoteSort && !req.remoteSort {
				appui.SortChannelMovies(movies, selected[filters.Sort])
			}
			return categoryResult{movies: movies}
		})
		if ctx.Err() != nil {
			return
		}
		movies := make([]appui.Movie, 0, len(fallback))
		ok := false
		for _, result := range results {
			movies = append(movies, result.movies...)
			ok = ok || result.err == nil
		}
		movies = uniqueMovies(append(movies, fallback...))
		c.post(func() {
			if token != c.channelID {
				return
			}
			if !ok {
				c.view.ChannelStatus = "暂时无法读取分类"
			} else if !requiresServer {
				if c.view.Channels == nil {
					c.view.Channels = map[string][]appui.Movie{}
				}
				c.view.Channels[channel] = movies
			}
			if requiresServer {
				c.view.ChannelFiltered = movies
			}
			c.view.ChannelBusy = false
		})
	}()
}

func parallel[T any](ctx context.Context, count, limit int, fn func(context.Context, int) T) []T {
	results := make([]T, count)
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(count, limit) {
		wg.Go(func() {
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				results[i] = fn(ctx, i)
			}
		})
	}
send:
	for i := range count {
		select {
		case jobs <- i:
		case <-ctx.Done():
			break send
		}
	}
	close(jobs)
	wg.Wait()
	return results
}

func uniqueMovies(movies []appui.Movie) []appui.Movie {
	seen := map[string]bool{}
	movies = slices.DeleteFunc(movies, func(m appui.Movie) bool {
		if seen[m.Key] {
			return true
		}
		seen[m.Key] = true
		return false
	})
	return movies[:min(len(movies), discover.SourceShelfLimit)]
}

func (c *catalogue) cancelSearch() {
	if c.searchStop != nil {
		c.searchStop()
	}
	c.searchID++
	c.view.SearchBusy = false
}

func (c *catalogue) runSearch(query string) {
	c.cancelSearch()
	token := c.searchID
	c.view.Results, c.view.QueryDone, c.view.SearchStatus = nil, "", ""
	if c.view.HomeBusy {
		c.view.SearchStatus = "正在读取片源，读取后开始搜索"
		return
	}
	n, err := c.network(c.view.State.Preferences)
	if err != nil {
		c.view.SearchStatus = err.Error()
		return
	}
	providers := make(map[string]provider)
	var targets []search.Target
	for _, p := range c.providers {
		if !p.searchable {
			continue
		}
		p = p.usingNetwork(n)
		providers[p.id] = p
		targets = append(targets, search.Target{ID: p.id, Search: func(ctx context.Context, q string) ([]site.Video, error) {
			page, err := p.api.Search(ctx, q, 1)
			return page.Videos, err
		}})
	}
	if len(targets) == 0 {
		c.view.SearchStatus = "请先导入并启用支持搜索的点播配置"
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.searchStop = cancel
	c.view.SearchBusy = true
	go func() {
		defer cancel()
		r := c.engine.Run(ctx, targets, query, search.Options{Limit: n.limit, Timeout: n.timeout, Merge: n.merge, SkipFailed: n.skipFailed})
		if ctx.Err() != nil {
			return
		}
		movies := make([]appui.Movie, 0, len(r.Matches))
		for _, m := range r.Matches[:min(240, len(r.Matches))] {
			ref := m.Offers[0]
			movie := toMovie(providers[ref.SiteID], ref.Video)
			for _, offer := range m.Offers[1:] {
				alt := toMovie(providers[offer.SiteID], offer.Video)
				movie.Routes = append(movie.Routes, alt.Routes...)
				movie.References = append(movie.References, alt.References...)
			}
			movies = append(movies, movie)
		}
		c.post(func() {
			if c.searchID != token {
				return
			}
			c.view.Results, c.view.QueryDone, c.view.SearchBusy = movies, query, false
			c.view.SearchStatus = fmt.Sprintf("已搜索 %d 个站点 · %d 个失败 · %d 个跳过", r.Succeeded, r.Failed, r.Skipped)
		})
	}()
}

func (c *catalogue) detail(movie appui.Movie) {
	if c.detailStop != nil {
		c.detailStop()
	}
	generation := c.view.PlaybackGeneration()
	n, err := c.network(c.view.State.Preferences)
	if err != nil {
		c.view.ApplyDetail(generation, movie, err.Error())
		return
	}
	refs := movie.References
	if len(refs) == 0 && movie.Site != "" {
		refs = []appui.Reference{{SiteID: movie.Site, VideoID: movie.ID}}
	}
	byID := make(map[string]provider)
	for _, p := range c.providers {
		byID[p.id] = p.usingNetwork(n)
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.detailStop = cancel
	c.view.DetailBusy = true
	go func() {
		defer cancel()
		details := parallel(ctx, len(refs), n.limit, func(ctx context.Context, i int) appui.Movie {
			ref := refs[i]
			provider, ok := byID[ref.SiteID]
			if !ok {
				return appui.Movie{}
			}
			child, stop := context.WithTimeout(ctx, n.timeout)
			defer stop()
			v, err := provider.api.Detail(child, ref.VideoID)
			if err != nil {
				return appui.Movie{}
			}
			m := toMovie(provider, v)
			for i, r := range v.Routes {
				for j, e := range r.Episodes {
					play, err := provider.api.Play(child, r, e)
					if err == nil {
						m.Routes[i].Episodes[j].Address = play.Address
						m.Routes[i].Episodes[j].Headers = play.Headers
					}
				}
			}
			return m
		})
		if ctx.Err() != nil {
			return
		}
		result := movie
		result.Routes = nil
		found := false
		for _, m := range details {
			if m.ID == "" {
				continue
			}
			if !found {
				result = m
				result.Key, result.References = movie.Key, movie.References
				found = true
			} else {
				result.Routes = append(result.Routes, m.Routes...)
			}
		}
		message := ""
		if !found {
			result = movie
			message = "站点详情暂时无法读取"
		}
		c.post(func() { c.view.ApplyDetail(generation, result, message) })
	}()
}

var tagSeparators = regexp.MustCompile("[/,，|]+")

func toMovie(p provider, v site.Video) appui.Movie {
	m := appui.Movie{Key: p.id + ":" + v.ID, Site: p.id, ID: v.ID, Title: v.Title, Category: category(v.Category, v.Genre),
		Year: v.Year, Area: v.Area, Tags: tagSeparators.ReplaceAllString(v.Genre, " · "), Poster: v.Poster,
		Description: v.Description, Cast: v.Cast, Notes: v.Remarks, EpisodeCount: v.EpisodeCount, EpisodeStatus: v.Status,
		References: []appui.Reference{{SiteID: p.id, VideoID: v.ID, SiteName: p.name}}}
	for _, r := range v.Routes {
		route := appui.Route{Site: p.name, Name: r.Name}
		for _, e := range r.Episodes {
			route.Episodes = append(route.Episodes, appui.Episode{Name: e.Name, Address: e.Address})
		}
		m.Routes = append(m.Routes, route)
	}
	return m
}

func category(name, genre string) string {
	s := name + " " + genre
	for _, cat := range []string{"短剧", "纪录片", "综艺", "动漫", "电影", "剧集"} {
		if strings.Contains(s, cat) {
			return cat
		}
	}
	for _, pair := range [][2]string{{"纪录", "纪录片"}, {"动画", "动漫"}, {"电视剧", "剧集"}, {"国产剧", "剧集"}, {"欧美剧", "剧集"}, {"港台剧", "剧集"}, {"日韩剧", "剧集"}, {"韩剧", "剧集"}, {"日剧", "剧集"}, {"动作片", "电影"}, {"剧情片", "电影"}, {"喜剧片", "电影"}, {"科幻片", "电影"}, {"爱情片", "电影"}, {"恐怖片", "电影"}} {
		if strings.Contains(s, pair[0]) {
			return pair[1]
		}
	}
	if strings.HasSuffix(name, "剧") {
		return "剧集"
	}
	if strings.HasSuffix(name, "片") {
		return "电影"
	}
	return name
}
