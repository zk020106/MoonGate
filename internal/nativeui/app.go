package nativeui

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"moongate/internal/bastion"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/crypto/ssh"
)

type pageKey string

const (
	pageAssets   pageKey = "assets"
	pageBridge   pageKey = "bridge"
	pageTools    pageKey = "tools"
	pageProfiles pageKey = "profiles"
	pageSettings pageKey = "settings"
)

type filterState struct {
	Kind string // "all" | "history" | "group" | "custom"
	ID   int
	Name string
}

type commandEntry struct {
	Resource bastion.ResourceItem
	Service  bastion.ServiceBrief
	IP       string
}

type profileModalDraft struct {
	Mode         string // "add" | "edit"
	ID           string
	Name         *ui.Signal[string]
	BaseURL      *ui.Signal[string]
	Username     *ui.Signal[string]
	Password     *ui.Signal[string]
	ShowPassword *ui.Signal[bool]
	Saving       *ui.Signal[bool]
}

type cgModalDraft struct {
	Mode string // "add" | "rename"
	ID   int
	Name *ui.Signal[string]
}

type bridgeModalDraft struct {
	Mode        string // "add" | "edit"
	ID          string
	ProfileID   string
	ProfileName string
	GroupName   string
	ResourceID  int
	ServerName  string
	ServerIP    string
	ServiceID   int
	ServiceType int
	Loading     *ui.Signal[bool]
	Accounts    *ui.Signal[[]bastion.ServiceAccount]
	AccountID   *ui.Signal[string]
	AccountName string
	LocalPort   *ui.Signal[string]
	LocalUser   *ui.Signal[string]
	Enabled     *ui.Signal[bool]
	Saving      *ui.Signal[bool]
}

// App owns the bastion backend services and all reactive UI signals for the native MyGo window.
type App struct {
	mu        sync.RWMutex
	store     *bastion.Store
	launcher  *bastion.Launcher
	client    *bastion.Client
	bridgeMgr *bastion.SSHBridgeManager
	stopHB    chan struct{}

	win              *mygo.Window
	ctx              *ui.Context
	autoConnect      bool
	tray             *mygo.Tray
	trayIcon         []byte
	trayMenu         *mygo.Menu
	trayPrivacyItem  *mygo.MenuItem
	registeredHotkey string

	// Navigation & preferences
	page        *ui.Signal[pageKey]
	themeMode   *ui.Signal[string] // "system" | "dark" | "light"
	viewMode    *ui.Signal[int]    // 0 = table, 1 = cards
	protoFilter *ui.Signal[int]    // 0 = all, 1 = ssh, 2 = db, 3 = rdp
	toolFilter  *ui.Signal[int]    // 0 = all, 1 = terminal, 2 = database, 3 = file, 4 = desktop
	settingsTab *ui.Signal[int]    // 0 = all, 1 = appearance, 2 = system, 3 = privacy, 4 = connection, 5 = shortcuts, 6 = data
	privacy     *ui.Signal[bastion.PrivacyConfig]
	settings    *ui.Signal[bastion.AppSettings]
	monoFont    *ui.Signal[string]
	sidebarBg   *ui.Signal[s.Color]
	openAtLogin *ui.Signal[bool]

	// Bastion profiles & session
	profiles         *ui.Signal[[]bastion.Profile]
	selectedProfID   *ui.Signal[string]
	status           *ui.Signal[bastion.SessionStatus]
	preferredKeys    *ui.Signal[map[string]string]
	localTools       *ui.Signal[[]bastion.LocalToolConfig]
	toolSearch       *ui.Signal[string]
	searchQuery      *ui.Signal[string]
	filter           *ui.Signal[filterState]
	groups           *ui.Signal[[]bastion.ResourceGroup]
	customGroups     *ui.Signal[[]bastion.ResourceGroup]
	history          *ui.Signal[[]bastion.AccessHistoryItem]
	allResources     *ui.Signal[[]bastion.ResourceItem]
	groupResources   *ui.Signal[[]bastion.ResourceItem] // populated for "group"/"custom" filter
	loadingAssets    *ui.Signal[bool]
	selectedIPs      *ui.Signal[map[int]string]
	displayedAssets  *ui.Memo[[]bastion.ResourceItem]
	activeSessionSec *ui.Signal[int64]

	// Slide-over connection drawer
	drawerOpen       *ui.Signal[bool]
	drawerResource   *ui.Signal[*bastion.ResourceItem]
	drawerService    *ui.Signal[*bastion.ServiceBrief]
	drawerDetail     *ui.Signal[*bastion.ServiceDetail]
	drawerLoading    *ui.Signal[bool]
	drawerAccountID  *ui.Signal[string]
	drawerParamIdx   *ui.Signal[int]
	drawerCustomUser *ui.Signal[string]
	drawerCustomPass *ui.Signal[string]
	drawerCustomSave *ui.Signal[bool]
	drawerToolType   *ui.Signal[int] // 2 = local, 1 = proxy
	drawerLocalKey   *ui.Signal[string]
	drawerProxyID    *ui.Signal[int]
	drawerRDPSize    *ui.Signal[string]
	drawerRDPMode    *ui.Signal[string]
	drawerRDPClip    *ui.Signal[bool]
	drawerRDPDisk    *ui.Signal[bool]
	drawerRDPDrives  *ui.Signal[[]string]
	connecting       *ui.Signal[bool]

	// Ctrl+K floating quick-launcher
	cmdOpen      *ui.Signal[bool]
	cmdQuery     *ui.Signal[string]
	cmdActiveIdx *ui.Signal[int]
	cmdEntries   *ui.Memo[[]commandEntry]

	// Modals
	profileModal   *ui.Signal[*profileModalDraft]
	captchaOpen    *ui.Signal[bool]
	captchaProfID  string
	captchaBitmap  *ui.Signal[*ui.Bitmap]
	captchaCode    *ui.Signal[string]
	captchaErr     *ui.Signal[string]
	favModalRes    *ui.Signal[*bastion.ResourceItem]
	cgModal        *ui.Signal[*cgModalDraft]
	deleteConfirm  *ui.Signal[*deleteConfirmState]

	// Updates
	updateChecking   *ui.Signal[bool]
	updateAvailable  *ui.Signal[*bastion.UpdateRelease]
	updateModalOpen  *ui.Signal[bool]
	updateInstalling *ui.Signal[bool]
	updateProgress   *ui.Signal[float64]
	updateStatusText *ui.Signal[string]

	// Batch multi-connect
	batchMode     *ui.Signal[bool]
	batchSelected *ui.Signal[map[int]bool]
	batchProto    *ui.Signal[string] // "ssh" | "file" | "db" | "rdp"
	batchToolKey  *ui.Signal[string]
	batchRunning  *ui.Signal[bool]
	batchProgress *ui.Signal[string]
	batchCancel   context.CancelFunc

	// Static-port SSH Bridge
	bridgeCfg           *ui.Signal[bastion.SSHBridgeConfig]
	bridgeStatuses      *ui.Signal[map[string]bastion.SSHBridgeStatus]
	bridgeShowPass      *ui.Signal[bool]
	bridgePassDraft     *ui.Signal[string]
	bridgeBasePortDraft *ui.Signal[string]
	bridgeSearch        *ui.Signal[string]
	bridgeModal         *ui.Signal[*bridgeModalDraft]
}

type deleteConfirmState struct {
	Title        string
	Message      string
	ConfirmLabel string
	OnOK         func()
}

func NewApp(userDataDir, cacheDir string) *App {
	st := bastion.NewStore(userDataDir)
	themePref, viewPref := st.UIPreferences()
	if themePref == "" {
		themePref = "system"
	}
	viewIdx := 0
	if viewPref == "cards" {
		viewIdx = 1
	}

	profs := st.ListProfiles()
	activeID := st.ActiveProfileID()
	if activeID == "" && len(profs) > 0 {
		activeID = profs[0].ID
	}

	initSettings := st.Settings()
	initPrivacy := st.PrivacyConfig()
	initBridge := st.SSHBridgeConfig()
	_, _, initSidebarBg, _ := buildThemes(initSettings)

	a := &App{
		store:            st,
		launcher:         bastion.NewLauncher(cacheDir),
		autoConnect:      true,
		page:             ui.NewSignal(pageAssets),
		themeMode:        ui.NewSignal(themePref),
		viewMode:         ui.NewSignal(viewIdx),
		protoFilter:      ui.NewSignal(0),
		toolFilter:       ui.NewSignal(0),
		settingsTab:      ui.NewSignal(0),
		privacy:          ui.NewSignal(initPrivacy),
		settings:         ui.NewSignalFunc(initSettings, nil),
		monoFont:         ui.NewSignal(initSettings.MonoFont),
		sidebarBg:        ui.NewSignal(initSidebarBg),
		openAtLogin:      ui.NewSignal(false),
		profiles:         ui.NewSignalFunc(profs, nil),
		selectedProfID:   ui.NewSignal(activeID),
		status:           ui.NewSignalFunc(bastion.SessionStatus{}, nil),
		preferredKeys:    ui.NewSignalFunc(st.PreferredToolKeys(), nil),
		localTools:       ui.NewSignalFunc(st.ListLocalToolConfigs(), nil),
		toolSearch:       ui.NewSignal(""),
		searchQuery:      ui.NewSignal(""),
		filter:           ui.NewSignal(filterState{Kind: "all"}),
		groups:           ui.NewSignalFunc([]bastion.ResourceGroup{}, nil),
		customGroups:     ui.NewSignalFunc([]bastion.ResourceGroup{}, nil),
		history:          ui.NewSignalFunc([]bastion.AccessHistoryItem{}, nil),
		allResources:     ui.NewSignalFunc([]bastion.ResourceItem{}, nil),
		groupResources:   ui.NewSignalFunc([]bastion.ResourceItem{}, nil),
		loadingAssets:    ui.NewSignal(false),
		selectedIPs:      ui.NewSignalFunc(map[int]string{}, nil),
		activeSessionSec: ui.NewSignal(int64(0)),

		drawerOpen:       ui.NewSignal(false),
		drawerResource:   ui.NewSignal[*bastion.ResourceItem](nil),
		drawerService:    ui.NewSignal[*bastion.ServiceBrief](nil),
		drawerDetail:     ui.NewSignal[*bastion.ServiceDetail](nil),
		drawerLoading:    ui.NewSignal(false),
		drawerAccountID:  ui.NewSignal(""),
		drawerParamIdx:   ui.NewSignal(0),
		drawerCustomUser: ui.NewSignal(""),
		drawerCustomPass: ui.NewSignal(""),
		drawerCustomSave: ui.NewSignal(false),
		drawerToolType:   ui.NewSignal(2),
		drawerLocalKey:   ui.NewSignal(""),
		drawerProxyID:    ui.NewSignal(0),
		drawerRDPSize:    ui.NewSignal("auto"),
		drawerRDPMode:    ui.NewSignal("NORMAL"),
		drawerRDPClip:    ui.NewSignal(true),
		drawerRDPDisk:    ui.NewSignal(false),
		drawerRDPDrives:  ui.NewSignalFunc([]string{"C"}, slices.Equal),
		connecting:       ui.NewSignal(false),

		cmdOpen:      ui.NewSignal(false),
		cmdQuery:     ui.NewSignal(""),
		cmdActiveIdx: ui.NewSignal(0),

		profileModal:  ui.NewSignal[*profileModalDraft](nil),
		captchaOpen:   ui.NewSignal(false),
		captchaBitmap: ui.NewSignal[*ui.Bitmap](nil),
		captchaCode:   ui.NewSignal(""),
		captchaErr:    ui.NewSignal(""),
		favModalRes:   ui.NewSignal[*bastion.ResourceItem](nil),
		cgModal:       ui.NewSignal[*cgModalDraft](nil),
		deleteConfirm: ui.NewSignal[*deleteConfirmState](nil),

		updateChecking:   ui.NewSignal(false),
		updateAvailable:  ui.NewSignal[*bastion.UpdateRelease](nil),
		updateModalOpen:  ui.NewSignal(false),
		updateInstalling: ui.NewSignal(false),
		updateProgress:   ui.NewSignal(0.0),
		updateStatusText: ui.NewSignal(""),

		batchMode:     ui.NewSignal(false),
		batchSelected: ui.NewSignalFunc(map[int]bool{}, nil),
		batchProto:    ui.NewSignal("ssh"),
		batchToolKey:  ui.NewSignal(""),
		batchRunning:  ui.NewSignal(false),
		batchProgress: ui.NewSignal(""),

		bridgeCfg:           ui.NewSignalFunc(initBridge, nil),
		bridgeStatuses:      ui.NewSignalFunc(map[string]bastion.SSHBridgeStatus{}, nil),
		bridgeShowPass:      ui.NewSignal(false),
		bridgePassDraft:     ui.NewSignal(initBridge.Password),
		bridgeBasePortDraft: ui.NewSignal(strconv.Itoa(initBridge.BasePort)),
		bridgeSearch:        ui.NewSignal(""),
		bridgeModal:         ui.NewSignal[*bridgeModalDraft](nil),
	}

	a.bridgeMgr = bastion.NewSSHBridgeManager(a.dialBridgeUpstream, a.onBridgeStatusChanged)
	a.bridgeMgr.SetAuthErrorHandler(func(profileID, reason string) {
		a.ShowMainWindow()
		a.post(func() {
			a.toast("error", reason)
		})
	})

	a.displayedAssets = ui.NewMemoFunc(a.computeDisplayedAssets, nil)
	a.cmdEntries = ui.NewMemoFunc(a.computeCommandEntries, nil)
	return a
}

