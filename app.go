package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"kero/internal/client"
	"kero/internal/proto"
	"kero/internal/settings"

	"kero/locales"
)

// connState is how the app stands with the session engine.
type connState int

const (
	connConnecting connState = iota
	connReady
	connFailed
)

// prefs are what the app remembers between runs; the sessions themselves
// are the session engine's.
type prefs struct {
	Selected      string          `json:"selected,omitempty"`
	SidebarWidth  float32         `json:"sidebarWidth,omitempty"`
	SidebarHidden bool            `json:"sidebarHidden,omitempty"`
	Collapsed     map[string]bool `json:"collapsed,omitempty"`
	// Expanded are the split sessions whose panes the sidebar lists under
	// their rows, by id.
	Expanded map[string]bool `json:"expanded,omitempty"`
	FontSize float32         `json:"fontSize,omitempty"`
	// Side is the tab the right sidebar shows, "" while it is hidden, and
	// SideTab the one it shows again; RightWidth is its width, and
	// SideWidth the width of the card beside the panes that opens a file
	// of it: the diffs of Changes, a file's text of Files.
	Side       string  `json:"side,omitempty"`
	SideTab    string  `json:"sideTab,omitempty"`
	RightWidth float32 `json:"rightWidth,omitempty"`
	SideWidth  float32 `json:"sideWidth,omitempty"`
	// QuickSession is the session the quick terminal shows (quick.go).
	QuickSession string `json:"quickSession,omitempty"`
}

const (
	defaultSidebar = 268
	minSidebar     = 200
	maxSidebar     = 440
	defaultFont    = 13
	maxTerms       = 12 // terminals kept attached, most recently shown
)

// termEntry is a session's terminal in the app: attached to kerod, which
// streams the session to it.
type termEntry struct {
	term    *terminal.Terminal
	stream  *client.Stream
	err     string
	started time.Time
}

// App is the app's state. It lives on the main thread: other goroutines
// change it through Window.Update.
type App struct {
	// win is the main window, and winOpen whether it is open: closed, it
	// still takes the updates of Window.Update, which run without it.
	win     *mygo.Window
	winOpen bool
	tray    *mygo.Tray // the icon in the menu bar or notification area, while it shows
	awake   awakeHold  // keeps the computer from sleeping, as Keep computer awake asks

	testWin    windowControlTarget // test double for main window controls when win is nil
	testSetWin windowControlTarget // test double for settings window controls when setWin is nil

	// host is the session engine, which holds the sessions, and st is
	// what it holds.
	host   *host
	st     proto.State
	loaded bool // a state came

	prefs      prefs
	set        settings.Settings // the user's settings: Settings' controls edit it
	applied    settings.Settings // set, as last applied and saved
	setWin     *mygo.Window      // the Settings window, while open
	ss         settingsState
	selected   string
	terms      map[string]*termEntry
	lru        []string
	refs       map[string]*ui.Handle // panes' terminals, and splits, by id
	focus      map[string]string     // the pane the user is in, by session
	layoutDrag struct {              // the split whose divider is dragged
		session, split string
		ratio          float64 // where the pointer puts it, past its bounds
	}

	active   bool
	focused  bool
	statuses map[string]proto.Status // as last seen, for notifications

	renaming        string
	renamingProject string
	renameBuf       string
	projMove        projectMove       // the project dragged in the sidebar
	selectedProject string            // active project's group key when TopTabs is enabled
	projectSession  map[string]string // last selected session id by project group key
	tabScroll       ui.ScrollState    // horizontal scroll state for the top session tabs
	tabMove         tabMove           // the session tab dragged horizontally
	tabMiddleClose  string            // session id pending middle-click close check
	revealTab       string            // session id whose tab should scroll into view

	renameFrames int
	chrome       chrome // where the sidebar's animation puts things

	pal          paletteState
	find         findState
	confirm      *confirmation
	wtAsk        *worktreeAsk
	cmdAsk       *projectCommandAsk
	wsAsk        *workspaceAsk
	sideDrag     float32 // the width as a drag of the sidebar's edge began
	pendingToast string
	// later are actions that change what the view is building, run once
	// it is built.
	later []func()

	// Focus follows the mouse: the pane the pointer went into, and where
	// the pointer was last over a pane, in the window.
	hoverPane string
	hoverAt   [2]float32

	// Panes dragged: the zone last under the pointer, the pane whose
	// drop preview shows and since when, and the panes just moved, which
	// spring in.
	lastZone     dropZone
	previewKey   string
	previewSince time.Time
	previewShown bool
	arrived      map[string]bool
	copyText     string
	peek         peek      // the image a path Command hovers shows
	side         sideState // the side panel, beside a session's panes
	quick        quickTerm // the terminal the global shortcut drops down
}

// confirmation is a question the app asks before something it cannot undo.
type confirmation struct {
	open    bool
	title   string
	detail  string
	action  string
	destroy bool
	run     func()
	// alt is a second answer besides action and Cancel, which runs
	// altRun; altDestroy marks it as one that destroys.
	alt        string
	altRun     func()
	altDestroy bool
}

func newApp() *App {
	a := &App{terms: map[string]*termEntry{}, statuses: map[string]proto.Status{}, active: true, focused: true,
		refs: map[string]*ui.Handle{}, focus: map[string]string{}, arrived: map[string]bool{}, projectSession: map[string]string{}}
	a.loadPrefs()
	a.loadBackup()
	a.set = settings.Load()
	a.ss.problems = settings.Problems()
	a.applied = a.set.Clone()
	a.selected = a.prefs.Selected
	a.host = &host{conn: connConnecting}
	return a
}

func prefsPath() string { return filepath.Join(proto.Dir(), "app.json") }

