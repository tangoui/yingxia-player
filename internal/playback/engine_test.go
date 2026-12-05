package playback

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/tangoui/tango/video"
	"github.com/tangoui/yingxia-player/internal/store"
)

type fakePlayer struct {
	state         video.State
	options       video.OpenOptions
	seeks         []time.Duration
	paused        bool
	speed, volume float64
	muted         bool
	hardware      video.HardwareDecoding
	tracks        []video.Track
}

func (p *fakePlayer) Open(source string, opts video.OpenOptions) error {
	p.state = video.State{Source: source, Phase: video.Loading}
	p.options = opts
	return nil
}
func (p *fakePlayer) State() video.State             { return p.state }
func (p *fakePlayer) VideoError() error              { return nil }
func (p *fakePlayer) Tracks() ([]video.Track, error) { return p.tracks, nil }
func (p *fakePlayer) Screenshot(string) error        { return errors.New("no video") }
func (p *fakePlayer) Close() error                   { return nil }
func (p *fakePlayer) Play() error                    { p.paused = false; return nil }
func (p *fakePlayer) Pause() error                   { p.paused = true; return nil }
func (p *fakePlayer) Seek(d time.Duration, _ video.SeekMode) error {
	p.seeks = append(p.seeks, d)
	return nil
}
func (p *fakePlayer) SetSpeed(v float64) error  { p.speed = v; return nil }
func (p *fakePlayer) SetVolume(v float64) error { p.volume = v; return nil }
func (p *fakePlayer) SetMuted(v bool) error     { p.muted = v; return nil }
func (p *fakePlayer) SetHardwareDecoding(v video.HardwareDecoding) error {
	p.hardware = v
	return nil
}

func TestPlaybackStateAndRouteSwitch(t *testing.T) {
	p := new(fakePlayer)
	e := &Engine{create: func(bool, func(video.Event)) (backend, error) { return p, nil }}
	now := time.Now()
	req := Request{Address: "first", Entry: store.Entry{Key: "show", Episode: 2}, Position: 18,
		Headers: map[string]string{"user-agent": "Yingxia test", "referer": "https://example.com/"}, Volume: .65, Speed: 1.5, Muted: true, Hardware: video.HardwareOff}
	e.Open(now, req)
	if p.options.Start != 18*time.Second || p.options.Headers.Get("Referer") != "https://example.com/" ||
		p.options.Headers.Get("User-Agent") != "Yingxia test" || p.volume != 65 || p.speed != 1.5 || !p.muted || p.hardware != video.HardwareOff {
		t.Fatalf("unexpected options %+v, player %+v", p.options, p)
	}
	p.state = video.State{Source: "first", Phase: video.Ready, Position: 31 * time.Second, Duration: 100 * time.Second,
		Paused: true, Buffering: true, BufferPercent: 42}
	got := e.Poll(now, store.Skip{})
	if got.Position.Seconds() != 31 || got.Duration.Seconds() != 100 || !got.Paused || !got.Buffering || got.BufferPercent != 42 {
		t.Fatalf("unexpected state %+v", got)
	}
	req.Address = "second"
	req.Position = got.Position.Seconds()
	saved := e.Checkpoint(now, true)
	e.Open(now, req)
	if p.options.Start != 31*time.Second || saved == nil || saved.Position != 31 || saved.Duration != 100 || saved.Episode != 2 {
		t.Fatalf("unexpected route start %v or history %+v", p.options.Start, saved)
	}
	if record := e.Checkpoint(now, true); record != nil {
		t.Fatalf("loading overwrote history: %+v", record)
	}
}

func TestSkipIntroAndOutro(t *testing.T) {
	p := &fakePlayer{}
	e := &Engine{create: func(bool, func(video.Event)) (backend, error) { return p, nil }}
	now := time.Now()
	skip := store.Skip{Intro: 5, Outro: 10}
	e.Open(now, Request{Address: "movie", Entry: store.Entry{Key: "movie"}, Speed: 1})
	p.state = video.State{Source: "movie", Phase: video.Ready, Position: time.Second, Duration: 100 * time.Second}
	e.Poll(now, skip)
	e.Poll(now, skip)
	if !reflect.DeepEqual(p.seeks, []time.Duration{5 * time.Second}) {
		t.Fatalf("intro seeks %v", p.seeks)
	}
	p.state.Position = 91 * time.Second
	if got := e.Poll(now, skip); got.Phase != video.Ended || !p.paused {
		t.Fatalf("outro did not end playback: %+v", got)
	}
	if got := e.Checkpoint(now, true); got == nil || got.Position != 100 {
		t.Fatalf("completed history %+v", got)
	}
}

