package nativeui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"moongate/internal/bastion"
	"github.com/egoist/mygo/ui"
)

func newMockApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	app := NewApp(dir, dir)
	app.autoConnect = false

	p1, err := app.store.SaveProfile(bastion.Profile{
		Name:     "生产堡垒机",
		BaseURL:  "https://bastion.example.com",
		Username: "ops_admin",
		Password: "secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.store.SaveProfile(bastion.Profile{
		Name:     "预发测试环境",
		BaseURL:  "https://bastion-staging.example.com",
		Username: "qa_dev",
		Password: "",
	})
	if err != nil {
		t.Fatal(err)
	}

	app.profiles.Set(app.store.ListProfiles())
	app.selectedProfID.Set(p1.ID)
	app.status.Set(bastion.SessionStatus{
		Connected:       true,
		ProfileID:       p1.ID,
		ProfileName:     p1.Name,
		BaseURL:         p1.BaseURL,
		Username:        p1.Username,
		LastHeartbeatAt: time.Now().Unix(),
	})
	app.groups.Set([]bastion.ResourceGroup{
		{ID: 1, Name: "核心业务集群", Total: 3},
		{ID: 2, Name: "数据库专区", Total: 2},
	})
	app.customGroups.Set([]bastion.ResourceGroup{
		{ID: 101, Name: "日常高频", Total: 2},
	})
	app.history.Set([]bastion.AccessHistoryItem{
		{ResourceID: 1001, ResourceName: "prod-api-01", ServiceID: 2001},
	})
	app.allResources.Set([]bastion.ResourceItem{
		{
			ResourceID:   1001,
			ResourceName: "prod-api-01",
			GroupID:      1,
			GroupName:    "核心业务集群",
			IPs:          []string{"192.0.2.10", "192.0.2.11"},
			Services: []bastion.ServiceBrief{
				{ServiceID: 2001, ServiceName: "SSH", ServiceType: 16},
				{ServiceID: 2002, ServiceName: "SFTP", ServiceType: 1},
			},
		},
		{
			ResourceID:   1002,
			ResourceName: "prod-mysql-master",
			GroupID:      2,
			GroupName:    "数据库专区",
			IPs:          []string{"198.51.100.20"},
			Services: []bastion.ServiceBrief{
				{ServiceID: 2003, ServiceName: "MYSQL", ServiceType: 8},
				{ServiceID: 2004, ServiceName: "SSH", ServiceType: 16},
			},
		},
		{
			ResourceID:   1003,
			ResourceName: "win-jump-ops",
			GroupID:      1,
			GroupName:    "核心业务集群",
			IPs:          []string{"203.0.113.30"},
			Services: []bastion.ServiceBrief{
				{ServiceID: 2005, ServiceName: "RDP", ServiceType: 15},
			},
		},
	})
	return app
}

