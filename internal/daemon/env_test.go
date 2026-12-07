package daemon

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func envToMap(env []string) map[string]string {
	m := make(map[string]string, len(env))
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok {
			if runtime.GOOS == "windows" {
				k = strings.ToUpper(k)
			}
			m[k] = v
		}
	}
	return m
}

func countEnvKey(env []string, key string) int {
	n := 0
	for _, kv := range env {
		if k, _, ok := strings.Cut(kv, "="); ok {
			if k == key || runtime.GOOS == "windows" && strings.EqualFold(k, key) {
				n++
			}
		}
	}
	return n
}

func TestEnvironmentRefreshesAcrossSpawns(t *testing.T) {
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))

	snapshot := []string{
		`Path=C:\Windows\System32;C:\Windows`,
		"MY_VAR=v1",
		"REMOVED_VAR=old",
	}
	d := &Daemon{
		baseEnv: func() ([]string, error) {
			return append([]string(nil), snapshot...), nil
		},
	}

	first := envToMap(d.environment("s1", "p1", `C:\Program Files\PowerShell\7\pwsh.exe`, nil))
	if got := first[envTestKey("Path")]; got != `C:\Windows\System32;C:\Windows` {
		t.Fatalf("first Path = %q", got)
	}
	if first["MY_VAR"] != "v1" || first["REMOVED_VAR"] != "old" {
		t.Fatalf("first env missing expected vars: %+v", first)
	}

	// Simulate winget / Windows Settings updating environment variables while Kero stays running.
	snapshot = []string{
		`Path=C:\Windows\System32;C:\Windows;C:\Users\me\AppData\Local\Microsoft\WinGet\Links`,
		"MY_VAR=v2",
		"NEW_TOOL_HOME=C:\\Tools\\new",
	}

	second := envToMap(d.environment("s2", "p2", `C:\Program Files\PowerShell\7\pwsh.exe`, nil))
	if got := second[envTestKey("Path")]; !strings.Contains(got, `WinGet\Links`) {
		t.Fatalf("second Path = %q, want updated WinGet\\Links entry", got)
	}
	if second["MY_VAR"] != "v2" {
		t.Fatalf("second MY_VAR = %q, want v2", second["MY_VAR"])
	}
	if second["NEW_TOOL_HOME"] != `C:\Tools\new` {
		t.Fatalf("second NEW_TOOL_HOME = %q, want C:\\Tools\\new", second["NEW_TOOL_HOME"])
	}
	if _, ok := second["REMOVED_VAR"]; ok {
		t.Fatalf("second env resurrected REMOVED_VAR: %q", second["REMOVED_VAR"])
	}
}