func (a *App) SetWindow(w *mygo.Window) {
	a.mu.Lock()
	a.win = w
	a.mu.Unlock()
}

func (a *App) SetTrayIcon(pngBytes []byte) {
	a.mu.Lock()
	a.trayIcon = pngBytes
	a.mu.Unlock()
}

func (a *App) ShouldStartHidden(openedAtLogin bool) bool {
	st := a.settings.Peek()
	return openedAtLogin && st.EnableTray && st.StartHiddenToTray
}

func (a *App) ShouldCloseToTray() bool {
	st := a.settings.Peek()
	return st.EnableTray && st.CloseToTray
}

func (a *App) ShowMainWindow() {
	a.mu.RLock()
	w := a.win
	a.mu.RUnlock()
	if w == nil {
		return
	}
	w.Show()
	w.Restore()
	w.Focus()
}

func (a *App) toggleMainWindow() {
	a.mu.RLock()
	w := a.win
	a.mu.RUnlock()
	if w == nil {
		return
	}
	if w.IsVisible() && !w.IsMinimized() && w.IsFocused() {
		w.Hide()
		return
	}
	w.Show()
	w.Restore()
	w.Focus()
}

// InitDesktopIntegrations initializes login-item state, system tray, and optional global shortcut.
// Only called from main() once the desktop app is ready (never in headless unit tests).
func (a *App) InitDesktopIntegrations() {
	a.openAtLogin.Set(mygo.App.OpenAtLogin())
	a.syncTray()
	st := a.settings.Peek()
	a.syncGlobalShortcut(st.GlobalShortcutEnabled, st.GlobalShortcutKey, false)
	if a.bridgeMgr != nil {
		cfg := a.bridgeCfg.Peek()
		_, _ = bastion.EnsureSSHBridgeClientKeyFile(a.store.UserDataDir(), cfg.HostKeySeed)
		a.bridgeMgr.Sync(cfg)
	}
	mygo.Updater.SetPrereleases(st.IncludePrereleases)
	mygo.Updater.ConfirmStart()
	if rb := strings.TrimSpace(mygo.Updater.RolledBack()); rb != "" {
		a.post(func() {
			a.toast("error", "上次更新 v"+rb+" 启动异常，已自动回滚")
		})
	}
	if st.AutoCheckUpdates {
		go func() {
			time.Sleep(4 * time.Second)
			a.checkForUpdates(true)
		}()
	}
}

func (a *App) CleanupDesktopIntegrations() {
	a.mu.Lock()
	hk := a.registeredHotkey
	a.registeredHotkey = ""
	tr := a.tray
	a.tray = nil
	a.mu.Unlock()
	if hk != "" {
		mygo.GlobalShortcut.Unregister(hk)
	}
	if tr != nil {
		tr.Destroy()
	}
	if a.bridgeMgr != nil {
		a.bridgeMgr.StopAll()
	}
}

func (a *App) syncTray() {
	a.mu.RLock()
	w := a.win
	icon := a.trayIcon
	existing := a.tray
	a.mu.RUnlock()
	if w == nil {
		return
	}

	enable := a.settings.Peek().EnableTray
	if !enable {
		if existing != nil {
			existing.SetVisible(false)
		}
		return
	}
	if existing != nil {
		existing.SetVisible(true)
		return
	}
	if len(icon) == 0 {
		return
	}

	privItem := &mygo.MenuItem{
		ID:      "privacy",
		Label:   "隐私模式",
		Type:    mygo.MenuItemCheckbox,
		Checked: a.privacy.Peek().Enabled,
		Click: func(*mygo.MenuItem, *mygo.Window) {
			a.post(a.togglePrivacyMode)
		},
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: "显示运维客户端",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.ShowMainWindow()
			},
		},
		{
			Label: "快速连接",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.ShowMainWindow()
				a.post(func() {
					if a.status.Peek().Connected {
						a.cmdQuery.Set("")
						a.cmdActiveIdx.Set(0)
						a.cmdOpen.Set(true)
					}
				})
			},
		},
		privItem,
		mygo.Separator(),
		{
			Label: "检查更新",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.ShowMainWindow()
				a.post(func() {
					a.checkForUpdates(false)
				})
			},
		},
		{
			Label: "设置",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.ShowMainWindow()
				a.post(func() {
					a.drawerOpen.Set(false)
					a.page.Set(pageSettings)
				})
			},
		},
		mygo.Separator(),
		{
			Label: "退出运维客户端",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				mygo.App.Quit()
			},
		},
	})

	tr, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "moongate-main",
		Icon:    icon,
		ToolTip: "运维客户端",
	})
	if err != nil {
		return
	}
	tr.OnClick(a.toggleMainWindow)
	tr.OnRightClick(func() {
		privItem.SetChecked(a.privacy.Peek().Enabled)
		tr.SetMenu(menu)
		tr.PopUpMenu()
		tr.SetMenu(nil)
	})

	a.mu.Lock()
	a.tray = tr
	a.trayMenu = menu
	a.trayPrivacyItem = privItem
	a.mu.Unlock()
}

func (a *App) pauseGlobalShortcut() {
	a.mu.Lock()
	hk := a.registeredHotkey
	a.registeredHotkey = ""
	a.mu.Unlock()
	if hk != "" {
		mygo.GlobalShortcut.Unregister(hk)
	}
}

func (a *App) syncGlobalShortcut(enabled bool, key string, notifyOnErr bool) {
	a.mu.RLock()
	hasWin := a.win != nil
	a.mu.RUnlock()

	a.pauseGlobalShortcut()
	key = strings.TrimSpace(key)
	if !hasWin || !enabled || key == "" {
		return
	}
	if err := mygo.GlobalShortcut.Register(key, a.toggleMainWindow); err != nil {
		if notifyOnErr {
			a.toast("error", "全局快捷键注册失败: "+err.Error())
		}
		return
	}
	a.mu.Lock()
	a.registeredHotkey = key
	a.mu.Unlock()
}

func (a *App) setOpenAtLogin(enabled bool) {
	a.mu.RLock()
	hasWin := a.win != nil
	a.mu.RUnlock()
	if !hasWin {
		a.openAtLogin.Set(enabled)
		return
	}
	if err := mygo.App.SetOpenAtLogin(enabled); err != nil {
		a.openAtLogin.Set(mygo.App.OpenAtLogin())
		a.toast("error", "设置开机自启失败: "+err.Error())
		return
	}
	a.openAtLogin.Set(mygo.App.OpenAtLogin())
	if enabled {
		a.toast("success", "已开启开机自启")
	} else {
		a.toast("info", "已关闭开机自启")
	}
}

func (a *App) post(fn func()) {
	if a.ctx != nil {
		a.ctx.Post(fn)
		return
	}
	a.mu.RLock()
	w := a.win
	a.mu.RUnlock()
	if w != nil {
		w.Update(fn)
	}
}

func (a *App) toast(kind, msg string) {
	if a.ctx == nil || strings.TrimSpace(msg) == "" {
		return
	}
	t := ui.Toast{Title: msg, Timeout: 3 * time.Second}
	if kind == "error" {
		t.Type = "error"
		t.Timeout = 4500 * time.Millisecond
	}
	a.ctx.AddToast(t)
}

func (a *App) copyText(text, label string) {
	if a.ctx == nil || text == "" {
		return
	}
	a.ctx.Clipboard().SetText(text)
	pc := a.privacy.Peek()
	if pc.Enabled && pc.HideAddress && pc.SafeCopy {
		a.toast("info", "已复制到剪贴板")
		return
	}
	if label == "" {
		label = text
	}
	a.toast("info", "已复制 "+label)
}

func (a *App) updatePrivacy(fn func(p *bastion.PrivacyConfig)) {
	cur := a.privacy.Peek()
	fn(&cur)
	cur = cur.Normalized()
	a.privacy.Set(cur)
	_ = a.store.SetPrivacyConfig(cur)
}

func (a *App) updateSettings(fn func(st *bastion.AppSettings)) {
	prev := a.settings.Peek()
	cur := prev
	fn(&cur)
	cur = cur.Normalized()
	a.settings.Set(cur)
	_ = a.store.SetSettings(cur)

	if cur.AccentColor != prev.AccentColor ||
		cur.ColorScheme != prev.ColorScheme ||
		cur.CustomBg != prev.CustomBg ||
		cur.CustomSidebar != prev.CustomSidebar ||
		cur.CustomSurface != prev.CustomSurface ||
		cur.CustomText != prev.CustomText ||
		cur.UIFont != prev.UIFont ||
		cur.MonoFont != prev.MonoFont ||
		cur.FontScale != prev.FontScale {
		a.applyAppearance()
	}
	if cur.EnableTray != prev.EnableTray {
		a.syncTray()
	}
	if cur.GlobalShortcutEnabled != prev.GlobalShortcutEnabled || cur.GlobalShortcutKey != prev.GlobalShortcutKey {
		a.syncGlobalShortcut(cur.GlobalShortcutEnabled, cur.GlobalShortcutKey, true)
	}
	if cur.IncludePrereleases != prev.IncludePrereleases {
		mygo.Updater.SetPrereleases(cur.IncludePrereleases)
	}
	if cur.HeartbeatSec != prev.HeartbeatSec {
		a.mu.RLock()
		c := a.client
		a.mu.RUnlock()
		if c != nil && a.status.Peek().Connected {
			a.startHeartbeat(c)
		}
	}
}

func (a *App) isCompactRows() bool {
	return a.settings.Get().CompactRows
}

func (a *App) appVersion() string {
	a.mu.RLock()
	hasWin := a.win != nil
	a.mu.RUnlock()
	if hasWin {
		if v := strings.TrimSpace(mygo.App.Version()); v != "" {
			return v
		}
	}
	return "0.4.2"
}

func (a *App) togglePrivacyMode() {
	var enabled bool
	a.updatePrivacy(func(p *bastion.PrivacyConfig) {
		p.Enabled = !p.Enabled
		enabled = p.Enabled
	})
	if enabled {
		a.toast("info", "已开启隐私模式")
	} else {
		a.toast("info", "已关闭隐私模式")
	}
}

func (a *App) hideHostName() bool {
	pc := a.privacy.Get()
	return pc.Enabled && pc.HideHostName
}

func (a *App) hideAddress() bool {
	pc := a.privacy.Get()
	return pc.Enabled && pc.HideAddress
}

func (a *App) hideUsername() bool {
	pc := a.privacy.Get()
	return pc.Enabled && pc.HideUsername
}

func (a *App) hideGroup() bool {
	pc := a.privacy.Get()
	return pc.Enabled && pc.HideGroup
}

func (a *App) safeTooltip(text string, hidden func() bool) func() string {
	return func() string {
		if hidden() {
			return ""
		}
		return text
	}
}

func (a *App) applyTheme(mode string) {
	st := a.settings.Peek()
	light, dark, sb, customMode := buildThemes(st)
	if a.sidebarBg.Peek() != sb {
		a.sidebarBg.Set(sb)
	}
	if a.ctx == nil {
		return
	}
	if customMode {
		a.ctx.SetTheme(light)
		return
	}
	switch mode {
	case "dark":
		a.ctx.SetTheme(dark)
	case "light":
		a.ctx.SetTheme(light)
	default:
		a.ctx.SetThemes(light, dark)
	}
}

func (a *App) isDarkActive() bool {
	st := a.settings.Peek()
	if st.ColorScheme == "custom" {
		if bg, err := s.ParseHex(st.CustomBg); err == nil {
			return colorLuminance(bg) < 130
		}
	}
	return a.themeMode.Peek() == "dark"
}

func (a *App) applyAppearance() {
	st := a.settings.Peek()
	if a.monoFont.Peek() != st.MonoFont {
		a.monoFont.Set(st.MonoFont)
	}
	a.applyTheme(a.themeMode.Peek())
	if a.ctx != nil && st.FontScale > 0 {
		a.ctx.SetZoom(float32(st.FontScale))
	}
}

func (a *App) setThemeMode(mode string) {
	switch mode {
	case "light", "dark", "system":
	default:
		mode = "system"
	}
	a.themeMode.Set(mode)
	a.applyTheme(mode)
	_ = a.store.SetUIPreferences(mode, "")
}

func (a *App) cycleTheme() {
	next := "dark"
	switch a.themeMode.Peek() {
	case "system":
		next = "dark"
	case "dark":
		next = "light"
	default:
		next = "system"
	}
	a.setThemeMode(next)
}

func (a *App) setViewMode(idx int) {
	a.viewMode.Set(idx)
	mode := "table"
	if idx == 1 {
		mode = "cards"
	}
	_ = a.store.SetUIPreferences("", mode)
}

