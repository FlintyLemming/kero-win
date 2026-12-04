package daemon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"kero/internal/proto"
)

// A pane takes its project's default command when its session was given
// none, and a restore runs that command again as the project now has it;
// a pane saved before kerod told which take it does when that command is
// what it ran.
func TestRestoreCommand(t *testing.T) {
	for _, tc := range []struct {
		name       string
		sp         savedPane
		projectCmd string
		takes      bool
		command    []string
	}{
		{"takes it", savedPane{ProjectCommand: true, Command: []string{"claude"}}, "claude", true, []string{"claude"}},
		{"takes it as changed", savedPane{ProjectCommand: true, Command: []string{"claude"}}, "claude --continue", true, []string{"claude --continue"}},
		{"takes one set later", savedPane{ProjectCommand: true}, "npm run dev", true, []string{"npm run dev"}},
		{"project has none now", savedPane{ProjectCommand: true, Command: []string{"claude"}}, "", true, nil},
		{"saved before, ran it", savedPane{Command: []string{"npm run dev"}}, "npm run dev", true, []string{"npm run dev"}},
		{"ran another", savedPane{Command: []string{"npm test"}}, "npm run dev", false, nil},
		{"ran none", savedPane{}, "npm run dev", false, nil},
		{"no project command", savedPane{}, "", false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			takes, command := restoreCommand(tc.sp, tc.projectCmd)
			if takes != tc.takes || !slices.Equal(command, tc.command) {
				t.Errorf("restoreCommand = %v %q, want %v %q", takes, command, tc.takes, tc.command)
			}
		})
	}
}

// Sessions that took their project's default command run it again after
// kerod restarts, as the project has it then; a split, a session started
// without the project's defaults, with a command of its own or on a page
// comes back as it did.
func TestRestoreRunsProjectCommand(t *testing.T) {
	d := testDaemon(t)
	t.Cleanup(func() { endPanes(d) })
	if err := os.MkdirAll(filepath.Join(d.dir, "sessions"), 0o700); err != nil {
		t.Fatal(err)
	}
	dir := d.projects[0].Dir
	sh := "sh"
	if runtime.GOOS == "windows" {
		sh = "cmd"
	}
	d.projects[0].Shell = sh
	create := func(p proto.CreateParams) proto.Session {
		t.Helper()
		s, err := d.create(p)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	// Started before the project had a default command: it takes the one
	// set later.
	before := create(proto.CreateParams{Project: "pr"})
	d.projects[0].Command = "mkdir created"
	took := create(proto.CreateParams{Project: "pr"})
	split := create(proto.CreateParams{Split: took.ID})
	var splitID string
	for _, p := range split.Panes {
		if p.ID != took.Panes[0].ID {
			splitID = p.ID
		}
	}
	plain := create(proto.CreateParams{Project: "pr", Shell: sh, NoDefaults: true})
	own := create(proto.CreateParams{Project: "pr", Command: []string{"echo", "own"}})
	page := create(proto.CreateParams{Project: "pr", URL: "localhost:3000"})
	waitDir(t, filepath.Join(dir, "created"))

	// The project's default command changes, then kerod ends.
	raw, err := json.Marshal(proto.ProjectParams{ID: "pr", Command: "mkdir restored"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.call(nil, "project.command", raw); err != nil {
		t.Fatal(err)
	}
	d.saveHistories(true)
	d.saveState()
	endPanes(d)
	saved := savedPanes(t, d)
	for id, want := range map[string]bool{
		before.Panes[0].ID: true, took.Panes[0].ID: true,
		splitID: false, plain.Panes[0].ID: false, own.Panes[0].ID: false, page.Panes[0].ID: false,
	} {
		if sp, ok := saved[id]; !ok || sp.ProjectCommand != want {
			t.Errorf("saved pane %s: %+v, want ProjectCommand %v", id, sp, want)
		}
	}

	r := testDaemon(t)
	t.Cleanup(func() { endPanes(r) })
	r.dir = d.dir
	r.restore()
	waitDir(t, filepath.Join(dir, "restored"))
	for _, tc := range []struct {
		name, id string
		takes    bool
		command  []string
	}{
		{"started before", before.Panes[0].ID, true, []string{"mkdir restored"}},
		{"took it", took.Panes[0].ID, true, []string{"mkdir restored"}},
		{"split", splitID, false, nil},
		{"without defaults", plain.Panes[0].ID, false, nil},
		{"own command", own.Panes[0].ID, false, []string{"echo", "own"}},
		{"page", page.Panes[0].ID, false, nil},
	} {
		p := r.panes[tc.id]
		if p == nil {
			t.Errorf("%s: not restored", tc.name)
			continue
		}
		p.mu.Lock()
		takes, command := p.projectCmd, slices.Clone(p.info.Command)
		p.mu.Unlock()
		if takes != tc.takes || !slices.Equal(command, tc.command) {
			t.Errorf("%s: restored taking %v, command %q; want %v, %q", tc.name, takes, command, tc.takes, tc.command)
		}
	}

	// The next restore runs it again.
	r.saveState()
	if sp := savedPanes(t, r)[took.Panes[0].ID]; !sp.ProjectCommand || !slices.Equal(sp.Command, []string{"mkdir restored"}) {
		t.Errorf("saved again %+v, want ProjectCommand and [mkdir restored]", sp)
	}
}

// endPanes ends a daemon's shells as its end does, leaving its state and
// histories, and waits for them, which on Windows hold their directories.
func endPanes(d *Daemon) {
	d.mu.Lock()
	panes := make([]*pane, 0, len(d.panes))
	for _, p := range d.panes {
		panes = append(panes, p)
	}
	d.mu.Unlock()
	for _, p := range panes {
		p.mu.Lock()
		proc := p.proc
		p.mu.Unlock()
		p.close()
		if proc != nil {
			select {
			case <-proc.exited:
			case <-time.After(5 * time.Second):
			}
		}
	}
}

// savedPanes reads the panes of a daemon's state.json, by id.
func savedPanes(t *testing.T, d *Daemon) map[string]savedPane {
	t.Helper()
	data, err := os.ReadFile(d.statePath())
	if err != nil {
		t.Fatal(err)
	}
	var st savedState
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	panes := map[string]savedPane{}
	for _, ss := range st.Sessions {
		for _, sp := range ss.Panes {
			panes[sp.ID] = sp
		}
	}
	return panes
}

// waitDir waits for a command to make a directory.
func waitDir(t *testing.T, dir string) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("no %s: the command did not run", dir)
		}
	}
}
