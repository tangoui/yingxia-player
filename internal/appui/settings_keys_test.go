package appui

import (
	"path/filepath"
	"testing"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/a11y"
	"github.com/tangoui/tango/ui/geom"
	"github.com/tangoui/tango/ui/input"

	"github.com/tangoui/yingxia-player/internal/store"
)

func TestShortcutClearVisibilityAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	data, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a := New(data)
	a.p = colors(false, "orange")
	d := ui.NewDriver(a.settingsKeys, ui.DriverOptions{Accessibility: true, Theme: TangoTheme(false, "orange")})
	d.Frame()

	field := func(name string) *a11y.Node {
		t.Helper()
		n, ok := d.A11yFind(a11y.RoleTextbox, name)
		if !ok {
			t.Fatalf("missing shortcut field %q", name)
		}
		return n
	}
	clearButton := func(binding string) *a11y.Node {
		t.Helper()
		name := "清除快捷键（" + binding + "）"
		n, ok := d.A11yFind(a11y.RoleButton, name)
		if !ok {
			t.Fatalf("missing clear button %q", name)
		}
		if buttons := d.A11yFindAll(a11y.RoleButton, ""); len(buttons) != 1 {
			t.Fatalf("got %d clear buttons, want one for %q", len(buttons), binding)
		}
		return n
	}
	assertNoClear := func() {
		t.Helper()
		if buttons := d.A11yFindAll(a11y.RoleButton, ""); len(buttons) != 0 {
			t.Fatalf("got %d clear buttons without hover or focus", len(buttons))
		}
	}
	center := func(r a11y.Rect) geom.Point { return geom.Pt(r.X+r.W/2, r.Y+r.H/2) }
	const back, forward, volumeUp, volumeDown, search = "快退 10 秒", "快进 10 秒", "音量加", "音量减", "全局搜索"
	assertNoClear()
	left, right := field(back).Bounds, field(forward).Bounds
	up, down := field(volumeUp).Bounds, field(volumeDown).Bounds
	leftCap, ok := d.FindText("←")
	if !ok {
		t.Fatal("missing left keycap")
	}
	d.Move(center(left))
	clearLeft := center(clearButton(back).Bounds)
	if cap, _ := d.FindText("←"); cap != leftCap || field(back).Bounds != left || field(forward).Bounds != right {
		t.Fatal("hover shifted the keycaps or shortcut fields")
	}
	d.Move(clearLeft)
	clearButton(back)
	d.Move(center(right))
	clearButton(forward)
	d.Move(center(up))
	clearButton(volumeUp)
	d.Move(center(down))
	clearButton(volumeDown)
	d.Move(center(field(search).Bounds))
	clearButton(search)

	d.Move(geom.Pt(0, 0))
	assertNoClear()
	d.Click(clearLeft)
	if a.Bindings()["back"] != "Left" {
		t.Fatal("clicking an initially hidden clear button removed a binding")
	}
	d.Move(center(left))
	d.Move(clearLeft)
	d.Click(clearLeft)
	if keys := a.Bindings(); keys["back"] != "" || keys["seek"] != "Right" {
		t.Fatalf("clearing left arrow changed the wrong binding: %v", keys)
	}

	d.Move(geom.Pt(0, 0))
	if err := d.A11yPerform(a11y.RoleTextbox, volumeUp, a11y.Focus, ""); err != nil {
		t.Fatal(err)
	}
	clearButton(volumeUp)
	d.Key(input.KeyTab, 0)
	if focused := d.A11yFocused(); focused == nil || focused.ID != clearButton(volumeUp).ID {
		t.Fatalf("clear button did not retain keyboard focus: %v", focused)
	}
	d.Key(input.KeyEnter, 0)
	if keys := a.Bindings(); keys["up"] != "" || keys["down"] != "Down" {
		t.Fatalf("keyboard activation cleared the wrong binding: %v", keys)
	}

	if err := d.A11yPerform(a11y.RoleTextbox, search, a11y.Focus, ""); err != nil {
		t.Fatal(err)
	}
	clearButton(search)
	d.Key(input.KeyBackspace, 0)
	assertNoClear()
	if err := d.A11yPerform(a11y.RoleTextbox, volumeDown, a11y.Focus, ""); err != nil {
		t.Fatal(err)
	}
	if err := d.A11yPerform(a11y.RoleTextbox, search, a11y.Focus, ""); err != nil {
		t.Fatal(err)
	}
	shortcut := input.ModCtrl
	if input.ModMeta.Shortcut() {
		shortcut = input.ModMeta
	}
	d.Key(input.KeyK, shortcut|input.ModShift)
	if got := a.Bindings()["search"]; got != "CmdOrCtrl+Shift+K" {
		t.Fatalf("recorded shortcut = %q", got)
	}
	d.Key(input.KeyDelete, 0)
	reopened, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if keys := New(reopened).Bindings(); keys["back"] != "" || keys["up"] != "" || keys["search"] != "" || keys["open"] != "CmdOrCtrl+O" {
		t.Fatalf("unexpected shortcuts after reopening: %v", keys)
	}
}
