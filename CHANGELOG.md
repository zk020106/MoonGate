# Changelog

All notable changes to **MoonGate（运维客户端）** (formerly BastionHub) will be documented in this file.

## [0.4.2] - 2026-12-30

### Added
- **Resource-Group CSV Export (`导出 CSV`)**: Export enabled SSH bridge mappings as a Netcatty/Motty-compatible UTF-8 CSV (`Groups,Label,Tags,Notes,Hostname/IP,Protocol,Port,Username,Password,KeyPath`) grouped strictly by each asset's real bastion resource group (`资源组`, blank if ungrouped — never inventing extra group names), with original Chinese names, real IP in `Notes`, fixed password, and passwordless `KeyPath`.

### Improved
- **Real Resource Group Binding**: Persist `groupName` (`资源组`) on SSH bridge mappings with automatic backfill for existing mappings on asset load, display the real resource group chip on the SSH Bridge page/modal instead of the bastion profile name, and keep exported `SSH Config` comments clean without extra profile suffixes.

## [0.4.1] - 2026-12-30

### Fixed
- **SSH Config Host Aliases**: Preserve UTF-8 / Chinese server names and original casing in exported `~/.ssh/config` `Host` aliases (only sanitizing whitespace and OpenSSH wildcard/control characters), with `-<ServerIP>` disambiguation on duplicates.
- **Passwordless SSH Config Import**: Automatically generate a dedicated local Ed25519 key (`%APPDATA%\MoonGate\ssh_bridge_id_ed25519`), accept it via `PublicKeyCallback` alongside the global local fixed password, and include `IdentityFile` + `IdentitiesOnly yes` in copied/exported SSH Config so Netcatty, Motty, VS Code Remote-SSH, and OpenSSH connect immediately without password prompts.

## [0.4.0] - 2026-12-30

### Added
- **Static-Port SSH Bridge (`127.0.0.1:<port>`)**: Bind any bastion SSH asset + managed account to a fixed loopback port with a global local fixed password and deterministic per-mapping Ed25519 host keys, allowing permanent saved hosts, MCP, SFTP, and local/remote port forwarding (`-L` / `-D` / `-R`) in Netcatty, Motty, VS Code Remote-SSH, and OpenSSH without temporary one-time ports.
- **In-Memory Tunnel Handoff & Upstream Multiplexing**: Lazily wakes Venustech `tunnel.exe` on demand and passes ephemeral bastion credentials back over a token-verified loopback callback (never written to disk), multiplexes concurrent channels onto live upstream tunnels with automatic fallback and idle reclamation, and displays a friendly diagnostic in the terminal if the bastion session needs login/CAPTCHA.
- **SSH Bridge Management Page & `~/.ssh/config` Export**: Added a dedicated sidebar **SSH 桥接** page (password management, base port, live session status, enable/disable/reset/edit/delete, one-click copy/export `~/.ssh/config`) plus quick bridge actions on asset rows, cards, and the connection drawer.

## [0.3.1] - 2026-12-30

### Fixed
- **Netcatty Bridge Tab Title Flag**: Switched Netcatty PuTTY-style launch arguments from `-title` to `-newtab` (matching both Netcatty 1.2.4 and 2.0.1-rc `launch_args.rs`), and omit empty/whitespace title or empty password arguments so Netcatty reliably parses the session and displays the server name as the tab title.

## [0.3.0] - 2026-12-25

### Changed
- **Project Rebrand**: Renamed the project, executable, installer, bundle identifier, and GitHub repository from `BastionHub` to **MoonGate** (`MoonGate.exe`, `moongate-setup-*-amd64.exe`, `com.mochou.moongate`, `zk020106/MoonGate`).
- **Chinese UI Display Name**: Unified all in-app UI labels, window title, sidebar header, system tray menu/tooltip, and settings copy to **运维客户端**.
- **Seamless Local Config Migration**: Automatically migrates existing local profiles, tool paths, and preferences from legacy `%APPDATA%\BastionHub\bastionhub.json` to `%APPDATA%\MoonGate\moongate.json` on first launch.

## [0.2.2] - 2026-12-25

### Added
- **Batch Multi-Connect**: Added a toolbar **Batch** mode supporting multi-selection across both Table and Card views (row/card checkboxes, header select-all for current filter/group/favorites, and a docked bottom action bar).
- **Universal Multi-Client Batch Launch**: Launch multiple hosts into tabs with any configured client (`SecureCRT`, `Netcatty`, `Motty`, `Xshell`, `PuTTY`, `DBX`, `WinSCP`, `Motty SFTP`, `mstsc`, etc.), with per-protocol matching counts (`SSH`, `SFTP/FTP`, `Database`, `RDP`), an inline `.exe`-icon client switcher, live launch progress, and one-click cancellation.

### Improved
- Hardened local protocol bridge queue (`bridge_jobs.json`) with atomic rename writes, FIFO matching by host/username, and consumption waiting so staggered batch launches reuse the single-instance `tunnel.exe` reliably without tab title mix-ups.

## [0.2.1] - 2026-12-24

### Fixed
- Replaced `reg.exe` subprocesses during local client auto-detection with direct Win32 Registry API calls, completely eliminating flashing CMD windows on startup and speeding up launch.
- Fixed Settings "Open Directory" failing on Windows with `ShellExecuteW` `error 5` by launching `explorer.exe` directly without needing administrator privileges.
- Improved downloaded installer launching on Windows via `ShellExecuteW` (clean UAC handling) and file reveal via `explorer.exe /select`.
- Added automatic delayed cleanup for `%TEMP%\vbh*.tmp` tunnel parameter files and removed unused base64 icon re-encoding in local tool lookup.
- Added LINUX DO community acknowledgement and links in `README.md`.

## [0.2.0] - 2026-12-24

### Added
- Pure Go native GPU UI powered by MyGo (`-tags=mygo_nowebview`, zero WebView2 / zero Node.js).
- Multi-bastion profile management, login CAPTCHA, configurable heartbeat, and automatic session recovery.
- Asset Table & Card views, protocol filters, custom favorite groups, right connection drawer, and `Ctrl+K` quick launcher.
- Pure-local client app hub with native Win32 `.exe` icons and protocol bridges for Netcatty, Motty / Motty SFTP, DBX, and built-in PuTTY.
- GPU Gaussian blur Privacy Mode (`Ctrl+Shift+P`) with per-field controls, live blur slider, and safe copy toast.
- Native Settings page with custom accent color picker, 5 built-in + 4-color custom theme palettes, font & zoom controls, Windows auto-start, system tray, single-instance lock, and global shortcut recorder.
- Built-in update checker supporting both MyGo signed delta self-updates and GitHub Releases direct installer downloads, plus GitHub Actions CI & Release workflows.
