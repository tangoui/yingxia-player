package search

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tangoui/yingxia-player/internal/site"
)

func TestConcurrencyMergeAndHealth(t *testing.T) {
	raw, err := os.ReadFile("testdata/videos.json")
	if err != nil {
		t.Fatal(err)
	}
	var videos []site.Video
	if err := json.Unmarshal(raw, &videos); err != nil {
		t.Fatal(err)
	}
	var running, peak atomic.Int32
	success := func(ctx context.Context, _ string) ([]site.Video, error) {
		n := running.Add(1)
		defer running.Add(-1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(20 * time.Millisecond):
			return videos, nil
		}
	}
	fail := func(ctx context.Context, _ string) ([]site.Video, error) { <-ctx.Done(); return nil, ctx.Err() }
	e := New()
	result := e.Run(context.Background(), []Target{{"a", success}, {"b", success}, {"c", fail}}, "测试", Options{Limit: 2, Timeout: 100 * time.Millisecond, Merge: true})
	if peak.Load() > 2 || len(result.Matches) != 2 || len(result.Matches[0].Offers) != 2 || result.Failed != 1 {
		t.Fatalf("peak=%d result=%+v", peak.Load(), result)
	}
	if got := e.Health("c"); got.Failures != 1 || !errors.Is(got.Err, context.DeadlineExceeded) {
		t.Fatalf("wrong health: %+v", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	e.Run(ctx, []Target{{"cancel", fail}}, "测试", Options{})
	if got := e.Health("cancel"); got.Failures != 0 {
		t.Fatal("marked cancelled site unhealthy")
	}
}
