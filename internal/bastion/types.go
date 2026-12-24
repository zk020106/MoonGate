package bastion

// Profile represents a saved Venustech USM V6 bastion host account.
type Profile struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	BaseURL    string `json:"baseUrl"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	LastUsedAt int64  `json:"lastUsedAt"`
}

// SessionStatus describes the live bastion session & heartbeat state.
type SessionStatus struct {
	Connected       bool   `json:"connected"`
	Connecting      bool   `json:"connecting"`
	ProfileID       string `json:"profileId"`
	ProfileName     string `json:"profileName"`
	BaseURL         string `json:"baseUrl"`
	Username        string `json:"username"`
	LastHeartbeatAt int64  `json:"lastHeartbeatAt"`
	LastError       string `json:"lastError"`
	NeedCaptcha     bool   `json:"needCaptcha"`
	CaptchaDataURL  string `json:"captchaDataUrl"`
	NeedExtAuth     bool   `json:"needExtAuth"`
	ExtAuthType     int    `json:"extAuthType"`
}

// ResourceGroup represents a system or custom resource group.
type ResourceGroup struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Total int    `json:"total"`
}

// ServiceBrief represents a service attached to a server resource.
type ServiceBrief struct {
	ServiceID   int    `json:"serviceId"`
	ServiceName string `json:"serviceName"`
	ServiceType int    `json:"serviceType"`
}

// ResourceItem represents a server/host asset returned by the bastion.
type ResourceItem struct {
	ResourceID   int            `json:"resourceId"`
	ResourceName string         `json:"resourceName"`
	GroupID      int            `json:"groupId"`
	GroupName    string         `json:"groupName"`
	IPs          []string       `json:"ips"`
	Domains      []string       `json:"domains"`
	Services     []ServiceBrief `json:"services"`
}

// PageInfo represents pagination metadata.
type PageInfo struct {
	Count   int `json:"count"`
	Size    int `json:"size"`
	Current int `json:"current"`
	Total   int `json:"total"`
}

// ResourcePage holds a paginated list of resources.
type ResourcePage struct {
	Data []ResourceItem `json:"data"`
	Page PageInfo       `json:"page"`
}

// AccessHistoryItem represents a recently accessed resource+service.
type AccessHistoryItem struct {
	ResourceID   int    `json:"resourceId"`
	ResourceName string `json:"resourceName"`
	ServiceID    int    `json:"serviceId"`
}

// SidebarData bundles groups, custom groups, and access history for fast UI loading.
type SidebarData struct {
	Groups       []ResourceGroup     `json:"groups"`
	CustomGroups []ResourceGroup     `json:"customGroups"`
	History      []AccessHistoryItem `json:"history"`
}

// LocalTool represents a configurable local client tool on the bastion.
type LocalTool struct {
	ToolID   int    `json:"toolId"`
	Name     string `json:"name"`
	ToolPath string `json:"toolPath"`
	Icon     string `json:"icon"`
}

// ProxyTool represents an app-proxy published tool.
type ProxyTool struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

// AccountParamKV is a single key-value pair on an account parameter group.
type AccountParamKV struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	AhkID string `json:"ahkId,omitempty"`
}

// ServiceAccount represents a target account for a service.
type ServiceAccount struct {
	ID                   string             `json:"id"`
	Name                 string             `json:"name"`
	ParamGroups          [][]AccountParamKV `json:"paramGroups"`
	IsPrivileged         bool               `json:"isPrivileged"`
	OnlySwitchFromNormal bool               `json:"onlySwitchFromNormal"`
}

// LastAccessInfo remembers the last used account/tool/RDP settings for a service.
type LastAccessInfo struct {
	AccessAddr   string            `json:"accessAddr"`
	AccountID    string            `json:"accountId"`
	ToolType     int               `json:"toolType"`
	ToolID       int               `json:"toolId"`
	Params       map[string]string `json:"params"`
}

// ServiceDetail contains everything needed to connect to a service.
type ServiceDetail struct {
	ServiceID               int              `json:"serviceId"`
	Accounts                []ServiceAccount `json:"accounts"`
	LocalTools              []LocalTool      `json:"localTools"`
	ProxyTools              []ProxyTool      `json:"proxyTools"`
	CustomAccountSwitch     bool             `json:"customAccountSwitch"`
	CustomAccountSaveSwitch bool             `json:"customAccountSaveSwitch"`
	RDPClipboard            bool             `json:"rdpClipboard"`
	RDPDisk                 bool             `json:"rdpDisk"`
	SupportRDPApp           bool             `json:"supportRdpApp"`
	LastAccess              *LastAccessInfo  `json:"lastAccess,omitempty"`
}

// ConnectRequest contains parameters to obtain a bastion SSO launch payload and launch the local tool.
type ConnectRequest struct {
	ServerName      string           `json:"serverName"`
	ResourceIP      string           `json:"resourceIp"`
	ServiceID       int              `json:"serviceId"`
	ServiceType     int              `json:"serviceType"`
	AccountID       string           `json:"accountId"`
	ToolType        int              `json:"toolType"`     // 2 = local tool (tunnel.exe), 1 = app proxy (app.exe)
	ToolID          int              `json:"toolId"`       // Cloud proxy tool ID when toolType == 1 (ignored/auto-picked when toolType == 2)
	LocalToolKey    string           `json:"localToolKey"` // Pure local tool key: "netcatty", "dbx", "xshell", "navicat", ...
	AccountParams   []AccountParamKV `json:"accountParams"`
	ScreenSize      string           `json:"screenSize"`
	AccMode         string           `json:"accMode"`
	RDPClipboard    bool             `json:"rdpClipboard"`
	RDPDisk         bool             `json:"rdpDisk"`
	DiskMap         []string         `json:"diskMap"`
	AccountName     string           `json:"accountName"`
	AccountPassword string           `json:"accountPassword"`
	SaveAccount     bool             `json:"saveAccount"`
	AppServerID     string           `json:"appServerId"`
	PrivAccountID   string           `json:"privAccountId"`
}

// ConnectResult reports the outcome of launching a client tool.
type ConnectResult struct {
	Launched     bool   `json:"launched"`
	Executable   string `json:"executable"`
	NewAccountID string `json:"newAccountId,omitempty"`
	Message      string `json:"message"`
}
