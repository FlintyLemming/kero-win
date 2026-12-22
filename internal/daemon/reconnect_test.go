package daemon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"kero/internal/proto"
)

func waitFor(t *testing.T, timeout time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func paneTermText(p *pane) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.term.Text()
}

func paneProc(p *pane) *ptyProc {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.proc
}

func waitForPaneText(t *testing.T, p *pane, want string, minCount int, timeout time.Duration) {
	t.Helper()
	waitFor(t, timeout, fmt.Sprintf("%q x%d in pane text", want, minCount), func() bool {
		return strings.Count(paneTermText(p), want) >= minCount
	})
}

func findPaneState(t *testing.T, d *Daemon, paneID string) proto.Pane {
	t.Helper()
	st := d.state()
	for _, s := range st.Sessions {
		for _, p := range s.Panes {
			if p.ID == paneID {
				return p
			}
		}
	}
	t.Fatalf("pane %s not found in daemon state", paneID)
	return proto.Pane{}
}

func drainChange(d *Daemon) {
	for {
		select {
		case <-d.changeCh:
		default:
			return
		}
	}
}

func markedTestShell(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		return "sh"
	}
	for _, name := range []string{"pwsh", "powershell"} {
		if _, err := exec.LookPath(name); err == nil {
			return name
		}
	}
	t.Skip("PowerShell not installed")
	return ""
}

func simpleTestShell() string {
	if runtime.GOOS != "windows" {
		return "sh"
	}
	return "cmd"
}

func sleepCommand() string {
	if runtime.GOOS != "windows" {
		return "sleep 30"
	}
	return "Start-Sleep -Seconds 30"
}

func foregroundCommand() (line, name string) {
	if runtime.GOOS != "windows" {
		return "sleep 30", "sleep"
	}
	return "ping -n 30 127.0.0.1", "ping"
}

func closePaneAndWait(t *testing.T, p *pane) {
	t.Helper()
	p.mu.Lock()
	proc := p.proc
	p.mu.Unlock()
	p.close()
	if proc != nil {
		select {
		case <-proc.exited:
		case <-time.After(5 * time.Second):
		}
	}
}

type captureConn struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (c *captureConn) Read([]byte) (int, error) { return 0, io.EOF }
func (c *captureConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.Write(p)
}
func (c *captureConn) Close() error                     { return nil }
func (c *captureConn) LocalAddr() net.Addr              { return nil }
func (c *captureConn) RemoteAddr() net.Addr             { return nil }
func (c *captureConn) SetDeadline(time.Time) error      { return nil }
func (c *captureConn) SetReadDeadline(time.Time) error  { return nil }
func (c *captureConn) SetWriteDeadline(time.Time) error { return nil }

func (c *captureConn) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.Len()
}

