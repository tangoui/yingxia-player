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

// posterLoader is accessed on the UI thread. The workers only fetch and
// decode images. The draw pass asks for posters that intersect its viewport.
type posterLoader struct {
	ctx        context.Context
	cancel     context.CancelFunc
	client     *http.Client
	network    func() (networkOptions, error)
	post       func(func())
	cache      map[string]poster
	pending    map[string]uint64
	generation uint64
	active     int
}

type poster struct {
	image image.Image
	last  time.Time
}

func newPosterLoader(post func(func())) *posterLoader {
	ctx, cancel := context.WithCancel(context.Background())
	return &posterLoader{ctx: ctx, cancel: cancel, client: &http.Client{Timeout: 8 * time.Second},
		post: post, cache: map[string]poster{}, pending: map[string]uint64{}}
}

func (p *posterLoader) get(address string) image.Image {
	if p.ctx.Err() != nil {
		return nil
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
			if len(p.cache) >= 96 {
				var oldest string
				var at time.Time
				for key, entry := range p.cache {
					if oldest == "" || entry.last.Before(at) {
						oldest, at = key, entry.last
					}
				}
				delete(p.cache, oldest)
			}
			p.cache[address] = poster{image: img, last: time.Now()}
		})
	}()
	return nil
}

func (p *posterLoader) fetch(address string, client *http.Client, agent string) image.Image {
	data, _, err := netget.Get(p.ctx, client, address, agent, 6<<20)
	if err != nil {
		return nil
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 || int64(config.Width)*int64(config.Height) > 12_000_000 {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	bounds := img.Bounds()
	if max(bounds.Dx(), bounds.Dy()) <= 720 {
		return img
	}
	scale := 720.0 / float64(max(bounds.Dx(), bounds.Dy()))
	dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(bounds.Dx())*scale)), max(1, int(float64(bounds.Dy())*scale))))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, bounds, draw.Src, nil)
	return dst
}

func (p *posterLoader) clear() {
	p.generation++
	clear(p.cache)
	clear(p.pending)
}

func (p *posterLoader) close() { p.cancel() }
