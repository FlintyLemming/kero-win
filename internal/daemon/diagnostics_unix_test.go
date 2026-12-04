//go:build darwin || linux

package daemon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// A restored pane starts its shell alone, not the command it ran, and the
// log exposes neither command arguments nor environment values.
func TestRestoreDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		plain bool
	}{
		{name: "with a command"},
		{name: "ordinary shell", plain: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testDaemon(t)
			var output bytes.Buffer
			d.log = log.New(&output, "", 0)
			argsPath := filepath.Join(d.dir, "args")
			t.Setenv("KERO_TEST_ARGS", argsPath)
			t.Setenv("KERO_TEST_PRIVATE", "private-environment-value")
			// Capture the actual PTY argv without loading the user's shell
			// profile. The name sh selects POSIX argv.
			shell := filepath.Join(d.dir, "sh")
			if err := os.WriteFile(shell, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$KERO_TEST_ARGS\"\nprintf 'END\\n' >> \"$KERO_TEST_ARGS\"\nexec /bin/cat\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			config := fmt.Sprintf("command = %s\n", shell)
			if err := os.WriteFile(os.Getenv("KERO_CONFIG"), []byte(config), 0o600); err != nil {
				t.Fatal(err)
			}
			sp := savedPane{ID: "pane", Dir: d.dir, Command: []string{"private-command-payload"}, Cols: 80, Rows: 24}
			if tc.plain {
				sp.Command = nil
			}
			data, err := json.Marshal(savedState{Version: 2, Sessions: []savedSession{{ID: "session", Panes: []savedPane{sp}}}})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(d.statePath(), data, 0o600); err != nil {
				t.Fatal(err)
			}
			d.restore()
			p := d.panes["pane"]
			if p == nil {
				t.Fatalf("pane not restored: %s", output.String())
			}
			t.Cleanup(func() {
				p.close()
				if p.proc != nil {
					select {
					case <-p.proc.exited:
					case <-time.After(5 * time.Second):
						t.Error("fixture shell did not exit")
					}
				}
			})
			gotLog := output.String()
			for _, private := range []string{"private-command-payload", "private-environment-value"} {
				if strings.Contains(gotLog, private) {
					t.Errorf("log exposed %q: %s", private, gotLog)
				}
			}
			p.mu.Lock()
			unchanged := reflect.DeepEqual(p.info.Command, sp.Command)
			p.mu.Unlock()
			if !unchanged {
				t.Error("restoration changed the saved command")
			}
			var args string
			for deadline := time.Now().Add(5 * time.Second); ; {
				b, _ := os.ReadFile(argsPath)
				args = string(b)
				if strings.HasSuffix(args, "END\n") {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("fixture shell did not record its arguments")
				}
				time.Sleep(time.Millisecond)
			}
			if args != "\nEND\n" {
				t.Errorf("the restored shell ran a command: %q", args)
			}
		})
	}
}
