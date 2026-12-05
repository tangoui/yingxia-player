// Package store owns the versioned, local-only application state.
package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/tangoui/yingxia-player/internal/filters"
)

const Version = 1
const MaxBackup = 16 << 20

type Preferences struct {
	ChannelFilters filters.Preferences `json:"channel_filters,omitzero"`
	Theme          string              `json:"theme"`
	Accent         string              `json:"accent"`
	Language       string              `json:"language"`
	Douban         bool                `json:"douban"`
	Started        bool                `json:"started"`
	Options        map[string]string   `json:"options,omitempty"`
	Keys           map[string]string   `json:"keys,omitempty"`
}

type Source struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Kind    string `json:"kind"`
	Enabled bool   `json:"enabled"`
}

type Entry struct {
	Key               string    `json:"key"`
	SiteID            string    `json:"site_id,omitempty"`
	VideoID           string    `json:"video_id,omitempty"`
	Title             string    `json:"title"`
	Poster            string    `json:"poster,omitempty"`
	EpisodeName       string    `json:"episode_name,omitempty"`
	Episode           int       `json:"episode,omitempty"`
	AvailableEpisodes int       `json:"available_episodes,omitempty"`
	Position          float64   `json:"position,omitempty"`
	Duration          float64   `json:"duration,omitempty"`
	Updated           time.Time `json:"updated,omitempty"`
}

type Skip struct {
	Intro int `json:"intro"`
	Outro int `json:"outro"`
}

type State struct {
	Version     int             `json:"version"`
	Preferences Preferences     `json:"preferences"`
	Sources     []Source        `json:"sources"`
	History     []Entry         `json:"history"`
	Following   []Entry         `json:"following"`
	Skip        map[string]Skip `json:"skip"`
	Queries     []string        `json:"queries,omitempty"`
}

func defaults() State {
	return State{Version: Version, Preferences: Preferences{
		Theme: "dark", Accent: "orange", Language: "简体中文", Douban: true,
		Options: map[string]string{}, Keys: map[string]string{},
	}, Skip: map[string]Skip{}}
}

func (s State) clone() State {
	s.Preferences.ChannelFilters = s.Preferences.ChannelFilters.Clone()
	s.Preferences.Options = maps.Clone(s.Preferences.Options)
	s.Preferences.Keys = maps.Clone(s.Preferences.Keys)
	s.Sources = slices.Clone(s.Sources)
	s.History = slices.Clone(s.History)
	s.Following = slices.Clone(s.Following)
	s.Skip = maps.Clone(s.Skip)
	s.Queries = slices.Clone(s.Queries)
	return s
}

type Store struct {
	mu    sync.Mutex
	path  string
	state State
}

// Open creates an in-memory store if path is empty. A missing file starts with defaults.
func Open(path string) (*Store, error) {
	s := &Store{path: path, state: defaults()}
	if path == "" {
		return s, nil
	}
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxBackup+1))
	if err == nil {
		s.state, err = decode(data)
	}
	return s, err
}

func (s *Store) Snapshot() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.clone()
}

func (s *Store) Update(update func(*State)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.state.clone()
	update(&next)
	return s.replace(next)
}

func (s *Store) Export() ([]byte, error) {
	return encode(s.Snapshot())
}

func (s *Store) Import(data []byte) error {
	next, err := decode(data)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.replace(next)
}

func (s *Store) replace(next State) error {
	if err := validate(next); err != nil {
		return err
	}
	if s.path != "" {
		data, err := encode(next)
		if err != nil {
			return err
		}
		if err := WriteFile(s.path, data); err != nil {
			return err
		}
	}
	s.state = next
	return nil
}

func encode(state State) ([]byte, error) {
	data, err := json.MarshalIndent(state, "", "  ")
	if len(data) >= MaxBackup {
		return nil, fmt.Errorf("备份超过 %d MiB", MaxBackup>>20)
	}
	return append(data, '\n'), err
}

func decode(data []byte) (State, error) {
	if len(data) > MaxBackup {
		return State{}, fmt.Errorf("备份超过 %d MiB", MaxBackup>>20)
	}
	state := defaults()
	state.Version = 0
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&state); err != nil {
		return State{}, err
	}
	if !json.Valid(data) {
		return State{}, fmt.Errorf("备份包含多余数据")
	}
	if state.Skip == nil {
		state.Skip = map[string]Skip{}
	}
	if state.Preferences.Options == nil {
		state.Preferences.Options = map[string]string{}
	}
	if state.Preferences.Keys == nil {
		state.Preferences.Keys = map[string]string{}
	}
	return state, validate(state)
}

func validate(state State) error {
	if state.Version != Version {
		return fmt.Errorf("不支持的备份版本 %d", state.Version)
	}
	if err := state.Preferences.ChannelFilters.Validate(); err != nil {
		return err
	}
	ids := make(map[string]bool)
	for _, source := range state.Sources {
		if source.ID == "" || source.Address == "" || ids[source.ID] || (source.Kind != "vod" && source.Kind != "live") {
			return fmt.Errorf("无效或重复的片源记录 %q", source.ID)
		}
		ids[source.ID] = true
	}
	for key, skip := range state.Skip {
		if key == "" || skip.Intro < 0 || skip.Outro < 0 {
			return fmt.Errorf("无效的片头片尾设置 %q", key)
		}
	}
	return nil
}

// WriteFile stages a complete file beside its destination before replacing it.
func WriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".yingxia-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

// ImportFile reads a backup with the same size limit as the local database.
func (s *Store) ImportFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxBackup+1))
	if err != nil {
		return err
	}
	return s.Import(data)
}
