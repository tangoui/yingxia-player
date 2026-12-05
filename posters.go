package main

import (
	"bytes"
	"context"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/tangoui/yingxia-player/internal/netget"
)

const (
	posterCacheEntries      = 96
	posterCacheBytes        = 48 << 20
	posterMaxSide           = 720
	posterMaxPixels         = 12_000_000
	posterLargeDecodePixels = 4_000_000
)

// posterLoader is accessed on the UI thread. The workers only fetch and
// decode images. The draw pass asks for posters that intersect its viewport.
type posterLoader struct {
	ctx          context.Context
	cancel       context.CancelFunc
	client       *http.Client
	network      func() (networkOptions, error)
	post         func(func())
	cache        map[string]poster
	visible      map[string]struct{}
	cacheBytes   int
	evictedBytes int
	trimRenderer func()
	largeDecode  chan struct{}
	pending      map[string]uint64
	generation   uint64
	active       int
}

type poster struct {
	image image.Image
	last  time.Time
	bytes int
}

func newPosterLoader(post func(func())) *posterLoader {
	ctx, cancel := context.WithCancel(context.Background())
	return &posterLoader{ctx: ctx, cancel: cancel, client: &http.Client{Timeout: 8 * time.Second},
		post: post, cache: map[string]poster{}, pending: map[string]uint64{}, largeDecode: make(chan struct{}, 1)}
}

func (p *posterLoader) get(address string) image.Image {
	if p.ctx.Err() != nil {
		return nil
	}
	if p.visible != nil {
		p.visible[address] = struct{}{}
	}
	if entry, ok := p.cache[address]; ok {
		if entry.image != nil || time.Since(entry.last) < time.Minute {
			if entry.image != nil {
				entry.last = time.Now()
				p.cache[address] = entry
			}
			return entry.image
		}
		delete(p.cache, address)
	}
	if _, ok := p.pending[address]; ok || p.active >= 4 {
		return nil
	}
	u, err := url.Parse(address)
	if err != nil || !netget.IsHTTP(u) {
		return nil
	}
	generation := p.generation
	client, agent := p.client, ""
	if p.network != nil {
		options, err := p.network()
		if err != nil {
			return nil
		}
		client, agent = options.client, options.agent
	}
	p.pending[address] = generation
	p.active++
	go func() {
		img := p.fetch(address, client, agent)
		p.post(func() {
			p.active--
			if pending, ok := p.pending[address]; ok && pending == generation {
				delete(p.pending, address)
			}
			if generation != p.generation || p.ctx.Err() != nil {
				return
			}
			p.remember(address, img)
		})
	}()
	return nil
}

func (p *posterLoader) remember(address string, img image.Image) {
	size := posterPixelBytes(img)
	p.cache[address] = poster{image: img, last: time.Now(), bytes: size}
	p.cacheBytes += size
	p.evict()
}

func (p *posterLoader) beginFrame() {
	if p.visible == nil {
		p.visible = make(map[string]struct{})
	}
	// The previous paint recorded the complete viewport. Evict anything it
	// no longer uses before collecting the next frame's visible addresses.
	p.evict()
	clear(p.visible)
}

func (p *posterLoader) evict() {
	for len(p.cache) > posterCacheEntries || p.cacheBytes > posterCacheBytes {
		var oldest string
		var at time.Time
		var oldestVisible bool
		for key, entry := range p.cache {
			_, visible := p.visible[key]
			if oldest == "" || oldestVisible && !visible || oldestVisible == visible && entry.last.Before(at) {
				oldest, at, oldestVisible = key, entry.last, visible
			}
		}
		if oldestVisible && len(p.cache) <= posterCacheEntries {
			break
		}
		evicted := p.cache[oldest].bytes
		delete(p.cache, oldest)
		p.cacheBytes -= evicted
		p.evictedBytes += evicted
	}
	// Tango can still hold evicted images as renderer cache keys. Batch
	// trims so scrolling does not rebuild the renderer on every eviction.
	if p.evictedBytes >= posterCacheBytes {
		p.trim()
	}
}

func posterPixelBytes(img image.Image) int {
	switch img := img.(type) {
	case nil:
		return 0
	case *image.RGBA:
		return len(img.Pix)
	case *image.NRGBA:
		return len(img.Pix)
	case *image.RGBA64:
		return len(img.Pix)
	case *image.NRGBA64:
		return len(img.Pix)
	case *image.Gray:
		return len(img.Pix)
	case *image.Gray16:
		return len(img.Pix)
	case *image.CMYK:
		return len(img.Pix)
	case *image.Paletted:
		// Palette entries retain a color interface and its value.
		return len(img.Pix) + 24*len(img.Palette)
	case *image.YCbCr:
		return len(img.Y) + len(img.Cb) + len(img.Cr)
	case *image.NYCbCrA:
		return len(img.Y) + len(img.Cb) + len(img.Cr) + len(img.A)
	default:
		return 8 * img.Bounds().Dx() * img.Bounds().Dy()
	}
}

func (p *posterLoader) fetch(address string, client *http.Client, agent string) image.Image {
	data, _, err := netget.Get(p.ctx, client, address, agent, 6<<20)
	if err != nil {
		return nil
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > posterMaxPixels/config.Height {
		return nil
	}
	// Large sources keep their existing format and size limit. Serialize
	// their full-resolution decode and resize while small loads proceed.
	if config.Width*config.Height > posterLargeDecodePixels {
		select {
		case p.largeDecode <- struct{}{}:
			defer func() { <-p.largeDecode }()
		case <-p.ctx.Done():
			return nil
		}
	}
	if p.ctx.Err() != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	bounds := img.Bounds()
	if max(bounds.Dx(), bounds.Dy()) <= posterMaxSide {
		return img
	}
	scale := float64(posterMaxSide) / float64(max(bounds.Dx(), bounds.Dy()))
	dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(bounds.Dx())*scale)), max(1, int(float64(bounds.Dy())*scale))))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, bounds, draw.Src, nil)
	return dst
}

func (p *posterLoader) clear() {
	p.generation++
	clear(p.cache)
	clear(p.pending)
	clear(p.visible)
	p.cacheBytes = 0
	p.trim()
}

func (p *posterLoader) trim() {
	p.evictedBytes = 0
	if p.trimRenderer != nil {
		p.trimRenderer()
	}
}

func (p *posterLoader) close() { p.cancel() }
