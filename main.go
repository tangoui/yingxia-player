// Yingxia is a desktop media catalogue built with Tango's native canvas.
package main

import (
	"errors"
	"flag"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/tangoui/yingxia-player/internal/appui"
	"github.com/tangoui/yingxia-player/internal/media"
	"github.com/tangoui/yingxia-player/internal/playback"
	"github.com/tangoui/yingxia-player/internal/store"

	"github.com/tangoui/tango"
	"github.com/tangoui/tango/service/paths"
	"github.com/tangoui/tango/sys/autostart"
	"github.com/tangoui/tango/sys/clipboard"
	"github.com/tangoui/tango/sys/dialog"
	"github.com/tangoui/tango/sys/menu"
	"github.com/tangoui/tango/sys/shell"
	systemtheme "github.com/tangoui/tango/sys/theme"
	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/uihost"
)

const applicationID = "com.yingxia.desktop"

func main() {
	dataFile := flag.String("data", "", "path to Yingxia's local settings and history")
	flag.Bool(autostart.LoginArg[2:], false, "started at login")
	flag.Parse()
	customData := *dataFile != ""
	if *dataFile == "" {
		dir, err := paths.Data(applicationID)
		if err != nil {
			log.Fatal(err)
		}
		*dataFile = filepath.Join(dir, "yingxia.json")
	}
	data, err := store.Open(*dataFile)
	if err != nil {
		log.Fatal(err)
	}
	view := appui.New(data)
	view.DesktopCaption = runtime.GOOS == "windows" || runtime.GOOS == "linux"
	quit := true
	app := tango.New(tango.Options{Name: "影匣", ID: applicationID, QuitOnLastClose: &quit})
	app.OnReady(func() {
		prefs := view.State.Preferences
		runner, surface, err := uihost.Open(app, uihost.Options{
			Surface: tango.SurfaceOptions{Title: "影匣", Width: 1360, Height: 860, MinWidth: 820, MinHeight: 620,
				Resizable: true, Centered: true, AcceptFiles: true, Appearance: tango.Appearance{TitleBar: tango.TitleBarHidden}},
		}, view.Draw, ui.RunnerOptions{Theme: appui.TangoTheme(prefs.Theme == "light", prefs.Accent)})
		if err != nil {
			log.Fatal(err)
		}
		view.Video = playback.New(app, runner.Invalidate)
		view.DataDirectory, err = filepath.Abs(filepath.Dir(*dataFile))
		if err != nil {
			log.Fatal(err)
		}
		view.Actions.OpenData = func() error {
			if err := os.MkdirAll(view.DataDirectory, 0700); err != nil {
				return err
			}
			return shell.OpenPath(app, view.DataDirectory)
		}
		service := newCatalogue(view, runner.Post)
		service.posters.trimRenderer = func() { runner.Post(runner.TrimCaches) }
		stopUpdates := installUpdates(view, runner.Post)
		installLoginSettings(view, loginOptions(*dataFile, customData))
		showWindow := installCloseBehavior(app, surface, view)
		service.setupFollowing(app, showWindow)
		view.Actions.Copy = func(value string) error { return clipboard.WriteText(app, value) }
		view.Actions.Pin = func() {
			appearance := surface.Appearance()
			appearance.AlwaysOnTop = !appearance.AlwaysOnTop
			if err := surface.SetAppearance(appearance); err != nil {
				view.Message(err.Error())
			}
		}
		surface.OnClosed(func() {
			stopUpdates()
			view.ClosePlayer()
			service.close()
		})
		view.Actions.FullScreen = func(on bool) {
			if on {
				_ = surface.Fullscreen()
			} else {
				_ = surface.Restore()
			}
		}
		view.Actions.Theme = func(light bool, accent string) {
			app.Post(func() {
				if view.State.Preferences.Theme == "system" {
					if appearance, err := systemtheme.System(app); err == nil {
						light = !appearance.Dark
					}
				}
				runner.SetTheme(appui.TangoTheme(light, accent))
			})
		}
		systemtheme.OnChange(app, func(theme systemtheme.Theme) {
			if view.State.Preferences.Theme == "system" {
				runner.SetTheme(appui.TangoTheme(!theme.Dark, view.State.Preferences.Accent))
			}
		})
		var removeShortcuts func()
		view.Actions.Keys = func() {
			app.Post(func() {
				if runtime.GOOS == "darwin" {
					installMenu(app, runner, view)
					return
				}
				if removeShortcuts != nil {
					removeShortcuts()
				}
				removeShortcuts = installWindowShortcuts(view, runner.Invalidate, func(accelerator string, action func()) (func(), error) {
					return uihost.Shortcut(surface, accelerator, action)
				})
			})
		}
		view.Actions.Language = view.Actions.Keys
		view.Actions.Choose = func(kind string) {
			app.Post(func() { chooseFile(app, surface, runner, view, kind) })
		}
		view.Actions.Backup = func(importing bool) {
			app.Post(func() { backup(app, surface, runner, view, importing) })
		}
		openFiles := func(files []string) {
			if len(files) > 0 {
				openLocal(view, files[0])
				runner.Invalidate()
			}
		}
		surface.OnFilesDropped(func(files []string, _, _ int) { openFiles(files) })
		app.OnOpenFiles(openFiles)
		openFiles(flag.Args())
		view.Refresh()
		view.Actions.Keys()
		service.reload()
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func installMenu(app *tango.App, runner *ui.Runner, view *appui.App) {
	keys := view.Bindings()
	m := menu.New()
	application := m.Submenu("影匣")
	application.Role(menu.Quit).Label = view.Text("退出影匣")
	file := m.Submenu(view.Text("文件"))
	file.Add(view.Text("打开文件…"), func() { view.Shortcut("open"); runner.Invalidate() }).Accelerator = keys["open"]
	file.Add(view.Text("搜索…"), func() { view.Shortcut("search"); runner.Invalidate() }).Accelerator = keys["search"]
	if err := menu.SetAppMenu(app, m); err != nil {
		log.Print(err)
	}
}

func installWindowShortcuts(view *appui.App, invalidate func(), bind func(string, func()) (func(), error)) func() {
	keys := view.Bindings()
	var remove []func()
	for _, command := range []string{"open", "search"} {
		accelerator := keys[command]
		if accelerator == "" {
			continue
		}
		unbind, err := bind(accelerator, func() {
			view.Shortcut(command)
			invalidate()
		})
		if err != nil {
			log.Print(err)
			continue
		}
		remove = append(remove, unbind)
	}
	return func() {
		for _, unbind := range remove {
			unbind()
		}
	}
}

func chooseFile(app *tango.App, surface *tango.Surface, runner *ui.Runner, view *appui.App, kind string) {
	opts := dialog.FileOptions{Parent: surface, Title: view.Text("打开文件")}
	switch kind {
	case "config":
		opts.Title = view.Text("选择片源配置")
	case "subtitle":
		opts.Title = view.Text("添加外挂字幕")
		opts.Filters = []dialog.FileFilter{{Name: view.Text("字幕"), Patterns: []string{"*.srt", "*.ass", "*.ssa", "*.vtt"}}}
	case "folder":
		opts.Title, opts.PickFolders = view.Text("打开文件夹"), true
	}
	files, err := dialog.Open(app, opts)
	if err != nil {
		if !errors.Is(err, dialog.ErrCanceled) {
			view.Message(err.Error())
			runner.Invalidate()
		}
		return
	}
	if len(files) == 0 {
		return
	}
	path := files[0]
	switch kind {
	case "config":
		if view.Modal == "import" {
			view.Address = path
			view.Actions.Import(view.ImportKind, path, view.SourceName)
		}
	case "subtitle":
		view.AddSubtitle(path)
	case "folder":
		go func() {
			files, err := media.Directory(path, media.Unknown)
			movies := make([]appui.Movie, 0, len(files))
			for _, file := range files {
				movies = append(movies, appui.LocalMovie(file, filepath.Base(file)))
			}
			runner.Post(func() {
				if err != nil {
					view.Message(err.Error())
					return
				}
				view.Navigate("local")
				view.Local = movies
				view.LocalFolder = path
			})
		}()
	default:
		openLocal(view, path)
	}
	runner.Invalidate()
}

func openLocal(view *appui.App, path string) {
	kind := media.FileKind(path)
	if kind == media.Unknown {
		view.Message("请选择音频或视频文件")
		return
	}
	if kind == media.Audio {
		absolute, err := filepath.Abs(path)
		if err != nil {
			view.Message(err.Error())
			return
		}
		path = absolute
	}
	view.Navigate("local")
	view.OpenLocal(path, filepath.Base(path))
}

func backup(app *tango.App, surface *tango.Surface, runner *ui.Runner, view *appui.App, importing bool) {
	opts := dialog.FileOptions{Parent: surface, Title: view.Text("导出影匣备份"), Filename: "影匣备份.json",
		Filters: []dialog.FileFilter{{Name: "JSON", Patterns: []string{"*.json"}}}}
	var path string
	var err error
	if importing {
		opts.Title = view.Text("恢复影匣备份")
		var files []string
		files, err = dialog.Open(app, opts)
		if err == nil && len(files) > 0 {
			path = files[0]
		}
	} else {
		path, err = dialog.Save(app, opts)
	}
	if err != nil || path == "" {
		if err != nil && !errors.Is(err, dialog.ErrCanceled) {
			view.Message(err.Error())
			runner.Invalidate()
		}
		return
	}
	go func() {
		if importing {
			err = view.Store.ImportFile(path)
		} else {
			var data []byte
			data, err = view.Store.Export()
			if err == nil {
				err = store.WriteFile(path, data)
			}
		}
		runner.Post(func() {
			if err != nil {
				view.Message(err.Error())
				return
			}
			if importing {
				view.Refresh()
				view.Actions.Keys()
				view.Actions.Reload()
				view.Message("已恢复备份")
			} else {
				view.Message("已导出备份")
			}
		})
	}()
}
