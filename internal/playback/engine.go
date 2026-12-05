// Package playback manages the lifetime and playback state of Yingxia's media player.
package playback

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/store"

	"github.com/tangoui/tango"
	"github.com/tangoui/tango/sys/power"
	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/theme"
	"github.com/tangoui/tango/video"
)

const OpenTimeout = 30 * time.Second
const checkpointInterval = 5 * time.Second

type Request struct {
	Address                       string
	Headers                       map[string]string
	Position                      float64
	Entry                         store.Entry
	Speed, Volume                 float64
	Live, Local, Subtitles, Muted bool
	CaptionBoxes                  bool
	Hardware                      video.HardwareDecoding
	OpenNoticeAfter               time.Duration
	HLSMaster                     []byte

	Overlay     func()
	Placeholder theme.Color
	Radius      float32
}

type Snapshot struct {
	video.State
	AudioOnly     bool
	StartupNotice time.Duration
	Err           error
}

type backend interface {
	Open(string, video.OpenOptions) error
	State() video.State
	VideoError() error
	Tracks() ([]video.Track, error)
	Screenshot(string) error
	Close() error
	Play() error
	Pause() error
	Seek(time.Duration, video.SeekMode) error
	SetSpeed(float64) error
	SetVolume(float64) error
	SetMuted(bool) error
	SetHardwareDecoding(video.HardwareDecoding) error
}

// Engine is used on the Tango UI thread. The application invalidates its
// runner when the native player delivers events on that thread.
type Engine struct {
	create                         func(bool, func(video.Event)) (backend, error)
	player                         backend
	request                        Request
	generation                     uint64
	started, lastSave              time.Time
	latest                         video.State
	position, duration             time.Duration
	err, eventError                error
	seenMedia, skippedIntro, ended bool
	audioOnly                      bool
	audioExtension                 string
	videoOutput                    bool
	loadedAt, nextTrackCheck       time.Time
	savedPosition, savedDuration   time.Duration
	captions                       []caption
	showCaptions                   bool
	inhibitSleep                   func(audioOnly bool) func()
	releaseSleep                   func()
	keepAwake, sleepAttempted      bool
	stopHLS                        func()
}

func New(app *tango.App, invalidate func()) *Engine {
	return &Engine{create: func(withVideo bool, event func(video.Event)) (backend, error) {
		return video.New(app, video.Options{Video: withVideo, OnEvent: func(e video.Event) {
			event(e)
			invalidate()
		}})
	}, inhibitSleep: func(audioOnly bool) func() {
		acquire := power.KeepDisplayOn
		if audioOnly {
			acquire = power.KeepAwake
		}
		block, err := acquire(app, "Yingxia media playback")
		if err != nil {
			return nil
		}
		return block.Release
	}}
}

func (e *Engine) Open(now time.Time, req Request) {
	e.syncSleep(false)
	e.closeHLS()
	if req.OpenNoticeAfter == 0 {
		req.OpenNoticeAfter = OpenTimeout
	}
	// The overlay is valid only during Draw and belongs to that frame.
	req.Overlay = nil
	e.request, e.started, e.lastSave = req, now, time.Time{}
	e.latest = video.State{}
	e.position, e.duration, e.savedPosition, e.savedDuration = 0, 0, 0, 0
	e.err, e.eventError = nil, nil
	e.seenMedia, e.skippedIntro, e.ended = false, false, false
	e.audioExtension = req.audioFileExtension()
	e.audioOnly = e.audioExtension != ""
	e.loadedAt, e.nextTrackCheck = time.Time{}, time.Time{}
	e.captions, e.showCaptions = nil, false
	if req.Address == "" {
		e.Close()
		e.err = fmt.Errorf("该集暂无可用播放地址")
		return
	}
	withVideo := !e.audioOnly || e.audioExtension == ".ogg"
	if e.player != nil && e.videoOutput != withVideo {
		e.Close()
	}
	if e.player == nil {
		e.generation++
		gen := e.generation
		p, err := e.create(withVideo, func(event video.Event) {
			if gen == e.generation && event.Kind == video.Error {
				e.eventError = event.Err
			}
		})
		if err != nil {
			hint := map[string]string{"darwin": "安装 Homebrew mpv（brew install mpv）", "linux": "安装系统的 libmpv.so.2（Ubuntu 软件包 libmpv2）", "windows": "将 libmpv-2.dll 放在影匣程序旁"}[runtime.GOOS]
			e.err = fmt.Errorf("无法初始化 libmpv，请%s。%w", hint, err)
			return
		}
		e.player, e.videoOutput = p, withVideo
	}
	if len(req.HLSMaster) != 0 {
		if address, stop, err := serveHLSMaster(req.HLSMaster); err == nil {
			req.Address, e.request.Address, e.stopHLS = address, address, stop
		}
		e.request.HLSMaster = nil
	}
	headers := make(http.Header, len(req.Headers))
	for name, value := range req.Headers {
		headers.Set(name, value)
	}
	opts := video.OpenOptions{Headers: headers}
	if !req.Live && (!e.audioOnly || req.Entry.Duration > AudioResumeThreshold.Seconds()) {
		opts.Start = seconds(req.Position)
	} else {
		e.request.Position = 0
	}
	if req.Local && req.Subtitles && !e.audioOnly {
		opts.Subtitles = sameNameSubtitles(req.Address)
		if req.CaptionBoxes {
			for _, path := range opts.Subtitles {
				if e.captions = loadCaptionBoxes(path); len(e.captions) > 0 {
					break
				}
			}
		}
	}
	if err := e.player.SetHardwareDecoding(req.Hardware); err != nil {
		e.fail(err)
		return
	}
	if err := e.player.Open(req.Address, opts); err != nil {
		e.fail(err)
		return
	}
	if err := e.SetAudio(req.Volume, req.Muted); err != nil {
		e.fail(err)
		return
	}
	if err := e.SetSpeed(req.Speed); err != nil {
		e.fail(err)
		return
	}
	if err := e.SetPaused(false); err != nil {
		e.fail(err)
	}
}

