package bastion

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func TestSSHBridgeStorePersistenceAndPortConflict(t *testing.T) {
	dir := t.TempDir()
	st := NewStore(dir)

	cfg := st.SSHBridgeConfig()
	if cfg.Password == "" || cfg.HostKeySeed == "" || cfg.BasePort != 22001 {
		t.Fatalf("unexpected default SSHBridgeConfig: %+v", cfg)
	}

	m1, err := st.SaveSSHBridgeMapping(SSHBridgeMapping{
		ProfileID:   "p1",
		ProfileName: "Prod",
		ResourceID:  101,
		ServerName:  "k8s-01",
		ServerIP:    "172.21.17.127",
		ServiceID:   201,
		ServiceType: 16,
		AccountID:   "a1",
		AccountName: "root*",
		LocalPort:   22001,
		Enabled:     true,
	})
	if err != nil {
		t.Fatalf("SaveSSHBridgeMapping m1: %v", err)
	}
	if m1.AccountName != "root" || m1.LocalUser != "root" {
		t.Fatalf("expected cleaned account/localUser 'root', got %q / %q", m1.AccountName, m1.LocalUser)
	}
	if next := st.NextAvailableSSHBridgePort(); next != 22002 {
		t.Fatalf("expected NextAvailableSSHBridgePort=22002, got %d", next)
	}

	// Duplicate port should be rejected.
	if _, err := st.SaveSSHBridgeMapping(SSHBridgeMapping{
		ProfileID:   "p1",
		ResourceID:  102,
		ServerName:  "k8s-02",
		ServerIP:    "172.21.17.128",
		ServiceID:   202,
		ServiceType: 16,
		AccountID:   "a2",
		AccountName: "ops",
		LocalPort:   22001,
		Enabled:     true,
	}); err == nil {
		t.Fatalf("expected duplicate port error")
	}

	// Reload store from disk and confirm deterministic persistence + password update.
	if _, err := st.SetSSHBridgePassword("my-fixed-pass"); err != nil {
		t.Fatalf("SetSSHBridgePassword: %v", err)
	}
	st2 := NewStore(dir)
	cfg2 := st2.SSHBridgeConfig()
	if cfg2.Password != "my-fixed-pass" || cfg2.HostKeySeed != cfg.HostKeySeed || len(cfg2.Mappings) != 1 {
		t.Fatalf("reloaded config mismatch: %+v", cfg2)
	}

	// Host key must stay deterministic across restarts.
	s1, err := deriveHostSigner(cfg.HostKeySeed, m1.ID)
	if err != nil {
		t.Fatal(err)
	}
	s2, err := deriveHostSigner(cfg2.HostKeySeed, m1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(s1.PublicKey().Marshal(), s2.PublicKey().Marshal()) {
		t.Fatalf("expected deterministic Ed25519 host key across reloads")
	}
}

func TestGenerateSSHConfig(t *testing.T) {
	cfg := SSHBridgeConfig{
		Mappings: []SSHBridgeMapping{
			{ID: "1", ServerName: "k8s集群1", ServerIP: "172.21.17.127", ProfileName: "Prod", AccountName: "root", LocalUser: "root", LocalPort: 22001, Enabled: true},
			{ID: "2", ServerName: "应用服务器集群1", ServerIP: "172.21.17.125", ProfileName: "Prod", AccountName: "ops", LocalUser: "ops", LocalPort: 22002, Enabled: true},
			{ID: "3", ServerName: "数据库 MySQL*1", ServerIP: "172.21.17.130", ProfileName: "Prod", AccountName: "root", LocalUser: "root", LocalPort: 22003, Enabled: true},
			{ID: "4", ServerName: "disabled-host", ServerIP: "172.21.17.199", AccountName: "root", LocalPort: 22004, Enabled: false},
		},
	}
	out := GenerateSSHConfig(cfg, `C:\Users\alice\AppData\Roaming\MoonGate\ssh_bridge_id_ed25519`)
	for _, want := range []string{
		"Host k8s集群1\n",
		"Host 应用服务器集群1\n",
		"Host 数据库-MySQL-1\n",
		`IdentityFile "C:/Users/alice/AppData/Roaming/MoonGate/ssh_bridge_id_ed25519"`,
		"IdentitiesOnly yes\n",
		"Port 22001",
		"Port 22002",
		"Port 22003",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in ssh config:\n%s", want, out)
		}
	}
	if strings.Contains(out, "disabled-host") || strings.Contains(out, "22004") {
		t.Fatalf("disabled mapping must not appear in ssh config:\n%s", out)
	}
}