func TestEnvironmentDenylistAndMalformed(t *testing.T) {
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))

	base := []string{
		"KEEP_ME=ok",
		"EMPTY_VAL=",
		"NO_EQUALS_ENTRY",
		"=C:=C:\\Users\\me",
		"=emptykey",
		"HAS_NUL=a\x00b",
		"TERM_PROGRAM=WezTerm",
		"TERM_PROGRAM_VERSION=9.9",
		"TERM_SESSION_ID=abc",
		"ITERM_SESSION_ID=iterm",
		"WINDOWID=123",
		"KITTY_WINDOW_ID=1",
		"LC_TERMINAL=iTerm2",
		"LC_TERMINAL_VERSION=3.5",
		"WT_SESSION=guid-1",
		"WT_PROFILE_ID=guid-2",
		"KERO_SOCKET=/tmp/k.sock",
		"KERO_SESSION=s0",
		"KERO_PANE=p0",
		"KERO_HOST=h0",
		"KERO_ZDOTDIR=/tmp/z",
		"INVOCATION_ID=inv",
		"MYGO_GHOSTTY_VT=1",
		"TMUX=/tmp/tmux",
		"TMUX_PANE=%0",
		"GHOSTTY_RESOURCES_DIR=/tmp/g",
		"VSCODE_IPC_HOOK=/tmp/v",
		"__CF_USER_TEXT_ENCODING=0x1F5:0:0",
		"XPC_SERVICE_NAME=com.example",
	}
	if runtime.GOOS == "windows" {
		base = append(base,
			"wt_session=lower-guid",
			"Wt_Profile_Id=mixed-guid",
			"kero_socket=lower-sock",
			"vscode_git_ipc_handle=pipe",
			"ghostty_bin_dir=C:\\ghostty",
			"__cf_lower=1",
			"xpc_service_name=lower",
		)
	}

	d := &Daemon{
		baseEnv: func() ([]string, error) { return base, nil },
	}
	got := d.environment("s1", "p1", `C:\Windows\System32\cmd.exe`, nil)
	m := envToMap(got)

	if m["KEEP_ME"] != "ok" {
		t.Errorf("KEEP_ME = %q, want ok", m["KEEP_ME"])
	}
	if v, ok := m["EMPTY_VAL"]; !ok || v != "" {
		t.Errorf("EMPTY_VAL = (%q, %v), want (\"\", true)", v, ok)
	}
	for _, kv := range got {
		k, _, ok := strings.Cut(kv, "=")
		if !ok || k == "" || strings.IndexByte(kv, 0) >= 0 {
			t.Errorf("malformed env entry leaked: %q", kv)
		}
	}
	for _, stripped := range []string{
		"TERM_SESSION_ID", "ITERM_SESSION_ID", "WINDOWID", "KITTY_WINDOW_ID",
		"WT_SESSION", "WT_PROFILE_ID",
		"KERO_SOCKET", "KERO_SESSION", "KERO_PANE", "KERO_HOST", "KERO_ZDOTDIR",
		"INVOCATION_ID", "MYGO_GHOSTTY_VT", "TMUX", "TMUX_PANE",
		"GHOSTTY_RESOURCES_DIR", "VSCODE_IPC_HOOK", "__CF_USER_TEXT_ENCODING", "XPC_SERVICE_NAME",
		"VSCODE_GIT_IPC_HANDLE", "GHOSTTY_BIN_DIR", "__CF_LOWER",
	} {
		if _, exists := m[stripped]; exists {
			t.Errorf("denylisted key %s was not stripped (value %q)", stripped, m[stripped])
		}
	}
	// Kero injects its own values for these terminal variables.
	if m["TERM_PROGRAM"] != "ghostty" || m["LC_TERMINAL"] != "kero" || m["TERM"] != "xterm-256color" || m["COLORTERM"] != "truecolor" {
		t.Errorf("Kero terminal vars wrong: TERM=%q COLORTERM=%q TERM_PROGRAM=%q LC_TERMINAL=%q",
			m["TERM"], m["COLORTERM"], m["TERM_PROGRAM"], m["LC_TERMINAL"])
	}
}

func TestEnvironmentPrecedenceAndCaseInsensitiveOverride(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config")
	t.Setenv("KERO_CONFIG", cfg)
	cfgData := strings.Join([]string{
		"env = PATH=C:\\FromSettings",
		"env = FOO=from-settings",
		"env = BAR=from-settings",
		"env = TERM=xterm-settings",
		"env = INVALID_NO_EQ",
	}, "\n") + "\n"
	if err := os.WriteFile(cfg, []byte(cfgData), 0o600); err != nil {
		t.Fatal(err)
	}

	d := &Daemon{
		baseEnv: func() ([]string, error) {
			return []string{
				`Path=C:\FromBase`,
				"foo=from-base",
				"BAR=from-base",
				"BASE_ONLY=base",
			}, nil
		},
	}

	got := d.environment("s1", "p1", `C:\Program Files\PowerShell\7\pwsh.exe`, []string{
		"BAR=from-extra",
		"EXTRA_ONLY=extra",
	})
	m := envToMap(got)

	if m["BASE_ONLY"] != "base" {
		t.Errorf("BASE_ONLY = %q, want base", m["BASE_ONLY"])
	}
	if m["TERM"] != "xterm-settings" {
		t.Errorf("TERM = %q, want xterm-settings (settings.Env overrides Kero default)", m["TERM"])
	}
	if m["BAR"] != "from-extra" {
		t.Errorf("BAR = %q, want from-extra (extra overrides settings.Env)", m["BAR"])
	}
	if m["EXTRA_ONLY"] != "extra" {
		t.Errorf("EXTRA_ONLY = %q, want extra", m["EXTRA_ONLY"])
	}
	if runtime.GOOS == "windows" {
		if m["PATH"] != `C:\FromSettings` {
			t.Errorf("PATH = %q, want C:\\FromSettings", m["PATH"])
		}
		if n := countEnvKey(got, "PATH"); n != 1 {
			t.Errorf("PATH count = %d, want 1 (case-insensitive replacement): %v", n, got)
		}
		if m["FOO"] != "from-settings" {
			t.Errorf("FOO = %q, want from-settings", m["FOO"])
		}
		if n := countEnvKey(got, "FOO"); n != 1 {
			t.Errorf("FOO count = %d, want 1: %v", n, got)
		}
		if _, hasShell := m["SHELL"]; hasShell {
			t.Errorf("pwsh on Windows should not set SHELL, got %q", m["SHELL"])
		}
		// POSIX shell on Windows gets SHELL set.
		bashEnv := envToMap(d.environment("s1", "p1", `C:\Program Files\Git\bin\bash.exe`, nil))
		if bashEnv["SHELL"] != `C:\Program Files\Git\bin\bash.exe` {
			t.Errorf("bash on Windows SHELL = %q, want bash.exe path", bashEnv["SHELL"])
		}
	}
}