func (a *App) loadPrefs() {
	if b, err := os.ReadFile(prefsPath()); err == nil {
		json.Unmarshal(b, &a.prefs)
	}
	if a.prefs.SidebarWidth == 0 {
		a.prefs.SidebarWidth = defaultSidebar
	}
	a.prefs.SidebarWidth = min(max(a.prefs.SidebarWidth, minSidebar), maxSidebar)
	if a.prefs.RightWidth != 0 {
		a.prefs.RightWidth = min(max(a.prefs.RightWidth, minSidebar), maxSidebar)
	}
	if a.prefs.FontSize == 0 {
		a.prefs.FontSize = defaultFont
	}
	if a.prefs.Collapsed == nil {
		a.prefs.Collapsed = map[string]bool{}
	}
}

func (a *App) savePrefs() {
	a.prefs.Selected = a.selected
	b, err := json.MarshalIndent(a.prefs, "", "  ")
	if err != nil {
		return
	}
	os.MkdirAll(proto.Dir(), 0o700)
	tmp := prefsPath() + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		os.Rename(tmp, prefsPath())
	}
}

// update runs fn on the main thread, and draws.
func (a *App) update(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
	}
}

func (a *App) event(cl *client.Client, m proto.Message) {
	if a.local().cl != cl {
		return
	}
	switch m.Event {
	case "state":
		if m.State != nil {
			a.setState(*m.State)
		}
	case "notice":
		// A program's own notification, as a terminal shows it: not
		// while the user looks at its session.
		n := m.Notice
		s := a.session(n.Session)
		if s == nil || a.watching(n.Session) {
			return
		}
		title := n.Title
		if title == "" {
			title = s.DisplayName(a.set.SessionName)
		}
		a.showNotification(n.Session, title, n.Body)
	}
}

// setState takes kerod's state.
func (a *App) setState(st proto.State) {
	first := !a.loaded
	a.local().loaded = true
	// A divider dragged keeps the ratios it set, which the daemon hears of
	// only once it is let go.
	var dragged *proto.Layout
	if s := a.session(a.layoutDrag.session); s != nil {
		dragged = s.Layout
	}
	a.st.Projects, a.st.Sessions = st.Projects, st.Sessions
	a.loaded = true
	if s := a.session(a.layoutDrag.session); s != nil && s.Layout.SameShape(dragged) {
		s.Layout = dragged
	}
	// Terminals of panes gone go too.
	live := map[string]bool{}
	for _, s := range a.st.Sessions {
		for _, p := range s.Panes {
			live[p.ID] = true
		}
	}
	for id := range a.terms {
		if !live[id] {
			a.dropTerm(id)
		}
	}
	a.quickChanged()
	if a.session(a.selected) == nil {
		a.reselect()
	} else if first {
		a.selectSession(a.selected)
	}
	a.notify(first)
	a.updateTitle()
}

// showNotification shows a notification about a session, which a click
// on it selects.
func (a *App) showNotification(id, title, body string) {
	if !mygo.NotificationsSupported() {
		return
	}
	n := mygo.NewNotification(mygo.NotificationOptions{ID: "session/" + id, Group: id, Title: title, Body: body, Silent: !a.set.NotifySound})
	n.OnClick(func() {
		a.update(func() {
			a.selectSession(id)
			a.showWindow()
		})
		n.Close()
	})
	go n.Show()
}

// notify tells about sessions that came to need the user, or finished,
// while the user was elsewhere: a notification, and the Dock's badge.
func (a *App) notify(first bool) {
	waiting := 0
	for i := range a.st.Sessions {
		s := &a.st.Sessions[i]
		prev, seen := a.statuses[s.ID]
		a.statuses[s.ID] = s.Status
		if s.Status == proto.Waiting {
			waiting++
		}
		if first || !seen || prev == s.Status || a.watching(s.ID) {
			continue
		}
		var title, body string
		switch {
		case s.Status == proto.Waiting && a.set.NotifyWaiting:
			title, body = locales.NotifyNeedsYouTitle(s.DisplayName(a.set.SessionName)), s.Message
			if body == "" {
				body = locales.NotifyWaitingBody()
			}
		case s.Status == proto.Failed && a.set.NotifyFailed:
			title, body = locales.NotifyFailedTitle(s.DisplayName(a.set.SessionName)), s.Message
			if body == "" {
				body = locales.NotifyFailedBody(s.PaneName())
			}
		case s.Status == proto.Idle && prev == proto.Working && s.Unread && a.set.NotifyDone && s.Message != "":
			title, body = locales.NotifyDoneTitle(s.DisplayName(a.set.SessionName)), s.Message
		default:
			continue
		}
		if a.set.BounceDock && (s.Status == proto.Waiting || s.Status == proto.Failed) {
			mygo.App.Dock.Bounce(false)
		}
		a.showNotification(s.ID, title, body)
	}
	for id := range a.statuses {
		if a.session(id) == nil {
			delete(a.statuses, id)
		}
	}
	if !a.set.DockBadge {
		waiting = 0
	}
	mygo.App.SetBadgeCount(waiting)
	a.keepAwake()
}

func (a *App) updateTitle() {
	if a.win == nil {
		return
	}
	title := "Kero"
	if s := a.session(a.selected); s != nil {
		title = s.DisplayName(a.set.SessionName)
	}
	a.win.SetTitle(title)
}

func (a *App) session(id string) *proto.Session {
	if id == "" {
		return nil
	}
	for i := range a.st.Sessions {
		if a.st.Sessions[i].ID == id {
			return &a.st.Sessions[i]
		}
	}
	return nil
}

func (a *App) project(id string) *proto.Project {
	for i := range a.st.Projects {
		if a.st.Projects[i].ID == id {
			return &a.st.Projects[i]
		}
	}
	return nil
}

// group is a project with its sessions, as the sidebar lists them.
type group struct {
	project  proto.Project
	sessions []*proto.Session
}

// key is what the group's collapse is remembered by: its project's id.
func (g group) key() string { return g.project.ID }

