package bastion

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/csv"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

// SSHBridgeStatus describes the live runtime state of a single static-port SSH bridge listener.
type SSHBridgeStatus struct {
	MappingID      string `json:"mappingId"`
	Listening      bool   `json:"listening"`
	ListenAddr     string `json:"listenAddr"`
	ListenErr      string `json:"listenErr,omitempty"`
	ActiveClients  int    `json:"activeClients"`
	ActiveChannels int    `json:"activeChannels"`
	UpstreamOnline bool   `json:"upstreamOnline"`
	LastError      string `json:"lastError,omitempty"`
	LastUsedAt     int64  `json:"lastUsedAt,omitempty"`
}

// UpstreamDialFunc opens an authenticated upstream SSH client to the target bastion asset.
type UpstreamDialFunc func(ctx context.Context, m SSHBridgeMapping) (*ssh.Client, error)

// SSHBridgeManager manages per-asset fixed loopback SSH listeners that transparently
// bridge standard SSH clients (shell, PTY, exec, SFTP, local/remote port forwarding)
// to Venustech bastion ephemeral tunnels on demand.
type SSHBridgeManager struct {
	mu          sync.RWMutex
	cfg         SSHBridgeConfig
	dialUp      UpstreamDialFunc
	onChange    func()
	onAuthError func(profileID, reason string)
	idleTimeout time.Duration
	handoffMu   sync.Mutex
	runners     map[string]*bridgeRunner
	closed      bool
}

func NewSSHBridgeManager(dialUp UpstreamDialFunc, onChange func()) *SSHBridgeManager {
	return &SSHBridgeManager{
		cfg:         DefaultSSHBridgeConfig(),
		dialUp:      dialUp,
		onChange:    onChange,
		idleTimeout: 45 * time.Second,
		runners:     make(map[string]*bridgeRunner),
	}
}

func (m *SSHBridgeManager) SetAuthErrorHandler(fn func(profileID, reason string)) {
	m.mu.Lock()
	m.onAuthError = fn
	m.mu.Unlock()
}

func (m *SSHBridgeManager) SetIdleTimeout(d time.Duration) {
	m.mu.Lock()
	m.idleTimeout = d
	m.mu.Unlock()
}

func (m *SSHBridgeManager) notifyChange() {
	m.mu.RLock()
	cb := m.onChange
	m.mu.RUnlock()
	if cb != nil {
		cb()
	}
}

// Sync reconciles active TCP listeners with the latest SSHBridgeConfig.
// Updating the global password takes effect immediately without interrupting active sessions.
func (m *SSHBridgeManager) Sync(cfg SSHBridgeConfig) {
	cfg = cfg.Normalized()

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	prevSeed := m.cfg.HostKeySeed
	m.cfg = cfg

	desired := make(map[string]SSHBridgeMapping, len(cfg.Mappings))
	for _, mp := range cfg.Mappings {
		desired[mp.ID] = mp
	}

	var toStop []*bridgeRunner
	for id, r := range m.runners {
		mp, ok := desired[id]
		if !ok || !mp.Enabled || r.port != mp.LocalPort || prevSeed != cfg.HostKeySeed {
			toStop = append(toStop, r)
			delete(m.runners, id)
		} else {
			r.updateMapping(mp)
		}
	}

	var toStart []*bridgeRunner
	for _, mp := range cfg.Mappings {
		if !mp.Enabled {
			continue
		}
		if _, exists := m.runners[mp.ID]; exists {
			continue
		}
		r := newBridgeRunner(m, mp, cfg.HostKeySeed)
		m.runners[mp.ID] = r
		toStart = append(toStart, r)
	}
	m.mu.Unlock()

	for _, r := range toStop {
		r.stop()
	}
	for _, r := range toStart {
		r.start()
	}
	m.notifyChange()
}

// StopAll shuts down every listener and closes all cached upstream tunnels.
func (m *SSHBridgeManager) StopAll() {
	m.mu.Lock()
	m.closed = true
	runners := make([]*bridgeRunner, 0, len(m.runners))
	for _, r := range m.runners {
		runners = append(runners, r)
	}
	m.runners = make(map[string]*bridgeRunner)
	m.mu.Unlock()

	for _, r := range runners {
		r.stop()
	}
	m.notifyChange()
}

// ResetUpstream closes any cached upstream SSH client for the given mapping ID so the next
// connection triggers a brand-new bastion tunnel.
func (m *SSHBridgeManager) ResetUpstream(mappingID string) {
	m.mu.RLock()
	r := m.runners[mappingID]
	m.mu.RUnlock()
	if r != nil {
		r.resetUpstream()
		m.notifyChange()
	}
}

// Statuses returns a snapshot map of mappingID -> live runtime status.
func (m *SSHBridgeManager) Statuses() map[string]SSHBridgeStatus {
	m.mu.RLock()
	runners := make(map[string]*bridgeRunner, len(m.runners))
	for k, v := range m.runners {
		runners[k] = v
	}
	m.mu.RUnlock()

	out := make(map[string]SSHBridgeStatus, len(runners))
	for id, r := range runners {
		out[id] = r.status()
	}
	return out
}