// CanReconnect and FollowsProjectCommand are computed by sessionInfo from the
// pane state, and OSC 133;D updates CommandExit with a state notification.
func TestCanReconnectStateAndCommandResolution(t *testing.T) {
	d := testDaemon(t)
	d.projects[0].Command = "ssh host-a"

	p, err := newPane(d, "s1", proto.Pane{
		ID: "p1", Status: proto.Idle, Command: []string{"ssh host-a"},
		Shell: "pwsh", Cols: 80, Rows: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	p.projectCmd = true
	p.marksExit = true
	p.proc = &ptyProc{}
	p.awaiting = true
	sess := &session{id: "s1", project: "pr", panes: []*pane{p}, focus: "p1"}
	d.sessions = []*session{sess}
	d.panes = map[string]*pane{"p1": p}
	t.Cleanup(func() {
		p.mu.Lock()
		p.closed = true
		p.proc = nil
		p.mu.Unlock()
		p.term.Close()
	})

	ps := findPaneState(t, d, "p1")
	if !ps.FollowsProjectCommand {
		t.Fatal("FollowsProjectCommand = false, want true")
	}
	if ps.CanReconnect {
		t.Fatal("CanReconnect = true while startup command is running")
	}
	if ps.CommandExit != nil {
		t.Fatalf("CommandExit = %v, want nil", *ps.CommandExit)
	}

	// While the startup command is in the foreground, OSC 133;D records its
	// exit status and notifies state, but reconnect stays unavailable.
	p.mu.Lock()
	p.info.Process = "ssh"
	p.fgActive = true
	p.mu.Unlock()
	drainChange(d)
	p.output([]byte("disconnect\r\n\x1b]133;D;255\x07"))
	select {
	case <-d.changeCh:
	case <-time.After(time.Second):
		t.Fatal("OSC 133;D did not notify state change")
	}
	p.mu.Lock()
	if p.info.CommandExit == nil || *p.info.CommandExit != 255 {
		p.mu.Unlock()
		t.Fatalf("CommandExit = %v, want 255", p.info.CommandExit)
	}
	if p.awaiting {
		p.mu.Unlock()
		t.Fatal("awaiting still true after OSC 133;D")
	}
	p.mu.Unlock()
	ps = findPaneState(t, d, "p1")
	if ps.CanReconnect {
		t.Fatal("CanReconnect = true while foreground process is still recorded")
	}

	// Once the foreground program exits, the pane is at a safe fallback
	// prompt and can reconnect.
	p.mu.Lock()
	p.info.Process, p.fgActive = "", false
	p.mu.Unlock()
	ps = findPaneState(t, d, "p1")
	if !ps.CanReconnect || ps.CommandExit == nil || *ps.CommandExit != 255 {
		t.Fatalf("state after foreground exit: %+v, want CanReconnect with CommandExit 255", ps)
	}

	// A local foreground command hides reconnect until it exits again.
	p.mu.Lock()
	p.info.Process = "vim"
	p.mu.Unlock()
	if findPaneState(t, d, "p1").CanReconnect {
		t.Fatal("CanReconnect = true while local foreground program runs")
	}
	p.mu.Lock()
	p.info.Process = ""
	p.mu.Unlock()
	if !findPaneState(t, d, "p1").CanReconnect {
		t.Fatal("CanReconnect = false after local foreground program exited")
	}

	// Updating or clearing the workspace default command updates CanReconnect.
	d.mu.Lock()
	d.projects[0].Command = "ssh host-b"
	d.mu.Unlock()
	if !findPaneState(t, d, "p1").CanReconnect {
		t.Fatal("CanReconnect = false after workspace command changed to non-empty")
	}
	d.mu.Lock()
	d.projects[0].Command = ""
	d.mu.Unlock()
	ps = findPaneState(t, d, "p1")
	if ps.CanReconnect {
		t.Fatal("CanReconnect = true after workspace command cleared")
	}
	if !ps.FollowsProjectCommand {
		t.Fatal("FollowsProjectCommand = false after workspace command cleared")
	}
	d.mu.Lock()
	d.projects[0].Command = "ssh host-b"
	d.mu.Unlock()

	// An exited pane is restarted via Exited, not CanReconnect.
	p.mu.Lock()
	p.proc = nil
	p.info.Status = proto.Exited
	p.mu.Unlock()
	if findPaneState(t, d, "p1").CanReconnect {
		t.Fatal("CanReconnect = true for exited pane")
	}

	// A pane with its own command does not follow the project, and records
	// its own exit status.
	p.mu.Lock()
	p.proc = &ptyProc{}
	p.info.Status = proto.Idle
	p.projectCmd = false
	p.info.Command = []string{"echo own"}
	p.info.CommandExit = nil
	p.awaiting = true
	p.mu.Unlock()
	p.output([]byte("\x1b]133;D;0\x07"))
	ps = findPaneState(t, d, "p1")
	if ps.FollowsProjectCommand {
		t.Fatal("own-command pane has FollowsProjectCommand = true")
	}
	if !ps.CanReconnect || ps.CommandExit == nil || *ps.CommandExit != 0 {
		t.Fatalf("own-command pane state = %+v, want CanReconnect with exit 0", ps)
	}
	p.mu.Lock()
	p.info.Command = nil
	p.mu.Unlock()
	if findPaneState(t, d, "p1").CanReconnect {
		t.Fatal("CanReconnect = true with no command")
	}
}

func TestResolvedCommandPriority(t *testing.T) {
	d := testDaemon(t)
	d.projects[0].Command = "ssh current"
	p, err := newPane(d, "s1", proto.Pane{
		ID: "p1", Status: proto.Idle, Command: []string{"ssh old"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.term.Close() })
	sess := &session{id: "s1", project: "pr", panes: []*pane{p}, focus: "p1"}
	d.sessions = []*session{sess}
	d.panes = map[string]*pane{"p1": p}

	p.projectCmd = true
	got := p.resolvedCommandLocked(d.projectCommand("s1"))
	if !slices.Equal(got, []string{"ssh current"}) {
		t.Fatalf("follows project resolved %q, want [ssh current]", got)
	}
	// Clearing the workspace command does not fall back to the stale pane command.
	d.mu.Lock()
	d.projects[0].Command = ""
	d.mu.Unlock()
	if got := p.resolvedCommandLocked(d.projectCommand("s1")); got != nil {
		t.Fatalf("cleared workspace command resolved %q, want nil", got)
	}
	// Missing session or project resolves to nil.
	if got := p.resolvedCommandLocked(d.projectCommand("missing")); got != nil {
		t.Fatalf("missing session resolved %q, want nil", got)
	}

	// A pane with its own command uses that recorded command.
	p.projectCmd = false
	p.info.Command = []string{"echo", "own"}
	got = p.resolvedCommandLocked("ssh ignored")
	if !slices.Equal(got, []string{"echo", "own"}) {
		t.Fatalf("own command resolved %q, want [echo own]", got)
	}
	got[0] = "mutated"
	if p.info.Command[0] != "echo" {
		t.Fatal("resolvedCommandLocked returned an aliased slice")
	}
	p.info.Command = nil
	if got := p.resolvedCommandLocked("ssh ignored"); got != nil {
		t.Fatalf("no command resolved %q, want nil", got)
	}
}

func TestCanReconnectLockedCases(t *testing.T) {
	d := testDaemon(t)
	exit0 := 0
	now := time.Now()
	cases := []struct {
		name    string
		projCmd string
		setup   func(*pane)
		want    bool
	}{
		{"marked prompt ready", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
			p.info.CommandExit = &exit0
		}, true},
		{"marked awaiting", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
			p.awaiting = true
		}, false},
		{"marked no exit status", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
		}, false},
		{"marked process active", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
			p.info.CommandExit = &exit0
			p.info.Process = "ssh"
		}, false},
		{"marked runtime active", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
			p.info.CommandExit = &exit0
			p.info.Runtime = "node"
		}, false},
		{"marked fgActive", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
			p.info.CommandExit = &exit0
			p.fgActive = true
		}, false},
		{"project command cleared", "", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
			p.info.Command = []string{"ssh p"}
			p.info.CommandExit = &exit0
		}, false},
		{"own command", "ssh p", func(p *pane) {
			p.projectCmd = false
			p.marksExit = true
			p.info.Command = []string{"echo hi"}
			p.info.CommandExit = &exit0
		}, true},
		{"no command", "ssh p", func(p *pane) {
			p.projectCmd = false
			p.marksExit = true
			p.info.Command = nil
			p.info.CommandExit = &exit0
		}, false},
		{"exited status", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
			p.info.CommandExit = &exit0
			p.info.Status = proto.Exited
		}, false},
		{"no process", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
			p.info.CommandExit = &exit0
			p.proc = nil
		}, false},
		{"closed", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = true
			p.info.CommandExit = &exit0
			p.closed = true
		}, false},
		{"cmd settled", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = false
			p.ranCommand = true
			p.startedAt = now.Add(-2 * noExitMarkGrace)
		}, true},
		{"cmd started without a command", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = false
			p.startedAt = now.Add(-2 * noExitMarkGrace)
		}, false},
		{"cmd freshly started", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = false
			p.ranCommand = true
			p.startedAt = now
		}, false},
		{"wsl settled", "ssh p", func(p *pane) {
			p.projectCmd = true
			p.marksExit = false
			p.isWSL = true
			p.startedAt = now.Add(-2 * noExitMarkGrace)
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := newPane(d, "s1", proto.Pane{ID: "p1", Status: proto.Idle, Command: []string{"echo hi"}})
			if err != nil {
				t.Fatal(err)
			}
			defer p.term.Close()
			p.proc = &ptyProc{}
			p.startedAt = now
			tc.setup(p)
			if got := p.canReconnectLocked(tc.projCmd, now); got != tc.want {
				t.Fatalf("canReconnectLocked = %v, want %v", got, tc.want)
			}
		})
	}
}

