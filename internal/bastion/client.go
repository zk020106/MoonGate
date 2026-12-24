package bastion

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrSessionExpired indicates the bastion session timed out or was logged out.
var ErrSessionExpired = errors.New("堡垒机会话已过期")

// EncodePassword replicates the Venustech USM V6 frontend $.fn.en() obfuscation:
// random 1-byte XOR key in [1, 254] prepended as 2 uppercase hex chars.
func EncodePassword(pwd string) string {
	if pwd == "" {
		return ""
	}
	n, err := rand.Int(rand.Reader, big.NewInt(254))
	key := byte(1)
	if err == nil {
		key = byte(n.Int64() + 1)
	}
	var sb strings.Builder
	sb.Grow(2 + len(pwd)*4)
	fmt.Fprintf(&sb, "%02X", key)
	for _, r := range pwd {
		code := int(r)
		if code <= 255 {
			fmt.Fprintf(&sb, "%02X", byte(code)^key)
		} else {
			fmt.Fprintf(&sb, "%02X%02X", byte(code>>8)^key, byte(code&0xFF)^key)
		}
	}
	return sb.String()
}

// Client handles authenticated HTTP calls against a Venustech USM V6 bastion host.
type Client struct {
	mu          sync.RWMutex
	baseURL     string
	host        string
	httpClient  *http.Client
	jar         *cookiejar.Jar
	loggedIn    bool
	username    string
	password    string
	defaultSize string
	defaultMode string
}

// NewClient creates a new bastion HTTP client for baseURL (e.g. https://bastion.example.com).
func NewClient(baseURL string) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "https://" + baseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("无效的堡垒机地址: %s", baseURL)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	// Inject SERVER_ADDR and SERVER_ADDR_FULL cookies required by Site&a=getParameter (sourceaddr).
	hostname := parsed.Hostname()
	fullURL := fmt.Sprintf("%s://%s", parsed.Scheme, parsed.Host)
	jar.SetCookies(parsed, []*http.Cookie{
		{Name: "SERVER_ADDR", Value: hostname, Path: "/", Secure: parsed.Scheme == "https"},
		{Name: "SERVER_ADDR_FULL", Value: url.QueryEscape(fullURL), Path: "/", Secure: parsed.Scheme == "https"},
	})

	tr := &http.Transport{
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
		MaxIdleConns:        16,
		IdleConnTimeout:     60 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}
	hc := &http.Client{
		Jar:       jar,
		Transport: tr,
		Timeout:   20 * time.Second,
		// Do not silently follow 302 redirects to /ops/Login so we can detect expired sessions cleanly.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if strings.Contains(req.URL.Path, "Login") {
				return http.ErrUseLastResponse
			}
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}

	return &Client{
		baseURL:     baseURL,
		host:        parsed.Host,
		httpClient:  hc,
		jar:         jar,
		defaultSize: "auto",
		defaultMode: "NORMAL",
	}, nil
}

func (c *Client) BaseURL() string { return c.baseURL }
func (c *Client) Host() string    { return c.host }

func (c *Client) refererFor(path string) string {
	if strings.HasPrefix(path, "/client") {
		return c.baseURL + "/client/"
	}
	return c.baseURL + "/ops/Login"
}

func (c *Client) doRaw(method, path string, form url.Values) ([]byte, int, string, error) {
	var body io.Reader
	if method == http.MethodPost {
		encoded := ""
		if form != nil {
			encoded = form.Encode()
		}
		body = strings.NewReader(encoded)
	}
	reqURL := c.baseURL + path
	req, err := http.NewRequest(method, reqURL, body)
	if err != nil {
		return nil, 0, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Origin", c.baseURL)
	req.Header.Set("Referer", c.refererFor(path))
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, resp.Header.Get("Location"), err
	}
	return data, resp.StatusCode, resp.Header.Get("Location"), nil
}

