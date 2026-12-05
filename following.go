package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/tangoui/tango"
	"github.com/tangoui/tango/sys/notify"
	"github.com/tangoui/yingxia-player/internal/site"
	"github.com/tangoui/yingxia-player/internal/store"
)

const followCheckInterval = 15 * time.Minute

func (c *catalogue) setupFollowing(app *tango.App, showWindow func()) {
	c.notifyFollowing = func(entry store.Entry, count int) error {
		allowed, err := notify.RequestPermission(app)
		if err != nil {
			return err
		}
		if !allowed {
			return fmt.Errorf("系统通知未授权")
		}
		_, err = notify.Send(app, notify.Message{Title: entry.Title,
			Body: c.view.Format("新增 %d 集，现有 %d 集", count-entry.AvailableEpisodes, count),
			Data: entry.Key})
		return err
	}
	notify.OnClickWithData(app, func(_, key string) {
		if key == "" {
			return
		}
		showWindow()
		c.post(func() {
			if c.closed {
				return
			}
			if c.view.HomeBusy {
				c.openFollowAfterReload = key
				return
			}
			c.view.OpenFollowing(key)
		})
	})
}

func (c *catalogue) checkFollowing() {
	if c.closed {
		return
	}
	if c.followTimer != nil {
		c.followTimer.Stop()
	}
	c.followTimer = time.AfterFunc(followCheckInterval, func() { c.post(c.checkFollowing) })
	if c.followStop != nil {
		c.followStop()
	}
	if !c.view.FollowNotificationsEnabled() || len(c.providers) == 0 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.followStop = cancel
	entries := slices.Clone(c.view.State.Following)
	n, err := c.network(c.view.State.Preferences)
	if err != nil {
		cancel()
		return
	}
	byID := make(map[string]site.Provider, len(c.providers))
	for _, p := range c.providers {
		byID[p.id] = p.usingNetwork(n).api
	}
	go func() {
		counts := parallel(ctx, len(entries), n.limit, func(ctx context.Context, i int) int {
			entry := entries[i]
			api := byID[entry.SiteID]
			if api == nil || entry.VideoID == "" {
				return 0
			}
			child, stop := context.WithTimeout(ctx, n.timeout)
			defer stop()
			video, err := api.Detail(child, entry.VideoID)
			if err != nil {
				return 0
			}
			return availableEpisodes(video)
		})
		c.post(func() {
			defer cancel()
			if ctx.Err() != nil || c.closed || !c.view.FollowNotificationsEnabled() {
				return
			}
			for i, entry := range entries {
				c.recordFollowing(entry, counts[i])
			}
		})
	}()
}

func availableEpisodes(video site.Video) int {
	best := 0
	for _, route := range video.Routes {
		count := 0
		for _, episode := range route.Episodes {
			if episode.Address != "" {
				count++
			}
		}
		best = max(best, count)
	}
	return best
}

func (c *catalogue) recordFollowing(previous store.Entry, count int) {
	match := func(entry store.Entry) bool {
		return entry.Key == previous.Key && entry.SiteID == previous.SiteID &&
			entry.VideoID == previous.VideoID && entry.Updated.Equal(previous.Updated)
	}
	index := slices.IndexFunc(c.view.State.Following, match)
	if index < 0 {
		return
	}
	entry := c.view.State.Following[index]
	if count <= entry.AvailableEpisodes {
		return
	}
	if entry.AvailableEpisodes > 0 && c.notifyFollowing != nil {
		if err := c.notifyFollowing(entry, count); err != nil {
			return
		}
	}
	c.view.Update(func(state *store.State) {
		if i := slices.IndexFunc(state.Following, match); i >= 0 {
			state.Following[i].AvailableEpisodes = count
		}
	})
}
