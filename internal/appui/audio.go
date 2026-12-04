package appui

import (
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/text"
	"github.com/tangoui/tango/video"
	"github.com/tangoui/yingxia-player/internal/media"
	"github.com/tangoui/yingxia-player/internal/playback"
	"github.com/tangoui/yingxia-player/internal/store"
)

func (p *playerState) openAudioPlaylist() {
	path, ok := strings.CutPrefix(p.movie.Key, "file:")
	if !ok || media.FileKind(path) != media.Audio {
		return
	}
	paths, _ := media.Directory(filepath.Dir(path), media.Audio)
	path = filepath.Clean(path)
	index := slices.Index(paths, path)
	if index < 0 {
		paths, index = []string{path}, 0
	}
	p.localAudio = make([]Episode, len(paths))
	for i, file := range paths {
		p.localAudio[i] = Episode{Name: filepath.Base(file), Address: file}
	}
	p.episode = index
}

func (p *playerState) audioOnly() bool {
	return p.playbackState.AudioOnly || !p.opened && len(p.localAudio) > 0
}

func (a *App) playbackHistory(key string) store.Entry {
	for _, entry := range a.State.History {
		if entry.Key == key {
			return entry
		}
	}
	return store.Entry{}
}

func (p *playerState) restoreAudio(entry store.Entry) {
	p.position = 0
	if entry.Duration > playback.AudioResumeThreshold.Seconds() && entry.Position < entry.Duration {
		p.position = entry.Position
	}
}

func (p *playerState) loadAudioTags(path string) {
	result := make(chan playback.AudioInfo, 1)
	p.audioTags = result
	go func() { result <- playback.ReadAudioInfo(path) }()
}

func (a *App) syncAudio(c *ui.Context, p *playerState) {
	select {
	case p.audioInfo = <-p.audioTags:
		p.audioTags = nil
	default:
	}
	state := p.playbackState
	if state.AudioOnly && state.Phase == video.Ready && state.Width > 0 &&
		!p.coverRequested && p.audioTags == nil && p.audioInfo.Cover == nil {
		p.coverRequested = true
		p.audioCover = a.engine().CaptureAudioCover()
	}
	select {
	case p.audioInfo.Cover = <-p.audioCover:
		p.audioCover = nil
	default:
	}
	if p.audioTags != nil || p.audioCover != nil {
		c.WakeAt(c.Now().Add(100 * time.Millisecond))
	}
}

func (a *App) audioStage(c *ui.Context, p *playerState, mini bool) {
	info := p.audioInfo.WithFallback(p.movie.Title)
	coverSize := min(float32(230), max(124, (c.Size().W-350)*.31), max(124, (c.Size().H-208)*.60))
	titleSize, gap, pad := float32(30), float32(28), float32(36)
	if mini {
		coverSize, titleSize, gap, pad = 100, 17, 16, 22
	}
	ui.Div(c, fillBounds(), layout.Center(), layout.PadVH(0, pad)).Bg(hex(0x171923)).Body(func() {
		ui.Row(c, func() {
			if info.Cover != nil {
				ui.Image(c, info.Cover).Fit("contain").Size(coverSize, coverSize).Radius(7).Alt("封面")
			} else {
				m := Movie{Key: p.movie.Key, Title: info.Title}
				a.art(c, m, false, false, layout.Size(coverSize, coverSize))
			}
			ui.Column(c, func() {
				heading(c, info.Title, titleSize, white).Weight(text.Semibold).Lines(2).Ellipsis()
				if info.Artist != "" {
					label(c, info.Artist, 14, opacity(white, 207)).Ellipsis()
				}
				if info.Album != "" {
					label(c, info.Album, 13, opacity(white, 161)).Ellipsis()
				}
			}, layout.W(min(coverSize*1.5, c.Size().W-2*pad-coverSize-gap)), layout.Gap(8))
		}, layout.Middle(), layout.Gap(gap))
	})
}
