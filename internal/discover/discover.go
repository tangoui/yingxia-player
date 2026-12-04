// Package discover defines the recommendation providers available to the home page.
package discover

import (
	"context"
	"time"

	"github.com/tangoui/yingxia-player/internal/site"
)

// Rankings returns recommendations by board. A future Douban provider will
// supply metadata only and cache each board for six hours.
type Rankings interface {
	Board(context.Context, string) ([]site.Video, error)
}

const RankingTTL = 6 * time.Hour

const SourceShelfLimit = 160
