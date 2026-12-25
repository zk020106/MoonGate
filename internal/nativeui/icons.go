package nativeui

import (
	"fmt"
	"strings"
	"sync"

	"bastion-ui/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func parseStrokeIcon(inner string) *ui.SVG {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.85" stroke-linecap="round" stroke-linejoin="round">` + inner + `</svg>`
	return ui.MustParseSVG([]byte(src))
}

func parseFillIcon(inner string) *ui.SVG {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor">` + inner + `</svg>`
	return ui.MustParseSVG([]byte(src))
}

// Brand logo SVG (matches resources/icon.png).
var svgAppLogo = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64" fill="none">
  <defs>
    <linearGradient id="g1" x1="6" y1="4" x2="58" y2="60" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#3B82F6"/>
      <stop offset="55%" stop-color="#2563EB"/>
      <stop offset="100%" stop-color="#1D4ED8"/>
    </linearGradient>
  </defs>
  <rect x="2" y="2" width="60" height="60" rx="15" fill="url(#g1)"/>
  <path d="M32 12L49 18.5V31.5C49 42.2 41.6 50.6 32 54C22.4 50.6 15 42.2 15 31.5V18.5L32 12Z" fill="#FFFFFF" fill-opacity="0.14" stroke="#FFFFFF" stroke-opacity="0.78" stroke-width="2.2" stroke-linejoin="round"/>
  <path d="M23.5 28L29.5 33L23.5 38" stroke="#FFFFFF" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round"/>
  <path d="M33 38H41" stroke="#93C5FD" stroke-width="3.2" stroke-linecap="round"/>
