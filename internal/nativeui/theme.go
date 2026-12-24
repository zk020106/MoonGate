// Package nativeui implements BastionHub's pure-Go GPU-rendered desktop UI
// using github.com/egoist/mygo/ui and github.com/egoist/mygo/style (zero WebView2).
package nativeui

import (
	"fmt"
	"time"

	"bastion-ui/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dynamic theme palette tokens backed by ui.Theme (updates live across presets and custom colors).
var (
	colCanvas       = s.Palette.Background
	colSidebar      = s.LightDark(s.Hex("#eef0f4"), s.Hex("#1b1e25"))
	colSurface      = s.Palette.Surface
	colSurfaceSub   = s.Palette.SurfaceHover.Alpha(0.52)
	colSurface2     = s.Palette.SurfaceHover
	colSurfaceHover = s.Palette.SurfacePressed
	colRowHover     = s.Palette.SurfaceHover.Alpha(0.58)

	colBorder       = s.Palette.Border
	colBorderStrong = s.Palette.BorderStrong

	colText       = s.Palette.Text
	colTextMuted  = s.Palette.TextMuted
	colTextSubtle = s.Palette.TextMuted.Alpha(0.76)

	colAccent     = s.Palette.Accent
	colAccentSoft = s.Palette.Selection
	colAccentRing = s.Palette.Accent.Alpha(0.30)
	colAccentText = s.Palette.AccentText

	colSuccess     = s.LightDark(s.Hex("#16a34a"), s.Hex("#22c55e"))
	colSuccessSoft = s.LightDark(s.RGBA(22, 163, 74, 0.13), s.RGBA(34, 197, 94, 0.18))
	colWarning     = s.LightDark(s.Hex("#d97706"), s.Hex("#f59e0b"))
	colDanger      = s.LightDark(s.Hex("#dc2626"), s.Hex("#f87171"))
	colDangerSoft  = s.LightDark(s.RGBA(220, 38, 38, 0.10), s.RGBA(239, 68, 68, 0.16))
	colStar        = s.LightDark(s.Hex("#f59e0b"), s.Hex("#fbbf24"))

	colSSH   = s.LightDark(s.Hex("#059669"), s.Hex("#34d399"))
	colSSHBg = s.LightDark(s.RGBA(16, 185, 129, 0.13), s.RGBA(16, 185, 129, 0.17))
	colDB    = s.LightDark(s.Hex("#d97706"), s.Hex("#fbbf24"))
	colDBBg  = s.LightDark(s.RGBA(245, 158, 11, 0.14), s.RGBA(245, 158, 11, 0.18))
	colRDP   = s.LightDark(s.Hex("#0284c7"), s.Hex("#38bdf8"))
	colRDPBg = s.LightDark(s.RGBA(14, 165, 233, 0.13), s.RGBA(14, 165, 233, 0.18))
	colWeb   = s.LightDark(s.Hex("#7c3aed"), s.Hex("#a78bfa"))
	colWebBg = s.LightDark(s.RGBA(139, 92, 246, 0.13), s.RGBA(139, 92, 246, 0.18))
	colMix   = s.LightDark(s.Hex("#4f46e5"), s.Hex("#818cf8"))
	colMixBg = s.LightDark(s.RGBA(99, 102, 241, 0.13), s.RGBA(99, 102, 241, 0.18))

	colBackdrop = s.LightDark(s.RGBA(15, 23, 42, 0.28), s.RGBA(0, 0, 0, 0.52))
	colShadowSm = s.LightDark(s.RGBA(15, 23, 42, 0.06), s.RGBA(0, 0, 0, 0.34))
	colShadowMd = s.LightDark(s.RGBA(15, 23, 42, 0.14), s.RGBA(0, 0, 0, 0.52))
	colShadowLg = s.LightDark(s.RGBA(15, 23, 42, 0.22), s.RGBA(0, 0, 0, 0.68))
	colInnerHL  = s.LightDark(s.RGBA(255, 255, 255, 0.85), s.RGBA(255, 255, 255, 0.06))

	fontMono = "Cascadia Code"
)

// AccentPreset defines a curated light/dark accent color pair.
type AccentPreset struct {
	Key        string
	Label      string
	Light      s.Color
	LightHover s.Color
	LightPress s.Color
	LightSoft  s.Color
	Dark       s.Color
	DarkHover  s.Color
	DarkPress  s.Color
	DarkSoft   s.Color
}

var accentPresets = []AccentPreset{
	{
		Key: "blue", Label: "默认蓝",
		Light: s.Hex("#007aff"), LightHover: s.Hex("#0066d6"), LightPress: s.Hex("#0055b8"), LightSoft: s.RGBA(0, 122, 255, 0.13),
		Dark: s.Hex("#3b82f6"), DarkHover: s.Hex("#60a5fa"), DarkPress: s.Hex("#2563eb"), DarkSoft: s.RGBA(59, 130, 246, 0.21),
	},
	{
		Key: "indigo", Label: "靛蓝",
		Light: s.Hex("#4f46e5"), LightHover: s.Hex("#4338ca"), LightPress: s.Hex("#3730a3"), LightSoft: s.RGBA(79, 70, 229, 0.12),
		Dark: s.Hex("#6366f1"), DarkHover: s.Hex("#818cf8"), DarkPress: s.Hex("#4f46e5"), DarkSoft: s.RGBA(99, 102, 241, 0.22),
	},
	{
		Key: "emerald", Label: "翡翠绿",
		Light: s.Hex("#059669"), LightHover: s.Hex("#047857"), LightPress: s.Hex("#065f46"), LightSoft: s.RGBA(5, 150, 105, 0.12),
		Dark: s.Hex("#10b981"), DarkHover: s.Hex("#34d399"), DarkPress: s.Hex("#059669"), DarkSoft: s.RGBA(16, 185, 129, 0.20),
	},
	{
		Key: "amber", Label: "琥珀橙",
		Light: s.Hex("#d97706"), LightHover: s.Hex("#b45309"), LightPress: s.Hex("#92400e"), LightSoft: s.RGBA(217, 119, 6, 0.13),
		Dark: s.Hex("#f59e0b"), DarkHover: s.Hex("#fbbf24"), DarkPress: s.Hex("#d97706"), DarkSoft: s.RGBA(245, 158, 11, 0.20),
	},
	{
		Key: "rose", Label: "玫瑰红",
		Light: s.Hex("#e11d48"), LightHover: s.Hex("#be123c"), LightPress: s.Hex("#9f1239"), LightSoft: s.RGBA(225, 29, 72, 0.11),
		Dark: s.Hex("#f43f5e"), DarkHover: s.Hex("#fb7185"), DarkPress: s.Hex("#e11d48"), DarkSoft: s.RGBA(244, 63, 94, 0.21),
	},
	{
		Key: "slate", Label: "石墨灰",
		Light: s.Hex("#334155"), LightHover: s.Hex("#1e293b"), LightPress: s.Hex("#0f172a"), LightSoft: s.RGBA(51, 65, 85, 0.12),
		Dark: s.Hex("#94a3b8"), DarkHover: s.Hex("#cbd5e1"), DarkPress: s.Hex("#64748b"), DarkSoft: s.RGBA(148, 163, 184, 0.20),
	},
}

func accentPresetByKey(key string) (AccentPreset, bool) {
	for _, p := range accentPresets {
		if p.Key == key {
			return p, true
		}
	}
	return accentPresets[0], false
}

func colorToHex(c s.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func colorLuminance(c s.Color) int {
	return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
}

func contrastTextFor(bg s.Color) s.Color {
	if colorLuminance(bg) > 165 {
		return s.Hex("#18181b")
	}
	return s.Hex("#ffffff")
}

// accentColorForSettings resolves the concrete RGB accent color for display in the ColorWell.
func accentColorForSettings(accentKey string, dark bool) s.Color {
	if p, ok := accentPresetByKey(accentKey); ok {
		if dark {
			return p.Dark
		}
		return p.Light
	}
	if c, err := s.ParseHex(accentKey); err == nil {
		c.A = 255
		return c
	}
	if dark {
		return accentPresets[0].Dark
	}
	return accentPresets[0].Light
}

type colorSchemeSide struct {
	Bg           s.Color
	Sidebar      s.Color
	Surface      s.Color
	SurfaceHover s.Color
	SurfacePress s.Color
	Border       s.Color
	BorderStrong s.Color
	Text         s.Color
	TextMuted    s.Color
}

type colorSchemeDef struct {
	Key     string
	Label   string
	Light   colorSchemeSide
	Dark    colorSchemeSide
	Sidebar s.Color // pre-built LightDark pair for non-custom schemes
}

var colorSchemes = []colorSchemeDef{
	{
		Key: "default", Label: "默认",
		Light: colorSchemeSide{
			Bg: s.Hex("#f5f6f8"), Sidebar: s.Hex("#eef0f4"), Surface: s.Hex("#ffffff"),
			SurfaceHover: s.Hex("#eff1f5"), SurfacePress: s.Hex("#e6e9f0"),
			Border: s.RGBA(15, 23, 42, 0.09), BorderStrong: s.RGBA(15, 23, 42, 0.17),
			Text: s.Hex("#111827"), TextMuted: s.Hex("#5b6475"),
		},
		Dark: colorSchemeSide{
			Bg: s.Hex("#15171c"), Sidebar: s.Hex("#1b1e25"), Surface: s.Hex("#20242d"),
			SurfaceHover: s.Hex("#272c37"), SurfacePress: s.Hex("#2f3543"),
			Border: s.RGBA(255, 255, 255, 0.08), BorderStrong: s.RGBA(255, 255, 255, 0.16),
			Text: s.Hex("#eef1f7"), TextMuted: s.Hex("#98a2b3"),
		},
		Sidebar: s.LightDark(s.Hex("#eef0f4"), s.Hex("#1b1e25")),
	},
	{
		Key: "warm", Label: "暖纸",
		Light: colorSchemeSide{
			Bg: s.Hex("#f6f2ea"), Sidebar: s.Hex("#ede7dc"), Surface: s.Hex("#fffdf8"),
			SurfaceHover: s.Hex("#efe9de"), SurfacePress: s.Hex("#e4dccd"),
			Border: s.RGBA(68, 52, 34, 0.11), BorderStrong: s.RGBA(68, 52, 34, 0.20),
			Text: s.Hex("#231f1a"), TextMuted: s.Hex("#6d6255"),
		},
		Dark: colorSchemeSide{
			Bg: s.Hex("#1a1815"), Sidebar: s.Hex("#211e1a"), Surface: s.Hex("#28241f"),
			SurfaceHover: s.Hex("#322d27"), SurfacePress: s.Hex("#3d3730"),
			Border: s.RGBA(255, 240, 220, 0.09), BorderStrong: s.RGBA(255, 240, 220, 0.17),
			Text: s.Hex("#f3ede4"), TextMuted: s.Hex("#a89e91"),
		},
		Sidebar: s.LightDark(s.Hex("#ede7dc"), s.Hex("#211e1a")),
	},
	{
		Key: "midnight", Label: "午夜蓝",
		Light: colorSchemeSide{
			Bg: s.Hex("#f0f4fa"), Sidebar: s.Hex("#e5ecf6"), Surface: s.Hex("#ffffff"),
			SurfaceHover: s.Hex("#e9eff8"), SurfacePress: s.Hex("#dde6f4"),
			Border: s.RGBA(15, 35, 72, 0.10), BorderStrong: s.RGBA(15, 35, 72, 0.18),
			Text: s.Hex("#0f172a"), TextMuted: s.Hex("#475569"),
		},
		Dark: colorSchemeSide{
			Bg: s.Hex("#0f172a"), Sidebar: s.Hex("#131d34"), Surface: s.Hex("#1a2540"),
			SurfaceHover: s.Hex("#223052"), SurfacePress: s.Hex("#2b3c64"),
			Border: s.RGBA(148, 184, 255, 0.11), BorderStrong: s.RGBA(148, 184, 255, 0.20),
			Text: s.Hex("#e8f0fe"), TextMuted: s.Hex("#8da2c7"),
		},
		Sidebar: s.LightDark(s.Hex("#e5ecf6"), s.Hex("#131d34")),
	},
	{
		Key: "forest", Label: "青松",
		Light: colorSchemeSide{
			Bg: s.Hex("#f1f6f3"), Sidebar: s.Hex("#e6efe9"), Surface: s.Hex("#fbfdfc"),
			SurfaceHover: s.Hex("#e9f1ec"), SurfacePress: s.Hex("#dce8e0"),
			Border: s.RGBA(16, 48, 34, 0.10), BorderStrong: s.RGBA(16, 48, 34, 0.18),
			Text: s.Hex("#112119"), TextMuted: s.Hex("#4d6659"),
		},
		Dark: colorSchemeSide{
			Bg: s.Hex("#101916"), Sidebar: s.Hex("#15221e"), Surface: s.Hex("#1b2b26"),
			SurfaceHover: s.Hex("#233630"), SurfacePress: s.Hex("#2c433c"),
			Border: s.RGBA(180, 240, 215, 0.09), BorderStrong: s.RGBA(180, 240, 215, 0.18),
			Text: s.Hex("#e7f3ee"), TextMuted: s.Hex("#8daaa0"),
		},
		Sidebar: s.LightDark(s.Hex("#e6efe9"), s.Hex("#15221e")),
	},
	{
		Key: "oled", Label: "极夜黑",
		Light: colorSchemeSide{
			Bg: s.Hex("#f7f7f8"), Sidebar: s.Hex("#efefef"), Surface: s.Hex("#ffffff"),
			SurfaceHover: s.Hex("#f0f0f2"), SurfacePress: s.Hex("#e5e5e8"),
			Border: s.RGBA(0, 0, 0, 0.09), BorderStrong: s.RGBA(0, 0, 0, 0.17),
			Text: s.Hex("#09090b"), TextMuted: s.Hex("#52525b"),
		},
		Dark: colorSchemeSide{
			Bg: s.Hex("#08090c"), Sidebar: s.Hex("#0e1015"), Surface: s.Hex("#151820"),
			SurfaceHover: s.Hex("#1d212c"), SurfacePress: s.Hex("#262b38"),
			Border: s.RGBA(255, 255, 255, 0.09), BorderStrong: s.RGBA(255, 255, 255, 0.18),
			Text: s.Hex("#f4f4f5"), TextMuted: s.Hex("#94a3b8"),
		},
		Sidebar: s.LightDark(s.Hex("#efefef"), s.Hex("#0e1015")),
	},
}

func colorSchemeByKey(key string) colorSchemeDef {
	for _, sc := range colorSchemes {
		if sc.Key == key {
			return sc
		}
	}
	return colorSchemes[0]
}

func applyAccentToTheme(t *ui.Theme, accentKey string) {
	if p, ok := accentPresetByKey(accentKey); ok {
		if t.Dark {
			t.Accent = p.Dark
			t.AccentHover = p.DarkHover
			t.AccentPressed = p.DarkPress
			t.Selection = p.DarkSoft
			t.Focus = p.Dark
			t.AccentText = contrastTextFor(p.Dark)
		} else {
			t.Accent = p.Light
			t.AccentHover = p.LightHover
			t.AccentPressed = p.LightPress
			t.Selection = p.LightSoft
			t.Focus = p.Light
			t.AccentText = contrastTextFor(p.Light)
		}
		return
	}
	raw, err := s.ParseHex(accentKey)
	if err != nil {
		applyAccentToTheme(t, "blue")
		return
	}
	raw.A = 255
	black, white := s.RGB(0, 0, 0), s.RGB(255, 255, 255)
	if t.Dark {
		t.Accent = raw
		t.AccentHover = raw.Mix(white, 0.18)
		t.AccentPressed = raw.Mix(black, 0.16)
		t.Selection = raw.Alpha(0.22)
		t.Focus = raw
	} else {
		t.Accent = raw
		t.AccentHover = raw.Mix(black, 0.12)
		t.AccentPressed = raw.Mix(black, 0.24)
		t.Selection = raw.Alpha(0.13)
		t.Focus = raw
	}
	t.AccentText = contrastTextFor(raw)
}

func buildThemeFromSide(dark bool, side colorSchemeSide, accentKey, uiFont string) *ui.Theme {
	var t ui.Theme
	if dark {
		t = *ui.DarkTheme()
		t.Success = s.Hex("#22c55e")
		t.Warning = s.Hex("#f59e0b")
		t.Danger = s.Hex("#f87171")
	} else {
		t = *ui.LightTheme()
		t.Success = s.Hex("#16a34a")
		t.Warning = s.Hex("#d97706")
		t.Danger = s.Hex("#dc2626")
	}
	t.Background = side.Bg
	t.Surface = side.Surface
	t.SurfaceHover = side.SurfaceHover
	t.SurfacePressed = side.SurfacePress
	t.Border = side.Border
	t.BorderStrong = side.BorderStrong
	t.Text = side.Text
	t.TextMuted = side.TextMuted
	t.Radius = 7
	t.FontSize = 13
	t.Font = uiFont
	t.TooltipDelay = 350 * time.Millisecond
	applyAccentToTheme(&t, accentKey)
	return &t
}

func buildCustomTheme(st bastion.AppSettings) (*ui.Theme, s.Color) {
	bg, err := s.ParseHex(st.CustomBg)
	if err != nil {
		bg = s.Hex("#15171c")
	}
	sb, err := s.ParseHex(st.CustomSidebar)
	if err != nil {
		sb = s.Hex("#1b1e25")
	}
	surf, err := s.ParseHex(st.CustomSurface)
	if err != nil {
		surf = s.Hex("#20242d")
	}
	txt, err := s.ParseHex(st.CustomText)
	if err != nil {
		txt = s.Hex("#eef1f7")
	}
	bg.A, sb.A, surf.A, txt.A = 255, 255, 255, 255

	isDark := colorLuminance(bg) < 130
	white, black := s.RGB(255, 255, 255), s.RGB(0, 0, 0)
	var surfHover, surfPress, border, borderStrong s.Color
	if isDark {
		surfHover = surf.Mix(white, 0.08)
		surfPress = surf.Mix(white, 0.14)
		border = white.Alpha(0.10)
		borderStrong = white.Alpha(0.19)
	} else {
		surfHover = surf.Mix(black, 0.06)
		surfPress = surf.Mix(black, 0.11)
		border = black.Alpha(0.10)
		borderStrong = black.Alpha(0.18)
	}
	side := colorSchemeSide{
		Bg:           bg,
		Sidebar:      sb,
		Surface:      surf,
		SurfaceHover: surfHover,
		SurfacePress: surfPress,
		Border:       border,
		BorderStrong: borderStrong,
		Text:         txt,
		TextMuted:    txt.Mix(bg, 0.36),
	}
	return buildThemeFromSide(isDark, side, st.AccentColor, st.UIFont), sb
}

func buildThemes(st bastion.AppSettings) (light, dark *ui.Theme, sidebar s.Color, customMode bool) {
	if st.ColorScheme == "custom" {
		ct, sb := buildCustomTheme(st)
		return ct, ct, sb, true
	}
	sc := colorSchemeByKey(st.ColorScheme)
	return buildThemeFromSide(false, sc.Light, st.AccentColor, st.UIFont),
		buildThemeFromSide(true, sc.Dark, st.AccentColor, st.UIFont),
		sc.Sidebar,
		false
}

var (
	// Reusable layout & surface styles
	stShell = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Stretch),
		s.Background(colCanvas),
		s.TextColor(colText),
	)

	stSidebar = s.Of(
		s.Width(222),
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Background(colSidebar),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(colBorder),
	)

	stMainCol = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(s.Fill),
		s.Background(colCanvas),
	)

	stToolbar = s.Of(
		s.Width(s.Fill),
		s.Height(52),
		s.NoShrink(true),
		s.Padding(0, 18),
		s.Gap(10),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(colSurface),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colBorder),
	)

	stCard = s.Of(
		s.Background(colSurface),
		s.Radius(12),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.Shadow(
			s.BoxShadow{Y: 1, Blur: 3, Color: colShadowSm},
			s.BoxShadow{Y: 1, Color: colInnerHL, Inset: true},
		),
	)

	stCardHover = s.Of(
		stCard,
		s.Hover(
			s.BorderColor(colBorderStrong),
			s.Shadow(
				s.BoxShadow{Y: 6, Blur: 16, Color: colShadowSm},
				s.BoxShadow{Y: 1, Color: colInnerHL, Inset: true},
			),
		),
	)

	stCardSelected = s.Of(
		s.BorderColor(colAccent),
		s.Shadow(
			s.BoxShadow{Spread: 1, Color: colAccentRing},
			s.BoxShadow{Y: 4, Blur: 12, Color: colShadowSm},
		),
	)

	stIconBtn = s.Of(
		s.Width(30),
		s.Height(30),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(8),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.TextColor(colTextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurface2), s.BorderColor(colBorderStrong), s.TextColor(colText)),
	)

	stGhostIconBtn = s.Of(
		s.Width(26),
		s.Height(26),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(7),
		s.Background(s.Transparent),
		s.TextColor(colTextSubtle),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurface2), s.TextColor(colText)),
	)

	stGhostDangerBtn = s.Of(
		stGhostIconBtn,
		s.Hover(s.Background(colDangerSoft), s.TextColor(colDanger)),
	)

	stSegWrap = s.Of(
		s.Align(s.Center),
		s.Gap(2),
		s.Padding(2),
		s.Radius(8),
		s.Background(colSurface2),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
	)

	stSegBtn = s.Of(
		s.Height(24),
		s.Padding(0, 9),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(6),
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(colTextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.TextColor(colText)),
	)

	stSegBtnActive = s.Of(
		s.Background(colSurface),
		s.TextColor(colText),
		s.FontWeight(s.Semibold),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: colShadowSm}),
	)

	stMonoMuted = s.Of(
		s.Font(fontMono),
		s.FontSize(12),
		s.TextColor(colTextMuted),
	)

	stFieldLabel = s.Of(
		s.FontSize(11.5),
		s.FontWeight(s.Semibold),
		s.TextColor(colTextMuted),
	)

	stPopoverPanel = s.Of(
		s.Width(216),
		s.Padding(5),
		s.Gap(2),
		s.Radius(10),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorderStrong),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: colShadowMd}),
	)

	stPopoverRow = s.Of(
		s.Width(s.Fill),
		s.Height(30),
		s.Padding(0, 8),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Radius(7),
		s.Cursor(s.CursorPointer),
		s.TextColor(colText),
		s.Hover(s.Background(colAccentSoft), s.TextColor(colAccent)),
	)

	stPrimaryBtn = s.Of(
		s.Height(30),
		s.Padding(0, 12),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(8),
		s.Background(colAccent),
		s.TextColor(colAccentText),
		s.FontSize(12.5),
		s.FontWeight(s.Semibold),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Opacity(0.92)),
		s.Pressed(s.Opacity(0.84)),
		s.Disabled(s.Opacity(0.55)),
	)

	stSecondaryBtn = s.Of(
		s.Height(30),
		s.Padding(0, 11),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(8),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorderStrong),
		s.TextColor(colText),
		s.FontSize(12.5),
		s.FontWeight(s.Medium),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurface2)),
		s.Pressed(s.Background(colSurfaceHover)),
		s.Disabled(s.Opacity(0.55)),
	)

	stDrawerBackdrop = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Direction(s.Horizontal),
		s.Justify(s.End),
		s.Align(s.Stretch),
		s.Background(s.RGBA(15, 23, 42, 0.14)),
	)

	stDrawerPanel = s.Of(
		s.Width(342),
		s.Height(s.Fill),
		s.Background(colSurface),
		s.BorderWidth(0, 0, 0, 1),
		s.BorderColor(colBorder),
		s.Shadow(s.BoxShadow{X: -12, Blur: 32, Color: colShadowMd}),
		ui.Animate(&ui.Transition{Pose: true, Opacity: true, Animation: ui.Animation{Duration: 150 * time.Millisecond}}),
		s.Enter(s.X(28), s.Opacity(0)),
		s.Exit(s.X(28), s.Opacity(0)),
	)

	stModalBackdrop = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(colBackdrop),
	)

	stModalPanel = s.Of(
		s.Width(420),
		s.Padding(0),
		s.Gap(0),
		s.Radius(13),
		s.Overflow(s.Clip),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorderStrong),
		s.Shadow(s.BoxShadow{Y: 20, Blur: 54, Color: colShadowLg}),
		ui.Animate(&ui.Transition{Pose: true, Opacity: true, Animation: ui.Animation{Duration: 130 * time.Millisecond}}),
		s.Enter(s.Y(-8), s.Scale(0.98), s.Opacity(0)),
		s.Exit(s.Y(-6), s.Scale(0.98), s.Opacity(0)),
	)

	stCmdBackdrop = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Padding(86, 16, 16, 16),
		s.Background(colBackdrop),
	)

	stCmdPanel = s.Of(
		s.Width(610),
		s.MaxHeight(470),
		s.Radius(14),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorderStrong),
		s.Shadow(s.BoxShadow{Y: 24, Blur: 64, Color: colShadowLg}),
		ui.Animate(&ui.Transition{Pose: true, Opacity: true, Animation: ui.Animation{Duration: 130 * time.Millisecond}}),
		s.Enter(s.Y(-10), s.Scale(0.98), s.Opacity(0)),
		s.Exit(s.Y(-6), s.Scale(0.98), s.Opacity(0)),
	)
)