func saveSnapshot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("BASTION_SNAPSHOT_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	img := tt.Image()
	out := filepath.Join(dir, name+".png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestNativeUIAllViewsAndHygiene(t *testing.T) {
	app := newMockApp(t)
	tt := ui.NewTesterWith(app.View, 1180, 760, ui.TesterOptions{Dark: false})
	tt.Frame()

	// 1. Assets Table View (Light)
	if !tt.HasText("prod-api-01") || !tt.HasText("prod-mysql-master") || !tt.HasText("win-jump-ops") {
		t.Fatalf("expected mock hosts in table view, got texts: %v", tt.Texts())
	}
	saveSnapshot(t, tt, "01-assets-table-light")

	// 2. Open service tool popover on first SSH pill
	if err := tt.Click("切换客户端"); err != nil {
		t.Fatalf("open tool popover: %v", err)
	}
	if !tt.HasText("Netcatty") {
		t.Fatalf("expected Netcatty in popover, got: %v", tt.Texts())
	}
	saveSnapshot(t, tt, "02-assets-popover-light")
	tt.Key(0, ui.KeyEscape)

	// 3. Switch to Cards View + Dark Mode
	if err := tt.Click("卡片视图"); err != nil {
		t.Fatalf("switch to card view: %v", err)
	}
	app.themeMode.Set("dark")
	app.applyTheme("dark")
	tt.Frame()
	saveSnapshot(t, tt, "03-assets-cards-dark")

	// 4. Open Connection Drawer directly with mocked ServiceDetail
	res := app.allResources.Peek()[1] // prod-mysql-master
	svc := res.Services[0]            // MYSQL
	app.drawerResource.Set(&res)
	app.drawerService.Set(&svc)
	app.drawerLoading.Set(false)
	app.drawerDetail.Set(&bastion.ServiceDetail{
		ServiceID: svc.ServiceID,
		Accounts: []bastion.ServiceAccount{
			{
				ID:   "acc-1",
				Name: "dba_ro",
				ParamGroups: [][]bastion.AccountParamKV{
					{{Key: "dbname", Value: "orders_prod"}},
					{{Key: "dbname", Value: "billing_prod"}},
				},
			},
		},
		CustomAccountSwitch:     true,
		CustomAccountSaveSwitch: true,
		ProxyTools:              []bastion.ProxyTool{{ID: 11, Name: "Web Navicat"}},
	})
	app.drawerAccountID.Set("acc-1")
	app.drawerToolType.Set(2)
	app.drawerLocalKey.Set("dbx")
	app.drawerOpen.Set(true)
	tt.Frame()
	if !tt.HasText("dba_ro") || !tt.HasText("使用 DBX 连接") {
		t.Fatalf("expected drawer content, got: %v", tt.Texts())
	}
	saveSnapshot(t, tt, "04-drawer-dark")
	tt.Key(0, ui.KeyEscape)

	// 5. Open Ctrl+K Quick Launcher
	tt.Key(ui.Cmd, ui.KeyK)
	if !app.cmdOpen.Peek() {
		t.Fatalf("expected Ctrl+K to open command palette")
	}
	tt.Type("mysql")
	if !tt.HasText("prod-mysql-master") {
		t.Fatalf("expected filtered command palette item")
	}
	saveSnapshot(t, tt, "05-palette-dark")
	tt.Key(0, ui.KeyEscape)

	// 6. Local Apps Hub page (Light)
	app.themeMode.Set("light")
	app.applyTheme("light")
	if err := tt.Click("本地应用"); err != nil {
		t.Fatalf("open tools page: %v", err)
	}
	if !tt.HasText("Netcatty") || !tt.HasText("DBX") || !tt.HasText("自动扫描") {
		t.Fatalf("expected tools page items, got: %v", tt.Texts())
	}
	saveSnapshot(t, tt, "06-tools-light")

	// 7. Bastion Profiles page + Add Profile Modal
	if err := tt.Click("堡垒机"); err != nil {
		t.Fatalf("open profiles page: %v", err)
	}
	if !tt.HasText("生产堡垒机") || !tt.HasText("预发测试环境") || !tt.HasText("已保存环境") {
		t.Fatalf("expected profiles page items, got: %v", tt.Texts())
	}
	saveSnapshot(t, tt, "07-profiles-light")

	if err := tt.Click("添加"); err != nil {
		t.Fatalf("open add profile modal: %v", err)
	}
	if !tt.HasText("添加堡垒机") || !tt.HasText("保存并连接") {
		t.Fatalf("expected profile modal, got: %v", tt.Texts())
	}
	saveSnapshot(t, tt, "08-profile-modal-light")
	tt.Key(0, ui.KeyEscape)

	// 8. Privacy Mode popover + GPU Gaussian blur masking + shortcut
	if err := tt.Click("堡垒机"); err != nil {
		t.Fatalf("back to profiles: %v", err)
	}
	if err := tt.Click("全部资产"); err != nil {
		t.Fatalf("back to assets: %v", err)
	}
	if err := tt.Click("隐私模式"); err != nil {
		t.Fatalf("open privacy popover: %v", err)
	}
	if !tt.HasText("隐藏内容") || !tt.HasText("主机名称") || !tt.HasText("IP / 域名") || !tt.HasText("用户名") || !tt.HasText("分组") {
		t.Fatalf("expected privacy popover menu items, got: %v", tt.Texts())
	}
	if tt.HasText("马赛克") {
		t.Fatalf("unexpected mosaic option in privacy popover")
	}
	// Click master switch inside popover (top layer wins)
	if err := tt.Click("隐私模式"); err != nil {
		t.Fatalf("toggle privacy mode on: %v", err)
	}
	if !app.privacy.Peek().Enabled {
		t.Fatalf("expected privacy mode enabled, got %+v", app.privacy.Peek())
	}
	saveSnapshot(t, tt, "09-privacy-blur-popover-light")

	// Close popover and inspect Table layout under Gaussian blur
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("表格视图"); err != nil {
		t.Fatalf("switch back to table view: %v", err)
	}
	saveSnapshot(t, tt, "10-privacy-blur-table-light")

	// Inspect Profiles page under dark mode with Gaussian blur
	app.themeMode.Set("dark")
	app.applyTheme("dark")
	if err := tt.Click("堡垒机"); err != nil {
		t.Fatalf("open profiles in privacy mode: %v", err)
	}
	saveSnapshot(t, tt, "11-profiles-blur-dark")

	// Ctrl+Shift+P turns privacy mode back off
	tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
	if app.privacy.Peek().Enabled {
		t.Fatalf("expected Ctrl+Shift+P to disable privacy mode")
	}

	// 9. Settings page: appearance, system, privacy, connection, shortcuts, data & about
	app.themeMode.Set("light")
	app.applyAppearance()
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("open settings page: %v", err)
	}
	if !tt.HasText("外观与排版") || !tt.HasText("启动与系统托盘") || !tt.HasText("隐私保护") || !tt.HasText("连接与会话") || !tt.HasText("快捷键") || !tt.HasText("数据与维护") {
		t.Fatalf("expected all 6 settings sections, got: %v", tt.Texts())
	}
	// Switch accent color to custom hex & enable custom 4-surface color scheme
	app.updateSettings(func(st *bastion.AppSettings) {
		st.AccentColor = "#8b5cf6"
	})
	tt.Frame()
	if err := tt.Click("自定义"); err != nil {
		t.Fatalf("select custom color scheme: %v", err)
	}
	if app.settings.Peek().ColorScheme != "custom" || !tt.HasText("主背景") || !tt.HasText("侧边栏") {
		t.Fatalf("expected custom color controls, got scheme=%q texts=%v", app.settings.Peek().ColorScheme, tt.Texts())
	}
	// Click ColorWell to verify native ColorPicker popup renders cleanly
	if err := tt.Click("自定义主题色"); err != nil {
		t.Fatalf("open accent color picker: %v", err)
	}
	saveSnapshot(t, tt, "12-settings-custom-colorpicker")
	tt.Key(0, ui.KeyEscape)

	// Switch to midnight dark preset + filter tab "隐私"
	if err := tt.Click("午夜蓝"); err != nil {
		t.Fatalf("select midnight scheme: %v", err)
	}
	app.themeMode.Set("dark")
	app.applyAppearance()
	if err := tt.Click("隐私"); err != nil {
		t.Fatalf("switch settings tab to privacy: %v", err)
	}
	if !tt.HasText("高斯模糊强度") || !tt.HasText("模糊预览") {
		t.Fatalf("expected privacy blur controls, got: %v", tt.Texts())
	}
	saveSnapshot(t, tt, "13-settings-privacy-dark")

	// Switch back to default scheme & blue accent
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("switch settings tab to all: %v", err)
	}
	if err := tt.Click("默认"); err != nil {
		t.Fatalf("restore default scheme: %v", err)
	}
	if err := tt.Click("默认蓝"); err != nil {
		t.Fatalf("restore blue accent: %v", err)
	}

	// 10. Update UI in Settings ("维护" tab) + Update Available Modal
	app.themeMode.Set("light")
	app.applyAppearance()
	if err := tt.Click("维护"); err != nil {
		t.Fatalf("switch settings tab to maintenance: %v", err)
	}
	if !tt.HasText("启动自动检查更新") || !tt.HasText("检查更新") {
		t.Fatalf("expected update settings controls, got: %v", tt.Texts())
	}
	app.updateAvailable.Set(&bastion.UpdateRelease{
		Version:     "0.4.0",
		TagName:     "v0.4.0",
		Name:        "MoonGate v0.4.0",
		Notes:       "- 修复连接抽屉与托盘细节\n- 新增自定义主题色与检测更新功能",
		HTMLURL:     "https://github.com/example/moongate/releases/tag/v0.4.0",
		AssetName:   "moongate-setup-0.4.0-amd64.exe",
		AssetURL:    "https://github.com/example/moongate/releases/download/v0.4.0/moongate-setup-0.4.0-amd64.exe",
		AssetSize:   5400000,
		PublishedAt: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
	})
	app.updateStatusText.Set("发现新版本 v0.4.0")
	tt.Frame()
	saveSnapshot(t, tt, "14-settings-maintenance-light")

	if err := tt.Click("更新 v0.4.0"); err != nil {
		t.Fatalf("open update modal: %v", err)
	}
	if !tt.HasText("发现新版本") || !tt.HasText("下载并安装") {
		t.Fatalf("expected update modal content, got: %v", tt.Texts())
	}
	saveSnapshot(t, tt, "15-update-modal-light")
	tt.Key(0, ui.KeyEscape)

	// 11. Batch Multi-Connect mode (Table Light + Client Popover + Cards Dark + Checkbox click hygiene)
	if err := tt.Click("全部资产"); err != nil {
		t.Fatalf("back to assets for batch test: %v", err)
	}
	if err := tt.Click("批量连接模式"); err != nil {
		t.Fatalf("enter batch mode: %v", err)
	}
	if !app.batchMode.Peek() || !tt.HasText("全选当前") {
		t.Fatalf("expected batch bar visible, got texts: %v", tt.Texts())
	}
	// Click single checkbox directly and verify NO double-toggle bubbling
	if err := tt.Click("选择 prod-api-01"); err != nil {
		t.Fatalf("toggle single batch checkbox: %v", err)
	}
	if len(app.batchSelected.Peek()) != 1 || !app.batchSelected.Peek()[1001] {
		t.Fatalf("expected exactly prod-api-01 selected, got %v", app.batchSelected.Peek())
	}
	// Select all visible (3 hosts, 2 support SSH)
	if err := tt.Click("全选当前"); err != nil {
		t.Fatalf("select all visible: %v", err)
	}
	if len(app.batchSelected.Peek()) != 3 || !tt.HasText("已选 3 台") || !tt.HasText("批量连接 (2)") {
		t.Fatalf("expected 3 selected / 2 SSH targets, got sel=%v texts=%v", app.batchSelected.Peek(), tt.Texts())
	}
	// Open batch client picker popover
	if err := tt.Click("选择批量客户端"); err != nil {
		t.Fatalf("open batch client popover: %v", err)
	}
	if !tt.HasText("SecureCRT") || !tt.HasText("Netcatty") || !tt.HasText("Motty") {
		t.Fatalf("expected terminal clients in batch popover, got: %v", tt.Texts())
	}
	saveSnapshot(t, tt, "16-batch-table-light")
	tt.Key(0, ui.KeyEscape)

	// Switch to Cards View + Dark mode while in batch selection
	if err := tt.Click("卡片视图"); err != nil {
		t.Fatalf("switch to card view in batch mode: %v", err)
	}
	app.themeMode.Set("dark")
	app.applyAppearance()
	tt.Frame()
	saveSnapshot(t, tt, "17-batch-cards-dark")

	// Exit batch mode cleanly
	if err := tt.Click("退出批量模式"); err != nil {
		t.Fatalf("exit batch mode: %v", err)
	}
	if app.batchMode.Peek() || len(app.batchSelected.Peek()) != 0 {
		t.Fatalf("expected batch mode exited and selection cleared")
	}

	// 12. Static-Port SSH Bridge page & modal
	if err := tt.Click("SSH 桥接"); err != nil {
		t.Fatalf("open SSH bridge page: %v", err)
	}
	if !tt.HasText("本地固定密码") || !tt.HasText("暂无固定端口映射") {
		t.Fatalf("expected SSH bridge empty state, got: %v", tt.Texts())
	}
	if _, err := app.store.SaveSSHBridgeMapping(bastion.SSHBridgeMapping{
		ProfileID:   app.status.Peek().ProfileID,
		ProfileName: "生产堡垒机",
		GroupName:   "核心业务集群",
		ResourceID:  1001,
		ServerName:  "prod-api-01",
		ServerIP:    "192.0.2.10",
		ServiceID:   2001,
		ServiceType: 16,
		AccountID:   "acc-root",
		AccountName: "root",
		LocalPort:   22001,
		LocalUser:   "root",
		Enabled:     true,
	}); err != nil {
		t.Fatalf("SaveSSHBridgeMapping: %v", err)
	}
	app.bridgeCfg.Set(app.store.SSHBridgeConfig())
	tt.Frame()
	if !tt.HasText("127.0.0.1:22001") || !tt.HasText("prod-api-01") || !tt.HasText("核心业务集群") || !tt.HasText("导出 CSV") {
		t.Fatalf("expected mapped host & group & CSV button in SSH bridge table, got: %v", tt.Texts())
	}
	if err := tt.Click("编辑映射"); err != nil {
		t.Fatalf("open edit bridge modal: %v", err)
	}
	if !tt.HasText("编辑 SSH 桥接映射") || !tt.HasText("保存映射") {
		t.Fatalf("expected edit bridge modal content, got: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)

	// Reactive hygiene assertions
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("owned writes during view/binding: %v", w)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}
