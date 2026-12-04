package daemon

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	keroclient "kero/internal/client"
	"kero/internal/proto"
)

// Start takes Kero's directory, which a second engine waits for and gives
// up on; the run marker stays while an engine runs, and the next run
// tells of one that never closed, as when the app crashed. The app talks
// to the engine through Dial, and nothing is saved after Close.
func TestStartClose(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KERO_HOME", dir)
	t.Setenv("KERO_CONFIG", filepath.Join(dir, "config"))
	wait := lockWait
	lockWait = 100 * time.Millisecond
	t.Cleanup(func() { lockWait = wait })
	readLog := func() string {
		b, err := os.ReadFile(filepath.Join(dir, "kero.log"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	marker := filepath.Join(dir, "kero.running")

	d, err := Start()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readLog(), "did not close") {
		t.Error("the first run told of an earlier one")
	}
	before, err := os.Stat(marker)
	if err != nil {
		t.Errorf("a running engine has no run marker: %v", err)
	}
	if _, err := Start(); !errors.Is(err, ErrRunning) {
		t.Fatalf("a second engine started: %v", err)
	}
	if after, err := os.Stat(marker); err != nil {
		t.Errorf("the second engine removed the run marker: %v", err)
	} else if before != nil && !before.ModTime().Equal(after.ModTime()) {
		t.Error("the second engine changed the run marker")
	}
	if got := strings.Count(readLog(), "--- run ---"); got != 1 {
		t.Errorf("%d runs logged after the second engine, want 1", got)
	}

	cl, err := keroclient.ConnectVia(d)
	if err != nil {
		t.Fatal(err)
	}
	var st proto.State
	if err := cl.Call("state", nil, &st); err != nil {
		t.Fatal(err)
	}
	cl.Close()

	d.Close()
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Errorf("Close left the run marker: %v", err)
	}
	if _, err := d.Dial(); err == nil {
		t.Error("dialed an engine that closed")
	}
	saved, err := os.ReadFile(d.statePath())
	if err != nil {
		t.Fatalf("Close saved no state: %v", err)
	}
	d.mu.Lock()
	d.projects = append(d.projects, proto.Project{ID: "late", Name: "late"})
	d.mu.Unlock()
	d.saveState()
	if now, _ := os.ReadFile(d.statePath()); !bytes.Equal(now, saved) {
		t.Error("a save after Close changed the state")
	}

	// A run that never closed: its marker stays.
	d, err = Start()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readLog(), "did not close") {
		t.Error("a run that closed was told of as one that did not")
	}
	d.stop()
	d.lock.Close()
	d.logf.Close()
	d, err = Start()
	if err != nil {
		t.Fatal(err)
	}
	got := readLog()
	if strings.Count(got, "the previous run did not close") != 1 {
		t.Errorf("the run that did not close was not told of once: %s", got)
	}
	if strings.Count(got, "--- run ---") != 3 {
		t.Errorf("not 3 runs logged: %s", got)
	}
	d.Close()
}
