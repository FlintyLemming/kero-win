package daemon

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"kero/internal/proto"
	"kero/internal/settings"
)

// pane is a shell the daemon keeps running in a pseudo-terminal, with a
// terminal emulator of its own (libghostty-vt, headless) that keeps its
// screen and scrollback for the clients that attach later.
type pane struct {
	d     *Daemon
	sid   string // the session's it belongs to
	shell string // per-project shell override; "" uses userShell()
	// projectCmd tells that the pane takes its project's default command,
	// as a new session given no command does (Daemon.create), which a
	// restore or in-place reconnect runs again. Set before the pane is shared.
	projectCmd bool

	// respawnMu serializes respawns so a restart's checks and swap are not
	// interleaved with another respawn.
	respawnMu sync.Mutex

	// mu guards the fields below, and orders the output the emulator and
	// the clients get with clients attaching. The emulator's callbacks
	// (OnTitle, OnNotify) run within Feed, with mu held.
	mu   sync.Mutex
	info proto.Pane
	// cellW and cellH are the size of a cell in pixels on the client
	// that last resized the pane, 0 until one did.
	cellW, cellH int
	proc         *ptyProc
	term         *terminal.Terminal
	clients      map[*attachment]struct{}
	// claimer is the client the user claimed the pane in last (claim), nil
	// once it detached; stamp orders the clients' asks and claims.
	claimer  *attachment
	stamp    uint64
	shellPID int
	fgPGID   int
	// fgActive says whether the last tick saw a foreground program.
	fgActive bool
	cwdAt    time.Time
	// extraEnv is the pane's environment passed when created, reused on
	// respawn.
	extraEnv []string
	// marksExit says whether the running shell emits OSC 133;D after its
	// startup command. isWSL marks a WSL shell whose command exit cannot be
	// observed from Windows.
	marksExit bool
	isWSL     bool
	// startedAt is when proc was spawned; reconnectReady caches the last
	// CanReconnect value seen by tick or sessionInfo.
	startedAt time.Time
	// ranCommand says whether proc was started with a command, whose end
	// a shell without exit marks does not tell.
	ranCommand     bool
	reconnectReady bool

	dirty bool // output since the history on disk
	// osc finds OSC 133 in the output.
	osc oscScanner
	// awaiting tells that the command the pane started with runs, whose
	// end its shell will tell (OSC 133;D, see shellArgs).
	awaiting bool
	closed   bool
	changed  chan struct{} // closed and replaced on every status change
	// framing tells that frames for the clients are due, after output.
	framing bool
}

// headless connects the daemon's emulator to the program: it reads
// nothing (the daemon feeds it), and writes the emulator's answers to the
// program's queries. It is the session's only emulator: clients show its
// frames (terminal.Mirror), and answer nothing but the clipboard's reads it
// forwards them.
type headless struct {
	s      *pane
	closed chan struct{}
	once   sync.Once
}

func (h *headless) Read([]byte) (int, error) {
	<-h.closed
	return 0, io.EOF
}

func (h *headless) Write(p []byte) (int, error) {
	h.s.mu.Lock()
	proc := h.s.proc
	h.s.mu.Unlock()
	if proc != nil {
		proc.Write(p)
	}
	return len(p), nil
}

func (h *headless) Close() error {
	h.once.Do(func() { close(h.closed) })
	return nil
}

func newPane(d *Daemon, sid string, info proto.Pane) (*pane, error) {
	s := &pane{d: d, sid: sid, info: info, clients: map[*attachment]struct{}{}, changed: make(chan struct{})}
	if s.info.Cols <= 0 || s.info.Rows <= 0 {
		s.info.Cols, s.info.Rows = 120, 36
	}
	term, err := terminal.New(terminal.Options{
		Conn:       &headless{s: s, closed: make(chan struct{})},
		Scrollback: settings.Load().ScrollbackBytes(),
		// Programs' reads of the clipboard go on to the clients, whose
		// terminals answer them, asking the user as they would.
		ClipboardRead: terminal.ClipboardForward,
		OnTitle:       s.onTitle,
		OnNotify:      s.onNotify,
		// zsh marks its prompts (Kero's .zshenv, zshDir), which the
		// terminal clears when it resizes, as zsh draws them again: a
		// prompt as wide as the terminal, as Powerlevel10k's, would leave
		// a copy at each size otherwise.
		ShellIntegration: zshPrompts() || (runtime.GOOS != "windows" && info.Shell == "zsh"),
	})
	if err != nil {
		return nil, err
	}
	term.Resize(s.info.Cols, s.info.Rows)
	term.UseTheme(d.theme.Load())
	s.term = term
	return s, nil
}