// respawn swaps in a new PTY process while preserving the pane's terminal
// scrollback, attached mirrors, and clients; stale output and old exits are
// ignored, and OSC/awaiting state is reset and re-armed.
func TestRespawnPreservesTerminalAndGuardsOldProc(t *testing.T) {
	sh := markedTestShell(t)
	s := testPane(t)
	s.mu.Lock()
	s.shell = sh
	s.mu.Unlock()

	var oldProc *ptyProc
	t.Cleanup(func() {
		closePaneAndWait(t, s)
		if oldProc != nil {
			select {
			case <-oldProc.exited:
			case <-time.After(2 * time.Second):
			}
		}
	})

	// Existing scrollback and an attached mirror/client must survive respawn.
	s.output([]byte("KEEP_SCROLLBACK_LINE\r\n"))
	c := attachClient(t, s)
	conn := &captureConn{}
	a := newAttachment(conn)
	first, cols, rows, ok := s.attach(a)
	if !ok || cols != s.info.Cols || rows != s.info.Rows || first == nil {
		t.Fatalf("attach = (%d bytes, %d, %d, %v), want attached at %dx%d", len(first), cols, rows, ok, s.info.Cols, s.info.Rows)
	}
	go a.write()
	t.Cleanup(func() { a.finish() })
	// Leave the terminal in a full-screen alternate buffer with mouse mode
	// enabled so respawn's reset proves it returns to the primary screen.
	s.output([]byte("\x1b[?1049hALT_SCREEN_LEFTOVER\r\n\x1b[?1000h\x1b[?1006h"))

	if err := s.start([]string{"echo initial"}, nil); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	oldProc = s.proc
	// Stamp stale state and a partial OSC sequence to verify respawn clears it.
	staleExit := 7
	s.info.CommandExit = &staleExit
	s.info.ExitCode = 9
	s.info.Process, s.info.ProcessDir, s.info.Runtime = "ssh", "/remote", "node"
	s.fgPGID, s.fgActive = 1234, true
	s.osc.scan([]byte("\x1b]133;"), func([]byte) {})
	s.mu.Unlock()
	if oldProc == nil {
		t.Fatal("start did not record a process")
	}

	command := []string{sleepCommand()}
	banner := "[Reconnecting: " + command[0] + "]"
	if err := s.respawn(command, banner); err != nil {
		t.Fatal(err)
	}

	s.mu.Lock()
	newProc := s.proc
	if newProc == nil || newProc == oldProc {
		s.mu.Unlock()
		t.Fatal("respawn did not swap in a new process")
	}
	if s.shellPID != newProc.PID() || s.info.PID != newProc.PID() {
		s.mu.Unlock()
		t.Fatalf("PIDs = (%d, %d, %d), want %d", s.shellPID, s.info.PID, newProc.PID(), newProc.PID())
	}
	if !slices.Equal(s.info.Command, command) {
		s.mu.Unlock()
		t.Fatalf("Command = %q, want %q", s.info.Command, command)
	}
	if s.info.CommandExit != nil || s.info.ExitCode != 0 {
		s.mu.Unlock()
		t.Fatalf("CommandExit = %v, ExitCode = %d, want nil, 0", s.info.CommandExit, s.info.ExitCode)
	}
	if s.info.Process != "" || s.info.ProcessDir != "" || s.info.Runtime != "" {
		s.mu.Unlock()
		t.Fatalf("Process = %q/%q/%q, want empty", s.info.Process, s.info.ProcessDir, s.info.Runtime)
	}
	if s.fgPGID != 0 || s.fgActive {
		s.mu.Unlock()
		t.Fatalf("fgPGID = %d, fgActive = %v, want 0, false", s.fgPGID, s.fgActive)
	}
	if s.osc.state != 0 || len(s.osc.buf) != 0 {
		s.mu.Unlock()
		t.Fatalf("osc scanner was not reset: %+v", s.osc)
	}
	if !s.awaiting {
		s.mu.Unlock()
		t.Fatal("awaiting = false after respawn with command on exit-marking shell")
	}
	if s.info.Status != proto.Idle {
		s.mu.Unlock()
		t.Fatalf("status = %s, want idle", s.info.Status)
	}
	if _, ok := s.clients[a]; !ok {
		s.mu.Unlock()
		t.Fatal("attached client was dropped by respawn")
	}
	s.mu.Unlock()

	// The old process's exit event is ignored.
	s.exited(oldProc)
	s.mu.Lock()
	if s.proc != newProc || s.info.Status != proto.Idle {
		s.mu.Unlock()
		t.Fatalf("old proc exit mutated pane: proc %p (want %p), status %s", s.proc, newProc, s.info.Status)
	}
	s.mu.Unlock()

	// Trailing output from the old process, including an exit mark, is dropped.
	s.outputProc(oldProc, []byte("STALE_OLD_OUTPUT\r\n\x1b]133;D;9\x07"))
	if text := paneTermText(s); strings.Contains(text, "STALE_OLD_OUTPUT") {
		t.Fatal("stale output from old process entered terminal")
	}
	s.mu.Lock()
	if s.info.CommandExit != nil {
		s.mu.Unlock()
		t.Fatalf("stale OSC changed CommandExit to %v", *s.info.CommandExit)
	}
	s.mu.Unlock()

	// The reset scanner and re-armed awaiting accept the new process's OSC 133;D.
	s.outputProc(newProc, []byte("\x1b]133;D;5\x07"))
	s.mu.Lock()
	if s.info.CommandExit == nil || *s.info.CommandExit != 5 || s.awaiting {
		s.mu.Unlock()
		t.Fatalf("after new OSC: CommandExit = %v, awaiting = %v, want 5, false", s.info.CommandExit, s.awaiting)
	}
	s.mu.Unlock()

	// The pre-respawn scrollback and reconnect banner are visible through the
	// preserved mirrors, while stale old output never appears.
	c.sync()
	clientText := strings.Join(lines(c.term), "\n")
	if !strings.Contains(clientText, "KEEP_SCROLLBACK_LINE") {
		t.Fatalf("client mirror lost scrollback: %q", clientText)
	}
	if !strings.Contains(clientText, banner) {
		t.Fatalf("client mirror missing reconnect banner %q: %q", banner, clientText)
	}
	if strings.Contains(clientText, "STALE_OLD_OUTPUT") {
		t.Fatalf("client mirror received stale output: %q", clientText)
	}
	if strings.Contains(clientText, "ALT_SCREEN_LEFTOVER") {
		t.Fatalf("client mirror stayed in alternate screen: %q", clientText)
	}
	waitFor(t, 2*time.Second, "frame sent to attached client", func() bool { return conn.Len() > 0 })
}

