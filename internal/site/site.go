// Package site defines the adapter contract shared by CMS and later script providers.
package site

import "context"

type Category struct{ ID, Name string }

type FilterValue struct {
	Name  string `json:"n"`
	Value string `json:"v"`
}

type Filter struct {
	Key    string        `json:"key"`
	Name   string        `json:"name"`
	Values []FilterValue `json:"value"`
}

type Video struct {
	ID, Title, Category, Year, Area, Genre, Poster, Remarks string
	Description, Cast, Director                             string
	Routes                                                  []Route
	EpisodeCount                                            int
	Status                                                  string
}

type Route struct {
	Name     string
	Episodes []Episode
}

type Episode struct{ Name, Address string }

type Playback struct {
	Address string
	Headers map[string]string
}

type Home struct {
	Categories  []Category
	Filters     map[string][]Filter
	Recommended []Video
	Latest      []Video
}

type Page struct {
	Number, TotalPages int
	Videos             []Video
}

type Provider interface {
	Home(context.Context) (Home, error)
	Category(context.Context, string, int) (Page, error)
	FilteredCategory(context.Context, string, int, map[string]string) (Page, error)
	Search(context.Context, string, int) (Page, error)
	Detail(context.Context, string) (Video, error)
	Play(context.Context, Route, Episode) (Playback, error)
}
