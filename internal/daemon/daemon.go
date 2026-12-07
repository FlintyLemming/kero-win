// Package daemon is the session engine, which owns every session's
// pseudo-terminal. It was kerod, a process of its own that outlived the
// app; it now runs inside the app (Start), which speaks to it as it spoke
// to kerod, over connections in memory (Daemon.Dial). The sessions end as
// the app quits, and start again where they were as it opens (restore).
package daemon

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/plugins/terminal"

	"kero/internal/build"
	"kero/internal/proto"
	"kero/internal/settings"
	"kero/internal/shell"
)

// Daemon is the engine's state.
type Daemon struct {
	dir     string
	started time.Time
	log     *log.Logger
	// lock is Kero's directory's while the engine runs (takeLock), logf
	// the log's file, and marker the file that tells of a run that never
	// closed.
	lock, logf *os.File
	marker     string

	mu       sync.Mutex
	projects []proto.Project
	sessions []*session
	// unrestored are the last run's sessions none of whose panes
	// started again, as when the terminal's library was missing: saved
	// as they were, for the next start to try again, rather than lost.
	unrestored []savedSession
	panes      map[string]*pane
	subs       map[*controlConn]struct{} // the app's, which follow the state

	// theme is the colors of the client that last told them, which the
	// panes answer programs' questions about the colors with.
	theme    atomic.Pointer[terminal.Theme]
	git      *gitFollow
	changeCh chan struct{}
	saveCh   chan struct{}
	quit     chan struct{}
	quitOnce sync.Once
	// saveMu orders the saves, so that an earlier state never lands over
	// a later one; closed, under it, once Close saved the last.
	saveMu    sync.Mutex
	closed    bool
	closeOnce sync.Once

	// baseEnv, when non-nil (in tests), overrides the base OS environment
	// fetcher used by Daemon.environment.
	baseEnv func() ([]string, error)
}

// ErrRunning is Start's error while another engine has Kero's directory:
// another Kero's, or the kerod of an earlier Kero that did not stop.
var ErrRunning = errors.New("another Kero runs the sessions")

// lockWait is how long Start waits for another engine to let go of Kero's
// directory, as that of the Kero an update replaces does as it quits.
var lockWait = 5 * time.Second

// Start starts the engine in this process: it takes Kero's directory,
// which one engine at a time has, and starts the sessions of the last
// run again, as Settings says (restore). Close ends it.
func Start() (*Daemon, error) {
	dir := proto.Dir()
	if err := os.MkdirAll(filepath.Join(dir, "sessions"), 0o700); err != nil {
		return nil, err
	}
	// The kerod of an earlier Kero took the same lock.
	lock, err := takeLock(filepath.Join(dir, "kerod.lock"))
	if err != nil {
		return nil, err
	}
	logf, err := os.OpenFile(filepath.Join(dir, "kero.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		lock.Close()
		return nil, err
	}
	if st, _ := logf.Stat(); st != nil && st.Size() > 4<<20 {
		logf.Truncate(0)
	}
	lg := log.New(logf, "", log.LstdFlags|log.Lmicroseconds)

	d := &Daemon{
		dir: dir, started: time.Now(), log: lg, lock: lock, logf: logf,
		marker:   filepath.Join(dir, "kero.running"),
		subs:     map[*controlConn]struct{}{},
		panes:    map[string]*pane{},
		changeCh: make(chan struct{}, 1),
		saveCh:   make(chan struct{}, 1),
		quit:     make(chan struct{}),
	}
	d.git = newGitFollow(d)
	lg.Print("--- run ---")
	// The marker stays while the engine runs, and after a run that never
	// closed, as when the app crashed. Only the engine holding the lock
	// reads or changes it.
	if _, err := os.Stat(d.marker); err == nil {
		lg.Print("the previous run did not close")
	} else if !os.IsNotExist(err) {
		lg.Printf("reading the run marker: %v", err)
	}
	if err := os.WriteFile(d.marker, nil, 0o600); err != nil {
		lg.Printf("recording the run: %v", err)
	}
	lg.Printf("Kero %s started (protocol %d, pid %d)", build.Version(), proto.Version, os.Getpid())
	d.writeZshenv()
	d.restore()

	go d.broadcastLoop()
	go d.saveLoop()
	go d.tickLoop()
	go d.git.loop()
	return d, nil
}

// takeLock takes the lock of Kero's directory, waiting a while for
// another engine to let go of it.
func takeLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for deadline := time.Now().Add(lockWait); lockFile(f) != nil; {
		if time.Now().After(deadline) {
			f.Close()
			return nil, ErrRunning
		}
		time.Sleep(50 * time.Millisecond)
	}
	return f, nil
}

