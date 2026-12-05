package main

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/tangoui/tango/sys/autostart"
)

func TestIsolatedLoginItem(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Tango uses the Windows registry for login items")
	}
	dir := t.TempDir()
	options := loginOptions(filepath.Join(dir, "isolated.json"), true)
	if options.ID == applicationID {
		t.Fatal("isolated data would edit the default login item")
	}
	options.Dir = dir
	check := func(want bool) {
		t.Helper()
		got, err := autostart.IsEnabled(options)
		if err != nil || got != want {
			t.Fatalf("login enabled = %v, %v, want %v", got, err, want)
		}
	}
	check(false)
	if err := autostart.Enable(options); err != nil {
		t.Fatal(err)
	}
	check(true)
	if err := autostart.Disable(options); err != nil {
		t.Fatal(err)
	}
	check(false)
}
