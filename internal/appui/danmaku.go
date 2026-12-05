package appui

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/layout"
	"github.com/tangoui/tango/ui/text"
	"github.com/tangoui/yingxia-player/internal/playback"
)

type danmakuResult struct {
	comments []playback.Comment
	err      error
}

func (p *playerState) stopDanmaku() {
	if p.cancelDanmaku != nil {
		p.cancelDanmaku()
	}
	p.cancelDanmaku, p.danmakuResult = nil, nil
	p.danmakuEndpoint, p.danmakuStatus = "", ""
	p.onlineComments = nil
}

func (a *App) syncDanmaku(c *ui.Context, p *playerState) {
	endpoint := ""
	if p.danmaku && !p.audioOnly() && p.movie.Category != "直播" && a.option("弹幕服务", "公共服务") == "自定义地址" {
		endpoint = a.option("弹幕服务地址", "")
	}
	if endpoint != p.danmakuEndpoint {
		p.stopDanmaku()
		if endpoint != "" {
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			result := make(chan danmakuResult, 1)
			p.cancelDanmaku, p.danmakuResult = cancel, result
			p.danmakuEndpoint, p.danmakuStatus = endpoint, "正在载入弹幕…"
			title, episode := p.movie.Title, p.episodeName()
			var client *http.Client
			if a.Actions.HTTPClient != nil {
				var err error
				client, err = a.Actions.HTTPClient()
				if err != nil {
					p.danmakuStatus = "弹幕连接设置无效"
					cancel()
					p.danmakuResult = nil
					return
				}
			}
			go func() {
				defer cancel()
				comments, err := playback.FetchDanmaku(ctx, client, endpoint, title, episode)
				result <- danmakuResult{comments, err}
			}()
		}
	}
	if p.danmakuResult == nil {
		return
	}
	select {
	case result := <-p.danmakuResult:
		p.danmakuResult = nil
		p.onlineComments = result.comments
		switch {
		case result.err != nil:
			p.danmakuStatus = "弹幕载入失败"
		case len(result.comments) == 0:
			p.danmakuStatus = "没有匹配的弹幕"
		default:
			p.danmakuStatus = ""
		}
	default:
		c.WakeAt(c.Now().Add(100 * time.Millisecond))
	}
}

type danmakuOptions struct {
	seconds                         float64
	size, area                      float32
	alpha                           uint8
	limit                           int
	top, bottom, colored, duplicate bool
	words                           []string
}

func (a *App) danmakuOptions(mini bool) danmakuOptions {
	size, err := strconv.Atoi(a.option("字号", "22"))
	if err != nil {
		size = 22
	}
	alpha, err := strconv.Atoi(a.option("不透明度", "90"))
	if err != nil {
		alpha = 90
	}
	opts := danmakuOptions{
		seconds: 7, size: float32(min(36, max(14, size))), area: .5,
		alpha: uint8(min(100, max(20, alpha)) * 255 / 100), limit: 12,
		top: a.option("屏蔽顶部", "false") == "true", bottom: a.option("屏蔽底部", "false") == "true",
		colored: a.option("屏蔽彩色", "false") == "true", duplicate: a.option("屏蔽重复刷屏", "true") == "true",
		words: strings.FieldsFunc(strings.ToLower(a.option("关键词屏蔽", "")), func(r rune) bool { return r == ',' || r == '，' }),
	}
	if mini {
		opts.size *= .65
	}
	switch a.option("滚动速度", "标准") {
	case "慢":
		opts.seconds = 10
	case "快":
		opts.seconds = 4
	}
	switch a.option("显示区域", "半屏") {
	case "1/4 屏":
		opts.area = .25
	case "3/4 屏":
		opts.area = .75
	case "全屏":
		opts.area = 1
	}
	switch a.option("密度", "适中") {
	case "稀疏":
		opts.limit = 5
	case "密集":
		opts.limit = 24
	}
	return opts
}

func (o danmakuOptions) permits(comment playback.Comment) bool {
	if o.top && comment.Mode == playback.DanmakuTop ||
		o.bottom && comment.Mode == playback.DanmakuBottom ||
		o.colored && comment.Color != 0xffffff {
		return false
	}
	value := strings.ToLower(comment.Text)
	for _, word := range o.words {
		if word = strings.TrimSpace(word); word != "" && strings.Contains(value, word) {
			return false
		}
	}
	return true
}

func (a *App) drawDanmaku(c *ui.Context, p *playerState, width, height float32, mini bool) {
	opts := a.danmakuOptions(mini)
	y := float32(24)
	if mini {
		y = 8
	}
	height = max(0, height-2*y)
	if a.option("防挡字幕", "true") == "true" && a.engine().SubtitlesActive() {
		height = max(0, height-max(52, float32(a.subtitleSize())*3))
	}
	step := opts.size + 4
	lanes := int(height * opts.area / step)
	if lanes == 0 {
		return
	}
	now := p.playbackState.Position.Seconds()
	seen := make(map[string]bool)
	rendered := 0
	for _, comments := range [][]playback.Comment{p.comments, p.onlineComments} {
		first := sort.Search(len(comments), func(i int) bool { return comments[i].Position > now-opts.seconds })
		for i := first; i < len(comments) && comments[i].Position <= now && rendered < opts.limit; i++ {
			comment := comments[i]
			name := strings.ToLower(strings.TrimSpace(comment.Text))
			if !opts.permits(comment) || opts.duplicate && seen[name] {
				continue
			}
			age := now - comment.Position
			caption := c.TextStyle(opts.size, text.Semibold)
			length := text.Width(comment.Text, caption)
			x, row := (width-length)/2, y+float32(i%lanes)*step
			switch comment.Mode {
			case playback.DanmakuScroll:
				x = width - float32(age/opts.seconds)*(width+length)
			case playback.DanmakuBottom:
				row = y + height - step - float32(i%lanes)*step
			}
			label(c, comment.Text, opts.size, opacity(hex(comment.Color), opts.alpha)).Weight(text.Semibold).NoWrap().
				Shadows(danmakuShadows(opacity(black, min(204, opts.alpha)))...).
				Layout(layout.Abs(x, row, layout.Unset, layout.Unset))
			seen[name] = true
			rendered++
		}
	}
	if !p.playbackState.Paused && (len(p.comments) > 0 || len(p.onlineComments) > 0) {
		interval := 120 * time.Millisecond
		if rendered > 0 {
			interval = time.Second / 30
		}
		c.WakeAt(c.Now().Add(interval))
	}
}
