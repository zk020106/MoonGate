# MoonGate（运维客户端）Architecture & Agent Guide

> Technical reference for maintainers and coding agents. User-facing UI stays minimal and free of explanatory copy; all protocol constraints, design invariants, and module responsibilities live here and in source comments.

## 1. Overview

**MoonGate** (UI display name: **运维客户端**) is a pure-Go Windows desktop client for **Venustech USM V6.0 (天玥运维安全网关 V6.0)** built with:
- **Shell & Native UI**: [MyGo](https://mygo.run) (`github.com/egoist/mygo v1.0.0-beta.15`, `mygo/ui` + `mygo/style`, Direct3D 11 GPU rendering, zero WebView2 / zero Node.js / zero JS frontend)
- **Backend & Tunnel Bridge**: Go (`moongate/internal/bastion`)
- **Native UI Layer**: Go (`moongate/internal/nativeui`)

## 2. Hard Invariants (Do Not Break)

1. **Pure-Local Tool Configuration (Never Sync to Cloud)**
   - Never call `Site&a=updateLocalTool` or rely on server-side `toolpath`.
   - Tool executable paths (`localToolPaths`) and per-protocol defaults (`preferredToolKeys`) are stored strictly in `%APPDATA%\MoonGate\moongate.json` (auto-migrated from legacy `%APPDATA%\BastionHub\bastionhub.json`) and shared across all bastion profiles/accounts.
   - Rationale: multiple operators often share a single bastion account across machines with different install paths.

2. **Venustech V6 HTTP Requirements** (`internal/bastion/client.go`)
   - Password obfuscation (`EncodePassword`): random 1-byte XOR key `k ∈ [1, 254]` + uppercase hex.
   - Mandatory `Referer` header: `/client/*` requests must send `Referer: <origin>/client/`; `/ops/*` sends `<origin>/ops/Login` (otherwise `403 Forbidden`).
   - Mandatory cookies: `SERVER_ADDR=<hostname>` and `SERVER_ADDR_FULL=<urlEncodedOrigin>` must be present in the cookie jar; PHP reads `SERVER_ADDR` as `sourceaddr` in `Site&a=getParameter`.
   - Heartbeat: `Site&a=getTimingData` every 10s; session expiry (`-2` / `-99` / 302 redirect to login) triggers transparent auto-relogin.

3. **Tunnel Payload Rewrite & Native Protocol Bridge**
   - `Site&a=getParameter` returns a hex string (`parameter`). Decoding hex **once** yields raw `vbh*.tmp` bytes:
     - `raw[0:16]`: 16-byte random key header
     - `raw[16:]`: AES-128-CBC ciphertext (zero-byte padded, zero IV), key = `raw[0:16] XOR hex("B00DDF9D93E199EFEAE967805E0A5228")`
   - Decrypted plaintext is UTF-8 JSON (`{"guid": ..., "worktool": {"toolname": ..., "toolpath": ..., "toolverify": 0, ...}}`), with legacy XML fallback in `tunnelxml.go`.
   - `Launcher.LaunchLocalTool` rewrites `worktool.toolname`, `worktool.toolpath`, and `worktool.toolverify = 0`, then re-encrypts before launching `tunnel.exe -f <tmpfile>`.
   - **Single-instance IPC (`Local\CYBER_IPC_INFO`)**: `tunnel.exe` forwards `-f <tmp>` to any already-running `tunnel.exe` and always resolves `PUTTY` relative to the running `tunnel.exe` directory. `stopForeignTunnelInstances` terminates stale `tunnel.exe` instances outside `%LOCALAPPDATA%\MoonGate\runtime\<host>\` before spawning.
   - **Self-hosted Bridge (`bridge.go`)**: `MoonGate.exe` is hardlinked/copied into `runtime\<host>\` as `putty.exe` (original PuTTY saved as `putty-orig.exe`) and `moongate-bridge.exe`. At the very top of `main()`, `MaybeRunBridge(os.Args, "")` intercepts bridge invocations, reads `runtime\<host>\bridge_jobs.json`, logs sanitized launch info to `runtime\<host>\bridge.log`, and dispatches:
     - **Netcatty**: `-newtab <name> -ssh/-telnet -pw ****** <user>@127.0.0.1 -P <port>` (or `ssh://` / `telnet://` URI)
     - **DBX**: `dbx://connection/new?v=1&type=<dbType>&name=<name>&host=127.0.0.1&port=<port>&user=<user>&password=******&one_time=true[&database=<db>]`
     - **Built-in PuTTY**: forwards untouched args to `putty-orig.exe`

4. **Server Carrier `toolid` Selection** (`internal/nativeui/app.go:pickServerCarrierToolID`)
   - Venustech rejects unconfigured cloud DB `toolid`s in `getParameter`. MoonGate picks `toolid=1` (PuTTY) for SSH/Telnet/Rlogin, `toolid=5` (mstsc) for RDP/VNC, and any cloud-configured tool (e.g., `20` MySQL CLI / `25` Navicat) as a carrier for DBs, then rewrites `toolname`/`toolpath` locally.

## 3. Repository Layout (Pure Go)

- `main.go` — Pure-Go MyGo entry point (`ui.View(app.View)`) + `MaybeRunBridge` fast-path.
- `mygo.json` — Pure-JSON MyGo build/packaging manifest (`webview: false`, no Node.js required).
- `resources/icon.png` — 512x512 transparent MoonGate app icon embedded into the Windows executable and installer.

### Backend (`internal/bastion/`)
- `types.go` — Domain models for profiles, sessions, assets, services, and connect requests.
- `client.go` — Venustech V6 HTTP API client, auth, heartbeat, asset/group/history/service endpoints.
- `store.go` — Local JSON persistence (`%APPDATA%\MoonGate\moongate.json`) including settings, privacy config, legacy BastionHub auto-migration, and password-free import/export.
- `fonts_windows.go` / `fonts_other.go` — Installed UI and monospace font family enumeration.
- `localtools.go` — Local tool catalog & Windows Registry/path auto-detection.
- `icon_windows.go` — Native Win32 64x64 RGBA `.exe` icon extraction (`PrivateExtractIconsW` / `SHGetFileInfoW`).
- `tunnelxml.go` — AES-128-CBC decrypt/encrypt and JSON/XML `worktool` payload rewriting.
- `tunnel_proc_windows.go` — Win32 process check to stop foreign `tunnel.exe` instances.
- `launcher.go` — `runapp.jar` extraction, bridge exe sync, temp file spawning, and runtime cache cleanup.
- `bridge.go` — Netcatty / Motty / `ssh://` / `sftp://` / `dbx://` / PuTTY / SSH-bridge handoff shim and sanitized logging.
- `sshbridge.go` — Built-in static-port loopback SSH-to-SSH bridge (`golang.org/x/crypto/ssh`) supporting PTY, exec, SFTP, local/remote port forwarding, upstream multiplexing, deterministic Ed25519 host keys, and `~/.ssh/config` export.

### Native UI (`internal/nativeui/`)
- `app.go` — Reactive signal store, async backend actions, configurable heartbeat loop, system tray, single-instance focus, and global/in-app shortcuts.
- `theme.go` — TablePlus / macOS light & dark palette (`s.LightDark`), accent presets (`s.Palette.Accent`), typography, card/button/overlay styles.
- `icons.go` — Brand logo SVG, monochrome chrome icons, `.exe` PNG GPU bitmap cache (`*ui.Bitmap`), protocol & host role badges.
- `view_sidebar.go` — 222px left sidebar (brand, bastion profile switcher, groups, favorites, bottom nav, settings & theme toggle).
- `view_assets.go` — Asset workspace (toolbar, Table & Card views, split service pills with native `ui.PopoverBase`).
- `view_bridge.go` — Static-port SSH Bridge management page (global local password, fixed port mappings, live session status, and `~/.ssh/config` export).
- `view_drawer.go` — Right slide-over connection drawer (`ui.DialogBase`).
- `view_palette.go` — Floating `Ctrl+K` quick-launcher with keyboard navigation (`↑↓`, `Enter`, `Tab`, `Esc`).
- `view_privacy.go` — Toolbar Privacy Mode popover and dynamic GPU Gaussian blur helper.
- `view_tools.go` — Local App Integration Hub (native `.exe` icons, auto-saving paths, native file dialog, auto-scan).
- `view_profiles.go` — Bastion environments page (live session banner, saved environment cards, dashed add slot).
- `view_settings.go` — Native Settings page (Appearance, Startup & Tray, Privacy, Connection & RDP, Shortcuts, Data & About).
- `view_modals.go` — Add/edit profile, login CAPTCHA, favorite group picker, custom group edit, and delete confirmation dialogs.
- `app_test.go` — Headless `ui.NewTester` UI and reactive hygiene test suite (`Untracked`, `OwnedWrites`, `StaticEffects`).

## 4. Build & Verify (Pure Go)

- Unit & UI tests: `go test ./...`
- Native package build (zero WebView2): `GOFLAGS=-tags=mygo_nowebview go tool mygo build`
- Direct Go binary compile: `go build -tags mygo_nowebview -o MoonGate.exe .`
