package daemon

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"

	"kero/internal/proto"
)

func testDaemon(t *testing.T) *Daemon {
	t.Helper()
	t.Setenv("KERO_CONFIG", filepath.Join(t.TempDir(), "config"))
	d := &Daemon{dir: t.TempDir(), log: log.New(io.Discard, "", 0), panes: map[string]*pane{},
		subs:     map[*controlConn]struct{}{},
		changeCh: make(chan struct{}, 1), saveCh: make(chan struct{}, 1)}
	d.viewed.Store(new(string))
	d.projects = []proto.Project{{ID: "pr", Name: "repo", Dir: t.TempDir()}}
	return d
}

// An earlier Kero's browser panes are not restored: a session of them
// alone goes, rather than stay saved as one that did not start again.
func TestRestoreDropsBrowserPanes(t *testing.T) {
	d := testDaemon(t)
	saved := savedState{Version: 2, Projects: d.projects, Sessions: []savedSession{{
		ID: "docs", Project: "pr", Name: "docs",
		Panes: []savedPane{{ID: "b1", Dir: d.dir, URL: "https://kero.sh"}},
	}}}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.statePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}
	d.restore()
	if len(d.sessions) != 0 || len(d.panes) != 0 || len(d.unrestored) != 0 {
		t.Fatalf("restored %d sessions, %d panes, kept %d", len(d.sessions), len(d.panes), len(d.unrestored))
	}
	d.saveState()
	data, err = os.ReadFile(d.statePath())
	if err != nil {
		t.Fatal(err)
	}
	var st savedState
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Sessions) != 0 || len(st.Projects) != 1 {
		t.Fatalf("saved %+v, want the project alone", st)
	}
}
