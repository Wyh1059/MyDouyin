package app

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// palette is one appearance's colors, for the whole window: its surfaces and
// ink, and the glass of 引力场's search field, the dock, pills and cards.
type palette struct {
	dark                bool
	bgHex               string // the window's, shown as it resizes
	bg, raised, popover ui.Color
	well                ui.Color // where a cover shows once loaded
	text, muted, faint  ui.Color
	strong              ui.Color // ink marking what is chosen
	hairline            ui.Color
	hover, press        ui.Color
	accent              ui.Color
	danger              ui.Color // error text (pal.accent doubles as it in a few mode UIs)
	veil                []ui.GradientStop // 引力场's backdrop

	searchTint, searchFocus, searchBorder, focusBorder, searchInset, searchShadow ui.Color
	dockTint, dockBorder, dockInset, dockShadow, dockActiveBg, dockHoverBg        ui.Color
	pillBg, pillHoverBg, pillBorder                                               ui.Color
	tabActiveBg, tabActiveBd, tabHoverBg                                          ui.Color
	cardBorder, cardHoverBd, cardShadow                                           ui.Color
	popoverBd, popoverHover                                                       ui.Color
}

var (
	lightPal = palette{
		bgHex:    "#f5f7fb",
		bg:       ui.Hex("#f5f7fb"),
		raised:   ui.Hex("#ffffff"),
		popover:  ui.Hex("#ffffff"),
		well:     ui.Hex("#e4e7ee"),
		text:     ui.RGBA(17, 20, 30, 0.92),
		muted:    ui.RGBA(17, 20, 30, 0.56),
		faint:    ui.RGBA(17, 20, 30, 0.38),
		strong:   ui.Hex("#11141e"),
		hairline: ui.RGBA(17, 20, 30, 0.08),
		hover:    ui.RGBA(15, 23, 42, 0.05),
		press:    ui.RGBA(15, 23, 42, 0.08),
		accent:   ui.Hex("#fe2c55"),
		danger:   ui.Hex("#d92d20"),
		// Porcelain: brightest at the center, cooling toward the edges.
		veil: []ui.GradientStop{
			{Color: ui.Hex("#ffffff"), At: 0},
			{Color: ui.Hex("#fafbfe"), At: 0.34},
			{Color: ui.Hex("#f2f4f9"), At: 0.72},
			{Color: ui.Hex("#eaedf4"), At: 1},
		},
		searchTint:   ui.Hex("#ffffff"),
		searchFocus:  ui.Hex("#ffffff"),
		searchBorder: ui.RGBA(15, 23, 42, 0.09),
		focusBorder:  ui.RGBA(15, 23, 42, 0.24),
		searchInset:  ui.RGBA(255, 255, 255, 1),
		searchShadow: ui.RGBA(15, 23, 42, 0.09),
		dockTint:     ui.RGBA(255, 255, 255, 0.92),
		dockBorder:   ui.RGBA(15, 23, 42, 0.08),
		dockInset:    ui.RGBA(255, 255, 255, 1),
		dockShadow:   ui.RGBA(15, 23, 42, 0.08),
		dockActiveBg: ui.RGBA(15, 23, 42, 0.08),
		dockHoverBg:  ui.RGBA(15, 23, 42, 0.05),
		pillBg:       ui.RGBA(255, 255, 255, 0.88),
		pillHoverBg:  ui.Hex("#ffffff"),
		pillBorder:   ui.RGBA(15, 23, 42, 0.08),
		tabActiveBg:  ui.Hex("#ffffff"),
		tabActiveBd:  ui.RGBA(15, 23, 42, 0.09),
		tabHoverBg:   ui.RGBA(15, 23, 42, 0.045),
		cardBorder:   ui.RGBA(15, 23, 42, 0.08),
		cardHoverBd:  ui.RGBA(15, 23, 42, 0.22),
		cardShadow:   ui.RGBA(15, 23, 42, 0.16),
		popoverBd:    ui.RGBA(15, 23, 42, 0.10),
		popoverHover: ui.RGBA(15, 23, 42, 0.05),
	}

	darkPal = palette{
		dark:     true,
		bgHex:    "#000000",
		bg:       ui.Hex("#000000"),
		raised:   ui.Hex("#15161c"),
		popover:  ui.Hex("#1b1c23"),
		well:     ui.Hex("#15161c"),
		text:     ui.RGBA(255, 255, 255, 0.94),
		muted:    ui.RGBA(255, 255, 255, 0.56),
		faint:    ui.RGBA(255, 255, 255, 0.34),
		strong:   white,
		hairline: ui.RGBA(255, 255, 255, 0.08),
		hover:    ui.RGBA(255, 255, 255, 0.06),
		press:    ui.RGBA(255, 255, 255, 0.1),
		accent:   ui.Hex("#fe2c55"),
		danger:   ui.Hex("#ff453a"),
		// Black, with a faint sheen ringing the center.
		veil: []ui.GradientStop{
			{Color: ui.Hex("#000000"), At: 0},
			{Color: ui.Hex("#000000"), At: 0.24},
			{Color: ui.RGBA(130, 152, 210, 0.075), At: 0.38},
			{Color: ui.RGBA(40, 48, 76, 0.045), At: 0.56},
			{Color: ui.Hex("#000000"), At: 0.86},
			{Color: ui.Hex("#000000"), At: 1},
		},
		searchTint:   ui.Hex("#08090d"),
		searchFocus:  ui.Hex("#0c0d13"),
		searchBorder: ui.RGBA(255, 255, 255, 0.16),
		focusBorder:  ui.RGBA(255, 255, 255, 0.40),
		searchInset:  ui.RGBA(255, 255, 255, 0.10),
		searchShadow: ui.RGBA(135, 165, 240, 0.14),
		dockTint:     ui.RGBA(18, 19, 25, 0.92),
		dockBorder:   ui.RGBA(255, 255, 255, 0.09),
		dockInset:    ui.RGBA(255, 255, 255, 0.08),
		dockShadow:   ui.RGBA(0, 0, 0, 0.85),
		dockActiveBg: ui.RGBA(255, 255, 255, 0.12),
		dockHoverBg:  ui.RGBA(255, 255, 255, 0.07),
		pillBg:       ui.RGBA(255, 255, 255, 0.05),
		pillHoverBg:  ui.RGBA(255, 255, 255, 0.11),
		pillBorder:   ui.RGBA(255, 255, 255, 0.10),
		tabActiveBg:  ui.RGBA(255, 255, 255, 0.11),
		tabActiveBd:  ui.RGBA(255, 255, 255, 0.20),
		tabHoverBg:   ui.RGBA(255, 255, 255, 0.06),
		cardBorder:   ui.RGBA(255, 255, 255, 0.10),
		cardHoverBd:  ui.RGBA(255, 255, 255, 0.36),
		cardShadow:   ui.RGBA(0, 0, 0, 0.70),
		popoverBd:    ui.RGBA(255, 255, 255, 0.12),
		popoverHover: ui.RGBA(255, 255, 255, 0.07),
	}
)

