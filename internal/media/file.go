// Package media classifies media filenames and enumerates local media files.
package media

import (
	"os"
	"path/filepath"
	"strings"
)

type Kind uint8

const (
	Unknown Kind = iota
	Video
	Audio
)

func FileKind(name string) Kind {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mkv", ".mp4", ".mov", ".avi", ".webm", ".flv", ".wmv", ".m4v", ".mpg", ".mpeg", ".ts", ".m2ts", ".rmvb", ".ogv":
		return Video
	case ".mp3", ".flac", ".m4a", ".aac", ".wav", ".ogg", ".opus", ".wma", ".ape":
		return Audio
	default:
		return Unknown
	}
}

// Directory returns playable files in filename order. Unknown includes both kinds.
func Directory(dir string, kind Kind) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		fileKind := FileKind(entry.Name())
		if entry.IsDir() || fileKind == Unknown || kind != Unknown && fileKind != kind {
			continue
		}
		paths = append(paths, filepath.Join(dir, entry.Name()))
	}
	return paths, nil
}
