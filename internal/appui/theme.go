package appui

import (
	"fmt"
	"runtime"
	"time"

	"github.com/tangoui/tango/ui/theme"
)

type palette struct {
	bg, side, panel, field, line, border, text, muted, subtle, hover theme.Color
	accent, glow, ink                                                theme.Color
}

var accents = []string{"orange", "jade", "crimson", "violet"}

const (
	sideWidth         = 212
	topHeight         = 60
	pageInset         = 22
	heroPeriod        = 6 * time.Second
	controlsIdle      = 2600 * time.Millisecond
	pageTransition    = 280 * time.Millisecond
	playerTransition  = 250 * time.Millisecond
	overlayTransition = 200 * time.Millisecond
	veilTransition    = 180 * time.Millisecond
	hoverTransition   = 150 * time.Millisecond
)

var white = hex(0xffffff)
var black = hex(0)
var stage = hex(0x06070a)
var veil = hex(0x05060a)

func hex(n uint32) theme.Color {
	return theme.Color{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255}
}

func opacity(c theme.Color, a uint8) theme.Color { c.A = a; return c }

func colors(light bool, accent string) palette {
	p := palette{
		bg: hex(0x0c0d10), side: hex(0x111317), panel: hex(0x16181d), field: hex(0x1c1f26),
		line: opacity(white, 18), border: opacity(white, 31),
		text: hex(0xeef0f4), muted: hex(0xa3a8b4), subtle: hex(0x6b7180), hover: opacity(white, 15),
	}
	if light {
		base := hex(0x0a1428)
		p = palette{bg: hex(0xf4f5f8), side: white, panel: white, field: hex(0xf0f2f6),
			line: opacity(base, 18), border: opacity(base, 31), text: hex(0x151821),
			muted: hex(0x5b6272), subtle: hex(0x9aa1ae), hover: opacity(base, 13)}
	}
	p.accent, p.glow, p.ink = hex(0xff7a3d), hex(0xffb03a), hex(0x1a0d05)
	switch accent {
	case "jade":
		p.accent, p.glow, p.ink = hex(0x1fc8a0), hex(0x5be3c4), hex(0x04201a)
	case "crimson":
		p.accent, p.glow, p.ink = hex(0xff4d6a), hex(0xff8aa0), hex(0x2a0710)
	case "violet":
		p.accent, p.glow, p.ink = hex(0x8b7bff), hex(0xb8adff), hex(0x120c33)
	}
	return p
}

func TangoTheme(light bool, accent string) *theme.Theme {
	p := colors(light, accent)
	opts := []theme.Option{theme.WithPrimary(p.accent)}
	if !light {
		opts = append(opts, theme.Dark())
	}
	t := theme.AntDesign(opts...)
	t.FontFamily = "system-ui, PingFang SC, Microsoft YaHei, sans-serif"
	if runtime.GOOS == "windows" {
		t.FontFamily = "Segoe UI, Microsoft YaHei, sans-serif"
	}
	t.FontSize, t.LineHeight = 13, 1.35
	t.Name = fmt.Sprintf("Yingxia/%t/%s", light, accent)
	t.BgLayout, t.BgContainer, t.BgElevated = p.bg, p.field, p.panel
	t.RoundShapeBounds = true
	t.Text, t.TextHeading, t.TextSecondary, t.TextTertiary, t.TextQuaternary = p.text, p.text, p.muted, p.subtle, p.subtle
	t.Border, t.BorderSecondary, t.TextOnPrimary = p.border, p.line, p.ink
	rail, railBorder := hex(0x3b3b3b), hex(0x858585)
	if light {
		rail, railBorder = hex(0xefefef), hex(0x767676)
	}
	return t.Override(theme.Components{
		TitleBar: theme.TitleBarToken{
			Height: topHeight, PaddingInline: pageInset, Gap: 8, Bg: p.bg, BorderColor: theme.Transparent,
			ControlColor: p.muted, ControlInactive: p.subtle, ControlHoverBg: p.hover, ControlActiveBg: p.border,
			CloseHoverBg: hex(0xc42b1c), CloseActiveBg: hex(0xa32317), CloseHoverColor: white,
		},
		Scrollbar: theme.ScrollbarToken{Thickness: 4, ThumbRadius: 2, Thumb: p.border, ThumbHover: p.border},
		Select: theme.SelectToken{SelectorBg: p.field, ControlRadius: 9, ContentColor: p.text, OptionFontSize: 12.5,
			ActiveBorderColor: p.accent, HoverBorderColor: p.border},
		Slider: theme.SliderToken{
			RailSize: 8, RailOverhang: 5, RailBg: rail, RailHoverBg: rail,
			RailBorderWidth: 1, RailBorderColor: railBorder,
			TrackBg: p.accent, TrackHoverBg: p.accent,
			HandleSize: 14, HandleSizeHover: 14, HandleBg: p.accent,
			HandleLineWidth: theme.ZeroPx, HandleLineWidthHover: theme.ZeroPx,
			HandleColor: p.accent, HandleActiveColor: p.accent,
		},
		HotkeyInput: theme.HotkeyInputToken{MinWidth: 26, PaddingInline: 3, KeyGap: 4},
		Input: theme.InputToken{
			PaddingInline: 14, InputFontSize: 13, ControlRadius: 10,
			Bg: p.field, ActiveBg: p.field, HoverBg: p.field,
			ActiveBorderColor: p.accent, HoverBorderColor: p.border,
			PlaceholderColor: p.subtle, ContentColor: p.text,
			ActiveShadowColor: opacity(p.accent, 46), ActiveShadowWidth: 3,
		},
	})
}
