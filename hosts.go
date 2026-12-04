package main

import (
	"errors"
	"net"
	"sync"
	"time"

	"kero/internal/client"
	"kero/internal/daemon"
	"kero/internal/proto"

	"kero/locales"
)

// host is the session engine as the app reaches it: the engine runs in
// the app (daemon.Daemon), which speaks to it over connections in memory,
// as it spoke to kerod before; and what it told.
type host struct {
	cl       *client.Client
	conn     connState
	err      string // why the engine did not start, or the connection failed
	gen      int    // connection attempts: the results of one another followed are dropped
	dialing  bool   // a connection attempt is under way
	loaded   bool   // a state came
	viewSent *string

	shells        []proto.ShellOption
	shellDefault  string
	shellsLoaded  bool
	shellsLoading bool
	shellsAt      time.Time

	engMu  sync.Mutex
	eng    *daemon.Daemon // the engine, once the first connection started it
	closed bool           // the app quit: no engine starts again
}

// engine returns the session engine, starting it the first time: after
// the kerod of an earlier Kero, which ran the sessions until then, saved
// them and stopped, so that the engine starts them again.
func (h *host) engine() (*daemon.Daemon, error) {
	h.engMu.Lock()
	defer h.engMu.Unlock()
	if h.closed {
		return nil, net.ErrClosed
	}
	if h.eng == nil {
		if err := client.StopDaemon(); err != nil {
			return nil, err
		}
		eng, err := daemon.Start()
		if err != nil {
			return nil, err
		}
		h.eng = eng
	}
	return h.eng, nil
}

// closeEngine ends the session engine as the app quits: it saves the
// sessions, which the next run starts again.
func (h *host) closeEngine() {
	h.engMu.Lock()
	defer h.engMu.Unlock()
	h.closed = true
	if h.eng != nil {
		h.eng.Close()
	}
}

// dialer opens connections to the engine.
func (h *host) dialer() client.Dialer {
	h.engMu.Lock()
	defer h.engMu.Unlock()
	if h.eng == nil {
		return noEngine{}
	}
	return h.eng
}

// noEngine is the dialer while no engine runs, as in tests.
type noEngine struct{}

func (noEngine) Dial() (net.Conn, error) { return nil, errors.New("the sessions have not started") }

func (a *App) local() *host { return a.host }

// connect starts the session engine, the first time, and connects to it.
func (a *App) connect() {
	h := a.local()
	h.gen++
	gen := h.gen
	if h.conn != connReady {
		h.conn = connConnecting
	}
	h.dialing = true
	go func() {
		eng, err := h.engine()
		var cl *client.Client
		if err == nil {
			cl, err = client.ConnectVia(eng)
		}
		a.update(func() { a.connected(gen, cl, err) })
	}()
}

// connected takes the result of connect.
func (a *App) connected(gen int, cl *client.Client, err error) {
	h := a.local()
	if h.gen != gen {
		if cl != nil {
			go cl.Close()
		}
		return
	}
	h.dialing = false
	if err != nil {
		h.cl = nil
		h.conn, h.err = connFailed, err.Error()
		if errors.Is(err, daemon.ErrRunning) {
			h.err = locales.ConnInUse(proto.ShortDir(proto.Dir()))
		}
		return
	}
	h.cl, h.conn, h.err = cl, connReady, ""
	cl.OnEvent(func(m proto.Message) { a.update(func() { a.event(cl, m) }) })
	cl.Go("subscribe", nil, nil)
	h.viewSent = nil
	a.reportView()
	a.fetchShells()
	go func() {
		<-cl.Done()
		a.update(func() { a.disconnected(cl) })
	}()
}

// reconnect connects to the engine again, unless the app is.
func (a *App) reconnect() {
	if h := a.local(); h.cl == nil && !h.dialing {
		a.connect()
	}
}

// disconnected follows the connection to the engine ending: the
// terminals attached through it are done, and the app connects again.
func (a *App) disconnected(cl *client.Client) {
	h := a.local()
	if h.cl != cl {
		return
	}
	h.cl = nil
	h.conn = connConnecting
	a.dropTerms()
	// What changed while the app was away tells nothing new.
	clear(a.statuses)
	time.AfterFunc(300*time.Millisecond, func() { a.update(a.reconnect) })
}

// dropTerms lets go of the terminals, which attach again as they show.
func (a *App) dropTerms() {
	for id := range a.terms {
		a.dropTerm(id)
	}
}

// reselect shows another session when the one shown is gone: the first,
// once the engine's state came or failed to, as the one the app showed
// last may come with it.
func (a *App) reselect() {
	if a.session(a.selected) != nil {
		return
	}
	if a.set.TopTabs && a.selectedProject != "" {
		if g, ok := a.selectedGroup(); ok && g.key() == a.selectedProject && g.project.ID != "" && len(g.sessions) == 0 {
			a.selected = ""
			return
		}
	}
	h := a.local()
	done := h.loaded || h.conn != connConnecting
	ids := a.visibleOrder()
	switch {
	case len(ids) == 0 && done:
		a.selected = ""
	case len(ids) > 0 && (a.selected == "" || done):
		a.selectSession(ids[0])
	}
}