// View is the root MyGo native UI entry point mounted into the window.
func (a *App) View() {
	a.ctx = ui.Current()
	a.applyAppearance()

	// Global keyboard shortcuts
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		if a.cmdOpen.Peek() {
			a.cmdOpen.Set(false)
			return
		}
		if !a.status.Peek().Connected {
			a.toast("info", "请先连接堡垒机")
			return
		}
		a.cmdQuery.Set("")
		a.cmdActiveIdx.Set(0)
		a.cmdOpen.Set(true)
	})
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyP, a.togglePrivacyMode)
	ui.Shortcut(ui.Cmd, ui.KeyR, func() {
		if a.status.Peek().Connected {
			a.refreshAllData(true)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() {
		a.drawerOpen.Set(false)
		a.page.Set(pageSettings)
	})

	// Auto-connect active profile once right after initial mount
	if a.autoConnect {
		a.ctx.Post(func() {
			profs := a.profiles.Peek()
			activeID := a.selectedProfID.Peek()
			if activeID == "" && len(profs) > 0 {
				activeID = profs[0].ID
				a.selectedProfID.Set(activeID)
			}
			if activeID != "" && a.settings.Peek().AutoConnectLast {
				a.connectProfile(activeID, "")
			} else if activeID == "" {
				a.page.Set(pageProfiles)
			}
		})
	}

	ui.Row().Style(stShell).Children(func() {
		a.renderSidebar()
		ui.Box().Style(stMainCol).Children(func() {
			ui.DynamicOn(a.page.Get, func(p pageKey) {
				switch p {
				case pageBridge:
					a.renderBridgePage()
				case pageTools:
					a.renderToolsPage()
				case pageProfiles:
					a.renderProfilesPage()
				case pageSettings:
					a.renderSettingsPage()
				default:
					a.renderAssetsPage()
				}
			})
		})
	})

	// Overlays: right connection drawer, Ctrl+K quick-launcher, modals
	a.renderDrawerOverlay()
	a.renderCommandPaletteOverlay()
	a.renderModalsOverlay()
}

// ---- Filtering & Computed Data ----

func (a *App) computeDisplayedAssets() []bastion.ResourceItem {
	f := a.filter.Get()
	q := strings.ToLower(strings.TrimSpace(a.searchQuery.Get()))
	pf := a.protoFilter.Get()
	all := a.allResources.Get()

	var list []bastion.ResourceItem
	switch f.Kind {
	case "history":
		byID := make(map[int]bastion.ResourceItem, len(all))
		for _, r := range all {
			byID[r.ResourceID] = r
		}
		seen := map[int]bool{}
		for _, h := range a.history.Get() {
			if seen[h.ResourceID] {
				continue
			}
			seen[h.ResourceID] = true
			if r, ok := byID[h.ResourceID]; ok {
				list = append(list, r)
			}
		}
	case "group", "custom":
		list = a.groupResources.Get()
	default:
		list = all
	}

	if q != "" {
		base := list
		if f.Kind != "all" {
			base = all
		}
		tokens := strings.Fields(q)
		filtered := make([]bastion.ResourceItem, 0, len(base))
		for _, r := range base {
			hay := buildResourceSearchHay(r)
			ok := true
			for _, tk := range tokens {
				if !strings.Contains(hay, tk) {
					ok = false
					break
				}
			}
			if ok {
				filtered = append(filtered, r)
			}
		}
		list = filtered
	}

	if pf != 0 {
		want := ""
		switch pf {
		case 1:
			want = "ssh"
		case 2:
			want = "db"
		case 3:
			want = "rdp"
		}
		filtered := make([]bastion.ResourceItem, 0, len(list))
		for _, r := range list {
			for _, sv := range r.Services {
				if getProtocolVisual(sv.ServiceType).Group == want {
					filtered = append(filtered, r)
					break
				}
			}
		}
		list = filtered
	}

	return list
}

func buildResourceSearchHay(r bastion.ResourceItem) string {
	var b strings.Builder
	b.WriteString(r.ResourceName)
	b.WriteByte(' ')
	b.WriteString(r.GroupName)
	for _, ip := range r.IPs {
		b.WriteByte(' ')
		b.WriteString(ip)
	}
	for _, d := range r.Domains {
		b.WriteByte(' ')
		b.WriteString(d)
	}
	for _, sv := range r.Services {
		b.WriteByte(' ')
		b.WriteString(sv.ServiceName)
		b.WriteByte(' ')
		b.WriteString(getProtocolVisual(sv.ServiceType).Label)
	}
	return strings.ToLower(b.String())
}

func (a *App) computeCommandEntries() []commandEntry {
	q := strings.ToLower(strings.TrimSpace(a.cmdQuery.Get()))
	tokens := strings.Fields(q)
	all := a.allResources.Get()
	hist := a.history.Get()

	recentRank := make(map[int]int, len(hist))
	for i, h := range hist {
		if _, exists := recentRank[h.ResourceID]; !exists {
			recentRank[h.ResourceID] = i
		}
	}

	sorted := append([]bastion.ResourceItem(nil), all...)
	slices.SortStableFunc(sorted, func(x, y bastion.ResourceItem) int {
		rx, okx := recentRank[x.ResourceID]
		if !okx {
			rx = 99999
		}
		ry, oky := recentRank[y.ResourceID]
		if !oky {
			ry = 99999
		}
		return rx - ry
	})

	var out []commandEntry
	for _, r := range sorted {
		ip := a.resourceAddr(r)
		for _, sv := range r.Services {
			pv := getProtocolVisual(sv.ServiceType)
			hay := strings.ToLower(r.ResourceName + " " + r.GroupName + " " + ip + " " +
				strings.Join(r.IPs, " ") + " " + strings.Join(r.Domains, " ") + " " +
				sv.ServiceName + " " + pv.Label)
			match := true
			for _, tk := range tokens {
				if !strings.Contains(hay, tk) {
					match = false
					break
				}
			}
			if match {
				out = append(out, commandEntry{Resource: r, Service: sv, IP: ip})
				if len(out) >= 24 {
					return out
				}
			}
		}
	}
	return out
}

func (a *App) resourceAddr(r bastion.ResourceItem) string {
	ips := a.selectedIPs.Get()
	if chosen := ips[r.ResourceID]; chosen != "" {
		return chosen
	}
	if len(r.IPs) > 0 {
		return r.IPs[0]
	}
	if len(r.Domains) > 0 {
		return r.Domains[0]
	}
	return ""
}

func (a *App) resourceAddrPeek(r bastion.ResourceItem) string {
	ips := a.selectedIPs.Peek()
	if chosen := ips[r.ResourceID]; chosen != "" {
		return chosen
	}
	if len(r.IPs) > 0 {
		return r.IPs[0]
	}
	if len(r.Domains) > 0 {
		return r.Domains[0]
	}
	return ""
}

func (a *App) setResourceAddr(resID int, addr string) {
	cur := a.selectedIPs.Peek()
	next := make(map[int]string, len(cur)+1)
	for k, v := range cur {
		next[k] = v
	}
	next[resID] = addr
	a.selectedIPs.Set(next)
}

func (a *App) compatibleTools(serviceType int) []bastion.LocalToolConfig {
	all := a.localTools.Get()
	var out []bastion.LocalToolConfig
	for _, t := range all {
		if t.SupportsServiceType(serviceType) {
			out = append(out, t)
		}
	}
	return out
}

func (a *App) compatibleToolsPeek(serviceType int) []bastion.LocalToolConfig {
	all := a.localTools.Peek()
	var out []bastion.LocalToolConfig
	for _, t := range all {
		if t.SupportsServiceType(serviceType) {
			out = append(out, t)
		}
	}
	return out
}

func (a *App) defaultToolFor(serviceType int) *bastion.LocalToolConfig {
	compat := a.compatibleTools(serviceType)
	prefs := a.preferredKeys.Get()
	prefKey := prefs[strconv.Itoa(serviceType)]
	for i := range compat {
		if compat[i].Key == prefKey && compat[i].IsReady() {
			return &compat[i]
		}
	}
	for i := range compat {
		if compat[i].IsReady() {
			return &compat[i]
		}
	}
	return nil
}

func primaryServiceTypeForTool(t bastion.LocalToolConfig) int {
	switch t.Category {
	case "terminal":
		return 16
	case "database":
		if t.SupportsServiceType(8) {
			return 8
		}
		if len(t.ServiceTypes) > 0 {
			return t.ServiceTypes[0]
		}
		return 8
	case "file":
		return 1
	case "desktop":
		return 15
	default:
		if len(t.ServiceTypes) > 0 {
			return t.ServiceTypes[0]
		}
		return 16
	}
}

// ---- Backend Operations ----

func (a *App) activeClient() (*bastion.Client, error) {
	a.mu.RLock()
	c := a.client
	a.mu.RUnlock()
	if c == nil || !a.status.Peek().Connected {
		return nil, errors.New("尚未登录堡垒机")
	}
	return c, nil
}

func (a *App) stopHeartbeat() {
	a.mu.Lock()
	if a.stopHB != nil {
		close(a.stopHB)
		a.stopHB = nil
	}
	a.mu.Unlock()
}

func (a *App) startHeartbeat(c *bastion.Client) {
	a.stopHeartbeat()
	stop := make(chan struct{})
	a.mu.Lock()
	a.stopHB = stop
	a.mu.Unlock()

	sec := a.settings.Peek().HeartbeatSec
	if sec < 5 {
		sec = 10
	}
	go func() {
		ticker := time.NewTicker(time.Duration(sec) * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				err := c.Heartbeat()
				a.mu.RLock()
				same := a.client == c
				a.mu.RUnlock()
				if !same {
					return
				}
				now := time.Now().Unix()
				a.post(func() {
					st := a.status.Peek()
					if err != nil {
						st.LastError = err.Error()
						if errors.Is(err, bastion.ErrSessionExpired) {
							st.Connected = false
						}
					} else {
						st.Connected = true
						st.LastError = ""
						st.LastHeartbeatAt = now
					}
					a.status.Set(st)
					a.activeSessionSec.Set(now)
				})
			}
		}
	}()
}

func (a *App) connectProfile(profileID, captcha string) {
	p, ok := a.store.GetProfile(profileID)
	if !ok {
		a.toast("error", "未找到指定的堡垒机配置")
		return
	}
	if p.Password == "" {
		a.toast("error", "请先编辑并填写密码")
		a.openEditProfileModal(p)
		return
	}

	a.stopHeartbeat()
	a.selectedProfID.Set(p.ID)
	a.status.Set(bastion.SessionStatus{
		Connecting:  true,
		ProfileID:   p.ID,
		ProfileName: p.Name,
		BaseURL:     p.BaseURL,
		Username:    p.Username,
	})

	go func() {
		a.mu.Lock()
		var c *bastion.Client
		var err error
		if captcha != "" && a.client != nil && a.captchaProfID == p.ID {
			c = a.client
		} else {
			c, err = bastion.NewClient(p.BaseURL)
			if err == nil {
				a.client = c
			}
		}
		a.mu.Unlock()
		if err != nil {
			a.post(func() {
				a.status.Set(bastion.SessionStatus{ProfileID: p.ID, ProfileName: p.Name, LastError: err.Error()})
				a.toast("error", err.Error())
			})
			return
		}

		needCap, needExt, err := c.Login(p.Username, p.Password, captcha)
		if err != nil {
			var capBytes []byte
			if needCap {
				if dataURL, ferr := c.FetchCaptcha(); ferr == nil {
					capBytes = decodeDataURLPNG(dataURL)
				}
			}
			a.post(func() {
				a.status.Set(bastion.SessionStatus{
					ProfileID:   p.ID,
					ProfileName: p.Name,
					BaseURL:     c.BaseURL(),
					Username:    p.Username,
					LastError:   err.Error(),
					NeedCaptcha: needCap,
					NeedExtAuth: needExt,
				})
				if needCap {
					a.captchaProfID = p.ID
					a.captchaCode.Set("")
					a.captchaErr.Set(err.Error())
					if len(capBytes) > 0 {
						if bmp, derr := ui.DecodeBitmap(capBytes); derr == nil {
							a.captchaBitmap.Set(bmp)
						}
					}
					a.captchaOpen.Set(true)
				} else {
					a.toast("error", err.Error())
				}
			})
			return
		}

		_ = a.store.SetActiveProfileID(p.ID)
		now := time.Now().Unix()
		profs := a.store.ListProfiles()

		go func() {
			_, _ = a.launcher.EnsureRuntime(c)
		}()

		a.post(func() {
			a.captchaOpen.Set(false)
			a.profiles.Set(profs)
			a.status.Set(bastion.SessionStatus{
				Connected:       true,
				ProfileID:       p.ID,
				ProfileName:     p.Name,
				BaseURL:         c.BaseURL(),
				Username:        p.Username,
				LastHeartbeatAt: now,
			})
			a.activeSessionSec.Set(now)
			if pc := a.privacy.Peek(); pc.Enabled && pc.HideHostName {
				a.toast("success", "已连接堡垒机")
			} else {
				a.toast("success", "已连接 "+p.Name)
			}
			a.startHeartbeat(c)
			a.refreshAllData(false)
		})
	}()
}