// ListenAddr returns the actual bound address for a mapping (useful in tests with ephemeral ports).
func (m *SSHBridgeManager) ListenAddr(mappingID string) string {
	m.mu.RLock()
	r := m.runners[mappingID]
	m.mu.RUnlock()
	if r == nil {
		return ""
	}
	return r.status().ListenAddr
}

func (m *SSHBridgeManager) verifyLocalPassword(pass []byte) bool {
	m.mu.RLock()
	expected := m.cfg.Password
	m.mu.RUnlock()
	if expected == "" {
		return false
	}
	return subtle.ConstantTimeCompare(pass, []byte(expected)) == 1
}

func (m *SSHBridgeManager) verifyBridgeClientKey(key ssh.PublicKey) bool {
	if key == nil {
		return false
	}
	m.mu.RLock()
	seed := m.cfg.HostKeySeed
	m.mu.RUnlock()
	if strings.TrimSpace(seed) == "" {
		return false
	}
	_, expectedPub, err := deriveBridgeClientKeyPair(seed)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(key.Marshal(), expectedPub.Marshal()) == 1
}

// DialBastionUpstream requests a fresh Venustech tunnel.exe session via MoonGate's putty.exe shim
// and returns an authenticated upstream *ssh.Client without ever writing the ephemeral password to disk.
func (m *SSHBridgeManager) DialBastionUpstream(
	ctx context.Context,
	client *Client,
	launcher *Launcher,
	mp SSHBridgeMapping,
) (*ssh.Client, error) {
	if client == nil || launcher == nil {
		return nil, errors.New("堡垒机客户端未初始化")
	}

	// Fetch service detail to resolve account parameter groups if needed.
	detail, err := client.GetService(mp.ServiceID)
	if err != nil {
		return nil, fmt.Errorf("获取服务配置失败: %w", err)
	}
	var accParams []AccountParamKV
	for _, acc := range detail.Accounts {
		if acc.ID == mp.AccountID {
			if len(acc.ParamGroups) > 0 {
				accParams = acc.ParamGroups[0]
			}
			break
		}
	}

	req := ConnectRequest{
		ServerName:    mp.ServerName,
		ResourceIP:    mp.ServerIP,
		ServiceID:     mp.ServiceID,
		ServiceType:   mp.ServiceType,
		AccountID:     mp.AccountID,
		ToolType:      2,
		ToolID:        1, // PUTTY carrier
		AccountParams: accParams,
	}
	hexParam, _, err := client.GetParameter(req)
	if err != nil {
		return nil, fmt.Errorf("申请堡垒机隧道参数失败: %w", err)
	}

	// Serialize tunnel.exe -> putty.exe shim handoff so concurrent bridge dials never mix ports.
	m.handoffMu.Lock()
	handoff, err := m.runTunnelHandoffLocked(ctx, client, launcher, hexParam, mp)
	m.handoffMu.Unlock()
	if err != nil {
		return nil, err
	}

	upAddr := net.JoinHostPort(handoff.Host, handoff.Port)
	return dialUpstreamSSH(ctx, upAddr, handoff.User, handoff.Pass)
}

func (m *SSHBridgeManager) runTunnelHandoffLocked(
	ctx context.Context,
	client *Client,
	launcher *Launcher,
	hexParam string,
	mp SSHBridgeMapping,
) (*sshBridgeHandoffPayload, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("创建本地回传监听失败: %w", err)
	}
	defer ln.Close()

	token := newHexToken(16)
	job := BridgeJob{
		ID:            newID(),
		Kind:          "ssh-bridge",
		CallbackAddr:  ln.Addr().String(),
		CallbackToken: token,
		ServerName:    mp.ServerName,
		ServerIP:      mp.ServerIP,
		ServiceType:   mp.ServiceType,
		Username:      mp.AccountName,
	}
	tool := LocalToolConfig{
		Key:        "ssh-bridge",
		Name:       "SSH Bridge",
		Mode:       "bridge-ssh-server",
		TunnelName: "PUTTY",
		Builtin:    true,
	}

	type acceptRes struct {
		payload *sshBridgeHandoffPayload
		err     error
	}
	resCh := make(chan acceptRes, 1)
	go func() {
		deadline := time.Now().Add(20 * time.Second)
		if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
			deadline = d
		}
		if tcpLn, ok := ln.(*net.TCPListener); ok {
			_ = tcpLn.SetDeadline(deadline)
		}
		for {
			conn, aerr := ln.Accept()
			if aerr != nil {
				resCh <- acceptRes{err: aerr}
				return
			}
			_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			line, rerr := bufio.NewReader(conn).ReadBytes('\n')
			_ = conn.Close()
			if rerr != nil && len(line) == 0 {
				continue
			}
			var p sshBridgeHandoffPayload
			if json.Unmarshal(line, &p) != nil {
				continue
			}
			if subtle.ConstantTimeCompare([]byte(p.Token), []byte(token)) != 1 {
				continue
			}
			resCh <- acceptRes{payload: &p}
			return
		}
	}()

	if _, err := launcher.LaunchLocalTool(client, hexParam, tool, job); err != nil {
		return nil, fmt.Errorf("启动 tunnel.exe 失败: %w", err)
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-resCh:
		if r.err != nil {
			return nil, fmt.Errorf("等待 tunnel.exe 隧道就绪超时: %w", r.err)
		}
		if strings.TrimSpace(r.payload.Host) == "" {
			r.payload.Host = "127.0.0.1"
		}
		if strings.TrimSpace(r.payload.Port) == "" {
			return nil, errors.New("tunnel.exe 未返回有效的本地隧道端口")
		}
		return r.payload, nil
	}
}

