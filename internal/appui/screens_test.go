package appui

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tangoui/yingxia-player/internal/store"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/a11y"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/input"
)

func fixtureApp(t *testing.T) *App {
	t.Helper()
	s, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/prototype.json")
	if err != nil {
		t.Fatal(err)
	}
	var movies []Movie
	if err := json.Unmarshal(data, &movies); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	err = s.Update(func(st *store.State) {
		st.Preferences.Started = true
		st.Skip[movies[0].Key] = store.Skip{Intro: 90, Outro: 130}
		for i, item := range []struct {
			movie, episode int
			position       float64
			hour, minute   int
		}{{3, 18, 62, 21, 40}, {5, 24, 18, 14, 5}, {6, 1, 81, 23, 12}, {15, 9, 40, 20, 30}, {18, 3, 100, 0, 0}, {1, 32, 100, 0, 0}} {
			m := movies[item.movie]
			updated := time.Date(now.Year(), now.Month(), now.Day()-i/2, item.hour, item.minute, 0, 0, now.Location())
			st.History = append(st.History, store.Entry{Key: m.Key, Title: m.Title, Episode: item.episode, Position: item.position, Duration: 100, Updated: updated})
		}
		for _, item := range []struct{ movie, episode int }{{0, 27}, {3, 17}, {15, 19}, {23, 22}, {12, 8}} {
			m := movies[item.movie]
			available := lenRoutesEpisodes(m)
			st.Following = append(st.Following, store.Entry{Key: m.Key, Title: m.Title, Episode: item.episode, Position: float64(item.episode), Duration: float64(available), Updated: now})
		}
		st.Sources = []store.Source{
			{ID: "one", Name: "我的点播配置", Address: "https://example.com/tvbox.json", Kind: "vod", Enabled: true},
			{ID: "two", Name: "备用仓库", Address: "https://example.org/repo.json", Kind: "vod"},
			{ID: "live", Name: "直播 · 家庭 IPTV", Address: "https://example.net/iptv.m3u", Kind: "live"},
		}
		st.Queries = []string{"雾港来信", "天工", "少年漫游记"}
	})
	if err != nil {
		t.Fatal(err)
	}
	a := New(s)
	a.Preview = true
	for _, i := range []int{0, 1, 15, 6, 19, 12} {
		a.Recommended = append(a.Recommended, movies[i])
	}
	if len(movies[0].Routes) > 0 {
		var routes []Route
		for _, source := range []struct {
			name  string
			lines []string
		}{
			{"青岚资源", []string{"线路一", "线路二", "4K 线路"}},
			{"飞雪影视", []string{"默认", "备用"}},
			{"橘子云", []string{"极速", "高清"}},
			{"夜航 CMS", []string{"线路 A"}},
		} {
			for _, line := range source.lines {
				routes = append(routes, Route{Site: source.name, Name: line, Episodes: movies[0].Routes[0].Episodes})
			}
		}
		a.Recommended[0].Routes = routes
		movies[0].Routes = routes
	}
	a.Latest = movies
	localFiles := []string{"蓝色荒漠", "珊瑚之城", "冰下世界", "黑暗深渊", "潮汐之间", "未来海洋"}
	localTimes := []string{"52:10", "49:32", "51:05", "50:44", "48:18", "53:20"}
	episodes := make([]Episode, len(localFiles))
	for i, title := range localFiles {
		episodes[i] = Episode{Name: fmt.Sprintf("E%02d · %s", i+1, title)}
	}
	a.LocalFolder = "~/Movies/纪录片/深海之下"
	for i, episode := range episodes {
		a.Local = append(a.Local, Movie{
			Key: fmt.Sprintf("local-0-%d", i), Title: episode.Name, Category: "本地", Hue: 200 + i*11, Art: "wave", Notes: localTimes[i], Progress: []float32{1, .35, 0, 0, 0, 0}[i],
			Routes: []Route{{Name: "本地文件", Episodes: episodes}},
		})
	}
	a.Health["one"] = SourceHealth{32, 38, ""}
	a.Health["two"] = SourceHealth{17, 24, ""}
	a.Health["live"] = SourceHealth{120, 126, ""}
	a.Unread = true
	a.liveGroup, a.liveChannel, a.liveDay = 1, 3, 1
	a.liveStars[0], a.liveStars[1] = true, true
	return a
}

