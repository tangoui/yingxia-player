package playback

import (
	"cmp"
	"html"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const maxCaptionFile = 4 << 20

type caption struct {
	start, end time.Duration
	text       string
}

// The Tango Player renders native subtitle tracks without exposing the
// active cue text. Load a local UTF-8 SubRip track for the text background
// option, preserving native rendering as the fallback for other tracks.
func loadCaptionBoxes(path string) []caption {
	if !strings.EqualFold(filepath.Ext(path), ".srt") {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxCaptionFile+1))
	if err != nil || len(data) > maxCaptionFile || !utf8.Valid(data) {
		return nil
	}
	source := strings.TrimPrefix(string(data), "\ufeff")
	source = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(source)
	var captions []caption
	for _, block := range strings.Split(source, "\n\n") {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) > 0 && !strings.Contains(lines[0], "-->") {
			lines = lines[1:]
		}
		if len(lines) < 2 {
			continue
		}
		from, to, ok := strings.Cut(lines[0], "-->")
		endFields := strings.Fields(to)
		if !ok || len(endFields) == 0 {
			continue
		}
		start, okStart := subtitleTime(strings.TrimSpace(from))
		end, okEnd := subtitleTime(endFields[0])
		if !okStart || !okEnd || start >= end {
			continue
		}
		message := html.UnescapeString(subtitleTags.Replace(strings.Join(lines[1:], "\n")))
		if message != "" {
			captions = append(captions, caption{start, end, message})
		}
	}
	slices.SortStableFunc(captions, func(a, b caption) int { return cmp.Compare(a.start, b.start) })
	return captions
}

var subtitleTags = strings.NewReplacer("<b>", "", "</b>", "", "<i>", "", "</i>", "", "<u>", "", "</u>", "")

func subtitleTime(value string) (time.Duration, bool) {
	value = strings.Replace(value, ",", ".", 1)
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return 0, false
	}
	hours, hErr := strconv.Atoi(parts[0])
	mins, mErr := strconv.Atoi(parts[1])
	sec, sErr := strconv.ParseFloat(parts[2], 64)
	if hErr != nil || mErr != nil || sErr != nil || hours < 0 || hours > 999 || mins < 0 || mins >= 60 || !(sec >= 0 && sec < 60) {
		return 0, false
	}
	return time.Duration(hours)*time.Hour + time.Duration(mins)*time.Minute + seconds(sec), true
}

func (e *Engine) Caption(position time.Duration) string {
	if !e.showCaptions {
		return ""
	}
	var lines []string
	for _, cue := range e.captions {
		if cue.start > position {
			break
		}
		if position < cue.end {
			lines = append(lines, cue.text)
		}
	}
	return strings.Join(lines, "\n")
}