func dialUpstreamSSH(ctx context.Context, addr, user, pass string) (*ssh.Client, error) {
	supported := ssh.SupportedAlgorithms()
	insecure := ssh.InsecureAlgorithms()

	cfg := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(pass),
			ssh.KeyboardInteractive(func(name, instruction string, questions []string, echos []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = pass
				}
				return answers, nil
			}),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         15 * time.Second,
		Config: ssh.Config{
			KeyExchanges: mergeUniqueStrings(supported.KeyExchanges, insecure.KeyExchanges),
			Ciphers:      mergeUniqueStrings(supported.Ciphers, insecure.Ciphers),
			MACs:         mergeUniqueStrings(supported.MACs, insecure.MACs),
		},
		HostKeyAlgorithms: mergeUniqueStrings(supported.HostKeys, insecure.HostKeys),
	}

	dialer := &net.Dialer{Timeout: 15 * time.Second}
	rawConn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("连接堡垒机本地隧道 %s 失败: %w", addr, err)
	}
	handshakeDeadline := time.Now().Add(15 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(handshakeDeadline) {
		handshakeDeadline = d
	}
	_ = rawConn.SetDeadline(handshakeDeadline)
	c, chans, reqs, err := ssh.NewClientConn(rawConn, addr, cfg)
	if err != nil {
		_ = rawConn.Close()
		return nil, fmt.Errorf("上游 SSH 认证握手失败: %w", err)
	}
	_ = rawConn.SetDeadline(time.Time{})
	return ssh.NewClient(c, chans, reqs), nil
}

