package playback

import (
	"bytes"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/dhowden/tag"
	"github.com/tangoui/tango/video"
	"github.com/tangoui/yingxia-player/internal/media"
	_ "golang.org/x/image/webp"
)

// AudioResumeThreshold keeps regular songs out of history while preserving
// listening positions for long-form material such as podcasts and audiobooks.
const AudioResumeThreshold = 10 * time.Minute

// Give video decoders time to publish dimensions before treating an untyped
// source with an audio track as a radio stream.
const audioDetectionDelay = 750 * time.Millisecond

type AudioInfo struct {
	Title, Artist, Album string
	Cover                image.Image
}

func (info AudioInfo) WithFallback(name string) AudioInfo {
	info.Title = strings.TrimSpace(info.Title)
	info.Artist = strings.TrimSpace(info.Artist)
	info.Album = strings.TrimSpace(info.Album)
	if info.Title == "" {
		info.Title = name
	}
	return info
}

// ReadAudioInfo reads local tags because Tango does not expose mpv's
// metadata property. The caller reads tags outside the UI thread.
func ReadAudioInfo(path string) AudioInfo {
	f, err := os.Open(path)
	if err != nil {
		return AudioInfo{}
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return AudioInfo{}
	}
	tags, err := tag.ReadFrom(f)
	if err != nil {
		return AudioInfo{}
	}
	info := AudioInfo{Title: tags.Title(), Artist: tags.Artist(), Album: tags.Album()}
	if pic := tags.Picture(); pic != nil {
		info.Cover = decodeCover(bytes.NewReader(pic.Data))
	}
	return info
}

func decodeCover(r io.ReadSeeker) image.Image {
	const maxPixels = 12_000_000
	cfg, _, err := image.DecodeConfig(r)
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return nil
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil
	}
	img, _, _ := image.Decode(r)
	return img
}

// CaptureAudioCover requests a still image from the active Tango player.
// Each caller gets its own result channel so changing tracks discards old art.
func (e *Engine) CaptureAudioCover() <-chan image.Image {
	result := make(chan image.Image, 1)
	player := e.player
	go func() {
		result <- captureAudioCover(player)
	}()
	return result
}

func captureAudioCover(p backend) image.Image {
	if p == nil {
		return nil
	}
	dir, err := os.MkdirTemp("", "yingxia-cover-*")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cover.png")
	if err := p.Screenshot(path); err != nil {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	return decodeCover(f)
}

func (req Request) audioFileExtension() string {
	path := req.Address
	if !req.Local {
		u, err := url.Parse(path)
		if err != nil {
			return ""
		}
		path = u.Path
	}
	if media.FileKind(path) != media.Audio {
		return ""
	}
	return strings.ToLower(filepath.Ext(path))
}

func (e *Engine) detectAudio(now time.Time, state video.State) {
	hasPicture := state.Width > 0 && state.Height > 0
	// Ogg may also carry Theora video.
	if e.audioExtension != "" && (!hasPicture || e.audioExtension != ".ogg") {
		e.audioOnly = true
		return
	}
	if hasPicture {
		e.audioOnly = false
		return
	}
	if e.loadedAt.IsZero() {
		e.loadedAt = now
	}
	if e.audioOnly || now.Before(e.loadedAt.Add(audioDetectionDelay)) || now.Before(e.nextTrackCheck) {
		return
	}
	e.nextTrackCheck = now.Add(audioDetectionDelay)
	tracks, err := e.player.Tracks()
	e.audioOnly = err == nil && slices.ContainsFunc(tracks, func(t video.Track) bool { return t.Kind == video.Audio })
}
