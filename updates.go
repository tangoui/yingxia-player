package main

import (
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"runtime"
	"time"

	"github.com/tangoui/yingxia-player/internal/appui"
	"github.com/tangoui/yingxia-player/internal/releaseupdate"
)

// Release builds can supply a trusted index and the corresponding public key.
var updateIndexURL, updatePublicKey string

//go:embed tan.json
var releaseConfig []byte

func installUpdates(view *appui.App, post func(func())) func() {
	var config struct{ Version string }
	_ = json.Unmarshal(releaseConfig, &config)
	key, _ := base64.StdEncoding.DecodeString(updatePublicKey)
	client, configError := releaseupdate.New(nil, updateIndexURL, ed25519.PublicKey(key))
	var stop context.CancelFunc
	var generation uint64
	cancel := func() {
		generation++
		if stop != nil {
			stop()
		}
	}
	view.Actions.CheckUpdate = func(manual bool) {
		cancel()
		view.UpdateBusy = false
		if configError != nil {
			view.UpdateStatus = configError.Error()
			return
		}
		if !manual && !view.ShouldDownloadUpdates() {
			view.UpdateStatus = ""
			return
		}
		channel, automatic := view.UpdateChannel(), view.ShouldDownloadUpdates()
		dir := filepath.Join(view.DataDirectory, "updates", channel)
		view.UpdateBusy, view.UpdateStatus = true, "正在检查更新…"
		ctx, cancelCheck := context.WithTimeout(context.Background(), 5*time.Minute)
		stop = cancelCheck
		token := generation
		go func() {
			defer cancelCheck()
			check, cancelIndex := context.WithTimeout(ctx, 12*time.Second)
			release, err := client.Check(check, channel, config.Version, runtime.GOOS, runtime.GOARCH)
			cancelIndex()
			if err == nil && release != nil && automatic {
				_, err = client.Download(ctx, release, dir)
			}
			post(func() {
				if token != generation {
					return
				}
				view.UpdateBusy = false
				switch {
				case err != nil:
					view.UpdateStatus = err.Error()
				case release == nil:
					view.UpdateStatus = "已是最新版本"
				case automatic:
					view.UpdateStatus = view.Format("已下载并校验 %s", release.Version)
				default:
					view.UpdateStatus = view.Format("可用版本 %s", release.Version)
				}
			})
		}()
	}
	view.Actions.CheckUpdate(false)
	return cancel
}