func mergeUniqueStrings(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, s := range a {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, s := range b {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// deriveHostSigner returns a deterministic Ed25519 SSH host signer for a given mapping ID
// so clients trust the fixed local port once and never see host-key-changed warnings across restarts.
func deriveHostSigner(seed, mappingID string) (ssh.Signer, error) {
	sum := sha256.Sum256([]byte("moongate-ssh-bridge-v1:" + seed + ":" + mappingID))
	priv := ed25519.NewKeyFromSeed(sum[:])
	return ssh.NewSignerFromKey(priv)
}

func deriveBridgeClientKeyPair(seed string) (ed25519.PrivateKey, ssh.PublicKey, error) {
	sum := sha256.Sum256([]byte("moongate-ssh-bridge-client-v1:" + seed))
	priv := ed25519.NewKeyFromSeed(sum[:])
	pub, err := ssh.NewPublicKey(priv.Public())
	if err != nil {
		return nil, nil, err
	}
	return priv, pub, nil
}

// EnsureSSHBridgeClientKeyFile writes the deterministic OpenSSH Ed25519 private key for passwordless
// SSH Config imports (Netcatty / Motty / VS Code / OpenSSH) to <userDataDir>/ssh_bridge_id_ed25519.
func EnsureSSHBridgeClientKeyFile(userDataDir, seed string) (string, error) {
	if strings.TrimSpace(userDataDir) == "" || strings.TrimSpace(seed) == "" {
		return "", errors.New("missing userDataDir or hostKeySeed")
	}
	priv, _, err := deriveBridgeClientKeyPair(seed)
	if err != nil {
		return "", err
	}
	block, err := ssh.MarshalPrivateKey(priv, "moongate-ssh-bridge")
	if err != nil {
		return "", err
	}
	pemBytes := pem.EncodeToMemory(block)
	if err := os.MkdirAll(userDataDir, 0o755); err != nil {
		return "", err
	}
	keyPath := filepath.Join(userDataDir, "ssh_bridge_id_ed25519")
	if existing, rerr := os.ReadFile(keyPath); rerr == nil && subtle.ConstantTimeCompare(existing, pemBytes) == 1 {
		return keyPath, nil
	}
	if err := os.WriteFile(keyPath, pemBytes, 0o600); err != nil {
		return "", err
	}
	return keyPath, nil
}

// ---- Per-mapping listener & upstream multiplexer ----

type bridgeRunner struct {
	mgr         *SSHBridgeManager
	port        int
	hostKeySeed string
	signer      ssh.Signer

	mu             sync.Mutex
	mapping        SSHBridgeMapping
	ln             net.Listener
	listenAddr     string
	listenErr      string
	stopped        bool
	activeClients  int
	activeChannels int
	lastError      string
	lastUsedAt     int64

	upMu        sync.Mutex
	upstream    *ssh.Client
	upStopKA    chan struct{}
	idleTimer   *time.Timer
	extraUps    map[*ssh.Client]struct{}
	activeConns map[net.Conn]struct{}
}

func newBridgeRunner(mgr *SSHBridgeManager, mp SSHBridgeMapping, hostKeySeed string) *bridgeRunner {
	signer, _ := deriveHostSigner(hostKeySeed, mp.ID)
	return &bridgeRunner{
		mgr:         mgr,
		port:        mp.LocalPort,
		hostKeySeed: hostKeySeed,
		signer:      signer,
		mapping:     mp,
		extraUps:    make(map[*ssh.Client]struct{}),
		activeConns: make(map[net.Conn]struct{}),
	}
}

func (r *bridgeRunner) updateMapping(mp SSHBridgeMapping) {
	r.mu.Lock()
	r.mapping = mp
	r.mu.Unlock()
}

func (r *bridgeRunner) getMapping() SSHBridgeMapping {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.mapping
}

func (r *bridgeRunner) start() {
	addr := fmt.Sprintf("127.0.0.1:%d", r.port)
	ln, err := net.Listen("tcp", addr)
	r.mu.Lock()
	if r.stopped {
		r.mu.Unlock()
		if ln != nil {
			_ = ln.Close()
		}
		return
	}
	if err != nil {
		r.listenErr = err.Error()
		r.mu.Unlock()
		return
	}
	r.ln = ln
	r.listenAddr = ln.Addr().String()
	r.listenErr = ""
	r.mu.Unlock()

	go r.acceptLoop(ln)
}

func (r *bridgeRunner) stop() {
	r.mu.Lock()
	r.stopped = true
	ln := r.ln
	r.ln = nil
	conns := make([]net.Conn, 0, len(r.activeConns))
	for c := range r.activeConns {
		conns = append(conns, c)
	}
	r.mu.Unlock()

	if ln != nil {
		_ = ln.Close()
	}
	for _, c := range conns {
		_ = c.Close()
	}
	r.resetUpstream()
}

func (r *bridgeRunner) resetUpstream() {
	r.upMu.Lock()
	if r.idleTimer != nil {
		r.idleTimer.Stop()
		r.idleTimer = nil
	}
	up := r.upstream
	r.upstream = nil
	stopKA := r.upStopKA
	r.upStopKA = nil
	extras := make([]*ssh.Client, 0, len(r.extraUps))
	for c := range r.extraUps {
		extras = append(extras, c)
	}
	r.extraUps = make(map[*ssh.Client]struct{})
	r.upMu.Unlock()

	if stopKA != nil {
		close(stopKA)
	}
	if up != nil {
		_ = up.Close()
	}
	for _, c := range extras {
		_ = c.Close()
	}
}

func (r *bridgeRunner) status() SSHBridgeStatus {
	r.mu.Lock()
	st := SSHBridgeStatus{
		MappingID:      r.mapping.ID,
		Listening:      r.ln != nil && !r.stopped,
		ListenAddr:     r.listenAddr,
		ListenErr:      r.listenErr,
		ActiveClients:  r.activeClients,
		ActiveChannels: r.activeChannels,
		LastError:      r.lastError,
		LastUsedAt:     r.lastUsedAt,
	}
	r.mu.Unlock()

	r.upMu.Lock()
	st.UpstreamOnline = r.upstream != nil || len(r.extraUps) > 0
	r.upMu.Unlock()
	return st
}

func (r *bridgeRunner) setLastError(err error) {
	r.mu.Lock()
	if err != nil {
		r.lastError = err.Error()
	} else {
		r.lastError = ""
	}
	r.mu.Unlock()
	r.mgr.notifyChange()
}

func (r *bridgeRunner) acceptLoop(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			r.mu.Lock()
			stopped := r.stopped
			if !stopped {
				r.listenErr = err.Error()
				r.ln = nil
			}
			r.mu.Unlock()
			r.mgr.notifyChange()
			return
		}
		go r.handleConn(conn)
	}
}

func (r *bridgeRunner) openUpstreamChannel(ctx context.Context, chanType string, extraData []byte) (ssh.Channel, <-chan *ssh.Request, *ssh.Client, bool, error) {
	// Fast path: reuse existing shared upstream *ssh.Client if alive.
	r.upMu.Lock()
	if r.idleTimer != nil {
		r.idleTimer.Stop()
		r.idleTimer = nil
	}
	existing := r.upstream
	r.upMu.Unlock()

	if existing != nil {
		ch, reqs, err := existing.OpenChannel(chanType, extraData)
		if err == nil {
			r.setLastError(nil)
			return ch, reqs, existing, false, nil
		}
		// If upstream rejected a second multiplexed channel (common on some bastions) or died,
		// test liveness with a quick keepalive: if dead, clear shared upstream; if alive, open a dedicated extra tunnel.
		if _, _, kerr := existing.SendRequest("keepalive@moongate", true, nil); kerr != nil {
			r.clearSharedUpstreamIf(existing)
		} else {
			// Upstream is alive but refused another channel; dial a dedicated upstream tunnel for this channel.
			dedicated, derr := r.dialFreshUpstream(ctx)
			if derr != nil {
				r.setLastError(derr)
				return nil, nil, nil, false, derr
			}
			ch2, reqs2, oerr := dedicated.OpenChannel(chanType, extraData)
			if oerr != nil {
				_ = dedicated.Close()
				r.setLastError(oerr)
				return nil, nil, nil, false, oerr
			}
			r.upMu.Lock()
			r.extraUps[dedicated] = struct{}{}
			r.upMu.Unlock()
			r.setLastError(nil)
			return ch2, reqs2, dedicated, true, nil
		}
	}

	// Dial fresh shared upstream client.
	fresh, err := r.ensureSharedUpstream(ctx)
	if err != nil {
		r.setLastError(err)
		return nil, nil, nil, false, err
	}
	ch, reqs, err := fresh.OpenChannel(chanType, extraData)
	if err != nil {
		r.clearSharedUpstreamIf(fresh)
		r.setLastError(err)
		return nil, nil, nil, false, err
	}
	r.setLastError(nil)
	return ch, reqs, fresh, false, nil
}

func (r *bridgeRunner) ensureSharedUpstream(ctx context.Context) (*ssh.Client, error) {
	r.upMu.Lock()
	if r.idleTimer != nil {
		r.idleTimer.Stop()
		r.idleTimer = nil
	}
	if r.upstream != nil {
		up := r.upstream
		r.upMu.Unlock()
		return up, nil
	}
	r.upMu.Unlock()

	fresh, err := r.dialFreshUpstream(ctx)
	if err != nil {
		return nil, err
	}

	r.upMu.Lock()
	if r.stopped {
		r.upMu.Unlock()
		_ = fresh.Close()
		return nil, errors.New("桥接监听已停止")
	}
	if r.upstream != nil {
		// Another goroutine raced and established one first; reuse existing and close duplicate.
		existing := r.upstream
		r.upMu.Unlock()
		_ = fresh.Close()
		return existing, nil
	}
	stopKA := make(chan struct{})
	r.upstream = fresh
	r.upStopKA = stopKA
	r.upMu.Unlock()

	go r.keepaliveUpstream(fresh, stopKA)
	r.mgr.notifyChange()
	return fresh, nil
}

func (r *bridgeRunner) dialFreshUpstream(ctx context.Context) (*ssh.Client, error) {
	mp := r.getMapping()
	dialFn := r.mgr.dialUp
	if dialFn == nil {
		return nil, errors.New("未配置上游堡垒机拨号器")
	}
	up, err := dialFn(ctx, mp)
	if err != nil {
		r.mgr.mu.RLock()
		authCB := r.mgr.onAuthError
		r.mgr.mu.RUnlock()
		if authCB != nil && isAuthNeededError(err) {
			authCB(mp.ProfileID, err.Error())
		}
		return nil, err
	}
	return up, nil
}

func isAuthNeededError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "未登录") ||
		strings.Contains(msg, "验证码") ||
		strings.Contains(msg, "会话已过期") ||
		strings.Contains(msg, "未连接")
}

