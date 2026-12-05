package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/tangoui/tango"
	"github.com/tangoui/tango/sys/autostart"
	"github.com/tangoui/tango/sys/menu"
	"github.com/tangoui/tango/sys/tray"
	"github.com/tangoui/yingxia-player/internal/appui"
)

func loginOptions(dataPath string, customData bool) autostart.Options {
	opts := autostart.Options{ID: applicationID, Name: "影匣"}
	if customData {
		dataPath, _ = filepath.Abs(dataPath)
		digest := sha256.Sum256([]byte(dataPath))
		opts.ID = fmt.Sprintf("%s.profile-%x", applicationID, digest[:8])
		opts.Args = []string{"-data=" + dataPath}
	}
	return opts
}

func installLoginSettings(view *appui.App, opts autostart.Options) {
	view.Actions.LoginStatus = func() (bool, error) { return autostart.IsEnabled(opts) }
	view.Actions.Login = func(enabled bool) error {
		if enabled {
			return autostart.Enable(opts)
		}
		return autostart.Disable(opts)
	}
}

func installCloseBehavior(app *tango.App, surface *tango.Surface, view *appui.App) func() {
	var icon *tray.Tray
	show := func() {
		surface.Show()
		surface.Focus()
	}
	hide := func() bool {
		if !view.HideWhenClosed() || !systemTrayReachable() {
			return false
		}
		if icon == nil {
			candidate, err := tray.New(app, tray.Options{Icon: appui.BrandPNG(), Tooltip: "影匣"})
			if err != nil {
				return false
			}
			actions := menu.New()
			actions.Add("打开影匣", show)
			actions.Separator()
			actions.Add("退出影匣", func() {
				view.ClosePlayer()
				surface.Close()
				app.Quit()
			})
			if err := candidate.SetMenu(actions); err != nil {
				candidate.Remove()
				return false
			}
			candidate.OnClick(show)
			icon = candidate
		}
		surface.Hide()
		return true
	}
	surface.OnClose(func() bool { return !hide() })
	view.Actions.CloseWindow = func() {
		app.Post(func() {
			if !hide() {
				surface.Close()
			}
		})
	}
	app.OnEventKind(tango.EventReopen, func(tango.AppEvent) { show() })
	surface.OnClosed(func() {
		if icon != nil {
			icon.Remove()
		}
	})
	return show
}

func systemTrayReachable() bool {
	if runtime.GOOS != "linux" {
		return true
	}
	// AppIndicator can initialize without any panel capable of showing it.
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	output, err := exec.CommandContext(ctx, "gdbus", "call", "--session",
		"--dest", "org.kde.StatusNotifierWatcher", "--object-path", "/StatusNotifierWatcher",
		"--method", "org.freedesktop.DBus.Properties.Get",
		"org.kde.StatusNotifierWatcher", "IsStatusNotifierHostRegistered").Output()
	return err == nil && bytes.Contains(output, []byte("<true>"))
}