// groups returns the projects, with their sessions, as the sidebar lists
// them.
func (a *App) groups() []group {
	var gs []group
	known := map[string]bool{}
	for _, p := range a.st.Projects {
		known[p.ID] = true
		g := group{project: p}
		for i := range a.st.Sessions {
			if a.st.Sessions[i].Project == p.ID {
				g.sessions = append(g.sessions, &a.st.Sessions[i])
			}
		}
		gs = append(gs, g)
	}
	other := group{project: proto.Project{ID: "", Name: locales.SidebarOtherProject()}}
	for i := range a.st.Sessions {
		if s := &a.st.Sessions[i]; !known[s.Project] {
			other.sessions = append(other.sessions, s)
		}
	}
	if len(other.sessions) > 0 {
		gs = append(gs, other)
	}
	return gs
}

// collapsed reports whether a group's sessions are hidden in the sidebar.
func (a *App) collapsed(g group) bool { return a.prefs.Collapsed[g.key()] }

// visibleOrder returns the sessions in the sidebar's order, those of
// collapsed projects left out unless selected.
func (a *App) visibleOrder() []string {
	var ids []string
	for _, g := range a.groups() {
		for _, s := range g.sessions {
			if !a.collapsed(g) || s.ID == a.selected {
				ids = append(ids, s.ID)
			}
		}
	}
	return ids
}

func (a *App) selectSession(id string) {
	if a.session(id) == nil {
		return
	}
	changed := a.selected != id
	a.selected = id
	s := a.session(id)
	key := a.groupKeyOf(s)
	if key != "" {
		a.selectedProject = key
		if a.projectSession == nil {
			a.projectSession = map[string]string{}
		}
		a.projectSession[key] = id
	}
	a.revealTab = id
	for _, p := range s.Panes {
		a.ensureTerm(p.ID)
	}
	if pane := a.focusOf(s); pane != "" {
		a.touch(pane)
	}
	a.focusTerminal()
	a.reportView()
	a.updateTitle()
	if changed {
		a.savePrefs()
	}
}

// watching tells whether the user looks at the session: it's selected,
// and the main window has the keyboard. Only macOS says when the app
// stops being the active one, so the window's focus has to tell
// elsewhere.
func (a *App) watching(id string) bool {
	return id != "" && id == a.selected && a.active && a.focused
}

// reportView tells kerod which session the user looks at, which it then
// never marks unread.
func (a *App) reportView() {
	h := a.local()
	if h.cl == nil {
		return
	}
	id := ""
	switch {
	case a.quick.shown:
		id = a.prefs.QuickSession
	case a.watching(a.selected):
		id = a.selected
	}
	if h.viewSent != nil && *h.viewSent == id {
		return
	}
	h.viewSent = &id
	h.cl.Go("view", proto.ViewParams{ID: id}, nil)
}

// touch moves a terminal to the front of those kept attached, dropping
// the one shown longest ago past the limit.
func (a *App) touch(id string) {
	a.lru = slices.DeleteFunc(a.lru, func(x string) bool { return x == id })
	a.lru = append(a.lru, id)
	for len(a.lru) > maxTerms {
		a.dropTerm(a.lru[0])
	}
}

func (a *App) dropTerm(id string) {
	if e := a.terms[id]; e != nil {
		if e.term != nil {
			e.term.Close()
		}
		if e.stream != nil {
			e.stream.Close()
		}
		delete(a.terms, id)
	}
	if a.find.pane == id {
		a.find.pane = ""
	}
	a.lru = slices.DeleteFunc(a.lru, func(x string) bool { return x == id })
}

// gated holds back the stream's frames until the terminal takes the size
// of the first, which then shows the session as it is.
type gated struct {
	*client.Stream
	ready chan struct{}
}

func (g *gated) Read(p []byte) (int, error) {
	<-g.ready
	return g.Stream.Read(p)
}

// ensureTerm attaches a terminal to a session, unless one is.
func (a *App) ensureTerm(id string) {
	h := a.local()
	if a.terms[id] != nil || h.conn != connReady {
		return
	}
	e := &termEntry{started: time.Now()}
	a.terms[id] = e
	dialer := h.dialer()
	go func() {
		stream, err := client.AttachVia(dialer, id)
		if err != nil {
			a.update(func() {
				if a.terms[id] == e {
					e.err = err.Error()
				}
			})
			return
		}
		g := &gated{Stream: stream, ready: make(chan struct{})}
		o := a.termOptions(id, g)
		// The terminal shows kerod's frames: kerod's terminal is the
		// session's, ours shows what it shows, cell for cell, and lays out
		// nothing of the program's own. It takes the sizes kerod's does,
		// between the frames of one size and the next.
		o.ResizeByConn = true
		term, err := terminal.New(o)
		if err != nil {
			stream.Close()
			a.update(func() {
				if a.terms[id] == e {
					e.err = err.Error()
				}
			})
			return
		}
		term.Resize(stream.Welcome.Cols, stream.Welcome.Rows)
		stream.OnResized = term.Resize
		close(g.ready)
		a.update(func() {
			if a.terms[id] != e {
				term.Close()
				stream.Close()
				return
			}
			e.term, e.stream = term, stream
			// Shown, it takes the window's size (claimShown).
			if s := a.session(a.selected); s != nil && a.focused && slices.Contains(shownPanes(s), id) {
				go stream.Claim()
			}
			if a.selected == id {
				a.focusTerminal()
			}
		})
	}()
}

// claimShown gives the panes the window shows the window's sizes, which
// the quick terminal may have taken (client.Stream.Claim), while the
// window is focused.
func (a *App) claimShown() {
	s := a.session(a.selected)
	if s == nil || !a.focused {
		return
	}
	for _, id := range shownPanes(s) {
		if e := a.terms[id]; e != nil && e.stream != nil {
			go e.stream.Claim()
		}
	}
}

func (a *App) termFont() terminal.Font {
	f := terminal.Font{Family: a.termFamily(), Size: a.set.FontSize, Weight: a.set.FontWeight,
		CellWidth: a.set.CellWidth, LineHeight: a.set.LineHeight, Thicken: a.set.Thicken}
	f.Features = a.fontFeatures()
	return f
}