func (r *bridgeRunner) keepaliveUpstream(client *ssh.Client, stop chan struct{}) {
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if _, _, err := client.SendRequest("keepalive@moongate", true, nil); err != nil {
				r.clearSharedUpstreamIf(client)
				return
			}
		}
	}
}

func (r *bridgeRunner) clearSharedUpstreamIf(target *ssh.Client) {
	r.upMu.Lock()
	if r.upstream != target {
		r.upMu.Unlock()
		return
	}
	r.upstream = nil
	stopKA := r.upStopKA
	r.upStopKA = nil
	r.upMu.Unlock()

	if stopKA != nil {
		close(stopKA)
	}
	_ = target.Close()
	r.mgr.notifyChange()
}

func (r *bridgeRunner) releaseDedicatedUpstream(client *ssh.Client) {
	r.upMu.Lock()
	delete(r.extraUps, client)
	r.upMu.Unlock()
	_ = client.Close()
	r.mgr.notifyChange()
}

func (r *bridgeRunner) scheduleIdleCloseIfUnused() {
	r.mu.Lock()
	busy := r.activeClients > 0 || r.activeChannels > 0
	r.mu.Unlock()
	if busy {
		return
	}

	r.mgr.mu.RLock()
	d := r.mgr.idleTimeout
	r.mgr.mu.RUnlock()
	if d <= 0 {
		d = 45 * time.Second
	}

	r.upMu.Lock()
	if r.upstream == nil {
		r.upMu.Unlock()
		return
	}
	if r.idleTimer != nil {
		r.idleTimer.Stop()
	}
	r.idleTimer = time.AfterFunc(d, func() {
		r.mu.Lock()
		stillIdle := r.activeClients == 0 && r.activeChannels == 0
		r.mu.Unlock()
		if stillIdle {
			r.resetUpstream()
			r.mgr.notifyChange()
		}
	})
	r.upMu.Unlock()
}