func (a *App) refreshCaptcha() {
	a.mu.RLock()
	c := a.client
	a.mu.RUnlock()
	if c == nil {
		return
	}
	go func() {
		if dataURL, err := c.FetchCaptcha(); err == nil {
			if raw := decodeDataURLPNG(dataURL); len(raw) > 0 {
				a.post(func() {
					if bmp, derr := ui.DecodeBitmap(raw); derr == nil {
						a.captchaBitmap.Set(bmp)
					}
				})
			}
		}
	}()
}

func decodeDataURLPNG(dataURL string) []byte {
	idx := strings.Index(dataURL, ",")
	if idx < 0 {
		return nil
	}
	b, _ := base64.StdEncoding.DecodeString(dataURL[idx+1:])
	return b
}

func (a *App) disconnect() {
	a.stopBatchConnect()
	a.stopHeartbeat()
	a.mu.Lock()
	a.client = nil
	a.mu.Unlock()
	a.status.Set(bastion.SessionStatus{})
	a.groups.Set([]bastion.ResourceGroup{})
	a.customGroups.Set([]bastion.ResourceGroup{})
	a.history.Set([]bastion.AccessHistoryItem{})
	a.allResources.Set([]bastion.ResourceItem{})
	a.groupResources.Set([]bastion.ResourceItem{})
	a.batchMode.Set(false)
	a.batchSelected.Set(map[int]bool{})
	a.drawerOpen.Set(false)
	a.toast("info", "已断开")
}

func (a *App) refreshAllData(notify bool) {
	c, err := a.activeClient()
	if err != nil {
		return
	}
	a.loadingAssets.Set(true)
	f := a.filter.Peek()

	go func() {
		var (
			wg       sync.WaitGroup
			groups   []bastion.ResourceGroup
			custom   []bastion.ResourceGroup
			history  []bastion.AccessHistoryItem
			allRes   []bastion.ResourceItem
			groupRes []bastion.ResourceItem
			gErr     error
		)
		wg.Add(4)
		go func() {
			defer wg.Done()
			groups, gErr = c.GetResourceGroups()
		}()
		go func() {
			defer wg.Done()
			custom, _ = c.GetCustomResourceGroups()
		}()
		go func() {
			defer wg.Done()
			history, _ = c.GetAccessHistory()
		}()
		go func() {
			defer wg.Done()
			for page := 1; page <= 20; page++ {
				res, err := c.SearchResources("", page, 50)
				if err != nil {
					break
				}
				allRes = append(allRes, res.Data...)
				if len(res.Data) == 0 || (res.Page.Count > 0 && len(allRes) >= res.Page.Count) || len(res.Data) < 50 {
					break
				}
			}
		}()
		if f.Kind == "group" || f.Kind == "custom" {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if f.Kind == "group" {
					if pg, err := c.GetResources(f.ID, 1, 100); err == nil {
						groupRes = pg.Data
					}
				} else {
					if pg, err := c.GetCustomResources(f.ID, 1, 100); err == nil {
						groupRes = pg.Data
					}
				}
			}()
		}
		wg.Wait()

		a.post(func() {
			a.loadingAssets.Set(false)
			if gErr != nil {
				a.toast("error", gErr.Error())
				return
			}
			groupByID := make(map[int]string, len(groups))
			for _, g := range groups {
				if strings.TrimSpace(g.Name) != "" {
					groupByID[g.ID] = strings.TrimSpace(g.Name)
				}
			}
			for i := range allRes {
				if strings.TrimSpace(allRes[i].GroupName) == "" {
					if gName, ok := groupByID[allRes[i].GroupID]; ok {
						allRes[i].GroupName = gName
					}
				}
			}
			a.groups.Set(groups)
			a.customGroups.Set(custom)
			a.history.Set(history)
			a.allResources.Set(allRes)
			if f.Kind == "group" || f.Kind == "custom" {
				a.groupResources.Set(groupRes)
			}
			if updatedCfg, changed := a.store.BackfillSSHBridgeGroupNames(a.status.Peek().ProfileID, allRes); changed {
				a.bridgeCfg.Set(updatedCfg)
			}
			if notify {
				a.toast("info", "已刷新")
			}
		})
	}()
}

func (a *App) selectFilter(f filterState) {
	a.page.Set(pageAssets)
	a.searchQuery.Set("")
	a.filter.Set(f)

	if f.Kind != "group" && f.Kind != "custom" {
		return
	}
	c, err := a.activeClient()
	if err != nil {
		return
	}
	a.loadingAssets.Set(true)
	go func() {
		var list []bastion.ResourceItem
		var ferr error
		if f.Kind == "group" {
			pg, err := c.GetResources(f.ID, 1, 100)
			ferr = err
			list = pg.Data
		} else {
			pg, err := c.GetCustomResources(f.ID, 1, 100)
			ferr = err
			list = pg.Data
		}
		a.post(func() {
			a.loadingAssets.Set(false)
			if ferr != nil {
				// Fallback to local groupName filter
				if f.Kind == "group" {
					var fallback []bastion.ResourceItem
					for _, r := range a.allResources.Peek() {
						if r.GroupName == f.Name {
							fallback = append(fallback, r)
						}
					}
					a.groupResources.Set(fallback)
				}
				return
			}
			a.groupResources.Set(list)
		})
	}()
}

func (a *App) refreshSidebarHistory() {
	c, err := a.activeClient()
	if err != nil {
		return
	}
	go func() {
		if hist, err := c.GetAccessHistory(); err == nil {
			a.post(func() { a.history.Set(hist) })
		}
	}()
}

// ---- Connection Drawer & Launch ----

func (a *App) openDrawer(res bastion.ResourceItem, svc bastion.ServiceBrief) {
	c, err := a.activeClient()
	if err != nil {
		a.toast("error", err.Error())
		return
	}
	resCopy := res
	svcCopy := svc
	a.cmdOpen.Set(false)
	a.page.Set(pageAssets)
	a.drawerResource.Set(&resCopy)
	a.drawerService.Set(&svcCopy)
	a.drawerDetail.Set(nil)
	a.drawerLoading.Set(true)
	a.drawerOpen.Set(true)

	go func() {
		detail, err := c.GetService(svcCopy.ServiceID)
		a.post(func() {
			a.drawerLoading.Set(false)
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			d := detail
			a.drawerDetail.Set(&d)

			// Pick default account
			var usable []bastion.ServiceAccount
			for _, acc := range d.Accounts {
				if !(acc.IsPrivileged && acc.OnlySwitchFromNormal) {
					usable = append(usable, acc)
				}
			}
			pickedAcc := ""
			if d.LastAccess != nil && d.LastAccess.AccountID != "" {
				for _, acc := range usable {
					if acc.ID == d.LastAccess.AccountID {
						pickedAcc = acc.ID
						break
					}
				}
			}
			if pickedAcc == "" && len(usable) > 0 {
				pickedAcc = usable[0].ID
			} else if pickedAcc == "" && d.CustomAccountSwitch {
				pickedAcc = "0"
			}
			a.drawerAccountID.Set(pickedAcc)
			a.drawerParamIdx.Set(0)
			a.drawerCustomUser.Set("")
			a.drawerCustomPass.Set("")
			a.drawerCustomSave.Set(false)

			// Pick default client tool
			var compat []bastion.LocalToolConfig
			for _, t := range a.localTools.Peek() {
				if t.SupportsServiceType(svcCopy.ServiceType) {
					compat = append(compat, t)
				}
			}
			prefKey := a.preferredKeys.Peek()[strconv.Itoa(svcCopy.ServiceType)]
			preferProxy := a.settings.Peek().DefaultToolMode == "proxy" && len(d.ProxyTools) > 0
			if !preferProxy && len(compat) > 0 {
				a.drawerToolType.Set(2)
				chosenKey := ""
				for _, t := range compat {
					if t.Key == prefKey && t.IsReady() {
						chosenKey = t.Key
						break
					}
				}
				if chosenKey == "" {
					for _, t := range compat {
						if t.IsReady() {
							chosenKey = t.Key
							break
						}
					}
				}
				a.drawerLocalKey.Set(chosenKey)
				if len(d.ProxyTools) > 0 {
					a.drawerProxyID.Set(d.ProxyTools[0].ID)
				} else {
					a.drawerProxyID.Set(0)
				}
			} else if len(d.ProxyTools) > 0 {
				a.drawerToolType.Set(1)
				a.drawerLocalKey.Set("")
				a.drawerProxyID.Set(d.ProxyTools[0].ID)
			} else {
				a.drawerToolType.Set(2)
				a.drawerLocalKey.Set("")
				a.drawerProxyID.Set(0)
			}

			// RDP defaults from user settings, overridden by server last-access history
			appSet := a.settings.Peek()
			rdpSize := appSet.RDPDefaultSize
			rdpMode := appSet.RDPDefaultMode
			rdpClip := d.RDPClipboard && appSet.RDPDefaultClip
			rdpDisk := d.RDPDisk && appSet.RDPDefaultDisk
			drives := append([]string(nil), appSet.RDPDefaultDrive...)
			if len(drives) == 0 {
				drives = []string{"C"}
			}
			if d.LastAccess != nil {
				if v := d.LastAccess.Params["size"]; v != "" {
					rdpSize = v
				}
				if v := d.LastAccess.Params["loginas"]; v != "" {
					rdpMode = v
				}
				if d.LastAccess.Params["cliprdr"] == "0" {
					rdpClip = false
				}
				if d.RDPDisk && d.LastAccess.Params["rdpdr"] == "1" {
					rdpDisk = true
				}
				if direct := d.LastAccess.Params["direct"]; direct != "" {
					var parts []string
					for _, s := range strings.Split(direct, ";") {
						if s != "" {
							parts = append(parts, s)
						}
					}
					if len(parts) > 0 {
						drives = parts
					}
				}
			}
			a.drawerRDPSize.Set(rdpSize)
			a.drawerRDPMode.Set(rdpMode)
			a.drawerRDPClip.Set(rdpClip)
			a.drawerRDPDisk.Set(rdpDisk)
			a.drawerRDPDrives.Set(drives)
		})
	}()
}

func (a *App) quickConnect(res bastion.ResourceItem, svc bastion.ServiceBrief, explicitToolKey string) {
	c, err := a.activeClient()
	if err != nil {
		a.toast("error", err.Error())
		return
	}
	ip := a.resourceAddrPeek(res)
	if ip == "" {
		a.toast("error", "无可用地址")
		return
	}
	a.cmdOpen.Set(false)

	go func() {
		detail, err := c.GetService(svc.ServiceID)
		if err != nil {
			a.post(func() { a.toast("error", err.Error()) })
			return
		}

		// Choose account
		var chosenAcc *bastion.ServiceAccount
		if detail.LastAccess != nil && detail.LastAccess.AccountID != "" {
			for i := range detail.Accounts {
				if detail.Accounts[i].ID == detail.LastAccess.AccountID {
					chosenAcc = &detail.Accounts[i]
					break
				}
			}
		}
		if chosenAcc == nil {
			for i := range detail.Accounts {
				if !(detail.Accounts[i].IsPrivileged && detail.Accounts[i].OnlySwitchFromNormal) {
					chosenAcc = &detail.Accounts[i]
					break
				}
			}
		}
		if chosenAcc == nil && len(detail.Accounts) > 0 {
			chosenAcc = &detail.Accounts[0]
		}
		if chosenAcc == nil {
			a.post(func() {
				a.toast("error", "无可用从账号")
				a.openDrawer(res, svc)
			})
			return
		}

		var accParams []bastion.AccountParamKV
		if len(chosenAcc.ParamGroups) > 0 {
			accParams = chosenAcc.ParamGroups[0]
		}

		// Choose pure-local tool
		allLocal := a.store.ListLocalToolConfigs()
		var chosenTool *bastion.LocalToolConfig
		if strings.TrimSpace(explicitToolKey) != "" {
			for i := range allLocal {
				if allLocal[i].Key == explicitToolKey && allLocal[i].IsReady() {
					chosenTool = &allLocal[i]
					break
				}
			}
		}
		if chosenTool == nil {
			prefKey := a.store.PreferredToolKeys()[strconv.Itoa(svc.ServiceType)]
			if prefKey != "" {
				for i := range allLocal {
					if allLocal[i].Key == prefKey && allLocal[i].SupportsServiceType(svc.ServiceType) && allLocal[i].IsReady() {
						chosenTool = &allLocal[i]
						break
					}
				}
			}
		}
		if chosenTool == nil {
			for i := range allLocal {
				if allLocal[i].SupportsServiceType(svc.ServiceType) && allLocal[i].IsReady() {
					chosenTool = &allLocal[i]
					break
				}
			}
		}

		appSet := a.settings.Peek()
		req := bastion.ConnectRequest{
			ServerName:    res.ResourceName,
			ResourceIP:    ip,
			ServiceID:     svc.ServiceID,
			ServiceType:   svc.ServiceType,
			AccountID:     chosenAcc.ID,
			AccountParams: accParams,
			ScreenSize:    appSet.RDPDefaultSize,
			AccMode:       appSet.RDPDefaultMode,
			RDPClipboard:  detail.RDPClipboard && appSet.RDPDefaultClip,
			RDPDisk:       detail.RDPDisk && appSet.RDPDefaultDisk,
		}
		if req.RDPDisk {
			req.DiskMap = appSet.RDPDefaultDrive
		}
		preferProxy := strings.TrimSpace(explicitToolKey) == "" && appSet.DefaultToolMode == "proxy" && len(detail.ProxyTools) > 0
		if preferProxy || chosenTool == nil {
			if len(detail.ProxyTools) > 0 {
				req.ToolType = 1
				req.ToolID = detail.ProxyTools[0].ID
			} else {
				a.post(func() {
					a.toast("error", "请先配置本地应用路径")
					a.openDrawer(res, svc)
				})
				return
			}
		} else {
			req.ToolType = 2
			req.LocalToolKey = chosenTool.Key
		}

		msg, err := a.executeConnect(c, req, &detail)
		a.post(func() {
			if err != nil {
				a.toast("error", err.Error())
				a.openDrawer(res, svc)
				return
			}
			a.toast("success", msg)
			a.refreshSidebarHistory()
		})
	}()
}

