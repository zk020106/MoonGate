<div align="center">

<img src="resources/icon.png" alt="MoonGate" width="84" height="84" />

# MoonGate（运维客户端）

**纯 Go 原生 GPU 渲染的启明星辰天玥运维安全网关（USM V6.0）Windows 桌面客户端**

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![MyGo Native UI](https://img.shields.io/badge/UI-MyGo%20GPU%20Native-2563EB)](https://mygo.run)
[![Zero WebView2](https://img.shields.io/badge/WebView2-None-16A34A)](#技术栈与架构)
[![Platform](https://img.shields.io/badge/Platform-Windows%20amd64-0284C7)](#从源码构建)
[![LINUX DO](https://img.shields.io/badge/Community-LINUX%20DO-1E293B)](https://linux.do/)

告别沉重的壳浏览器、Java Applet 与多人共用账号时互相覆盖的云端工具路径。<br/>
单文件纯 Go 编译 · Direct3D 11 原生渲染 · 现代 SSH / 数据库客户端深度桥接 · 实时 GPU 高斯模糊隐私模式。

</div>

---

## 核心特性

- **纯 Go 原生桌面体验**
  - 基于 [MyGo](https://mygo.run) 原生 UI（`mygo/ui` + Direct3D 11 GPU 渲染），编译启用 `-tags=mygo_nowebview`，**零 WebView2、零 Electron、零 Node.js 运行时**，单进程低内存、毫秒级冷启动。
  - 原生桌面集成：单实例锁、系统托盘（单击显隐、右键菜单）、关闭最小化到托盘、开机自启与静默启动、全局唤起快捷键。
- **高效资产浏览与连接**
  - 支持多堡垒机环境切换、密码加密登录、验证码弹窗、可配心跳保活（`10s / 15s / 30s`）与会话过期自动无感重连。
  - 资产工作台支持 **表格 / 卡片双视图**、协议分组过滤（SSH / DB / RDP）、多 IP 切换与一键复制、资源组与自定义收藏夹管理。
  - **批量多选连接**：点击工具栏「批量」即可勾选多台主机（支持全选当前筛选/资源组/收藏夹），按协议（SSH / SFTP / 数据库 / RDP）自由指定 **SecureCRT、Netcatty、Motty、Xshell、PuTTY、DBX、WinSCP、mstsc** 等任意客户端一键多标签同时拉起，支持实时进度显示与随时停止。
  - **`Ctrl+K` 悬浮快连面板**：按最近访问智能排序，全键盘上下选择、`Enter` 一键直连、`Tab` 展开右侧连接配置抽屉。
- **纯本地应用集成（绝不写云端）**
  - 所有本地 `.exe` 路径与协议默认偏好**严格保存在本机**（`%APPDATA%\MoonGate\moongate.json`，升级时自动迁移旧版配置），永不调用堡垒机 `updateLocalTool`，彻底解决多人共用同一堡垒机账号时工具路径互相覆盖的问题。
  - 自动扫描 Windows 注册表与常见安装目录，原生提取 64×64 `.exe` 应用图标并缓存为 GPU 纹理。
  - 自托管零外置依赖协议桥接：透明拦截并重写隧道参数，原生拉起 **Netcatty**、**Motty / Motty SFTP**、**DBX**（一次性深链 `one_time=true`）等现代客户端，同时完整兼容传统客户端。
- **GPU 高斯模糊隐私模式**
  - 按 `Ctrl+Shift+P` 或点击工具栏眼睛图标随时开启，使用原生 GPU 高斯模糊遮罩敏感字段，按钮、图标与表格结构保持清晰锐利。
  - 支持按需独立勾选隐藏 **主机名称 / IP 域名 / 用户名 / 分组**，支持 `3.0 ~ 8.0 px` 实时滑块调强与「安全复制提示」（防 Toast 泄露明文），适合投屏、录屏与远程演示。
- **高度可定制外观与设置中心**
  - 支持 **跟随系统 / 浅色 / 深色** 主题，支持 **自定义任意主题强调色**（内置 6 组预设 + 原生 GPU 颜色选择器 + `#RRGGBB` 输入，自动计算文字对比色）。
  - 内置 **默认 / 暖纸 / 午夜蓝 / 青松 / 极夜黑** 5 套双色方案，并支持 **自定义主背景 / 侧边栏 / 卡片表面 / 主文字** 4 色自由搭配。
  - 支持枚举本机已安装界面字体与等宽字体、整体缩放（`90% ~ 120%`）、紧凑表格行高、RDP 默认参数、不含密码的本地配置导出与导入。
- **内置更新检测与 GitHub Actions 自动发布**
  - 启动静默检测新版本（可开关），支持在「设置 → 维护」或系统托盘右键菜单随时手动检查更新，支持正式版与 Beta 预发布通道。
  - 双引擎更新机制：未配置签名密钥时自动走 GitHub Releases API 检测并一键下载运行 Windows 安装程序；配置 MyGo 签名密钥后自动升级为 **Ed25519 签名增量自更新**并热重启。

---

## 支持的客户端与协议

| 分类 | 客户端 | 支持协议 | 启动方式 |
| :--- | :--- | :--- | :--- |
| **终端** | **Netcatty** | SSH / Telnet / Rlogin | 原生桥接（自动携带服务器名称标签） |
| **终端** | **Motty** | SSH / Telnet / Rlogin | 原生 `-url ssh://... -newtab` 协议桥接 |
| **终端** | **系统 SSH 协议** | SSH / Telnet / Rlogin | OS `ssh://` / `telnet://` URI 协议 |
| **终端** | **Xshell** / **SecureCRT** | SSH / Telnet | 本地路径直连隧道（不写云端） |
| **终端** | **PuTTY** | SSH / Telnet / Rlogin | 内置堡垒机自带 PuTTY，开箱即用 |
| **数据库** | **DBX** | MySQL / Oracle / PostgreSQL / SQL Server / DB2 / Informix | `dbx://connection/new?one_time=true` 一次性深链 |
| **数据库** | **Navicat** / **MySQL CLI** / **PL/SQL Dev** / **SSMS** / **pgAdmin** / **DbVisualizer** | 对应关系型数据库 | 本地路径直连隧道（自动选择服务端载体） |
| **文件传输** | **WinSCP** / **Motty SFTP** / **FileZilla** | SFTP (SSH) / FTP | 隧道直连 / 原生 `sftp://` / `ftp://` 桥接 |
| **远程桌面** | **mstsc（远程桌面）** | RDP / VNC | 支持分辨率、会话模式、剪贴板共享与盘符映射 |
| **应用发布** | **堡垒机应用发布（`app.exe`）** | 服务端已发布的任意应用 | 完整兼容 `tooltype=1` 模式 |

---

## 快捷键

| 快捷键 | 功能 |
| :--- | :--- |
| `Ctrl + K` | 打开 / 关闭快速连接面板 |
| `Ctrl + Shift + P` | 开启 / 关闭隐私模式（GPU 高斯模糊） |
| `Ctrl + R` | 刷新当前堡垒机资产与分组 |
| `Ctrl + ,` | 打开设置页面 |
| 全局自定义快捷键（默认关闭） | 在「设置 → 快捷键」中录制，任意窗口下一键唤起 / 隐藏主窗口 |

---

## 从源码构建

### 环境要求

- **操作系统**：Windows 10 / 11（64 位）
- **Go**：`1.27.3` 或更高版本（无需 Node.js、无需 CGO、无需 WebView2 SDK）
- **安装包打包（可选）**：如需生成 `moongate-setup-*.exe` 安装包，需本机安装 [NSIS](https://nsis.sourceforge.io/)（`makensis`）

### 运行测试

```powershell
go vet ./...
go test -v ./...
```

### 编译纯 Go 可执行文件

```powershell
go build -tags mygo_nowebview -ldflags "-H=windowsgui -s -w" -o MoonGate.exe .
```

### 使用 MyGo CLI 完整打包（可执行文件 + NSIS 安装包）

本项目已在 `go.mod` 中通过 Go `tool` 指令声明 `mygo` CLI，无需全局安装：

```powershell
$env:GOFLAGS = "-tags=mygo_nowebview"
go tool mygo build
```

构建完成后产物位于 `build/windows-amd64/`：
- `MoonGate.exe` — 单文件便携版
- `moongate-setup-0.3.0-amd64.exe` — Windows 安装包（自动注册卸载与启动项清理）

---

## GitHub Actions 自动构建与发布更新

仓库内置两套开箱即用的工作流：

- [`.github/workflows/ci.yml`](.github/workflows/ci.yml)：每次推送到 `main` / `master` 或提交 PR 时自动在 Windows 运行 `go vet` + `go test`，并交叉编译 Windows `amd64` 便携版与 NSIS 安装包上传为构建产物。
- [`.github/workflows/release.yml`](.github/workflows/release.yml)：推送 `v*` 标签（或在 Actions 页面手动触发）时自动校验版本、跑完整测试、编译纯 Go 无 WebView2 安装包与便携 ZIP、生成 `SHA256SUMS.txt` 并发布 GitHub Release，同时通过 `MYGO_LDFLAGS` 自动把当前仓库名注入二进制，实现零硬编码检测更新。

### 发布新版本（开箱即用，无需额外 Secret）

1. 更新 `mygo.json` 中的 `version`（例如 `"0.3.1"`）并在 `CHANGELOG.md` 补充对应章节；
2. 提交并推送标签：
   ```bash
   git tag v0.3.1
   git push origin v0.3.1
   ```
3. Actions 完成后会自动发布 Release，用户端即可在软件内收到更新提示并一键下载新版安装包（带 `-beta` / `-rc` 的标签会自动标记为 Pre-release）。

### 可选进阶：启用 MyGo 签名增量自更新（软件内无缝打补丁并重启）

如果希望实现无需弹出 NSIS 向导的应用内签名增量更新：

1. 本地生成 Ed25519 更新密钥对：`go tool mygo keygen`
2. 将公钥写入 `mygo.json` 的 `updates` 字段：
   ```json
   "updates": {
     "publicKey": "<mygo-update.pub 的内容>",
     "github": "<你的用户名>/<仓库名>"
   }
   ```
3. 将私钥内容添加到 GitHub 仓库 Secret：`MYGO_UPDATER_PRIVATE_KEY`
4. 下次推送 `v*` 标签时，`release.yml` 会自动识别并执行 `go tool mygo build -upload`，生成带签名的增量补丁与 `update-windows-amd64.json`，客户端自动切换为应用内「立即更新并重启」。

---

## 本地数据与安全说明

- **配置文件**：`%APPDATA%\MoonGate\moongate.json`（权限 `0600`），仅存储于本机，包含堡垒机环境、本地工具路径、外观、隐私与连接偏好（首次启动时自动无缝迁移旧版 `%APPDATA%\BastionHub\bastionhub.json`）。
- **运行时缓存**：`%LOCALAPPDATA%\MoonGate\runtime\<host>\`，首次连接时从对应堡垒机自动拉取 `runapp.jar` 解压 `tunnel.exe` / `app.exe` / `putty-orig.exe`，并硬链接自身作为零依赖桥接程序。可在「设置 → 维护」中一键打开或清理缓存。
- **日志脱敏**：桥接日志 `bridge.log` 中的所有命令行密码、URI 密码与数据库密码字段均自动替换为 `******`。
- **配置导出**：通过「设置 → 维护 → 导出配置」生成的 JSON **仅包含本地工具路径与界面/连接偏好，绝不导出堡垒机账号或密码**。

---

## 技术栈与架构

```text
MoonGate/
├── main.go                       # 纯 Go 入口、单实例锁、系统托盘、自托管桥接快速路径
├── mygo.json                     # 纯 JSON MyGo 打包清单（webview: false）
├── resources/icon.png            # 512×512 应用图标
├── ARCHITECTURE.md               # 协议约束、不变量与模块职责详述
└── internal/
    ├── bastion/                  # 堡垒机 HTTP 客户端、隧道 AES-128-CBC 重写、协议桥接、本地存储、Win32 图标与字体枚举
    └── nativeui/                 # MyGo 原生 GPU 界面（侧栏、资产工作台、抽屉、快连面板、本地应用、堡垒机、隐私模糊、设置中心）
```

更详细的协议细节、隧道加解密机制与设计不变量请参阅 [ARCHITECTURE.md](ARCHITECTURE.md)。

---

## 社区与致谢

本项目认可并感谢 [LINUX DO](https://linux.do/) 社区与各位佬友的支持与反馈，欢迎通过 GitHub Issues / Discussions 提出建议或参与贡献。

## 免责声明

本项目为第三方开源客户端，与启明星辰（Venustech）官方无任何隶属或合作关系。请仅在已获得明确授权的企业内网与运维环境中使用，遵守所在组织的安全管理规范。

## 开源协议

本项目基于 [MIT License](LICENSE) 开源。