func TestHeadlessPages(t *testing.T) {
	dir := os.Getenv("YINGXIA_SCREENSHOTS")
	pages := []string{"settings", "settings-dm", "settings-keys", "settings-about", "local", "local-player", "local-info", "welcome", "import", "link", "notif", "search", "results", "fail", "mini", "home", "tv", "film", "variety", "anime", "documentary", "short", "live", "follow", "history", "sources", "settings-play", "settings-subtitle", "settings-network", "settings-storage", "player", "player-sources", "player-info", "player-danmaku", "light", "card-hover", "nav-hover", "import-busy"}
	if os.Getenv("YINGXIA_CHANNEL_FILTER_SCREENSHOTS") != "" {
		pages = append(pages, "settings-channel-filters", "settings-channel-values")
	}
	type interaction struct {
		Selector string
		X, Y     float32
		Click    bool
	}
	var interactions map[string]interaction
	if path := os.Getenv("YINGXIA_VISUAL_INTERACTIONS"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &interactions); err != nil {
			t.Fatal(err)
		}
	}
	baselineCount := len(pages)
	for _, base := range pages[:baselineCount] {
		if _, ok := interactions[base+"-interaction"]; ok {
			pages = append(pages, base+"-interaction")
		}
	}
	allBounds := make(map[string]map[string][][4]float32)
	for i, state := range pages {
		name := strings.TrimSuffix(state, "-interaction")
		t.Run(state, func(t *testing.T) {
			a := fixtureApp(t)
			a.previewArt = visualArtwork(t)
			if root := os.Getenv("YINGXIA_VISUAL_ART"); root != "" {
				scene := map[string]string{
					"local-player": "local", "local-info": "local", "mini": "mini", "live": "live",
					"player": "stream", "player-info": "stream", "player-sources": "stream",
					"player-danmaku": "stream", "fail": "stream",
				}[name]
				if scene != "" {
					a.previewFrame = readVisualImage(t, filepath.Join(root, "scene-"+scene+".png"))
				}
			}
			switch name {
			case "settings", "settings-dm", "settings-keys", "settings-about", "settings-play", "settings-subtitle", "settings-network", "settings-storage":
				a.Page = "settings"
				a.Settings = map[string]string{"settings": "general", "settings-dm": "dm", "settings-keys": "keys", "settings-about": "about",
					"settings-play": "play", "settings-subtitle": "subt", "settings-network": "net", "settings-storage": "store"}[name]
				if name != "settings" {
					a.settingsJump = a.Settings
				}
			case "settings-channel-filters", "settings-channel-values":
				a.Page, a.Settings = "settings", channelFiltersPage
				if name == "settings-channel-values" {
					a.filterEditor = filterEditor{channel: "电影", dimension: "genre", value: "科幻"}
				}
			case "tv", "film", "card-hover", "variety", "anime", "documentary", "short":
				a.Page = map[string]string{"tv": "剧集", "film": "电影", "card-hover": "电影", "variety": "综艺", "anime": "动漫", "documentary": "纪录片", "short": "短剧"}[name]
			case "local-player", "local-info":
				a.Page = "local"
				m := a.Local[1]
				m.Title, m.Hue = "深海之下", 200
				a.OpenMovie(m)
				a.Player.episode = 1
				a.Player.position = .35 * a.Player.duration()
				a.Player.quality = "4K"
				a.Player.danmaku = true
				if name == "local-info" {
					a.Player.tab = "info"
				}
			case "player", "player-info", "player-sources", "player-danmaku", "fail", "mini":
				a.OpenMovie(a.Recommended[0])
				a.Player.position = 1044
				a.Player.episode = 16
				a.Player.danmaku = true
				switch name {
				case "player-info":
					a.Player.tab = "info"
				case "player-sources":
					a.Player.tab = "sources"
					a.Player.sourceTipPosition = 30
				case "player-danmaku":
					a.Player.comment = "细节控狂喜"
				case "fail":
					a.Player.failed = true
					a.Player.playing = false
					a.Player.route = len(a.Player.movie.Routes) - 1
				case "mini":
					a.Player.mini = true
				}
			case "import", "import-busy":
				a.openModal("import")
				a.ImportDone = name == "import"
				a.ImportBusy = name == "import-busy"
				a.ImportStatus = "已导入 38 个站点"
			case "link":
				a.openModal("link")
				a.Link = "https://example.com/preview.m3u8"
			case "notif":
				a.Notifications = true
			case "search":
				a.OpenSearch()
				a.Query = "夜"
			case "results":
				a.runSearch("夜")
			case "nav-hover":
			case "light":
				a.State.Preferences.Theme = "light"
				a.State.Preferences.Accent = "jade"
			default:
				a.Page = name
			}
			width, height, scale := 1360, 860, 1
			if dir != "" {
				scale = 2
			}
			var context *ui.Context
			var ids map[string][]ui.ID
			draw := a.Draw
			if dir != "" {
				a.visualBounds = func(selector string, id ui.ID) { ids[selector] = append(ids[selector], id) }
				draw = func(c *ui.Context) {
					context, ids = c, make(map[string][]ui.ID)
					a.Draw(c)
				}
			}
			d := ui.NewDriver(draw, ui.DriverOptions{Width: float32(width), Height: float32(height), Scale: float32(scale), Theme: TangoTheme(a.State.Preferences.Theme == "light", a.State.Preferences.Accent)})
			img := d.Frame()
			if name == "search" || name == "link" {
				d.Key(input.KeyRight, 0)
				img = d.Frame()
			}
			if a.Page == "settings" {
				img = d.Frame()
				img = d.Frame()
				img = d.Frame()
			}
			pointer := map[string]geom.Point{"mini": geom.Pt(1200, 770), "card-hover": geom.Pt(305, 360), "nav-hover": geom.Pt(106, 210)}
			if target, ok := interactions[state]; ok {
				pointer[name] = geom.Pt(target.X, target.Y)
			}
			if at, ok := pointer[name]; ok {
				if interactions[state].Click {
					d.Click(at)
					if name == "settings-subtitle" && a.option("样式", "") != "底框" {
						t.Fatalf("subtitle style click left %q selected", a.option("样式", ""))
					}
				} else {
					d.Move(at)
				}
				img = d.Frame()
			}
			if img.Bounds().Dx() != width*scale || img.Bounds().Dy() != height*scale {
				t.Fatalf("wrong dimensions: %v", img.Bounds())
			}
			if dir != "" {
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := d.SavePNG(filepath.Join(dir, fmt.Sprintf("%02d-%s.png", i+1, state))); err != nil {
					t.Fatal(err)
				}
				bounds := readVisualBounds(context, ids)
				if player := a.Player; player != nil && !player.mini {
					// The prototype retains the catalogue behind full playback.
					// Capture its layout through the normal page renderer as well.
					a.Player = nil
					d.Move(geom.Pt(-1, -1))
					d.Frame()
					for selector, rectangles := range readVisualBounds(context, ids) {
						if len(bounds[selector]) == 0 || selector == ".sech" {
							bounds[selector] = append(rectangles, bounds[selector]...)
						}
					}
				}
				allBounds[fmt.Sprintf("%02d-%s", i+1, state)] = bounds
			}
		})
	}
	if dir != "" {
		data, err := json.MarshalIndent(allBounds, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "bounds.json"), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func readVisualBounds(c *ui.Context, ids map[string][]ui.ID) map[string][][4]float32 {
	bounds := make(map[string][][4]float32)
	for selector, nodes := range ids {
		for _, id := range nodes {
			if rect, ok := c.RectOf(id); ok && !rect.Empty() {
				bounds[selector] = append(bounds[selector], [4]float32{rect.X, rect.Y, rect.W, rect.H})
			}
			if len(bounds[selector]) == 8 {
				break
			}
		}
	}
	return bounds
}

func visualArtwork(t *testing.T) func(Movie, posterVariant) image.Image {
	t.Helper()
	root := os.Getenv("YINGXIA_VISUAL_ART")
	if root == "" {
		return nil
	}
	cache := make(map[string]image.Image)
	return func(m Movie, variant posterVariant) image.Image {
		name := m.Key
		switch {
		case strings.HasPrefix(name, "preview:"):
			shape := "portrait"
			if variant.landscape {
				shape = "land"
			}
			if !variant.title {
				shape += "-clean"
			}
			switch {
			case variant.hero:
				shape += "-hero"
			case variant.noFigure:
				shape += "-no-figure"
			case variant.landscape && !variant.title && variant.seed == 2:
				shape += "-seed2"
			}
			name = strings.TrimPrefix(name, "preview:") + "-" + shape
		case strings.HasPrefix(name, "local-0-"):
		default:
			return nil
		}
		img, ok := cache[name]
		if !ok {
			img = readVisualImage(t, filepath.Join(root, name+".png"))
			cache[name] = img
		}
		return img
	}
}

func readVisualImage(t *testing.T, path string) image.Image {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestHeadlessNavigationSearchAndEscape(t *testing.T) {
	a := fixtureApp(t)
	d := ui.NewDriver(a.Draw, ui.DriverOptions{Width: 1000, Height: 680, Theme: TangoTheme(false, "orange")})
	d.EnableAccessibility()
	if err := d.A11yPerform(a11y.RoleButton, "电影", a11y.Press, ""); err != nil {
		t.Fatal(err)
	}
	d.Frame()
	if a.Page != "电影" {
		t.Fatalf("navigation failed: %s", a.Page)
	}
	if err := d.A11yPerform(a11y.RoleButton, "搜索影片、演员、类型", a11y.Press, ""); err != nil {
		t.Fatal(err)
	}
	d.Frame()
	if !a.SearchOpen {
		t.Fatal("search did not open")
	}
	d.Key(input.KeyEscape, 0)
	d.Frame()
	if a.SearchOpen {
		t.Fatal("Escape did not close the search overlay")
	}
	a.OpenMovie(a.Recommended[0])
	d.Frame()
	d.Key(input.KeyEscape, 0)
	d.Frame()
	if a.Player != nil {
		t.Fatal("Escape did not return from the player")
	}
}

func TestHeadlessPlayerSharesCurrentEpisode(t *testing.T) {
	a := fixtureApp(t)
	const address = "https://example.com/media/episode-2.m3u8"
	a.OpenMovie(Movie{
		Key: "fixture:share", Title: "分享示例", Category: "剧集",
		Routes: []Route{{Name: "线路一", Episodes: []Episode{
			{Name: "1", Address: "https://example.com/media/episode-1.m3u8"},
			{Name: "2", Address: address},
		}}},
	})
	a.Player.episode = 1
	var copied string
	a.Actions.Copy = func(value string) error {
		copied = value
		return nil
	}
	d := ui.NewDriver(a.Draw, ui.DriverOptions{Width: 1360, Height: 860})
	d.EnableAccessibility()
	if err := d.A11yPerform(a11y.RoleButton, "分享", a11y.Press, ""); err != nil {
		t.Fatal(err)
	}
	d.Frame()
	if copied != address {
		t.Fatalf("copied %q, want %q", copied, address)
	}
}