func (a *App) connectFromDrawer() {
	c, err := a.activeClient()
	if err != nil {
		a.toast("error", err.Error())
		return
	}
	res := a.drawerResource.Peek()
	svc := a.drawerService.Peek()
	detail := a.drawerDetail.Peek()
	if res == nil || svc == nil || detail == nil {
		return
	}
	accID := a.drawerAccountID.Peek()
	if accID == "" {
		a.toast("error", "请选择从账号")
		return
	}
	toolType := a.drawerToolType.Peek()
	localKey := a.drawerLocalKey.Peek()
	proxyID := a.drawerProxyID.Peek()
	if toolType == 2 && localKey == "" {
		a.toast("error", "请选择本地应用")
		return
	}
	if toolType == 1 && proxyID == 0 {
		a.toast("error", "请选择应用发布工具")
		return
	}

	var accParams []bastion.AccountParamKV
	for _, acc := range detail.Accounts {
		if acc.ID == accID {
			idx := a.drawerParamIdx.Peek()
			if idx >= 0 && idx < len(acc.ParamGroups) {
				accParams = acc.ParamGroups[idx]
			}
			break
		}
	}

	req := bastion.ConnectRequest{
		ServerName:    res.ResourceName,
		ResourceIP:    a.resourceAddrPeek(*res),
		ServiceID:     svc.ServiceID,
		ServiceType:   svc.ServiceType,
		AccountID:     accID,
		ToolType:      toolType,
		ToolID:        proxyID,
		LocalToolKey:  localKey,
		AccountParams: accParams,
		ScreenSize:    a.drawerRDPSize.Peek(),
		AccMode:       a.drawerRDPMode.Peek(),
		RDPClipboard:  a.drawerRDPClip.Peek(),
		RDPDisk:       a.drawerRDPDisk.Peek(),
	}
	if req.RDPDisk {
		req.DiskMap = a.drawerRDPDrives.Peek()
	}
	if accID == "0" {
		req.AccountName = a.drawerCustomUser.Peek()
		req.AccountPassword = a.drawerCustomPass.Peek()
		req.SaveAccount = a.drawerCustomSave.Peek()
	}

	a.connecting.Set(true)
	detailCopy := *detail
	go func() {
		msg, err := a.executeConnect(c, req, &detailCopy)
		a.post(func() {
			a.connecting.Set(false)
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			a.toast("success", msg)
			a.refreshSidebarHistory()
		})
	}()
}

func (a *App) executeConnect(c *bastion.Client, req bastion.ConnectRequest, detail *bastion.ServiceDetail) (string, error) {
	msg, _, err := a.executeConnectTracked(c, req, detail, "")
	return msg, err
}

func (a *App) executeConnectTracked(c *bastion.Client, req bastion.ConnectRequest, detail *bastion.ServiceDetail, bridgeJobID string) (string, string, error) {
	if req.ToolType == 0 {
		req.ToolType = 2
	}
	if req.ToolType == 1 {
		param, _, err := c.GetParameter(req)
		if err != nil {
			return "", "", err
		}
		exeName, err := a.launcher.LaunchAppProxy(c, param)
		if err != nil {
			return "", "", err
		}
		return fmt.Sprintf("已通过 %s 启动 %s", exeName, req.ResourceIP), "", nil
	}

	tool, ok := a.store.GetLocalToolConfig(req.LocalToolKey)
	if !ok {
		return "", "", fmt.Errorf("未找到本地工具: %s", req.LocalToolKey)
	}
	if !tool.IsReady() {
		return "", "", fmt.Errorf("工具「%s」尚未配置本机路径", tool.Name)
	}

	if detail == nil {
		d, _ := c.GetService(req.ServiceID)
		detail = &d
	}
	req.ToolID = pickServerCarrierToolID(req.ServiceType, detail.LocalTools)

	param, _, err := c.GetParameter(req)
	if err != nil {
		return "", "", err
	}

	accDisplay := req.AccountName
	if accDisplay == "" {
		for _, acc := range detail.Accounts {
			if acc.ID == req.AccountID {
				accDisplay = strings.TrimSpace(strings.TrimSuffix(acc.Name, "*"))
				break
			}
		}
	}

	meta := bastion.BridgeJob{
		ID:          bridgeJobID,
		ServerName:  req.ServerName,
		ServerIP:    req.ResourceIP,
		ServiceType: req.ServiceType,
		DBType:      bastion.DBXTypeForServiceType(req.ServiceType),
		Database:    extractDatabaseFromParams(req.AccountParams),
		Username:    accDisplay,
	}

	if _, err := a.launcher.LaunchLocalTool(c, param, tool, meta); err != nil {
		return "", "", err
	}
	if pc := a.privacy.Peek(); pc.Enabled && pc.HideAddress {
		return fmt.Sprintf("已通过 %s 发起连接", tool.Name), tool.Mode, nil
	}
	return fmt.Sprintf("已通过 %s 连接 %s", tool.Name, req.ResourceIP), tool.Mode, nil
}

func pickServerCarrierToolID(serviceType int, serverTools []bastion.LocalTool) int {
	switch serviceType {
	case 16, 2, 10:
		return 1
	case 15, 17:
		return 5
	}
	for _, t := range serverTools {
		if strings.TrimSpace(t.ToolPath) != "" {
			return t.ToolID
		}
	}
	if len(serverTools) > 0 {
		return serverTools[0].ToolID
	}
	switch serviceType {
	case 8:
		return 20
	case 4:
		return 15
	case 25:
		return 16
	case 3:
		return 22
	case 1:
		return 3
	default:
		return 1
	}
}

func extractDatabaseFromParams(params []bastion.AccountParamKV) string {
	for _, kv := range params {
		k := strings.ToLower(strings.TrimSpace(kv.Key))
		if k == "dbname" || k == "service_name" || k == "sid" || k == "database" {
			if strings.TrimSpace(kv.Value) != "" {
				return strings.TrimSpace(kv.Value)
			}
		}
	}
	return ""
}

// ---- Tool & Profile CRUD ----

func (a *App) autoSaveToolPath(key, nextPath string) {
	trimmed := strings.TrimSpace(nextPath)
	var curName string
	for _, t := range a.localTools.Peek() {
		if t.Key == key {
			curName = t.Name
			if strings.TrimSpace(t.Path) == trimmed {
				return
			}
			break
		}
	}
	if err := a.store.SetLocalToolPath(key, trimmed); err != nil {
		a.toast("error", err.Error())
		return
	}
	a.localTools.Set(a.store.ListLocalToolConfigs())
	if trimmed != "" {
		a.toast("success", "已保存 "+curName)
	} else {
		a.toast("info", "已清空 "+curName)
	}
}

func (a *App) browseToolExecutable(key, name string) {
	a.mu.RLock()
	w := a.win
	a.mu.RUnlock()

	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: w,
			Title:  "选择 " + name,
			Filters: []mygo.FileFilter{
				{Name: "可执行文件 (*.exe)", Extensions: []string{"exe"}},
				{Name: "所有文件", Extensions: []string{"*"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.post(func() {
			a.autoSaveToolPath(key, paths[0])
		})
	}()
}

func (a *App) redetectLocalTools() {
	go func() {
		tools, err := a.store.RedetectLocalTools()
		a.post(func() {
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			a.localTools.Set(tools)
			a.toast("success", "扫描完成")
		})
	}()
}

func (a *App) setPreferredForServiceType(serviceType int, toolKey string) {
	cur := a.preferredKeys.Peek()[strconv.Itoa(serviceType)]
	next := toolKey
	if cur == toolKey {
		next = ""
	}
	if err := a.store.SetPreferredToolKey(strconv.Itoa(serviceType), next); err != nil {
		a.toast("error", err.Error())
		return
	}
	a.preferredKeys.Set(a.store.PreferredToolKeys())
	if next != "" {
		a.toast("success", "已设为默认")
	} else {
		a.toast("info", "已取消默认")
	}
}

func (a *App) setToolAsCategoryDefault(t bastion.LocalToolConfig) {
	if !t.IsReady() {
		return
	}
	types := t.ServiceTypes
	if t.Category == "file" {
		types = []int{primaryServiceTypeForTool(t)}
	}
	for _, st := range types {
		_ = a.store.SetPreferredToolKey(strconv.Itoa(st), t.Key)
	}
	a.preferredKeys.Set(a.store.PreferredToolKeys())
	a.toast("success", "已设 "+t.Name+" 为默认")
}

func (a *App) openAddProfileModal() {
	a.profileModal.Set(&profileModalDraft{
		Mode:         "add",
		Name:         ui.NewSignal(""),
		BaseURL:      ui.NewSignal("https://"),
		Username:     ui.NewSignal(""),
		Password:     ui.NewSignal(""),
		ShowPassword: ui.NewSignal(false),
		Saving:       ui.NewSignal(false),
	})
}

func (a *App) openEditProfileModal(p bastion.Profile) {
	a.profileModal.Set(&profileModalDraft{
		Mode:         "edit",
		ID:           p.ID,
		Name:         ui.NewSignal(p.Name),
		BaseURL:      ui.NewSignal(p.BaseURL),
		Username:     ui.NewSignal(p.Username),
		Password:     ui.NewSignal(""),
		ShowPassword: ui.NewSignal(false),
		Saving:       ui.NewSignal(false),
	})
}

func (a *App) saveProfileFromModal(andConnect bool) {
	m := a.profileModal.Peek()
	if m == nil {
		return
	}
	baseURL := strings.TrimSpace(m.BaseURL.Peek())
	user := strings.TrimSpace(m.Username.Peek())
	name := strings.TrimSpace(m.Name.Peek())
	if baseURL == "" || baseURL == "https://" {
		a.toast("error", "请填写堡垒机地址")
		return
	}
	if user == "" {
		a.toast("error", "请填写用户名")
		return
	}
	if name == "" {
		name = baseURL
	}
	m.Saving.Set(true)
	saved, err := a.store.SaveProfile(bastion.Profile{
		ID:       m.ID,
		Name:     name,
		BaseURL:  baseURL,
		Username: user,
		Password: m.Password.Peek(),
	})
	if err != nil {
		m.Saving.Set(false)
		a.toast("error", err.Error())
		return
	}
	a.profiles.Set(a.store.ListProfiles())
	a.profileModal.Set(nil)
	a.toast("success", "已保存 "+saved.Name)
	if andConnect {
		a.page.Set(pageAssets)
		a.connectProfile(saved.ID, "")
	}
}

func (a *App) deleteProfile(p bastion.Profile) {
	a.deleteConfirm.Set(&deleteConfirmState{
		Title:   "删除堡垒机",
		Message: fmt.Sprintf("确定删除配置「%s」？", p.Name),
		OnOK: func() {
			if a.status.Peek().ProfileID == p.ID {
				a.disconnect()
			}
			_ = a.store.DeleteProfile(p.ID)
			profs := a.store.ListProfiles()
			a.profiles.Set(profs)
			a.selectedProfID.Set(a.store.ActiveProfileID())
			a.toast("success", "已删除")
		},
	})
}

// ---- Custom Favorite Groups ----

func (a *App) saveCustomGroupModal() {
	m := a.cgModal.Peek()
	if m == nil {
		return
	}
	name := strings.TrimSpace(m.Name.Peek())
	if name == "" {
		a.toast("error", "请输入分组名称")
		return
	}
	c, err := a.activeClient()
	if err != nil {
		a.toast("error", err.Error())
		return
	}
	mode, id := m.Mode, m.ID
	a.cgModal.Set(nil)
	go func() {
		var err error
		if mode == "add" {
			err = c.AddCustomGroup(name)
		} else {
			err = c.UpdateCustomGroup(id, name)
		}
		a.post(func() {
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			a.toast("success", "已保存")
			a.refreshAllData(false)
		})
	}()
}

func (a *App) deleteCustomGroup(g bastion.ResourceGroup) {
	a.deleteConfirm.Set(&deleteConfirmState{
		Title:   "删除收藏分组",
		Message: fmt.Sprintf("确定删除收藏分组「%s」？", g.Name),
		OnOK: func() {
			c, err := a.activeClient()
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			go func() {
				err := c.DeleteCustomGroup(g.ID)
				a.post(func() {
					if err != nil {
						a.toast("error", err.Error())
						return
					}
					cur := a.filter.Peek()
					if cur.Kind == "custom" && cur.ID == g.ID {
						a.filter.Set(filterState{Kind: "all"})
					}
					a.toast("success", "已删除")
					a.refreshAllData(false)
				})
			}()
		},
	})
}

func (a *App) addToCustomGroup(groupID, resID int) {
	c, err := a.activeClient()
	if err != nil {
		a.toast("error", err.Error())
		return
	}
	a.favModalRes.Set(nil)
	go func() {
		err := c.AddResourceToCustomGroup(groupID, resID)
		a.post(func() {
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			a.toast("success", "已收藏")
			a.refreshAllData(false)
		})
	}()
}

func (a *App) removeFromCustomGroup(groupID, resID int) {
	c, err := a.activeClient()
	if err != nil {
		a.toast("error", err.Error())
		return
	}
	go func() {
		err := c.DeleteResourceFromCustomGroup(groupID, resID)
		a.post(func() {
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			a.toast("success", "已移出")
			a.refreshAllData(false)
		})
	}()
}

func formatClock(ts int64) string {
	if ts <= 0 {
		return "--:--:--"
	}
	return time.Unix(ts, 0).Format("15:04:05")
}

// ---- Data & Maintenance Actions ----

func (a *App) openConfigDir() {
	dir := a.store.UserDataDir()
	go func() {
		if err := bastion.OpenDirectory(dir); err != nil {
			a.post(func() { a.toast("error", "无法打开目录: "+err.Error()) })
		}
	}()
}

func (a *App) openRuntimeDir() {
	dir := a.launcher.RuntimeDir()
	go func() {
		if err := bastion.OpenDirectory(dir); err != nil {
			a.post(func() { a.toast("error", "无法打开目录: "+err.Error()) })
		}
	}()
}

func (a *App) clearRuntimeCache() {
	go func() {
		n, err := a.launcher.ClearRuntimeCache()
		a.post(func() {
			if err != nil {
				a.toast("error", fmt.Sprintf("部分缓存正在使用（已清理 %d 项）", n))
				return
			}
			if n == 0 {
				a.toast("info", "运行时缓存已为空")
			} else {
				a.toast("success", fmt.Sprintf("已清理 %d 项运行时缓存", n))
			}
		})
	}()
}

func (a *App) exportLocalConfig() {
	a.mu.RLock()
	w := a.win
	a.mu.RUnlock()

	go func() {
		data, err := a.store.ExportLocalConfig()
		if err != nil {
			a.post(func() { a.toast("error", err.Error()) })
			return
		}
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      w,
			Title:       "导出本地配置",
			DefaultPath: "moongate-settings.json",
			Filters: []mygo.FileFilter{
				{Name: "JSON 配置 (*.json)", Extensions: []string{"json"}},
			},
		})
		if err != nil || strings.TrimSpace(path) == "" {
			return
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			a.post(func() { a.toast("error", "导出失败: "+err.Error()) })
			return
		}
		a.post(func() { a.toast("success", "已导出本地配置（不含密码）") })
	}()
}

