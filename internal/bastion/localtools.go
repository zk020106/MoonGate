package bastion

import (
	"os"
	"path/filepath"
	"strings"
)

// LocalToolConfig defines a 100% local client tool shared across all bastion accounts.
type LocalToolConfig struct {
	Key          string `json:"key"`          // Unique local key: "netcatty", "netcatty-uri", "dbx", "xshell", "securecrt", "navicat", ...
	Name         string `json:"name"`         // Display name
	Category     string `json:"category"`     // "terminal" | "database" | "file" | "desktop"
	ServiceTypes []int  `json:"serviceTypes"` // Supported Venustech serviceType IDs
	Mode         string `json:"mode"`         // "tunnel" | "bridge-netcatty" | "bridge-netcatty-uri" | "bridge-dbx" | "bridge-putty"
	TunnelName   string `json:"tunnelName"`   // tunnel.exe <toolname> (e.g. XSHELL, SECURECRT, NAVICAT, MYSQL, MSTSC, PUTTY, WINSCP...)
	Path         string `json:"path"`         // Pure local executable path on this PC (empty for protocol-only / built-in)
	IconDataURL  string `json:"iconDataUrl"`  // Extracted 64x64 native Windows .exe icon as PNG data URL (empty if unavailable)
	Builtin      bool   `json:"builtin"`      // True if runnable even without configuring a custom .exe path
	Description  string `json:"description"`  // Short helper subtitle (internal/agent reference; UI stays minimal)
}

