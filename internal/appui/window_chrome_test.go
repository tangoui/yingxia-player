package appui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/geom"
)

type testCaptionFrame struct {
	state         ui.WindowState
	moves, closes int
}

func (f *testCaptionFrame) FrameInfo() ui.WindowFrameInfo {
	return ui.WindowFrameInfo{State: f.state}
}

func (f *testCaptionFrame) SetWindowState(state ui.WindowState) { f.state = state }
func (f *testCaptionFrame) CloseWindow()                        { f.closes++ }
func (f *testCaptionFrame) StartWindowMove()                    { f.moves++ }

func TestDesktopWindowChrome(t *testing.T) {
	for _, light := range []bool{false, true} {
		name := "dark"
		if light {
			name = "light"
		}
		t.Run(name, func(t *testing.T) {
			a := fixtureApp(t)
			f := &testCaptionFrame{}
			a.DesktopCaption, a.captionFrame = true, f
			if light {
				a.State.Preferences.Theme = "light"
			}
			const width = 1360
			d := ui.NewDriver(a.Draw, ui.DriverOptions{Width: width, Height: 860, Theme: TangoTheme(light, "orange")})
			d.Frame()
			control := func(name string) geom.Rect {
				t.Helper()
				r, ok := d.Find(name)
				if !ok {
					t.Fatalf("window control %q is missing", name)
				}
				return r
			}
			save := func(state string) {
				t.Helper()
				root := os.Getenv("YINGXIA_WINDOW_SCREENSHOTS")
				if root == "" {
					return
				}
				if err := os.MkdirAll(root, 0755); err != nil {
					t.Fatal(err)
				}
				if err := d.SavePNG(filepath.Join(root, name+"-"+state+".png")); err != nil {
					t.Fatal(err)
				}
			}
			loc := ui.ZhCN
			minimize := control(loc.TitleBar.Minimize)
			maximize := control(loc.TitleBar.Maximize)
			closeButton := control(loc.Close)
			if !(minimize.X < maximize.X && maximize.X < closeButton.X && closeButton.Right() == width) {
				t.Fatalf("caption controls are misplaced: %v %v %v", minimize, maximize, closeButton)
			}
			save("normal")
			empty := geom.Pt(400, 22)
			d.Click(empty)
			d.Advance(100 * time.Millisecond)
			d.Click(empty)
			if f.moves != 1 || f.state != ui.WindowMaximized {
				t.Fatalf("frame after title bar drag and double-click: %+v", f)
			}
			d.Frame()
			save("maximized")
			d.Click(control(loc.TitleBar.Restore).Center())
			if f.state != ui.WindowNormal {
				t.Fatalf("restore left state %v", f.state)
			}
			d.Click(control(loc.TitleBar.Minimize).Center())
			if f.state != ui.WindowMinimized {
				t.Fatalf("minimize left state %v", f.state)
			}
			f.state = ui.WindowNormal
			d.Move(control(loc.Close).Center())
			save("close-hover")
			d.Click(control(loc.Close).Center())
			if f.closes != 1 || f.moves != 1 {
				t.Fatalf("caption buttons moved or failed to close the frame: %+v", f)
			}
			a.OpenMovie(a.Recommended[0])
			d.Frame()
			if right := control(loc.Close).Right(); right != width {
				t.Fatalf("player close button ends at %v, want %v", right, width)
			}
			save("player")
		})
	}
}