// start starts the shell, running command first when set.
func (s *pane) start(command []string, env []string) error {
	s.respawnMu.Lock()
	defer s.respawnMu.Unlock()
	s.mu.Lock()
	s.extraEnv = slices.Clone(env)
	s.mu.Unlock()
	// Keep the command recorded by the caller: a restored pane with its
	// own command starts a plain shell while retaining that command.
	return s.respawnLocked(command, true, "")
}

// reconnectTerminalReset leaves modes a previous program may have left
// behind (alternate screen, mouse/focus/bracketed-paste reporting, hidden
// cursor) before the reconnect banner and the new shell draw on the primary
// screen. 1047l (not 1049l) returns to the primary screen without clearing it
// when the pane is already there.
const reconnectTerminalReset = "\x1b[?1047l\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1004l\x1b[?1006l\x1b[?2004l\x1b[?25h\x1b[0m"

// formatCommand renders a command for a reconnect banner.
func formatCommand(command []string) string {
	if len(command) == 0 {
		return ""
	}
	if len(command) == 1 {
		return command[0]
	}
	return strings.Join(command, " ")
}

// respawn starts a new PTY process for the pane, replacing any current one
// atomically under s.mu while keeping the terminal emulator and attached
// clients intact. When banner is non-empty, a safe terminal reset and the dim
// banner are written before the new process's output is pumped.
func (s *pane) respawn(command []string, banner string) error {
	s.respawnMu.Lock()
	defer s.respawnMu.Unlock()
	return s.respawnLocked(command, false, banner)
}

// respawnLocked is respawn with respawnMu held; preserveCommand keeps the
// pane's recorded Command instead of replacing it with command.
func (s *pane) respawnLocked(command []string, preserveCommand bool, banner string) error {
	// Snapshot the fields needed to launch startPTY before releasing s.mu,
	// since spawning can block (ConPTY/process startup).
	s.mu.Lock()
	if s.closed || s.term == nil {
		s.mu.Unlock()
		return fmt.Errorf("session %s is closed", s.info.ID)
	}
	id := s.info.ID
	dir := s.info.Dir
	cols, rows := s.info.Cols, s.info.Rows
	cellW, cellH := s.cellW, s.cellH
	shellOverride := s.shell
	extraEnv := slices.Clone(s.extraEnv)
	s.mu.Unlock()

	spec := resolveShell(shellOverride)
	shell := spec.exe
	name := spec.name
	zdot := ""
	if spec.wsl == "" && name == "zsh" && s.d != nil {
		zdot = s.d.zshDir()
	}
	args := shellSpecArgs(spec, zdot, command)
	env := extraEnv
	if zdot != "" {
		env = append(env[:len(env):len(env)], zshEnv(zdot)...)
	}
	if st, err := os.Stat(dir); dir == "" || err != nil || !st.IsDir() {
		dir = proto.Home()
	}
	ptyEnv := env
	if s.d != nil {
		ptyEnv = s.d.environment(s.sid, id, shell, env)
	}
	proc, err := startPTY(ptyOptions{
		Path: shell, Args: args, Dir: dir,
		Env:  ptyEnv,
		Cols: cols, Rows: rows,
		// The pane's terminal answers the console's question of where
		// its cursor is: under a restored pane's history.
		InheritCursor: true,
	})
	if err != nil {
		return err
	}

	s.mu.Lock()
	if s.closed || s.term == nil {
		s.mu.Unlock()
		closeProc(proc)
		return fmt.Errorf("session %s is closed", id)
	}
	old := s.proc
	marksExit := marksExitSpec(spec)
	s.proc = proc
	s.shellPID = proc.PID()
	s.marksExit = marksExit
	s.isWSL = spec.wsl != ""
	s.startedAt = time.Now()
	s.ranCommand = len(command) > 0
	s.info.PID = s.shellPID
	s.info.Dir = dir
	s.info.Shell = name
	if !preserveCommand {
		s.info.Command = slices.Clone(command)
	}
	s.info.CommandExit = nil
	s.info.ExitCode = 0
	s.info.Process, s.info.ProcessDir, s.info.Runtime = "", "", ""
	s.fgPGID, s.fgActive = 0, false
	s.reconnectReady = false
	s.osc = oscScanner{}
	s.awaiting = len(command) > 0 && marksExit
	// Catch up a resize that happened while startPTY ran outside s.mu.
	if s.info.Cols != cols || s.info.Rows != rows || s.cellW != cellW || s.cellH != cellH {
		proc.Resize(s.info.Cols, s.info.Rows, s.cellW, s.cellH)
	}
	if banner != "" {
		s.term.Feed([]byte(reconnectTerminalReset + "\x1b[0;2m" + banner + "\x1b[0m\r\n"))
		s.dirty = true
	}
	s.setStatus(proto.Idle)
	s.frame()
	s.mu.Unlock()

	if old != nil {
		closeProc(old)
	}
	go s.pump(proc)
	if s.d != nil {
		s.d.changed()
	}
	return nil
}