func TestGenerateNetcattyCSVAndBackfillGroupNames(t *testing.T) {
	dir := t.TempDir()
	st := NewStore(dir)
	_, err := st.SetSSHBridgePassword("fixed-pw-123")
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.SaveSSHBridgeMapping(SSHBridgeMapping{
		ProfileID:   "p1",
		ResourceID:  101,
		ServerName:  "k8s集群1",
		ServerIP:    "172.21.17.127",
		ServiceID:   201,
		AccountID:   "a1",
		AccountName: "root",
		LocalPort:   22001,
		Enabled:     true,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.SaveSSHBridgeMapping(SSHBridgeMapping{
		ProfileID:   "p1",
		ResourceID:  102,
		ServerName:  "未分组主机",
		ServerIP:    "172.21.17.128",
		ServiceID:   202,
		AccountID:   "a2",
		AccountName: "ops",
		LocalPort:   22002,
		Enabled:     true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Backfill GroupName from bastion ResourceItem list.
	cfg, changed := st.BackfillSSHBridgeGroupNames("p1", []ResourceItem{
		{ResourceID: 101, ResourceName: "k8s集群1", GroupName: "核心业务集群"},
	})
	if !changed || cfg.Mappings[0].GroupName != "核心业务集群" || cfg.Mappings[1].GroupName != "" {
		t.Fatalf("unexpected backfill result changed=%v mappings=%+v", changed, cfg.Mappings)
	}

	csvOut := GenerateNetcattyCSV(cfg, `C:\Users\alice\AppData\Roaming\MoonGate\ssh_bridge_id_ed25519`)
	for _, want := range []string{
		"Groups,Label,Tags,Notes,Hostname/IP,Protocol,Port,Username,Password,KeyPath",
		"核心业务集群,k8s集群1,,172.21.17.127,127.0.0.1,ssh,22001,root,fixed-pw-123,C:/Users/alice/AppData/Roaming/MoonGate/ssh_bridge_id_ed25519",
		",未分组主机,,172.21.17.128,127.0.0.1,ssh,22002,ops,fixed-pw-123,C:/Users/alice/AppData/Roaming/MoonGate/ssh_bridge_id_ed25519",
	} {
		if !strings.Contains(csvOut, want) {
			t.Fatalf("expected %q in CSV:\n%s", want, csvOut)
		}
	}
}

func TestSSHBridgeHandoffCallback(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	want := sshBridgeHandoffPayload{
		Token: "tok-12345",
		Proto: "ssh",
		Host:  "127.0.0.1",
		Port:  "54321",
		User:  "root",
		Pass:  "one-time-secret",
	}
	go deliverSSHBridgeHandoff(ln.Addr().String(), want)

	conn, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	data, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}
	var got sshBridgeHandoffPayload
	if err := json.Unmarshal(bytes.TrimSpace(data), &got); err != nil {
		t.Fatalf("unmarshal handoff: %v", err)
	}
	if got != want {
		t.Fatalf("handoff got %+v, want %+v", got, want)
	}
}

func startMockUpstreamSSH(t *testing.T, expectedUser, expectedPass string) (string, func()) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}

	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == expectedUser && string(pass) == expectedPass {
				return &ssh.Permissions{}, nil
			}
			return nil, errors.New("bad upstream creds")
		},
	}
	srvCfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	go func() {
		for {
			raw, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				sc, chans, reqs, err := ssh.NewServerConn(c, srvCfg)
				if err != nil {
					return
				}
				defer sc.Close()
				go func() {
					for req := range reqs {
						if req.WantReply {
							_ = req.Reply(strings.HasPrefix(req.Type, "keepalive@"), nil)
						}
					}
				}()
				for nc := range chans {
					switch nc.ChannelType() {
					case "session":
						ch, creqs, err := nc.Accept()
						if err != nil {
							continue
						}
						go func(ch ssh.Channel, creqs <-chan *ssh.Request) {
							defer ch.Close()
							for req := range creqs {
								switch req.Type {
								case "exec":
									var payload struct{ Cmd string }
									_ = ssh.Unmarshal(req.Payload, &payload)
									if req.WantReply {
										_ = req.Reply(true, nil)
									}
									_, _ = ch.Write([]byte("OUT:" + payload.Cmd))
									_, _ = ch.Stderr().Write([]byte("ERR:" + payload.Cmd))
									var exit [4]byte
									binary.BigEndian.PutUint32(exit[:], 0)
									_, _ = ch.SendRequest("exit-status", false, exit[:])
									return
								case "subsystem":
									var payload struct{ Name string }
									_ = ssh.Unmarshal(req.Payload, &payload)
									if payload.Name == "sftp" {
										if req.WantReply {
											_ = req.Reply(true, nil)
										}
										buf := make([]byte, 32)
										n, _ := ch.Read(buf)
										_, _ = ch.Write([]byte("SFTP:" + string(buf[:n])))
										return
									}
									if req.WantReply {
										_ = req.Reply(false, nil)
									}
								default:
									if req.WantReply {
										_ = req.Reply(true, nil)
									}
								}
							}
						}(ch, creqs)
					case "direct-tcpip":
						var d struct {
							DestAddr   string
							DestPort   uint32
							OriginAddr string
							OriginPort uint32
						}
						if err := ssh.Unmarshal(nc.ExtraData(), &d); err != nil {
							_ = nc.Reject(ssh.Prohibited, err.Error())
							continue
						}
						target, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", d.DestAddr, d.DestPort), 3*time.Second)
						if err != nil {
							_ = nc.Reject(ssh.ConnectionFailed, err.Error())
							continue
						}
						ch, creqs, err := nc.Accept()
						if err != nil {
							_ = target.Close()
							continue
						}
						go ssh.DiscardRequests(creqs)
						go func() {
							defer target.Close()
							defer ch.Close()
							go io.Copy(target, ch)
							_, _ = io.Copy(ch, target)
						}()
					default:
						_ = nc.Reject(ssh.UnknownChannelType, "unknown")
					}
				}
			}(raw)
		}
	}()

	return ln.Addr().String(), func() { _ = ln.Close() }
}