func (r *bridgeRunner) handleConn(rawConn net.Conn) {
	r.mu.Lock()
	if r.stopped {
		r.mu.Unlock()
		_ = rawConn.Close()
		return
	}
	r.activeConns[rawConn] = struct{}{}
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		delete(r.activeConns, rawConn)
		r.mu.Unlock()
		_ = rawConn.Close()
	}()

	srvCfg := &ssh.ServerConfig{
		ServerVersion: "SSH-2.0-MoonGate",
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if r.mgr.verifyLocalPassword(pass) {
				return &ssh.Permissions{}, nil
			}
			return nil, errors.New("invalid local bridge password")
		},
		PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if r.mgr.verifyBridgeClientKey(key) {
				return &ssh.Permissions{}, nil
			}
			return nil, errors.New("unauthorized ssh bridge public key")
		},
	}
	if r.signer == nil {
		return
	}
	srvCfg.AddHostKey(r.signer)

	sConn, chans, reqs, err := ssh.NewServerConn(rawConn, srvCfg)
	if err != nil {
		return
	}
	defer sConn.Close()

	r.mu.Lock()
	r.activeClients++
	r.lastUsedAt = time.Now().Unix()
	r.mu.Unlock()
	r.mgr.notifyChange()

	defer func() {
		r.mu.Lock()
		if r.activeClients > 0 {
			r.activeClients--
		}
		r.mu.Unlock()
		r.mgr.notifyChange()
		r.scheduleIdleCloseIfUnused()
	}()

	connCtx, cancelConn := context.WithCancel(context.Background())
	defer cancelConn()

	// Track any remote port forwards (-R) installed by this downstream connection.
	var fwdMu sync.Mutex
	var fwdUp *ssh.Client
	var fwdAddresses []string
	defer func() {
		fwdMu.Lock()
		up := fwdUp
		addrs := append([]string(nil), fwdAddresses...)
		fwdMu.Unlock()
		if up != nil {
			for _, payload := range addrs {
				_, _, _ = up.SendRequest("cancel-tcpip-forward", false, []byte(payload))
			}
		}
	}()

	// Handle global requests (keepalive, tcpip-forward, cancel-tcpip-forward).
	go func() {
		for req := range reqs {
			switch {
			case strings.HasPrefix(req.Type, "keepalive@"):
				if req.WantReply {
					_ = req.Reply(true, nil)
				}
			case req.Type == "tcpip-forward":
				up, uerr := r.ensureSharedUpstream(connCtx)
				if uerr != nil {
					if req.WantReply {
						_ = req.Reply(false, nil)
					}
					continue
				}
				// Ensure incoming forwarded-tcpip channels from upstream are routed to this downstream conn.
				fwdMu.Lock()
				firstForward := fwdUp == nil
				if firstForward {
					fwdUp = up
				}
				fwdMu.Unlock()
				if firstForward {
					forwarded := up.HandleChannelOpen("forwarded-tcpip")
					if forwarded != nil {
						go func(chans <-chan ssh.NewChannel) {
							for nc := range chans {
								go r.bridgeForwardedTCPIP(sConn, nc)
							}
						}(forwarded)
					}
				}
				ok, resp, serr := up.SendRequest(req.Type, req.WantReply, req.Payload)
				if serr != nil {
					if req.WantReply {
						_ = req.Reply(false, nil)
					}
					continue
				}
				if ok {
					fwdMu.Lock()
					fwdAddresses = append(fwdAddresses, string(req.Payload))
					fwdMu.Unlock()
				}
				if req.WantReply {
					_ = req.Reply(ok, resp)
				}
			case req.Type == "cancel-tcpip-forward":
				fwdMu.Lock()
				up := fwdUp
				fwdMu.Unlock()
				if up == nil {
					if req.WantReply {
						_ = req.Reply(false, nil)
					}
					continue
				}
				ok, resp, serr := up.SendRequest(req.Type, req.WantReply, req.Payload)
				if req.WantReply {
					_ = req.Reply(serr == nil && ok, resp)
				}
			default:
				if req.WantReply {
					_ = req.Reply(false, nil)
				}
			}
		}
	}()

	var wg sync.WaitGroup
	for newChan := range chans {
		nc := newChan
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.handleChannel(connCtx, nc)
		}()
	}
	wg.Wait()
}

func (r *bridgeRunner) bridgeForwardedTCPIP(sConn *ssh.ServerConn, upNewChan ssh.NewChannel) {
	dstCh, dstReqs, err := sConn.OpenChannel("forwarded-tcpip", upNewChan.ExtraData())
	if err != nil {
		_ = upNewChan.Reject(ssh.ConnectionFailed, err.Error())
		return
	}
	upCh, upReqs, err := upNewChan.Accept()
	if err != nil {
		_ = dstCh.Close()
		return
	}
	go ssh.DiscardRequests(dstReqs)
	go ssh.DiscardRequests(upReqs)
	pipeBidirectional(dstCh, upCh)
}