// pump reads the program's output until it ends.
func (s *pane) pump(proc *ptyProc) {
	buf := make([]byte, 64<<10)
	for {
		n, err := proc.Read(buf)
		if n > 0 {
			s.outputProc(proc, buf[:n])
		}
		if err != nil {
			break
		}
	}
	select {
	case <-proc.exited:
	case <-time.After(time.Second):
		proc.Kill()
		<-proc.exited
	}
	s.exited(proc)
}

func (s *pane) output(p []byte) {
	s.outputProc(nil, p)
}

// outputProc feeds output from proc into the terminal; when proc is non-nil
// and no longer the pane's current process after an in-place respawn, trailing
// output from the old process is dropped.
func (s *pane) outputProc(proc *ptyProc, p []byte) {
	now := time.Now()
	s.mu.Lock()
	if s.closed || proc != nil && s.proc != proc {
		s.mu.Unlock()
		return
	}
	s.osc.scan(p, s.handleOSC)
	s.term.Feed(p)
	s.dirty = true
	s.info.Activity = now.UnixMilli()
	s.frameSoon()
	s.mu.Unlock()
}

func (s *pane) onTitle(title string) {
	// s.mu is held (see session.mu).
	if s.info.Title != title {
		s.info.Title = title
		s.d.changed()
	}
}

// onNotify takes a program's desktop notification (OSC 9, 777, 99),
// which goes on to the app as it is; s.mu is held.
func (s *pane) onNotify(title, body string) {
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	if body == "" {
		title, body = "", title
	}
	if body == "" {
		return
	}
	go s.d.notice(proto.Notice{Session: s.sid, Pane: s.info.ID, Title: title, Body: body})
}

// setStatus changes the status, waking those waiting on it; s.mu is held.
func (s *pane) setStatus(st proto.Status) {
	if s.info.Status == st {
		return
	}
	s.info.Status = st
	s.wake()
	s.d.git.poke(s.info.WorkDir())
}

// wake wakes those waiting on the pane; s.mu is held.
func (s *pane) wake() {
	close(s.changed)
	s.changed = make(chan struct{})
}