</svg>`))

// Monochrome UI chrome icons (rendered via ui.Icon, tinted by TextColor).
var (
	icSearch      = parseStrokeIcon(`<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>`)
	icRefresh     = parseStrokeIcon(`<path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v6h-6"/>`)
	icTable       = parseStrokeIcon(`<path d="M3 6h18"/><path d="M3 12h18"/><path d="M3 18h18"/>`)
	icGrid        = parseStrokeIcon(`<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>`)
	icBolt        = parseStrokeIcon(`<path d="M13 2 4 14h7l-1 8 9-12h-7l1-8z"/>`)
	icChevronDown = parseStrokeIcon(`<path d="m6 9 6 6 6-6"/>`)
	icStar        = parseStrokeIcon(`<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>`)
	icStarFill    = parseFillIcon(`<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>`)
	icCopy        = parseStrokeIcon(`<rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>`)
	icPlus        = parseStrokeIcon(`<path d="M12 5v14"/><path d="M5 12h14"/>`)
	icLayers      = parseStrokeIcon(`<polygon points="12 2 2 7 12 12 22 7 12 2"/><polyline points="2 12 12 17 22 12"/><polyline points="2 17 12 22 22 17"/>`)
	icClock       = parseStrokeIcon(`<circle cx="12" cy="12" r="9"/><polyline points="12 7 12 12 15 14"/>`)
	icFolder      = parseStrokeIcon(`<path d="M3 6a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/>`)
	icWrench      = parseStrokeIcon(`<path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76Z"/>`)
	icServer      = parseStrokeIcon(`<rect x="2" y="3" width="20" height="8" rx="2"/><rect x="2" y="13" width="20" height="8" rx="2"/><line x1="6" y1="7" x2="6.01" y2="7"/><line x1="6" y1="17" x2="6.01" y2="17"/>`)
	icSun         = parseStrokeIcon(`<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>`)
	icMoon        = parseStrokeIcon(`<path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z"/>`)
	icMonitor     = parseStrokeIcon(`<rect x="2" y="3" width="20" height="14" rx="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/>`)
	icX           = parseStrokeIcon(`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)
	icEdit        = parseStrokeIcon(`<path d="M17 3a2.83 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/>`)
	icTrash       = parseStrokeIcon(`<polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/>`)
	icFolderOpen  = parseStrokeIcon(`<path d="m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2"/>`)
	icScan        = parseStrokeIcon(`<path d="M3 7V5a2 2 0 0 1 2-2h2"/><path d="M17 3h2a2 2 0 0 1 2 2v2"/><path d="M21 17v2a2 2 0 0 1-2 2h-2"/><path d="M7 21H5a2 2 0 0 1-2-2v-2"/><circle cx="12" cy="12" r="3"/>`)
	icPlay        = parseFillIcon(`<polygon points="6 4 20 12 6 20 6 4"/>`)
	icPlug        = parseStrokeIcon(`<path d="M12 22v-5"/><path d="M9 8V2"/><path d="M15 8V2"/><path d="M18 8v5a6 6 0 0 1-12 0V8Z"/>`)
	icGlobe       = parseStrokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M3 12h18"/><path d="M12 3a14 14 0 0 1 0 18 14 14 0 0 1 0-18Z"/>`)
	icUser        = parseStrokeIcon(`<path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>`)
	icLock        = parseStrokeIcon(`<rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/>`)
	icArrowRight  = parseStrokeIcon(`<path d="M5 12h14"/><path d="m13 6 6 6-6 6"/>`)
	icEye         = parseStrokeIcon(`<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7Z"/><circle cx="12" cy="12" r="3"/>`)
	icEyeOff      = parseStrokeIcon(`<path d="M9.88 9.88a3 3 0 1 0 4.24 4.24"/><path d="M10.73 5.08A10.43 10.43 0 0 1 12 5c6.5 0 10 7 10 7a13.16 13.16 0 0 1-1.67 2.68"/><path d="M6.61 6.61A13.526 13.526 0 0 0 2 12s3.5 7 10 7a9.74 9.74 0 0 0 5.39-1.61"/><line x1="2" y1="2" x2="22" y2="22"/>`)
	icCheck       = parseStrokeIcon(`<polyline points="20 6 9 17 4 12"/>`)
	icActivity    = parseStrokeIcon(`<polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>`)
	icSettings    = parseStrokeIcon(`<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z"/>`)
	icPalette     = parseStrokeIcon(`<circle cx="13.5" cy="6.5" r=".5" fill="currentColor"/><circle cx="17.5" cy="10.5" r=".5" fill="currentColor"/><circle cx="8.5" cy="7.5" r=".5" fill="currentColor"/><circle cx="6.5" cy="12.5" r=".5" fill="currentColor"/><path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.926 0 1.648-.746 1.648-1.688 0-.437-.18-.835-.437-1.125-.29-.289-.438-.652-.438-1.125a1.64 1.64 0 0 1 1.668-1.668h1.996c3.051 0 5.555-2.503 5.555-5.554C21.965 6.012 17.461 2 12 2Z"/>`)
	icKeyboard    = parseStrokeIcon(`<rect x="2" y="4" width="20" height="16" rx="2"/><path d="M6 8h.01"/><path d="M10 8h.01"/><path d="M14 8h.01"/><path d="M18 8h.01"/><path d="M8 12h.01"/><path d="M12 12h.01"/><path d="M16 12h.01"/><path d="M7 16h10"/>`)
	icShield      = parseStrokeIcon(`<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z"/>`)
	icDownload    = parseStrokeIcon(`<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/>`)
	icUpload      = parseStrokeIcon(`<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/>`)
	icRotateCcw   = parseStrokeIcon(`<path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5"/>`)
	icInfo        = parseStrokeIcon(`<circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/>`)
	icSliders     = parseStrokeIcon(`<line x1="4" y1="21" x2="4" y2="14"/><line x1="4" y1="10" x2="4" y2="3"/><line x1="12" y1="21" x2="12" y2="12"/><line x1="12" y1="8" x2="12" y2="3"/><line x1="20" y1="21" x2="20" y2="16"/><line x1="20" y1="12" x2="20" y2="3"/><line x1="1" y1="14" x2="7" y2="14"/><line x1="9" y1="8" x2="15" y2="8"/><line x1="17" y1="16" x2="23" y2="16"/>`)
	icCheckSquare = parseStrokeIcon(`<polyline points="9 11 12 14 22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>`)
	icStop        = parseFillIcon(`<rect x="6" y="6" width="12" height="12" rx="2"/>`)

	// Protocol / host role glyphs
	icTerminal = parseStrokeIcon(`<polyline points="4 17 10 11 4 5"/><line x1="12" y1="19" x2="20" y2="19"/>`)
	icDatabase = parseStrokeIcon(`<ellipse cx="12" cy="5.5" rx="8" ry="3"/><path d="M4 5.5v13c0 1.66 3.58 3 8 3s8-1.34 8-3v-13"/><path d="M4 12c0 1.66 3.58 3 8 3s8-1.34 8-3"/>`)
	icTransfer = parseStrokeIcon(`<path d="M7 10h14l-4-4"/><path d="M17 14H3l4 4"/>`)
	icWindows  = parseFillIcon(`<path d="M3 5.5 11 4.4V11.5H3V5.5ZM12.5 4.2 21 3V11.5H12.5V4.2ZM3 13H11V20L3 18.9V13ZM12.5 13H21V21.5L12.5 20.3V13Z"/>`)
)