func (r *bridgeRunner) handleChannel(ctx context.Context, newChan ssh.NewChannel) {
	chanType := newChan.ChannelType()
	if chanType != "session" && chanType != "direct-tcpip" {
		_ = newChan.Reject(ssh.UnknownChannelType, "unsupported channel type: "+chanType)
		return
	}

	r.mu.Lock()
	r.activeChannels++
	r.lastUsedAt = time.Now().Unix()
	r.mu.Unlock()
	r.mgr.notifyChange()
	defer func() {
		r.mu.Lock()
		if r.activeChannels > 0 {
			r.activeChannels--
		}
		r.mu.Unlock()
		r.mgr.notifyChange()
		r.scheduleIdleCloseIfUnused()
	}()

	dialCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	upCh, upReqs, upClient, dedicated, err := r.openUpstreamChannel(dialCtx, chanType, newChan.ExtraData())
	cancel()
	if err != nil {
		if chanType == "session" {
			r.deliverSessionError(newChan, err)
			return
		}
		_ = newChan.Reject(ssh.ConnectionFailed, err.Error())
		return
	}
	if dedicated {
		defer r.releaseDedicatedUpstream(upClient)
	}

	dstCh, dstReqs, err := newChan.Accept()
	if err != nil {
		_ = upCh.Close()
		return
	}

	// Forward channel requests bidirectionally (pty-req, window-change, shell, exec, subsystem/sftp, env, signal, exit-status...).
	upReqsDone := make(chan struct{})
	go func() {
		defer close(upReqsDone)
		for req := range upReqs {
			ok, rerr := dstCh.SendRequest(req.Type, req.WantReply, req.Payload)
			if req.WantReply {
				_ = req.Reply(rerr == nil && ok, nil)
			}
		}
	}()

	go func() {
		for req := range dstReqs {
			ok, rerr := upCh.SendRequest(req.Type, req.WantReply, req.Payload)
			if req.WantReply {
				_ = req.Reply(rerr == nil && ok, nil)
			}
		}
	}()

	if chanType == "session" {
		var wg sync.WaitGroup
		wg.Add(2)
		// Downstream stdin -> Upstream stdin
		go func() {
			defer wg.Done()
			_, _ = io.Copy(upCh, dstCh)
			_ = upCh.CloseWrite()
		}()
		// Upstream stdout + stderr -> Downstream stdout + stderr (CloseWrite only after BOTH finish)
		go func() {
			defer wg.Done()
			var outWG sync.WaitGroup
			outWG.Add(2)
			go func() {
				defer outWG.Done()
				_, _ = io.Copy(dstCh, upCh)
			}()
			go func() {
				defer outWG.Done()
				_, _ = io.Copy(dstCh.Stderr(), upCh.Stderr())
			}()
			outWG.Wait()
			_ = dstCh.CloseWrite()
		}()
		wg.Wait()
		// Wait briefly for upstream exit-status / exit-signal before closing downstream channel.
		select {
		case <-upReqsDone:
		case <-time.After(1500 * time.Millisecond):
		}
		_ = dstCh.Close()
		_ = upCh.Close()
		return
	}

	pipeBidirectional(dstCh, upCh)
}

func (r *bridgeRunner) deliverSessionError(newChan ssh.NewChannel, dialErr error) {
	ch, reqs, err := newChan.Accept()
	if err != nil {
		return
	}
	defer ch.Close()

	// Accept initial pty-req / env / shell / exec so the client displays our diagnostic message cleanly.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for req := range reqs {
			switch req.Type {
			case "pty-req", "env", "window-change":
				if req.WantReply {
					_ = req.Reply(true, nil)
				}
			case "shell", "exec", "subsystem":
				if req.WantReply {
					_ = req.Reply(true, nil)
				}
				return
			default:
				if req.WantReply {
					_ = req.Reply(false, nil)
				}
			}
		}
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
	msg := fmt.Sprintf("\r\n[MoonGate SSH 桥接] 无法建立上游堡垒机隧道：%s\r\n请确认 MoonGate 已登录堡垒机后重试。\r\n", dialErr.Error())
	_, _ = ch.Stderr().Write([]byte(msg))
	_, _ = ch.Write([]byte(msg))
	// RFC 4254 exit-status = 1
	_, _ = ch.SendRequest("exit-status", false, []byte{0, 0, 0, 1})
}

func pipeBidirectional(a, b ssh.Channel) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(b, a)
		_ = b.CloseWrite()
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(a, b)
		_ = a.CloseWrite()
	}()
	wg.Wait()
	_ = a.Close()
	_ = b.Close()
}

// ---- SSH Config Export ----

// Only replace whitespace, control characters, quotes, comments, and OpenSSH glob wildcards.
// Preserve UTF-8 / CJK characters and original casing so Netcatty / Motty / VS Code display readable host names.
var reAliasUnsafe = regexp.MustCompile(`[\s*?#"'\x00-\x1f\x7f=!]+`)