var (
	douyinAccent        = ui.Hex("#fe2c55")
	hongguoAccent       = ui.Hex("#ff4d3d")
	biliAccent          = ui.Hex("#fb7299")
	youtubeAccent       = ui.Hex("#ff0033")
	renrenAccent        = ui.Hex("#0a84ff")
	tvboxAccent         = ui.Hex("#7c5cff")
	fanqieAccent        = ui.Hex("#fa541c")
	liveAccent          = ui.Hex("#10b981")
	ximalayaAccent      = ui.Hex("#f86442")
	defaultPluginAccent = ui.Hex("#6366f1")
)

func parsePluginAccent(raw string) ui.Color {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	switch len(s) {
	case 3:
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	case 6:
	default:
		return defaultPluginAccent
	}
	for i := range len(s) {
		ch := s[i]
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
			return defaultPluginAccent
		}
	}
	return ui.Hex("#" + s)
}

// accentPresets are the swatches the 强调色 row offers. Picking one overrides
// every mode's own accent with that color; the 「默认」 choice clears the override.
var accentPresets = []string{
	"#fe2c55", // 抖音红
	"#fb7299", // 樱花粉
	"#0a84ff", // 海洋蓝
	"#10b981", // 翡翠绿
	"#7c5cff", // 葡萄紫
	"#fa541c", // 番茄橙
	"#ff9500", // 琥珀
	"#8e8e93", // 石墨灰
}