func TestSSHBridgeEndToEndExecSFTPPortForwardAndMultiplex(t *testing.T) {
	upAddr, stopUp := startMockUpstreamSSH(t, "bastion-root", "ephemeral-secret")
	defer stopUp()

	// Local TCP echo service to test direct-tcpip port forwarding (-L).
	echoLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echoLn.Close()
	go func() {
		for {
			c, err := echoLn.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				buf := make([]byte, 64)
				n, _ := conn.Read(buf)
				_, _ = conn.Write([]byte("ECHO:" + string(buf[:n])))
			}(c)
		}
	}()

	// Pick a free local port for the bridge mapping.
	tmpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	freePort := tmpLn.Addr().(*net.TCPAddr).Port
	_ = tmpLn.Close()

	var dialCount atomic.Int32
	mgr := NewSSHBridgeManager(func(ctx context.Context, m SSHBridgeMapping) (*ssh.Client, error) {
		dialCount.Add(1)
		return dialUpstreamSSH(ctx, upAddr, "bastion-root", "ephemeral-secret")
	}, nil)
	mgr.SetIdleTimeout(2 * time.Second)
	defer mgr.StopAll()

	cfg := SSHBridgeConfig{
		Password:    "local-fixed-pass",
		HostKeySeed: "test-seed-0123456789",
		BasePort:    22001,
		Mappings: []SSHBridgeMapping{
			{
				ID:          "map-1",
				ProfileID:   "p1",
				ResourceID:  1001,
				ServerName:  "prod-api-01",
				ServerIP:    "192.0.2.10",
				ServiceID:   2001,
				ServiceType: 16,
				AccountID:   "acc-1",
				AccountName: "root",
				LocalPort:   freePort,
				LocalUser:   "root",
				Enabled:     true,
			},
		},
	}
	mgr.Sync(cfg)

	bridgeAddr := mgr.ListenAddr("map-1")
	if bridgeAddr == "" {
		t.Fatalf("bridge listener failed to bind: %+v", mgr.Statuses()["map-1"])
	}

	// 1. Wrong password must be rejected.
	if _, err := ssh.Dial("tcp", bridgeAddr, &ssh.ClientConfig{
		User:            "root",
		Auth:            []ssh.AuthMethod{ssh.Password("wrong-pass")},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         3 * time.Second,
	}); err == nil {
		t.Fatalf("expected wrong local password to fail")
	}

	// 1b. Auto-generated bridge client Ed25519 key must authenticate passwordlessly, while random key is rejected.
	keyDir := t.TempDir()
	keyPath, err := EnsureSSHBridgeClientKeyFile(keyDir, cfg.HostKeySeed)
	if err != nil {
		t.Fatalf("EnsureSSHBridgeClientKeyFile: %v", err)
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key file: %v", err)
	}
	bridgeSigner, err := ssh.ParsePrivateKey(keyPEM)
	if err != nil {
		t.Fatalf("ParsePrivateKey: %v", err)
	}
	cKey, err := ssh.Dial("tcp", bridgeAddr, &ssh.ClientConfig{
		User:            "root",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(bridgeSigner)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	})
	if err != nil {
		t.Fatalf("passwordless bridge key auth failed: %v", err)
	}
	_ = cKey.Close()

	_, randPriv, _ := ed25519.GenerateKey(rand.Reader)
	randSigner, _ := ssh.NewSignerFromKey(randPriv)
	if _, err := ssh.Dial("tcp", bridgeAddr, &ssh.ClientConfig{
		User:            "root",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(randSigner)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         3 * time.Second,
	}); err == nil {
		t.Fatalf("expected unauthorized random Ed25519 key to be rejected")
	}

	// 2. Correct local fixed password connects & executes command (stdout + stderr).
	var hostKey1 []byte
	c1, err := ssh.Dial("tcp", bridgeAddr, &ssh.ClientConfig{
		User: "root",
		Auth: []ssh.AuthMethod{ssh.Password("local-fixed-pass")},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			hostKey1 = key.Marshal()
			return nil
		},
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("ssh.Dial c1: %v", err)
	}
	defer c1.Close()

	sess, err := c1.NewSession()
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	var stdout, stderr bytes.Buffer
	sess.Stdout = &stdout
	sess.Stderr = &stderr
	if err := sess.Run("uname -a"); err != nil {
		t.Fatalf("sess.Run: %v", err)
	}
	if stdout.String() != "OUT:uname -a" || stderr.String() != "ERR:uname -a" {
		t.Fatalf("unexpected stdout=%q stderr=%q", stdout.String(), stderr.String())
	}

	// 3. Second independent client connection should multiplex onto the SAME upstream tunnel (dialCount stays 1).
	var hostKey2 []byte
	c2, err := ssh.Dial("tcp", bridgeAddr, &ssh.ClientConfig{
		User: "root",
		Auth: []ssh.AuthMethod{ssh.Password("local-fixed-pass")},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			hostKey2 = key.Marshal()
			return nil
		},
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("ssh.Dial c2: %v", err)
	}
	defer c2.Close()

	if !bytes.Equal(hostKey1, hostKey2) {
		t.Fatalf("expected identical host key across connections")
	}

	// Test SFTP subsystem through c2.
	sftpSess, err := c2.NewSession()
	if err != nil {
		t.Fatalf("sftp NewSession: %v", err)
	}
	inW, _ := sftpSess.StdinPipe()
	outR, _ := sftpSess.StdoutPipe()
	if err := sftpSess.RequestSubsystem("sftp"); err != nil {
		t.Fatalf("RequestSubsystem(sftp): %v", err)
	}
	_, _ = inW.Write([]byte("hello"))
	_ = inW.Close()
	sftpReply, _ := io.ReadAll(outR)
	_ = sftpSess.Close()
	if string(sftpReply) != "SFTP:hello" {
		t.Fatalf("unexpected sftp reply: %q", string(sftpReply))
	}

	// 4. Test direct-tcpip local port forwarding (-L) through c1.
	fwdConn, err := c1.Dial("tcp", echoLn.Addr().String())
	if err != nil {
		t.Fatalf("direct-tcpip Dial: %v", err)
	}
	_, _ = fwdConn.Write([]byte("ping"))
	fwdReply, _ := io.ReadAll(fwdConn)
	_ = fwdConn.Close()
	if string(fwdReply) != "ECHO:ping" {
		t.Fatalf("unexpected port-forward reply: %q", string(fwdReply))
	}

	if gotDials := dialCount.Load(); gotDials != 1 {
		t.Fatalf("expected upstream multiplexed to 1 dial, got %d", gotDials)
	}
}