func (e *Engine) Draw(c *ui.Context, req Request, bounds ...layout.Option) {
	p, _ := e.player.(*video.Player)
	v := ui.Video(c, p, bounds...).Fit(ui.VideoContain).Radius(req.Radius).Placeholder(req.Placeholder)
	if req.Overlay != nil {
		v.Body(req.Overlay)
	}
}

func (e *Engine) Poll(now time.Time, skip store.Skip) Snapshot {
	if e.err != nil {
		return Snapshot{State: video.State{Phase: video.Failed}, AudioOnly: e.audioOnly, Err: e.err}
	}
	if e.player == nil {
		return Snapshot{}
	}
	state := e.observe()
	if err := e.player.VideoError(); err != nil {
		e.fail(err)
		return e.Poll(now, skip)
	}
	if state.Phase == video.Failed {
		err := e.eventError
		if err == nil {
			err = fmt.Errorf("片源无法播放")
		}
		e.fail(err)
		return e.Poll(now, skip)
	}
	if state.Phase == video.Ready {
		e.detectAudio(now, state)
		e.seenMedia = e.seenMedia || e.audioOnly || state.Width > 0 && state.Height > 0
	}
	if state.Phase == video.Ready && !e.request.Live && !e.audioOnly && !e.ended {
		intro, outro := time.Duration(skip.Intro)*time.Second, time.Duration(skip.Outro)*time.Second
		if !e.skippedIntro && !state.Buffering && state.Duration > 0 && state.Position >= seconds(e.request.Position) {
			e.skippedIntro = true
			if intro > 0 && state.Position < intro && intro < state.Duration {
				_ = e.Seek(intro.Seconds())
			}
		}
		if outro > 0 && state.Duration > intro+outro && state.Position >= state.Duration-outro {
			_ = e.SetPaused(true)
			e.ended = true
		}
	}
	if e.ended {
		state.Phase, state.Paused, state.Buffering = video.Ended, true, false
	}
	e.syncSleep(e.keepAwake && e.seenMedia && state.Phase == video.Ready && !state.Paused)
	var notice time.Duration
	if !e.seenMedia && state.Phase != video.Ended && e.request.OpenNoticeAfter > 0 && !now.Before(e.started.Add(e.request.OpenNoticeAfter)) {
		notice = e.request.OpenNoticeAfter
	}
	return Snapshot{State: state, AudioOnly: e.audioOnly, StartupNotice: notice}
}

func (e *Engine) SetKeepAwake(enabled bool) {
	e.keepAwake = enabled
	if !enabled {
		e.syncSleep(false)
	}
}

func (e *Engine) syncSleep(active bool) {
	if !active {
		if e.releaseSleep != nil {
			e.releaseSleep()
			e.releaseSleep = nil
		}
		e.sleepAttempted = false
		return
	}
	if !e.sleepAttempted && e.inhibitSleep != nil {
		e.sleepAttempted = true
		e.releaseSleep = e.inhibitSleep(e.audioOnly)
	}
}