// fontFeatures are the terminals' OpenType features, as terminal.Font
// takes them: ligatures off unless they're wanted, then the user's
// font-feature, which win over them for the tags they name.
func (a *App) fontFeatures() []string {
	var fs []string
	if !a.set.Ligatures {
		for _, tag := range []string{"calt", "liga", "dlig"} {
			if !slices.ContainsFunc(a.set.FontFeatures, func(f string) bool { return featureTag(f) == tag }) {
				fs = append(fs, "-"+tag)
			}
		}
	}
	return append(fs, a.set.FontFeatures...)
}

// featureTag is the tag of a feature as terminal.Font takes it.
func featureTag(f string) string {
	tag, _, _ := strings.Cut(strings.TrimLeft(f, "+-"), "=")
	return tag
}

// termThemes returns the terminal's colors in light and dark windows: the
// themes', which the window's colors are of (looks).
func (a *App) termThemes() (light, dark *terminal.Theme) {
	l := a.looks()
	return l.light.term, l.dark.term
}

// commandKeys are the keys that, with ⌘ alone on a Mac, send the program a
// control byte, as Ghostty's do.
var commandKeys = map[ui.Key]byte{
	ui.KeyBackspace: 0x15, // Control+U, kill-line
	ui.KeyLeft:      0x01, // Control+A, beginning-of-line
	ui.KeyRight:     0x05, // Control+E, end-of-line
}

// optionKeys are the keys that, with Option alone on a Mac, send the
// program Esc and a letter, as Ghostty's, Terminal's and iTerm's do:
// shells take Esc b and Esc f as backward-word and forward-word, where
// the Alt arrows' own sequences, unbound, would type a letter.
var optionKeys = map[ui.Key]byte{
	ui.KeyLeft:  'b', // backward-word
	ui.KeyRight: 'f', // forward-word
}

// macKeySend is what a key with these modifiers sends the program on a
// Mac in place of its own sequence, nil for the key's own.
func macKeySend(mods ui.Modifiers, key ui.Key) []byte {
	switch mods {
	case ui.Super:
		if b, ok := commandKeys[key]; ok {
			return []byte{b}
		}
	case ui.Alt:
		if b, ok := optionKeys[key]; ok {
			return []byte{0x1b, b}
		}
	}
	return nil
}

func (a *App) termOptions(id string, conn *gated) terminal.Options {
	light, dark := a.termThemes()
	o := terminal.Options{
		Conn:          conn,
		Font:          a.termFont(),
		Theme:         light,
		DarkTheme:     dark,
		Cursor:        map[string]terminal.CursorStyle{"block": terminal.CursorBlock, "bar": terminal.CursorBar, "underline": terminal.CursorUnderline}[a.set.Cursor],
		NoBlink:       !a.set.CursorBlink,
		OptionAsAlt:   a.set.OptionAsAlt,
		ClipboardRead: map[string]terminal.ClipboardAccess{"ask": terminal.ClipboardAsk, "allow": terminal.ClipboardAllow, "deny": terminal.ClipboardDeny}[a.set.Clipboard],
		RightClick:    map[string]terminal.RightClickAction{"menu": terminal.RightClickContextMenu, "paste": terminal.RightClickPaste, "copyOrPaste": terminal.RightClickCopyOrPaste}[a.set.RightClick],
		// The pane's card shows under it, dimmed when the user is in
		// another pane.
		Transparent: true,
		// Text lines up with the pane's title; a full-screen program's
		// colors reach the card's edges, unless window-padding-color says
		// otherwise.
		Padding:      terminal.Padding{X: 16, Y: 6},
		PaddingColor: map[string]terminal.PaddingColor{"background": terminal.PaddingBackground, "extend": terminal.PaddingExtend, "extend-always": terminal.PaddingExtendAlways}[a.set.PaddingColor],
		// Text a program colored for the other appearance, as a dark
		// theme's light grays on a light one, stays legible.
		MinimumContrast:  a.set.MinContrast,
		ScrollMultiplier: terminal.ScrollMultiplier{Precision: a.set.ScrollPrecision, Discrete: a.set.ScrollDiscrete},
		// The scrollback-limit kerod's copy keeps, never the terminal's
		// default, 10 MB, which would keep more here than there.
		Scrollback: a.set.ScrollbackBytes(),
		// Every terminal zooms together, and the size is remembered.
		OnZoom: func(z terminal.Zoom) bool {
			a.zoom(z.Steps, z.Reset)
			return true
		},
		// ⌘K and the context menu's Clear clear kerod's terminal, the
		// session's: cleared here alone, kerod's next frames, drawn from a
		// screen still full, would put rows back wrong.
		OnClear: func(terminal.Clear) bool {
			conn.Clear(proto.ClearScreen)
			return true
		},
		// ⌘⌫ clears the line the shell is on, ⌘← and ⌘→ go to its start
		// and end, and ⌥← and ⌥→ move by a word, as in Ghostty
		// (macKeySend).
		OnKey: func(mods ui.Modifiers, key ui.Key) bool {
			if runtime.GOOS != "darwin" {
				return false
			}
			b := macKeySend(mods, key)
			if b == nil {
				return false
			}
			t := a.termFor(id)
			if t == nil {
				return false
			}
			t.Send(b)
			return true
		},
		// The wheel, the user's even over a window not focused, tells they
		// are in this pane, which then takes this window's size back from
		// the quick terminal (Stream.Claim); it scrolls as it would.
		OnScroll: func(int) bool {
			go conn.Claim()
			return false
		},
		OpenLink: func(link string) bool { return a.openLink(id, link) },
		// An image alone on the clipboard pastes as the path of a file
		// with it, as dropping the file on the pane would.
		OnPaste: func(d transfer.Data) bool { return a.pasteImage(id, d) },
		// A selection copied as it ends shows nothing else: say so.
		OnCopy: func(_ string, by terminal.CopySource) {
			if by == terminal.CopySelect {
				a.toast(locales.ToastCopiedToClipboard())
				if a.win != nil {
					a.win.Invalidate()
				}
			}
		},
	}
	if a.set.CopyOnSelect {
		o.CopyOnSelect = terminal.CopyOnSelectClipboard
	}
	if binds, ok := termKeybinds(a.set.Shortcuts); ok {
		o.Keybinds = binds
		o.NoDefaultKeybinds = true
	}
	return o
}

