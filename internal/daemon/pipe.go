package daemon

import (
	"io"
	"net"
	"os"
	"sync"
	"time"
)

// pipeLimit is how much one direction of a pipe holds unread before a
// write waits, as a socket's buffer does: a client slow to read holds its
// writer back, which the attachments' queues count on (attachment.send),
// rather than the pipe growing without end.
const pipeLimit = 1 << 20

// pipe returns the two ends of a connection in memory, as the app's
// connections to the engine are (Daemon.Dial). Unlike net.Pipe's, a write
// returns once what it writes is buffered, before the other end reads it,
// as a socket's does: the app and the engine may write to each other at
// once, as when an attachment's first frame goes out while the app sends
// its terminal's size.
func pipe() (net.Conn, net.Conn) {
	ab, ba := newPipeBuffer(), newPipeBuffer()
	a := &pipeConn{r: ba, w: ab, rd: newDeadline(), wd: newDeadline(), done: make(chan struct{})}
	b := &pipeConn{r: ab, w: ba, rd: newDeadline(), wd: newDeadline(), done: make(chan struct{})}
	return a, b
}

// pipeBuffer is what one end of a pipe wrote and the other has yet to
// read.
type pipeBuffer struct {
	mu   sync.Mutex
	data []byte
	eof  bool          // the writing end closed: reads end once data is read
	gone bool          // the reading end closed: writes fail
	ch   chan struct{} // closed, and made anew, at every change
}

func newPipeBuffer() *pipeBuffer { return &pipeBuffer{ch: make(chan struct{})} }

// signal wakes those waiting for a change of b; b.mu is held.
func (b *pipeBuffer) signal() {
	close(b.ch)
	b.ch = make(chan struct{})
}

// pipeConn is an end of a pipe: it reads r and writes w.
type pipeConn struct {
	r, w   *pipeBuffer
	rd, wd *deadline
	done   chan struct{} // closed as this end closes
	once   sync.Once
}

func (c *pipeConn) Read(p []byte) (int, error) {
	b := c.r
	for {
		select {
		case <-c.done:
			return 0, net.ErrClosed
		case <-c.rd.wait():
			return 0, os.ErrDeadlineExceeded
		default:
		}
		b.mu.Lock()
		if len(b.data) > 0 || len(p) == 0 {
			n := copy(p, b.data)
			b.data = b.data[n:]
			if len(b.data) == 0 {
				b.data = nil
			}
			b.signal()
			b.mu.Unlock()
			return n, nil
		}
		if b.eof {
			b.mu.Unlock()
			return 0, io.EOF
		}
		ch := b.ch
		b.mu.Unlock()
		select {
		case <-ch:
		case <-c.done:
		case <-c.rd.wait():
		}
	}
}

func (c *pipeConn) Write(p []byte) (int, error) {
	b := c.w
	for {
		select {
		case <-c.done:
			return 0, net.ErrClosed
		case <-c.wd.wait():
			return 0, os.ErrDeadlineExceeded
		default:
		}
		b.mu.Lock()
		if b.gone {
			b.mu.Unlock()
			return 0, io.ErrClosedPipe
		}
		if len(b.data) < pipeLimit {
			b.data = append(b.data, p...)
			b.signal()
			b.mu.Unlock()
			return len(p), nil
		}
		ch := b.ch
		b.mu.Unlock()
		select {
		case <-ch:
		case <-c.done:
		case <-c.wd.wait():
		}
	}
}

// Close closes this end: the other reads what is left, then EOF, and
// its writes fail.
func (c *pipeConn) Close() error {
	c.once.Do(func() {
		close(c.done)
		c.w.mu.Lock()
		c.w.eof = true
		c.w.signal()
		c.w.mu.Unlock()
		c.r.mu.Lock()
		c.r.gone, c.r.data = true, nil
		c.r.signal()
		c.r.mu.Unlock()
	})
	return nil
}

func (c *pipeConn) LocalAddr() net.Addr  { return pipeAddr{} }
func (c *pipeConn) RemoteAddr() net.Addr { return pipeAddr{} }

func (c *pipeConn) SetDeadline(t time.Time) error {
	c.rd.set(t)
	c.wd.set(t)
	return nil
}

func (c *pipeConn) SetReadDeadline(t time.Time) error  { c.rd.set(t); return nil }
func (c *pipeConn) SetWriteDeadline(t time.Time) error { c.wd.set(t); return nil }

type pipeAddr struct{}

func (pipeAddr) Network() string { return "pipe" }
func (pipeAddr) String() string  { return "pipe" }

// deadline is a time reads or writes of a pipe wait until: its channel
// closes as it passes.
type deadline struct {
	mu    sync.Mutex
	ch    chan struct{}
	timer *time.Timer
	gen   int // the timers of an earlier setting close nothing
}

func newDeadline() *deadline { return &deadline{ch: make(chan struct{})} }

// set sets the deadline, none for the zero time.
func (d *deadline) set(t time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.gen++
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
	select {
	case <-d.ch:
		// One that passed: what waits from now on waits anew.
		d.ch = make(chan struct{})
	default:
	}
	if t.IsZero() {
		return
	}
	wait := time.Until(t)
	if wait <= 0 {
		close(d.ch)
		return
	}
	gen := d.gen
	d.timer = time.AfterFunc(wait, func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.gen == gen {
			close(d.ch)
		}
	})
}

// wait returns a channel closed once the deadline passed.
func (d *deadline) wait() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.ch
}
