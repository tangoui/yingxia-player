package main

import (
	"context"
	"fmt"

	"github.com/tangoui/yingxia-player/internal/appui"
	"github.com/tangoui/yingxia-player/internal/iptv"
	"github.com/tangoui/yingxia-player/internal/store"
)

func (c *catalogue) loadLive(ctx context.Context, token uint64, n networkOptions, sources []store.Source) {
	var lists []store.Source
	for _, source := range sources {
		if source.Enabled && source.Kind == "live" {
			lists = append(lists, source)
		}
	}
	type result struct {
		channels []iptv.Channel
		err      error
	}
	results := parallel(ctx, len(lists), n.limit, func(ctx context.Context, i int) result {
		child, stop := context.WithTimeout(ctx, n.timeout)
		defer stop()
		list := lists[i]
		channels, err := iptv.Load(child, n.client, list.Address, list.Name, n.agent)
		return result{channels, err}
	})
	if ctx.Err() != nil {
		return
	}
	c.post(func() {
		if token != c.reloadID {
			return
		}
		c.view.LiveBusy = false
		var channels []iptv.Channel
		var failures int
		for i, r := range results {
			health := appui.SourceHealth{OK: len(r.channels), Total: len(r.channels)}
			if r.err != nil {
				failures++
				health.Error = r.err.Error()
			}
			c.view.Health[lists[i].ID] = health
			channels = append(channels, r.channels...)
		}
		c.view.LiveChannels = channels
		if failures > 0 {
			c.view.LiveStatus = fmt.Sprintf("%d 个直播列表读取失败，可在片源管理中查看原因", failures)
		}
	})
}
