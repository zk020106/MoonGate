package bastion

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// PrivacyConfig controls which sensitive fields are masked with Gaussian blur when Privacy Mode is enabled.
type PrivacyConfig struct {
	Enabled      bool    `json:"enabled"`
	BlurRadius   float64 `json:"blurRadius,omitempty"` // 3.0 ~ 8.0, default 5.0
	HideHostName bool    `json:"hideHostName"`
	HideAddress  bool    `json:"hideAddress"`
	HideUsername bool    `json:"hideUsername"`
	HideGroup    bool    `json:"hideGroup"`
	SafeCopy     bool    `json:"safeCopy"` // hide plaintext address in toast when privacy mode is on
}

func DefaultPrivacyConfig() PrivacyConfig {
	return PrivacyConfig{
		Enabled:      false,
		BlurRadius:   5.0,
		HideHostName: true,
		HideAddress:  true,
		HideUsername: true,
		HideGroup:    true,
		SafeCopy:     true,
	}
}

func (p PrivacyConfig) Normalized() PrivacyConfig {
	if p.BlurRadius < 2.0 {
		p.BlurRadius = 5.0
	} else if p.BlurRadius > 10.0 {
		p.BlurRadius = 10.0
	}
	return p
}

// AppSettings holds pure-local user preferences for appearance, system tray, session, RDP, and shortcuts.
type AppSettings struct {
	// Appearance
	AccentColor   string  `json:"accentColor,omitempty"`   // preset ("blue"|"indigo"|"emerald"|"amber"|"rose"|"slate") or custom "#rrggbb"
	ColorScheme   string  `json:"colorScheme,omitempty"`   // "default" | "warm" | "midnight" | "forest" | "oled" | "custom"
	CustomBg      string  `json:"customBg,omitempty"`      // "#rrggbb" when ColorScheme == "custom"
	CustomSidebar string  `json:"customSidebar,omitempty"` // "#rrggbb" when ColorScheme == "custom"
	CustomSurface string  `json:"customSurface,omitempty"` // "#rrggbb" when ColorScheme == "custom"
	CustomText    string  `json:"customText,omitempty"`    // "#rrggbb" when ColorScheme == "custom"
	UIFont        string  `json:"uiFont,omitempty"`        // "" = system default
	MonoFont      string  `json:"monoFont,omitempty"`      // default "Cascadia Code"
	FontScale     float64 `json:"fontScale,omitempty"`     // 0.85 ~ 1.30 (default 1.0)
	CompactRows   bool    `json:"compactRows,omitempty"`   // tighter asset table density

	// Startup & System Tray
	EnableTray        bool `json:"enableTray"`
	CloseToTray       bool `json:"closeToTray"`
	StartHiddenToTray bool `json:"startHiddenToTray,omitempty"`

	// Connection & Session
	AutoConnectLast bool     `json:"autoConnectLast"`
	HeartbeatSec    int      `json:"heartbeatSec,omitempty"`    // 10 | 15 | 30
	DefaultToolMode string   `json:"defaultToolMode,omitempty"` // "local" | "proxy"
	RDPDefaultSize  string   `json:"rdpDefaultSize,omitempty"`  // "auto" | "full" | "1920x1080" | ...
	RDPDefaultMode  string   `json:"rdpDefaultMode,omitempty"`  // "NORMAL" | "CONSOLE"
	RDPDefaultClip  bool     `json:"rdpDefaultClip"`
	RDPDefaultDisk  bool     `json:"rdpDefaultDisk,omitempty"`
	RDPDefaultDrive []string `json:"rdpDefaultDrives,omitempty"`

	// Global Shortcut
	GlobalShortcutEnabled bool   `json:"globalShortcutEnabled,omitempty"`
	GlobalShortcutKey     string `json:"globalShortcutKey,omitempty"` // e.g. "Ctrl+Alt+B"

	// Updates
	AutoCheckUpdates   bool   `json:"autoCheckUpdates"`
	IncludePrereleases bool   `json:"includePrereleases,omitempty"`
	UpdateRepo         string `json:"updateRepo,omitempty"` // optional GitHub "owner/repo" override
}