func buildColoredToolSVG(id, bg1, bg2, inner string) *ui.SVG {
	src := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 32 32" fill="none">
		<defs><linearGradient id="g-%s" x1="0" y1="0" x2="32" y2="32" gradientUnits="userSpaceOnUse"><stop stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs>
		<rect x="1" y="1" width="30" height="30" rx="7.5" fill="url(#g-%s)"/>%s</svg>`, id, bg1, bg2, id, inner)
	return ui.MustParseSVG([]byte(src))
}

var fallbackToolSVGs = map[string]*ui.SVG{
	"netcatty":     buildColoredToolSVG("nc", "#10B981", "#059669", `<path d="M9 12L14 16L9 20" stroke="#fff" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/><path d="M16.5 20H23" stroke="#D1FAE5" stroke-width="2.4" stroke-linecap="round"/>`),
	"netcatty-uri": buildColoredToolSVG("ncu", "#0EA5E9", "#0284C7", `<circle cx="16" cy="16" r="7.5" stroke="#fff" stroke-width="2"/><path d="M8.8 16H23.2M16 8.5C18.2 10.8 19.3 13.3 19.3 16C19.3 18.7 18.2 21.2 16 23.5C13.8 21.2 12.7 18.7 12.7 16C12.7 13.3 13.8 10.8 16 8.5Z" stroke="#E0F2FE" stroke-width="1.6"/>`),
	"xshell":       buildColoredToolSVG("xsh", "#334155", "#0F172A", `<path d="M10.5 10.5L21.5 21.5M21.5 10.5L10.5 21.5" stroke="#38BDF8" stroke-width="2.8" stroke-linecap="round"/>`),
	"securecrt":    buildColoredToolSVG("crt", "#2563EB", "#1E40AF", `<rect x="7.5" y="9" width="17" height="14" rx="2.5" stroke="#fff" stroke-width="2"/><path d="M11 14L14 16.5L11 19" stroke="#93C5FD" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M16.5 19H21" stroke="#fff" stroke-width="2" stroke-linecap="round"/>`),
	"putty":        buildColoredToolSVG("pty", "#F59E0B", "#D97706", `<rect x="7" y="8.5" width="11" height="8.5" rx="1.8" fill="#FEF3C7"/><rect x="14" y="15" width="11" height="8.5" rx="1.8" fill="#fff" stroke="#B45309" stroke-width="1.2"/>`),
	"dbx":          buildColoredToolSVG("dbx", "#6366F1", "#4338CA", `<ellipse cx="16" cy="10.5" rx="7.5" ry="3" fill="#E0E7FF"/><path d="M8.5 10.5V21.5C8.5 23.16 11.86 24.5 16 24.5C20.14 24.5 23.5 23.16 23.5 21.5V10.5" stroke="#fff" stroke-width="2"/><path d="M8.5 16C8.5 17.66 11.86 19 16 19C20.14 19 23.5 17.66 23.5 16" stroke="#C7D2FE" stroke-width="1.8"/>`),
	"navicat":      buildColoredToolSVG("nav", "#22C55E", "#15803D", `<ellipse cx="16" cy="11" rx="7" ry="2.8" stroke="#fff" stroke-width="2"/><path d="M9 11V21C9 22.55 12.13 23.8 16 23.8C19.87 23.8 23 22.55 23 21V11" stroke="#fff" stroke-width="2"/><path d="M9 16C9 17.55 12.13 18.8 16 18.8C19.87 18.8 23 17.55 23 16" stroke="#BBF7D0" stroke-width="1.8"/>`),
	"mysql":        buildColoredToolSVG("mys", "#0284C7", "#0369A1", `<ellipse cx="16" cy="11" rx="7" ry="2.7" stroke="#fff" stroke-width="2"/><path d="M9 11V21C9 22.5 12.1 23.7 16 23.7C19.9 23.7 23 22.5 23 21V11" stroke="#fff" stroke-width="2"/><circle cx="21" cy="21" r="3" fill="#F59E0B"/>`),
	"plsqldev":     buildColoredToolSVG("pls", "#EF4444", "#B91C1C", `<ellipse cx="16" cy="16" rx="8" ry="4.8" stroke="#fff" stroke-width="2.4"/>`),
	"pgadmin3":     buildColoredToolSVG("pga", "#3B82F6", "#1D4ED8", `<circle cx="16" cy="14.5" r="5.5" stroke="#fff" stroke-width="2"/><path d="M12 22.5C13.2 20.8 14.5 20 16 20C17.5 20 18.8 20.8 20 22.5" stroke="#DBEAFE" stroke-width="2" stroke-linecap="round"/>`),
	"ssms":         buildColoredToolSVG("ssm", "#EA580C", "#C2410C", `<rect x="8.5" y="9" width="15" height="4.2" rx="1.5" fill="#fff"/><rect x="8.5" y="14.4" width="15" height="4.2" rx="1.5" fill="#FFEDD5"/><rect x="8.5" y="19.8" width="15" height="4.2" rx="1.5" fill="#FDBA74"/>`),
	"dbvis":        buildColoredToolSVG("dbv", "#8B5CF6", "#6D28D9", `<path d="M9 11.5L16 8L23 11.5V20.5L16 24L9 20.5V11.5Z" stroke="#fff" stroke-width="2" stroke-linejoin="round"/><path d="M16 15V24M9 11.5L16 15L23 11.5" stroke="#DDD6FE" stroke-width="1.8"/>`),
	"winscp":       buildColoredToolSVG("wsc", "#0D9488", "#0F766E", `<path d="M9 13H23M19 9L23 13L19 17" stroke="#fff" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"/><path d="M23 19.5H9M13 15.5L9 19.5L13 23.5" stroke="#CCFBF1" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"/>`),
	"motty":        buildColoredToolSVG("mot", "#0D9488", "#0F766E", `<path d="M9 12L14 16L9 20" stroke="#fff" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/><path d="M16.5 20H23" stroke="#CCFBF1" stroke-width="2.4" stroke-linecap="round"/>`),
	"motty-sftp":   buildColoredToolSVG("msf", "#0D9488", "#0F766E", `<path d="M9 13H23M19 9L23 13L19 17" stroke="#fff" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"/><path d="M23 19.5H9M13 15.5L9 19.5L13 23.5" stroke="#CCFBF1" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"/>`),
	"filezilla":    buildColoredToolSVG("fzl", "#DC2626", "#991B1B", `<path d="M10 10H21L13.5 18.5H21.5M12.5 10L10.5 22" stroke="#fff" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round"/>`),
	"mstsc":        buildColoredToolSVG("mst", "#0284C7", "#2563EB", `<rect x="7" y="8.5" width="18" height="12.5" rx="2" stroke="#fff" stroke-width="2"/><path d="M12.5 24H19.5M16 21V24" stroke="#BAE6FD" stroke-width="2" stroke-linecap="round"/>`),
	"default":      buildColoredToolSVG("def", "#64748B", "#475569", `<rect x="9" y="9" width="14" height="14" rx="3" stroke="#fff" stroke-width="2"/>`),
}