// doAPI performs an authenticated JSON call and auto-relogins once if the session timed out.
func (c *Client) doAPI(method, path string, form url.Values, allowRelogin bool) ([]byte, error) {
	data, code, loc, err := c.doRaw(method, path, form)
	if err != nil {
		return nil, err
	}
	expired := code == http.StatusFound && strings.Contains(loc, "Login")
	if !expired && code == http.StatusOK {
		var probe struct {
			Status flexInt `json:"status"`
			Error  string  `json:"error"`
			NNCode string  `json:"nncode"`
		}
		if json.Unmarshal(data, &probe) == nil {
			if int(probe.Status) == -2 || int(probe.Status) == -99 {
				expired = true
			}
		}
	}
	if expired {
		if allowRelogin {
			c.mu.RLock()
			u, p := c.username, c.password
			c.mu.RUnlock()
			if u != "" && p != "" {
				if _, _, err := c.Login(u, p, ""); err == nil {
					return c.doAPI(method, path, form, false)
				}
			}
		}
		c.mu.Lock()
		c.loggedIn = false
		c.mu.Unlock()
		return nil, ErrSessionExpired
	}
	if code >= 400 {
		return nil, fmt.Errorf("HTTP %d (%s)", code, path)
	}
	return data, nil
}

var (
	reVcshow     = regexp.MustCompile(`name="vcshow"\s+value="([^"]*)"`)
	reScreenSel  = regexp.MustCompile(`(?is)<select[^>]*name="screensize"[^>]*>(.*?)</select>`)
	reAccModeSel = regexp.MustCompile(`(?is)<select[^>]*name="accmode"[^>]*>(.*?)</select>`)
	reFirstOpt   = regexp.MustCompile(`(?i)<option[^>]*value="([^"]*)"`)
)