func (a *App) importLocalConfig() {
	a.mu.RLock()
	w := a.win
	a.mu.RUnlock()

	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: w,
			Title:  "导入本地配置",
			Filters: []mygo.FileFilter{
				{Name: "JSON 配置 (*.json)", Extensions: []string{"json"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		data, err := os.ReadFile(paths[0])
		if err != nil {
			a.post(func() { a.toast("error", "读取失败: "+err.Error()) })
			return
		}
		if err := a.store.ImportLocalConfig(data); err != nil {
			a.post(func() { a.toast("error", "配置格式无效: "+err.Error()) })
			return
		}
		a.post(func() {
			a.reloadLocalPreferences()
			a.toast("success", "已导入本地配置")
		})
	}()
}

func (a *App) reloadLocalPreferences() {
	themePref, viewPref := a.store.UIPreferences()
	if themePref == "" {
		themePref = "system"
	}
	viewIdx := 0
	if viewPref == "cards" {
		viewIdx = 1
	}
	a.themeMode.Set(themePref)
	a.viewMode.Set(viewIdx)
	a.localTools.Set(a.store.ListLocalToolConfigs())
	a.preferredKeys.Set(a.store.PreferredToolKeys())
	a.privacy.Set(a.store.PrivacyConfig())
	st := a.store.Settings()
	a.settings.Set(st)
	a.applyAppearance()
	a.syncTray()
	a.syncGlobalShortcut(st.GlobalShortcutEnabled, st.GlobalShortcutKey, false)
}

func (a *App) confirmResetSettings() {
	a.deleteConfirm.Set(&deleteConfirmState{
		Title:        "恢复默认设置",
		Message:      "将外观、系统托盘、隐私、连接与快捷键恢复为默认值（已保存的堡垒机账号与本地应用路径不会受影响）。",
		ConfirmLabel: "恢复默认",
		OnOK: func() {
			a.deleteConfirm.Set(nil)
			st, priv, err := a.store.ResetSettings()
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			a.themeMode.Set("system")
			a.viewMode.Set(0)
			a.privacy.Set(priv)
			a.settings.Set(st)
			a.applyAppearance()
			a.syncTray()
			a.syncGlobalShortcut(st.GlobalShortcutEnabled, st.GlobalShortcutKey, false)
			a.toast("success", "已恢复默认设置")
		},
	})
}

// ---- Update Checking & Installation ----

func (a *App) checkForUpdates(silent bool) {
	if a.updateChecking.Peek() {
		return
	}
	st := a.settings.Peek()
	curVer := a.appVersion()
	if silent && !mygo.Updater.Enabled() && bastion.EffectiveUpdateRepo(st.UpdateRepo) == "" {
		return
	}

	a.post(func() {
		a.updateChecking.Set(true)
		if !silent {
			a.updateStatusText.Set("正在检查更新...")
		}
	})

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		rel, err := bastion.CheckForUpdate(ctx, curVer, st.UpdateRepo, st.IncludePrereleases)
		a.post(func() {
			a.updateChecking.Set(false)
			if err != nil {
				if !silent {
					a.updateStatusText.Set(err.Error())
					a.toast("error", err.Error())
				}
				return
			}
			if rel == nil {
				a.updateAvailable.Set(nil)
				a.updateStatusText.Set("已是最新版本 v" + curVer)
				if !silent {
					a.toast("info", "当前已是最新版本 v"+curVer)
				}
				return
			}
			a.updateAvailable.Set(rel)
			a.updateStatusText.Set("发现新版本 v" + rel.Version)
			if silent {
				a.toast("info", "发现新版本 v"+rel.Version+"，可在「设置 → 维护」查看")
			} else {
				a.updateModalOpen.Set(true)
			}
		})
	}()
}

func (a *App) installAvailableUpdate() {
	if a.updateInstalling.Peek() {
		return
	}
	rel := a.updateAvailable.Peek()
	if rel == nil {
		return
	}

	// Tier 1: MyGo signed in-place delta self-update
	if rel.ViaMyGoUpdater && rel.MyGoUpdate != nil {
		a.updateInstalling.Set(true)
		a.updateProgress.Set(0)
		go func() {
			ctx := context.Background()
			err := rel.MyGoUpdate.Install(ctx, func(downloaded, total int64) {
				if total > 0 {
					pct := float64(downloaded) / float64(total)
					if pct > 1 {
						pct = 1
					}
					a.post(func() { a.updateProgress.Set(pct) })
				}
			})
			a.post(func() {
				a.updateInstalling.Set(false)
				if err != nil {
					a.toast("error", "安装更新失败: "+err.Error())
					return
				}
				a.updateModalOpen.Set(false)
				a.toast("success", "更新完成，正在重启运维客户端...")
				go func() {
					time.Sleep(400 * time.Millisecond)
					mygo.App.Relaunch()
				}()
			})
		}()
		return
	}

	// Tier 2: Direct Windows installer download from GitHub Release
	if rel.AssetURL != "" && strings.HasSuffix(strings.ToLower(rel.AssetName), ".exe") {
		a.updateInstalling.Set(true)
		a.updateProgress.Set(0)
		go func() {
			ctx := context.Background()
			dst, err := bastion.DownloadReleaseAsset(ctx, rel.AssetURL, rel.AssetName, func(downloaded, total int64) {
				if total > 0 {
					pct := float64(downloaded) / float64(total)
					if pct > 1 {
						pct = 1
					}
					a.post(func() { a.updateProgress.Set(pct) })
				}
			})
			if err != nil {
				a.post(func() {
					a.updateInstalling.Set(false)
					a.toast("error", err.Error())
				})
				return
			}
			lerr := bastion.LaunchDownloadedInstaller(dst)
			a.post(func() {
				a.updateInstalling.Set(false)
				if lerr != nil {
					a.toast("error", "启动安装程序失败: "+lerr.Error())
					_ = bastion.RevealFile(dst)
					return
				}
				a.updateModalOpen.Set(false)
				a.toast("success", "已启动新版安装程序")
			})
		}()
		return
	}

	// Fallback: open GitHub Release page in browser
	if rel.HTMLURL != "" {
		url := rel.HTMLURL
		go func() {
			if err := bastion.OpenURL(url); err != nil {
				a.post(func() { a.toast("error", "无法打开浏览器: "+err.Error()) })
			}
		}()
		a.updateModalOpen.Set(false)
	}
}

func (a *App) openUpdateReleasePage() {
	rel := a.updateAvailable.Peek()
	if rel == nil || rel.HTMLURL == "" {
		return
	}
	url := rel.HTMLURL
	go func() {
		if err := bastion.OpenURL(url); err != nil {
			a.post(func() { a.toast("error", "无法打开浏览器: "+err.Error()) })
		}
	}()
}

// ---- Batch Multi-Connect ----

type batchProtoMeta struct {
	Key         string
	Label       string
	Category    string
	ServiceType int
}

var batchProtos = []batchProtoMeta{
	{Key: "ssh", Label: "SSH", Category: "terminal", ServiceType: 16},
	{Key: "file", Label: "SFTP/FTP", Category: "file", ServiceType: 1},
	{Key: "db", Label: "数据库", Category: "database", ServiceType: 8},
	{Key: "rdp", Label: "RDP", Category: "desktop", ServiceType: 15},
}

func (a *App) toggleBatchMode() {
	if a.batchMode.Peek() {
		if a.batchRunning.Peek() {
			a.stopBatchConnect()
		}
		a.batchMode.Set(false)
		a.batchSelected.Set(map[int]bool{})
		return
	}
	a.drawerOpen.Set(false)
	a.batchMode.Set(true)
	a.ensureBatchToolForProto(a.batchProto.Peek())
}

func (a *App) isBatchSelected(resID int) bool {
	return a.batchSelected.Get()[resID]
}

func (a *App) toggleBatchSelect(resID int) {
	cur := a.batchSelected.Peek()
	next := make(map[int]bool, len(cur)+1)
	for k, v := range cur {
		if v {
			next[k] = true
		}
	}
	if next[resID] {
		delete(next, resID)
	} else {
		next[resID] = true
	}
	a.batchSelected.Set(next)
	a.autoPickBatchProto(next)
}

func (a *App) batchSelectAllVisible() {
	vis := a.displayedAssets.Peek()
	if len(vis) == 0 {
		return
	}
	cur := a.batchSelected.Peek()
	allSel := true
	for _, r := range vis {
		if !cur[r.ResourceID] {
			allSel = false
			break
		}
	}
	next := make(map[int]bool, len(cur)+len(vis))
	for k, v := range cur {
		if v {
			next[k] = true
		}
	}
	if allSel {
		for _, r := range vis {
			delete(next, r.ResourceID)
		}
	} else {
		for _, r := range vis {
			next[r.ResourceID] = true
		}
	}
	a.batchSelected.Set(next)
	a.autoPickBatchProto(next)
}

func (a *App) clearBatchSelection() {
	a.batchSelected.Set(map[int]bool{})
}

func (a *App) batchAllVisibleSelected() bool {
	vis := a.displayedAssets.Get()
	if len(vis) == 0 {
		return false
	}
	sel := a.batchSelected.Get()
	for _, r := range vis {
		if !sel[r.ResourceID] {
			return false
		}
	}
	return true
}

func (a *App) batchSelectedResources(sel map[int]bool) []bastion.ResourceItem {
	if len(sel) == 0 {
		return nil
	}
	seen := make(map[int]bool, len(sel))
	var out []bastion.ResourceItem
	for _, r := range a.displayedAssets.Peek() {
		if sel[r.ResourceID] && !seen[r.ResourceID] {
			seen[r.ResourceID] = true
			out = append(out, r)
		}
	}
	for _, r := range a.allResources.Peek() {
		if sel[r.ResourceID] && !seen[r.ResourceID] {
			seen[r.ResourceID] = true
			out = append(out, r)
		}
	}
	return out
}

func batchMatchingService(r bastion.ResourceItem, proto string) *bastion.ServiceBrief {
	switch proto {
	case "ssh":
		for i := range r.Services {
			if r.Services[i].ServiceType == 16 {
				return &r.Services[i]
			}
		}
		for i := range r.Services {
			if r.Services[i].ServiceType == 2 || r.Services[i].ServiceType == 10 {
				return &r.Services[i]
			}
		}
	case "file":
		for i := range r.Services {
			if r.Services[i].ServiceType == 16 {
				return &r.Services[i]
			}
		}
		for i := range r.Services {
			if r.Services[i].ServiceType == 1 {
				return &r.Services[i]
			}
		}
	case "db":
		for i := range r.Services {
			if getProtocolVisual(r.Services[i].ServiceType).Group == "db" {
				return &r.Services[i]
			}
		}
	case "rdp":
		for i := range r.Services {
			if r.Services[i].ServiceType == 15 {
				return &r.Services[i]
			}
		}
		for i := range r.Services {
			if r.Services[i].ServiceType == 17 {
				return &r.Services[i]
			}
		}
	}
	return nil
}

func (a *App) autoPickBatchProto(sel map[int]bool) {
	items := a.batchSelectedResources(sel)
	if len(items) == 0 {
		return
	}
	curProto := a.batchProto.Peek()
	for _, r := range items {
		if batchMatchingService(r, curProto) != nil {
			a.ensureBatchToolForProto(curProto)
			return
		}
	}
	for _, pm := range batchProtos {
		for _, r := range items {
			if batchMatchingService(r, pm.Key) != nil {
				a.batchProto.Set(pm.Key)
				a.ensureBatchToolForProto(pm.Key)
				return
			}
		}
	}
}

func batchProtoCategory(proto string) (cat string, svcType int) {
	for _, pm := range batchProtos {
		if pm.Key == proto {
			return pm.Category, pm.ServiceType
		}
	}
	return "terminal", 16
}

func (a *App) batchToolsForProto(proto string, reactive bool) []bastion.LocalToolConfig {
	cat, _ := batchProtoCategory(proto)
	var all []bastion.LocalToolConfig
	if reactive {
		all = a.localTools.Get()
	} else {
		all = a.localTools.Peek()
	}
	var ready, unready []bastion.LocalToolConfig
	for _, t := range all {
		if t.Category != cat {
			continue
		}
		if t.IsReady() {
			ready = append(ready, t)
		} else {
			unready = append(unready, t)
		}
	}
	return append(ready, unready...)
}

func (a *App) ensureBatchToolForProto(proto string) string {
	tools := a.batchToolsForProto(proto, false)
	curKey := a.batchToolKey.Peek()
	for _, t := range tools {
		if t.Key == curKey && t.IsReady() {
			return curKey
		}
	}
	_, svcType := batchProtoCategory(proto)
	prefKey := a.preferredKeys.Peek()[strconv.Itoa(svcType)]
	for _, t := range tools {
		if t.Key == prefKey && t.IsReady() {
			a.batchToolKey.Set(t.Key)
			return t.Key
		}
	}
	for _, t := range tools {
		if t.IsReady() {
			a.batchToolKey.Set(t.Key)
			return t.Key
		}
	}
	return ""
}

func (a *App) setBatchProto(proto string) {
	a.batchProto.Set(proto)
	a.ensureBatchToolForProto(proto)
}

func (a *App) stopBatchConnect() {
	a.mu.Lock()
	cancel := a.batchCancel
	a.batchCancel = nil
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *App) startBatchConnect() {
	if a.batchRunning.Peek() {
		return
	}
	c, err := a.activeClient()
	if err != nil {
		a.toast("error", err.Error())
		return
	}

	proto := a.batchProto.Peek()
	toolKey := a.ensureBatchToolForProto(proto)
	if toolKey == "" {
		a.toast("error", "请先在「本地应用」配置该协议的客户端路径")
		return
	}
	toolCfg, ok := a.store.GetLocalToolConfig(toolKey)
	if !ok || !toolCfg.IsReady() {
		a.toast("error", "所选客户端尚未配置本机路径")
		return
	}

	selected := a.batchSelectedResources(a.batchSelected.Peek())
	if len(selected) == 0 {
		a.toast("info", "请先勾选要连接的主机")
		return
	}

	type batchTarget struct {
		res bastion.ResourceItem
		svc bastion.ServiceBrief
		ip  string
	}
	var targets []batchTarget
	skipped := 0
	for _, r := range selected {
		svc := batchMatchingService(r, proto)
		ip := a.resourceAddrPeek(r)
		if svc == nil || ip == "" {
			skipped++
			continue
		}
		if !toolCfg.SupportsServiceType(svc.ServiceType) {
			skipped++
			continue
		}
		targets = append(targets, batchTarget{res: r, svc: *svc, ip: ip})
	}
	if len(targets) == 0 {
		a.toast("error", "所选主机均不支持当前协议与客户端")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.batchCancel = cancel
	a.mu.Unlock()

	a.batchRunning.Set(true)
	a.batchProgress.Set(fmt.Sprintf("准备连接 %d 台...", len(targets)))
	appSet := a.settings.Peek()
	hostDir := a.launcher.HostRuntimeDir(c)

	go func() {
		defer func() {
			a.mu.Lock()
			a.batchCancel = nil
			a.mu.Unlock()
			cancel()
		}()

		// Phase 1: prefetch GetService details concurrently (bounded to 4 workers)
		details := make([]*bastion.ServiceDetail, len(targets))
		detailErrs := make([]error, len(targets))
		sem := make(chan struct{}, 4)
		var wg sync.WaitGroup
		for i, tgt := range targets {
			wg.Add(1)
			go func(idx int, svcID int) {
				defer wg.Done()
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					detailErrs[idx] = ctx.Err()
					return
				}
				d, derr := c.GetService(svcID)
				if derr != nil {
					detailErrs[idx] = derr
					return
				}
				details[idx] = &d
			}(i, tgt.svc.ServiceID)
		}
		wg.Wait()

		// Phase 2: launch sequentially with bridge-consumption handshake & tab warm-up stagger
		succeeded := 0
		failed := 0
		cancelled := false
		for i, tgt := range targets {
			if ctx.Err() != nil {
				cancelled = true
				break
			}
			label := tgt.res.ResourceName
			if pc := a.privacy.Peek(); pc.Enabled && pc.HideHostName {
				label = fmt.Sprintf("主机 #%d", i+1)
			}
			a.post(func() {
				a.batchProgress.Set(fmt.Sprintf("%d / %d · %s", i+1, len(targets), label))
			})

			if detailErrs[i] != nil || details[i] == nil {
				failed++
				continue
			}
			detail := details[i]

			// Choose best default account (LastAccess -> first normal -> first)
			var chosenAcc *bastion.ServiceAccount
			if detail.LastAccess != nil && detail.LastAccess.AccountID != "" {
				for j := range detail.Accounts {
					if detail.Accounts[j].ID == detail.LastAccess.AccountID {
						chosenAcc = &detail.Accounts[j]
						break
					}
				}
			}
			if chosenAcc == nil {
				for j := range detail.Accounts {
					if !(detail.Accounts[j].IsPrivileged && detail.Accounts[j].OnlySwitchFromNormal) {
						chosenAcc = &detail.Accounts[j]
						break
					}
				}
			}
			if chosenAcc == nil && len(detail.Accounts) > 0 {
				chosenAcc = &detail.Accounts[0]
			}
			if chosenAcc == nil {
				failed++
				continue
			}

			var accParams []bastion.AccountParamKV
			if len(chosenAcc.ParamGroups) > 0 {
				accParams = chosenAcc.ParamGroups[0]
			}

			req := bastion.ConnectRequest{
				ServerName:    tgt.res.ResourceName,
				ResourceIP:    tgt.ip,
				ServiceID:     tgt.svc.ServiceID,
				ServiceType:   tgt.svc.ServiceType,
				AccountID:     chosenAcc.ID,
				ToolType:      2,
				LocalToolKey:  toolCfg.Key,
				AccountParams: accParams,
				ScreenSize:    appSet.RDPDefaultSize,
				AccMode:       appSet.RDPDefaultMode,
				RDPClipboard:  detail.RDPClipboard && appSet.RDPDefaultClip,
				RDPDisk:       detail.RDPDisk && appSet.RDPDefaultDisk,
			}
			if req.RDPDisk {
				req.DiskMap = appSet.RDPDefaultDrive
			}

			jobID := fmt.Sprintf("batch-%d-%d", time.Now().UnixNano(), i)
			_, mode, cerr := a.executeConnectTracked(c, req, detail, jobID)
			if cerr != nil {
				failed++
				continue
			}
			succeeded++

			// Wait between launches so multi-tab clients (SecureCRT / Netcatty / Motty / Xshell)
			// open the main window on tab #1 and cleanly attach all subsequent tabs without races.
			if i+1 < len(targets) {
				if strings.HasPrefix(mode, "bridge-") {
					bastion.WaitBridgeJobConsumed(hostDir, jobID, 2500*time.Millisecond)
					waitDur := 320 * time.Millisecond
					if i == 0 {
						waitDur = 900 * time.Millisecond
					}
					select {
					case <-time.After(waitDur):
					case <-ctx.Done():
						cancelled = true
					}
				} else {
					waitDur := 480 * time.Millisecond
					if i == 0 {
						waitDur = 1100 * time.Millisecond
					}
					select {
					case <-time.After(waitDur):
					case <-ctx.Done():
						cancelled = true
					}
				}
			}
		}

		a.post(func() {
			a.batchRunning.Set(false)
			a.batchProgress.Set("")
			a.refreshSidebarHistory()

			if cancelled {
				a.toast("info", fmt.Sprintf("已停止批量连接（已启动 %d / %d 台）", succeeded, len(targets)))
				return
			}
			var parts []string
			parts = append(parts, fmt.Sprintf("已通过 %s 启动 %d 台", toolCfg.Name, succeeded))
			if failed > 0 {
				parts = append(parts, fmt.Sprintf("失败 %d 台", failed))
			}
			if skipped > 0 {
				parts = append(parts, fmt.Sprintf("跳过 %d 台", skipped))
			}
			kind := "success"
			if succeeded == 0 {
				kind = "error"
			}
			a.toast(kind, strings.Join(parts, "，"))
		})
	}()
}

// ---- Static-Port SSH Bridge ----

func (a *App) onBridgeStatusChanged() {
	if a.bridgeMgr == nil {
		return
	}
	snap := a.bridgeMgr.Statuses()
	a.post(func() {
		a.bridgeStatuses.Set(snap)
	})
}

func (a *App) syncBridgeManager(cfg bastion.SSHBridgeConfig) {
	a.bridgeCfg.Set(cfg)
	a.bridgePassDraft.Set(cfg.Password)
	a.bridgeBasePortDraft.Set(strconv.Itoa(cfg.BasePort))
	a.mu.RLock()
	hasWin := a.win != nil
	a.mu.RUnlock()
	if hasWin && a.bridgeMgr != nil {
		a.bridgeMgr.Sync(cfg)
	}
}

func (a *App) dialBridgeUpstream(ctx context.Context, mp bastion.SSHBridgeMapping) (*ssh.Client, error) {
	a.mu.RLock()
	curClient := a.client
	a.mu.RUnlock()

	st := a.status.Peek()
	var client *bastion.Client
	if curClient != nil && st.Connected && (mp.ProfileID == "" || st.ProfileID == mp.ProfileID) {
		client = curClient
	} else {
		// Try silent login for the target profile if saved password exists and no CAPTCHA is needed.
		var targetProf *bastion.Profile
		for _, p := range a.store.ListProfiles() {
			if p.ID == mp.ProfileID {
				cp := p
				targetProf = &cp
				break
			}
		}
		if targetProf == nil {
			return nil, fmt.Errorf("未找到堡垒机环境「%s」，请先在 MoonGate 中连接", mp.ProfileName)
		}
		if strings.TrimSpace(targetProf.Password) == "" {
			return nil, fmt.Errorf("堡垒机「%s」未登录且未保存密码，请在 MoonGate 中先登录", targetProf.Name)
		}
		tmpClient, err := bastion.NewClient(targetProf.BaseURL)
		if err != nil {
			return nil, err
		}
		needCaptcha, needExtAuth, err := tmpClient.Login(targetProf.Username, targetProf.Password, "")
		if err != nil {
			if needCaptcha || needExtAuth {
				return nil, fmt.Errorf("堡垒机「%s」需要验证码登录，请在 MoonGate 中完成登录", targetProf.Name)
			}
			return nil, fmt.Errorf("堡垒机「%s」未登录: %w", targetProf.Name, err)
		}
		if needCaptcha || needExtAuth {
			return nil, fmt.Errorf("堡垒机「%s」需要验证码登录，请在 MoonGate 中完成登录", targetProf.Name)
		}
		client = tmpClient
	}

	return a.bridgeMgr.DialBastionUpstream(ctx, client, a.launcher, mp)
}

func firstSSHService(r bastion.ResourceItem) *bastion.ServiceBrief {
	for i := range r.Services {
		if r.Services[i].ServiceType == 16 {
			sv := r.Services[i]
			return &sv
		}
	}
	return nil
}

func (a *App) mappingForResource(resID int) *bastion.SSHBridgeMapping {
	cfg := a.bridgeCfg.Get()
	profID := a.status.Get().ProfileID
	for i := range cfg.Mappings {
		m := cfg.Mappings[i]
		if m.ResourceID == resID && (profID == "" || m.ProfileID == profID) {
			return &m
		}
	}
	return nil
}

func (a *App) mappingForServiceAccount(resID, serviceID int, accountID string) *bastion.SSHBridgeMapping {
	cfg := a.bridgeCfg.Get()
	profID := a.status.Get().ProfileID
	for i := range cfg.Mappings {
		m := cfg.Mappings[i]
		if m.ResourceID == resID && m.ServiceID == serviceID && (profID == "" || m.ProfileID == profID) {
			if accountID == "" || m.AccountID == accountID {
				return &m
			}
		}
	}
	return nil
}

func (a *App) openBridgeModalForAsset(res bastion.ResourceItem, svc bastion.ServiceBrief, preselectedAccID string) {
	st := a.status.Peek()
	if !st.Connected {
		a.toast("error", "请先连接堡垒机")
		return
	}
	ip := a.resourceAddrPeek(res)
	nextPort := a.store.NextAvailableSSHBridgePort()

	draft := &bridgeModalDraft{
		Mode:        "add",
		ProfileID:   st.ProfileID,
		ProfileName: st.ProfileName,
		GroupName:   strings.TrimSpace(res.GroupName),
		ResourceID:  res.ResourceID,
		ServerName:  res.ResourceName,
		ServerIP:    ip,
		ServiceID:   svc.ServiceID,
		ServiceType: svc.ServiceType,
		Loading:     ui.NewSignal(true),
		Accounts:    ui.NewSignalFunc([]bastion.ServiceAccount{}, nil),
		AccountID:   ui.NewSignal(preselectedAccID),
		LocalPort:   ui.NewSignal(strconv.Itoa(nextPort)),
		LocalUser:   ui.NewSignal("root"),
		Enabled:     ui.NewSignal(true),
		Saving:      ui.NewSignal(false),
	}

	// If drawer already loaded this service's detail, populate immediately without extra round-trip.
	if ds := a.drawerService.Peek(); ds != nil && ds.ServiceID == svc.ServiceID {
		if dd := a.drawerDetail.Peek(); dd != nil {
			populateBridgeDraftAccounts(draft, dd, preselectedAccID)
			a.bridgeModal.Set(draft)
			return
		}
	}

	a.bridgeModal.Set(draft)
	c, err := a.activeClient()
	if err != nil {
		draft.Loading.Set(false)
		return
	}
	go func() {
		detail, err := c.GetService(svc.ServiceID)
		a.post(func() {
			if a.bridgeModal.Peek() != draft {
				return
			}
			if err != nil {
				draft.Loading.Set(false)
				a.toast("error", "加载从账号失败: "+err.Error())
				return
			}
			populateBridgeDraftAccounts(draft, &detail, preselectedAccID)
		})
	}()
}

func populateBridgeDraftAccounts(draft *bridgeModalDraft, detail *bastion.ServiceDetail, preselectedAccID string) {
	var usable []bastion.ServiceAccount
	for _, acc := range detail.Accounts {
		if !(acc.IsPrivileged && acc.OnlySwitchFromNormal) {
			usable = append(usable, acc)
		}
	}
	if len(usable) == 0 {
		usable = detail.Accounts
	}
	draft.Accounts.Set(usable)

	chosenID := preselectedAccID
	if chosenID == "" && detail.LastAccess != nil && detail.LastAccess.AccountID != "" {
		for _, acc := range usable {
			if acc.ID == detail.LastAccess.AccountID {
				chosenID = acc.ID
				break
			}
		}
	}
	if chosenID == "" && len(usable) > 0 {
		chosenID = usable[0].ID
	}
	draft.AccountID.Set(chosenID)
	for _, acc := range usable {
		if acc.ID == chosenID {
			clean := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(acc.Name), "*"))
			draft.AccountName = clean
			if clean != "" {
				draft.LocalUser.Set(clean)
			}
			break
		}
	}
	draft.Loading.Set(false)
}

