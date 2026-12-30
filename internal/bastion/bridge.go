package bastion

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// BridgeJob describes a pending local protocol handoff written right before tunnel.exe runs.
type BridgeJob struct {
	ID            string `json:"id"`
	CreatedAt     int64  `json:"createdAt"`
	Kind          string `json:"kind"`                    // "netcatty" | "netcatty-uri" | "motty" | "motty-sftp" | "putty" | "dbx" | "ssh-bridge"
	TargetExe     string `json:"targetExe"`               // Optional explicit exe path (Netcatty.exe / dbx.exe)
	CallbackAddr  string `json:"callbackAddr,omitempty"`  // Loopback callback address for "ssh-bridge" handoff
	CallbackToken string `json:"callbackToken,omitempty"` // One-time secret token for "ssh-bridge" callback
	ServerName    string `json:"serverName"`              // Display name for tab / connection
	ServerIP      string `json:"serverIp"`                // Original server IP for display
	ServiceType   int    `json:"serviceType"`             // Bastion serviceType (16=SSH, 2=Telnet, 8=MySQL, 4=Oracle, 25=PG, 3=MSSQL...)
	DBType        string `json:"dbType"`                  // DBX type: mysql, postgres, oracle, sqlserver, db2, informix
	Database      string `json:"database"`                // Optional database / SID / service_name
	Username      string `json:"username"`                // Account name fallback
}

// sshBridgeHandoffPayload is sent over loopback TCP from putty.exe shim to MoonGate's SSHBridgeManager
// so ephemeral bastion credentials stay strictly in memory and never touch disk.
type sshBridgeHandoffPayload struct {
	Token string `json:"token"`
	Proto string `json:"proto"`
	Host  string `json:"host"`
	Port  string `json:"port"`
	User  string `json:"user"`
	Pass  string `json:"pass"`
}

func bridgeJobsFilePath(cacheDir string) string {
	return filepath.Join(cacheDir, "bridge_jobs.json")
}

// EnqueueBridgeJob saves a pending handoff job so the bridge shim invoked by tunnel.exe knows what to launch.
func EnqueueBridgeJob(cacheDir string, job BridgeJob) error {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}
	if strings.TrimSpace(job.ID) == "" {
		job.ID = newID()
	}
	job.CreatedAt = time.Now().Unix()
	jobs := loadBridgeJobs(cacheDir)
	now := time.Now().Unix()
	fresh := make([]BridgeJob, 0, len(jobs)+1)
	for _, j := range jobs {
		if now-j.CreatedAt <= 60 {
			fresh = append(fresh, j)
		}
	}
	fresh = append(fresh, job)
	return saveBridgeJobsAtomic(cacheDir, fresh)
}

