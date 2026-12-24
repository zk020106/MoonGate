# Changelog

All notable changes to **BastionHub** will be documented in this file.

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