func (a *App) openEditBridgeModal(mp bastion.SSHBridgeMapping) {
	draft := &bridgeModalDraft{
		Mode:        "edit",
		ID:          mp.ID,
		ProfileID:   mp.ProfileID,
		ProfileName: mp.ProfileName,
		GroupName:   mp.GroupName,
		ResourceID:  mp.ResourceID,
		ServerName:  mp.ServerName,
		ServerIP:    mp.ServerIP,
		ServiceID:   mp.ServiceID,
		ServiceType: mp.ServiceType,
		Loading:     ui.NewSignal(false),
		Accounts: ui.NewSignalFunc([]bastion.ServiceAccount{
			{ID: mp.AccountID, Name: mp.AccountName},
		}, nil),
		AccountID:   ui.NewSignal(mp.AccountID),
		AccountName: mp.AccountName,
		LocalPort:   ui.NewSignal(strconv.Itoa(mp.LocalPort)),
		LocalUser:   ui.NewSignal(mp.LocalUser),
		Enabled:     ui.NewSignal(mp.Enabled),
		Saving:      ui.NewSignal(false),
	}
	a.bridgeModal.Set(draft)

	// If connected to the same bastion profile, refresh full account list in background so user can switch account.
	st := a.status.Peek()
	if st.Connected && st.ProfileID == mp.ProfileID {
		if c, err := a.activeClient(); err == nil {
			go func() {
				detail, err := c.GetService(mp.ServiceID)
				if err != nil {
					return
				}
				a.post(func() {
					if a.bridgeModal.Peek() != draft {
						return
					}
					var usable []bastion.ServiceAccount
					for _, acc := range detail.Accounts {
						if !(acc.IsPrivileged && acc.OnlySwitchFromNormal) {
							usable = append(usable, acc)
						}
					}
					if len(usable) > 0 {
						draft.Accounts.Set(usable)
					}
				})
			}()
		}
	}
}

