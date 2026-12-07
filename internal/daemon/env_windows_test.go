package daemon

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"
)

func decodeEnvironmentBlock(t *testing.T, block []uint16) []string {
	t.Helper()
	if len(block) < 2 {
		t.Fatalf("environment block too short: len=%d", len(block))
	}
	if block[len(block)-1] != 0 || block[len(block)-2] != 0 {
		t.Fatalf("environment block missing double-NUL terminator: tail=%v", block[len(block)-2:])
	}
	if len(block) == 2 {
		return nil
	}
	var out []string
	start := 0
	for i := 0; i < len(block)-1; i++ {
		if block[i] == 0 {
			out = append(out, string(utf16.Decode(block[start:i])))
			start = i + 1
		}
	}
	return out
}

func TestFreshWindowsEnvironmentLive(t *testing.T) {
	env, err := freshWindowsEnvironment()
	if err != nil {
		t.Fatalf("freshWindowsEnvironment() error: %v", err)
	}
	if len(env) == 0 {
		t.Fatal("freshWindowsEnvironment() returned empty slice")
	}

	seen := map[string]string{}
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			t.Errorf("malformed env entry: %q", kv)
			continue
		}
		upper := strings.ToUpper(k)
		if prev, dup := seen[upper]; dup {
			t.Errorf("duplicate key %q (%q vs %q)", upper, prev, v)
		}
		seen[upper] = v
	}

	// USERNAME and USERDOMAIN explicitly guard against the TOKEN_QUERY-only /
	// GetCurrentProcessToken pitfall where CreateEnvironmentBlock succeeds but
	// silently omits them.
	for _, req := range []string{
		"SYSTEMROOT",
		"COMSPEC",
		"PATH",
		"USERPROFILE",
		"TEMP",
		"USERNAME",
		"USERDOMAIN",
	} {
		if v := seen[req]; v == "" {
			t.Errorf("freshWindowsEnvironment() missing or empty %s", req)
		}
	}
}

func TestFreshWindowsEnvironmentIgnoresStalePEB(t *testing.T) {
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))
	t.Setenv("KERO_STALE_TEST", "1")
	t.Setenv("PATH", `C:\KeroStaleFake`)

	env, err := freshWindowsEnvironment()
	if err != nil {
		t.Fatalf("freshWindowsEnvironment() error: %v", err)
	}
	m := envToMap(env)
	if _, ok := m["KERO_STALE_TEST"]; ok {
		t.Fatalf("freshWindowsEnvironment() leaked stale PEB var KERO_STALE_TEST=%q", m["KERO_STALE_TEST"])
	}
	if pathVal := m["PATH"]; strings.Contains(strings.ToLower(pathVal), `kerostalefake`) {
		t.Fatalf("freshWindowsEnvironment() leaked stale PEB PATH: %q", pathVal)
	} else if !strings.Contains(strings.ToLower(pathVal), `system32`) {
		t.Fatalf("freshWindowsEnvironment() Path missing System32: %q", pathVal)
	}

	// Verify Daemon.environment() end-to-end uses the fresh Windows base environment.
	d := &Daemon{}
	dm := envToMap(d.environment("s1", "p1", `C:\Program Files\PowerShell\7\pwsh.exe`, nil))
	if _, ok := dm["KERO_STALE_TEST"]; ok {
		t.Fatalf("Daemon.environment() leaked stale PEB var KERO_STALE_TEST=%q", dm["KERO_STALE_TEST"])
	}
	if !strings.Contains(strings.ToLower(dm["PATH"]), `system32`) {
		t.Fatalf("Daemon.environment() Path missing System32: %q", dm["PATH"])
	}
}

