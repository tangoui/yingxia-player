// Package search coordinates searches across user-enabled providers.
package search

import (
	"context"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/tangoui/yingxia-player/internal/site"
)

type Target struct {
	ID     string
	Search func(context.Context, string) ([]site.Video, error)
}

type Options struct {
	Limit      int
	Timeout    time.Duration
	Merge      bool
	SkipFailed bool
}

type Offer struct {
	SiteID string
	Video  site.Video
}

type Match struct{ Offers []Offer }

type Result struct {
	Matches                    []Match
	Failed, Skipped, Succeeded int
}

type Health struct {
	Last     time.Time
	Latency  time.Duration
	Failures int
	Err      error
}

type Engine struct {
	mu     sync.RWMutex
	health map[string]Health
}

func New() *Engine { return &Engine{health: make(map[string]Health)} }

func (e *Engine) Health(id string) Health {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.health[id]
}

func (e *Engine) Record(id string, started time.Time, elapsed time.Duration, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	h := e.health[id]
	if started.Before(h.Last) {
		return
	}
	h.Last, h.Latency, h.Err = started, elapsed, err
	if err != nil {
		h.Failures++
	} else {
		h.Failures = 0
	}
	e.health[id] = h
}

type response struct {
	videos          []site.Video
	failed, skipped bool
}

func (e *Engine) Run(ctx context.Context, targets []Target, query string, options Options) Result {
	limit, timeout := options.Limit, options.Timeout
	if limit < 1 {
		limit = 6
	}
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	responses := make([]response, len(targets))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(limit, len(targets)) {
		wg.Go(func() {
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				target := targets[i]
				h := e.Health(target.ID)
				if options.SkipFailed && h.Failures > 0 && time.Since(h.Last) < 2*time.Minute {
					responses[i].skipped = true
					continue
				}
				child, cancel := context.WithTimeout(ctx, timeout)
				start := time.Now()
				videos, err := target.Search(child, query)
				if err == nil {
					err = child.Err()
				}
				cancel()
				if ctx.Err() != nil {
					continue
				}
				e.Record(target.ID, start, time.Since(start), err)
				responses[i] = response{videos: videos, failed: err != nil}
			}
		})
	}
send:
	for i := range targets {
		select {
		case jobs <- i:
		case <-ctx.Done():
			break send
		}
	}
	close(jobs)
	wg.Wait()
	if ctx.Err() != nil {
		return Result{}
	}
	var result Result
	groups := make(map[string][]int)
	var years []string
	for i, resp := range responses {
		switch {
		case resp.failed:
			result.Failed++
			continue
		case resp.skipped:
			result.Skipped++
			continue
		default:
			result.Succeeded++
		}
		for _, video := range resp.videos {
			key := titleKey(video.Title)
			if key == "" {
				continue
			}
			offer := Offer{targets[i].ID, video}
			index := -1
			if options.Merge {
				for _, j := range groups[key] {
					year := years[j]
					if year == video.Year || year == "" || video.Year == "" {
						index = j
						break
					}
				}
			}
			if index >= 0 {
				if years[index] == "" {
					years[index] = video.Year
				}
				duplicate := false
				for _, existing := range result.Matches[index].Offers {
					if existing.SiteID == offer.SiteID && existing.Video.ID == video.ID {
						duplicate = true
						break
					}
				}
				if !duplicate {
					result.Matches[index].Offers = append(result.Matches[index].Offers, offer)
				}
			} else {
				groups[key] = append(groups[key], len(result.Matches))
				result.Matches = append(result.Matches, Match{[]Offer{offer}})
				years = append(years, video.Year)
			}
		}
	}
	return result
}

func titleKey(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFKC.String(value))
}