func DefaultAppSettings() AppSettings {
	return AppSettings{
		AccentColor:           "blue",
		ColorScheme:           "default",
		CustomBg:              "#15171c",
		CustomSidebar:         "#1b1e25",
		CustomSurface:         "#20242d",
		CustomText:            "#eef1f7",
		UIFont:                "",
		MonoFont:              "Cascadia Code",
		FontScale:             1.0,
		CompactRows:           false,
		EnableTray:            true,
		CloseToTray:           true,
		StartHiddenToTray:     false,
		AutoConnectLast:       true,
		HeartbeatSec:          10,
		DefaultToolMode:       "local",
		RDPDefaultSize:        "auto",
		RDPDefaultMode:        "NORMAL",
		RDPDefaultClip:        true,
		RDPDefaultDisk:        false,
		RDPDefaultDrive:       []string{"C"},
		GlobalShortcutEnabled: false,
		GlobalShortcutKey:     "Ctrl+Alt+B",
		AutoCheckUpdates:      true,
		IncludePrereleases:    false,
		UpdateRepo:            "",
	}
}

func normalizeHexColor(raw, fallback string) string {
	h := strings.TrimSpace(raw)
	if h == "" {
		return fallback
	}
	h = strings.TrimPrefix(h, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return fallback
	}
	for i := 0; i < 6; i++ {
		c := h[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return fallback
		}
	}
	return "#" + strings.ToLower(h)
}

func (a AppSettings) Normalized() AppSettings {
	switch a.AccentColor {
	case "blue", "indigo", "emerald", "amber", "rose", "slate":
	default:
		if norm := normalizeHexColor(a.AccentColor, ""); norm != "" {
			a.AccentColor = norm
		} else {
			a.AccentColor = "blue"
		}
	}
	switch a.ColorScheme {
	case "default", "warm", "midnight", "forest", "oled", "custom":
	default:
		a.ColorScheme = "default"
	}
	a.CustomBg = normalizeHexColor(a.CustomBg, "#15171c")
	a.CustomSidebar = normalizeHexColor(a.CustomSidebar, "#1b1e25")
	a.CustomSurface = normalizeHexColor(a.CustomSurface, "#20242d")
	a.CustomText = normalizeHexColor(a.CustomText, "#eef1f7")
	a.UIFont = strings.TrimSpace(a.UIFont)
	a.MonoFont = strings.TrimSpace(a.MonoFont)
	if a.MonoFont == "" {
		a.MonoFont = "Cascadia Code"
	}
	if a.FontScale < 0.85 || a.FontScale > 1.35 {
		a.FontScale = 1.0
	}
	switch a.HeartbeatSec {
	case 10, 15, 30:
	default:
		a.HeartbeatSec = 10
	}
	if a.DefaultToolMode != "proxy" {
		a.DefaultToolMode = "local"
	}
	if a.RDPDefaultSize == "" {
		a.RDPDefaultSize = "auto"
	}
	if a.RDPDefaultMode != "CONSOLE" {
		a.RDPDefaultMode = "NORMAL"
	}
	if len(a.RDPDefaultDrive) == 0 {
		a.RDPDefaultDrive = []string{"C"}
	}
	a.UpdateRepo = strings.TrimSpace(a.UpdateRepo)
	return a
}

// LocalConfigExport is the password-free configuration bundle written by ExportLocalConfig.
type LocalConfigExport struct {
	Version           int               `json:"version"`
	LocalToolPaths    map[string]string `json:"localToolPaths,omitempty"`
	PreferredToolKeys map[string]string `json:"preferredToolKeys,omitempty"`
	UITheme           string            `json:"uiTheme,omitempty"`
	UIViewMode        string            `json:"uiViewMode,omitempty"`
	Privacy           *PrivacyConfig    `json:"privacy,omitempty"`
	Settings          *AppSettings      `json:"settings,omitempty"`
}

