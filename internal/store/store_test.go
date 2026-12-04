package store

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBackupRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	backup, err := os.ReadFile("testdata/backup.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Import(backup); err != nil {
		t.Fatal(err)
	}
	state := s.Snapshot()
	if state.Preferences.Theme != "light" || state.Preferences.Douban || len(state.Sources) != 1 ||
		len(state.History) != 1 || len(state.Following) != 1 || state.Skip["test:1"].Intro != 15 {
		t.Fatalf("wrong restored data: %+v", state)
	}
	state.Skip["test:1"] = Skip{}
	state.Sources[0].Name = "changed"
	if err := s.Import([]byte(`{"version":77}`)); err == nil {
		t.Fatal("accepted unsupported version")
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Snapshot().Skip["test:1"].Intro != 15 ||
		s.Snapshot().Sources[0].Name != "测试片库" || !slices.Equal(s.Snapshot().Sources, reopened.Snapshot().Sources) {
		t.Fatal("invalid import or snapshot mutation changed the backup")
	}
}

func TestChannelFilterPreferencesRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"preferences":{"theme":"light"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil || s.Snapshot().Preferences.Theme != "light" {
		t.Fatalf("open old preferences: %v", err)
	}
	const saved = `{"version":1,"preferences":{"channel_filters":{"version":1,"channels":{"电影":[
		{"key":"year","values":[]},{"key":"area","hidden":true,"values":null},{"key":"genre","values":["喜剧","科幻"]}
	]}}}}`
	if err := s.Import([]byte(saved)); err != nil {
		t.Fatal(err)
	}
	restored, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	rules := restored.Snapshot().Preferences.ChannelFilters.Channels["电影"]
	if rules[0].Key != "year" || rules[0].Values == nil || !rules[1].Hidden || rules[1].Values != nil ||
		!slices.Equal(rules[2].Values, []string{"喜剧", "科幻"}) {
		t.Fatalf("restored rules: %+v", rules)
	}
	rules[2].Values[0] = "改动"
	for _, invalid := range []string{
		`{"version":1,"preferences":{"channel_filters":{"version":9}}}`,
		`{"version":1,"preferences":{"channel_filters":{"version":1,"channels":{"电影":[{"key":"year"},{"key":"year"}]}}}}`,
		`{"version":1,"preferences":{"channel_filters":{"version":1,"channels":{"动漫":[{"key":"area","values":["内地","国产"]}]}}}}`,
	} {
		if err := restored.Import([]byte(invalid)); err == nil {
			t.Fatalf("accepted %s", invalid)
		}
	}
	if got := restored.Snapshot().Preferences.ChannelFilters.Channels["电影"][2].Values[0]; got != "喜剧" {
		t.Fatalf("snapshot or rejected import modified state: %q", got)
	}
}
