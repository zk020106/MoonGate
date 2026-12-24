//go:build windows

package bastion

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	modKernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snapshot = modKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW          = modKernel32.NewProc("Process32FirstW")
	procProcess32NextW           = modKernel32.NewProc("Process32NextW")
	procQueryFullProcessImageW   = modKernel32.NewProc("QueryFullProcessImageNameW")
)

const (
	th32csSnapProcess              = 0x00000002
	processQueryLimitedInformation = 0x1000
	processTerminate               = 0x0001
	processSynchronize             = 0x00100000
)

type processEntry32W struct {
	Size              uint32
	CntUsage          uint32
	ProcessID         uint32
	DefaultHeapID     uintptr
	ModuleID          uint32
	CntThreads        uint32
	ParentProcessID   uint32
	PriClassBase      int32
	Flags             uint32
	ExeFile           [260]uint16
}

// stopForeignTunnelInstances terminates any running tunnel.exe process whose executable
// is NOT inside hostDir. Because Venustech tunnel.exe enforces a global single instance
// via Local\CYBER_IPC_INFO and launches PUTTY from its own directory, a stale tunnel.exe
// from OPClient or another directory would otherwise hijack our launches.
func stopForeignTunnelInstances(hostDir string) {
	wantExe := strings.ToLower(filepath.Clean(filepath.Join(hostDir, "tunnel.exe")))

	snap, _, _ := procCreateToolhelp32Snapshot.Call(th32csSnapProcess, 0)
	if snap == uintptr(syscall.InvalidHandle) || snap == 0 {
		return
	}
	defer syscall.CloseHandle(syscall.Handle(snap))

	var entry processEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))
	ret, _, _ := procProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&entry)))
	for ret != 0 {
		exeName := syscall.UTF16ToString(entry.ExeFile[:])
		if strings.EqualFold(exeName, "tunnel.exe") {
			handle, err := syscall.OpenProcess(processQueryLimitedInformation|processTerminate|processSynchronize, false, entry.ProcessID)
			if err == nil {
				procPath := queryProcessImagePath(handle)
				if procPath == "" || strings.ToLower(filepath.Clean(procPath)) != wantExe {
					_ = syscall.TerminateProcess(handle, 0)
					_, _ = syscall.WaitForSingleObject(handle, 1500)
				}
				_ = syscall.CloseHandle(handle)
			}
		}
		entry.Size = uint32(unsafe.Sizeof(entry))
		ret, _, _ = procProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&entry)))
	}
}

func queryProcessImagePath(handle syscall.Handle) string {
	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	r, _, _ := procQueryFullProcessImageW.Call(
		uintptr(handle),
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if r == 0 || size == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:size])
}