func TestLoadFailureAndRetry(t *testing.T) {
	p := new(fakePlayer)
	calls := 0
	e := &Engine{create: func(bool, func(video.Event)) (backend, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("missing")
		}
		return p, nil
	}}
	now := time.Now()
	req := Request{Address: "movie", Speed: 1}
	e.Open(now, req)
	if got := e.Poll(now, store.Skip{}); got.Phase != video.Failed || got.Err == nil {
		t.Fatalf("creation error %+v", got)
	}
	e.Open(now, req)
	if got := e.Poll(now.Add(OpenTimeout), store.Skip{}); got.Phase != video.Loading || got.Err != nil {
		t.Fatalf("startup notice stopped playback: %+v", got)
	}
	e.Open(now, req)
	if got := e.Poll(now, store.Skip{}); got.Phase != video.Loading || got.Err != nil {
		t.Fatalf("retry %+v", got)
	}
}

func TestStartupNoticeIsSeparateFromFailure(t *testing.T) {
	for _, timeout := range []time.Duration{15 * time.Second, 30 * time.Second, 60 * time.Second, -1} {
		t.Run(timeout.String(), func(t *testing.T) {
			p := new(fakePlayer)
			e := &Engine{create: func(bool, func(video.Event)) (backend, error) { return p, nil }}
			now := time.Now()
			e.Open(now, Request{Address: "movie", Speed: 1, OpenNoticeAfter: timeout})
			when := now.Add(timeout)
			if timeout < 0 {
				when = now.Add(time.Hour)
			}
			if got := e.Poll(when.Add(-time.Millisecond), store.Skip{}); got.StartupNotice != 0 {
				t.Fatalf("early notice: %+v", got)
			}
			got := e.Poll(when, store.Skip{})
			if got.StartupNotice != max(0, timeout) || got.Err != nil || e.player != p {
				t.Fatalf("notice: %+v", got)
			}
			p.state = video.State{Source: "movie", Phase: video.Ready, Width: 640, Height: 360}
			if got := e.Poll(when, store.Skip{}); got.StartupNotice != 0 || got.Phase != video.Ready {
				t.Fatalf("late media: %+v", got)
			}
			p.state.Phase = video.Failed
			if got := e.Poll(when, store.Skip{}); got.StartupNotice != 0 || got.Err == nil {
				t.Fatalf("real player error: %+v", got)
			}
		})
	}
}

func TestKeepAwakeFollowsPlayback(t *testing.T) {
	p := new(fakePlayer)
	acquired, released := 0, 0
	e := &Engine{create: func(bool, func(video.Event)) (backend, error) { return p, nil },
		inhibitSleep: func(bool) func() {
			acquired++
			return func() { released++ }
		}}
	now := time.Now()
	e.Open(now, Request{Address: "movie", Speed: 1})
	e.SetKeepAwake(true)
	e.Poll(now, store.Skip{})
	if acquired != 0 {
		t.Fatal("loading acquired a sleep block")
	}
	p.state = video.State{Source: "movie", Phase: video.Ready, Width: 640, Height: 360}
	e.Poll(now, store.Skip{})
	e.Poll(now, store.Skip{})
	if acquired != 1 || released != 0 {
		t.Fatalf("ready: got %d acquisitions, %d releases", acquired, released)
	}
	if err := e.SetPaused(true); err != nil {
		t.Fatal(err)
	}
	p.state.Paused = true
	e.Poll(now, store.Skip{})
	if acquired != 1 || released != 1 {
		t.Fatalf("paused: got %d acquisitions, %d releases", acquired, released)
	}
	p.state.Paused = false
	e.Poll(now, store.Skip{})
	e.SetKeepAwake(false)
	if acquired != 2 || released != 2 {
		t.Fatalf("disabled: got %d acquisitions, %d releases", acquired, released)
	}
	e.SetKeepAwake(true)
	e.Poll(now, store.Skip{})
	p.state.Phase = video.Ended
	e.Poll(now, store.Skip{})
	e.Close()
	if acquired != 3 || released != 3 {
		t.Fatalf("ended and closed: got %d acquisitions, %d releases", acquired, released)
	}
}