// restart on an exited pane re-runs the workspace's current default command
// (or the pane's own/plain fallback), and a spawn failure leaves the exited
// state untouched.
func TestRestartExitedPane(t *testing.T) {
	sh := simpleTestShell()

	t.Run("workspace command", func(t *testing.T) {
		d := testDaemon(t)
		t.Cleanup(func() { endPanes(d) })
		d.projects[0].Shell = sh
		d.projects[0].Command = "exit 2"

		sess, err := d.create(proto.CreateParams{Project: "pr"})
		if err != nil {
			t.Fatal(err)
		}
		pid := sess.Panes[0].ID
		p := d.panes[pid]
		waitFor(t, 10*time.Second, "pane to exit", func() bool {
			p.mu.Lock()
			defer p.mu.Unlock()
			return p.info.Status == proto.Exited && p.proc == nil
		})
		p.mu.Lock()
		if p.info.ExitCode != 2 {
			code := p.info.ExitCode
			p.mu.Unlock()
			t.Fatalf("ExitCode = %d, want 2", code)
		}
		if !p.projectCmd {
			p.mu.Unlock()
			t.Fatal("projectCmd = false, want true")
		}
		p.mu.Unlock()

		// Change the workspace command; restart must run the new one through
		// the existing RPC.
		raw, err := json.Marshal(proto.ProjectParams{ID: "pr", Command: "echo EXITED_RERUN_TOKEN"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.call(nil, "project.command", raw); err != nil {
			t.Fatal(err)
		}
		raw, err = json.Marshal(proto.IDParams{ID: pid})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.call(nil, "restart", raw); err != nil {
			t.Fatalf("restart: %v", err)
		}
		p.mu.Lock()
		if p.proc == nil || p.info.Status != proto.Idle {
			p.mu.Unlock()
			t.Fatalf("after restart: proc %v, status %s, want running idle", p.proc, p.info.Status)
		}
		if !slices.Equal(p.info.Command, []string{"echo EXITED_RERUN_TOKEN"}) {
			p.mu.Unlock()
			t.Fatalf("Command = %q, want current workspace command", p.info.Command)
		}
		if p.info.ExitCode != 0 {
			p.mu.Unlock()
			t.Fatalf("ExitCode = %d, want 0", p.info.ExitCode)
		}
		p.mu.Unlock()
		waitForPaneText(t, p, "EXITED_RERUN_TOKEN", 2, 10*time.Second)
	})

	t.Run("own command fallback", func(t *testing.T) {
		d := testDaemon(t)
		t.Cleanup(func() { endPanes(d) })
		d.projects[0].Shell = sh
		d.projects[0].Command = "echo PROJECT_SHOULD_NOT_RUN"

		sess, err := d.create(proto.CreateParams{Project: "pr", Command: []string{"exit 2"}})
		if err != nil {
			t.Fatal(err)
		}
		p := d.panes[sess.Panes[0].ID]
		waitFor(t, 10*time.Second, "pane to exit", func() bool {
			p.mu.Lock()
			defer p.mu.Unlock()
			return p.info.Status == proto.Exited && p.proc == nil
		})
		p.mu.Lock()
		if p.projectCmd {
			p.mu.Unlock()
			t.Fatal("explicit-command pane has projectCmd = true")
		}
		p.info.Command = []string{"echo OWN_FALLBACK_TOKEN"}
		p.mu.Unlock()

		if err := p.restart(); err != nil {
			t.Fatalf("restart: %v", err)
		}
		p.mu.Lock()
		cmd := slices.Clone(p.info.Command)
		p.mu.Unlock()
		if !slices.Equal(cmd, []string{"echo OWN_FALLBACK_TOKEN"}) {
			t.Fatalf("Command = %q, want own command", cmd)
		}
		waitForPaneText(t, p, "OWN_FALLBACK_TOKEN", 2, 10*time.Second)
		if text := paneTermText(p); strings.Contains(text, "PROJECT_SHOULD_NOT_RUN") {
			t.Fatal("restart ran workspace default command for a non-following pane")
		}
	})

	t.Run("plain shell fallback", func(t *testing.T) {
		d := testDaemon(t)
		t.Cleanup(func() { endPanes(d) })
		d.projects[0].Shell = sh

		sess, err := d.create(proto.CreateParams{Project: "pr", Command: []string{"exit 2"}})
		if err != nil {
			t.Fatal(err)
		}
		p := d.panes[sess.Panes[0].ID]
		waitFor(t, 10*time.Second, "pane to exit", func() bool {
			p.mu.Lock()
			defer p.mu.Unlock()
			return p.info.Status == proto.Exited && p.proc == nil
		})
		p.mu.Lock()
		p.info.Command = nil
		p.mu.Unlock()
		if err := p.restart(); err != nil {
			t.Fatalf("restart plain shell: %v", err)
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.proc == nil || p.info.Status != proto.Idle {
			t.Fatalf("after plain restart: proc %v, status %s", p.proc, p.info.Status)
		}
		if len(p.info.Command) != 0 {
			t.Fatalf("Command = %q, want empty for plain shell", p.info.Command)
		}
	})

	t.Run("failure preserves exited state", func(t *testing.T) {
		d := testDaemon(t)
		t.Cleanup(func() { endPanes(d) })
		d.projects[0].Shell = sh
		d.projects[0].Command = "exit 2"

		sess, err := d.create(proto.CreateParams{Project: "pr"})
		if err != nil {
			t.Fatal(err)
		}
		p := d.panes[sess.Panes[0].ID]
		waitFor(t, 10*time.Second, "pane to exit", func() bool {
			p.mu.Lock()
			defer p.mu.Unlock()
			return p.info.Status == proto.Exited && p.proc == nil
		})
		cmdExit := 2
		p.mu.Lock()
		p.info.CommandExit = &cmdExit
		beforeCmd := slices.Clone(p.info.Command)
		p.shell = filepath.Join(t.TempDir(), "missing-shell-does-not-exist")
		p.mu.Unlock()
		beforeText := paneTermText(p)

		if err := p.restart(); err == nil {
			t.Fatal("restart with missing shell succeeded")
		}
		p.mu.Lock()
		if p.info.Status != proto.Exited || p.proc != nil {
			p.mu.Unlock()
			t.Fatalf("failed restart mutated pane: status %s, proc %v", p.info.Status, p.proc)
		}
		if p.info.ExitCode != 2 {
			p.mu.Unlock()
			t.Fatalf("failed restart changed ExitCode to %d", p.info.ExitCode)
		}
		if p.info.CommandExit == nil || *p.info.CommandExit != 2 {
			p.mu.Unlock()
			t.Fatalf("failed restart changed CommandExit to %v", p.info.CommandExit)
		}
		if !slices.Equal(p.info.Command, beforeCmd) {
			p.mu.Unlock()
			t.Fatalf("failed restart changed Command to %q", p.info.Command)
		}
		p.mu.Unlock()
		if afterText := paneTermText(p); afterText != beforeText {
			t.Fatalf("failed restart wrote to terminal:\nbefore: %q\nafter:  %q", beforeText, afterText)
		}
	})
}

// Live reconnect re-runs the current workspace command in-place for a
// marked shell at a local fallback prompt, and rejects unsafe reconnects.
func TestLiveReconnectWithMarkedShell(t *testing.T) {
	d := testDaemon(t)
	t.Cleanup(func() { endPanes(d) })
	sh := markedTestShell(t)
	d.projects[0].Shell = sh
	d.projects[0].Command = "echo FIRST_TOKEN"

	sess, err := d.create(proto.CreateParams{Project: "pr"})
	if err != nil {
		t.Fatal(err)
	}
	pid := sess.Panes[0].ID
	if !sess.Panes[0].FollowsProjectCommand {
		t.Fatal("new default pane has FollowsProjectCommand = false")
	}
	if sess.Panes[0].CanReconnect {
		t.Fatal("new pane reports CanReconnect before its startup command exited")
	}
	p := d.panes[pid]

	waitFor(t, 20*time.Second, "startup command exit mark", func() bool {
		p.tick(time.Now())
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.info.CommandExit != nil && p.info.Process == "" && !p.fgActive
	})
	ps := findPaneState(t, d, pid)
	if !ps.FollowsProjectCommand || !ps.CanReconnect {
		t.Fatalf("fallback prompt state = %+v, want FollowsProjectCommand and CanReconnect", ps)
	}
	if ps.CommandExit == nil || *ps.CommandExit != 0 {
		t.Fatalf("CommandExit = %v, want 0", ps.CommandExit)
	}

	// Change the workspace default command and reconnect through the restart RPC.
	raw, err := json.Marshal(proto.ProjectParams{ID: "pr", Command: "echo SECOND_TOKEN"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.call(nil, "project.command", raw); err != nil {
		t.Fatal(err)
	}
	if !findPaneState(t, d, pid).CanReconnect {
		t.Fatal("CanReconnect = false after workspace command changed at prompt")
	}
	oldProc := paneProc(p)
	rawID, err := json.Marshal(proto.IDParams{ID: pid})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.call(nil, "restart", rawID); err != nil {
		t.Fatalf("live restart: %v", err)
	}
	p.mu.Lock()
	procAfter := p.proc
	cmdAfter := slices.Clone(p.info.Command)
	ceAfter := p.info.CommandExit
	p.mu.Unlock()
	if procAfter == nil || procAfter == oldProc {
		t.Fatal("live restart did not respawn a new process")
	}
	if !slices.Equal(cmdAfter, []string{"echo SECOND_TOKEN"}) {
		t.Fatalf("Command after reconnect = %q, want current workspace command", cmdAfter)
	}
	if ceAfter == nil {
		waitFor(t, 20*time.Second, "reconnected command exit mark", func() bool {
			p.tick(time.Now())
			p.mu.Lock()
			defer p.mu.Unlock()
			return p.info.CommandExit != nil && p.info.Process == "" && !p.fgActive
		})
	}
	ps = findPaneState(t, d, pid)
	if !ps.CanReconnect || ps.CommandExit == nil || *ps.CommandExit != 0 {
		t.Fatalf("state after reconnect = %+v, want CanReconnect with exit 0", ps)
	}
	waitForPaneText(t, p, "SECOND_TOKEN", 2, 5*time.Second)
	if runtime.GOOS == "windows" {
		waitFor(t, 10*time.Second, "PowerShell prompt", func() bool {
			return strings.Contains(paneTermText(p), "PS ")
		})
	}

	// A marked shell whose startup command has not reported OSC 133;D yet is
	// rejected without being killed.
	p.mu.Lock()
	p.awaiting = true
	p.info.CommandExit = nil
	p.mu.Unlock()
	if err := p.restart(); err == nil || !strings.Contains(err.Error(), "startup") {
		t.Fatalf("restart before startup exit = %v, want startup error", err)
	}
	p.mu.Lock()
	if p.proc != procAfter {
		p.mu.Unlock()
		t.Fatal("unfinished-startup rejection replaced the process")
	}
	p.awaiting = false
	zero := 0
	p.info.CommandExit = &zero
	p.mu.Unlock()

	// A spawn failure during live reconnect leaves the running shell and
	// terminal untouched.
	p.mu.Lock()
	origShell := p.shell
	p.shell = filepath.Join(t.TempDir(), "missing-live-shell")
	beforeBanners := strings.Count(p.term.Text(), "[Reconnecting: ")
	p.mu.Unlock()
	if err := p.restart(); err == nil {
		t.Fatal("live restart with missing shell succeeded")
	}
	p.mu.Lock()
	afterBanners := strings.Count(p.term.Text(), "[Reconnecting: ")
	p.shell = origShell
	sameProc := p.proc == procAfter
	status := p.info.Status
	p.mu.Unlock()
	if !sameProc || status != proto.Idle || afterBanners != beforeBanners {
		t.Fatalf("failed live restart mutated pane: sameProc=%v status=%s banners=%d→%d", sameProc, status, beforeBanners, afterBanners)
	}

	// Clearing the workspace command makes live reconnect unavailable.
	raw, err = json.Marshal(proto.ProjectParams{ID: "pr", Command: ""})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.call(nil, "project.command", raw); err != nil {
		t.Fatal(err)
	}
	if findPaneState(t, d, pid).CanReconnect {
		t.Fatal("CanReconnect = true after workspace command cleared")
	}
	if err := p.restart(); err == nil {
		t.Fatal("live restart succeeded with no workspace command")
	}
	raw, err = json.Marshal(proto.ProjectParams{ID: "pr", Command: "echo SECOND_TOKEN"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.call(nil, "project.command", raw); err != nil {
		t.Fatal(err)
	}

	// A marked shell with no exited startup command cannot live-reconnect yet.
	p.mu.Lock()
	p.info.CommandExit = nil
	p.mu.Unlock()
	if err := p.restart(); err == nil || !strings.Contains(err.Error(), "no exited startup command") {
		t.Fatalf("restart without exited startup command = %v, want clear error", err)
	}
	p.mu.Lock()
	p.info.CommandExit = &zero
	p.mu.Unlock()

	// A cached foreground Process blocks reconnect without killing the shell.
	p.mu.Lock()
	p.info.Process = "vim"
	p.mu.Unlock()
	err = p.restart()
	if err == nil || !strings.Contains(err.Error(), "vim") {
		t.Fatalf("restart with cached Process = %v, want error mentioning vim", err)
	}
	p.mu.Lock()
	procCheck := p.proc
	p.info.Process = ""
	p.mu.Unlock()
	if procCheck != procAfter {
		t.Fatal("rejected restart replaced the process")
	}

	// An active foreground program blocks both cached and live foreground checks.
	line, wantProc := foregroundCommand()
	p.input([]byte(line + "\r"))
	waitFor(t, 15*time.Second, "foreground program", func() bool {
		p.tick(time.Now())
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.fgActive && strings.EqualFold(p.info.Process, wantProc)
	})
	if findPaneState(t, d, pid).CanReconnect {
		t.Fatal("CanReconnect = true while foreground program runs")
	}
	if err := p.restart(); err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(wantProc)) {
		t.Fatalf("restart with foreground = %v, want error mentioning %s", err, wantProc)
	}
	p.mu.Lock()
	if p.proc != procAfter {
		p.mu.Unlock()
		t.Fatal("rejected foreground restart replaced the process")
	}
	// Even with cached Process/fgActive cleared, the live Foreground check must
	// reject without killing the running child.
	p.info.Process, p.info.Runtime, p.fgActive = "", "", false
	p.mu.Unlock()
	if err := p.restart(); err == nil {
		t.Fatal("restart with live foreground succeeded")
	}
	p.mu.Lock()
	if p.proc != procAfter {
		p.mu.Unlock()
		t.Fatal("live foreground rejection replaced the process")
	}
	p.mu.Unlock()

	// A pane created with NoDefaults does not follow project defaults and has
	// no command to reconnect to.
	plain, err := d.create(proto.CreateParams{Project: "pr", Shell: simpleTestShell(), NoDefaults: true})
	if err != nil {
		t.Fatal(err)
	}
	plainPane := d.panes[plain.Panes[0].ID]
	if plain.Panes[0].FollowsProjectCommand {
		t.Fatal("NoDefaults pane has FollowsProjectCommand = true")
	}
	if plain.Panes[0].CanReconnect {
		t.Fatal("NoDefaults pane has CanReconnect = true")
	}
	plainProc := paneProc(plainPane)
	if err := plainPane.restart(); err == nil || !strings.Contains(err.Error(), "no command") {
		t.Fatalf("restart with no command = %v, want error", err)
	}
	if paneProc(plainPane) != plainProc {
		t.Fatal("rejected no-command restart replaced the process")
	}
}

// cmd.exe does not emit OSC 133;D: live reconnect waits a startup grace period
// and still rejects an active foreground child. WSL live reconnect is rejected
// because its in-VM foreground is not observable from Windows.
func TestLiveReconnectNoExitMarkShell(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("cmd.exe behavior is Windows-specific")
	}
	d := testDaemon(t)
	t.Cleanup(func() { endPanes(d) })
	d.projects[0].Shell = "cmd"
	d.projects[0].Command = "echo CMD_ONE"

	sess, err := d.create(proto.CreateParams{Project: "pr"})
	if err != nil {
		t.Fatal(err)
	}
	pid := sess.Panes[0].ID
	p := d.panes[pid]
	if sess.Panes[0].CanReconnect {
		t.Fatal("fresh cmd pane reports CanReconnect before grace period")
	}
	procBefore := paneProc(p)
	if err := p.restart(); err == nil || !strings.Contains(err.Error(), "starting") {
		t.Fatalf("restart on freshly started cmd = %v, want starting error", err)
	}
	if paneProc(p) != procBefore {
		t.Fatal("fresh cmd restart replaced the process")
	}

	// Once the shell has settled past the grace period, tick reports the
	// CanReconnect transition once. Reading state must not consume that
	// transition notification.
	p.mu.Lock()
	p.startedAt = time.Now().Add(-2 * noExitMarkGrace)
	p.mu.Unlock()
	if !findPaneState(t, d, pid).CanReconnect {
		t.Fatal("CanReconnect = false for settled cmd prompt")
	}
	if !p.tick(time.Now()) {
		t.Fatal("tick did not report CanReconnect transition")
	}
	if p.tick(time.Now()) {
		t.Fatal("tick reported a duplicate change without state change")
	}
	if !findPaneState(t, d, pid).CanReconnect {
		t.Fatal("CanReconnect = false for settled cmd prompt")
	}

	raw, err := json.Marshal(proto.ProjectParams{ID: "pr", Command: "echo CMD_TWO"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.call(nil, "project.command", raw); err != nil {
		t.Fatal(err)
	}
	if err := p.restart(); err != nil {
		t.Fatalf("cmd live restart: %v", err)
	}
	p.mu.Lock()
	procAfter := p.proc
	cmdAfter := slices.Clone(p.info.Command)
	p.mu.Unlock()
	if procAfter == nil || procAfter == procBefore {
		t.Fatal("cmd live restart did not respawn")
	}
	if !slices.Equal(cmdAfter, []string{"echo CMD_TWO"}) {
		t.Fatalf("Command = %q, want [echo CMD_TWO]", cmdAfter)
	}
	waitForPaneText(t, p, "CMD_TWO", 2, 10*time.Second)
	waitFor(t, 5*time.Second, "cmd prompt", func() bool {
		return strings.Contains(paneTermText(p), ">")
	})

	// WSL panes have a live command check that cannot observe in-VM
	// foreground processes, so live reconnect is refused.
	p.mu.Lock()
	p.isWSL = true
	p.startedAt = time.Now().Add(-2 * noExitMarkGrace)
	p.mu.Unlock()
	if findPaneState(t, d, pid).CanReconnect {
		t.Fatal("WSL pane reports CanReconnect = true")
	}
	if err := p.restart(); err == nil || !strings.Contains(err.Error(), "WSL") {
		t.Fatalf("restart on WSL pane = %v, want WSL error", err)
	}
	p.mu.Lock()
	if p.proc != procAfter {
		p.mu.Unlock()
		t.Fatal("WSL rejection replaced the process")
	}
	p.isWSL = false
	// A stale recorded foreground program is cleared by tick, which reports
	// the CanReconnect transition.
	p.info.Process = "paused"
	p.mu.Unlock()
	if !p.tick(time.Now()) {
		t.Fatal("tick did not report stale Process/CanReconnect change")
	}
	if p.tick(time.Now()) {
		t.Fatal("tick reported duplicate change after settling")
	}
	if ps := findPaneState(t, d, pid); ps.Process != "" || !ps.CanReconnect {
		t.Fatalf("state after tick = %+v, want empty Process and CanReconnect", ps)
	}

	// An active foreground child blocks live reconnect, both via cached state
	// and via the live Foreground() probe.
	p.input([]byte("ping -n 30 127.0.0.1\r"))
	waitFor(t, 15*time.Second, "cmd foreground child", func() bool {
		p.tick(time.Now())
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.fgActive && strings.EqualFold(p.info.Process, "ping")
	})
	if findPaneState(t, d, pid).CanReconnect {
		t.Fatal("CanReconnect = true while cmd foreground child runs")
	}
	if err := p.restart(); err == nil || !strings.Contains(strings.ToLower(err.Error()), "ping") {
		t.Fatalf("cmd restart with ping = %v, want error mentioning ping", err)
	}
	p.mu.Lock()
	if p.proc != procAfter {
		p.mu.Unlock()
		t.Fatal("rejected cmd foreground restart replaced process")
	}
	p.info.Process, p.info.Runtime, p.fgActive = "", "", false
	p.mu.Unlock()
	if err := p.restart(); err == nil {
		t.Fatal("cmd restart with live foreground succeeded")
	}
	p.mu.Lock()
	if p.proc != procAfter {
		p.mu.Unlock()
		t.Fatal("live cmd foreground rejection replaced process")
	}
	p.mu.Unlock()
}
