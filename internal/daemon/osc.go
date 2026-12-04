package daemon

import (
	"bytes"
	"strconv"
	"strings"
)

// oscScanner finds, in a program's output, the OSC sequences the daemon
// handles itself, which the emulator ignores: OSC 133 (shell prompts).
// It follows them across reads.
type oscScanner struct {
	state int // 0 text, 1 after ESC, 2 in an OSC we keep, 3 in one we skip, 4 ESC in an OSC
	buf   []byte
}

const maxOSC = 4096 // the most of a sequence kept

// scan calls fn with the body of each OSC 133 in p (what is between
// "ESC ]" and the terminator).
func (o *oscScanner) scan(p []byte, fn func(body []byte)) {
	for _, b := range p {
		switch o.state {
		case 0:
			if b == 0x1b {
				o.state = 1
			} else if b == 0x9d { // C1 OSC, in 8-bit output
				o.begin()
			}
		case 1:
			if b == ']' {
				o.begin()
			} else if b != 0x1b {
				o.state = 0
			}
		case 2, 3:
			switch b {
			case 0x07, 0x9c:
				o.end(fn)
			case 0x1b:
				o.state = 4
			default:
				if o.state == 2 {
					o.buf = append(o.buf, b)
					if !o.wanted() || len(o.buf) > maxOSC {
						o.state, o.buf = 3, o.buf[:0]
					}
				}
			}
		case 4:
			if b == '\\' {
				o.end(fn)
			} else {
				// An ESC ends the string whatever follows (a new sequence).
				o.state, o.buf = 1, o.buf[:0]
				if b == ']' {
					o.begin()
				} else if b != 0x1b {
					o.state = 0
				}
			}
		}
	}
}

func (o *oscScanner) begin() { o.state, o.buf = 2, o.buf[:0] }

func (o *oscScanner) end(fn func([]byte)) {
	if o.state == 2 || o.state == 4 && len(o.buf) > 0 {
		if o.wanted() && len(o.buf) > 0 {
			fn(o.buf)
		}
	}
	o.state, o.buf = 0, o.buf[:0]
}

// wanted reports whether what was collected may still be an OSC kept.
func (o *oscScanner) wanted() bool {
	pre := []byte("133;")
	n := min(len(o.buf), len(pre))
	return bytes.Equal(o.buf[:n], pre[:n])
}

// handleOSC acts on an OSC the scanner found; s.mu is held.
func (s *pane) handleOSC(body []byte) {
	if !bytes.HasPrefix(body, []byte("133;D")) {
		return
	}
	// A command ended, with its exit status: the first to, of a pane
	// started with one, is that command (shellArgs).
	if !s.awaiting {
		return
	}
	s.awaiting = false
	code, _, _ := strings.Cut(strings.TrimPrefix(string(body[5:]), ";"), ";")
	n, _ := strconv.Atoi(code)
	s.info.CommandExit = &n
	s.wake()
	s.d.changed()
}
