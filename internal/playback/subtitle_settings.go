package playback

import (
	"image/color"
	"path/filepath"
	"strings"

	"github.com/tangoui/tango/video"
)

func preferredSubtitleTrack(tracks []video.Track, language string) int64 {
	best, score := int64(-1), -1
	for _, track := range tracks {
		if track.Kind != video.Subtitle {
			continue
		}
		rank := 0
		if track.Selected {
			rank++
		}
		if track.Default || track.Forced {
			rank += 2
		}
		code, title := strings.ToLower(strings.ReplaceAll(track.Language, "_", "-")), strings.ToLower(track.Title)
		simplified := code == "zh-hans" || code == "zh-cn" || code == "chs" || subtitleContains(title, "简体", "简中", "simplified", "hans", "chs")
		traditional := code == "zh-hant" || code == "zh-tw" || code == "zh-hk" || code == "cht" || subtitleContains(title, "繁體", "繁体", "繁中", "traditional", "hant", "cht")
		english := code == "en" || code == "eng" || strings.HasPrefix(code, "en-") || subtitleContains(title, "english", "英文")
		chinese := code == "zh" || code == "chi" || code == "zho" || code == "cmn" || simplified || traditional
		bilingual := subtitleContains(title, "双语", "雙語", "中英", "bilingual") || chinese && english
		switch language {
		case "简体中文":
			if simplified && !bilingual {
				rank += 20
			} else if chinese {
				rank += 10
			}
		case "繁體中文":
			if traditional && !bilingual {
				rank += 20
			} else if chinese {
				rank += 10
			}
		case "中英双语":
			if bilingual {
				rank += 20
			} else if chinese {
				rank += 10
			}
		case "英文":
			if english && !bilingual {
				rank += 20
			} else if bilingual {
				rank += 10
			}
		}
		if rank > score {
			best, score = track.ID, rank
		}
	}
	return best
}

func subtitleContains(value string, tokens ...string) bool {
	for _, token := range tokens {
		if strings.Contains(value, token) {
			return true
		}
	}
	return false
}

func (e *Engine) SubtitleTracks() []video.Track {
	if e.player == nil {
		return nil
	}
	tracks, _ := e.player.Tracks()
	var subtitles []video.Track
	var externals []video.Track
	for _, track := range tracks {
		if track.Kind == video.Subtitle {
			subtitles = append(subtitles, track)
			if track.External {
				externals = append(externals, track)
			}
		}
	}
	if len(externals) == len(e.subtitleFiles) {
		for i, track := range externals {
			e.subtitlePaths[track.ID] = e.subtitleFiles[i]
		}
	} else {
		for _, track := range externals {
			for _, path := range e.subtitleFiles {
				if track.Title == filepath.Base(path) {
					e.subtitlePaths[track.ID] = path
				}
			}
		}
	}
	return subtitles
}

func (e *Engine) SetSubtitlePreference(enabled bool, language string) error {
	if !enabled {
		return e.SelectSubtitle(0)
	}
	return e.SelectSubtitle(preferredSubtitleTrack(e.SubtitleTracks(), language))
}

func (e *Engine) SelectSubtitle(id int64) error {
	e.subtitleID = id
	return e.applySubtitleSelection()
}

func (e *Engine) SubtitlesActive() bool {
	return e.subtitleID > 0
}

func (e *Engine) SubtitleSelection() int64 { return e.subtitleID }

func (e *Engine) SetSubtitleAppearance(size int, style string) error {
	e.subtitleStyle = style
	if p, ok := e.player.(*video.Player); ok {
		width := float64(2.5)
		switch style {
		case "阴影", "底框":
			width = 1.5
		}
		outline := color.NRGBA{A: 255}
		if err := p.SetSubtitleStyle(video.SubtitleStyle{Size: float64(size), Outline: &outline, OutlineWidth: &width, OverrideASS: true}); err != nil {
			return err
		}
	}
	return e.applySubtitleSelection()
}

func (e *Engine) applySubtitleSelection() error {
	e.captions, e.showCaptions = nil, false
	if p, ok := e.player.(*video.Player); ok {
		if e.subtitleID > 0 && (e.subtitleStyle == "底框" || e.subtitleStyle == "阴影") {
			e.captions = loadCaptionBoxes(e.subtitlePaths[e.subtitleID])
			if len(e.captions) != 0 {
				e.showCaptions = true
				return p.SelectTrack(video.Subtitle, 0)
			}
		}
		return p.SelectTrack(video.Subtitle, e.subtitleID)
	}
	return nil
}