// normalizeAccent returns hex if raw is a #rgb or #rrggbb color, else "" (unset).
func normalizeAccent(raw string) string {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	switch len(s) {
	case 3:
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	case 6:
	default:
		return ""
	}
	for i := range len(s) {
		ch := s[i]
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
			return ""
		}
	}
	return "#" + strings.ToLower(s)
}

// paletteFor returns the window palette for the given appearance and app mode
// without mutating lightPal or darkPal. Every mode shares one ground (pure
// black when dark), so switching modes never shifts it; each has its own
// accent only.
func paletteFor(dark bool, mode appMode) palette {
	p := onOff(dark, darkPal, lightPal)
	if mode.isPlugin() {
		if m, ok := knownPluginManifest(mode.pluginID()); ok {
			p.accent = parsePluginAccent(m.EffectiveAccent())
		} else {
			p.accent = defaultPluginAccent
		}
		return p
	}
	switch mode {
	case modeHongguo:
		p.accent = hongguoAccent
	case modeBili:
		p.accent = biliAccent
	case modeYouTube:
		p.accent = youtubeAccent
	case modeRenren:
		p.accent = renrenAccent
	case modeTVBox:
		p.accent = tvboxAccent
	case modeFanqie:
		p.accent = fanqieAccent
	case modeLive:
		p.accent = liveAccent
	case modeXimalaya:
		p.accent = ximalayaAccent
	default:
		p.accent = douyinAccent
	}
	return p
}

func (a *app) paletteFor(dark bool, mode appMode) palette {
	p := paletteFor(dark, mode)
	if mode.isPlugin() {
		if m, ok := a.lookupPluginManifest(a.resolvePluginID(mode)); ok {
			p.accent = parsePluginAccent(m.EffectiveAccent())
		} else {
			p.accent = defaultPluginAccent
		}
	}
	if a.orbit.accent != "" {
		p.accent = ui.Hex(a.orbit.accent)
	}
	return p
}

// orbitIsDark reports whether the window is dark: as chosen, or as the system is.
func (a *app) orbitIsDark() bool {
	switch a.orbit.theme {
	case "dark":
		return true
	case "light":
		return false
	default:
		if a.win == nil {
			return false
		}
		return mygo.Theme.IsDark()
	}
}

// applyThemeSource has the native parts (menus, scroll bars) follow the choice.
func (a *app) applyThemeSource() {
	if a.win == nil {
		return
	}
	switch a.orbit.theme {
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func (a *app) toggleOrbitTheme() {
	a.orbit.theme = onOff(a.orbitIsDark(), "light", "dark")
	a.applyThemeSource()
}

// accentPicker renders the 强调色 swatches: 「默认」 clears the override back to
// each mode's own accent, and every swatch sets a fixed one for all modes.
func (a *app) accentPicker(c *ui.Context) {
	cur := a.orbit.accent
	ui.Row(c.Key("accent")).Gap(8).AlignItems(ui.Center).Children(func() {
		onDefault := cur == ""
		reset := ui.ButtonBase(c.Key("accent:default")).Height(26).PaddingX(10).Radius(6).Center().FocusRing(false).
			AccessSelected(onDefault).Label(tl("默认"))
		switch {
		case onDefault:
			reset.Background(onOff(pal.dark, ui.Hex("#2c2e38"), ui.Hex("#ffffff")))
		case reset.Hovered() || reset.FocusVisible():
			reset.Background(pal.hover)
		}
		reset.Children(func() {
			ui.Text(c, tl("默认")).FontSize(12).FontWeight(onOff(onDefault, 600, 500)).
				TextColor(onOff(onDefault, pal.strong, pal.muted)).SingleLine()
		})
		if reset.Clicked() && !onDefault {
			a.orbit.accent = ""
		}
		for _, hex := range accentPresets {
			on := cur == hex
			sw := ui.ButtonBase(c.Key("accent:"+hex)).Size(24, 24).Radius(12).Background(ui.Hex(hex)).
				AccessSelected(on).Label(tl(hex))
			switch {
			case on:
				sw.Border(2, pal.strong)
			case sw.Hovered() || sw.FocusVisible():
				sw.Border(2, onOff(pal.dark, ui.RGBA(255, 255, 255, 0.35), ui.RGBA(17, 20, 30, 0.28)))
			}
			if sw.Clicked() && !on {
				a.orbit.accent = hex
			}
		}
	})
}