func saveBridgeJobsAtomic(cacheDir string, jobs []BridgeJob) error {
	data, err := json.MarshalIndent(jobs, "", "  ")
	if err != nil {
		return err
	}
	dst := bridgeJobsFilePath(cacheDir)
	tmp := fmt.Sprintf("%s.%d.%d.tmp", dst, os.Getpid(), time.Now().UnixNano())
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	var lastErr error
	for i := 0; i < 6; i++ {
		if err := os.Rename(tmp, dst); err == nil {
			return nil
		} else {
			lastErr = err
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = os.Remove(tmp)
	// Final fallback direct overwrite
	if err := os.WriteFile(dst, data, 0o600); err == nil {
		return nil
	}
	return lastErr
}

func loadBridgeJobs(cacheDir string) []BridgeJob {
	for i := 0; i < 4; i++ {
		data, err := os.ReadFile(bridgeJobsFilePath(cacheDir))
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			time.Sleep(15 * time.Millisecond)
			continue
		}
		var jobs []BridgeJob
		if json.Unmarshal(data, &jobs) == nil {
			return jobs
		}
		time.Sleep(15 * time.Millisecond)
	}
	return nil
}

// HasPendingBridgeJob reports whether a job with the given ID is still waiting in bridge_jobs.json.
func HasPendingBridgeJob(cacheDir, jobID string) bool {
	if strings.TrimSpace(jobID) == "" {
		return false
	}
	for _, j := range loadBridgeJobs(cacheDir) {
		if j.ID == jobID {
			return true
		}
	}
	return false
}

// WaitBridgeJobConsumed waits until the given bridge job ID has been popped by the bridge shim or timeout expires.
func WaitBridgeJobConsumed(cacheDir, jobID string, timeout time.Duration) bool {
	if strings.TrimSpace(jobID) == "" || timeout <= 0 {
		return true
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !HasPendingBridgeJob(cacheDir, jobID) {
			return true
		}
		time.Sleep(60 * time.Millisecond)
	}
	return !HasPendingBridgeJob(cacheDir, jobID)
}

// popMatchingBridgeJob pops the best matching fresh bridge job in FIFO order so rapid batch
// connections preserve exact per-host titles and credentials without race conditions.
func popMatchingBridgeJob(cacheDir string, wantDB bool, titleHint, userHint string) *BridgeJob {
	jobs := loadBridgeJobs(cacheDir)
	now := time.Now().Unix()
	titleHint = strings.TrimSpace(titleHint)
	userHint = strings.TrimSpace(userHint)

	matchIdx := -1
	// Pass 1 (FIFO): match ServerIP or ServerName against tunnel.exe's -title hint
	if titleHint != "" {
		lowHint := strings.ToLower(titleHint)
		for i := 0; i < len(jobs); i++ {
			j := jobs[i]
			if now-j.CreatedAt > 60 || (j.Kind == "dbx") != wantDB {
				continue
			}
			sip := strings.ToLower(strings.TrimSpace(j.ServerIP))
			sn := strings.ToLower(strings.TrimSpace(j.ServerName))
			if (sip != "" && (sip == lowHint || strings.Contains(lowHint, sip))) ||
				(sn != "" && (sn == lowHint || strings.Contains(lowHint, sn) || strings.Contains(sn, lowHint))) {
				matchIdx = i
				break
			}
		}
	}
	// Pass 2 (FIFO): match Username hint if available
	if matchIdx < 0 && userHint != "" {
		for i := 0; i < len(jobs); i++ {
			j := jobs[i]
			if now-j.CreatedAt > 60 || (j.Kind == "dbx") != wantDB {
				continue
			}
			if j.Username != "" && strings.EqualFold(strings.TrimSpace(j.Username), userHint) {
				matchIdx = i
				break
			}
		}
	}
	// Pass 3 (FIFO): oldest fresh job matching DB vs non-DB
	if matchIdx < 0 {
		for i := 0; i < len(jobs); i++ {
			j := jobs[i]
			if now-j.CreatedAt > 60 || (j.Kind == "dbx") != wantDB {
				continue
			}
			matchIdx = i
			break
		}
	}
	if matchIdx < 0 {
		return nil
	}
	chosen := jobs[matchIdx]
	rest := append(jobs[:matchIdx], jobs[matchIdx+1:]...)
	_ = saveBridgeJobsAtomic(cacheDir, rest)
	return &chosen
}

// MaybeRunBridge checks if the current executable was invoked by tunnel.exe as a bridge shim
// (either named putty.exe inside runtime/<host>/, or moongate-bridge.exe / legacy bastion-bridge.exe, or passed tunnel flags).
// Returns true if it handled the bridge invocation and the process should exit immediately.
func MaybeRunBridge(args []string, fallbackDir string) bool {
	if len(args) == 0 {
		return false
	}
	exePath := args[0]
	if resolved, err := os.Executable(); err == nil && resolved != "" {
		exePath = resolved
	}
	base := strings.ToLower(filepath.Base(exePath))
	exeDir := filepath.Dir(exePath)
	isBridgeBinary := base == "moongate-bridge.exe" ||
		base == "bastion-bridge.exe" ||
		(base == "putty.exe" && fileExists(filepath.Join(exeDir, "putty-orig.exe")))

	// Also detect tunnel.exe CLI invocation patterns even if invoked directly via MoonGate.exe.
	hasPuttyArgs := containsAnyArg(args[1:], "-ssh", "-telnet", "-rlogin")
	hasFileURIArgs := hasPrefixArg(args[1:], "ftp://") || hasPrefixArg(args[1:], "sftp://")
	hasMysqlArgs := hasPrefixArg(args[1:], "-h127.0.0.1") || containsAnyArg(args[1:], "-h")
	hasSSMSArgs := containsAnyArg(args[1:], "-S") && containsAnyArg(args[1:], "-U")

	if !isBridgeBinary && !hasPuttyArgs && !hasFileURIArgs && !hasMysqlArgs && !hasSSMSArgs {
		return false
	}

	// Prefer the host runtime directory beside putty.exe / moongate-bridge.exe so bridge_jobs.json
	// is always found regardless of executable rename or mygo PathCache behavior.
	jobDir := exeDir
	if !fileExists(bridgeJobsFilePath(jobDir)) && fallbackDir != "" && fileExists(bridgeJobsFilePath(fallbackDir)) {
		jobDir = fallbackDir
	}

	appendBridgeLog(jobDir, fmt.Sprintf("invoke exe=%s args=%q", base, sanitizeBridgeArgs(args[1:])))

	if hasFileURIArgs {
		runFileURIBridge(args[1:], jobDir)
		return true
	}
	if hasPuttyArgs || base == "putty.exe" {
		runNetcattyBridge(args[1:], jobDir)
		return true
	}
	runDBXBridge(args[1:], jobDir)
	return true
}

func appendBridgeLog(cacheDir, line string) {
	if cacheDir == "" {
		return
	}
	_ = os.MkdirAll(cacheDir, 0o755)
	f, err := os.OpenFile(filepath.Join(cacheDir, "bridge.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), line)
}

func sanitizeBridgeArgs(args []string) []string {
	out := make([]string, len(args))
	maskNext := false
	for i, a := range args {
		if maskNext {
			out[i] = "******"
			maskNext = false
			continue
		}
		if a == "-pw" || a == "-supwd" {
			out[i] = a
			maskNext = true
			continue
		}
		if strings.HasPrefix(a, "-p") && len(a) > 2 {
			out[i] = "-p******"
			continue
		}
		if strings.HasPrefix(a, "ftp://") || strings.HasPrefix(a, "sftp://") || strings.HasPrefix(a, "ssh://") || strings.HasPrefix(a, "telnet://") {
			if u, err := url.Parse(a); err == nil && u.User != nil {
				if _, hasPw := u.User.Password(); hasPw {
					out[i] = fmt.Sprintf("%s://%s:******@%s%s", u.Scheme, u.User.Username(), u.Host, u.Path)
					continue
				}
			}
		}
		out[i] = a
	}
	return out
}

func runNetcattyBridge(args []string, cacheDir string) {
	proto := "ssh"
	host := "127.0.0.1"
	port := "22"
	user := ""
	pass := "******"
	title := ""

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "-ssh":
			proto = "ssh"
		case "-telnet":
			proto = "telnet"
		case "-rlogin":
			proto = "ssh"
		case "-title":
			if i+1 < len(args) {
				i++
				title = args[i]
			}
		case "-pw":
			if i+1 < len(args) {
				i++
				pass = args[i]
			}
		case "-P", "-p":
			if i+1 < len(args) {
				i++
				port = args[i]
			}
		case "-l":
			if i+1 < len(args) {
				i++
				user = args[i]
			}
		default:
			if strings.Contains(a, "@") && !strings.HasPrefix(a, "-") {
				parts := strings.SplitN(a, "@", 2)
				if parts[0] != "" {
					user = parts[0]
				}
				if parts[1] != "" {
					host = parts[1]
				}
			}
		}
	}

	job := popMatchingBridgeJob(cacheDir, false, title, user)
	if job != nil {
		if job.ServerName != "" {
			if job.ServerIP != "" && !strings.Contains(job.ServerName, job.ServerIP) {
				title = fmt.Sprintf("%s (%s)", job.ServerName, job.ServerIP)
			} else {
				title = job.ServerName
			}
		}
		if user == "" && job.Username != "" {
			user = job.Username
		}
	}
	if title == "" {
		title = fmt.Sprintf("%s@%s:%s", user, host, port)
	}

	// Build standard URI for Netcatty / Motty.
	uri := buildProtoURI(proto, user, pass, host, port)

	targetExe := ""
	kind := "netcatty"
	if job != nil {
		targetExe = strings.TrimSpace(job.TargetExe)
		kind = job.Kind
	}

	// Forwarding to MoonGate built-in static-port SSH bridge via in-memory loopback callback.
	if kind == "ssh-bridge" && job != nil && strings.TrimSpace(job.CallbackAddr) != "" {
		appendBridgeLog(cacheDir, fmt.Sprintf("handoff ssh-bridge cb=%s proto=%s host=%s:%s user=%s", job.CallbackAddr, proto, host, port, user))
		deliverSSHBridgeHandoff(job.CallbackAddr, sshBridgeHandoffPayload{
			Token: job.CallbackToken,
			Proto: proto,
			Host:  host,
			Port:  port,
			User:  user,
			Pass:  pass,
		})
		return
	}

	// Forwarding to original built-in PuTTY (putty-orig.exe)
	if kind == "putty" && targetExe != "" && fileExists(targetExe) {
		appendBridgeLog(cacheDir, fmt.Sprintf("launch putty-orig: %s", targetExe))
		_ = exec.Command(targetExe, args...).Start()
		return
	}

	// Motty native terminal (ssh:// / telnet://) or Motty SFTP (sftp://) via Xshell-compatible -url / -newtab
	if kind == "motty" || kind == "motty-sftp" {
		scheme := proto
		if kind == "motty-sftp" {
			scheme = "sftp"
		}
		mottyURI := buildProtoURI(scheme, user, pass, host, port)
		launchMotty(cacheDir, targetExe, mottyURI, title, scheme, host, port)
		return
	}

	// Netcatty supports BOTH:
	// 1. Native URI: `Netcatty.exe "ssh://user:pass@127.0.0.1:port"` (or OS ssh:// handler)
	// 2. PuTTY-style args converted internally to ssh:// deep-link WITH tabName via `-newtab`
	if kind == "netcatty-uri" {
		appendBridgeLog(cacheDir, fmt.Sprintf("launch netcatty-uri exe=%s proto=%s host=%s:%s", targetExe, proto, host, port))
		if targetExe != "" && fileExists(targetExe) {
			_ = exec.Command(targetExe, uri).Start()
		} else {
			_ = openShellURI(uri)
		}
		return
	}

	if targetExe != "" && fileExists(targetExe) {
		cliArgs := buildNetcattyLaunchArgs(proto, user, pass, host, port, title)
		appendBridgeLog(cacheDir, fmt.Sprintf("launch netcatty exe=%s title=%q proto=%s host=%s:%s", targetExe, title, proto, host, port))
		_ = exec.Command(targetExe, cliArgs...).Start()
		return
	}

	// Fallback to OS registered ssh:// / telnet:// protocol handler (Netcatty / Motty).
	appendBridgeLog(cacheDir, fmt.Sprintf("launch os-uri proto=%s host=%s:%s", proto, host, port))
	_ = openShellURI(uri)
}

func buildNetcattyLaunchArgs(proto, user, pass, host, port, title string) []string {
	scheme := strings.ToLower(strings.TrimSpace(proto))
	if scheme != "telnet" {
		scheme = "ssh"
	}
	args := make([]string, 0, 8)
	if t := strings.TrimSpace(title); t != "" {
		args = append(args, "-newtab", t)
	}
	args = append(args, "-"+scheme)
	if pass != "" {
		args = append(args, "-pw", pass)
	}
	target := strings.TrimSpace(host)
	if u := strings.TrimSpace(user); u != "" {
		target = u + "@" + target
	}
	if target != "" {
		args = append(args, target)
	}
	if p := strings.TrimSpace(port); p != "" {
		args = append(args, "-P", p)
	}
	return args
}

func runFileURIBridge(args []string, cacheDir string) {
	rawURI := ""
	for _, a := range args {
		if strings.HasPrefix(a, "ftp://") || strings.HasPrefix(a, "sftp://") {
			rawURI = a
			break
		}
	}
	if rawURI == "" {
		return
	}
	u, err := url.Parse(rawURI)
	if err != nil {
		appendBridgeLog(cacheDir, fmt.Sprintf("parse file uri failed: %v", err))
		return
	}
	scheme := strings.ToLower(u.Scheme)
	host := u.Hostname()
	port := u.Port()
	if host == "" {
		host = "127.0.0.1"
	}
	user := ""
	pass := "******"
	if u.User != nil {
		user = u.User.Username()
		if p, ok := u.User.Password(); ok {
			pass = p
		}
	}

	job := popMatchingBridgeJob(cacheDir, false, "", user)
	title := ""
	targetExe := ""
	if job != nil {
		targetExe = strings.TrimSpace(job.TargetExe)
		if job.ServerName != "" {
			if job.ServerIP != "" && !strings.Contains(job.ServerName, job.ServerIP) {
				title = fmt.Sprintf("%s (%s)", job.ServerName, job.ServerIP)
			} else {
				title = job.ServerName
			}
		}
		if user == "" && job.Username != "" {
			user = job.Username
		}
	}
	if title == "" {
		title = fmt.Sprintf("%s@%s:%s", user, host, port)
	}

	mottyURI := buildProtoURI(scheme, user, pass, host, port)
	launchMotty(cacheDir, targetExe, mottyURI, title, scheme, host, port)
}

func buildProtoURI(scheme, user, pass, host, port string) string {
	u := &url.URL{
		Scheme: scheme,
		Host:   host,
	}
	if port != "" {
		u.Host = net.JoinHostPort(host, port)
	}
	if user != "" {
		if pass != "" {
			u.User = url.UserPassword(user, pass)
		} else {
			u.User = url.User(user)
		}
	}
	return u.String()
}

func buildMottyLaunchArgs(uri, title string) []string {
	if strings.TrimSpace(title) != "" {
		return []string{"-url", uri, "-newtab", strings.TrimSpace(title)}
	}
	return []string{"-url", uri}
}

func launchMotty(cacheDir, targetExe, uri, title, scheme, host, port string) {
	if targetExe != "" && fileExists(targetExe) {
		cliArgs := buildMottyLaunchArgs(uri, title)
		appendBridgeLog(cacheDir, fmt.Sprintf("launch motty exe=%s title=%q proto=%s host=%s:%s", targetExe, title, scheme, host, port))
		_ = exec.Command(targetExe, cliArgs...).Start()
		return
	}
	appendBridgeLog(cacheDir, fmt.Sprintf("launch motty-os-uri proto=%s host=%s:%s", scheme, host, port))
	_ = openShellURI(uri)
}

var (
	reTNSLocal = regexp.MustCompile(`(?is)HOST\s*=\s*127\.0\.0\.1\s*\)\s*\(\s*PORT\s*=\s*(\d+)`)
	reTNSSID   = regexp.MustCompile(`(?is)(?:SERVICE_NAME|SID)\s*=\s*([^)\s]+)`)
	reDBVisPort = regexp.MustCompile(`(?is)UrlVariableName="Port">(\d+)<`)
	reDBVisDB   = regexp.MustCompile(`(?is)UrlVariableName="Database">([^<]+)<`)
	reDBVisUser = regexp.MustCompile(`(?is)<Userid>([^<]+)</Userid>`)
	reDBVisPass = regexp.MustCompile(`(?is)<Password>([^<]+)</Password>`)
)

func runDBXBridge(args []string, cacheDir string) {
	host := "127.0.0.1"
	port := ""
	user := ""
	pass := "******"
	database := ""
	dbType := "mysql"

	// 1. Parse MySQL CLI args: -u<user> -p<pass> -h127.0.0.1 -P<port>
	// 2. Parse SSMS args:      -S 127.0.0.1,<port> -U <user> -P <pass>
	// 3. Parse SQLPlus args:   <user>/<pass>@<alias> (plus TNS_ADMIN/tnsnames.ora)
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case strings.HasPrefix(a, "-u") && len(a) > 2:
			user = a[2:]
		case a == "-u" && i+1 < len(args):
			i++
			user = args[i]
		case strings.HasPrefix(a, "-p") && len(a) > 2:
			pass = a[2:]
		case strings.HasPrefix(a, "-h") && len(a) > 2:
			host = a[2:]
		case a == "-h" && i+1 < len(args):
			i++
			host = args[i]
		case strings.HasPrefix(a, "-P") && len(a) > 2:
			port = a[2:]
		case a == "-P" && i+1 < len(args):
			i++
			if dbType == "sqlserver" {
				pass = args[i]
			} else {
				port = args[i]
			}
		case a == "-S" && i+1 < len(args):
			i++
			dbType = "sqlserver"
			sp := strings.SplitN(args[i], ",", 2)
			host = sp[0]
			if len(sp) == 2 {
				port = sp[1]
			}
		case a == "-U" && i+1 < len(args):
			i++
			dbType = "sqlserver"
			user = args[i]
		case strings.Contains(a, "/") && strings.Contains(a, "@"):
			// Oracle SQLPlus: user/pass@alias
			dbType = "oracle"
			at := strings.Index(a, "@")
			cred := a[:at]
			if sl := strings.Index(cred, "/"); sl >= 0 {
				user = cred[:sl]
				pass = cred[sl+1:]
			}
		}
	}

	// Oracle TNS_ADMIN parsing if present
	if tnsDir := os.Getenv("TNS_ADMIN"); tnsDir != "" && port == "" {
		if b, err := os.ReadFile(filepath.Join(tnsDir, "tnsnames.ora")); err == nil {
			if m := reTNSLocal.FindSubmatch(b); len(m) > 1 {
				port = string(m[1])
				dbType = "oracle"
			}
			if m := reTNSSID.FindSubmatch(b); len(m) > 1 && database == "" {
				database = string(m[1])
			}
		}
	}

	// DbVisualizer dbvis.xml fallback (used for PostgreSQL, DB2, Informix, Sybase)
	if port == "" {
		if home, err := os.UserHomeDir(); err == nil {
			for _, candidate := range []string{
				filepath.Join(home, ".dbvis", "config70", "dbvis.xml"),
				filepath.Join(home, ".dbvis", "config", "dbvis.xml"),
			} {
				if b, err := os.ReadFile(candidate); err == nil {
					if m := reDBVisPort.FindSubmatch(b); len(m) > 1 {
						port = string(m[1])
					}
					if m := reDBVisDB.FindSubmatch(b); len(m) > 1 && database == "" {
						database = string(m[1])
					}
					if m := reDBVisUser.FindSubmatch(b); len(m) > 1 && user == "" {
						user = string(m[1])
					}
					if m := reDBVisPass.FindSubmatch(b); len(m) > 1 && pass == "******" {
						pass = string(m[1])
					}
					if port != "" {
						break
					}
				}
			}
		}
	}

	job := popMatchingBridgeJob(cacheDir, true, "", user)
	name := fmt.Sprintf("%s:%s", host, port)
	targetExe := ""
	if job != nil {
		if job.DBType != "" {
			dbType = job.DBType
		}
		if job.Database != "" && database == "" {
			database = job.Database
		}
		if job.Username != "" && user == "" {
			user = job.Username
		}
		if job.ServerName != "" {
			if job.ServerIP != "" && !strings.Contains(job.ServerName, job.ServerIP) {
				name = fmt.Sprintf("%s (%s)", job.ServerName, job.ServerIP)
			} else {
				name = job.ServerName
			}
		}
		targetExe = strings.TrimSpace(job.TargetExe)
	}

	q := url.Values{}
	q.Set("v", "1")
	q.Set("type", dbType)
	q.Set("name", name)
	q.Set("host", host)
	if port != "" {
		q.Set("port", port)
	}
	if user != "" {
		q.Set("user", user)
	}
	if pass != "" {
		q.Set("password", pass)
	}
	if database != "" {
		q.Set("database", database)
	}
	// one_time=true makes DBX auto-connect immediately without polluting saved connections.
	q.Set("one_time", "true")

	deepLink := "dbx://connection/new?" + q.Encode()
	appendBridgeLog(cacheDir, fmt.Sprintf("launch dbx exe=%s type=%s name=%q host=%s:%s user=%s db=%s", targetExe, dbType, name, host, port, user, database))

	if targetExe != "" && fileExists(targetExe) {
		_ = exec.Command(targetExe, deepLink).Start()
		return
	}
	_ = openShellURI(deepLink)
}

func deliverSSHBridgeHandoff(addr string, payload sshBridgeHandoffPayload) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return
	}
	defer conn.Close()
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	data = append(data, '\n')
	_, _ = conn.Write(data)
}

func openShellURI(uri string) error {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", uri)
	setNoConsoleWindow(cmd)
	return cmd.Start()
}

func containsAnyArg(args []string, targets ...string) bool {
	for _, a := range args {
		for _, t := range targets {
			if a == t {
				return true
			}
		}
	}
	return false
}

func hasPrefixArg(args []string, prefix string) bool {
	for _, a := range args {
		if strings.HasPrefix(a, prefix) {
			return true
		}
	}
	return false
}

// DBXTypeForServiceType maps Venustech serviceType IDs to DBX deep-link type names.
func DBXTypeForServiceType(serviceType int) string {
	switch serviceType {
	case 8:
		return "mysql"
	case 4:
		return "oracle"
	case 25:
		return "postgres"
	case 3:
		return "sqlserver"
	case 7:
		return "db2"
	case 6:
		return "informix-sqli"
	default:
		return "mysql"
	}
}