func (a *App) saveBridgeModal() {
	m := a.bridgeModal.Peek()
	if m == nil {
		return
	}
	port, err := strconv.Atoi(strings.TrimSpace(m.LocalPort.Peek()))
	if err != nil || port < 1024 || port > 65535 {
		a.toast("error", "本地端口请填写 1024 ~ 65535 之间的数字")
		return
	}
	accID := strings.TrimSpace(m.AccountID.Peek())
	if accID == "" || accID == "0" {
		a.toast("error", "请选择堡垒机托管从账号")
		return
	}
	accName := m.AccountName
	for _, acc := range m.Accounts.Peek() {
		if acc.ID == accID {
			accName = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(acc.Name), "*"))
			break
		}
	}
	localUser := strings.TrimSpace(m.LocalUser.Peek())
	if localUser == "" {
		localUser = accName
	}

	m.Saving.Set(true)
	saved, err := a.store.SaveSSHBridgeMapping(bastion.SSHBridgeMapping{
		ID:          m.ID,
		ProfileID:   m.ProfileID,
		ProfileName: m.ProfileName,
		GroupName:   m.GroupName,
		ResourceID:  m.ResourceID,
		ServerName:  m.ServerName,
		ServerIP:    m.ServerIP,
		ServiceID:   m.ServiceID,
		ServiceType: m.ServiceType,
		AccountID:   accID,
		AccountName: accName,
		LocalPort:   port,
		LocalUser:   localUser,
		Enabled:     m.Enabled.Peek(),
	})
	if err != nil {
		m.Saving.Set(false)
		a.toast("error", err.Error())
		return
	}
	a.bridgeModal.Set(nil)
	a.syncBridgeManager(a.store.SSHBridgeConfig())
	a.toast("success", fmt.Sprintf("已绑定 127.0.0.1:%d → %s", saved.LocalPort, saved.ServerName))
}

func (a *App) toggleBridgeMapping(id string, enabled bool) {
	if err := a.store.SetSSHBridgeMappingEnabled(id, enabled); err != nil {
		a.toast("error", err.Error())
		return
	}
	a.syncBridgeManager(a.store.SSHBridgeConfig())
	if enabled {
		a.toast("success", "已启用端口监听")
	} else {
		a.toast("info", "已停止端口监听")
	}
}

func (a *App) deleteBridgeMapping(mp bastion.SSHBridgeMapping) {
	a.deleteConfirm.Set(&deleteConfirmState{
		Title:   "删除 SSH 桥接映射",
		Message: fmt.Sprintf("确定删除 127.0.0.1:%d（%s）？", mp.LocalPort, mp.ServerName),
		OnOK: func() {
			if err := a.store.DeleteSSHBridgeMapping(mp.ID); err != nil {
				a.toast("error", err.Error())
				return
			}
			a.syncBridgeManager(a.store.SSHBridgeConfig())
			a.toast("success", "已删除映射")
		},
	})
}

func (a *App) resetBridgeUpstream(id string) {
	if a.bridgeMgr != nil {
		a.bridgeMgr.ResetUpstream(id)
	}
	a.toast("info", "已重置上游隧道，下次连接将重新申请")
}

func (a *App) saveBridgePassword() {
	pw := strings.TrimSpace(a.bridgePassDraft.Peek())
	cfg, err := a.store.SetSSHBridgePassword(pw)
	if err != nil {
		a.toast("error", err.Error())
		return
	}
	a.syncBridgeManager(cfg)
	a.toast("success", "已更新本地固定密码")
}

func (a *App) regenerateBridgePassword() {
	cfg, err := a.store.RegenerateSSHBridgePassword()
	if err != nil {
		a.toast("error", err.Error())
		return
	}
	a.syncBridgeManager(cfg)
	a.toast("success", "已重新生成本地固定密码")
}

func (a *App) saveBridgeBasePort() {
	p, err := strconv.Atoi(strings.TrimSpace(a.bridgeBasePortDraft.Peek()))
	if err != nil {
		a.toast("error", "起始端口格式无效")
		return
	}
	cfg, err := a.store.SetSSHBridgeBasePort(p)
	if err != nil {
		a.toast("error", err.Error())
		return
	}
	a.syncBridgeManager(cfg)
	a.toast("success", fmt.Sprintf("起始端口已更新为 %d", cfg.BasePort))
}

func (a *App) copyBridgeSSHConfig() {
	cfg := a.bridgeCfg.Peek()
	keyPath, _ := bastion.EnsureSSHBridgeClientKeyFile(a.store.UserDataDir(), cfg.HostKeySeed)
	txt := bastion.GenerateSSHConfig(cfg, keyPath)
	a.copyText(txt, "SSH Config 配置片段（已含免密私钥）")
}

func (a *App) exportBridgeSSHConfig() {
	a.mu.RLock()
	w := a.win
	a.mu.RUnlock()

	cfg := a.bridgeCfg.Peek()
	keyPath, _ := bastion.EnsureSSHBridgeClientKeyFile(a.store.UserDataDir(), cfg.HostKeySeed)
	txt := bastion.GenerateSSHConfig(cfg, keyPath)
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      w,
			Title:       "导出 SSH Config",
			DefaultPath: "moongate-ssh-config",
			Filters: []mygo.FileFilter{
				{Name: "SSH Config (*)", Extensions: []string{"*"}},
			},
		})
		if err != nil || strings.TrimSpace(path) == "" {
			return
		}
		if err := os.WriteFile(path, []byte(txt), 0o600); err != nil {
			a.post(func() { a.toast("error", "导出失败: "+err.Error()) })
			return
		}
		a.post(func() { a.toast("success", "已导出免密 SSH Config") })
	}()
}

func (a *App) exportBridgeCSV() {
	a.mu.RLock()
	w := a.win
	a.mu.RUnlock()

	cfg := a.bridgeCfg.Peek()
	keyPath, _ := bastion.EnsureSSHBridgeClientKeyFile(a.store.UserDataDir(), cfg.HostKeySeed)
	txt := bastion.GenerateNetcattyCSV(cfg, keyPath)
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      w,
			Title:       "导出主机 CSV（按资源组分组）",
			DefaultPath: "moongate-hosts.csv",
			Filters: []mygo.FileFilter{
				{Name: "CSV 文件 (*.csv)", Extensions: []string{"csv"}},
			},
		})
		if err != nil || strings.TrimSpace(path) == "" {
			return
		}
		if err := os.WriteFile(path, []byte(txt), 0o600); err != nil {
			a.post(func() { a.toast("error", "导出失败: "+err.Error()) })
			return
		}
		a.post(func() { a.toast("success", "已导出主机 CSV（按资源组分组、含密码与免密私钥）") })
	}()
}