// GPU bitmap cache keyed by lowercase exe path.
var (
	bitmapCacheMu sync.RWMutex
	bitmapCache   = map[string]*ui.Bitmap{}
)

// toolIconSource returns the native Windows .exe GPU bitmap when available,
// falling back to a crisp colored brand SVG.
func toolIconSource(tool *bastion.LocalToolConfig) ui.ImageSource {
	if tool == nil {
		return fallbackToolSVGs["default"]
	}
	p := strings.TrimSpace(tool.Path)
	if p != "" {
		k := strings.ToLower(p)
		bitmapCacheMu.RLock()
		bmp, cached := bitmapCache[k]
		bitmapCacheMu.RUnlock()
		if !cached {
			if pngBytes := bastion.ExtractExeIconPNG(p); len(pngBytes) > 0 {
				if decoded, err := ui.DecodeBitmap(pngBytes); err == nil {
					bmp = decoded
				}
			}
			bitmapCacheMu.Lock()
			bitmapCache[k] = bmp
			bitmapCacheMu.Unlock()
		}
		if bmp != nil {
			return bmp
		}
	}
	if svg, ok := fallbackToolSVGs[tool.Key]; ok {
		return svg
	}
	return fallbackToolSVGs["default"]
}

func renderToolIcon(tool *bastion.LocalToolConfig, size float32) {
	st := s.Of(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(4))
	switch src := toolIconSource(tool).(type) {
	case *ui.Bitmap:
		ui.Image(src).Fit(ui.Contain).Style(st)
	case *ui.SVG:
		ui.Image(src).Fit(ui.Contain).Style(st)
	}
}