// GenerateSSHConfig renders a standard ~/.ssh/config block for all enabled mappings
// that can be pasted directly into OpenSSH, VS Code Remote-SSH, Netcatty, or Motty.
// When identityFile is provided, IdentityFile + IdentitiesOnly are included for zero-password login.
func GenerateSSHConfig(cfg SSHBridgeConfig, identityFile string) string {
	enabled := make([]SSHBridgeMapping, 0, len(cfg.Mappings))
	for _, m := range cfg.Mappings {
		if m.Enabled {
			enabled = append(enabled, m)
		}
	}
	sort.Slice(enabled, func(i, j int) bool {
		return enabled[i].LocalPort < enabled[j].LocalPort
	})

	var sb strings.Builder
	sb.WriteString("# MoonGate Static SSH Bridge (127.0.0.1)\n")
	if len(enabled) == 0 {
		sb.WriteString("# 暂无已启用的固定端口映射\n")
		return sb.String()
	}

	idPath := strings.TrimSpace(filepath.ToSlash(identityFile))
	usedAlias := make(map[string]int, len(enabled))
	for _, m := range enabled {
		alias := buildSSHHostAlias(m)
		if cnt := usedAlias[alias]; cnt > 0 {
			usedAlias[alias] = cnt + 1
			if ip := strings.TrimSpace(m.ServerIP); ip != "" {
				alias = fmt.Sprintf("%s-%s", alias, ip)
			} else {
				alias = fmt.Sprintf("%s-%d", alias, m.LocalPort)
			}
		} else {
			usedAlias[alias] = 1
		}
		user := strings.TrimSpace(m.LocalUser)
		if user == "" {
			user = strings.TrimSpace(m.AccountName)
		}
		if user == "" {
			user = "root"
		}
		sb.WriteString(fmt.Sprintf("\n# %s (%s)\n", m.ServerName, m.ServerIP))
		sb.WriteString(fmt.Sprintf("Host %s\n", alias))
		sb.WriteString("    HostName 127.0.0.1\n")
		sb.WriteString(fmt.Sprintf("    Port %d\n", m.LocalPort))
		sb.WriteString(fmt.Sprintf("    User %s\n", user))
		if idPath != "" {
			sb.WriteString(fmt.Sprintf("    IdentityFile \"%s\"\n", idPath))
			sb.WriteString("    IdentitiesOnly yes\n")
		}
		sb.WriteString("    ServerAliveInterval 30\n")
	}
	return sb.String()
}

// GenerateNetcattyCSV renders a Netcatty / Motty compatible UTF-8 CSV file with exact bastion
// resource groups (Groups = GroupName), original Chinese labels, real server IP in Notes,
// local fixed password, and optional KeyPath for zero-prompt import.
func GenerateNetcattyCSV(cfg SSHBridgeConfig, identityFile string) string {
	enabled := make([]SSHBridgeMapping, 0, len(cfg.Mappings))
	for _, m := range cfg.Mappings {
		if m.Enabled {
			enabled = append(enabled, m)
		}
	}
	sort.Slice(enabled, func(i, j int) bool {
		if enabled[i].GroupName != enabled[j].GroupName {
			return enabled[i].GroupName < enabled[j].GroupName
		}
		return enabled[i].LocalPort < enabled[j].LocalPort
	})

	var sb strings.Builder
	// UTF-8 BOM for clean Chinese display across Windows tools and Netcatty CSV importer.
	sb.WriteString("\uFEFF")
	w := csv.NewWriter(&sb)
	w.UseCRLF = true
	_ = w.Write([]string{
		"Groups", "Label", "Tags", "Notes", "Hostname/IP",
		"Protocol", "Port", "Username", "Password", "KeyPath",
	})

	idPath := strings.TrimSpace(filepath.ToSlash(identityFile))
	for _, m := range enabled {
		user := strings.TrimSpace(m.LocalUser)
		if user == "" {
			user = strings.TrimSpace(m.AccountName)
		}
		if user == "" {
			user = "root"
		}
		label := strings.TrimSpace(m.ServerName)
		if label == "" {
			label = strings.TrimSpace(m.ServerIP)
		}
		_ = w.Write([]string{
			strings.TrimSpace(m.GroupName),
			label,
			"",
			strings.TrimSpace(m.ServerIP),
			"127.0.0.1",
			"ssh",
			fmt.Sprintf("%d", m.LocalPort),
			user,
			cfg.Password,
			idPath,
		})
	}
	w.Flush()
	return sb.String()
}

func buildSSHHostAlias(m SSHBridgeMapping) string {
	raw := strings.TrimSpace(m.ServerName)
	cleaned := strings.Trim(reAliasUnsafe.ReplaceAllString(raw, "-"), "-")
	if cleaned == "" {
		cleaned = strings.Trim(reAliasUnsafe.ReplaceAllString(strings.TrimSpace(m.ServerIP), "-"), "-")
	}
	if cleaned == "" {
		return fmt.Sprintf("moongate-%d", m.LocalPort)
	}
	return cleaned
}
