package appui

import "github.com/tangoui/tango/ui/icon"

// Artwork from the Yingxia visual prototype, drawn in Tango’s native canvas.
var (
	iconTrend      = &icon.Icon{Name: "yingxia:trend", Width: 1.8, Parts: []icon.Part{{D: "m4 16 5-5 3.5 3.5L20 7M15 7h5v5", Stroke: true}}}
	iconHome       = &icon.Icon{Name: "yingxia:home", Width: 1.8, Parts: []icon.Part{{D: "M3.5 10.5 12 3.8l8.5 6.7V19a1.5 1.5 0 0 1-1.5 1.5h-4.2v-5.8H9.2v5.8H5A1.5 1.5 0 0 1 3.5 19z", Stroke: true}}}
	iconTV         = &icon.Icon{Name: "yingxia:tv", Width: 1.8, Parts: []icon.Part{{D: "M5.5 6.5H18.5a2.5 2.5 0 0 1 2.5 2.5V17a2.5 2.5 0 0 1 -2.5 2.5H5.5a2.5 2.5 0 0 1 -2.5 -2.5V9a2.5 2.5 0 0 1 2.5 -2.5Z", Stroke: true}, {D: "m8.5 3 3.5 3.5L15.5 3", Stroke: true}}}
	iconFilm       = &icon.Icon{Name: "yingxia:film", Width: 1.8, Parts: []icon.Part{{D: "M6 3.5H18a2.5 2.5 0 0 1 2.5 2.5V18a2.5 2.5 0 0 1 -2.5 2.5H6a2.5 2.5 0 0 1 -2.5 -2.5V6a2.5 2.5 0 0 1 2.5 -2.5Z", Stroke: true}, {D: "M8 3.5v17M16 3.5v17M3.5 9H8M3.5 15H8M16 9h4.5M16 15h4.5", Stroke: true}}}
	iconMic        = &icon.Icon{Name: "yingxia:mic", Width: 1.8, Parts: []icon.Part{{D: "M12 3H12a3 3 0 0 1 3 3V11a3 3 0 0 1 -3 3H12a3 3 0 0 1 -3 -3V6a3 3 0 0 1 3 -3Z", Stroke: true}, {D: "M5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21", Stroke: true}}}
	iconSparkles   = &icon.Icon{Name: "yingxia:spark", Width: 1.8, Parts: []icon.Part{{D: "M12 3.5l2 5.5 5.5 2-5.5 2-2 5.5-2-5.5-5.5-2 5.5-2z", Stroke: true}, {D: "M19 3v3M17.5 4.5h3", Stroke: true}}}
	iconGlobe      = &icon.Icon{Name: "yingxia:globe", Width: 1.8, Parts: []icon.Part{{D: "M3.5 12A8.5 8.5 0 1 0 20.5 12A8.5 8.5 0 1 0 3.5 12Z", Stroke: true}, {D: "M3.5 12h17M12 3.5c2.5 2.6 3.5 5.4 3.5 8.5s-1 5.9-3.5 8.5c-2.5-2.6-3.5-5.4-3.5-8.5s1-5.9 3.5-8.5z", Stroke: true}}}
	iconBolt       = &icon.Icon{Name: "yingxia:zap", Width: 1.8, Parts: []icon.Part{{D: "M13 2.5 4.5 13.5h6.5l-1 8 8.5-11h-6.5z", Stroke: true}}}
	iconLive       = &icon.Icon{Name: "yingxia:live", Width: 1.8, Parts: []icon.Part{{D: "M10 12A2 2 0 1 0 14 12A2 2 0 1 0 10 12Z", Stroke: true}, {D: "M8 8a5.7 5.7 0 0 0 0 8M16 8a5.7 5.7 0 0 1 0 8M5.2 5.2a9.6 9.6 0 0 0 0 13.6M18.8 5.2a9.6 9.6 0 0 1 0 13.6", Stroke: true}}}
	iconBookmark   = &icon.Icon{Name: "yingxia:bookmark", Width: 1.8, Parts: []icon.Part{{D: "M6.5 3.5h11v17l-5.5-3.8-5.5 3.8z", Stroke: true}}}
	iconClock      = &icon.Icon{Name: "yingxia:clock", Width: 1.8, Parts: []icon.Part{{D: "M3.5 12A8.5 8.5 0 1 0 20.5 12A8.5 8.5 0 1 0 3.5 12Z", Stroke: true}, {D: "M12 7.5V12l3 2", Stroke: true}}}
	iconDatabase   = &icon.Icon{Name: "yingxia:db", Width: 1.8, Parts: []icon.Part{{D: "M4.5 6A7.5 2.8 0 1 0 19.5 6A7.5 2.8 0 1 0 4.5 6Z", Stroke: true}, {D: "M4.5 6v12c0 1.5 3.4 2.8 7.5 2.8s7.5-1.3 7.5-2.8V6M4.5 12c0 1.5 3.4 2.8 7.5 2.8s7.5-1.3 7.5-2.8", Stroke: true}}}
	iconFolder     = &icon.Icon{Name: "yingxia:folder", Width: 1.8, Parts: []icon.Part{{D: "M3.5 7A1.5 1.5 0 0 1 5 5.5h4.3l2 2H19A1.5 1.5 0 0 1 20.5 9v9A1.5 1.5 0 0 1 19 19.5H5A1.5 1.5 0 0 1 3.5 18z", Stroke: true}}}
	iconSettings   = &icon.Icon{Name: "yingxia:gear", Width: 1.8, Parts: []icon.Part{{D: "M4 7h9M17 7h3M4 17h3M11 17h9", Stroke: true}, {D: "M13 7A2 2 0 1 0 17 7A2 2 0 1 0 13 7Z", Stroke: true}, {D: "M7 17A2 2 0 1 0 11 17A2 2 0 1 0 7 17Z", Stroke: true}}}
	iconSearch     = &icon.Icon{Name: "yingxia:search", Width: 1.8, Parts: []icon.Part{{D: "M4.5 11A6.5 6.5 0 1 0 17.5 11A6.5 6.5 0 1 0 4.5 11Z", Stroke: true}, {D: "m20 20-4.2-4.2", Stroke: true}}}
	iconLeft       = &icon.Icon{Name: "yingxia:left", Width: 1.8, Dir: true, Parts: []icon.Part{{D: "m14.5 6-6 6 6 6", Stroke: true}}}
	iconRight      = &icon.Icon{Name: "yingxia:right", Width: 1.8, Dir: true, Parts: []icon.Part{{D: "m9.5 6 6 6-6 6", Stroke: true}}}
	iconRefresh    = &icon.Icon{Name: "yingxia:refresh", Width: 1.8, Parts: []icon.Part{{D: "M19.5 12a7.5 7.5 0 1 1-2.2-5.3M19.5 4.5v4h-4", Stroke: true}}}
	iconPlus       = &icon.Icon{Name: "yingxia:plus", Width: 1.8, Parts: []icon.Part{{D: "M12 5v14M5 12h14", Stroke: true}}}
	iconBell       = &icon.Icon{Name: "yingxia:bell", Width: 1.8, Parts: []icon.Part{{D: "M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 2h-15zM10 20.5a2 2 0 0 0 4 0", Stroke: true}}}
	iconPlay       = &icon.Icon{Name: "yingxia:play", Width: 1.8, Parts: []icon.Part{{D: "M8 5.2v13.6a.8.8 0 0 0 1.2.7l11-6.8a.8.8 0 0 0 0-1.4l-11-6.8A.8.8 0 0 0 8 5.2z"}}}
	iconPause      = &icon.Icon{Name: "yingxia:pause", Width: 1.8, Parts: []icon.Part{{D: "M7.5 5H9.3a1 1 0 0 1 1 1V18a1 1 0 0 1 -1 1H7.5a1 1 0 0 1 -1 -1V6a1 1 0 0 1 1 -1Z"}, {D: "M14.7 5H16.5a1 1 0 0 1 1 1V18a1 1 0 0 1 -1 1H14.7a1 1 0 0 1 -1 -1V6a1 1 0 0 1 1 -1Z"}}}
	iconNext       = &icon.Icon{Name: "yingxia:next", Width: 1.8, Parts: []icon.Part{{D: "M6 5.5v13l9.5-6.5z"}, {D: "M18 5.5v13", Stroke: true}}}
	iconVolume     = &icon.Icon{Name: "yingxia:vol", Width: 1.8, Parts: []icon.Part{{D: "M4 9.5h3.5L12 5.5v13l-4.5-4H4z", Stroke: true}, {D: "M15.5 9a4.2 4.2 0 0 1 0 6M18 6.5a7.8 7.8 0 0 1 0 11", Stroke: true}}}
	iconMute       = &icon.Icon{Name: "yingxia:mute", Width: 1.8, Parts: []icon.Part{{D: "M4 9.5h3.5L12 5.5v13l-4.5-4H4z", Stroke: true}, {D: "m16 9.5 5 5M21 9.5l-5 5", Stroke: true}}}
	iconFullScreen = &icon.Icon{Name: "yingxia:full", Width: 1.8, Parts: []icon.Part{{D: "M4 9V4.5h4.5M20 9V4.5h-4.5M4 15v4.5h4.5M20 15v4.5h-4.5", Stroke: true}}}
	iconMini       = &icon.Icon{Name: "yingxia:pip", Width: 1.8, Parts: []icon.Part{{D: "M5 5H19a2 2 0 0 1 2 2V17a2 2 0 0 1 -2 2H5a2 2 0 0 1 -2 -2V7a2 2 0 0 1 2 -2Z", Stroke: true}, {D: "M13 11.5H17.5a1 1 0 0 1 1 1V15.5a1 1 0 0 1 -1 1H13a1 1 0 0 1 -1 -1V12.5a1 1 0 0 1 1 -1Z"}}}
	iconSidebar    = &icon.Icon{Name: "yingxia:panel", Width: 1.8, Parts: []icon.Part{{D: "M5 4.5H19a2 2 0 0 1 2 2V17.5a2 2 0 0 1 -2 2H5a2 2 0 0 1 -2 -2V6.5a2 2 0 0 1 2 -2Z", Stroke: true}, {D: "M15 4.5v15", Stroke: true}}}
	iconShare      = &icon.Icon{Name: "yingxia:share", Width: 1.8, Parts: []icon.Part{{D: "M15 6A2.5 2.5 0 1 0 20 6A2.5 2.5 0 1 0 15 6Z", Stroke: true}, {D: "M4 12A2.5 2.5 0 1 0 9 12A2.5 2.5 0 1 0 4 12Z", Stroke: true}, {D: "M15 18A2.5 2.5 0 1 0 20 18A2.5 2.5 0 1 0 15 18Z", Stroke: true}, {D: "m8.7 10.8 6.6-3.6M8.7 13.2l6.6 3.6", Stroke: true}}}
	iconSwap       = &icon.Icon{Name: "yingxia:swap", Width: 1.8, Parts: []icon.Part{{D: "M7 4 3.5 7.5 7 11M3.5 7.5h14M17 13l3.5 3.5L17 20M20.5 16.5h-14", Stroke: true}}}
	iconClose      = &icon.Icon{Name: "yingxia:x", Width: 1.8, Parts: []icon.Part{{D: "M6.5 6.5l11 11M17.5 6.5l-11 11", Stroke: true}}}
	iconCheck      = &icon.Icon{Name: "yingxia:check", Width: 1.8, Parts: []icon.Part{{D: "m5 12.5 4.5 4.5L19 7.5", Stroke: true}}}
	iconFlame      = &icon.Icon{Name: "yingxia:fire", Width: 1.8, Parts: []icon.Part{{D: "M12 21c3.6 0 6.5-2.6 6.5-6.3 0-4.3-3.6-6-4.5-10.2-2.3 1.7-3.2 3.7-3.2 5.6-1.2-.6-2-1.8-2.2-3C6.6 8.9 5.5 11.4 5.5 14.7 5.5 18.4 8.4 21 12 21z", Stroke: true}}}
	iconStar       = &icon.Icon{Name: "yingxia:star", Width: 1.8, Parts: []icon.Part{{D: "m12 4 2.4 5 5.4.7-4 3.8 1 5.4L12 16.3 7.2 18.9l1-5.4-4-3.8 5.4-.7z", Stroke: true}}}
	iconInfo       = &icon.Icon{Name: "yingxia:info", Width: 1.8, Parts: []icon.Part{{D: "M3.5 12A8.5 8.5 0 1 0 20.5 12A8.5 8.5 0 1 0 3.5 12Z", Stroke: true}, {D: "M12 11v5M12 8h.01", Stroke: true}}}
	iconSubtitles  = &icon.Icon{Name: "yingxia:sub", Width: 1.8, Parts: []icon.Part{{D: "M5.5 5H18.5a2.5 2.5 0 0 1 2.5 2.5V16.5a2.5 2.5 0 0 1 -2.5 2.5H5.5a2.5 2.5 0 0 1 -2.5 -2.5V7.5a2.5 2.5 0 0 1 2.5 -2.5Z", Stroke: true}, {D: "M7 12.5h3M13 12.5h4M7 15.5h6M15.5 15.5H17", Stroke: true}}}
	iconKeyboard   = &icon.Icon{Name: "yingxia:key", Width: 1.8, Parts: []icon.Part{{D: "M5 6H19a2.5 2.5 0 0 1 2.5 2.5V15.5a2.5 2.5 0 0 1 -2.5 2.5H5a2.5 2.5 0 0 1 -2.5 -2.5V8.5a2.5 2.5 0 0 1 2.5 -2.5Z", Stroke: true}, {D: "M6.5 10h1M10.5 10h1M14.5 10h1M8 14h8", Stroke: true}}}
	iconLink       = &icon.Icon{Name: "yingxia:link", Width: 1.8, Parts: []icon.Part{{D: "M10 14a4.5 4.5 0 0 0 6.4 0l3-3a4.5 4.5 0 0 0-6.4-6.4l-1 1M14 10a4.5 4.5 0 0 0-6.4 0l-3 3a4.5 4.5 0 0 0 6.4 6.4l1-1", Stroke: true}}}
	iconDownload   = &icon.Icon{Name: "yingxia:download", Width: 1.8, Parts: []icon.Part{{D: "M12 4v11M7.5 10.5 12 15l4.5-4.5M5 19.5h14", Stroke: true}}}
	iconShield     = &icon.Icon{Name: "yingxia:shield", Width: 1.8, Parts: []icon.Part{{D: "M12 3.5 19 6v5.5c0 4.5-3 7.8-7 9-4-1.2-7-4.5-7-9V6z", Stroke: true}, {D: "m9 12 2 2 4-4", Stroke: true}}}
	iconAlert      = &icon.Icon{Name: "yingxia:alert", Width: 1.8, Parts: []icon.Part{{D: "M12 4 21 19.5H3z", Stroke: true}, {D: "M12 10v4.5M12 17h.01", Stroke: true}}}
)