// FetchCaptcha fetches a fresh CAPTCHA image as a base64 data URL.
func (c *Client) FetchCaptcha() (string, error) {
	path := fmt.Sprintf("/ops/index.php?c=Login&a=LoadInterface&type=global&class=VerifyCode&if=SendImages&%d", time.Now().UnixNano())
	data, code, _, err := c.doRaw(http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	if code != http.StatusOK {
		return "", fmt.Errorf("获取验证码失败: HTTP %d", code)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}

// Login authenticates against /ops/Login + /ops/index.php?c=Login&a=Verify and initializes /client/.
// Returns (needCaptcha, needExtAuth, error).
func (c *Client) Login(username, password, captcha string) (bool, bool, error) {
	loginHTML, code, _, err := c.doRaw(http.MethodGet, "/ops/Login", nil)
	if err != nil {
		return false, false, fmt.Errorf("无法连接堡垒机: %w", err)
	}
	if code >= 400 {
		return false, false, fmt.Errorf("登录页返回 HTTP %d", code)
	}
	vcShow := false
	if m := reVcshow.FindSubmatch(loginHTML); len(m) > 1 && string(m[1]) == "1" {
		vcShow = true
	}
	if vcShow && strings.TrimSpace(captcha) == "" {
		return true, false, errors.New("需要输入验证码")
	}

	form := url.Values{
		"u": {strings.TrimSpace(username)},
		"p": {EncodePassword(password)},
	}
	if strings.TrimSpace(captcha) != "" {
		form.Set("c", strings.TrimSpace(captcha))
	}

	raw, code, _, err := c.doRaw(http.MethodPost, "/ops/index.php?c=Login&a=Verify", form)
	if err != nil {
		return false, false, fmt.Errorf("登录请求失败: %w", err)
	}
	if code >= 400 {
		return false, false, fmt.Errorf("登录接口返回 HTTP %d", code)
	}

	var resp struct {
		Status flexInt `json:"status"`
		Error  string  `json:"error"`
		Param  struct {
			Status   flexInt `json:"status"`
			URL      string  `json:"url"`
			Username string  `json:"username"`
			Key      string  `json:"key"`
		} `json:"param"`
		Ext struct {
			Global struct {
				VCode struct {
					SW flexInt `json:"sw"`
				} `json:"vcode"`
			} `json:"global"`
		} `json:"ext"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return false, false, fmt.Errorf("登录响应解析失败: %w", err)
	}

	needCap := int(resp.Ext.Global.VCode.SW) == 1
	if int(resp.Status) != 0 {
		msg := resp.Error
		if msg == "" {
			msg = "用户名或密码错误"
		}
		return needCap, false, errors.New(msg)
	}

	if int(resp.Param.Status) == 0 {
		return false, true, errors.New("该账号启用了二级/增强认证，当前版本暂未配置二次认证")
	}

	// Visit /client/ to initialize client session & parse default screensize/accmode.
	clientHTML, _, _, err := c.doRaw(http.MethodGet, "/client/", nil)
	if err == nil {
		c.mu.Lock()
		if m := reScreenSel.FindSubmatch(clientHTML); len(m) > 1 {
			if o := reFirstOpt.FindSubmatch(m[1]); len(o) > 1 {
				c.defaultSize = string(o[1])
			}
		}
		if m := reAccModeSel.FindSubmatch(clientHTML); len(m) > 1 {
			if o := reFirstOpt.FindSubmatch(m[1]); len(o) > 1 {
				c.defaultMode = string(o[1])
			}
		}
		c.mu.Unlock()
	}

	c.mu.Lock()
	c.loggedIn = true
	c.username = strings.TrimSpace(username)
	c.password = password
	c.mu.Unlock()

	return false, false, nil
}

// Heartbeat pings Site&a=getTimingData to keep the bhsid session alive.
func (c *Client) Heartbeat() error {
	_, err := c.doAPI(http.MethodGet, "/client/index.php?c=Site&a=getTimingData", nil, true)
	return err
}

// GetResourceGroups fetches system resource groups.
func (c *Client) GetResourceGroups() ([]ResourceGroup, error) {
	raw, err := c.doAPI(http.MethodPost, "/client/Site-getResourceGroups", nil, true)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Status flexInt `json:"status"`
		Error  string  `json:"error"`
		Data   []struct {
			ID    flexInt `json:"id"`
			Name  string  `json:"name"`
			Total flexInt `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	if int(resp.Status) != 0 {
		return nil, errors.New(nonEmpty(resp.Error, "获取资源组失败"))
	}
	out := make([]ResourceGroup, 0, len(resp.Data))
	for _, g := range resp.Data {
		out = append(out, ResourceGroup{ID: int(g.ID), Name: g.Name, Total: int(g.Total)})
	}
	return out, nil
}

// GetCustomResourceGroups fetches user custom/favorite groups.
func (c *Client) GetCustomResourceGroups() ([]ResourceGroup, error) {
	raw, err := c.doAPI(http.MethodPost, "/client/Site-getCustomResourceGroups", nil, true)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Status flexInt `json:"status"`
		Error  string  `json:"error"`
		Data   []struct {
			ID    flexInt `json:"id"`
			Name  string  `json:"name"`
			Total flexInt `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	if int(resp.Status) != 0 {
		return nil, errors.New(nonEmpty(resp.Error, "获取收藏分组失败"))
	}
	out := make([]ResourceGroup, 0, len(resp.Data))
	for _, g := range resp.Data {
		out = append(out, ResourceGroup{ID: int(g.ID), Name: g.Name, Total: int(g.Total)})
	}
	return out, nil
}

func (c *Client) AddCustomGroup(name string) error {
	raw, err := c.doAPI(http.MethodPost, "/client/Site-addCustomResourceGroup", url.Values{"id": {""}, "name": {strings.TrimSpace(name)}}, true)
	if err != nil {
		return err
	}
	return checkStatusJSON(raw, "添加收藏分组失败")
}

func (c *Client) UpdateCustomGroup(id int, name string) error {
	raw, err := c.doAPI(http.MethodPost, "/client/Site-updateCustomResourceGroup", url.Values{"id": {strconv.Itoa(id)}, "name": {strings.TrimSpace(name)}}, true)
	if err != nil {
		return err
	}
	return checkStatusJSON(raw, "修改收藏分组失败")
}

func (c *Client) DeleteCustomGroup(id int) error {
	raw, err := c.doAPI(http.MethodGet, fmt.Sprintf("/client/Site-deleteCustomResourceGroup?id=%d", id), nil, true)
	if err != nil {
		return err
	}
	return checkStatusJSON(raw, "删除收藏分组失败")
}

func (c *Client) AddResourceToCustomGroup(groupID, resourceID int) error {
	raw, err := c.doAPI(http.MethodPost, "/client/Site-addCustomResource", url.Values{
		"groupid":    {strconv.Itoa(groupID)},
		"resourceid": {strconv.Itoa(resourceID)},
	}, true)
	if err != nil {
		return err
	}
	return checkStatusJSON(raw, "收藏资源失败")
}

func (c *Client) DeleteResourceFromCustomGroup(groupID, resourceID int) error {
	raw, err := c.doAPI(http.MethodPost, "/client/Site-deleteCustomResource", url.Values{
		"groupid":    {strconv.Itoa(groupID)},
		"resourceid": {strconv.Itoa(resourceID)},
	}, true)
	if err != nil {
		return err
	}
	return checkStatusJSON(raw, "移出收藏失败")
}

// GetAccessHistory fetches recently accessed resources.
func (c *Client) GetAccessHistory() ([]AccessHistoryItem, error) {
	raw, err := c.doAPI(http.MethodGet, "/client/Site-getAccessHistory", nil, true)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Status flexInt `json:"status"`
		Data   []struct {
			ResourceID   flexInt `json:"resourceid"`
			ResourceName string  `json:"resourcename"`
			ServiceID    flexInt `json:"serviceid"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	out := make([]AccessHistoryItem, 0, len(resp.Data))
	for _, h := range resp.Data {
		out = append(out, AccessHistoryItem{
			ResourceID:   int(h.ResourceID),
			ResourceName: h.ResourceName,
			ServiceID:    int(h.ServiceID),
		})
	}
	return out, nil
}

// GetResources fetches servers in a system resource group.
func (c *Client) GetResources(groupID, page, pageSize int) (ResourcePage, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	path := fmt.Sprintf("/client/Site-getResources?groupid=%d&page=%d&pageSize=%d", groupID, page, pageSize)
	return c.fetchResourcePage(path)
}

// GetCustomResources fetches servers in a user custom/favorite group.
func (c *Client) GetCustomResources(groupID, page, pageSize int) (ResourcePage, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	path := fmt.Sprintf("/client/Site-getCustomResources?groupid=%d&page=%d&pageSize=%d", groupID, page, pageSize)
	return c.fetchResourcePage(path)
}

// SearchResources queries servers by keyword across all authorized assets.
func (c *Client) SearchResources(keyword string, page, pageSize int) (ResourcePage, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	q := url.Values{
		"c":        {"Site"},
		"a":        {"getResourceList"},
		"keyword":  {strings.TrimSpace(keyword)},
		"page":     {strconv.Itoa(page)},
		"pageSize": {strconv.Itoa(pageSize)},
	}
	return c.fetchResourcePage("/client/index.php?" + q.Encode())
}

// GetResourceByID fetches a single resource record.
func (c *Client) GetResourceByID(resourceID int) (ResourcePage, error) {
	path := fmt.Sprintf("/client/index.php?c=Site&a=getResourceList&resourceid=%d&pageSize=10", resourceID)
	return c.fetchResourcePage(path)
}

func (c *Client) fetchResourcePage(path string) (ResourcePage, error) {
	raw, err := c.doAPI(http.MethodGet, path, nil, true)
	if err != nil {
		return ResourcePage{}, err
	}
	var resp struct {
		Status flexInt `json:"status"`
		Error  string  `json:"error"`
		Data   []struct {
			ResourceID   flexInt  `json:"resourceid"`
			ResourceName string   `json:"resourcename"`
			GroupID      flexInt  `json:"groupid"`
			GroupName    string   `json:"groupname"`
			IPs          flexStrs `json:"ips"`
			Domains      flexStrs `json:"domains"`
			Services     []struct {
				ServiceID   flexInt `json:"serviceid"`
				ServiceName string  `json:"servicename"`
				ServiceType flexInt `json:"servicetype"`
			} `json:"services"`
		} `json:"data"`
		Page struct {
			Count   flexInt `json:"count"`
			Size    flexInt `json:"size"`
			Current flexInt `json:"current"`
			Total   flexInt `json:"total"`
		} `json:"page"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return ResourcePage{}, fmt.Errorf("解析资源列表失败: %w", err)
	}
	if int(resp.Status) != 0 {
		return ResourcePage{}, errors.New(nonEmpty(resp.Error, "获取服务器列表失败"))
	}
	items := make([]ResourceItem, 0, len(resp.Data))
	for _, r := range resp.Data {
		svcs := make([]ServiceBrief, 0, len(r.Services))
		for _, s := range r.Services {
			svcs = append(svcs, ServiceBrief{
				ServiceID:   int(s.ServiceID),
				ServiceName: s.ServiceName,
				ServiceType: int(s.ServiceType),
			})
		}
		items = append(items, ResourceItem{
			ResourceID:   int(r.ResourceID),
			ResourceName: r.ResourceName,
			GroupID:      int(r.GroupID),
			GroupName:    r.GroupName,
			IPs:          []string(r.IPs),
			Domains:      []string(r.Domains),
			Services:     svcs,
		})
	}
	return ResourcePage{
		Data: items,
		Page: PageInfo{
			Count:   int(resp.Page.Count),
			Size:    int(resp.Page.Size),
			Current: int(resp.Page.Current),
			Total:   int(resp.Page.Total),
		},
	}, nil
}

// GetAllLocalTools paginates through Site&a=getLocalToolList and returns all tools.
func (c *Client) GetAllLocalTools() ([]LocalTool, error) {
	all := make([]LocalTool, 0, 32)
	for page := 1; page <= 20; page++ {
		raw, err := c.doAPI(http.MethodGet, fmt.Sprintf("/client/index.php?c=Site&a=getLocalToolList&page=%d", page), nil, true)
		if err != nil {
			return nil, err
		}
		var resp struct {
			Status flexInt `json:"status"`
			Error  string  `json:"error"`
			Data   []struct {
				ToolID   flexInt `json:"toolid"`
				Name     string  `json:"name"`
				ToolPath string  `json:"toolpath"`
			} `json:"data"`
			Page struct {
				Current flexInt `json:"current"`
				Total   flexInt `json:"total"`
			} `json:"page"`
		}
		if err := json.Unmarshal(raw, &resp); err != nil {
			return nil, err
		}
		if int(resp.Status) != 0 {
			return nil, errors.New(nonEmpty(resp.Error, "获取本地工具列表失败"))
		}
		for _, t := range resp.Data {
			all = append(all, LocalTool{
				ToolID:   int(t.ToolID),
				Name:     t.Name,
				ToolPath: t.ToolPath,
			})
		}
		total := int(resp.Page.Total)
		if total <= 0 || page >= total {
			break
		}
	}
	return all, nil
}

// UpdateLocalTool saves a local executable path for toolID on the bastion server.
func (c *Client) UpdateLocalTool(toolID int, toolPath string) error {
	form := url.Values{
		"toolid":   {strconv.Itoa(toolID)},
		"toolpath": {strings.TrimSpace(toolPath)},
	}
	raw, err := c.doAPI(http.MethodPost, "/client/index.php?c=Site&a=updateLocalTool", form, true)
	if err != nil {
		return err
	}
	return checkStatusJSON(raw, "保存工具路径失败")
}

// GetService fetches accounts, tools, RDP flags, and last access info for serviceID.
func (c *Client) GetService(serviceID int) (ServiceDetail, error) {
	raw, err := c.doAPI(http.MethodGet, fmt.Sprintf("/client/index.php?c=Site&a=getService&serviceid=%d", serviceID), nil, true)
	if err != nil {
		return ServiceDetail{}, err
	}
	var resp struct {
		Status                  flexInt           `json:"status"`
		Error                   string            `json:"error"`
		Accounts                []json.RawMessage `json:"accounts"`
		Tools                   []struct {
			ToolID   flexInt `json:"toolid"`
			ToolName string  `json:"toolname"`
			ToolPath string  `json:"toolpath"`
			Icon     string  `json:"icon"`
		} `json:"tools"`
		ProxyTools []struct {
			ID   flexInt `json:"id"`
			Name string  `json:"name"`
			Icon string  `json:"icon"`
		} `json:"proxyTools"`
		CustomAccountSwitch     flexBool        `json:"customAccountSwitch"`
		CustomAccountSaveSwitch flexBool        `json:"customAccountSaveSwitch"`
		RDPClipboard            flexBool        `json:"rdpclipboard"`
		RDPDisk                 flexBool        `json:"rdpdisk"`
		SupportRDPApp           flexBool        `json:"supportrdpapp"`
		Access                  json.RawMessage `json:"access"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return ServiceDetail{}, fmt.Errorf("解析服务详情失败: %w", err)
	}
	if int(resp.Status) != 0 {
		return ServiceDetail{}, errors.New(nonEmpty(resp.Error, "获取服务详情失败"))
	}

	detail := ServiceDetail{
		ServiceID:               serviceID,
		Accounts:                make([]ServiceAccount, 0, len(resp.Accounts)),
		LocalTools:              make([]LocalTool, 0, len(resp.Tools)),
		ProxyTools:              make([]ProxyTool, 0, len(resp.ProxyTools)),
		CustomAccountSwitch:     bool(resp.CustomAccountSwitch),
		CustomAccountSaveSwitch: bool(resp.CustomAccountSaveSwitch),
		RDPClipboard:            bool(resp.RDPClipboard),
		RDPDisk:                 bool(resp.RDPDisk),
		SupportRDPApp:           bool(resp.SupportRDPApp),
	}

	for _, rawAcc := range resp.Accounts {
		var arr []json.RawMessage
		if json.Unmarshal(rawAcc, &arr) != nil || len(arr) < 2 {
			continue
		}
		acc := ServiceAccount{
			ID:          rawToString(arr[0]),
			Name:        rawToString(arr[1]),
			ParamGroups: [][]AccountParamKV{},
		}
		if len(arr) >= 3 {
			var groups [][][]json.RawMessage
			if json.Unmarshal(arr[2], &groups) == nil {
				for _, g := range groups {
					kvList := make([]AccountParamKV, 0, len(g))
					for _, pair := range g {
						if len(pair) >= 2 {
							kv := AccountParamKV{
								Key:   rawToString(pair[0]),
								Value: rawToString(pair[1]),
							}
							if len(pair) >= 3 {
								kv.AhkID = rawToString(pair[2])
							}
							kvList = append(kvList, kv)
						}
					}
					if len(kvList) > 0 {
						acc.ParamGroups = append(acc.ParamGroups, kvList)
					}
				}
			}
		}
		if len(arr) >= 4 {
			acc.IsPrivileged = rawToBool(arr[3])
		}
		if len(arr) >= 5 {
			acc.OnlySwitchFromNormal = rawToBool(arr[4])
		}
		detail.Accounts = append(detail.Accounts, acc)
	}

	for _, t := range resp.Tools {
		detail.LocalTools = append(detail.LocalTools, LocalTool{
			ToolID:   int(t.ToolID),
			Name:     t.ToolName,
			ToolPath: t.ToolPath,
			Icon:     t.Icon,
		})
	}
	for _, pt := range resp.ProxyTools {
		detail.ProxyTools = append(detail.ProxyTools, ProxyTool{
			ID:   int(pt.ID),
			Name: pt.Name,
			Icon: pt.Icon,
		})
	}

	if len(resp.Access) > 2 && resp.Access[0] == '{' {
		var accObj struct {
			ToolType flexInt `json:"tooltype"`
			ExtAttr  struct {
				AccessAddr string          `json:"accessaddr"`
				AccountID  json.RawMessage `json:"accountid"`
				ToolID     flexInt         `json:"toolid"`
			} `json:"extattr"`
			Param map[string]json.RawMessage `json:"param"`
		}
		if json.Unmarshal(resp.Access, &accObj) == nil {
			la := &LastAccessInfo{
				AccessAddr: accObj.ExtAttr.AccessAddr,
				AccountID:  rawToString(accObj.ExtAttr.AccountID),
				ToolType:   int(accObj.ToolType),
				ToolID:     int(accObj.ExtAttr.ToolID),
				Params:     map[string]string{},
			}
			for k, v := range accObj.Param {
				la.Params[k] = rawToString(v)
			}
			detail.LastAccess = la
		}
	}

	return detail, nil
}

// GetParameter requests the encrypted SSO launch parameter for tunnel.exe / app.exe.
func (c *Client) GetParameter(req ConnectRequest) (parameter string, newAccountID string, err error) {
	c.mu.RLock()
	screenSize := req.ScreenSize
	if screenSize == "" {
		screenSize = c.defaultSize
	}
	accMode := req.AccMode
	if accMode == "" {
		accMode = c.defaultMode
	}
	c.mu.RUnlock()

	toolType := req.ToolType
	if toolType == 0 {
		toolType = 2 // default local tool
	}
	rdpClip := "0"
	if req.RDPClipboard {
		rdpClip = "1"
	}
	rdpDisk := "0"
	if req.RDPDisk && toolType != 1 {
		rdpDisk = "1"
	}
	saveAcc := "0"
	if req.SaveAccount {
		saveAcc = "1"
	}

	form := url.Values{
		"resourceip":      {req.ResourceIP},
		"serviceid":       {strconv.Itoa(req.ServiceID)},
		"accountid":       {req.AccountID},
		"tooltype":        {strconv.Itoa(toolType)},
		"toolid":          {strconv.Itoa(req.ToolID)},
		"screensize":      {screenSize},
		"accmode":         {accMode},
		"rdpclipboard":    {rdpClip},
		"rdpdisk":         {rdpDisk},
		"accountName":     {req.AccountName},
		"accountPassword": {EncodePassword(req.AccountPassword)},
		"saveAccount":     {saveAcc},
		"appserverid":     {req.AppServerID},
		"repeatTimes":     {""},
		"privAccountid":   {req.PrivAccountID},
	}
	for _, d := range req.DiskMap {
		form.Add("diskmap[]", d)
	}
	for i, kv := range req.AccountParams {
		form.Set(fmt.Sprintf("accountParams[%d][0]", i), kv.Key)
		form.Set(fmt.Sprintf("accountParams[%d][1]", i), kv.Value)
	}

	raw, err := c.doAPI(http.MethodPost, "/client/index.php?c=Site&a=getParameter", form, true)
	if err != nil {
		return "", "", err
	}

	var resp struct {
		Status              flexInt         `json:"status"`
		Error               string          `json:"error"`
		Parameter           string          `json:"parameter"`
		NewAccountID        json.RawMessage `json:"newAccountID"`
		NeedSelectAppServer flexBool        `json:"needselectappserver"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", "", fmt.Errorf("解析连接参数失败: %w", err)
	}
	if int(resp.Status) != 0 && resp.Parameter == "" {
		return "", "", errors.New(nonEmpty(resp.Error, "获取连接参数失败"))
	}
	if resp.Parameter == "" {
		return "", "", errors.New(nonEmpty(resp.Error, "服务端未返回连接参数"))
	}
	return resp.Parameter, rawToString(resp.NewAccountID), nil
}

// DownloadRunAppJar downloads /client/files/runapp.jar from the bastion host.
func (c *Client) DownloadRunAppJar() ([]byte, error) {
	data, code, _, err := c.doRaw(http.MethodGet, "/client/files/runapp.jar", nil)
	if err != nil {
		return nil, err
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("下载 runapp.jar 失败: HTTP %d", code)
	}
	return data, nil
}

// --- Flexible JSON helpers for PHP loose typing ---

type flexInt int

func (f *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" || s == `""` || s == "false" {
		*f = 0
		return nil
	}
	if s == "true" {
		*f = 1
		return nil
	}
	s = strings.Trim(s, `"`)
	if s == "" {
		*f = 0
		return nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		if fv, err2 := strconv.ParseFloat(s, 64); err2 == nil {
			*f = flexInt(int(fv))
			return nil
		}
		*f = 0
		return nil
	}
	*f = flexInt(v)
	return nil
}

type flexBool bool

func (f *flexBool) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.TrimSpace(string(b)), `"`)
	switch strings.ToLower(s) {
	case "true", "1", "yes":
		*f = true
	default:
		*f = false
	}
	return nil
}

type flexStrs []string

func (f *flexStrs) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" || s == `""` || s == "false" {
		*f = []string{}
		return nil
	}
	var arr []string
	if err := json.Unmarshal(b, &arr); err == nil {
		*f = arr
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err == nil {
		out := make([]string, 0, len(m))
		for _, v := range m {
			out = append(out, v)
		}
		*f = out
		return nil
	}
	*f = []string{}
	return nil
}

func rawToString(b json.RawMessage) string {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		return ""
	}
	var str string
	if json.Unmarshal(b, &str) == nil {
		return str
	}
	return strings.Trim(s, `"`)
}

func rawToBool(b json.RawMessage) bool {
	s := strings.Trim(strings.TrimSpace(string(b)), `"`)
	return s == "1" || strings.EqualFold(s, "true")
}

func checkStatusJSON(raw []byte, fallback string) error {
	var resp struct {
		Status flexInt `json:"status"`
		Error  string  `json:"error"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return err
	}
	if int(resp.Status) != 0 {
		return errors.New(nonEmpty(resp.Error, fallback))
	}
	return nil
}

func nonEmpty(s, fallback string) string {
	if strings.TrimSpace(s) != "" {
		return s
	}
	return fallback
}