func TestSSHBridgeUpstreamFailureDeliversFriendlyMessage(t *testing.T) {
	tmpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	freePort := tmpLn.Addr().(*net.TCPAddr).Port
	_ = tmpLn.Close()

	mgr := NewSSHBridgeManager(func(ctx context.Context, m SSHBridgeMapping) (*ssh.Client, error) {
		return nil, errors.New("堡垒机未登录，需要验证码")
	}, nil)
	defer mgr.StopAll()

	mgr.Sync(SSHBridgeConfig{
		Password:    "pw123",
		HostKeySeed: "seed-err",
		BasePort:    22001,
		Mappings: []SSHBridgeMapping{
			{ID: "err-1", ProfileID: "p1", ServerName: "s1", ServerIP: "10.0.0.1", ServiceID: 1, AccountID: "a1", LocalPort: freePort, Enabled: true},
		},
	})

	c, err := ssh.Dial("tcp", mgr.ListenAddr("err-1"), &ssh.ClientConfig{
		User:            "root",
		Auth:            []ssh.AuthMethod{ssh.Password("pw123")},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         3 * time.Second,
	})
	if err != nil {
		t.Fatalf("ssh.Dial: %v", err)
	}
	defer c.Close()

	sess, err := c.NewSession()
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	out, err := sess.CombinedOutput("id")
	if err == nil {
		t.Fatalf("expected non-zero exit when upstream fails")
	}
	if !strings.Contains(string(out), "MoonGate SSH 桥接") || !strings.Contains(string(out), "验证码") {
		t.Fatalf("expected friendly diagnostic message, got: %q", string(out))
	}
}
