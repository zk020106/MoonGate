//go:build !windows

package bastion

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func readRegistryDefaultValue(string) string {
	return ""
}

// OpenDirectory opens dir in the OS file manager.
func OpenDirectory(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	bin := "xdg-open"
	if runtime.GOOS == "darwin" {
		bin = "open"
	}
	return exec.Command(bin, dir).Start()
}

// RevealFile reveals path in the OS file manager.
func RevealFile(path string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", "-R", path).Start()
	}
	return OpenDirectory(filepath.Dir(path))
}

// OpenURL opens an http(s) URL in the default browser.
func OpenURL(rawURL string) error {
	bin := "xdg-open"
	if runtime.GOOS == "darwin" {
		bin = "open"
	}
	return exec.Command(bin, rawURL).Start()
}

func launchExecutableShell(path string) error {
	cmd := exec.Command(path)
	cmd.Dir = filepath.Dir(path)
	return cmd.Start()
}

func setNoConsoleWindow(*exec.Cmd) {}
