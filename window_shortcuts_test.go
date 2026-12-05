package main

import (
	"testing"

	"github.com/tangoui/yingxia-player/internal/appui"
	"github.com/tangoui/yingxia-player/internal/store"
)

func TestWindowShortcutsWithoutMenu(t *testing.T) {
	state, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	view := appui.New(state)
	var chosen string
	view.Actions.Choose = func(kind string) { chosen = kind }
	active := map[string]func(){}
	bind := func(key string, action func()) (func(), error) {
		active[key] = action
		return func() { delete(active, key) }, nil
	}
	invalidations := 0
	invalidate := func() { invalidations++ }
	remove := installWindowShortcuts(view, invalidate, bind)
	if active["CmdOrCtrl+O"] == nil || active["CmdOrCtrl+K"] == nil {
		t.Fatalf("default shortcuts missing: %v", active)
	}
	active["CmdOrCtrl+O"]()
	active["CmdOrCtrl+K"]()
	if chosen != "video" || !view.SearchOpen || invalidations != 2 {
		t.Fatalf("open=%q search=%v redraws=%d", chosen, view.SearchOpen, invalidations)
	}
	remove()
	view.State.Preferences.Keys["search"] = "CmdOrCtrl+Shift+K"
	remove = installWindowShortcuts(view, invalidate, bind)
	defer remove()
	if active["CmdOrCtrl+K"] != nil || active["CmdOrCtrl+Shift+K"] == nil {
		t.Fatal("search shortcut was not replaced by the configured binding")
	}
	remove()
	view.State.Preferences.Keys["search"] = ""
	remove = installWindowShortcuts(view, invalidate, bind)
	defer remove()
	if len(active) != 1 || active["CmdOrCtrl+O"] == nil {
		t.Fatalf("cleared search shortcut should be unregistered: %v", active)
	}
}