func TestLocalFileUsesSameNameSubtitles(t *testing.T) {
	dir := t.TempDir()
	subtitle := filepath.Join(dir, "movie.SRT")
	for _, path := range []string{subtitle, filepath.Join(dir, "different.ass")} {
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	p := new(fakePlayer)
	e := &Engine{create: func(bool, func(video.Event)) (backend, error) { return p, nil }}
	e.Open(time.Now(), Request{Address: filepath.Join(dir, "movie.mp4"), Local: true, Subtitles: true})
	if !reflect.DeepEqual(p.options.Subtitles, []string{subtitle}) {
		t.Fatalf("opened subtitles %v", p.options.Subtitles)
	}
}

func TestAudioWithoutVideoAndCheckpoint(t *testing.T) {
	for _, tc := range []struct {
		name string
		dur  time.Duration
		save bool
	}{
		{"song", 3 * time.Minute, false},
		{"threshold", 10 * time.Minute, false},
		{"podcast", 10*time.Minute + time.Second, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := new(fakePlayer)
			e := &Engine{create: func(bool, func(video.Event)) (backend, error) { return p, nil }}
			now := time.Now()
			req := Request{Address: tc.name + ".mp3", Local: true, Speed: 1, Entry: store.Entry{Key: tc.name}}
			e.Open(now, req)
			p.state = video.State{Source: req.Address, Phase: video.Ready, Position: 20 * time.Second, Duration: tc.dur}
			state := e.Poll(now.Add(OpenTimeout), store.Skip{Intro: 80, Outro: 10})
			if state.Phase != video.Ready || !state.AudioOnly || len(p.seeks) != 0 {
				t.Fatalf("unexpected audio state %+v, seeks %v", state, p.seeks)
			}
			saved := e.Checkpoint(now.Add(OpenTimeout), true)
			if (saved != nil) != tc.save || saved != nil && saved.Position != 20 {
				t.Fatalf("checkpoint %+v, want saved=%v", saved, tc.save)
			}
		})
	}
}

func TestAudioMetadataFallback(t *testing.T) {
	if got := (AudioInfo{Title: "  ", Artist: "Band", Album: "Album"}).WithFallback("01 - Track.mp3"); got.Title != "01 - Track.mp3" || got.Artist != "Band" || got.Album != "Album" {
		t.Fatalf("metadata fallback %+v", got)
	}
	if got := (AudioInfo{Title: "Track"}).WithFallback("file.flac"); got.Title != "Track" {
		t.Fatalf("tagged title %+v", got)
	}
}

func TestDetectRadioAndLateVideo(t *testing.T) {
	p := &fakePlayer{tracks: []video.Track{{Kind: video.Audio}}}
	e := &Engine{create: func(bool, func(video.Event)) (backend, error) { return p, nil }}
	now := time.Now()
	req := Request{Address: "https://example.com/station", Speed: 1, Live: true}
	e.Open(now, req)
	p.state = video.State{Source: req.Address, Phase: video.Ready}
	if got := e.Poll(now, store.Skip{}); got.AudioOnly {
		t.Fatalf("audio before dimensions settle: %+v", got)
	}
	if got := e.Poll(now.Add(audioDetectionDelay), store.Skip{}); !got.AudioOnly {
		t.Fatalf("radio not detected: %+v", got)
	}
	p.state.Width, p.state.Height = 640, 360
	if got := e.Poll(now.Add(2*audioDetectionDelay), store.Skip{}); got.AudioOnly {
		t.Fatalf("video still displayed as audio: %+v", got)
	}
}

func TestAudioResumeThreshold(t *testing.T) {
	p := new(fakePlayer)
	e := &Engine{create: func(bool, func(video.Event)) (backend, error) { return p, nil }}
	for _, duration := range []float64{180, 600, 601} {
		req := Request{Address: "track.mp3", Local: true, Speed: 1, Position: 40, Entry: store.Entry{Duration: duration}}
		e.Open(time.Now(), req)
		var want time.Duration
		if duration > AudioResumeThreshold.Seconds() {
			want = 40 * time.Second
		}
		if p.options.Start != want {
			t.Errorf("duration %v: start %v, want %v", duration, p.options.Start, want)
		}
	}
}

func TestAudioPlaybackDoesNotRequireVideoOutput(t *testing.T) {
	for _, tc := range []struct {
		name      string
		withVideo bool
	}{
		{"episode.mp3", false},
		{"episode.ogg", true},
		{"episode.mp4", true},
	} {
		e := &Engine{create: func(withVideo bool, _ func(video.Event)) (backend, error) {
			if withVideo != tc.withVideo {
				t.Errorf("%s: configured video output = %v", tc.name, withVideo)
			}
			return new(fakePlayer), nil
		}}
		e.Open(time.Now(), Request{Address: tc.name, Local: true, Speed: 1})
	}
}
