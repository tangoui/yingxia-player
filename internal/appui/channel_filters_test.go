package appui

import (
	"slices"
	"testing"

	"github.com/tangoui/yingxia-player/internal/filters"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/tango/ui/a11y"
)

func TestHeadlessChannelFilterPreferences(t *testing.T) {
	a := fixtureApp(t)
	a.Page = "settings"
	d := ui.NewDriver(a.Draw, ui.DriverOptions{Width: 820, Height: 680})
	d.EnableAccessibility()
	act := func(role a11y.Role, name string, action a11y.Action, arg string) {
		t.Helper()
		if err := d.A11yPerform(role, name, action, arg); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		d.Frame()
		d.Frame()
	}
	press := func(name string) { act(a11y.RoleButton, name, a11y.Press, "") }

	press("频道与筛选")
	press("编辑电影筛选")
	press("上移地区")
	act(a11y.RoleSwitch, "显示年份", a11y.Press, "")
	press("编辑取值") // 地区移到第一行。
	act(a11y.RoleTextbox, "新增地区取值", a11y.SetValue, "加拿大")
	press("添加")
	press("上移加拿大")
	press("选择取值日本")
	press("移除取值")
	dims := a.channelDimensions("电影")
	if dims[0].Key != filters.Area || !dims[2].Hidden || slices.Contains(dims[0].Values, "日本") ||
		!slices.Equal(dims[0].Values[len(dims[0].Values)-2:], []string{"加拿大", "印度"}) {
		t.Fatalf("settings did not apply: %+v", dims)
	}

	a.Navigate("电影")
	d.Frame()
	for _, absent := range []string{"地区：日本", "年份：全部", "状态：已完结"} {
		if _, ok := d.A11yFind(a11y.RoleButton, absent); ok {
			t.Fatalf("unexpected filter %q", absent)
		}
	}
	press("地区：加拿大")
	if a.ChannelSelection()[filters.Area] != "加拿大" {
		t.Fatalf("wrong selection: %+v", a.ChannelSelection())
	}
	a.Navigate("settings")
	d.Frame()
	d.Frame()
	press("恢复默认")
	if len(a.Store.Snapshot().Preferences.ChannelFilters.Channels) != 0 || a.channelDimensions("电影")[0].Key != filters.Genre {
		t.Fatal("reset did not restore movie defaults")
	}
}
