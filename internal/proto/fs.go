package proto

// Params and results of the methods the app sees this machine's files
// through kerod with, as the Files tab does.
type (
	// FSListParams list a directory of this machine: Dir, absolute, or ~ and
	// ~/… for the home, "" for the home.
	FSListParams struct {
		Dir    string `json:"dir"`
		Hidden bool   `json:"hidden,omitempty"` // dotfiles too
		// Ignored marks the entries git ignores (FSEntry.Ignored).
		Ignored bool `json:"ignored,omitempty"`
	}
	FSList struct {
		Dir     string    `json:"dir"` // absolute, cleaned
		Parent  string    `json:"parent,omitempty"`
		Home    string    `json:"home"`
		Entries []FSEntry `json:"entries"`
	}
	FSEntry struct {
		Name string `json:"name"`
		Dir  bool   `json:"dir,omitempty"`
		// Repo tells a directory that holds a git repository.
		Repo bool `json:"repo,omitempty"`
		// Ignored tells an entry git ignores, as FSListParams.Ignored
		// asks.
		Ignored bool `json:"ignored,omitempty"`
	}
	// FSStatParams ask about a path printed in a pane: relative to Base,
	// the pane's directory, unless absolute; ~ and ~/… are the home's.
	FSStatParams struct {
		Path string `json:"path"`
		Base string `json:"base,omitempty"`
	}
	FSStat struct {
		Path   string `json:"path"` // absolute
		Exists bool   `json:"exists"`
		Dir    bool   `json:"dir,omitempty"`
		Size   int64  `json:"size,omitempty"`
	}
	// FSReadParams read a file of this machine, of at most Max bytes.
	FSReadParams struct {
		Path string `json:"path"`
		Max  int64  `json:"max,omitempty"`
	}
	FSRead struct {
		Data []byte `json:"data"` // base64 in JSON
	}
	// FSWriteParams write Text to a file of this machine, as the user edited
	// it, when its content still hashes to Hash (git.Hash), as it was
	// read, or whatever it is with Force: the result is the hash of what
	// was written.
	FSWriteParams struct {
		Path  string `json:"path"`
		Hash  string `json:"hash"`
		Text  string `json:"text"`
		Force bool   `json:"force,omitempty"`
	}
	// FSCreateParams make a file of this machine, empty, or a folder (Dir),
	// with the folders it is in; none that is there already.
	FSCreateParams struct {
		Path string `json:"path"`
		Dir  bool   `json:"dir,omitempty"`
	}
	// FSRenameParams move a file or folder of this machine to To, which must
	// be free.
	FSRenameParams struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
)