func TestFreshWindowsEnvironmentConcurrent(t *testing.T) {
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))
	d := &Daemon{}

	const goroutines = 16
	const iters = 10
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range iters {
				env, err := freshWindowsEnvironment()
				if err != nil {
					t.Errorf("freshWindowsEnvironment() error: %v", err)
					return
				}
				m := envToMap(env)
				if m["USERNAME"] == "" || m["USERDOMAIN"] == "" || m["SYSTEMROOT"] == "" || m["PATH"] == "" {
					t.Errorf("missing expected keys in concurrent call: USERNAME=%q USERDOMAIN=%q SYSTEMROOT=%q",
						m["USERNAME"], m["USERDOMAIN"], m["SYSTEMROOT"])
					return
				}
				got := d.environment("s", "p", "pwsh.exe", nil)
				if len(got) == 0 {
					t.Errorf("Daemon.environment() returned empty slice")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestEnvironmentBlockSortingAndValidation(t *testing.T) {
	in := []string{
		"z=last",
		"é2=lower-acute-2",
		"A_B=underscore",
		"NO_EQUALS",
		"aa=lower-aa",
		"=C:=C:\\hidden",
		"=empty-key",
		"BAD_NUL=one\x00two",
		"ä=lower-umlaut",
		"Path=C:\\用户\\工具",
		"ALPHA=first-alpha",
		"É=upper-acute",
		"a1=digit",
	}
	orig := slices.Clone(in)

	block := environmentBlock(in)
	if !slices.Equal(in, orig) {
		t.Fatalf("environmentBlock mutated caller slice: got %v, want %v", in, orig)
	}

	got := decodeEnvironmentBlock(t, block)
	// Uppercase ordinal UTF-16 order: '1' (49) < 'A' (65) < 'L' (76) < '_' (95),
	// and 'Z' (90) < 'Ä' (0xC4) < 'É' (0xC9), so:
	// A1 < AA < ALPHA < A_B < PATH < Z < Ä < É < É2.
	want := []string{
		"a1=digit",
		"aa=lower-aa",
		"ALPHA=first-alpha",
		"A_B=underscore",
		"Path=C:\\用户\\工具",
		"z=last",
		"ä=lower-umlaut",
		"É=upper-acute",
		"é2=lower-acute-2",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("environmentBlock entries =\n%q\nwant:\n%q", got, want)
	}

	// Nil, empty, or all-malformed input still yields a valid double-NUL block.
	for _, tc := range []struct {
		name string
		in   []string
	}{
		{"nil", nil},
		{"empty", []string{}},
		{"all malformed", []string{"BAD", "=C:=C:\\", "NUL=a\x00b"}},
	} {
		if b := environmentBlock(tc.in); !slices.Equal(b, []uint16{0, 0}) {
			t.Fatalf("%s environmentBlock = %v, want [0 0]", tc.name, b)
		}
	}
}

func TestResolveExecutableUsesChildPath(t *testing.T) {
	root := t.TempDir()
	parentDir := filepath.Join(root, "parent")
	binDir := filepath.Join(parentDir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	quotedDir := filepath.Join(t.TempDir(), "My Tools")
	if err := os.MkdirAll(quotedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	toolExe := filepath.Join(binDir, "mytool.exe")
	scriptCmd := filepath.Join(binDir, "myscript.cmd")
	quotedBat := filepath.Join(quotedDir, "qtool.bat")
	dirTrap := filepath.Join(binDir, "folder.exe")
	// Sibling files named <binDir>.exe and <parentDir>.exe guard against
	// "." and ".." escaping filepath.Join(dir, path) + ".exe" (CVE-2025-47906 class).
	dotTrap := binDir + ".exe"
	dotDotTrap := parentDir + ".exe"
	for _, f := range []string{toolExe, scriptCmd, quotedBat, dotTrap, dotDotTrap} {
		if err := os.WriteFile(f, []byte("@echo off\r\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(dirTrap, 0o755); err != nil {
		t.Fatal(err)
	}

	// Point parent PEB PATH elsewhere so resolution must come from child env.
	t.Setenv("PATH", t.TempDir())

	childEnv := []string{
		`Path=;` + binDir + `;;"` + quotedDir + `"`,
		`PATHEXT=.COM;.EXE;.BAT;.CMD`,
	}

	cases := []struct {
		name string
		in   string
		env  []string
		want string
	}{
		{"bare exe without ext", "mytool", childEnv, toolExe},
		{"bare exe with ext", "mytool.exe", childEnv, toolExe},
		{"bare cmd script", "myscript", childEnv, scriptCmd},
		{"quoted PATH dir", "qtool", childEnv, quotedBat},
		{"empty PATH segments tolerated", "mytool", []string{`Path=;;` + binDir + `;;`}, toolExe},
		{"default PATHEXT when absent", "mytool", []string{"Path=" + binDir}, toolExe},
		{"skips directory named like exe", "folder", childEnv, "folder"},
		{"skips directory with explicit ext", "folder.exe", childEnv, "folder.exe"},
		{"dot rejected", ".", childEnv, "."},
		{"dotdot rejected", "..", childEnv, ".."},
		{"drive-relative path unchanged", `C:mytool.exe`, childEnv, `C:mytool.exe`},
		{"UNC path unchanged", `\\server\share\mytool.exe`, childEnv, `\\server\share\mytool.exe`},
		{"subdir-relative path unchanged", `sub\mytool.exe`, childEnv, `sub\mytool.exe`},
		{"absolute path unchanged", `C:\Already\Resolved\pwsh.exe`, childEnv, `C:\Already\Resolved\pwsh.exe`},
		{"relative path with slash unchanged", `.\mytool.exe`, childEnv, `.\mytool.exe`},
		{"missing bare name falls back unchanged", "definitely-missing-tool", childEnv, "definitely-missing-tool"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveExecutable(tc.in, tc.env); got != tc.want {
				t.Errorf("resolveExecutable(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)

func runConPTYForTest(t *testing.T, o ptyOptions, doneMarker string) string {
	t.Helper()
	proc, err := startPTY(o)
	if err != nil {
		t.Fatalf("startPTY(%q) failed: %v", o.Path, err)
	}
	t.Cleanup(func() {
		proc.Close()
		proc.Kill()
		select {
		case <-proc.exited:
		case <-time.After(5 * time.Second):
		}
	})

	var mu sync.Mutex
	var out strings.Builder
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := proc.Read(buf)
			if n > 0 {
				mu.Lock()
				out.Write(buf[:n])
				mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()

	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(30 * time.Millisecond) {
		mu.Lock()
		clean := ansiEscapeRe.ReplaceAllString(out.String(), "")
		mu.Unlock()
		if strings.Contains(clean, doneMarker) {
			return clean
		}
	}
	mu.Lock()
	defer mu.Unlock()
	t.Fatalf("timed out waiting for %q, got: %q", doneMarker, out.String())
	return ""
}

func TestStartPTYReceivesFreshEnvAndResolvesBareExe(t *testing.T) {
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))
	fresh, err := freshWindowsEnvironment()
	if err != nil {
		t.Fatalf("freshWindowsEnvironment() error: %v", err)
	}
	wantUser := envToMap(fresh)["USERNAME"]
	if wantUser == "" {
		t.Fatal("freshWindowsEnvironment() returned empty USERNAME")
	}

	fakeDir := filepath.Join(t.TempDir(), "KeroStaleFake")
	if err := os.MkdirAll(fakeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KERO_STALE_TEST", "stale-peb-value")
	t.Setenv("PATH", fakeDir)

	script := filepath.Join(t.TempDir(), "check.cmd")
	content := strings.Join([]string{
		"@echo off",
		"if defined KERO_STALE_TEST (echo KERO_STALE=True) else (echo KERO_STALE=False)",
		"echo KERO_USER=%USERNAME%[END]",
		`set Path | findstr /i "System32" >nul && (echo KERO_SYS32=True) || (echo KERO_SYS32=False)`,
		`set Path | findstr /i "KeroStaleFake" >nul && (echo KERO_FAKE=True) || (echo KERO_FAKE=False)`,
		"echo KERO_DONE",
	}, "\r\n") + "\r\n"
	if err := os.WriteFile(script, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	d := &Daemon{}
	env := d.environment("s1", "p1", "cmd.exe", nil)
	clean := runConPTYForTest(t, ptyOptions{
		Path: "cmd.exe",
		Args: []string{"cmd", "/c", script},
		Dir:  t.TempDir(),
		Env:  env,
		Cols: 160,
		Rows: 12,
	}, "KERO_DONE")

	if !strings.Contains(clean, "KERO_STALE=False") {
		t.Errorf("child cmd.exe inherited stale PEB var; output:\n%s", clean)
	}
	wantUserMarker := "KERO_USER=" + wantUser + "[END]"
	if !strings.Contains(clean, wantUserMarker) || strings.Contains(clean, "%USERNAME%") {
		t.Errorf("child cmd.exe USERNAME mismatch, want %q; output:\n%s", wantUserMarker, clean)
	}
	if !strings.Contains(clean, "KERO_SYS32=True") {
		t.Errorf("child cmd.exe PATH missing System32; output:\n%s", clean)
	}
	if !strings.Contains(clean, "KERO_FAKE=False") {
		t.Errorf("child cmd.exe PATH leaked poisoned PEB PATH; output:\n%s", clean)
	}
}

func TestStartPTYPwshReceivesFreshEnv(t *testing.T) {
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))
	fresh, err := freshWindowsEnvironment()
	if err != nil {
		t.Fatalf("freshWindowsEnvironment() error: %v", err)
	}
	if resolveExecutable("pwsh", fresh) == "pwsh" {
		t.Skip("pwsh not found in fresh Windows PATH")
	}
	freshMap := envToMap(fresh)
	wantUser := freshMap["USERNAME"]
	wantDomain := freshMap["USERDOMAIN"]
	if wantUser == "" || wantDomain == "" {
		t.Fatalf("freshWindowsEnvironment() missing USERNAME=%q or USERDOMAIN=%q", wantUser, wantDomain)
	}

	fakeDir := filepath.Join(t.TempDir(), "KeroStaleFake")
	if err := os.MkdirAll(fakeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KERO_STALE_TEST", "stale-peb-value")
	t.Setenv("PATH", fakeDir)

	d := &Daemon{}
	env := d.environment("s1", "p1", "pwsh", nil)
	psCmd := `$p=$env:PATH; ` +
		`Write-Output ("KERO_STALE=" + [bool](Test-Path Env:KERO_STALE_TEST)); ` +
		`Write-Output ("KERO_USER=" + $env:USERNAME + "[END]"); ` +
		`Write-Output ("KERO_DOMAIN=" + $env:USERDOMAIN + "[END]"); ` +
		`Write-Output ("KERO_SYS32=" + ($p -match '(?i)System32')); ` +
		`Write-Output ("KERO_FAKE=" + ($p -match '(?i)KeroStaleFake')); ` +
		`Write-Output "KERO_DONE"`

	clean := runConPTYForTest(t, ptyOptions{
		Path: "pwsh",
		Args: []string{"pwsh", "-NoLogo", "-NoProfile", "-Command", psCmd},
		Dir:  t.TempDir(),
		Env:  env,
		Cols: 160,
		Rows: 12,
	}, "KERO_DONE")

	if !strings.Contains(clean, "KERO_STALE=False") {
		t.Errorf("child pwsh inherited stale PEB var; output:\n%s", clean)
	}
	if want := "KERO_USER=" + wantUser + "[END]"; !strings.Contains(clean, want) {
		t.Errorf("child pwsh USERNAME mismatch, want %q; output:\n%s", want, clean)
	}
	if want := "KERO_DOMAIN=" + wantDomain + "[END]"; !strings.Contains(clean, want) {
		t.Errorf("child pwsh USERDOMAIN mismatch, want %q; output:\n%s", want, clean)
	}
	if !strings.Contains(clean, "KERO_SYS32=True") {
		t.Errorf("child pwsh PATH missing System32; output:\n%s", clean)
	}
	if !strings.Contains(clean, "KERO_FAKE=False") {
		t.Errorf("child pwsh PATH leaked poisoned PEB PATH; output:\n%s", clean)
	}
}