// Close ends the engine, as the app quits: it saves the sessions, which
// the next run starts again, and lets go of Kero's directory. Their
// programs end with the app.
func (d *Daemon) Close() {
	d.closeOnce.Do(func() {
		d.stop()
		d.saveHistories(true)
		d.saveState()
		d.saveMu.Lock()
		// What changes from now on, as the programs end with the app, is
		// not what the next run starts again.
		d.closed = true
		d.saveMu.Unlock()
		if err := os.Remove(d.marker); err != nil && !os.IsNotExist(err) {
			d.log.Printf("clearing the run marker: %v", err)
		}
		d.log.Print("closed")
		d.lock.Close()
		d.logf.Close()
	})
}

// Dial opens a connection to the engine (client.Dialer), in memory, which
// it serves as kerod served those of its socket.
func (d *Daemon) Dial() (net.Conn, error) {
	select {
	case <-d.quit:
		return nil, net.ErrClosed
	default:
	}
	here, there := pipe()
	go d.serve(there)
	return here, nil
}

func (d *Daemon) stop() { d.quitOnce.Do(func() { close(d.quit) }) }

// writeZshenv writes Kero's .zshenv, which marks zsh's prompts (zshDir).
func (d *Daemon) writeZshenv() {
	if dir := d.zshDir(); dir != "" {
		if err := writeZshenv(dir); err != nil {
			d.log.Printf("writing zsh's startup file: %v", err)
		}
	}
}

// changed asks for the state to go to the subscribers, and to disk.
func (d *Daemon) changed() {
	select {
	case d.changeCh <- struct{}{}:
	default:
	}
	d.save()
}

// save asks for the state to go to disk.
func (d *Daemon) save() {
	select {
	case d.saveCh <- struct{}{}:
	default:
	}
}

// notice passes a program's desktop notification on to the app.
func (d *Daemon) notice(n proto.Notice) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.broadcastLocked(proto.Message{Event: "notice", Notice: &n})
}

// broadcastLocked sends m to the apps; d.mu is held.
func (d *Daemon) broadcastLocked(m proto.Message) {
	for c := range d.subs {
		c.event(m)
	}
}

func (d *Daemon) broadcastLoop() {
	for {
		select {
		case <-d.changeCh:
		case <-d.quit:
			return
		}
		// Coalesce a burst of changes into one message.
		time.Sleep(25 * time.Millisecond)
		select {
		case <-d.changeCh:
		default:
		}
		// The state is taken under the lock it goes out under, so that
		// the states a connection gets are in order.
		d.mu.Lock()
		st := d.stateLocked()
		d.broadcastLocked(proto.Message{Event: "state", State: &st})
		d.mu.Unlock()
	}
}

func (d *Daemon) tickLoop() {
	t := time.NewTicker(400 * time.Millisecond)
	defer t.Stop()
	for {
		var now time.Time
		select {
		case now = <-t.C:
		case <-d.quit:
			return
		}
		d.mu.Lock()
		panes := make([]*pane, 0, len(d.panes))
		for _, p := range d.panes {
			panes = append(panes, p)
		}
		d.mu.Unlock()
		changed := false
		for _, s := range panes {
			if s.tick(now) {
				changed = true
			}
		}
		if changed {
			d.changed()
		}
	}
}

func newID() string {
	const alphabet = "abcdefghijkmnpqrstuvwxyz23456789"
	var b [7]byte
	rand.Read(b[:])
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b[:])
}