// zoom makes every terminal's text bigger or smaller, which Settings
// remembers as the font's size.
func (a *App) zoom(steps int, reset bool) {
	s := a.set
	s.FontSize = min(max(s.FontSize+float32(steps), 8), 36)
	if reset {
		s.FontSize = settings.Default().FontSize
	}
	if s.FontSize != a.set.FontSize {
		a.applySettings(s)
	}
}

// applySettings makes settings the app's, saving them: the terminals take
// what changed at once, and are attached again for what only a new
// terminal takes.
func (a *App) applySettings(s settings.Settings) { a.apply(s, true) }

// apply makes settings the app's, saving them to the configuration when
// they come from the app rather than from the file.
func (a *App) apply(s settings.Settings, save bool) {
	old := a.applied
	a.set, a.applied = s, s.Clone()
	if save {
		if err := settings.Save(s); err != nil {
			a.toast(locales.ToastSaveSettingsFailed(err.Error()))
		}
	}
	font := old.FontFamily != s.FontFamily || old.FontSize != s.FontSize || old.FontWeight != s.FontWeight ||
		old.CellWidth != s.CellWidth || old.LineHeight != s.LineHeight || old.Ligatures != s.Ligatures || old.Thicken != s.Thicken ||
		!slices.Equal(old.FontFeatures, s.FontFeatures)
	themes := old.LightTheme != s.LightTheme || old.DarkTheme != s.DarkTheme
	anew := old.Cursor != s.Cursor || old.CursorBlink != s.CursorBlink || old.OptionAsAlt != s.OptionAsAlt ||
		old.Clipboard != s.Clipboard || old.RightClick != s.RightClick || old.PaddingColor != s.PaddingColor ||
		old.Shortcuts["edit.copy"] != s.Shortcuts["edit.copy"] || old.Shortcuts["edit.paste"] != s.Shortcuts["edit.paste"]
	light, dark := a.termThemes()
	retune := func(t *terminal.Terminal) {
		if font {
			t.SetFont(a.termFont())
		}
		if themes {
			t.SetTheme(light, dark)
		}
		if old.MinContrast != s.MinContrast {
			t.SetMinimumContrast(s.MinContrast)
		}
		if old.ScrollPrecision != s.ScrollPrecision || old.ScrollDiscrete != s.ScrollDiscrete {
			t.SetScrollMultiplier(terminal.ScrollMultiplier{Precision: s.ScrollPrecision, Discrete: s.ScrollDiscrete})
		}
		if old.CopyOnSelect != s.CopyOnSelect {
			mode := terminal.CopyOnSelectNone
			if s.CopyOnSelect {
				mode = terminal.CopyOnSelectClipboard
			}
			t.SetCopyOnSelect(mode)
		}
	}
	for id, e := range a.terms {
		if e.term == nil {
			continue
		}
		if anew {
			a.dropTerm(id) // attached again as it shows
			continue
		}
		retune(e.term)
	}
	if t := a.quickTermFor(a.quick.pane); t != nil {
		if anew {
			a.dropQuick()
			if a.quick.shown {
				a.attachQuick()
			}
		} else {
			retune(t)
		}
	}
	if old.Appearance != s.Appearance && a.win != nil {
		// Only in the running app: before it runs, the call waits for it.
		mygo.Theme.SetSource(mygo.ThemeSource(s.Appearance))
	}
	if old.Language != s.Language && a.win != nil {
		mygo.App.SetLocale(localeTag(s.Language))
	}
	if old.Vibrancy != s.Vibrancy && a.win != nil {
		a.win.SetVibrancy(vibrancyFor(s))
	}
	if !maps.Equal(old.Shortcuts, s.Shortcuts) && a.win != nil {
		mygo.App.SetMenu(a.menu())
		a.applyGlobalShortcuts()
	}
	if old.DockBadge != s.DockBadge {
		a.notify(true)
	}
	if old.KeepAwake != s.KeepAwake {
		a.keepAwake()
		if a.tray != nil {
			a.tray.SetMenu(a.trayMenu())
		}
	}
	if old.AppIcon != s.AppIcon && a.win != nil {
		a.changeAppIcon()
	}
	if a.win != nil {
		a.win.Invalidate()
	}
	if a.setWin != nil {
		a.setWin.Invalidate()
	}
	if a.quick.win != nil {
		a.quick.win.Invalidate()
	}
}

// watchConfig applies the configuration as the user saves it in an
// editor, and tells what it got wrong. The system hints at changes in the
// file's directory (FSEvents on macOS), where an editor's save, which
// replaces the file, shows too: a hint is all it takes, as Load reads the
// file again only when its modification time changed, so the watch keeps
// no snapshot and stats nothing. The app's own saves come back as changes
// already applied, which change nothing. A configuration that is a
// symlink, as one kept in a dotfiles repository, is watched in the
// directory of the file it points to as well, where the user edits it.
func (a *App) watchConfig() {
	dir := filepath.Dir(settings.Path())
	for {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return
		}
		ctx, stop := context.WithCancel(context.Background())
		w, err := mygo.WatchFiles(ctx, dir, mygo.FileWatchOptions{HintsOnly: true})
		if err != nil {
			stop()
			return
		}
		linked := filepath.Dir(settings.Target())
		if linked != dir {
			go a.watchLinkedConfig(ctx, linked)
		}
		for {
			if _, err := w.Next(context.Background()); err != nil {
				break // the directory went: watch it again, made anew
			}
			a.reloadConfig()
			if filepath.Dir(settings.Target()) != linked {
				break // the symlink points elsewhere now: watch there
			}
		}
		stop()
		w.Close()
	}
}

