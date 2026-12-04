package appui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"yingxia/internal/store"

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
	now := time.Now()
	err = s.Update(func(st *store.State) {
		st.Preferences.Started = true
		for i := range 6 {
			m := movies[[]int{3, 5, 6, 15, 18, 1}[i]]
			e := store.Entry{Key: m.Key, Title: m.Title, Episode: i + 1, Position: float64(25 + i*8), Duration: 100, Updated: now.AddDate(0, 0, -i/2)}
			st.History = append(st.History, e)
			if i < 5 {
				st.Following = append(st.Following, e)
			}
		}
		st.Sources = []store.Source{
			{ID: "one", Name: "我的点播配置", Address: "https://example.com/tvbox.json", Kind: "vod", Enabled: true},
			{ID: "two", Name: "备用仓库", Address: "https://example.org/repo.json", Kind: "vod"},
			{ID: "live", Name: "直播 · 家庭 IPTV", Address: "https://example.net/iptv.m3u", Kind: "live"},
		}
		st.Queries = []string{"悬疑", "长安夜行录", "纪录片"}
	})
	if err != nil {
		t.Fatal(err)
	}
	a := New(s)
	a.Preview = true
	for _, i := range []int{0, 1, 15, 6, 19, 12} {
		a.Recommended = append(a.Recommended, movies[i])
	}
	a.Latest = movies
	for _, m := range movies {
		if len(a.Local) == 8 {
			break
		}
		a.Local = append(a.Local, Movie{
			Key: "demo-" + m.Key, Title: m.Title + " · 片段", Category: "本地", Hue: m.Hue, Art: m.Art, Notes: "45:32",
			Routes: []Route{{Name: "本地文件", Episodes: []Episode{{Name: "01 · 导演剪辑"}, {Name: "02 · 制作花絮"}}}},
		})
	}
	a.Health["one"] = SourceHealth{32, 38, ""}
	a.Health["two"] = SourceHealth{17, 24, ""}
	a.Health["live"] = SourceHealth{120, 126, ""}
	a.Unread = true
	a.liveGroup, a.liveChannel, a.liveDay = 1, 3, 1
	return a
}

func TestHeadlessPages(t *testing.T) {
	dir := os.Getenv("YINGXIA_SCREENSHOTS")
	pages := []string{"settings", "settings-dm", "settings-keys", "settings-about", "local", "local-player", "local-info", "welcome", "import", "link", "notif", "search", "results", "fail", "mini", "home", "tv", "film", "variety", "anime", "documentary", "short", "live", "follow", "history", "sources", "settings-play", "settings-subtitle", "settings-network", "settings-storage", "player", "player-sources", "player-info", "player-danmaku", "light"}
	for i, name := range pages {
		t.Run(name, func(t *testing.T) {
			a := fixtureApp(t)
			switch name {
			case "settings", "settings-dm", "settings-keys", "settings-about", "settings-play", "settings-subtitle", "settings-network", "settings-storage":
				a.Page = "settings"
				a.Settings = map[string]string{"settings": "general", "settings-dm": "dm", "settings-keys": "keys", "settings-about": "about",
					"settings-play": "play", "settings-subtitle": "subt", "settings-network": "net", "settings-storage": "store"}[name]
			case "tv", "film", "variety", "anime", "documentary", "short":
				a.Page = map[string]string{"tv": "剧集", "film": "电影", "variety": "综艺", "anime": "动漫", "documentary": "纪录片", "short": "短剧"}[name]
			case "local-player", "local-info":
				a.OpenMovie(a.Local[0])
				if name == "local-info" {
					a.Player.tab = "info"
				}
			case "player", "player-info", "player-sources", "player-danmaku", "fail", "mini":
				a.OpenMovie(a.Recommended[0])
				a.Player.position = 1044
				switch name {
				case "player-info":
					a.Player.tab = "info"
				case "player-sources":
					a.Player.tab = "sources"
				case "player-danmaku":
					a.Player.danmaku = true
					a.Player.comment = "细节控狂喜"
				case "fail":
					a.Player.failed = true
				case "mini":
					a.Player.mini = true
				}
			case "import":
				a.Page = "welcome"
				a.openModal("import")
				a.ImportDone = true
				a.ImportStatus = "已导入 4 个站点"
			case "link":
				a.Page = "welcome"
				a.openModal("link")
				a.Link = "https://example.com/preview.m3u8"
			case "notif":
				a.Notifications = true
			case "search":
				a.OpenSearch()
				a.Query = "夜"
			case "results":
				a.runSearch("夜")
			case "light":
				a.State.Preferences.Theme = "light"
				a.State.Preferences.Accent = "jade"
			default:
				a.Page = name
			}
			d := ui.NewDriver(a.Draw, ui.DriverOptions{Width: 1360, Height: 860, Theme: TangoTheme(a.State.Preferences.Theme == "light", a.State.Preferences.Accent)})
			img := d.Frame()
			if name == "mini" {
				d.Move(geom.Pt(1170, 745))
				img = d.Frame()
			}
			if img.Bounds().Dx() != 1360 || img.Bounds().Dy() != 860 {
				t.Fatalf("wrong dimensions: %v", img.Bounds())
			}
			if dir != "" {
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := d.SavePNG(filepath.Join(dir, fmt.Sprintf("%02d-%s.png", i+1, name))); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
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