// projectFor returns the project a new session goes in: the one named, or
// the one whose directory holds dir, or a new one for dir's repository.
// d.mu is held.
func (d *Daemon) projectFor(ref, dir string) string {
	if ref != "" {
		for _, p := range d.projects {
			if p.ID == ref || strings.EqualFold(p.Name, ref) {
				return p.ID
			}
		}
		p := proto.Project{ID: newID(), Name: ref, Dir: dir}
		d.projects = append(d.projects, p)
		return p.ID
	}
	if dir == "" {
		if len(d.projects) > 0 {
			return d.projects[0].ID
		}
		dir = proto.Home()
	}
	best, bestLen := "", -1
	for _, p := range d.projects {
		if p.Dir != "" && proto.Within(dir, p.Dir) && len(p.Dir) > bestLen {
			best, bestLen = p.ID, len(p.Dir)
		}
	}
	if best != "" {
		return best
	}
	root := repoRoot(dir)
	name := filepath.Base(root)
	if root == proto.Home() {
		name = "Home"
	}
	p := proto.Project{ID: newID(), Name: name, Dir: root}
	d.projects = append(d.projects, p)
	return p.ID
}

// repoRoot returns the root of the git repository holding dir, or dir. A
// linked worktree's is its repository's main checkout, wherever it lies.
func repoRoot(dir string) string {
	for d := dir; ; {
		if fi, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			if !fi.IsDir() {
				if main := worktreeMain(d); main != "" {
					return main
				}
			}
			return d
		}
		parent := filepath.Dir(d)
		if parent == d || d == proto.Home() {
			return dir
		}
		d = parent
	}
}

// worktreeMain returns the main checkout of the linked worktree at dir,
// whose .git is a file, or "" when it is none: a submodule's, or a bare
// repository's worktree. The file names the worktree's git directory, and
// that directory's commondir file the repository's.
func worktreeMain(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		return ""
	}
	gitdir, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir:")
	if !ok {
		return ""
	}
	gitdir = gitPath(dir, strings.TrimSpace(gitdir))
	b, err = os.ReadFile(filepath.Join(gitdir, "commondir"))
	if err != nil {
		return ""
	}
	common := gitPath(gitdir, strings.TrimSpace(string(b)))
	if filepath.Base(common) != ".git" {
		return ""
	}
	if fi, err := os.Stat(common); err != nil || !fi.IsDir() {
		return ""
	}
	return filepath.Dir(common)
}

