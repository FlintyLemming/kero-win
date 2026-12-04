package daemon

import (
	"strings"
	"testing"
)

// The scanner keeps only the shell's prompt marks (OSC 133), whole however
// the output is split; programs' status reports (OSC 7501) and the rest
// pass by.
func TestScannerAcrossReads(t *testing.T) {
	stream := "hello \x1b]0;title\x07 \x1b]7501;state=working:app=brew\x1b\\ world \x1b]133;A\x07 \x1b]9;4;1;40\x07 \x1bc \x1b]133;D;2\x1b\\"
	var got []string
	var o oscScanner
	// Byte at a time: sequences split anywhere still come whole.
	for i := range len(stream) {
		o.scan([]byte{stream[i]}, func(b []byte) { got = append(got, string(b)) })
	}
	want := []string{"133;A", "133;D;2"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// The first command to end, in a pane started with one, is that command.
func TestCommandExit(t *testing.T) {
	s := testPane(t)
	s.output([]byte("\x1b]133;D;0\x07"))
	if s.info.CommandExit != nil {
		t.Fatal("a pane started with no command took an exit status")
	}
	s.awaiting = true
	s.output([]byte("out\r\n\x1b]133;D;3\x07\x1b]133;D;0\x1b\\"))
	if s.info.CommandExit == nil || *s.info.CommandExit != 3 {
		t.Fatalf("CommandExit = %v, want 3", s.info.CommandExit)
	}
}