func TestEnvironmentLangUsesConstructedEnvNotPEB(t *testing.T) {
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))

	t.Run("ignores stale PEB LANG when base lacks locale", func(t *testing.T) {
		t.Setenv("LANG", "fr_FR.UTF-8")
		t.Setenv("LC_ALL", "fr_FR.UTF-8")
		t.Setenv("LC_CTYPE", "fr_FR.UTF-8")
		d := &Daemon{
			baseEnv: func() ([]string, error) {
				return []string{"Path=C:\\Windows"}, nil
			},
		}
		m := envToMap(d.environment("s1", "p1", "pwsh.exe", nil))
		if m["LANG"] != "en_US.UTF-8" {
			t.Fatalf("LANG = %q, want en_US.UTF-8 (must inspect constructed env, not PEB)", m["LANG"])
		}
	})

	cases := []struct {
		name      string
		baseEntry string
		wantLang  string
		wantCount int
		winOnly   bool
	}{
		{"base LANG preserved", "LANG=zh_CN.UTF-8", "zh_CN.UTF-8", 1, false},
		{"base empty LANG defaults in-place", "LANG=", "en_US.UTF-8", 1, false},
		{"base LC_ALL suppresses default LANG", "LC_ALL=ja_JP.UTF-8", "", 0, false},
		{"base LC_CTYPE suppresses default LANG", "LC_CTYPE=ko_KR.UTF-8", "", 0, false},
		{"windows lowercase lang preserved", "lang=de_DE.UTF-8", "de_DE.UTF-8", 1, true},
		{"windows lowercase empty lang defaults in-place", "lang=", "en_US.UTF-8", 1, true},
		{"windows lowercase lc_all suppresses default LANG", "lc_all=es_ES.UTF-8", "", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.winOnly && runtime.GOOS != "windows" {
				t.Skip("case-insensitive env keys are Windows-specific")
			}
			t.Setenv("LANG", "")
			t.Setenv("LC_ALL", "")
			t.Setenv("LC_CTYPE", "")
			d := &Daemon{
				baseEnv: func() ([]string, error) {
					return []string{tc.baseEntry}, nil
				},
			}
			got := d.environment("s1", "p1", "pwsh.exe", nil)
			m := envToMap(got)
			if m["LANG"] != tc.wantLang {
				t.Fatalf("LANG = %q, want %q", m["LANG"], tc.wantLang)
			}
			if n := countEnvKey(got, "LANG"); n != tc.wantCount {
				t.Fatalf("LANG count = %d, want %d (env=%v)", n, tc.wantCount, got)
			}
		})
	}
}

func TestEnvironmentFallsBackToProcessEnvironOnError(t *testing.T) {
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))
	t.Setenv("KERO_FALLBACK_SENTINEL", "from-process")

	for _, tc := range []struct {
		name string
		fn   func() ([]string, error)
	}{
		{"error", func() ([]string, error) { return nil, errors.New("token failed") }},
		{"empty slice", func() ([]string, error) { return nil, nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &Daemon{baseEnv: tc.fn}
			m := envToMap(d.environment("s1", "p1", "cmd.exe", nil))
			if m["KERO_FALLBACK_SENTINEL"] != "from-process" {
				t.Fatalf("fallback sentinel = %q, want from-process", m["KERO_FALLBACK_SENTINEL"])
			}
		})
	}
}

func envTestKey(k string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(k)
	}
	return k
}