// SSHBridgeMapping binds a specific bastion SSH asset + account to a fixed loopback TCP port.
type SSHBridgeMapping struct {
	ID          string `json:"id"`
	ProfileID   string `json:"profileId"`
	ProfileName string `json:"profileName,omitempty"`
	GroupName   string `json:"groupName,omitempty"`
	ResourceID  int    `json:"resourceId"`
	ServerName  string `json:"serverName"`
	ServerIP    string `json:"serverIp"`
	ServiceID   int    `json:"serviceId"`
	ServiceType int    `json:"serviceType"` // 16 = SSH
	AccountID   string `json:"accountId"`
	AccountName string `json:"accountName"`
	LocalPort   int    `json:"localPort"`
	LocalUser   string `json:"localUser,omitempty"`
	Enabled     bool   `json:"enabled"`
	CreatedAt   int64  `json:"createdAt"`
}

// SSHBridgeConfig stores pure-local static-port SSH bridge settings & mappings.
type SSHBridgeConfig struct {
	Password    string             `json:"password"`
	HostKeySeed string             `json:"hostKeySeed"`
	BasePort    int                `json:"basePort,omitempty"` // default 22001
	Mappings    []SSHBridgeMapping `json:"mappings"`
}

func DefaultSSHBridgeConfig() SSHBridgeConfig {
	return SSHBridgeConfig{
		Password:    newBridgePassword(),
		HostKeySeed: newHexToken(32),
		BasePort:    22001,
		Mappings:    []SSHBridgeMapping{},
	}
}

func (c SSHBridgeConfig) Normalized() SSHBridgeConfig {
	if c.BasePort < 1024 || c.BasePort > 65000 {
		c.BasePort = 22001
	}
	if strings.TrimSpace(c.Password) == "" {
		c.Password = newBridgePassword()
	}
	if strings.TrimSpace(c.HostKeySeed) == "" {
		c.HostKeySeed = newHexToken(32)
	}
	if c.Mappings == nil {
		c.Mappings = []SSHBridgeMapping{}
	}
	return c
}

// AppConfig holds saved bastion profiles and pure-local tool settings (shared across all accounts).
type AppConfig struct {
	ActiveProfileID   string            `json:"activeProfileId"`
	Profiles          []Profile         `json:"profiles"`
	LocalToolPaths    map[string]string `json:"localToolPaths"`       // key: LocalToolConfig.Key -> local .exe path
	PreferredToolKeys map[string]string `json:"preferredToolKeys"`    // key: strconv.Itoa(serviceType) -> LocalToolConfig.Key
	UITheme           string            `json:"uiTheme,omitempty"`    // "system" | "light" | "dark"
	UIViewMode        string            `json:"uiViewMode,omitempty"` // "table" | "cards"
	Privacy           *PrivacyConfig    `json:"privacy,omitempty"`
	Settings          *AppSettings      `json:"settings,omitempty"`
	SSHBridge         *SSHBridgeConfig  `json:"sshBridge,omitempty"`
}

// Store persists AppConfig to UserData/moongate.json (auto-migrating legacy BastionHub configs).
type Store struct {
	mu           sync.RWMutex
	filePath     string
	cfg          AppConfig
	defaultTools []LocalToolConfig
}

func NewStore(userDataDir string) *Store {
	s := &Store{
		filePath:     filepath.Join(userDataDir, "moongate.json"),
		defaultTools: DefaultLocalTools(),
		cfg: AppConfig{
			Profiles:          []Profile{},
			LocalToolPaths:    map[string]string{},
			PreferredToolKeys: defaultPreferredToolKeys(),
		},
	}
	s.load()
	return s
}

