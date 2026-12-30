package bastion

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Launcher manages per-host runtime binaries (tunnel.exe, app.exe, putty-orig.exe)
// plus our self-hosted bridge shim (putty.exe & moongate-bridge.exe), and rewrites
// tunnel.exe's AES-128-CBC XML payload to use 100% local tool paths.
type Launcher struct {
	mu       sync.Mutex
	cacheDir string
}

func NewLauncher(cacheDir string) *Launcher {
	return &Launcher{cacheDir: cacheDir}
}

func (l *Launcher) CacheDir() string {
	return l.cacheDir
}

func (l *Launcher) RuntimeDir() string {
	return filepath.Join(l.cacheDir, "runtime")
}

func (l *Launcher) HostRuntimeDir(client *Client) string {
	return filepath.Join(l.cacheDir, "runtime", sanitizeHost(client.Host()))
}

// ClearRuntimeCache removes cached per-host tunnel runtime directories so the next connection
// fetches a fresh runapp.jar and re-syncs bridge shims.
func (l *Launcher) ClearRuntimeCache() (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Terminate any stale tunnel.exe processes before removing cached runtime directories.
	stopForeignTunnelInstances("")

	rtDir := l.RuntimeDir()
	entries, err := os.ReadDir(rtDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	removed := 0
	var firstErr error
	for _, e := range entries {
		p := filepath.Join(rtDir, e.Name())
		if err := os.RemoveAll(p); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		removed++
	}
	return removed, firstErr
}

func sanitizeHost(host string) string {
	r := strings.NewReplacer(":", "_", "/", "_", "\\", "_", " ", "_")
	s := r.Replace(host)
	if s == "" {
		return "default"
	}
	return s
}

// EnsureRuntime guarantees tunnel.exe, app.exe, putty-orig.exe, and our bridge shims exist for this host.
func (l *Launcher) EnsureRuntime(client *Client) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	hostDir := filepath.Join(l.cacheDir, "runtime", sanitizeHost(client.Host()))
	tunnelPath := filepath.Join(hostDir, "tunnel.exe")
	appPath := filepath.Join(hostDir, "app.exe")
	puttyOrigPath := filepath.Join(hostDir, "putty-orig.exe")

	if !fileExists(tunnelPath) || !fileExists(appPath) || !fileExists(puttyOrigPath) {
		if err := os.MkdirAll(hostDir, 0o755); err != nil {
			return "", fmt.Errorf("创建运行时目录失败: %w", err)
		}
		jarBytes, err := client.DownloadRunAppJar()
		if err != nil {
			return "", err
		}
		zr, err := zip.NewReader(bytes.NewReader(jarBytes), int64(len(jarBytes)))
		if err != nil {
			return "", fmt.Errorf("解析 runapp.jar 失败: %w", err)
		}
		for _, f := range zr.File {
			base := strings.ToLower(filepath.Base(f.Name))
			var dstName string
			switch base {
			case "tunnel.exe":
				dstName = "tunnel.exe"
			case "app.exe":
				dstName = "app.exe"
			case "putty.exe":
				dstName = "putty-orig.exe"
			default:
				continue
			}
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			dst := filepath.Join(hostDir, dstName)
			out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				rc.Close()
				return "", err
			}
			_, cpErr := io.Copy(out, rc)
			out.Close()
			rc.Close()
			if cpErr != nil {
				return "", cpErr
			}
		}
		if !fileExists(tunnelPath) {
			return "", fmt.Errorf("runapp.jar 中未找到 tunnel.exe")
		}
	}

	// Sync our own executable as putty.exe & moongate-bridge.exe so tunnel.exe can invoke our
	// Netcatty / DBX / PuTTY bridge with zero extra binaries.
	if selfExe, err := os.Executable(); err == nil && fileExists(selfExe) {
		_ = syncExecutable(selfExe, filepath.Join(hostDir, "putty.exe"))
		_ = syncExecutable(selfExe, filepath.Join(hostDir, "moongate-bridge.exe"))
	}

	return hostDir, nil
}

// syncExecutable hardlinks (or copies) src to dst when size/mtime differs.
func syncExecutable(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	if dstInfo, err := os.Stat(dst); err == nil {
		if os.SameFile(srcInfo, dstInfo) {
			return nil
		}
		if dstInfo.Size() == srcInfo.Size() && dstInfo.ModTime().Equal(srcInfo.ModTime()) {
			return nil
		}
		_ = os.Remove(dst)
	}
	// Try NTFS hardlink first (0 extra disk space, instant).
	if err := os.Link(src, dst); err == nil {
		return nil
	}
	// Fallback to copy (e.g. if executable is on a different drive than AppData).
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	_ = os.Chtimes(dst, srcInfo.ModTime(), srcInfo.ModTime())
	return nil
}

// LaunchAppProxy launches an app-proxy published tool via app.exe.
func (l *Launcher) LaunchAppProxy(client *Client, parameter string) (string, error) {
	hostDir, err := l.EnsureRuntime(client)
	if err != nil {
		return "", err
	}
	return l.spawnWithTempFile(hostDir, "app.exe", []byte(parameter))
}