// watchLinkedConfig applies the configuration as the user saves the file
// a symlinked configuration points to, watching its directory till ctx
// ends or the directory goes.
func (a *App) watchLinkedConfig(ctx context.Context, dir string) {
	w, err := mygo.WatchFiles(ctx, dir, mygo.FileWatchOptions{HintsOnly: true})
	if err != nil {
		return
	}
	defer w.Close()
	for {
		if _, err := w.Next(ctx); err != nil {
			return
		}
		a.reloadConfig()
	}
}

// reloadConfig applies the configuration as the file now has it.
func (a *App) reloadConfig() {
	cur := settings.Load()
	problems := settings.Problems()
	a.update(func() {
		changed := strings.Join(problems, "\n") != strings.Join(a.ss.problems, "\n")
		a.ss.problems = problems
		if !reflect.DeepEqual(cur, a.applied) {
			a.apply(cur, false)
		}
		if changed && len(problems) > 0 {
			a.toast(locales.ToastConfigProblems(len(problems)))
		}
		if a.setWin != nil {
			a.setWin.Invalidate()
		}
	})
}

func vibrancyFor(s settings.Settings) mygo.Vibrancy {
	if s.Vibrancy {
		return mygo.VibrancySidebar
	}
	return mygo.VibrancyNone
}

var lineSuffix = regexp.MustCompile(`(:\d+){1,2}$`)

// openLink opens what a Command+click opens: URLs with the system, and
// file paths printed in the session, relative to its directory, in the
// app that opens them.
func (a *App) openLink(id, link string) bool {
	if strings.Contains(link, "://") {
		return false
	}
	path := a.resolvePath(id, link)
	if path == "" {
		return false
	}
	openPath(path)
	return true
}

