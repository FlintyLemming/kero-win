package main

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"kero/internal/proto"
	"kero/locales"
)

// reconnectTestApp is testApp with a fake session engine, whose restart RPCs
// the handler answers.
func reconnectTestApp(t *testing.T, handle func(string, json.RawMessage) (any, error)) (*App, *ui.Tester) {
	t.Helper()
	a := testApp(t)
	if handle != nil {
		cl, stop := projectClient(t, handle)
		t.Cleanup(stop)
		a.local().cl = cl
	}
	return a, ui.NewTester(a.view, 1100, 640)
}

// restartRecorder answers restart RPCs and reports the pane IDs on ids.
func restartRecorder() (func(string, json.RawMessage) (any, error), <-chan string) {
	ids := make(chan string, 4)
	return func(method string, raw json.RawMessage) (any, error) {
		if method != "restart" {
			return nil, errors.New("unexpected method " + method)
		}
		var p proto.IDParams
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		ids <- p.ID
		return true, nil
	}, ids
}

func waitRestartID(t *testing.T, ids <-chan string, want string) {
	t.Helper()
	select {
	case got := <-ids:
		if got != want {
			t.Fatalf("restart called for %q, want pane %q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatalf("no restart RPC for pane %q", want)
	}
}

func intPtr(n int) *int { return &n }

// setPaneA makes pane a of testApp's session the given pane, as the engine's
// state would show it.
func setPaneA(a *App, p proto.Pane) {
	s := &a.st.Sessions[0]
	p.ID = "a"
	if p.Shell == "" {
		p.Shell = "pwsh"
	}
	if p.Dir == "" {
		p.Dir = "/tmp"
	}
	s.Panes[0] = p
	s.Pane = p
	s.Lead = "a"
	s.Focus = "a"
}

// showTerm gives pane id a terminal, which the reconnect bar shows over.
func showTerm(t *testing.T, a *App, id string) {
	t.Helper()
	term, err := terminal.New(terminal.Options{Conn: idleConn{make(chan struct{})}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { term.Close() })
	term.Feed([]byte("Connection to host closed by remote host.\r\nConnection to host closed.\r\nPS C:\\> "))
	a.terms[id] = &termEntry{term: term}
}

// A shell resting at a local fallback prompt after its startup command exited
// says so in its header, and over its terminal shows a bar whose button names
// the command and sends restart for that pane.
func TestPaneReconnectBar(t *testing.T) {
	for _, tc := range []struct {
		name, command, status, button string
	}{
		{"ssh", "ssh host", locales.PaneDisconnected(), locales.PaneRunAgain("ssh host")},
		{"ssh by path", `C:\OpenSSH\ssh.exe host`, locales.PaneDisconnected(), locales.PaneRunAgain(`C:\OpenSSH\ssh.exe host`)},
		{"ssh quoted", `& "C:\Program Files\OpenSSH\ssh.exe" h`, locales.PaneDisconnected(), locales.PaneRunAgain(`& "C:\Program Files\OpenSSH\ssh.exe" h`)},
		{"other command", "npm run dev", locales.PaneCommandExited(), locales.PaneRunAgain("npm run dev")},
		{"long command", "run " + strings.Repeat("x", 100), locales.PaneCommandExited(), locales.PaneRunAgain("run " + strings.Repeat("x", maxRunAgain-5) + "…")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler, ids := restartRecorder()
			a, tt := reconnectTestApp(t, handler)
			tt.SetSize(1700, 640)
			showTerm(t, a, "a")
			setPaneA(a, proto.Pane{Status: proto.Idle, PID: 7, CanReconnect: true, Command: []string{tc.command}, CommandExit: intPtr(255)})
			tt.Frame()
			shot(t, tt, "reconnect-"+strings.ReplaceAll(tc.name, " ", "-"))
			if !tt.HasText(tc.status) {
				t.Errorf("no status %q; texts %q", tc.status, tt.Texts())
			}
			s := &a.st.Sessions[0]
			tip := a.reconnectTip(s, &s.Panes[0])
			for _, want := range []string{tc.command, a.keys("pane.restart")} {
				if !strings.Contains(tip, want) {
					t.Errorf("reconnect tooltip %q lacks %q", tip, want)
				}
			}
			if err := tt.Click(tc.button); err != nil {
				t.Fatal(err)
			}
			waitRestartID(t, ids, "a")
			// Gone at once: a double click runs the command once.
			tt.Frame()
			if tt.HasText(tc.button) {
				t.Errorf("bar still shows after its click; texts %q", tt.Texts())
			}
		})
	}
}

// A restart that fails brings the bar back, and says why.
func TestPaneReconnectBarFails(t *testing.T) {
	a, tt := reconnectTestApp(t, nil)
	a.local().cl = nil
	showTerm(t, a, "a")
	setPaneA(a, proto.Pane{Status: proto.Idle, PID: 7, CanReconnect: true, Command: []string{"ssh host"}, CommandExit: intPtr(255)})
	tt.Frame()
	if err := tt.Click(locales.PaneRunAgain("ssh host")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(locales.PaneRunAgain("ssh host")) || !tt.HasText(locales.ConnNotReady()) {
		t.Errorf("no bar or no toast after a failure; texts %q", tt.Texts())
	}
}

// The status is of the command that ran, though the workspace's changed.
func TestPaneReconnectStatusOfRunCommand(t *testing.T) {
	a := testApp(t)
	a.st.Projects[0].Command = "ssh host"
	setPaneA(a, proto.Pane{Status: proto.Idle, CanReconnect: true, FollowsProjectCommand: true, Command: []string{"npm run dev"}, CommandExit: intPtr(1)})
	s := &a.st.Sessions[0]
	if got := a.reconnectStatus(s, &s.Panes[0]); got != locales.PaneCommandExited() {
		t.Errorf("status %q, want %q", got, locales.PaneCommandExited())
	}
}

// In a pane too short for it, the bar does not cover the header.
func TestPaneReconnectBarShort(t *testing.T) {
	a, tt := reconnectTestApp(t, nil)
	tt.SetSize(1700, 130)
	showTerm(t, a, "a")
	setPaneA(a, proto.Pane{Status: proto.Idle, PID: 7, CanReconnect: true, Command: []string{"ssh host"}, CommandExit: intPtr(255)})
	tt.Frame()
	if tt.HasText(locales.PaneRunAgain("ssh host")) {
		t.Errorf("bar shows in a short pane; texts %q", tt.Texts())
	}
}

// The reconnect bar, dismissed, stays away until the pane has another shell.
func TestPaneReconnectBarDismissed(t *testing.T) {
	a, tt := reconnectTestApp(t, nil)
	showTerm(t, a, "a")
	pane := proto.Pane{Status: proto.Idle, PID: 7, CanReconnect: true, Command: []string{"ssh host"}, CommandExit: intPtr(255)}
	setPaneA(a, pane)
	tt.Frame()
	label := locales.PaneRunAgain("ssh host")
	if err := tt.Click(locales.PaneReconnectDismiss()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText(label) {
		t.Errorf("dismissed bar still shows; texts %q", tt.Texts())
	}
	if !tt.HasText(locales.PaneDisconnected()) {
		t.Errorf("header no longer says the pane disconnected; texts %q", tt.Texts())
	}
	pane.PID = 8
	setPaneA(a, pane)
	tt.Frame()
	if !tt.HasText(label) {
		t.Errorf("no bar for a new shell; texts %q", tt.Texts())
	}
}

// In a narrow pane the bar says less, and its buttons stay within the pane.
func TestPaneReconnectBarNarrow(t *testing.T) {
	for _, tc := range []struct {
		name, command, button string
		width                 int
	}{
		{"button alone", "ssh build-server", locales.PaneRunAgain("ssh build-server"), 1000},
		{"short button", "ssh build-server", locales.CommonReconnect(), 760},
		{"long command", "run " + strings.Repeat("x", 100), locales.CommonReconnect(), 1000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler, ids := restartRecorder()
			a, tt := reconnectTestApp(t, handler)
			tt.SetSize(tc.width, 480)
			showTerm(t, a, "a")
			setPaneA(a, proto.Pane{Status: proto.Idle, PID: 7, CanReconnect: true, Command: []string{tc.command}, CommandExit: intPtr(255)})
			tt.Frame()
			shot(t, tt, "narrow-"+strings.ReplaceAll(tc.name, " ", "-"))
			next, _ := tt.Find("zsh") // the title of the pane beside it
			for _, name := range []string{tc.button, locales.PaneReconnectDismiss()} {
				b, ok := tt.Access(name)
				if !ok || next.X == 0 || b.Bounds.X < 200 || b.Bounds.X+b.Bounds.W > next.X {
					t.Errorf("%q at %+v (%v), want left of the next pane's title, %+v", name, b.Bounds, ok, next)
				}
			}
			if err := tt.Click(tc.button); err != nil {
				t.Fatal(err)
			}
			waitRestartID(t, ids, "a")
		})
	}
}

// The reconnect tooltip names the workspace's current default command when
// the pane follows it.
func TestPaneReconnectTipUsesWorkspaceCommand(t *testing.T) {
	a, tt := reconnectTestApp(t, nil)
	a.st.Projects[0].Command = "ssh current"
	setPaneA(a, proto.Pane{Status: proto.Idle, Process: "", CanReconnect: true, FollowsProjectCommand: true, Command: []string{"ssh stale"}, CommandExit: intPtr(0)})
	tt.Frame()
	if !tt.HasText(locales.PaneDisconnected()) {
		t.Errorf("no reconnect chip; texts %q", tt.Texts())
	}
	s := &a.st.Sessions[0]
	tip := a.reconnectTip(s, &s.Panes[0])
	if !strings.Contains(tip, "ssh current") || strings.Contains(tip, "ssh stale") {
		t.Errorf("reconnect tooltip %q names stale command, want workspace command ssh current", tip)
	}
	// Clearing the workspace command leaves a following pane with nothing to
	// run, as the daemon's resolved command does, not its stale recorded one.
	a.st.Projects[0].Command = ""
	if got := a.reconnectCommand(s, &s.Panes[0]); got != "" {
		t.Errorf("cleared workspace command resolved %q, want empty", got)
	}
	if tip := a.reconnectTip(s, &s.Panes[0]); strings.Contains(tip, "ssh stale") || !strings.Contains(tip, locales.PaneReconnectDefaultTip()) {
		t.Errorf("cleared workspace tooltip %q, want default-command text without stale command", tip)
	}
}

// A foreground program keeps its own chip and hides the reconnect chip and
// button; a plain prompt with nothing to re-run hides them too.
func TestPaneReconnectHiddenForForegroundOrUnsafePane(t *testing.T) {
	for _, tc := range []struct {
		name string
		pane proto.Pane
	}{
		{"foreground running", proto.Pane{Status: proto.Idle, Process: "ssh", CanReconnect: false, Command: []string{"ssh host"}, CommandExit: intPtr(1)}},
		{"foreground with stale reconnect flag", proto.Pane{Status: proto.Idle, Process: "ping", CanReconnect: true, Command: []string{"ping host"}, CommandExit: intPtr(1)}},
		{"plain prompt", proto.Pane{Status: proto.Idle, Process: "", CanReconnect: false, Command: []string{"ssh host"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tt := reconnectTestApp(t, nil)
			showTerm(t, a, "a")
			setPaneA(a, tc.pane)
			tt.Frame()
			if tt.HasText(locales.PaneRunAgain(tc.pane.Command[0])) {
				t.Errorf("Reconnect button shown; texts %q", tt.Texts())
			}
			if tt.HasText(locales.PaneCommandExited()) || tt.HasText(locales.PaneDisconnected()) {
				t.Errorf("reconnect chip shown; texts %q", tt.Texts())
			}
			if tc.pane.Process != "" && !tt.HasText(tc.pane.Process) {
				t.Errorf("foreground chip %q missing; texts %q", tc.pane.Process, tt.Texts())
			}
		})
	}
}

// An exited shell keeps its Exited chip and Restart button.
func TestPaneExitedChipStillRestarts(t *testing.T) {
	handler, ids := restartRecorder()
	a, tt := reconnectTestApp(t, handler)
	setPaneA(a, proto.Pane{Status: proto.Exited, ExitCode: 7})
	tt.Frame()
	if !tt.HasText(locales.PaneExited("7")) {
		t.Errorf("no exited chip; texts %q", tt.Texts())
	}
	if !tt.HasText(locales.CommonRestart()) {
		t.Errorf("no Restart button; texts %q", tt.Texts())
	}
	if tt.HasText(locales.PaneCommandExited()) {
		t.Errorf("exited pane shows Reconnect; texts %q", tt.Texts())
	}
	if err := tt.Click(locales.CommonRestart()); err != nil {
		t.Fatal(err)
	}
	waitRestartID(t, ids, "a")
}

// The pane.restart action reconnects a safe fallback-prompt pane, not only
// an exited one.
func TestRestartActionReconnectsFallbackPane(t *testing.T) {
	handler, ids := restartRecorder()
	a, _ := reconnectTestApp(t, handler)
	setPaneA(a, proto.Pane{Status: proto.Idle, Process: "", CanReconnect: true, Command: []string{"ssh host"}, CommandExit: intPtr(0)})
	a.run("pane.restart")
	waitRestartID(t, ids, "a")
}

// The session context menu offers Reconnect for a fallback-prompt pane and
// sends restart for that pane's ID.
func TestSessionMenuReconnectsFallbackPane(t *testing.T) {
	handler, ids := restartRecorder()
	a, tt := reconnectTestApp(t, handler)
	a.st.Sessions[0].Name = "work"
	setPaneA(a, proto.Pane{Status: proto.Idle, Process: "", CanReconnect: true, Command: []string{"ssh host"}, CommandExit: intPtr(255)})
	tt.Frame()
	if err := tt.RightClick("work"); err != nil {
		t.Fatal(err)
	}
	if menu := tt.Menu(); !slices.Contains(menu, locales.CommonReconnect()) {
		t.Fatalf("session context menu = %q, want %q", menu, locales.CommonReconnect())
	}
	if err := tt.ChooseMenuItem(locales.CommonReconnect()); err != nil {
		t.Fatal(err)
	}
	waitRestartID(t, ids, "a")
}

// The session context menu still restarts an exited pane by its pane ID.
func TestSessionMenuRestartsExitedPaneByID(t *testing.T) {
	handler, ids := restartRecorder()
	a, tt := reconnectTestApp(t, handler)
	a.st.Sessions[0].Name = "work"
	setPaneA(a, proto.Pane{Status: proto.Exited, ExitCode: 2})
	tt.Frame()
	if err := tt.RightClick("work"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.CommonRestart()); err != nil {
		t.Fatal(err)
	}
	waitRestartID(t, ids, "a")
}

// A top tab's context menu shares the session menu, so it offers Reconnect
// for a fallback-prompt pane too.
func TestTabMenuReconnectsFallbackPane(t *testing.T) {
	handler, ids := restartRecorder()
	a := topTabsTestApp(t)
	cl, stop := projectClient(t, handler)
	t.Cleanup(stop)
	a.local().cl = cl
	s := &a.st.Sessions[0]
	p := proto.Pane{ID: "a", Shell: "pwsh", Dir: "/code/alpha", Status: proto.Idle, CanReconnect: true, Command: []string{"ssh host"}, CommandExit: intPtr(0)}
	s.Panes[0] = p
	s.Pane = p
	s.Lead, s.Focus = "a", "a"
	tt := ui.NewTester(a.view, 1100, 640)
	tt.Frame()
	if err := tt.RightClick("one"); err != nil {
		t.Fatal(err)
	}
	if menu := tt.Menu(); !slices.Contains(menu, locales.CommonReconnect()) {
		t.Fatalf("tab context menu = %q, want %q", menu, locales.CommonReconnect())
	}
	if err := tt.ChooseMenuItem(locales.CommonReconnect()); err != nil {
		t.Fatal(err)
	}
	waitRestartID(t, ids, "a")
}

// The command palette labels Restart Pane as Reconnect Pane when the active
// pane can reconnect, finds it by reconnect keywords, and running it sends
// restart for that pane.
func TestPaletteReconnectEntry(t *testing.T) {
	handler, ids := restartRecorder()
	a, tt := reconnectTestApp(t, handler)
	setPaneA(a, proto.Pane{Status: proto.Idle, Process: "", CanReconnect: true, Command: []string{"ssh host"}, CommandExit: intPtr(0)})
	tt.Frame()
	a.openPalette()
	tt.Frame()
	if !tt.HasText(locales.ActionReconnectPane()) {
		t.Errorf("palette has no %q; texts %q", locales.ActionReconnectPane(), tt.Texts())
	}
	tt.Type("reconnect")
	tt.Frame()
	if !tt.HasText(locales.ActionReconnectPane()) {
		t.Errorf("reconnect query finds no %q; texts %q", locales.ActionReconnectPane(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	waitRestartID(t, ids, "a")
}

// Settings search finds pane.restart by reconnect.
func TestActionWordsReconnect(t *testing.T) {
	found := searchResults("reconnect", nil)["keyboard"]
	if !slices.Contains(found, strings.TrimSuffix(actionTitle("pane.restart"), "…")) {
		t.Errorf("reconnect finds %v in Keyboard settings", found)
	}
}

// A restart that cannot reach the session engine is surfaced as a toast
// rather than silently dropped.
func TestRestartErrorSurfacesToast(t *testing.T) {
	a := testApp(t)
	a.local().cl = nil
	setPaneA(a, proto.Pane{Status: proto.Idle, Process: "", CanReconnect: true, Command: []string{"ssh host"}, CommandExit: intPtr(0)})
	a.run("pane.restart")
	if a.pendingToast != locales.ConnNotReady() {
		t.Errorf("toast %q, want %q", a.pendingToast, locales.ConnNotReady())
	}
}