// tick follows the foreground program and the shell's directory.
func (s *pane) tick(now time.Time) bool {
	var projectCmd string
	if s.d != nil {
		projectCmd = s.d.projectCommand(s.sid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.proc == nil || s.info.Status == proto.Exited {
		return false
	}
	changed := false
	pg := s.proc.Foreground()
	s.fgPGID = pg
	fgActive := pg != 0 && pg != s.shellPID
	if fgActive != s.fgActive {
		s.fgActive = fgActive
		changed = true
	}
	proc, runtime := "", ""
	if fgActive {
		proc = procName(pg)
		if proc == "node" || proc == "bun" || proc == "python" || proc == "python3" || proc == "deno" {
			// A script: name it by the script, as "vite", not "node".
			if args := procArgs(pg); len(args) > 1 {
				runtime = strings.TrimSuffix(proc, "3")
				proc = strings.TrimSuffix(filepath.Base(args[1]), filepath.Ext(args[1]))
			}
		}
	}
	if proc != s.info.Process || runtime != s.info.Runtime {
		s.info.Process, s.info.Runtime = proc, runtime
		changed = true
	}
	if now.Sub(s.cwdAt) > 1500*time.Millisecond || proc == "" && s.info.ProcessDir != "" {
		s.cwdAt = now
		if dir := procCwd(s.shellPID); dir != "" && dir != s.info.Dir {
			s.info.Dir = dir
			changed = true
			s.d.save()
			s.d.git.poke(dir)
		}
		// The program's own, from its group's leader, as one's that went
		// into a worktree: the shell under it stays where it was.
		pdir := ""
		if proc != "" {
			pdir = procCwd(pg)
		}
		if pdir == s.info.Dir {
			pdir = ""
		}
		if pdir != s.info.ProcessDir {
			s.info.ProcessDir = pdir
			changed = true
			s.d.git.poke(s.info.WorkDir())
		}
	}
	if cr := s.canReconnectLocked(projectCmd, now); cr != s.reconnectReady {
		s.reconnectReady = cr
		changed = true
	}
	return changed
}

// input writes what the user typed to the program.
func (s *pane) input(p []byte) {
	s.mu.Lock()
	proc := s.proc
	s.mu.Unlock()
	if proc != nil {
		proc.Write(p)
	}
}

// useTheme gives the panes, and those to come, a client's colors, which
// programs asking about them get: Copilot CLI drew its input box dark on
// a light background, as kerod's terminals answered with a dark theme.
func (d *Daemon) useTheme(t proto.Theme) {
	color := func(c [4]byte) ui.Color { return ui.Color{R: c[0], G: c[1], B: c[2], A: c[3]} }
	th := &terminal.Theme{Foreground: color(t.Foreground), Background: color(t.Background), Cursor: color(t.Cursor)}
	for i, c := range t.Palette {
		th.Palette[i] = color(c)
	}
	d.theme.Store(th)
	d.mu.Lock()
	panes := make([]*pane, 0, len(d.panes))
	for _, p := range d.panes {
		panes = append(panes, p)
	}
	d.mu.Unlock()
	for _, p := range panes {
		if p.term != nil {
			p.term.UseTheme(th)
		}
	}
}

func (s *pane) resize(cols, rows, cellW, cellH int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resizeLocked(cols, rows, cellW, cellH)
}

// ask takes the size a client's terminal fits, which the pane takes when
// the client sizes it (sizer); s.mu is not held.
func (s *pane) ask(c *attachment, cols, rows, cellW, cellH int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.asked = [4]int{cols, rows, cellW, cellH}
	s.stamp++
	c.askedAt = s.stamp
	s.fit()
}

// claim gives the pane's size to the client the user is in, typing in it
// or showing it (proto.FrameClaim): the pane takes the size it asked for
// last, and the sizes others ask for wait until they claim it again. A
// pane has one size, and the window and the quick terminal may both show
// it, whose sizes would take it in turn.
func (s *pane) claim(c *attachment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.claimer == c {
		return
	}
	if _, ok := s.clients[c]; !ok {
		return
	}
	s.claimer = c
	s.stamp++
	c.claimed = s.stamp
	s.fit()
}

// sizer returns the client whose size the pane takes: of those that
// asked one, the one claimed in last, else, none claimed, the one that
// asked last. s.mu is held.
func (s *pane) sizer() *attachment {
	var best *attachment
	for c := range s.clients {
		if c.asked[0] <= 0 {
			continue
		}
		if best == nil || c.claimed > best.claimed || c.claimed == best.claimed && c.askedAt > best.askedAt {
			best = c
		}
	}
	return best
}

// fit gives the pane its sizer's size; s.mu is held.
func (s *pane) fit() {
	if c := s.sizer(); c != nil {
		s.resizeLocked(c.asked[0], c.asked[1], c.asked[2], c.asked[3])
	}
}

// resizeLocked resizes the pane's terminal and program; s.mu is held.
func (s *pane) resizeLocked(cols, rows, cellW, cellH int) {
	if cols <= 0 || rows <= 0 {
		return
	}
	if s.closed || s.term == nil {
		return
	}
	if cellW > 0 && cellH > 0 && (cellW != s.cellW || cellH != s.cellH) {
		// The cells' size in pixels: what the program asking the size in
		// pixels gets, and what the client's mouse reports in pixels count
		// in.
		s.cellW, s.cellH = cellW, cellH
		s.term.ResizePixels(s.info.Cols, s.info.Rows, cellW, cellH)
		if s.proc != nil {
			s.proc.Resize(s.info.Cols, s.info.Rows, cellW, cellH)
		}
	}
	if cols == s.info.Cols && rows == s.info.Rows {
		return
	}
	// The clients show what the screen holds at its old size, which
	// their terminals then take the new size with, as this one does.
	s.frame()
	s.info.Cols, s.info.Rows = cols, rows
	s.term.Resize(cols, rows)
	if s.proc != nil {
		s.proc.Resize(cols, rows, s.cellW, s.cellH)
	}
	// Where this terminal took the size, which the clients' take there
	// too (proto.FrameResized), then what it shows at it.
	for c := range s.clients {
		c.send(proto.FrameResized, proto.ResizePayload(cols, rows))
	}
	s.frame()
}

// clear clears the session's terminal as a client's user asked
// (proto.FrameClear): proto.ClearScreen, the scrollback and the screen
// above the cursor's line, which moves to the top with the shell's prompt,
// but for a full-screen program's screen, which it leaves alone; or
// proto.ClearScrollback. The clients show it with the next frame.
func (s *pane) clear(what byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.term == nil {
		return
	}
	switch what {
	case proto.ClearScreen:
		if !s.term.ClearScreen() {
			return
		}
		if s.proc != nil {
			s.proc.ClearScreen()
		}
	case proto.ClearScrollback:
		s.term.ClearScrollback()
	default:
		return
	}
	s.dirty = true
	s.frameSoon()
}

// frameDelay is how long frames wait after output, for more of it: a
// program's redraw comes in pieces.
const frameDelay = 4 * time.Millisecond

// frameSoon sends the clients a frame shortly; s.mu is held.
func (s *pane) frameSoon() {
	if s.framing || len(s.clients) == 0 {
		return
	}
	s.framing = true
	time.AfterFunc(frameDelay, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.framing = false
		s.frame()
	})
}

// frame sends each client what brings its terminal to what this one
// shows, and asks for another frame when a synchronized update holds this
// one back; s.mu is held.
func (s *pane) frame() {
	due := false
	for c := range s.clients {
		f, later := c.mirror.Frame()
		if len(f) > 0 {
			c.send(proto.FrameOutput, f)
		}
		due = due || later
	}
	if due && !s.framing {
		s.framing = true
		time.AfterFunc(50*time.Millisecond, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.framing = false
			s.frame()
		})
	}
}

