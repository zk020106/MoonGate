//go:build !windows

package bastion

func AvailableUIFonts() []string {
	return []string{"", "Inter", "PingFang SC", "Noto Sans SC", "Segoe UI"}
}

func AvailableMonoFonts() []string {
	return []string{"Cascadia Code", "JetBrains Mono", "Fira Code", "Consolas", "monospace"}
}