func defaultPreferredToolKeys() map[string]string {
	return map[string]string{
		"16": "netcatty", // SSH -> Netcatty native protocol
		"2":  "netcatty", // Telnet -> Netcatty native protocol
		"10": "netcatty", // Rlogin -> Netcatty
		"8":  "dbx",      // MySQL -> DBX native protocol
		"4":  "dbx",      // Oracle -> DBX native protocol
		"25": "dbx",      // PostgreSQL -> DBX native protocol
		"3":  "dbx",      // SQL Server -> DBX native protocol
		"7":  "dbx",      // DB2 -> DBX native protocol
		"6":  "dbx",      // Informix -> DBX native protocol
		"15": "mstsc",    // RDP -> mstsc
		"17": "mstsc",    // VNC -> mstsc
		"1":  "winscp",   // FTP -> WinSCP
	}
}

func (s *Store) load() {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	migrated := false
	if err != nil && os.IsNotExist(err) {
		// Seamlessly migrate legacy BastionHub configs when upgrading to MoonGate.
		userDir := filepath.Dir(s.filePath)
		legacyCandidates := []string{
			filepath.Join(userDir, "bastionhub.json"),
			filepath.Join(filepath.Dir(userDir), "BastionHub", "bastionhub.json"),
		}
		for _, legacy := range legacyCandidates {
			if b, rerr := os.ReadFile(legacy); rerr == nil && len(b) > 0 {
				data = b
				err = nil
				migrated = true
				break
			}
		}
	}
	if err == nil {
		defPriv := DefaultPrivacyConfig()
		defSet := DefaultAppSettings()
		cfg := AppConfig{
			Privacy:  &defPriv,
			Settings: &defSet,
		}
		if json.Unmarshal(data, &cfg) == nil {
			if cfg.Profiles == nil {
				cfg.Profiles = []Profile{}
			}
			if cfg.LocalToolPaths == nil {
				cfg.LocalToolPaths = map[string]string{}
			}
			if len(cfg.PreferredToolKeys) == 0 {
				cfg.PreferredToolKeys = defaultPreferredToolKeys()
			}
			if cfg.Privacy != nil {
				norm := cfg.Privacy.Normalized()
				cfg.Privacy = &norm
			}
			if cfg.Settings != nil {
				norm := cfg.Settings.Normalized()
				if migrated && strings.EqualFold(NormalizeGitHubRepo(norm.UpdateRepo), "zk020106/bastionhub") {
					norm.UpdateRepo = ""
				}
				cfg.Settings = &norm
			}
			if cfg.SSHBridge != nil {
				norm := cfg.SSHBridge.Normalized()
				cfg.SSHBridge = &norm
			}
			s.cfg = cfg
			if migrated {
				_ = s.saveLocked()
			}
		}
	}
}

func (s *Store) UserDataDir() string {
	return filepath.Dir(s.filePath)
}

func (s *Store) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath, data, 0o600)
}

func (s *Store) ListProfiles() []Profile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Profile, len(s.cfg.Profiles))
	copy(out, s.cfg.Profiles)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].LastUsedAt > out[j].LastUsedAt
	})
	return out
}

func (s *Store) GetProfile(id string) (Profile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.cfg.Profiles {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}

func (s *Store) ActiveProfileID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.ActiveProfileID
}

func (s *Store) SetActiveProfileID(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.ActiveProfileID = id
	for i := range s.cfg.Profiles {
		if s.cfg.Profiles[i].ID == id {
			s.cfg.Profiles[i].LastUsedAt = time.Now().Unix()
			break
		}
	}
	return s.saveLocked()
}

func (s *Store) SaveProfile(p Profile) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.ID == "" {
		p.ID = newID()
	}
	if p.LastUsedAt == 0 {
		p.LastUsedAt = time.Now().Unix()
	}
	updated := false
	for i := range s.cfg.Profiles {
		if s.cfg.Profiles[i].ID == p.ID {
			if p.Password == "" {
				p.Password = s.cfg.Profiles[i].Password
			}
			s.cfg.Profiles[i] = p
			updated = true
			break
		}
	}
	if !updated {
		s.cfg.Profiles = append(s.cfg.Profiles, p)
	}
	if s.cfg.ActiveProfileID == "" {
		s.cfg.ActiveProfileID = p.ID
	}
	return p, s.saveLocked()
}