// noExitMarkGrace is how long a shell that does not emit OSC 133;D (such as
// cmd.exe) must have been running before an empty foreground is treated as a
// settled local prompt for live reconnect, avoiding killing a freshly-starting
// command or shell.
const noExitMarkGrace = time.Second

// resolvedCommandLocked returns the command the pane runs on restart or
// reconnect: its workspace's current default command when it follows it, else
// its own recorded startup command, else nil. projectCmd is the pane's
// session's current workspace default command. s.mu is held.
func (s *pane) resolvedCommandLocked(projectCmd string) []string {
	if s.projectCmd {
		if projectCmd != "" {
			return []string{projectCmd}
		}
		return nil
	}
	if len(s.info.Command) > 0 {
		return slices.Clone(s.info.Command)
	}
	return nil
}

// canReconnectLocked reports whether the pane is at a local shell prompt with
// no foreground program, after its startup/project command exited, so it can
// be reconnected in-place. projectCmd is the session's current workspace
// default command; s.mu is held.
func (s *pane) canReconnectLocked(projectCmd string, now time.Time) bool {
	if s.closed || s.term == nil || s.proc == nil || s.info.Status != proto.Idle {
		return false
	}
	if len(s.resolvedCommandLocked(projectCmd)) == 0 {
		return false
	}
	if s.info.Process != "" || s.info.Runtime != "" || s.fgActive {
		return false
	}
	if s.marksExit {
		return !s.awaiting && s.info.CommandExit != nil
	}
	if s.isWSL || !s.ranCommand {
		return false
	}
	return s.startedAt.IsZero() || now.Sub(s.startedAt) >= noExitMarkGrace
}

