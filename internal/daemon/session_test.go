package daemon

import (
	"path/filepath"
	"testing"

	"kero/internal/proto"
)

// testPane is a pane with no program, whose output the test writes.
func testPane(t *testing.T) *pane {
	t.Helper()
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))
	d := &Daemon{changeCh: make(chan struct{}, 1), saveCh: make(chan struct{}, 1)}
	s, err := newPane(d, "s", proto.Pane{ID: "p", Status: proto.Idle, Cols: 96, Rows: 28})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.term.Close() })
	return s
}

// What a program writes leaves its pane's status alone: a spinner in its
// title, a status report (OSC 7501), a bell or a notification. Only its
// shell's end changes it.
func TestProgramOutputLeavesStatus(t *testing.T) {
	s := testPane(t)
	s.fgPGID, s.shellPID = 2, 1
	s.output([]byte("\x1b]0;⠋ building\x07\x1b]7501;state=blocked:kind=permission\x1b\\" +
		"\x07\x1b]9;Build finished\x07\x1b]777;notify;make;Build finished\x07"))
	s.mu.Lock()
	st := s.info.Status
	s.mu.Unlock()
	if st != proto.Idle {
		t.Fatalf("status %s, want idle", st)
	}
}