func (s *Store) DeleteProfile(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make([]Profile, 0, len(s.cfg.Profiles))
	for _, p := range s.cfg.Profiles {
		if p.ID != id {
			next = append(next, p)
		}
	}
	s.cfg.Profiles = next
	if s.cfg.ActiveProfileID == id {
		if len(next) > 0 {
			s.cfg.ActiveProfileID = next[0].ID
		} else {
			s.cfg.ActiveProfileID = ""
		}
	}
	return s.saveLocked()
}

// ListLocalToolConfigs returns all local tools with local user overrides merged onto auto-detected defaults.
func (s *Store) ListLocalToolConfigs() []LocalToolConfig {
	s.mu.RLock()
	out := make([]LocalToolConfig, len(s.defaultTools))
	for i, t := range s.defaultTools {
		if saved, ok := s.cfg.LocalToolPaths[t.Key]; ok {
			t.Path = saved
		}
		out[i] = t
	}
	s.mu.RUnlock()
	return out
}

// GetLocalToolConfig resolves a single local tool config by key.
func (s *Store) GetLocalToolConfig(key string) (LocalToolConfig, bool) {
	for _, t := range s.ListLocalToolConfigs() {
		if t.Key == key {
			return t, true
		}
	}
	return LocalToolConfig{}, false
}

// SetLocalToolPath persists a pure-local executable path for toolKey (never sent to bastion server).
func (s *Store) SetLocalToolPath(key, path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.LocalToolPaths == nil {
		s.cfg.LocalToolPaths = map[string]string{}
	}
	s.cfg.LocalToolPaths[key] = strings.TrimSpace(path)
	return s.saveLocked()
}

// RedetectLocalTools re-scans installed local apps on this PC and updates empty or missing tool paths.
func (s *Store) RedetectLocalTools() ([]LocalToolConfig, error) {
	s.mu.Lock()
	s.defaultTools = DefaultLocalTools()
	if s.cfg.LocalToolPaths == nil {
		s.cfg.LocalToolPaths = map[string]string{}
	}
	for _, t := range s.defaultTools {
		cur := strings.TrimSpace(s.cfg.LocalToolPaths[t.Key])
		if (cur == "" || !fileExists(cur)) && t.Path != "" {
			s.cfg.LocalToolPaths[t.Key] = t.Path
		}
	}
	err := s.saveLocked()
	s.mu.Unlock()
	return s.ListLocalToolConfigs(), err
}

func (s *Store) PreferredToolKeys() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(s.cfg.PreferredToolKeys))
	for k, v := range s.cfg.PreferredToolKeys {
		out[k] = v
	}
	return out
}

func (s *Store) SetPreferredToolKey(serviceType string, toolKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.PreferredToolKeys == nil {
		s.cfg.PreferredToolKeys = map[string]string{}
	}
	if strings.TrimSpace(toolKey) == "" {
		delete(s.cfg.PreferredToolKeys, serviceType)
	} else {
		s.cfg.PreferredToolKeys[serviceType] = strings.TrimSpace(toolKey)
	}
	return s.saveLocked()
}

func (s *Store) UIPreferences() (themeMode, viewMode string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.UITheme, s.cfg.UIViewMode
}

func (s *Store) SetUIPreferences(themeMode, viewMode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if themeMode != "" {
		s.cfg.UITheme = themeMode
	}
	if viewMode != "" {
		s.cfg.UIViewMode = viewMode
	}
	return s.saveLocked()
}

func (s *Store) PrivacyConfig() PrivacyConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cfg.Privacy == nil {
		return DefaultPrivacyConfig()
	}
	return s.cfg.Privacy.Normalized()
}

func (s *Store) SetPrivacyConfig(pc PrivacyConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := pc.Normalized()
	s.cfg.Privacy = &cp
	return s.saveLocked()
}