// exited ends the session as its shell exits: a shell the user exited
// closes it, as a terminal's tab closes; one that failed stays, with its
// output, until the user closes or restarts it.
func (s *pane) exited(proc *ptyProc) {
	s.mu.Lock()
	if s.closed || s.proc != proc {
		s.mu.Unlock()
		return
	}
	code := proc.code
	s.proc = nil
	s.info.ExitCode = code
	s.info.Process, s.info.Runtime, s.info.PID = "", "", 0
	s.fgPGID, s.fgActive = 0, false
	s.reconnectReady = false
	if code == 0 {
		s.mu.Unlock()
		s.d.removePane(s.info.ID)
		return
	}
	msg := fmt.Sprintf("\r\n\x1b[0;2m[Process exited with code %d]\x1b[0m", code)
	s.term.Feed([]byte(msg))
	s.frame()
	s.setStatus(proto.Exited)
	s.mu.Unlock()
	s.d.changed()
}

// restart re-runs the pane's command in-place. An exited pane starts again in
// the same terminal (plain shell when no command resolves). A running shell
// with a startup/project command reconnects only when it is safely at a local
// prompt with no foreground program and its startup command has finished.
func (s *pane) restart() error {
	s.respawnMu.Lock()
	defer s.respawnMu.Unlock()

	var projectCmd string
	if s.d != nil {
		projectCmd = s.d.projectCommand(s.sid)
	}

	s.mu.Lock()
	if s.closed || s.term == nil {
		s.mu.Unlock()
		return fmt.Errorf("session %s is closed", s.info.ID)
	}
	id := s.info.ID
	proc := s.proc
	command := s.resolvedCommandLocked(projectCmd)

	if proc == nil {
		s.mu.Unlock()
		banner := "[Restarted]"
		if len(command) > 0 {
			banner = "[Restarted: " + formatCommand(command) + "]"
		}
		return s.respawnLocked(command, false, banner)
	}

	// Live reconnect from a local fallback prompt.
	if len(command) == 0 {
		s.mu.Unlock()
		return fmt.Errorf("session %s has no command to reconnect", id)
	}
	if s.info.Status != proto.Idle {
		s.mu.Unlock()
		return fmt.Errorf("session %s is not running", id)
	}
	if s.info.Process != "" || s.info.Runtime != "" || s.fgActive {
		name := s.info.Process
		if name == "" {
			name = "foreground process"
		}
		s.mu.Unlock()
		return fmt.Errorf("session %s is running %s", id, name)
	}
	if pg := proc.Foreground(); pg != 0 && pg != s.shellPID {
		name := procName(pg)
		if name == "" {
			name = fmt.Sprintf("foreground process %d", pg)
		}
		s.mu.Unlock()
		return fmt.Errorf("session %s is running %s", id, name)
	}
	now := time.Now()
	if s.marksExit {
		if s.awaiting {
			s.mu.Unlock()
			return fmt.Errorf("session %s is still running its startup command", id)
		}
		if s.info.CommandExit == nil {
			s.mu.Unlock()
			return fmt.Errorf("session %s has no exited startup command to reconnect", id)
		}
	} else {
		if s.isWSL {
			s.mu.Unlock()
			return fmt.Errorf("session %s: WSL does not report when its command exits; open a new tab to reconnect", id)
		}
		if !s.startedAt.IsZero() && now.Sub(s.startedAt) < noExitMarkGrace {
			s.mu.Unlock()
			return fmt.Errorf("session %s is still starting its command", id)
		}
		if !s.ranCommand {
			s.mu.Unlock()
			return fmt.Errorf("session %s has no exited startup command to reconnect", id)
		}
	}
	s.mu.Unlock()

	return s.respawnLocked(command, false, "[Reconnecting: "+formatCommand(command)+"]")
}