// DefaultLocalTools returns the built-in catalog of local tools with auto-detected paths on Windows.
func DefaultLocalTools() []LocalToolConfig {
	netcattyPath := detectFirstExisting(
		readRegistryCommandExe(`HKCU\Software\Classes\Netcatty.SSH\shell\open\command`),
		readRegistryCommandExe(`HKCR\Netcatty.SSH\shell\open\command`),
		expandLocalAppData(`Programs\Netcatty\Netcatty.exe`),
	)
	dbxPath := detectFirstExisting(
		readRegistryCommandExe(`HKCU\Software\Classes\dbx\shell\open\command`),
		readRegistryCommandExe(`HKCR\dbx\shell\open\command`),
		expandLocalAppData(`DBX\dbx.exe`),
	)
	navicatPath := detectFirstExisting(
		`C:\Program Files\Navicat\Navicat Premium 18\navicat.exe`,
		`C:\Program Files\PremiumSoft\Navicat Premium 18\navicat.exe`,
		`C:\Program Files\PremiumSoft\Navicat Premium 17\navicat.exe`,
		`C:\Program Files\PremiumSoft\Navicat Premium 16\navicat.exe`,
		readRegistryCommandExe(`HKCU\Software\Classes\navicat\shell\open\command`),
		readRegistryCommandExe(`HKCR\navicat\shell\open\command`),
	)
	mottyPath := detectFirstExisting(
		readRegistryCommandExeMatching(`HKCU\Software\Classes\dev.motty.app.md\shell\open\command`, "motty.exe"),
		readRegistryCommandExeMatching(`HKCU\Software\Classes\xshell\shell\open\command`, "motty.exe"),
		readRegistryCommandExeMatching(`HKCU\Software\Classes\xftp\shell\open\command`, "motty.exe"),
		readRegistryCommandExeMatching(`HKCU\Software\Classes\ssh\shell\open\command`, "motty.exe"),
		readRegistryCommandExeMatching(`HKCU\Software\Classes\sftp\shell\open\command`, "motty.exe"),
		expandLocalAppData(`Programs\Motty\motty.exe`),
	)
	secureCrtPath := detectFirstExisting(
		`C:\Program Files\VanDyke Software\SecureCRT\SecureCRT.exe`,
		`C:\Program Files\VanDyke Software\Clients\SecureCRT.exe`,
		`C:\Program Files (x86)\VanDyke Software\SecureCRT\SecureCRT.exe`,
	)
	xshellPath := detectFirstExisting(
		`C:\Program Files (x86)\NetSarang\Xshell 8\Xshell.exe`,
		`C:\Program Files (x86)\NetSarang\Xshell 7\Xshell.exe`,
		`C:\Program Files\NetSarang\Xshell 8\Xshell.exe`,
		`C:\Program Files\NetSarang\Xshell 7\Xshell.exe`,
	)
	winscpPath := detectFirstExisting(
		`C:\Program Files (x86)\WinSCP\WinSCP.exe`,
		`C:\Program Files\WinSCP\WinSCP.exe`,
		expandLocalAppData(`Programs\WinSCP\WinSCP.exe`),
	)
	filezillaPath := detectFirstExisting(
		`C:\Program Files\FileZilla FTP Client\filezilla.exe`,
		`C:\Program Files (x86)\FileZilla FTP Client\filezilla.exe`,
	)
	mysqlPath := detectFirstExisting(
		`C:\Program Files\MySQL\MySQL Server 8.4\bin\mysql.exe`,
		`C:\Program Files\MySQL\MySQL Server 8.0\bin\mysql.exe`,
		`C:\Program Files\MySQL\MySQL Server 5.7\bin\mysql.exe`,
	)

	return []LocalToolConfig{
		// ---- Terminal (SSH / Telnet / Rlogin) ----
		{
			Key:          "netcatty",
			Name:         "Netcatty",
			Category:     "terminal",
			ServiceTypes: []int{16, 2, 10},
			Mode:         "bridge-netcatty",
			TunnelName:   "PUTTY",
			Path:         netcattyPath,
			Builtin:      true, // Even if Path is empty, falls back to OS ssh:// / telnet:// handler
			Description:  "使用 Netcatty 原生 ssh:// / telnet:// 协议直连，自动带服务器名标签",
		},
		{
			Key:          "motty",
			Name:         "Motty",
			Category:     "terminal",
			ServiceTypes: []int{16, 2, 10},
			Mode:         "bridge-motty",
			TunnelName:   "PUTTY",
			Path:         mottyPath,
			Builtin:      true, // Even if Path is empty, falls back to OS ssh:// / telnet:// handler
			Description:  "使用 Motty 原生 -url ssh:// / telnet:// -newtab 协议直连终端",
		},
		{
			Key:          "netcatty-uri",
			Name:         "系统 SSH 协议",
			Category:     "terminal",
			ServiceTypes: []int{16, 2, 10},
			Mode:         "bridge-netcatty-uri",
			TunnelName:   "PUTTY",
			Path:         netcattyPath,
			Builtin:      true,
			Description:  "通过标准 ssh:// / telnet:// URI 协议拉起系统默认终端",
		},
		{
			Key:          "xshell",
			Name:         "Xshell",
			Category:     "terminal",
			ServiceTypes: []int{16, 2},
			Mode:         "tunnel",
			TunnelName:   "XSHELL",
			Path:         xshellPath,
			Description:  "本地 Xshell 路径（不写云端）",
		},
		{
			Key:          "securecrt",
			Name:         "SecureCRT",
			Category:     "terminal",
			ServiceTypes: []int{16, 2},
			Mode:         "tunnel",
			TunnelName:   "SECURECRT",
			Path:         secureCrtPath,
			Description:  "本地 SecureCRT 路径（不写云端）",
		},
		{
			Key:          "putty",
			Name:         "PuTTY",
			Category:     "terminal",
			ServiceTypes: []int{16, 2, 10},
			Mode:         "bridge-putty",
			TunnelName:   "PUTTY",
			Path:         "",
			Builtin:      true,
			Description:  "使用堡垒机自带 PuTTY，免配置开箱即用",
		},

		// ---- Database (MySQL / Oracle / PG / MSSQL / DB2 / Informix / Sybase) ----
		{
			Key:          "dbx",
			Name:         "DBX",
			Category:     "database",
			ServiceTypes: []int{8, 4, 25, 3, 7, 6},
			Mode:         "bridge-dbx",
			TunnelName:   "MYSQL", // dynamically mapped per serviceType in Launcher
			Path:         dbxPath,
			Builtin:      true, // Even if Path is empty, fires dbx://connection/new?...&one_time=true
			Description:  "通过 dbx://connection/new?one_time=true 原生深链直连数据库",
		},
		{
			Key:          "navicat",
			Name:         "Navicat",
			Category:     "database",
			ServiceTypes: []int{8, 4, 25, 3},
			Mode:         "tunnel",
			TunnelName:   "NAVICAT",
			Path:         navicatPath,
			Description:  "本地 Navicat Premium 路径（不写云端）",
		},
		{
			Key:          "mysql",
			Name:         "MySQL CLI",
			Category:     "database",
			ServiceTypes: []int{8},
			Mode:         "tunnel",
			TunnelName:   "MYSQL",
			Path:         mysqlPath,
			Description:  "本地 mysql.exe 命令行工具",
		},
		{
			Key:          "plsqldev",
			Name:         "PL/SQL Developer",
			Category:     "database",
			ServiceTypes: []int{4},
			Mode:         "tunnel",
			TunnelName:   "PLSQLDEV",
			Path:         "",
			Description:  "Oracle PL/SQL Developer 本地路径",
		},
		{
			Key:          "dbvis",
			Name:         "DbVisualizer",
			Category:     "database",
			ServiceTypes: []int{8, 4, 25, 3, 7, 6, 5},
			Mode:         "tunnel",
			TunnelName:   "DBVIS",
			Path:         "",
			Description:  "本地 DbVisualizer 路径",
		},
		{
			Key:          "ssms",
			Name:         "SQL Server Management Studio",
			Category:     "database",
			ServiceTypes: []int{3},
			Mode:         "tunnel",
			TunnelName:   "SSMS",
			Path:         "",
			Description:  "本地 SSMS 路径",
		},
		{
			Key:          "pgadmin3",
			Name:         "pgAdmin",
			Category:     "database",
			ServiceTypes: []int{25},
			Mode:         "tunnel",
			TunnelName:   "PGADMIN3",
			Path:         "",
			Description:  "本地 pgAdmin 路径",
		},

		// ---- File Transfer (SFTP / FTP) ----
		{
			Key:          "winscp",
			Name:         "WinSCP",
			Category:     "file",
			ServiceTypes: []int{16, 1},
			Mode:         "tunnel",
			TunnelName:   "WINSCP",
			Path:         winscpPath,
			Description:  "本地 WinSCP 路径（支持 SSH/SFTP 与 FTP）",
		},
		{
			Key:          "motty-sftp",
			Name:         "Motty SFTP",
			Category:     "file",
			ServiceTypes: []int{16, 1},
			Mode:         "bridge-motty-sftp",
			TunnelName:   "FILEZILLA",
			Path:         mottyPath,
			Builtin:      true, // Even if Path is empty, falls back to OS sftp:// / ftp:// handler
			Description:  "使用 Motty 原生 -url sftp:// / ftp:// -newtab 打开文件传输会话",
		},
		{
			Key:          "filezilla",
			Name:         "FileZilla",
			Category:     "file",
			ServiceTypes: []int{16, 1},
			Mode:         "tunnel",
			TunnelName:   "FILEZILLA",
			Path:         filezillaPath,
			Description:  "本地 FileZilla 路径（sftp:// / ftp://）",
		},

		// ---- Remote Desktop (RDP / VNC) ----
		{
			Key:          "mstsc",
			Name:         "远程桌面 (mstsc)",
			Category:     "desktop",
			ServiceTypes: []int{15, 17},
			Mode:         "tunnel",
			TunnelName:   "MSTSC",
			Path:         `C:\Windows\System32\mstsc.exe`,
			Builtin:      true,
			Description:  "Windows 系统自带远程桌面（RDP / VNC）",
		},
	}
}

