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

// What went with the sessions' status and the coding agents is no problem
// in a file either: the notifications and Dock badge of the status go, as
// do the agents' resuming and history, keybinds to jumping to the session
// that needs you and to resuming a conversation go, and the choices of
// them read as what stands for them now.
func TestRetiredStatusSettings(t *testing.T) {
	for _, awake := range []string{"working", "agents"} {
		testRetiredStatusSettings(t, awake)
	}
}

func testRetiredStatusSettings(t *testing.T, awake string) {
	file := `notify-on-waiting = false
notify-on-done = false
notify-on-error = true
dock-badge = false
dock-bounce = true
notify-sound = true
session-name = lead
keep-computer-awake = ` + awake + `
resume-agents = false
session-history = true
keybind = cmd+j=session.attention
keybind = cmd+shift+o=conversation.resume
keybind = cmd+shift+d=pane.split.down
`
	s, probs := parse(file)
	if len(probs) > 0 {
		t.Fatalf("problems %q", probs)
	}
	if !s.NotifySound {
		t.Error("notify-sound was not kept")
	}
	if s.SessionName != "focused" || s.KeepAwake != "off" {
		t.Errorf("session-name %q, keep-computer-awake %q; want focused and off", s.SessionName, s.KeepAwake)
	}
	if _, ok := s.Shortcuts["session.attention"]; ok || s.Shortcuts["pane.split.down"] == "" {
		t.Errorf("shortcuts %v", s.Shortcuts)
	}
	if _, ok := s.Shortcuts["conversation.resume"]; ok {
		t.Errorf("shortcuts %v", s.Shortcuts)
	}
	out := format(s, file)
	for _, gone := range []string{"notify-on-", "dock-", "session.attention", "conversation.resume", "lead", awake, "resume-agents", "session-history"} {
		if strings.Contains(out, gone) {
			t.Errorf("%s stayed:\n%s", gone, out)
		}
	}
}
