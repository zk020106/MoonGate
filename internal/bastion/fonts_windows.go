//go:build windows

package bastion

import (
	"slices"
	"strings"
	"sync"

	"golang.org/x/sys/windows/registry"
)

var (
	fontsOnce      sync.Once
	cachedAllFonts map[string]string // lower -> canonical display family
)

func loadInstalledFonts() map[string]string {
	fontsOnce.Do(func() {
		cachedAllFonts = map[string]string{}
		roots := []struct {
			root registry.Key
			path string
		}{
			{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`},
			{registry.CURRENT_USER, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`},
		}
		for _, r := range roots {
			k, err := registry.OpenKey(r.root, r.path, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			names, err := k.ReadValueNames(0)
			k.Close()
			if err != nil {
				continue
			}
			for _, raw := range names {
				fam := normalizeFontFamily(raw)
				if fam == "" {
					continue
				}
				low := strings.ToLower(fam)
				if _, exists := cachedAllFonts[low]; !exists {
					cachedAllFonts[low] = fam
				}
			}
		}
	})
	return cachedAllFonts
}

func normalizeFontFamily(regName string) string {
	s := strings.TrimSpace(regName)
	if idx := strings.Index(s, " ("); idx > 0 {
		s = s[:idx]
	}
	s = strings.TrimSpace(s)
	// Strip style suffixes so we present clean family names.
	suffixes := []string{
		" Bold Italic", " Semibold Italic", " SemiBold Italic", " Light Italic", " Medium Italic",
		" ExtraLight", " SemiLight", " Semibold", " SemiBold", " Bold", " Italic", " Regular", " Medium", " Light", " Thin", " Black", " Heavy",
		" Condensed", " Narrow", " Oblique",
	}
	for {
		trimmed := false
		for _, suf := range suffixes {
			if strings.HasSuffix(s, suf) && len(s) > len(suf)+1 {
				s = strings.TrimSpace(s[:len(s)-len(suf)])
				trimmed = true
			}
		}
		if !trimmed {
			break
		}
	}
	// Handle multi-family entries like "Microsoft YaHei & Microsoft YaHei UI"
	if strings.Contains(s, " & ") {
		parts := strings.Split(s, " & ")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if strings.HasSuffix(p, " UI") {
				return p
			}
		}
		return strings.TrimSpace(parts[0])
	}
	return s
}

func matchInstalledFonts(preferred []string) []string {
	installed := loadInstalledFonts()
	seen := map[string]bool{}
	var out []string
	for _, want := range preferred {
		low := strings.ToLower(want)
		if canon, ok := installed[low]; ok && !seen[low] {
			seen[low] = true
			out = append(out, canon)
			continue
		}
		// Partial prefix match (e.g., "JetBrains Mono" matching "JetBrains Mono NL" or registry variants)
		for k, canon := range installed {
			if strings.HasPrefix(k, low) && !seen[strings.ToLower(canon)] {
				seen[strings.ToLower(canon)] = true
				out = append(out, canon)
				break
			}
		}
	}
	return out
}

// AvailableUIFonts returns clean UI font choices installed on this machine ("" = system default).
func AvailableUIFonts() []string {
	curated := []string{
		"Microsoft YaHei UI",
		"Microsoft YaHei",
		"Segoe UI Variable",
		"Segoe UI",
		"PingFang SC",
		"HarmonyOS Sans SC",
		"MiSans",
		"Source Han Sans SC",
		"Noto Sans SC",
		"Alibaba PuHuiTi",
		"Sarasa UI SC",
		"Inter",
		"SimHei",
		"SimSun",
	}
	matched := matchInstalledFonts(curated)
	out := make([]string, 0, len(matched)+1)
	out = append(out, "") // system default
	for _, f := range matched {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

// AvailableMonoFonts returns monospace font families installed on this machine.
func AvailableMonoFonts() []string {
	curated := []string{
		"Cascadia Code",
		"Cascadia Mono",
		"JetBrains Mono",
		"Fira Code",
		"Maple Mono",
		"Sarasa Mono SC",
		"Source Code Pro",
		"MesloLGS NF",
		"Hack",
		"Consolas",
		"Courier New",
		"Lucida Console",
	}
	out := matchInstalledFonts(curated)
	if len(out) == 0 {
		return []string{"Cascadia Code", "Consolas", "Courier New"}
	}
	return out
}
