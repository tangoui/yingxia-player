package appui

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/tangoui/tango/ui"
	"github.com/tangoui/yingxia-player/internal/store"
)

//go:embed locales/en.json
var englishMessages []byte

//go:embed locales/zh-Hant.json
var traditionalMessages []byte

var english = interfaceLocale(ui.EnUS, englishMessages)
var traditional = interfaceLocale(ui.ZhTW, traditionalMessages)

func interfaceLocale(base *ui.Locale, messages []byte) *ui.Locale {
	locale := *base
	var translated map[string]string
	if err := json.Unmarshal(messages, &translated); err != nil {
		panic(err)
	}
	locale.Extra = make(map[string]string, len(base.Extra)+len(translated))
	for key, value := range base.Extra {
		locale.Extra[key] = value
	}
	for key, value := range translated {
		locale.Extra[key] = value
	}
	return &locale
}

func languageCode(value string) string {
	switch value {
	case "en", "en-US", "English":
		return "en"
	case "zh-Hant", "zh-TW", "繁體中文", "繁体中文":
		return "zh-Hant"
	default:
		return "zh-Hans"
	}
}

func (a *App) Language() string {
	return languageCode(a.option("语言", a.State.Preferences.Language))
}

func (a *App) Locale() *ui.Locale {
	switch a.Language() {
	case "en":
		return english
	case "zh-Hant":
		return traditional
	default:
		return ui.ZhCN
	}
}

func (a *App) SetLanguage(value string) {
	code := languageCode(value)
	if a.Update(func(s *store.State) {
		s.Preferences.Options["语言"] = code
		s.Preferences.Language = code
	}) && a.Actions.Language != nil {
		a.Actions.Language()
	}
}

func (a *App) Text(message string) string { return a.Locale().T(message, message) }

func (a *App) Format(message string, args ...any) string {
	return fmt.Sprintf(a.Text(message), args...)
}

func tr(c *ui.Context, message string) string { return c.Locale().T(message, message) }

func (a *App) settingsLanguage(c *ui.Context) {
	a.row(c, "语言", "", func() {
		code := a.Language()
		options := []ui.Option{
			{Value: "zh-Hans", Label: "简体中文"},
			{Value: "zh-Hant", Label: "繁體中文"},
			{Value: "en", Label: "English"},
		}
		if ui.Select(c, &code, options).A11yLabel(tr(c, "语言")).Width(148).Changed() {
			a.SetLanguage(code)
			c.Invalidate()
		}
	})
}