// resolvePath returns the file a path printed in a pane names, relative to
// the directory of the program that printed it, or "" for no such file.
// id is a pane's, or a session's for its pane in front.
func (a *App) resolvePath(id, link string) string {
	path := lineSuffix.ReplaceAllString(link, "")
	if strings.HasPrefix(path, "~/") || runtime.GOOS == "windows" && strings.HasPrefix(path, `~`) {
		path = filepath.Join(proto.Home(), path[2:])
	}
	if !filepath.IsAbs(path) {
		if dir := a.workDir(id); dir != "" {
			path = filepath.Join(dir, path)
		}
	}
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

// workDir returns the working directory of the pane, or of the session's
// pane in front, by id.
func (a *App) workDir(id string) string {
	for i := range a.st.Sessions {
		if p := a.st.Sessions[i].PaneByID(id); p != nil {
			return p.WorkDir()
		}
	}
	if s := a.session(id); s != nil {
		return s.WorkDir()
	}
	return ""
}

// --- actions ---

// call calls a method of the session engine, toasting a failure unless
// done takes it.
func (a *App) call(method string, params any, done func(err error)) {
	h := a.local()
	if h.cl == nil {
		// What the app showed at once comes back as the engine does: say so.
		err := errors.New(locales.ConnNotReady())
		if done != nil {
			done(err)
		} else {
			a.toast(err.Error())
		}
		return
	}
	h.cl.Go(method, params, func(err error) {
		if done != nil || err != nil {
			a.update(func() {
				if done != nil {
					done(err)
				} else {
					a.toast(err.Error())
				}
			})
		}
	})
}

func (a *App) toast(msg string) { a.pendingToast = msg }

// newSession starts a session in a project: in the directory of the
// session shown when it is the project's, as a terminal's new tab does,
// else the project's.
func (a *App) newSession(projectID string) {
	if projectID == "" && a.set.TopTabs {
		if g, ok := a.selectedGroup(); ok {
			projectID = g.project.ID
		}
	}
	a.newProjectSession(projectID)
}

// newProjectSession starts a session in a project, "" for the one of the
// session shown, else the first.
func (a *App) newProjectSession(projectID string) {
	if a.local().cl == nil {
		return
	}
	p := proto.CreateParams{Project: projectID}
	if cur := a.session(a.selected); cur != nil {
		if projectID == "" || cur.Project == projectID {
			p.Project, p.After = cur.Project, cur.ID
			if a.set.NewSessionDir == "current" {
				p.Dir = cur.FocusPane().WorkDir()
			}
		}
		p.Cols, p.Rows = cur.Cols, cur.Rows
	}
	home := proto.Home()
	switch a.set.NewSessionDir {
	case "home":
		p.Dir = home
	case "custom":
		p.Dir = home
		if dir := expandHome(a.set.NewSessionPath); isDir(dir) {
			p.Dir = dir
		}
	}
	if p.Project == "" && len(a.st.Projects) == 0 && a.set.NewSessionDir != "custom" {
		p.Dir = home
	}
	a.create(p, "")
}

// newSessionWithShell starts a session in projectID with shellID,
// ignoring global and workspace default folder and command settings.
func (a *App) newSessionWithShell(projectID, shellID string) {
	if a.local().cl == nil {
		return
	}
	p := proto.CreateParams{
		Project:    projectID,
		Shell:      strings.TrimSpace(shellID),
		NoDefaults: true,
	}
	if cur := a.session(a.selected); cur != nil {
		if projectID == "" || cur.Project == projectID {
			p.Project, p.After = cur.Project, cur.ID
		}
		p.Cols, p.Rows = cur.Cols, cur.Rows
	}
	a.create(p, "")
}

// expandHome makes a path of ~/… this machine's home's.
func expandHome(p string) string {
	if p == "~" {
		return proto.Home()
	}
	if strings.HasPrefix(p, "~/") || runtime.GOOS == "windows" && strings.HasPrefix(p, `~\`) {
		return filepath.Join(proto.Home(), p[2:])
	}
	return p
}

// isDir tells whether a folder exists.
func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// create starts a session, and shows it, opening the project expand in
// the sidebar.
func (a *App) create(p proto.CreateParams, expand string) {
	cl := a.local().cl
	if cl == nil {
		return
	}
	go func() {
		var s proto.Session
		err := cl.Call("create", p, &s)
		a.update(func() {
			if err != nil {
				a.toast(err.Error())
				return
			}
			if expand != "" {
				delete(a.prefs.Collapsed, expand)
			}
			// The state with it may come after the answer.
			a.addPending(s)
			a.selectSession(s.ID)
		})
	}()
}

// addPending puts a session just created into the state until kerod's
// comes with it.
func (a *App) addPending(s proto.Session) {
	if a.session(s.ID) != nil {
		return
	}
	a.st.Sessions = append(a.st.Sessions, s)
	if a.project(s.Project) == nil {
		a.st.Projects = append(a.st.Projects, proto.Project{ID: s.Project, Name: proto.DirName(s.Dir), Dir: s.Dir})
	}
}

// openProject asks for a folder, and starts a session there, in its
// project.
func (a *App) openProject() {
	if a.local().cl == nil {
		return
	}
	win := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win, Title: locales.OpenProjectTitle(), Directory: true, ButtonLabel: locales.CommonOpen(),
			Message: locales.OpenProjectMessage(),
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.update(func() { a.openProjectAt(paths[0]) })
	}()
}

// openProjectAt starts a session in a folder, in its project.
func (a *App) openProjectAt(dir string) {
	cl := a.local().cl
	if cl == nil {
		return
	}
	go a.openProjectDirs(cl, []string{dir})
}

// openProjectDirs starts a session in each folder, in its project, off
// the UI thread, with the client captured.
func (a *App) openProjectDirs(cl *client.Client, dirs []string) {
	seen := map[string]bool{}
	var errs []error
	for _, dir := range dirs {
		if !filepath.IsAbs(dir) {
			errs = append(errs, fmt.Errorf("not an absolute directory: %s", dir))
			continue
		}
		var p proto.Project
		if err := cl.Call("project.create", proto.ProjectParams{Dir: dir}, &p); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", dir, err))
			continue
		}
		if seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		var s proto.Session
		if err := cl.Call("create", proto.CreateParams{Project: p.ID, Dir: dir}, &s); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", dir, err))
			continue
		}
		a.update(func() {
			if a.local().cl != cl {
				return
			}
			delete(a.prefs.Collapsed, p.ID)
			if a.project(p.ID) == nil {
				a.st.Projects = append(a.st.Projects, p)
			}
			a.addPending(s)
			a.selectSession(s.ID)
		})
	}
	if err := errors.Join(errs...); err != nil {
		a.update(func() {
			if a.local().cl == cl {
				a.toast(err.Error())
			}
		})
	}
}

// busy reports whether closing a session would end a program the user may
// care about: anything but the shell at its prompt.
func busy(s *proto.Session) bool {
	return s.Status != proto.Exited && s.Process != ""
}

func (a *App) closeSession(id string, ask bool) {
	s := a.session(id)
	if s == nil {
		return
	}
	if ask && s.Worktree != nil && a.local().cl != nil {
		a.askCloseWorktree(id)
		return
	}
	if ask && a.set.ConfirmClose && busy(s) {
		name := s.DisplayName(a.set.SessionName)
		a.confirm = &confirmation{
			open:    true,
			title:   locales.ConfirmCloseTitle(name),
			detail:  locales.ConfirmCloseSessionDetail(s.Process),
			action:  locales.ActionCloseSession(),
			destroy: true,
			run:     func() { a.closeSession(id, false) },
		}
		return
	}
	a.endSession(id, proto.CloseParams{ID: id})
}

// endSession closes a session, as p says, without asking.
func (a *App) endSession(id string, p proto.CloseParams) {
	s := a.session(id)
	if s == nil {
		return
	}
	stayEmpty := false
	if id == a.selected {
		// The next session takes its place, else the one before.
		next := ""
		if a.set.TopTabs {
			tabs := a.sessionTabsOrder()
			ti := slices.Index(tabs, id)
			if ti >= 0 && ti+1 < len(tabs) {
				next = tabs[ti+1]
			} else if ti > 0 {
				next = tabs[ti-1]
			}
			if next == "" {
				if g, ok := a.selectedGroup(); ok && g.project.ID != "" {
					// Closing the last session of a project keeps that project active.
					a.selectedProject = g.key()
					stayEmpty = true
				}
			}
		}
		if !stayEmpty && next == "" {
			ids := a.visibleOrder()
			i := slices.Index(ids, id)
			if i >= 0 && i+1 < len(ids) {
				next = ids[i+1]
			} else if i > 0 {
				next = ids[i-1]
			}
		}
		a.selected = next
		if next != "" {
			a.selectSession(next)
		}
	}
	for _, p := range s.Panes {
		a.dropTerm(p.ID)
	}
	a.st.Sessions = slices.DeleteFunc(a.st.Sessions, func(x proto.Session) bool { return x.ID == id })
	a.call("close", p, nil)
	if stayEmpty {
		a.reportView()
		a.updateTitle()
		a.savePrefs()
	}
}

// closeAllSessions closes every session of a group, leaving its
// project, once the user confirmed it: what runs in them ends with
// them. The ids are gathered first: closing moves the state the
// group's sessions point into.
func (a *App) closeAllSessions(g group) {
	ids := make([]string, len(g.sessions))
	for i, s := range g.sessions {
		ids[i] = s.ID
	}
	for _, id := range ids {
		a.closeSession(id, false)
	}
}

func (a *App) restartSession(id string) {
	a.call("restart", proto.IDParams{ID: id}, nil)
}

func (a *App) startRename(id string) {
	s := a.session(id)
	if s == nil {
		return
	}
	a.renaming, a.renamingProject, a.renameBuf, a.renameFrames = id, "", s.DisplayName(a.set.SessionName), 0
}

func (a *App) commitRename() {
	id, name := a.renaming, strings.TrimSpace(a.renameBuf)
	a.renaming = ""
	s := a.session(id)
	if s == nil || name == s.DisplayName(a.set.SessionName) {
		a.focusTerminal()
		return
	}
	s.Name = name // at once; the daemon's state follows
	a.call("rename", proto.RenameParams{ID: id, Name: name}, nil)
	a.focusTerminal()
	a.updateTitle()
}

func (a *App) startProjectRename(id string) {
	for _, p := range a.st.Projects {
		if p.ID == id {
			a.renaming, a.renamingProject, a.renameBuf, a.renameFrames = "", id, p.Name, 0
		}
	}
}

func (a *App) commitProjectRename() {
	id, name := a.renamingProject, strings.TrimSpace(a.renameBuf)
	a.renamingProject = ""
	for i := range a.st.Projects {
		if p := &a.st.Projects[i]; p.ID == id && name != "" && name != p.Name {
			p.Name = name // at once; the daemon's state follows
			a.call("project.rename", proto.ProjectParams{ID: id, Name: name}, nil)
		}
	}
	a.focusTerminal()
}

// projectCommandAsk asks for a project's default command, which new sessions in
// the project run when no other command is given.
type projectCommandAsk struct {
	open    bool
	id      string
	name    string
	command string
	had     bool
}

func (a *App) startProjectCommand(p proto.Project) {
	if p.ID == "" {
		return
	}
	a.cmdAsk = &projectCommandAsk{
		open:    true,
		id:      p.ID,
		name:    p.Name,
		command: p.Command,
		had:     p.Command != "",
	}
}

func (a *App) setProjectCommand(id, command string) {
	cmd := strings.TrimSpace(command)
	for i := range a.st.Projects {
		if p := &a.st.Projects[i]; p.ID == id {
			if cmd == p.Command {
				return
			}
			p.Command = cmd // at once; the daemon's state follows
			a.call("project.command", proto.ProjectParams{ID: id, Command: cmd}, nil)
			return
		}
	}
}

func (a *App) moveSession(id, project string) {
	if s := a.session(id); s != nil {
		s.Project = project
	}
	a.call("move", proto.MoveParams{ID: id, Project: project, Index: -1}, nil)
}

func (a *App) selectOffset(d int) {
	ids := a.visibleOrder()
	if a.set.TopTabs {
		ids = a.sessionTabsOrder()
	}
	if len(ids) == 0 {
		return
	}
	i := slices.Index(ids, a.selected)
	if i < 0 {
		i = 0
	} else {
		i = (i + d + len(ids)) % len(ids)
	}
	a.selectSession(ids[i])
}

// jumpTo goes to the next session that want takes, after the one shown,
// in the sidebar's order, opening its project, and reports whether there
// was one.
func (a *App) jumpTo(want func(*proto.Session) bool) bool {
	var ids []string
	for _, g := range a.groups() {
		for _, s := range g.sessions {
			ids = append(ids, s.ID)
		}
	}
	i := slices.Index(ids, a.selected)
	for k := 1; k <= len(ids); k++ {
		id := ids[(i+k+len(ids))%len(ids)]
		if s := a.session(id); s != nil && id != a.selected && want(s) {
			delete(a.prefs.Collapsed, s.Project)
			a.selectSession(id)
			return true
		}
	}
	return false
}

// jumpToAttention goes to the next session that needs the user, after the
// one shown, else to the next with something unseen.
func (a *App) jumpToAttention() {
	if a.jumpTo(func(s *proto.Session) bool { return s.Status == proto.Waiting }) ||
		a.jumpTo(func(s *proto.Session) bool { return s.Unread }) {
		return
	}
	a.toast(locales.ToastNothingNeedsYou())
}

func (a *App) toggleSidebar() {
	a.prefs.SidebarHidden = !a.prefs.SidebarHidden
	a.savePrefs()
}

// toggleSessionPanes shows or hides the panes of a split session under
// its row in the sidebar, forgetting the sessions that are gone.
func (a *App) toggleSessionPanes(id string) {
	if a.prefs.Expanded == nil {
		a.prefs.Expanded = map[string]bool{}
	}
	for k := range a.prefs.Expanded {
		if a.session(k) == nil {
			delete(a.prefs.Expanded, k)
		}
	}
	if a.prefs.Expanded[id] {
		delete(a.prefs.Expanded, id)
	} else {
		a.prefs.Expanded[id] = true
	}
	a.savePrefs()
}

func (a *App) toggleProject(id string) {
	a.prefs.Collapsed[id] = !a.prefs.Collapsed[id]
	if !a.prefs.Collapsed[id] {
		delete(a.prefs.Collapsed, id)
	}
	a.savePrefs()
}

// quitAndEnd ends every session, for good, then quits: the next run has
// none to start again.
func (a *App) quitAndEnd() {
	a.confirm = &confirmation{
		open:    true,
		title:   locales.ConfirmQuitAllTitle(),
		detail:  locales.ConfirmQuitAllDetail(len(a.st.Sessions)),
		action:  locales.ConfirmQuitAllAction(),
		destroy: true,
		run: func() {
			cl := a.local().cl
			go func() {
				if cl != nil {
					cl.Call("shutdown", nil, nil)
				}
				mygo.App.Quit()
			}()
		},
	}
}

// quit quits Kero from its Quit commands, asking first while programs
// run in its sessions, as quitting ends them. The system ending Kero, as
// at a logoff, and an update's relaunch do not ask.
func (a *App) quit() {
	if q := a.quitQuestion(); q != nil {
		a.confirm = q
		a.showWindow()
		return
	}
	mygo.App.Quit()
}

// quitQuestion is what quit asks while programs run in sessions, nil when
// none does, or the user said not to ask (confirm-close).
func (a *App) quitQuestion() *confirmation {
	n := a.busyCount()
	if n == 0 || !a.set.ConfirmClose {
		return nil
	}
	return &confirmation{
		open:    true,
		title:   locales.ConfirmQuitTitle(),
		detail:  locales.ConfirmQuitDetail(n),
		action:  locales.MenuQuit(),
		destroy: true,
		run:     mygo.App.Quit,
	}
}

// busyCount counts the sessions with a program running in a pane, which
// quitting ends.
func (a *App) busyCount() int {
	n := 0
	for _, s := range a.st.Sessions {
		if slices.ContainsFunc(s.Panes, func(p proto.Pane) bool { return p.Status != proto.Exited && p.Process != "" }) {
			n++
		}
	}
	return n
}