// TunnelNameForDBXBridge picks the best tunnel.exe adapter for each DB serviceType
// so tunnel.exe invokes our moongate-bridge.exe with clean host/port/user/pass arguments.
func TunnelNameForDBXBridge(serviceType int) string {
	switch serviceType {
	case 8:
		return "MYSQL"
	case 3:
		return "SSMS"
	case 4:
		return "SQLPLUS"
	default:
		return "DBVIS"
	}
}

func (t LocalToolConfig) SupportsServiceType(serviceType int) bool {
	for _, st := range t.ServiceTypes {
		if st == serviceType {
			return true
		}
	}
	return false
}

func (t LocalToolConfig) IsReady() bool {
	if t.Builtin {
		return true
	}
	return strings.TrimSpace(t.Path) != ""
}

func expandLocalAppData(rel string) string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return ""
	}
	return filepath.Join(base, rel)
}

func detectFirstExisting(candidates ...string) string {
	for _, p := range candidates {
		p = strings.TrimSpace(strings.Trim(p, `"`))
		if p != "" && fileExists(p) {
			return p
		}
	}
	return ""
}

func readRegistryCommandExeMatching(regKey, mustContain string) string {
	exe := readRegistryCommandExe(regKey)
	if exe == "" {
		return ""
	}
	if mustContain != "" && !strings.Contains(strings.ToLower(exe), strings.ToLower(mustContain)) {
		return ""
	}
	return exe
}

// readRegistryCommandExe extracts the executable path from a Windows URL handler registry command
// using the native Win32 Registry API (no reg.exe subprocess / no CMD flash).
func readRegistryCommandExe(regKey string) string {
	return parseRegistryCommandExe(readRegistryDefaultValue(regKey))
}

func parseRegistryCommandExe(raw string) string {
	val := strings.TrimSpace(raw)
	if val == "" {
		return ""
	}
	if strings.HasPrefix(val, `"`) {
		if end := strings.Index(val[1:], `"`); end > 0 {
			return strings.TrimSpace(val[1 : 1+end])
		}
	}
	// Handle unquoted paths that may contain spaces up to ".exe"
	low := strings.ToLower(val)
	if idx := strings.Index(low, ".exe"); idx > 0 {
		return strings.TrimSpace(val[:idx+4])
	}
	parts := strings.Fields(val)
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}
