package main

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/tangoui/yingxia-player/internal/appui"
	"github.com/tangoui/yingxia-player/internal/site"
	"github.com/tangoui/yingxia-player/internal/store"
)

func TestFollowingUsesAvailableEpisodesAndPersistsDeduplication(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	data, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	entry := store.Entry{Key: "site:series", SiteID: "site", VideoID: "series", Updated: time.Now()}
	if err := data.Update(func(s *store.State) { s.Following = []store.Entry{entry} }); err != nil {
		t.Fatal(err)
	}
	log := 0
	c := &catalogue{view: appui.New(data), notifyFollowing: func(entry store.Entry, count int) error {
		log++
		if entry.AvailableEpisodes != 2 || count != 3 {
			t.Fatalf("notification %d -> %d", entry.AvailableEpisodes, count)
		}
		if log == 1 {
			return errors.New("temporary notification error")
		}
		return nil
	}}
	video := site.Video{EpisodeCount: 24, Routes: []site.Route{
		{Episodes: []site.Episode{{Address: "/one"}, {Address: "/two"}, {}}},
		{Episodes: []site.Episode{{Address: "/one"}}},
	}}
	c.recordFollowing(entry, availableEpisodes(video))
	if log != 0 || c.view.State.Following[0].AvailableEpisodes != 2 {
		t.Fatalf("initial count %d, notifications %d", c.view.State.Following[0].AvailableEpisodes, log)
	}
	c.recordFollowing(entry, 3)
	if c.view.State.Following[0].AvailableEpisodes != 2 {
		t.Fatalf("failed notification discarded retry state")
	}
	c.recordFollowing(entry, 3)
	reopened, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	c.view = appui.New(reopened)
	for _, count := range []int{3, 1, 3} {
		c.recordFollowing(entry, count)
	}
	if log != 2 || c.view.State.Following[0].AvailableEpisodes != 3 {
		t.Fatalf("restart: notifications %d, available %d", log, c.view.State.Following[0].AvailableEpisodes)
	}
	c.view.OpenFollowing(entry.Key)
	if c.view.Page != "follow" || c.view.Player == nil {
		t.Fatalf("notification route did not open the followed title")
	}
}