func (e *Engine) observe() video.State {
	if e.player == nil {
		return e.latest
	}
	state := e.player.State()
	if state.Source != e.request.Address {
		return e.latest
	}
	e.latest = state
	if state.Phase == video.Ready {
		if state.Duration > 0 && (e.position > 0 || state.Position >= seconds(e.request.Position)) {
			e.position, e.duration = state.Position, state.Duration
		}
	}
	if state.Phase == video.Ended {
		e.ended = true
		e.duration = max(e.duration, state.Duration)
	}
	if e.ended {
		e.position = e.duration
	}
	return state
}

func (e *Engine) Checkpoint(now time.Time, force bool) *store.Entry {
	if e.request.Live || e.request.Entry.Key == "" || !force && now.Before(e.lastSave.Add(checkpointInterval)) {
		return nil
	}
	e.observe()
	if e.duration <= 0 || e.audioOnly && e.duration <= AudioResumeThreshold ||
		e.position == e.savedPosition && e.duration == e.savedDuration {
		return nil
	}
	e.lastSave, e.savedPosition, e.savedDuration = now, e.position, e.duration
	entry := e.request.Entry
	entry.Position, entry.Duration, entry.Updated = e.position.Seconds(), e.duration.Seconds(), now
	return &entry
}

func (e *Engine) SetPaused(paused bool) error {
	if e.player == nil {
		return nil
	}
	if paused {
		if err := e.player.Pause(); err != nil {
			return err
		}
		e.syncSleep(false)
		return nil
	}
	return e.player.Play()
}

func (e *Engine) Seek(position float64) error {
	if e.player == nil || e.latest.Phase != video.Ready || e.latest.Duration <= 0 || e.request.Live || e.ended {
		return nil
	}
	return e.player.Seek(min(seconds(position), e.latest.Duration), video.SeekExact)
}

func (e *Engine) SetSpeed(speed float64) error {
	if e.player == nil {
		return nil
	}
	return e.player.SetSpeed(speed)
}

func (e *Engine) SetAudio(volume float64, muted bool) error {
	if e.player == nil {
		return nil
	}
	if err := e.player.SetVolume(volume * 100); err != nil {
		return err
	}
	return e.player.SetMuted(muted)
}

func (e *Engine) SetSubtitles(enabled bool) error {
	e.showCaptions = enabled
	if p, ok := e.player.(*video.Player); ok {
		if enabled && len(e.captions) == 0 {
			return p.SelectTrack(video.Subtitle, -1)
		}
		return p.SelectTrack(video.Subtitle, 0)
	}
	return nil
}

func (e *Engine) AddSubtitle(path string) error {
	if p, ok := e.player.(*video.Player); ok {
		var captions []caption
		if e.request.CaptionBoxes {
			captions = loadCaptionBoxes(path)
		}
		if err := p.AddSubtitle(path, true); err != nil {
			return err
		}
		e.captions = captions
		e.showCaptions = true
		if len(captions) != 0 {
			return p.SelectTrack(video.Subtitle, 0)
		}
		return nil
	}
	return fmt.Errorf("请先打开视频")
}

func (e *Engine) Screenshot(path string) error {
	if p, ok := e.player.(*video.Player); ok {
		return p.Screenshot(path)
	}
	return fmt.Errorf("当前没有可截图的画面")
}

func (e *Engine) Close() {
	e.syncSleep(false)
	e.closeHLS()
	e.generation++
	if e.player != nil {
		_ = e.player.Close()
		e.player = nil
	}
}

func (e *Engine) closeHLS() {
	if e.stopHLS != nil {
		e.stopHLS()
		e.stopHLS = nil
	}
}

func (e *Engine) fail(err error) {
	e.err = err
	e.Close()
}

func seconds(v float64) time.Duration {
	return time.Duration(max(0, v) * float64(time.Second))
}

func sameNameSubtitles(path string) []string {
	base := strings.TrimSuffix(path, filepath.Ext(path))
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		return nil
	}
	var paths []string
	for _, entry := range entries {
		ext := filepath.Ext(entry.Name())
		if entry.IsDir() || strings.TrimSuffix(entry.Name(), ext) != filepath.Base(base) {
			continue
		}
		switch strings.ToLower(ext) {
		case ".srt", ".ass", ".ssa", ".vtt":
			paths = append(paths, filepath.Join(filepath.Dir(path), entry.Name()))
		}
	}
	return paths
}
