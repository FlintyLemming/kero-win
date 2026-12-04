package daemon

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"kero/internal/proto"
	"kero/internal/shell"
)

// call runs a control method. Methods taking a pane take a session too,
// for its focused pane.
func (d *Daemon) call(c *controlConn, method string, raw json.RawMessage) (any, error) {
	decode := func(v any) error {
		if len(raw) == 0 {
			return nil
		}
		return json.Unmarshal(raw, v)
	}
	findPane := func(ref string) (*pane, error) {
		if p := d.findPane(ref); p != nil {
			return p, nil
		}
		return nil, fmt.Errorf("no session or pane %q", ref)
	}
	switch method {
	case "state":
		return d.state(), nil

	case "subscribe":
		// The first state goes out under the lock the later ones do, so
		// none of them comes before it.
		d.mu.Lock()
		d.subs[c] = struct{}{}
		st := d.stateLocked()
		c.event(proto.Message{Event: "state", State: &st})
		d.mu.Unlock()
		return true, nil

	case "create", "split":
		var p proto.CreateParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		if method == "split" && p.Split == "" {
			return nil, errors.New("split: which pane?")
		}
		return d.create(p)

	case "close":
		var p proto.CloseParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		return true, d.closeSession(p)

	case "worktree.check":
		var p proto.IDParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		return d.checkWorktree(p.ID)

	case "pane.close":
		var p proto.IDParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		pn, err := findPane(p.ID)
		if err != nil {
			return nil, err
		}
		return true, d.removePane(pn.info.ID)

	case "restart":
		var p proto.IDParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		pn, err := findPane(p.ID)
		if err != nil {
			return nil, err
		}
		return true, pn.restart()

	case "rename":
		var p proto.RenameParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		d.mu.Lock()
		s := d.findSessionLocked(p.ID)
		if s != nil {
			s.name = strings.TrimSpace(p.Name)
		}
		d.mu.Unlock()
		if s == nil {
			return nil, fmt.Errorf("no session %q", p.ID)
		}
		d.changed()
		return true, nil

	case "move":
		var p proto.MoveParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		return true, d.move(p)

	case "focus":
		var p proto.FocusParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		d.mu.Lock()
		s := d.findSessionLocked(p.Session)
		ok := s != nil && slices.ContainsFunc(s.panes, func(o *pane) bool { return o.info.ID == p.Pane })
		if ok {
			s.focus = p.Pane
			if s.zoomed != "" {
				s.zoomed = p.Pane
			}
		}
		d.mu.Unlock()
		if !ok {
			return nil, fmt.Errorf("no pane %q in session %q", p.Pane, p.Session)
		}
		d.changed()
		return true, nil

	case "zoom":
		var p proto.FocusParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		d.mu.Lock()
		s := d.findSessionLocked(p.Session)
		if s != nil {
			if p.Pane == "" || s.zoomed == p.Pane {
				s.zoomed = ""
			} else if slices.ContainsFunc(s.panes, func(o *pane) bool { return o.info.ID == p.Pane }) {
				s.zoomed, s.focus = p.Pane, p.Pane
			}
		}
		d.mu.Unlock()
		if s == nil {
			return nil, fmt.Errorf("no session %q", p.Session)
		}
		d.changed()
		return true, nil

	case "layout":
		var p proto.LayoutParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		d.mu.Lock()
		s := d.findSessionLocked(p.Session)
		ok := s != nil && sameLeaves(p.Layout, s.panes)
		if ok {
			s.layout = p.Layout
			if s.layout.Leaf() {
				s.layout = nil
			}
		}
		d.mu.Unlock()
		if !ok {
			return nil, errors.New("layout: not the session's panes")
		}
		d.changed()
		return true, nil

	case "view":
		var p proto.ViewParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		id := ""
		var panes []*pane
		d.mu.Lock()
		if s := d.findSessionLocked(p.ID); s != nil {
			id, panes = s.id, slices.Clone(s.panes)
		}
		d.mu.Unlock()
		d.viewed.Store(&id)
		for _, pn := range panes {
			pn.mu.Lock()
			pn.info.Unread = false
			dir := pn.info.WorkDir()
			pn.mu.Unlock()
			// What the user looks at is up to date.
			d.git.poke(dir)
		}
		d.changed()
		return true, nil

	case "project.create":
		var p proto.ProjectParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		dir, err := d.cleanDir(p.Dir)
		if err != nil {
			return nil, err
		}
		var info os.FileInfo
		if dir != "" {
			// Opening "." checks read and search access without changing the working directory.
			f, err := os.OpenInRoot(dir, ".")
			if err != nil {
				return nil, err
			}
			info, err = f.Stat()
			closeErr := f.Close()
			if err != nil {
				return nil, err
			}
			if closeErr != nil {
				return nil, closeErr
			}
			if err := checkProjectDir(dir); err != nil {
				return nil, err
			}
		}
		name := strings.TrimSpace(p.Name)
		if name == "" && dir != "" {
			name = filepath.Base(dir)
		}
		if name == "" {
			return nil, errors.New("a project needs a name or a directory")
		}
		for {
			d.mu.Lock()
			projects := slices.Clone(d.projects)
			d.mu.Unlock()
			var existing proto.Project
			for _, pr := range projects {
				if dir == "" || pr.Dir == "" {
					continue
				}
				if pr.Dir == dir {
					existing = pr
					break
				}
				if old, err := os.Stat(pr.Dir); err == nil && os.SameFile(info, old) {
					existing = pr
					break
				}
			}
			d.mu.Lock()
			// Filesystem probes can block on a share; retry if projects changed meanwhile.
			if !slices.Equal(projects, d.projects) {
				d.mu.Unlock()
				continue
			}
			if existing.ID != "" {
				d.mu.Unlock()
				return existing, nil
			}
			pr := proto.Project{
				ID:      newID(),
				Name:    name,
				Dir:     dir,
				Command: strings.TrimSpace(p.Command),
				Shell:   strings.TrimSpace(p.Shell),
			}
			d.projects = append(d.projects, pr)
			d.mu.Unlock()
			d.changed()
			return pr, nil
		}

	case "project.rename":
		var p proto.ProjectParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		name := strings.TrimSpace(p.Name)
		if name == "" {
			return nil, errors.New("a project needs a name")
		}
		d.mu.Lock()
		for i := range d.projects {
			if d.projects[i].ID == p.ID {
				d.projects[i].Name = name
			}
		}
		d.mu.Unlock()
		d.changed()
		return true, nil

	case "project.command":
		var p proto.ProjectParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		cmd := strings.TrimSpace(p.Command)
		if err := d.updateProject(p.ID, func(pr *proto.Project) { pr.Command = cmd }); err != nil {
			return nil, err
		}
		return true, nil

	case "project.shell":
		var p proto.ProjectParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		sh := strings.TrimSpace(p.Shell)
		if err := d.updateProject(p.ID, func(pr *proto.Project) { pr.Shell = sh }); err != nil {
			return nil, err
		}
		return true, nil

	case "project.move":
		var p proto.MoveProjectParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		d.mu.Lock()
		i := slices.IndexFunc(d.projects, func(pr proto.Project) bool { return pr.ID == p.ID })
		if i >= 0 {
			pr := d.projects[i]
			d.projects = slices.Delete(d.projects, i, i+1)
			j := max(0, min(p.Index, len(d.projects)))
			d.projects = slices.Insert(d.projects, j, pr)
		}
		d.mu.Unlock()
		d.changed()
		return true, nil

	case "project.close":
		var p proto.IDParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		d.mu.Lock()
		var ids []string
		for _, s := range d.sessions {
			if s.project == p.ID {
				ids = append(ids, s.id)
			}
		}
		d.projects = slices.DeleteFunc(d.projects, func(pr proto.Project) bool { return pr.ID == p.ID })
		d.mu.Unlock()
		for _, id := range ids {
			d.removeSession(id)
		}
		d.changed()
		return true, nil

	case "git.changes", "git.file":
		var p proto.GitParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		if method == "git.changes" {
			return d.gitChanges(p)
		}
		return d.gitText(p)

	case "fs.list":
		var p proto.FSListParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		return fsList(p)

	case "fs.stat":
		var p proto.FSStatParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		return fsStat(p), nil

	case "fs.read":
		var p proto.FSReadParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		return fsRead(p)

	case "fs.create":
		var p proto.FSCreateParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		return true, d.fsCreate(p)

	case "fs.rename":
		var p proto.FSRenameParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		return true, d.fsRename(p)

	case "fs.write":
		var p proto.FSWriteParams
		if err := decode(&p); err != nil {
			return nil, err
		}
		return d.fsWrite(p)

	case "host.shells":
		return proto.HostShells{
			Default: userShell(),
			Shells:  shell.Available(),
		}, nil

	case "shutdown":
		// Every session ends, for good: the app quits after, and the
		// next run has none to start again.
		d.mu.Lock()
		ids := make([]string, 0, len(d.sessions))
		for _, s := range d.sessions {
			ids = append(ids, s.id)
		}
		d.mu.Unlock()
		for _, id := range ids {
			d.removeSession(id)
		}
		d.saveState()
		return true, nil
	}
	return nil, fmt.Errorf("unknown method %q", method)
}

func (d *Daemon) updateProject(id string, edit func(*proto.Project)) error {
	d.mu.Lock()
	found := false
	for i := range d.projects {
		if d.projects[i].ID == id {
			edit(&d.projects[i])
			found = true
		}
	}
	d.mu.Unlock()
	if !found {
		return fmt.Errorf("no project %q", id)
	}
	d.changed()
	return nil
}