func (s *Store) Settings() AppSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cfg.Settings == nil {
		return DefaultAppSettings()
	}
	cp := s.cfg.Settings.Normalized()
	cp.RDPDefaultDrive = append([]string(nil), cp.RDPDefaultDrive...)
	return cp
}

func (s *Store) SetSettings(st AppSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := st.Normalized()
	cp.RDPDefaultDrive = append([]string(nil), cp.RDPDefaultDrive...)
	s.cfg.Settings = &cp
	return s.saveLocked()
}

// ResetSettings restores appearance, privacy, system, and connection settings to defaults
// while preserving saved bastion profiles and local tool paths.
func (s *Store) ResetSettings() (AppSettings, PrivacyConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	defSet := DefaultAppSettings()
	defPriv := DefaultPrivacyConfig()
	s.cfg.UITheme = "system"
	s.cfg.UIViewMode = "table"
	s.cfg.Settings = &defSet
	s.cfg.Privacy = &defPriv
	return defSet, defPriv, s.saveLocked()
}

// ExportLocalConfig serializes local tool paths, preferred tool bindings, UI settings,
// and privacy preferences (excluding bastion profiles and passwords).
func (s *Store) ExportLocalConfig() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	priv := DefaultPrivacyConfig()
	if s.cfg.Privacy != nil {
		priv = s.cfg.Privacy.Normalized()
	}
	set := DefaultAppSettings()
	if s.cfg.Settings != nil {
		set = s.cfg.Settings.Normalized()
	}
	exp := LocalConfigExport{
		Version:           1,
		LocalToolPaths:    s.cfg.LocalToolPaths,
		PreferredToolKeys: s.cfg.PreferredToolKeys,
		UITheme:           s.cfg.UITheme,
		UIViewMode:        s.cfg.UIViewMode,
		Privacy:           &priv,
		Settings:          &set,
	}
	return json.MarshalIndent(exp, "", "  ")
}

// ImportLocalConfig applies a password-free exported config bundle without overwriting saved profiles.
func (s *Store) ImportLocalConfig(data []byte) error {
	defPriv := DefaultPrivacyConfig()
	defSet := DefaultAppSettings()
	exp := LocalConfigExport{
		Privacy:  &defPriv,
		Settings: &defSet,
	}
	if err := json.Unmarshal(data, &exp); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(exp.LocalToolPaths) > 0 {
		if s.cfg.LocalToolPaths == nil {
			s.cfg.LocalToolPaths = map[string]string{}
		}
		for k, v := range exp.LocalToolPaths {
			s.cfg.LocalToolPaths[k] = strings.TrimSpace(v)
		}
	}
	if len(exp.PreferredToolKeys) > 0 {
		if s.cfg.PreferredToolKeys == nil {
			s.cfg.PreferredToolKeys = map[string]string{}
		}
		for k, v := range exp.PreferredToolKeys {
			s.cfg.PreferredToolKeys[k] = strings.TrimSpace(v)
		}
	}
	if exp.UITheme != "" {
		s.cfg.UITheme = exp.UITheme
	}
	if exp.UIViewMode != "" {
		s.cfg.UIViewMode = exp.UIViewMode
	}
	if exp.Privacy != nil {
		norm := exp.Privacy.Normalized()
		s.cfg.Privacy = &norm
	}
	if exp.Settings != nil {
		norm := exp.Settings.Normalized()
		s.cfg.Settings = &norm
	}
	return s.saveLocked()
}

func (s *Store) SSHBridgeConfig() SSHBridgeConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.SSHBridge == nil {
		def := DefaultSSHBridgeConfig()
		s.cfg.SSHBridge = &def
		_ = s.saveLocked()
	} else {
		beforePw := s.cfg.SSHBridge.Password
		beforeSeed := s.cfg.SSHBridge.HostKeySeed
		norm := s.cfg.SSHBridge.Normalized()
		s.cfg.SSHBridge = &norm
		if beforePw != norm.Password || beforeSeed != norm.HostKeySeed {
			_ = s.saveLocked()
		}
	}
	cp := *s.cfg.SSHBridge
	cp.Mappings = append([]SSHBridgeMapping(nil), cp.Mappings...)
	return cp
}