// closeProc hangs up proc and kills it if it does not exit within 2 seconds.
func closeProc(proc *ptyProc) {
	if proc == nil {
		return
	}
	proc.Close()
	go func() {
		select {
		case <-proc.exited:
		case <-time.After(2 * time.Second):
			proc.Kill()
		}
	}()
}

// close hangs up the shell and frees the session.
func (s *pane) close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	close(s.changed) // wakes those waiting on it
	s.changed = make(chan struct{})
	proc := s.proc
	clients := s.clients
	s.clients = map[*attachment]struct{}{}
	s.mu.Unlock()
	for c := range clients {
		c.send(proto.FrameClosed, nil)
		c.finish()
	}
	closeProc(proc)
	if s.term != nil {
		s.term.Close()
	}
}

// attach registers a client, returning the first frame of its mirror,
// which starts its terminal over from what the session shows; frames
// follow output.
func (s *pane) attach(c *attachment) (first []byte, cols, rows int, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.term == nil {
		return nil, 0, 0, false
	}
	m, err := s.term.NewMirror()
	if err != nil {
		return nil, 0, 0, false
	}
	c.mirror = m
	first, _ = m.Frame()
	s.clients[c] = struct{}{}
	return first, s.info.Cols, s.info.Rows, true
}

func (s *pane) detach(c *attachment) {
	s.mu.Lock()
	if _, ok := s.clients[c]; ok {
		delete(s.clients, c)
		c.mirror.Close()
	}
	if s.claimer == c {
		s.claimer = nil
	}
	// The client left, the user's of those left takes the pane, as one
	// left would show it cut off at the gone one's.
	s.fit()
	s.mu.Unlock()
}

// history returns what to save of the session, when it changed: its
// scrollback and screen down to the cursor (terminal.History), which a
// restore shows above the new shell.
func (s *pane) history(force bool) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.term == nil || !s.dirty && !force {
		return nil
	}
	s.dirty = false
	return s.term.History()
}

// attachment is a client attached to a session: its frames go out in
// order through a queue, so that a slow client never holds the session.
type attachment struct {
	conn   net.Conn
	mirror *terminal.Mirror // what its terminal shows of the session's
	// asked is the size its terminal fits (pane.ask), askedAt and claimed
	// when it asked it and the user last claimed the pane in it
	// (pane.stamp); pane.mu guards them.
	asked            [4]int
	askedAt, claimed uint64
	out              chan []byte
	once             sync.Once
	done             chan struct{}
}

func newAttachment(conn net.Conn) *attachment {
	return &attachment{conn: conn, out: make(chan []byte, 8192), done: make(chan struct{})}
}

func (a *attachment) send(kind byte, payload []byte) {
	f := proto.AppendFrames(proto.GetFrame(5+len(payload)), kind, payload)
	select {
	case a.out <- f:
	case <-a.done:
		proto.PutFrame(f)
	default:
		// Too far behind: drop it, and it attaches again, from a first
		// frame.
		proto.PutFrame(f)
		a.finish()
	}
}

// finish ends the attachment: the writer flushes what is queued, as a
// closing frame, then closes the connection.
func (a *attachment) finish() {
	a.once.Do(func() { close(a.done) })
}

// write sends the queued frames until the client goes.
func (a *attachment) write() {
	defer a.conn.Close()
	for {
		select {
		case f := <-a.out:
			if _, err := a.conn.Write(f); err != nil {
				a.finish()
				return
			}
			proto.PutFrame(f)
		case <-a.done:
			a.conn.SetWriteDeadline(time.Now().Add(time.Second))
			for {
				select {
				case f := <-a.out:
					if _, err := a.conn.Write(f); err != nil {
						return
					}
					proto.PutFrame(f)
				default:
					return
				}
			}
		}
	}
}
