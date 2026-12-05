package appui

import (
	"path/filepath"
	"testing"

	"github.com/tangoui/yingxia-player/internal/store"
)

func TestInterfaceLanguagePersistsAndPreservesOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	data, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := data.Update(func(s *store.State) {
		s.Preferences.Options["语言"] = "繁體中文"
		s.Preferences.Options["硬件解码"] = "关闭"
		s.Preferences.Keys["search"] = "Ctrl+Alt+K"
	}); err != nil {
		t.Fatal(err)
	}
	a := New(data)
	if a.Language() != "zh-Hant" || a.Text("设置") != "設定" {
		t.Fatalf("legacy language: %s, %s", a.Language(), a.Text("设置"))
	}
	for _, language := range []string{"en", "zh-Hans", "zh-Hant", "en"} {
		a.SetLanguage(language)
		reopened, err := store.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		b := New(reopened)
		if b.Language() != language || b.option("硬件解码", "") != "关闭" || b.Bindings()["search"] != "Ctrl+Alt+K" {
			t.Fatalf("after setting %s: %+v", language, b.State.Preferences)
		}
	}
	if got := a.Format("第 %d 集", 5); got != "Episode 5" {
		t.Errorf("localized format: %q", got)
	}
	if got := a.Text("未知来源文案"); got != "未知来源文案" {
		t.Errorf("fallback changed unknown text: %q", got)
	}
}
