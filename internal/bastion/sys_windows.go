//go:build windows

package bastion

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

var procShellExecuteW = modShell32.NewProc("ShellExecuteW")

// readRegistryDefaultValue reads the default (unnamed) string value of a Windows registry key
// directly via the Win32 registry API — zero reg.exe subprocesses, zero flashing CMD windows.
func readRegistryDefaultValue(regKey string) string {
	var root registry.Key
	var subPath string
	switch {
	case strings.HasPrefix(regKey, `HKCU\`):
		root = registry.CURRENT_USER
		subPath = strings.TrimPrefix(regKey, `HKCU\`)
	case strings.HasPrefix(regKey, `HKCR\`):
		root = registry.CLASSES_ROOT
		subPath = strings.TrimPrefix(regKey, `HKCR\`)
	case strings.HasPrefix(regKey, `HKLM\`):
		root = registry.LOCAL_MACHINE
		subPath = strings.TrimPrefix(regKey, `HKLM\`)
	default:
		return ""
	}

	k, err := registry.OpenKey(root, subPath, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()

	val, valType, err := k.GetStringValue("")
	if err != nil {
		return ""
	}
	if valType == registry.EXPAND_SZ {
		if expanded, err := registry.ExpandString(val); err == nil {
			val = expanded
		}
	}
	return strings.TrimSpace(val)
}

func explorerExePath() string {
	if sysRoot := strings.TrimSpace(os.Getenv("SystemRoot")); sysRoot != "" {
		cand := filepath.Join(sysRoot, "explorer.exe")
		if fileExists(cand) {
			return cand
		}
	}
	return "explorer.exe"
}

// OpenDirectory opens dir in Windows Explorer without ShellExecuteW's folder "open" error 5
// and without requiring elevated privileges.
func OpenDirectory(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	return exec.Command(explorerExePath(), abs).Start()
}

// RevealFile opens Windows Explorer with the given file highlighted.
func RevealFile(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	return exec.Command(explorerExePath(), "/select,"+abs).Start()
}

// OpenURL opens an http(s) URL in the default browser via ShellExecuteW, falling back
// to hidden rundll32 url.dll if ShellExecuteW fails.
func OpenURL(rawURL string) error {
	if err := shellExecuteOpen(rawURL, ""); err == nil {
		return nil
	}
	return openShellURI(rawURL)
}

// launchExecutableShell runs an executable via ShellExecuteW so UAC-manifested installers
// prompt cleanly instead of failing with ERROR_ELEVATION_REQUIRED (740).
func launchExecutableShell(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	if err := shellExecuteOpen(abs, filepath.Dir(abs)); err == nil {
		return nil
	}
	cmd := exec.Command(abs)
	cmd.Dir = filepath.Dir(abs)
	return cmd.Start()
}

func shellExecuteOpen(target, dir string) error {
	verbPtr, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	targetPtr, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	var dirPtr uintptr
	if dir != "" {
		if p, err := syscall.UTF16PtrFromString(dir); err == nil {
			dirPtr = uintptr(unsafe.Pointer(p))
		}
	}
	const swShowNormal = 1
	r, _, _ := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(targetPtr)),
		0,
		dirPtr,
		swShowNormal,
	)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW failed (code %d)", r)
	}
	return nil
}

func setNoConsoleWindow(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