func (s *Store) SetSSHBridgePassword(password string) (SSHBridgeConfig, error) {
	pw := strings.TrimSpace(password)
	if pw == "" {
		return SSHBridgeConfig{}, errors.New("本地固定密码不能为空")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.SSHBridge == nil {
		def := DefaultSSHBridgeConfig()
		s.cfg.SSHBridge = &def
	}
	s.cfg.SSHBridge.Password = pw
	norm := s.cfg.SSHBridge.Normalized()
	s.cfg.SSHBridge = &norm
	if err := s.saveLocked(); err != nil {
		return SSHBridgeConfig{}, err
	}
	cp := *s.cfg.SSHBridge
	cp.Mappings = append([]SSHBridgeMapping(nil), cp.Mappings...)
	return cp, nil
}

func (s *Store) RegenerateSSHBridgePassword() (SSHBridgeConfig, error) {
	return s.SetSSHBridgePassword(newBridgePassword())
}

func (s *Store) SetSSHBridgeBasePort(port int) (SSHBridgeConfig, error) {
	if port < 1024 || port > 65000 {
		return SSHBridgeConfig{}, errors.New("起始端口需在 1024 ~ 65000 之间")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.SSHBridge == nil {
		def := DefaultSSHBridgeConfig()
		s.cfg.SSHBridge = &def
	}
	s.cfg.SSHBridge.BasePort = port
	norm := s.cfg.SSHBridge.Normalized()
	s.cfg.SSHBridge = &norm
	if err := s.saveLocked(); err != nil {
		return SSHBridgeConfig{}, err
	}
	cp := *s.cfg.SSHBridge
	cp.Mappings = append([]SSHBridgeMapping(nil), cp.Mappings...)
	return cp, nil
}

func (s *Store) NextAvailableSSHBridgePort() int {
	cfg := s.SSHBridgeConfig()
	used := make(map[int]bool, len(cfg.Mappings))
	for _, m := range cfg.Mappings {
		used[m.LocalPort] = true
	}
	p := cfg.BasePort
	if p < 1024 || p > 65000 {
		p = 22001
	}
	for p <= 65535 && used[p] {
		p++
	}
	if p > 65535 {
		p = 22001
		for p <= 65535 && used[p] {
			p++
		}
	}
	return p
}

func (s *Store) SaveSSHBridgeMapping(m SSHBridgeMapping) (SSHBridgeMapping, error) {
	if m.LocalPort < 1024 || m.LocalPort > 65535 {
		return SSHBridgeMapping{}, errors.New("本地端口需在 1024 ~ 65535 之间")
	}
	if strings.TrimSpace(m.ProfileID) == "" {
		return SSHBridgeMapping{}, errors.New("缺少堡垒机环境标识")
	}
	if m.ServiceID <= 0 {
		return SSHBridgeMapping{}, errors.New("缺少 SSH 服务标识")
	}
	if strings.TrimSpace(m.AccountID) == "" {
		return SSHBridgeMapping{}, errors.New("请选择绑定的从账号")
	}
	m.GroupName = strings.TrimSpace(m.GroupName)
	m.ServerName = strings.TrimSpace(m.ServerName)
	m.ServerIP = strings.TrimSpace(m.ServerIP)
	m.AccountName = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(m.AccountName), "*"))
	m.LocalUser = strings.TrimSpace(m.LocalUser)
	if m.LocalUser == "" {
		m.LocalUser = m.AccountName
	}
	if m.LocalUser == "" {
		m.LocalUser = "root"
	}
	if m.ServiceType == 0 {
		m.ServiceType = 16
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.SSHBridge == nil {
		def := DefaultSSHBridgeConfig()
		s.cfg.SSHBridge = &def
	}
	norm := s.cfg.SSHBridge.Normalized()
	for _, existing := range norm.Mappings {
		if existing.ID != m.ID && existing.LocalPort == m.LocalPort {
			return SSHBridgeMapping{}, fmt.Errorf("本地端口 %d 已被「%s」占用", m.LocalPort, existing.ServerName)
		}
	}

	now := time.Now().Unix()
	updated := false
	for i := range norm.Mappings {
		if norm.Mappings[i].ID == m.ID && m.ID != "" {
			m.CreatedAt = norm.Mappings[i].CreatedAt
			if m.CreatedAt == 0 {
				m.CreatedAt = now
			}
			norm.Mappings[i] = m
			updated = true
			break
		}
	}
	if !updated {
		if m.ID == "" {
			m.ID = newID()
		}
		if m.CreatedAt == 0 {
			m.CreatedAt = now
		}
		norm.Mappings = append(norm.Mappings, m)
	}
	sort.Slice(norm.Mappings, func(i, j int) bool {
		if norm.Mappings[i].LocalPort != norm.Mappings[j].LocalPort {
			return norm.Mappings[i].LocalPort < norm.Mappings[j].LocalPort
		}
		return norm.Mappings[i].CreatedAt < norm.Mappings[j].CreatedAt
	})
	s.cfg.SSHBridge = &norm
	return m, s.saveLocked()
}

func (s *Store) SetSSHBridgeMappingEnabled(id string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.SSHBridge == nil {
		return nil
	}
	for i := range s.cfg.SSHBridge.Mappings {
		if s.cfg.SSHBridge.Mappings[i].ID == id {
			s.cfg.SSHBridge.Mappings[i].Enabled = enabled
			return s.saveLocked()
		}
	}
	return nil
}

func (s *Store) DeleteSSHBridgeMapping(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.SSHBridge == nil {
		return nil
	}
	out := make([]SSHBridgeMapping, 0, len(s.cfg.SSHBridge.Mappings))
	for _, m := range s.cfg.SSHBridge.Mappings {
		if m.ID != id {
			out = append(out, m)
		}
	}
	s.cfg.SSHBridge.Mappings = out
	return s.saveLocked()
}

// BackfillSSHBridgeGroupNames syncs each mapping's GroupName from the latest loaded bastion resource list
// so existing mappings and exports stay accurately grouped by their bastion resource group (资源组).
func (s *Store) BackfillSSHBridgeGroupNames(profileID string, resources []ResourceItem) (SSHBridgeConfig, bool) {
	if len(resources) == 0 {
		return s.SSHBridgeConfig(), false
	}
	byResID := make(map[int]string, len(resources))
	for _, r := range resources {
		if g := strings.TrimSpace(r.GroupName); g != "" {
			byResID[r.ResourceID] = g
		}
	}
	if len(byResID) == 0 {
		return s.SSHBridgeConfig(), false
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.SSHBridge == nil || len(s.cfg.SSHBridge.Mappings) == 0 {
		return DefaultSSHBridgeConfig(), false
	}
	changed := false
	for i := range s.cfg.SSHBridge.Mappings {
		m := &s.cfg.SSHBridge.Mappings[i]
		if profileID != "" && m.ProfileID != "" && m.ProfileID != profileID {
			continue
		}
		if g, ok := byResID[m.ResourceID]; ok && m.GroupName != g {
			m.GroupName = g
			changed = true
		}
	}
	if changed {
		_ = s.saveLocked()
	}
	cp := *s.cfg.SSHBridge
	cp.Mappings = append([]SSHBridgeMapping(nil), cp.Mappings...)
	return cp, changed
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func newHexToken(numBytes int) string {
	b := make([]byte, numBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newBridgePassword() string {
	const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	raw := make([]byte, 12)
	_, _ = rand.Read(raw)
	out := make([]byte, len(raw))
	for i, b := range raw {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return "mg-" + string(out)
}