func renderIcon(svg *ui.SVG, size float32, color s.Color) {
	st := s.Of(s.Width(size), s.Height(size), s.NoShrink(true))
	if color != (s.Color{}) {
		st = s.Of(st, s.TextColor(color))
	}
	ui.Icon(svg).Style(st)
}

// protocolVisual returns display label, category group, icon, foreground color, and tint background.
type protocolVisual struct {
	Label string
	Group string // "ssh" | "db" | "rdp" | "all"
	Icon  *ui.SVG
	FG    s.Color
	BG    s.Color
}

func getProtocolVisual(serviceType int) protocolVisual {
	switch serviceType {
	case 16:
		return protocolVisual{"SSH", "ssh", icTerminal, colSSH, colSSHBg}
	case 2:
		return protocolVisual{"TELNET", "ssh", icTerminal, colSSH, colSSHBg}
	case 10:
		return protocolVisual{"RLOGIN", "ssh", icTerminal, colSSH, colSSHBg}
	case 1:
		return protocolVisual{"FTP", "ssh", icTransfer, colSSH, colSSHBg}
	case 8:
		return protocolVisual{"MYSQL", "db", icDatabase, colDB, colDBBg}
	case 4:
		return protocolVisual{"ORACLE", "db", icDatabase, colDB, colDBBg}
	case 3:
		return protocolVisual{"MSSQL", "db", icDatabase, colDB, colDBBg}
	case 25:
		return protocolVisual{"PGSQL", "db", icDatabase, colDB, colDBBg}
	case 7:
		return protocolVisual{"DB2", "db", icDatabase, colDB, colDBBg}
	case 5:
		return protocolVisual{"SYBASE", "db", icDatabase, colDB, colDBBg}
	case 6:
		return protocolVisual{"INFORMIX", "db", icDatabase, colDB, colDBBg}
	case 14:
		return protocolVisual{"TD", "db", icDatabase, colDB, colDBBg}
	case 15:
		return protocolVisual{"RDP", "rdp", icMonitor, colRDP, colRDPBg}
	case 17:
		return protocolVisual{"VNC", "rdp", icMonitor, colRDP, colRDPBg}
	case 9:
		return protocolVisual{"HTTP", "all", icGlobe, colWeb, colWebBg}
	default:
		return protocolVisual{fmt.Sprintf("T%d", serviceType), "all", icServer, colTextMuted, colSurface2}
	}
}

func compactServiceLabel(svc bastion.ServiceBrief) string {
	pv := getProtocolVisual(svc.ServiceType)
	raw := strings.TrimSpace(svc.ServiceName)
	if raw == "" || strings.EqualFold(raw, pv.Label) {
		return pv.Label
	}
	return raw
}

func renderHostRoleBadge(r bastion.ResourceItem, large bool) {
	var hasRdp, hasDb, hasSsh, hasWeb bool
	for _, sv := range r.Services {
		switch sv.ServiceType {
		case 15, 17:
			hasRdp = true
		case 8, 4, 3, 25, 7, 5, 6, 14:
			hasDb = true
		case 16, 2, 10:
			hasSsh = true
		case 9:
			hasWeb = true
		}
	}

	var glyph *ui.SVG
	var fg, bg s.Color
	switch {
	case hasRdp:
		glyph, fg, bg = icWindows, colRDP, colRDPBg
	case hasDb && !hasSsh:
		glyph, fg, bg = icDatabase, colDB, colDBBg
	case hasDb && hasSsh:
		glyph, fg, bg = icServer, colMix, colMixBg
	case hasSsh:
		glyph, fg, bg = icTerminal, colSSH, colSSHBg
	case hasWeb:
		glyph, fg, bg = icGlobe, colWeb, colWebBg
	default:
		glyph, fg, bg = icServer, colTextMuted, colSurface2
	}

	boxSize := float32(24)
	icSize := float32(13)
	radius := float32(6)
	if large {
		boxSize = 36
		icSize = 17
		radius = 9
	}

	ui.Box().Style(
		s.Width(boxSize),
		s.Height(boxSize),
		s.NoShrink(true),
		s.Radius(radius),
		s.Background(bg),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		renderIcon(glyph, icSize, fg)
	})
}
