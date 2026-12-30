package bastion

import (
	"context"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestEncodePasswordRoundTrip(t *testing.T) {
	samples := []string{"abc123", "P@ss!w0rd#2026", "中文密码"}
	for _, s := range samples {
		enc := EncodePassword(s)
		if len(enc) < 4 {
			t.Fatalf("encoded too short for %q: %q", s, enc)
		}
		raw, err := hex.DecodeString(enc)
		if err != nil {
			t.Fatalf("invalid hex %q: %v", enc, err)
		}
		key := raw[0]
		if key == 0 || key == 255 {
			t.Fatalf("invalid xor key: %d", key)
		}
		var out []rune
		idx := 1
		for _, r := range s {
			if r <= 255 {
				out = append(out, rune(raw[idx]^key))
				idx++
			} else {
				hi := int(raw[idx] ^ key)
				lo := int(raw[idx+1] ^ key)
				out = append(out, rune((hi<<8)|lo))
				idx += 2
			}
		}
		if string(out) != s {
			t.Fatalf("round-trip mismatch: got %q want %q", string(out), s)
		}
	}
}

func TestStoreSaveAndPreservePassword(t *testing.T) {
	dir := t.TempDir()
	st := NewStore(dir)
	p, err := st.SaveProfile(Profile{
		Name:     "测试堡垒机",
		BaseURL:  "https://bastion.example.com",
		Username: "alice",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("SaveProfile failed: %v", err)
	}
	// Editing without supplying a new password should keep existing password.
	p2, err := st.SaveProfile(Profile{
		ID:       p.ID,
		Name:     "生产堡垒机",
		BaseURL:  "https://bastion.example.com",
		Username: "alice",
		Password: "",
	})
	if err != nil {
		t.Fatalf("SaveProfile update failed: %v", err)
	}
	if p2.Password != "secret" {
		t.Fatalf("expected preserved password, got %q", p2.Password)
	}

	// Reload from disk.
	st2 := NewStore(filepath.Clean(dir))
	got, ok := st2.GetProfile(p.ID)
	if !ok || got.Name != "生产堡垒机" || got.Password != "secret" {
		t.Fatalf("reload mismatch: ok=%v got=%+v", ok, got)
	}
}

func TestTunnelPayloadCryptoAndRewrite(t *testing.T) {
	rawKey, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	origJSON := `{"guid":"abc-123","worktool":{"toolname":"Putty","toolpath":null,"toolverify":1,"services":[{"resname":"prod-db-01","hostip":"192.0.2.10"}]}}`

	enc, err := EncryptTunnelFileBytes(rawKey, origJSON)
	if err != nil {
		t.Fatalf("EncryptTunnelFileBytes failed: %v", err)
	}
	// Simulate Site&a=getParameter returning hex-encoded file bytes.
	hexParam := hex.EncodeToString(enc)
	gotKey, gotPayload, err := DecryptTunnelParam(hexParam)
	if err != nil {
		t.Fatalf("DecryptTunnelParam failed: %v", err)
	}
	if hex.EncodeToString(gotKey) != hex.EncodeToString(rawKey) || gotPayload != origJSON {
		t.Fatalf("round-trip mismatch:\nkey=%x\npayload=%s", gotKey, gotPayload)
	}

	rewritten, err := RewriteTunnelPayload(gotPayload, "MYSQL", `C:\Users\test\moongate-bridge.exe`)
	if err != nil {
		t.Fatalf("RewriteTunnelPayload failed: %v", err)
	}
	if ExtractTunnelResName(rewritten) != "prod-db-01" {
		t.Fatalf("expected resname prod-db-01, got %q", ExtractTunnelResName(rewritten))
	}
	if want := `"toolverify":0`; !containsStr(rewritten, want) {
		t.Fatalf("missing %s in %s", want, rewritten)
	}
	if want := `"toolname":"MYSQL"`; !containsStr(rewritten, want) {
		t.Fatalf("missing %s in %s", want, rewritten)
	}
	if want := `"toolpath":"C:\\Users\\test\\moongate-bridge.exe"`; !containsStr(rewritten, want) {
		t.Fatalf("missing %s in %s", want, rewritten)
	}
}

func TestExtractExeIconDataURL(t *testing.T) {
	url := ExtractExeIconDataURL(`C:\Windows\System32\mstsc.exe`)
	if !containsStr(url, "data:image/png;base64,") || len(url) < 200 {
		t.Fatalf("expected valid PNG data URL for mstsc.exe, got len=%d", len(url))
	}
}

func TestMottyBridgeURIsAndArgs(t *testing.T) {
	sshURI := buildProtoURI("ssh", "root", "******", "127.0.0.1", "54321")
	u1, err := url.Parse(sshURI)
	if err != nil {
		t.Fatalf("parse ssh URI: %v", err)
	}
	pw1, _ := u1.User.Password()
	if u1.Scheme != "ssh" || u1.User.Username() != "root" || pw1 != "******" || u1.Host != "127.0.0.1:54321" {
		t.Fatalf("unexpected ssh URI round-trip: %q -> user=%q pw=%q host=%q", sshURI, u1.User.Username(), pw1, u1.Host)
	}

	sftpURI := buildProtoURI("sftp", "ops@corp", "a:b@c", "127.0.0.1", "54322")
	u2, err := url.Parse(sftpURI)
	if err != nil {
		t.Fatalf("parse sftp URI: %v", err)
	}
	pw2, _ := u2.User.Password()
	if u2.Scheme != "sftp" || u2.User.Username() != "ops@corp" || pw2 != "a:b@c" || u2.Host != "127.0.0.1:54322" {
		t.Fatalf("unexpected encoded sftp URI round-trip: %q", sftpURI)
	}

	args := buildMottyLaunchArgs(sshURI, "prod-api-01 (192.0.2.10)")
	if len(args) != 4 || args[0] != "-url" || args[1] != sshURI || args[2] != "-newtab" || args[3] != "prod-api-01 (192.0.2.10)" {
		t.Fatalf("unexpected motty args: %#v", args)
	}
	sanitized := sanitizeBridgeArgs([]string{"--local=Z:\\", "ftp://alice:s3cr3t@127.0.0.1:2121"})
	if sanitized[1] != "ftp://alice:******@127.0.0.1:2121" {
		t.Fatalf("expected password masked in ftp URI, got %#v", sanitized)
	}
}

func TestSettingsPersistenceAndExportImport(t *testing.T) {
	dir := t.TempDir()
	st := NewStore(dir)

	// Save a profile with a password and confirm ExportLocalConfig never leaks it.
	if _, err := st.SaveProfile(Profile{
		Name:     "SecretEnv",
		BaseURL:  "https://bastion.example.com",
		Username: "alice",
		Password: "super-secret-password",
	}); err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}

	custom := DefaultAppSettings()
	custom.AccentColor = "#8B5CF6"
	custom.ColorScheme = "custom"
	custom.CustomBg = "#0F172A"
	custom.CustomSidebar = "#131D34"
	custom.CustomSurface = "#1A2540"
	custom.CustomText = "#E8F0FE"
	custom.FontScale = 1.1
	custom.HeartbeatSec = 30
	custom.CompactRows = true
	custom.GlobalShortcutEnabled = true
	custom.GlobalShortcutKey = "Ctrl+Alt+B"
	if err := st.SetSettings(custom); err != nil {
		t.Fatalf("SetSettings: %v", err)
	}

	exported, err := st.ExportLocalConfig()
	if err != nil {
		t.Fatalf("ExportLocalConfig: %v", err)
	}
	if containsStr(string(exported), "super-secret-password") || containsStr(string(exported), "SecretEnv") {
		t.Fatalf("exported local config must not contain profiles or passwords: %s", string(exported))
	}

	// Import into a fresh store and verify preferences transfer cleanly.
	st2 := NewStore(t.TempDir())
	if err := st2.ImportLocalConfig(exported); err != nil {
		t.Fatalf("ImportLocalConfig: %v", err)
	}
	got := st2.Settings()
	if got.AccentColor != "#8b5cf6" || got.ColorScheme != "custom" || got.CustomBg != "#0f172a" || got.FontScale != 1.1 || got.HeartbeatSec != 30 || !got.CompactRows || !got.GlobalShortcutEnabled {
		t.Fatalf("imported settings mismatch: %+v", got)
	}

	// ResetSettings should restore defaults without deleting saved profiles.
	resetSet, resetPriv, err := st.ResetSettings()
	if err != nil {
		t.Fatalf("ResetSettings: %v", err)
	}
	if resetSet.AccentColor != "blue" || resetSet.HeartbeatSec != 10 || resetPriv.BlurRadius != 5.0 {
		t.Fatalf("unexpected reset result: %+v / %+v", resetSet, resetPriv)
	}
	if len(st.ListProfiles()) != 1 {
		t.Fatalf("ResetSettings must preserve saved profiles")
	}
}

func TestSemverAndGitHubUpdateCheck(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.2.1", "0.2.0", 1},
		{"v0.2.0", "0.2.0", 0},
		{"0.2.0", "0.3.0", -1},
		{"0.3.0", "0.3.0-beta.1", 1},
		{"0.3.0-beta.10", "0.3.0-beta.2", 1},
		{"v1.0.0+build1", "1.0.0", 0},
	}
	for _, tc := range cases {
		if got := CompareSemver(tc.a, tc.b); got != tc.want {
			t.Fatalf("CompareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}

	if got := NormalizeGitHubRepo("https://github.com/octocat/MoonGate.git"); got != "octocat/MoonGate" {
		t.Fatalf("NormalizeGitHubRepo url = %q", got)
	}
	if got := NormalizeGitHubRepo("invalid-single-token"); got != "" {
		t.Fatalf("expected empty for invalid repo, got %q", got)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/repos/octocat/MoonGate/releases/latest":
			_, _ = w.Write([]byte(`{
				"tag_name": "v0.4.0",
				"name": "MoonGate v0.4.0",
				"body": "### Fixed\n- Bug fix",
				"html_url": "https://github.com/octocat/MoonGate/releases/tag/v0.4.0",
				"draft": false,
				"prerelease": false,
				"assets": [
					{"name": "MoonGate-v0.4.0-windows-amd64.zip", "browser_download_url": "https://github.com/octocat/MoonGate/releases/download/v0.4.0/MoonGate-v0.4.0-windows-amd64.zip", "size": 7000000},
					{"name": "moongate-setup-0.4.0-amd64.exe", "browser_download_url": "https://github.com/octocat/MoonGate/releases/download/v0.4.0/moongate-setup-0.4.0-amd64.exe", "size": 5200000}
				]
			}`))
		case "/repos/octocat/MoonGate/releases":
			_, _ = w.Write([]byte(`[
				{
					"tag_name": "v0.5.0-beta.1",
					"name": "v0.5.0-beta.1",
					"body": "Beta build",
					"html_url": "https://github.com/octocat/MoonGate/releases/tag/v0.5.0-beta.1",
					"draft": false,
					"prerelease": true,
					"assets": [
						{"name": "MoonGate.exe", "browser_download_url": "https://github.com/octocat/MoonGate/releases/download/v0.5.0-beta.1/MoonGate.exe", "size": 16000000}
					]
				},
				{
					"tag_name": "v0.4.0",
					"name": "v0.4.0",
					"draft": false,
					"prerelease": false,
					"assets": []
				}
			]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	rel, err := checkGitHubReleaseAPI(ctx, srv.URL, "octocat/MoonGate", "0.3.0", false)
	if err != nil || rel == nil {
		t.Fatalf("expected update v0.4.0, got rel=%+v err=%v", rel, err)
	}
	if rel.Version != "0.4.0" || rel.AssetName != "moongate-setup-0.4.0-amd64.exe" {
		t.Fatalf("unexpected release asset pick: %+v", rel)
	}

	// Already up to date -> nil
	none, err := checkGitHubReleaseAPI(ctx, srv.URL, "octocat/MoonGate", "0.4.0", false)
	if err != nil || none != nil {
		t.Fatalf("expected nil when up-to-date, got rel=%+v err=%v", none, err)
	}

	// Prerelease opt-in discovers 0.5.0-beta.1
	beta, err := checkGitHubReleaseAPI(ctx, srv.URL, "octocat/MoonGate", "0.4.0", true)
	if err != nil || beta == nil || beta.Version != "0.5.0-beta.1" || !beta.Prerelease {
		t.Fatalf("expected beta release 0.5.0-beta.1, got rel=%+v err=%v", beta, err)
	}
}

func TestStoreMigratesLegacyBastionHubConfig(t *testing.T) {
	root := t.TempDir()
	legacyDir := filepath.Join(root, "BastionHub")
	newDir := filepath.Join(root, "MoonGate")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	legacyJSON := `{
		"profiles": [{"id": "p1", "name": "Prod", "baseUrl": "https://192.0.2.10", "username": "ops"}],
		"localToolPaths": {"netcatty": "C:\\Tools\\Netcatty.exe"},
		"settings": {"updateRepo": "zk020106/BastionHub", "heartbeatSec": 15}
	}`
	if err := os.WriteFile(filepath.Join(legacyDir, "bastionhub.json"), []byte(legacyJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	st := NewStore(newDir)
	profiles := st.ListProfiles()
	if len(profiles) != 1 || profiles[0].Name != "Prod" {
		t.Fatalf("expected migrated profile, got %+v", profiles)
	}
	if got := st.Settings().UpdateRepo; got != "" {
		t.Fatalf("expected legacy repo zk020106/BastionHub cleared on migration, got %q", got)
	}
	if got := st.Settings().HeartbeatSec; got != 15 {
		t.Fatalf("expected migrated heartbeat 15s, got %d", got)
	}
	if _, err := os.Stat(filepath.Join(newDir, "moongate.json")); err != nil {
		t.Fatalf("expected moongate.json persisted after migration: %v", err)
	}
}

func TestParseRegistryCommandExe(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{`"C:\Program Files\Netcatty\Netcatty.exe" "%1"`, `C:\Program Files\Netcatty\Netcatty.exe`},
		{`C:\Program Files\Motty\motty.exe -url %1`, `C:\Program Files\Motty\motty.exe`},
		{`  "C:\Tools\dbx.exe" --open "%1" `, `C:\Tools\dbx.exe`},
		{"", ""},
	}
	for _, tc := range cases {
		if got := parseRegistryCommandExe(tc.raw); got != tc.want {
			t.Fatalf("parseRegistryCommandExe(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestBridgeJobFIFOMatchingAndWait(t *testing.T) {
	dir := t.TempDir()
	jobs := []BridgeJob{
		{ID: "job-1", Kind: "netcatty", ServerName: "web-01", ServerIP: "192.0.2.10", Username: "ops"},
		{ID: "job-2", Kind: "netcatty", ServerName: "web-02", ServerIP: "192.0.2.11", Username: "ops"},
		{ID: "job-3", Kind: "netcatty", ServerName: "web-03", ServerIP: "192.0.2.12", Username: "root"},
	}
	for _, j := range jobs {
		if err := EnqueueBridgeJob(dir, j); err != nil {
			t.Fatalf("EnqueueBridgeJob(%s): %v", j.ID, err)
		}
	}
	if !HasPendingBridgeJob(dir, "job-2") {
		t.Fatalf("expected job-2 pending")
	}

	// Title hint should match exact host out-of-order.
	got2 := popMatchingBridgeJob(dir, false, "web-02", "ops")
	if got2 == nil || got2.ID != "job-2" {
		t.Fatalf("expected job-2 by title match, got %+v", got2)
	}
	if HasPendingBridgeJob(dir, "job-2") {
		t.Fatalf("job-2 should no longer be pending after pop")
	}

	// Without title hint, remaining jobs pop in strict FIFO order.
	got1 := popMatchingBridgeJob(dir, false, "", "")
	if got1 == nil || got1.ID != "job-1" {
		t.Fatalf("expected job-1 first in FIFO order, got %+v", got1)
	}
	got3 := popMatchingBridgeJob(dir, false, "", "")
	if got3 == nil || got3.ID != "job-3" {
		t.Fatalf("expected job-3 last in FIFO order, got %+v", got3)
	}
}

func TestBuildNetcattyLaunchArgs(t *testing.T) {
	got := buildNetcattyLaunchArgs("ssh", "root", "secret", "127.0.0.1", "58724", "web-01 (192.0.2.10)")
	want := []string{"-newtab", "web-01 (192.0.2.10)", "-ssh", "-pw", "secret", "root@127.0.0.1", "-P", "58724"}
	if len(got) != len(want) {
		t.Fatalf("buildNetcattyLaunchArgs len = %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("buildNetcattyLaunchArgs[%d] = %q, want %q (all=%v)", i, got[i], want[i], got)
		}
	}

	// Whitespace title and empty password must be omitted so Netcatty does not reject the launch command.
	gotMinimal := buildNetcattyLaunchArgs("telnet", "", "", "127.0.0.1", "2323", "   ")
	wantMinimal := []string{"-telnet", "127.0.0.1", "-P", "2323"}
	if len(gotMinimal) != len(wantMinimal) {
		t.Fatalf("minimal args len = %d (%v), want %d (%v)", len(gotMinimal), gotMinimal, len(wantMinimal), wantMinimal)
	}
	for i := range wantMinimal {
		if gotMinimal[i] != wantMinimal[i] {
			t.Fatalf("minimal args[%d] = %q, want %q (all=%v)", i, gotMinimal[i], wantMinimal[i], gotMinimal)
		}
	}
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexStr(s, sub) >= 0)
}

func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
