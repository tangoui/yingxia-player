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