// gitPath returns a path as git writes it, against dir when relative.
func gitPath(dir, path string) string {
	path = filepath.FromSlash(path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return filepath.Clean(path)
}

// environment returns the environment of a session's shell.
// ghosttyVersion is the version of Ghostty the terminal emulator, the
// terminal plugin's libghostty-vt, is built from (its build.zig.zon).
const ghosttyVersion = "1.3.2-dev"

func resolveBaseEnvironment(fetch func() ([]string, error)) []string {
	if fetch != nil {
		if env, err := fetch(); err == nil && len(env) > 0 {
			return env
		}
	}
	return os.Environ()
}

func stripEnvKey(k string) bool {
	if runtime.GOOS == "windows" {
		k = strings.ToUpper(k)
	}
	switch k {
	case "TERM_PROGRAM", "TERM_PROGRAM_VERSION", "TERM_SESSION_ID",
		"ITERM_SESSION_ID", "WINDOWID", "KITTY_WINDOW_ID", "LC_TERMINAL", "LC_TERMINAL_VERSION",
		"WT_SESSION", "WT_PROFILE_ID",
		"KERO_SOCKET", "KERO_SESSION", "KERO_PANE", "KERO_HOST", "KERO_ZDOTDIR",
		"INVOCATION_ID", "MYGO_GHOSTTY_VT", "TMUX", "TMUX_PANE", "XPC_SERVICE_NAME":
		return true
	}
	return strings.HasPrefix(k, "GHOSTTY_") || strings.HasPrefix(k, "VSCODE_") || strings.HasPrefix(k, "__CF")
}

func (d *Daemon) environment(sid, pid, shell string, extra []string) []string {
	var base []string
	if d != nil && d.baseEnv != nil {
		base = resolveBaseEnvironment(d.baseEnv)
	} else {
		base = baseEnvironment()
	}
	sameKey := func(a, b string) bool {
		return a == b || runtime.GOOS == "windows" && strings.EqualFold(a, b)
	}
	env := make([]string, 0, len(base)+8)
	set := func(kv string) {
		if strings.IndexByte(kv, 0) >= 0 {
			return
		}
		k, _, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			return
		}
		for i, e := range env {
			// Windows' names are of any case: its PATH is "Path".
			if ek, _, _ := strings.Cut(e, "="); sameKey(ek, k) {
				env[i] = kv
				return
			}
		}
		env = append(env, kv)
	}
	getenv := func(key string) string {
		for _, e := range env {
			if ek, ev, ok := strings.Cut(e, "="); ok && sameKey(ek, key) {
				return ev
			}
		}
		return ""
	}
	for _, kv := range base {
		if strings.IndexByte(kv, 0) >= 0 {
			continue
		}
		k, _, ok := strings.Cut(kv, "=")
		if !ok || k == "" || stripEnvKey(k) {
			continue
		}
		set(kv)
	}
	set("TERM=xterm-256color")
	set("COLORTERM=truecolor")
	// kero's emulator is Ghostty's: programs that know Ghostty, for their
	// notifications and keyboard, take it for one.
	// LC_TERMINAL names kero, as iTerm2 names itself there.
	set("TERM_PROGRAM=ghostty")
	set("TERM_PROGRAM_VERSION=" + ghosttyVersion)
	set("LC_TERMINAL=kero")
	set(fmt.Sprintf("LC_TERMINAL_VERSION=%d", proto.Version))
	// The shell the pane runs, not the one whoever started Kero had. On
	// Windows, only a POSIX shell's: programs there take $SHELL for one.
	if runtime.GOOS != "windows" || posixShell(shellName(shell)) {
		set("SHELL=" + shell)
	}
	if getenv("LANG") == "" && getenv("LC_ALL") == "" && getenv("LC_CTYPE") == "" {
		set("LANG=en_US.UTF-8")
	}
	if getenv("PATH") == "" && runtime.GOOS != "windows" {
		set("PATH=/usr/bin:/bin:/usr/sbin:/sbin")
	}
	for _, kv := range settings.Load().Env {
		set(kv)
	}
	for _, kv := range extra {
		set(kv)
	}
	return env
}

