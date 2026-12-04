package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"kero/internal/git"
	"kero/internal/proto"
)

// The methods the app sees this machine's files through, as the Files tab
// does. They read and write what the user kerod runs as can, as the
// panes' programs do.

// maxEntries bounds a directory's listing.
const maxEntries = 5000

// hostPath makes a path of this machine absolute: ~ and ~/… are the
// home's, a relative one is base's (the home's when base is "").
func hostPath(p, base string) string {
	p = strings.TrimSpace(p)
	switch {
	case p == "" || p == "~":
		return proto.Home()
	case strings.HasPrefix(p, "~/") || runtime.GOOS == "windows" && strings.HasPrefix(p, `~\`):
		return filepath.Join(proto.Home(), p[2:])
	case filepath.IsAbs(p):
		return filepath.Clean(p)
	}
	if base == "" {
		base = proto.Home()
	}
	return filepath.Join(hostPath(base, ""), p)
}

func fsList(p proto.FSListParams) (proto.FSList, error) {
	dir := hostPath(p.Dir, "")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return proto.FSList{}, err
	}
	out := proto.FSList{Dir: dir, Home: proto.Home(), Entries: []proto.FSEntry{}}
	if parent := filepath.Dir(dir); parent != dir {
		out.Parent = parent
	}
	repos := 0
	for _, e := range entries {
		name := e.Name()
		if !p.Hidden && strings.HasPrefix(name, ".") {
			continue
		}
		fe := proto.FSEntry{Name: name, Dir: e.IsDir()}
		if e.Type()&os.ModeSymlink != 0 {
			if st, err := os.Stat(filepath.Join(dir, name)); err == nil {
				fe.Dir = st.IsDir()
			}
		}
		if fe.Dir && repos < 500 {
			repos++
			if _, err := os.Stat(filepath.Join(dir, name, ".git")); err == nil {
				fe.Repo = true
			}
		}
		out.Entries = append(out.Entries, fe)
		if len(out.Entries) >= maxEntries {
			break
		}
	}
	if p.Ignored {
		names := make([]string, len(out.Entries))
		for i, e := range out.Entries {
			names[i] = e.Name
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		ignored := git.Ignored(ctx, dir, names)
		cancel()
		for i := range out.Entries {
			out.Entries[i].Ignored = ignored[out.Entries[i].Name]
		}
	}
	slices.SortFunc(out.Entries, func(a, b proto.FSEntry) int {
		if a.Dir != b.Dir {
			if a.Dir {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out, nil
}

func fsStat(p proto.FSStatParams) proto.FSStat {
	path := hostPath(p.Path, p.Base)
	st, err := os.Stat(path)
	if err != nil {
		return proto.FSStat{Path: path}
	}
	return proto.FSStat{Path: path, Exists: true, Dir: st.IsDir(), Size: st.Size()}
}

// maxRead bounds what fs.read reads: an image to preview.
const maxRead = 32 << 20

func fsRead(p proto.FSReadParams) (proto.FSRead, error) {
	limit := p.Max
	if limit <= 0 || limit > maxRead {
		limit = maxRead
	}
	f, err := os.Open(hostPath(p.Path, ""))
	if err != nil {
		return proto.FSRead{}, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || st.IsDir() {
		return proto.FSRead{}, fmt.Errorf("%s is no file", p.Path)
	} else if st.Size() > limit {
		return proto.FSRead{}, fmt.Errorf("%s is larger than %d bytes", p.Path, limit)
	}
	b, err := io.ReadAll(io.LimitReader(f, limit))
	return proto.FSRead{Data: b}, err
}

// fsWrite writes a file the user edited in the app, as it was read, or
// over whatever it is now, forced, as the user chose to.
func (d *Daemon) fsWrite(p proto.FSWriteParams) (string, error) {
	path := hostPath(p.Path, "")
	hash := p.Hash
	if p.Force {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		hash = git.Hash(b)
	}
	if err := git.WriteFile(path, hash, p.Text); err != nil {
		return "", err
	}
	d.pokeAt(path)
	return git.Hash([]byte(p.Text)), nil
}

// pokeAt has the panes where a file is, its worktree else its directory,
// show their changes anew, as the user changed it.
func (d *Daemon) pokeAt(path string) {
	root := filepath.Dir(path)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	if r, err := git.Open(ctx, root); err == nil {
		root = r.Root
	}
	cancel()
	var dirs []string
	d.mu.Lock()
	for _, o := range d.panes {
		o.mu.Lock()
		if dir := o.info.WorkDir(); dir != "" && (proto.Within(dir, root) || proto.Within(path, dir)) {
			dirs = append(dirs, dir)
		}
		o.mu.Unlock()
	}
	d.mu.Unlock()
	for _, dir := range dirs {
		d.git.poke(dir)
	}
}

// changeable returns a path of this machine the user may make, move or
// delete: absolute, and neither the root of its volume nor the home.
func changeable(p string) (string, error) {
	if !filepath.IsAbs(p) {
		return "", fmt.Errorf("%s is not an absolute path", p)
	}
	p = filepath.Clean(p)
	if filepath.Dir(p) == p || p == filepath.Clean(proto.Home()) {
		return "", fmt.Errorf("%s can't change", p)
	}
	return p, nil
}

// fsCreate makes a file, empty, or a folder, with the folders it is in.
func (d *Daemon) fsCreate(p proto.FSCreateParams) error {
	path, err := changeable(p.Path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if p.Dir {
		err = os.Mkdir(path, 0o755)
	} else {
		var f *os.File
		if f, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644); err == nil {
			err = f.Close()
		}
	}
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s is there already", filepath.Base(path))
	}
	if err == nil {
		d.pokeAt(path)
	}
	return err
}

// fsRename moves a file or folder to a path that is free, or to another
// case of its own name.
func (d *Daemon) fsRename(p proto.FSRenameParams) error {
	from, err := changeable(p.From)
	if err != nil {
		return err
	}
	to, err := changeable(p.To)
	if err != nil {
		return err
	}
	if st, err := os.Lstat(to); err == nil {
		if fst, ferr := os.Lstat(from); ferr != nil || !os.SameFile(st, fst) {
			return fmt.Errorf("%s is there already", filepath.Base(to))
		}
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	if err := os.Rename(from, to); err != nil {
		return err
	}
	d.pokeAt(from)
	d.pokeAt(to)
	return nil
}