// LaunchLocalTool decrypts the bastion parameter JSON/XML, rewrites worktool.toolname/toolpath/toolverify
// to use the pure-local tool (or Netcatty / DBX native protocol bridge), re-encrypts, and runs tunnel.exe.
func (l *Launcher) LaunchLocalTool(client *Client, hexParam string, tool LocalToolConfig, meta BridgeJob) (string, error) {
	hostDir, err := l.EnsureRuntime(client)
	if err != nil {
		return "", err
	}

	rawKey, payload, err := DecryptTunnelParam(hexParam)
	if err != nil {
		return "", fmt.Errorf("解密 tunnel 参数失败: %w", err)
	}

	if meta.ServerName == "" {
		meta.ServerName = ExtractTunnelResName(payload)
	}

	overrideName := tool.TunnelName
	overridePath := strings.TrimSpace(tool.Path)

	switch tool.Mode {
	case "bridge-netcatty":
		meta.Kind = "netcatty"
		meta.TargetExe = overridePath
		if err := EnqueueBridgeJob(hostDir, meta); err != nil {
			return "", err
		}
		overrideName = "PUTTY"
		overridePath = filepath.Join(hostDir, "putty.exe")

	case "bridge-netcatty-uri":
		meta.Kind = "netcatty-uri"
		meta.TargetExe = overridePath
		if err := EnqueueBridgeJob(hostDir, meta); err != nil {
			return "", err
		}
		overrideName = "PUTTY"
		overridePath = filepath.Join(hostDir, "putty.exe")

	case "bridge-motty":
		meta.Kind = "motty"
		meta.TargetExe = overridePath
		if err := EnqueueBridgeJob(hostDir, meta); err != nil {
			return "", err
		}
		overrideName = "PUTTY"
		overridePath = filepath.Join(hostDir, "putty.exe")

	case "bridge-motty-sftp":
		meta.Kind = "motty-sftp"
		meta.TargetExe = overridePath
		if err := EnqueueBridgeJob(hostDir, meta); err != nil {
			return "", err
		}
		if meta.ServiceType == 1 {
			overrideName = "FILEZILLA"
			overridePath = filepath.Join(hostDir, "moongate-bridge.exe")
		} else {
			overrideName = "PUTTY"
			overridePath = filepath.Join(hostDir, "putty.exe")
		}

	case "bridge-putty":
		meta.Kind = "putty"
		meta.TargetExe = filepath.Join(hostDir, "putty-orig.exe")
		if err := EnqueueBridgeJob(hostDir, meta); err != nil {
			return "", err
		}
		overrideName = "PUTTY"
		overridePath = filepath.Join(hostDir, "putty.exe")

	case "bridge-ssh-server":
		meta.Kind = "ssh-bridge"
		if err := EnqueueBridgeJob(hostDir, meta); err != nil {
			return "", err
		}
		overrideName = "PUTTY"
		overridePath = filepath.Join(hostDir, "putty.exe")

	case "bridge-dbx":
		meta.Kind = "dbx"
		meta.TargetExe = overridePath
		if meta.DBType == "" {
			meta.DBType = DBXTypeForServiceType(meta.ServiceType)
		}
		if err := EnqueueBridgeJob(hostDir, meta); err != nil {
			return "", err
		}
		overrideName = TunnelNameForDBXBridge(meta.ServiceType)
		overridePath = filepath.Join(hostDir, "moongate-bridge.exe")

	default: // "tunnel" — direct local tool path (Xshell, SecureCRT, Navicat, WinSCP, Motty, MySQL, mstsc, etc.)
		if !tool.Builtin && overridePath == "" {
			return "", fmt.Errorf("工具「%s」尚未配置本机路径，请先在「本地工具」页面配置", tool.Name)
		}
	}

	rewrittenPayload, err := RewriteTunnelPayload(payload, overrideName, overridePath)
	if err != nil {
		return "", fmt.Errorf("改写本地工具参数失败: %w", err)
	}
	fileBytes, err := EncryptTunnelFileBytes(rawKey, rewrittenPayload)
	if err != nil {
		return "", fmt.Errorf("重新加密 tunnel 参数失败: %w", err)
	}

	// Ensure no stale tunnel.exe from OPClient or another directory hijacks Local\CYBER_IPC_INFO.
	stopForeignTunnelInstances(hostDir)

	return l.spawnWithTempFile(hostDir, "tunnel.exe", fileBytes)
}

func (l *Launcher) spawnWithTempFile(hostDir, exeName string, content []byte) (string, error) {
	tmp, err := os.CreateTemp("", "vbh*.tmp")
	if err != nil {
		return "", fmt.Errorf("创建临时参数文件失败: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return "", err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return "", err
	}

	exePath := filepath.Join(hostDir, exeName)
	cmd := exec.Command(exePath, "-f", tmpPath)
	cmd.Dir = hostDir
	if err := cmd.Start(); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("启动 %s 失败: %w", exeName, err)
	}
	go func() {
		_ = cmd.Wait()
		// Grace period in case tunnel.exe forwarded tmpPath over IPC to the primary instance.
		time.Sleep(15 * time.Second)
		_ = os.Remove(tmpPath)
	}()
	return exeName, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Size() > 0
}
