package settings

import (
	"strings"
	"testing"
)

// The keys of what Kero no longer has, other machines' hosts, the command
// line's remote control and browser panes, are no problem in a file, and
// go as the file is saved.
func TestRetiredKeys(t *testing.T) {
	file := `# mine
host = devbox=me@devbox remote-control
listen = tailnet://:7400
listen-allow = tag:ci
remote-updates = true
remote-control = false
browser-block-ads = false
browser-filter-list = easylist
font-size = 14
`
	s, probs := parse(file)
	if len(probs) > 0 {
		t.Fatalf("problems %q", probs)
	}
	if s.FontSize != 14 {
		t.Errorf("font size %v", s.FontSize)
	}
	out := format(s, file)
	for _, k := range retired {
		if strings.Contains(out, k+" =") {
			t.Errorf("%s stayed:\n%s", k, out)
		}
	}
	if out != "# mine\nfont-size = 14\n" {
		t.Errorf("formatted:\n%s", out)
	}
}