// userShell returns the shell of new panes: the one Settings names, else
// the user's login shell.
func userShell() string {
	if sh := settings.Load().Shell; sh != "" {
		if st, err := os.Stat(expandHome(sh)); err == nil && !st.IsDir() {
			return expandHome(sh)
		}
		// A name on PATH, as "pwsh" or "bash" on Windows.
		if !strings.ContainsAny(sh, `/\`) {
			if p, ok := lookPathFresh(sh); ok {
				return p
			}
			if p, err := exec.LookPath(sh); err == nil {
				return p
			}
		}
	}
	return shell.Login()
}

func expandHome(p string) string {
	if p == "~" {
		return proto.Home()
	}
	if strings.HasPrefix(p, "~/") || runtime.GOOS == "windows" && strings.HasPrefix(p, `~\`) {
		return filepath.Join(proto.Home(), p[2:])
	}
	return p
}

// controlConn is a client's control connection.
type controlConn struct {
	conn net.Conn
	wmu  sync.Mutex
	enc  *json.Encoder
	out  chan proto.Message
	done chan struct{}
}

func (c *controlConn) write(m proto.Message) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := c.enc.Encode(m); err != nil {
		c.conn.Close()
	}
}

// event queues an event for a subscriber, dropping it when it is far
// behind: the next state replaces it anyway.
func (c *controlConn) event(m proto.Message) {
	select {
	case c.out <- m:
	default:
	}
}

// serve serves a connection of the app's (Dial).
func (d *Daemon) serve(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReaderSize(conn, 64<<10)
	conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	line, err := proto.ReadLine(r, 64<<10)
	if err != nil {
		return
	}
	conn.SetReadDeadline(time.Time{})
	d.serveHello(conn, r, line)
}

// serveHello serves a connection, after its Hello, line, which r reads
// on from.
func (d *Daemon) serveHello(conn net.Conn, r *bufio.Reader, line []byte) {
	defer conn.Close()

	var hello proto.Hello
	if err := json.Unmarshal(line, &hello); err != nil {
		return
	}
	welcome := proto.Welcome{Version: proto.Version, PID: os.Getpid(), Started: d.started.UnixMilli()}
	if hello.Version != proto.Version {
		welcome.Error = fmt.Sprintf("kerod speaks protocol %d, the client %d", proto.Version, hello.Version)
		json.NewEncoder(conn).Encode(welcome)
		return
	}
	switch hello.Kind {
	case "attach":
		d.serveAttach(conn, r, hello, welcome)
	default:
		json.NewEncoder(conn).Encode(welcome)
		d.serveControl(conn, r)
	}
}

func (d *Daemon) serveAttach(conn net.Conn, r *bufio.Reader, hello proto.Hello, welcome proto.Welcome) {
	s := d.findPane(hello.Session)
	if s == nil {
		welcome.Error = "no session " + hello.Session
		json.NewEncoder(conn).Encode(welcome)
		return
	}
	a := newAttachment(conn)
	first, cols, rows, ok := s.attach(a)
	if !ok {
		welcome.Error = "session closed"
		json.NewEncoder(conn).Encode(welcome)
		return
	}
	defer s.detach(a)
	defer a.finish()
	welcome.Cols, welcome.Rows = cols, rows
	if err := json.NewEncoder(conn).Encode(welcome); err != nil {
		return
	}
	if _, err := conn.Write(proto.AppendFrames(nil, proto.FrameOutput, first)); err != nil {
		return
	}
	go a.write()
	for {
		kind, payload, err := proto.ReadFrame(r)
		if err != nil {
			return
		}
		switch kind {
		case proto.FrameInput:
			if typed(payload) {
				s.claim(a)
			}
			s.input(payload)
		case proto.FrameResize:
			if c, rr, cw, ch, ok := proto.ParseResizePixels(payload); ok {
				s.ask(a, c, rr, cw, ch)
			}
		case proto.FrameClaim:
			s.claim(a)
		case proto.FrameTheme:
			if th, ok := proto.ParseTheme(payload); ok {
				d.useTheme(th)
			}
		case proto.FrameClear:
			if len(payload) == 1 {
				s.clear(payload[0])
			}
		}
	}
}

// typed reports whether input a client sends is the user's, typed or
// pasted or a mouse report, and not one of the focus reports (mode 1004)
// its terminal sends as its pane gains or loses the keyboard, which an
// app moves without the user, as when the session it showed closed.
func typed(input []byte) bool {
	s := string(input)
	return s != "\x1b[I" && s != "\x1b[O"
}

func (d *Daemon) serveControl(conn net.Conn, r *bufio.Reader) {
	c := &controlConn{conn: conn, enc: json.NewEncoder(conn), out: make(chan proto.Message, 64), done: make(chan struct{})}
	defer close(c.done)
	defer func() {
		d.mu.Lock()
		delete(d.subs, c)
		d.mu.Unlock()
	}()
	go func() {
		for {
			select {
			case m := <-c.out:
				c.write(m)
			case <-c.done:
				return
			}
		}
	}()
	for {
		line, err := proto.ReadLine(r, proto.MaxLine)
		if err != nil {
			return
		}
		var req struct {
			ID     int64           `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if json.Unmarshal(line, &req) != nil {
			continue
		}
		go func() {
			res, err := d.call(c, req.Method, req.Params)
			m := proto.Message{ID: req.ID, Result: res}
			if err != nil {
				m.Error = err.Error()
			}
			c.write(m)
		}()
	}
}
