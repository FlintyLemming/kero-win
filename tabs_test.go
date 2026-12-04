package main

import (
	"encoding/json"
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"kero/internal/actions"
	"kero/internal/proto"
	"kero/locales"

	"github.com/egoist/mygo/ui"
)

func topTabsTestApp(t *testing.T) *App {
	t.Helper()
	a := testApp(t)
	a.set.TopTabs = true
	a.st = proto.State{
		Projects: []proto.Project{
			{ID: "p1", Name: "Alpha", Dir: "/code/alpha"},
			{ID: "p2", Name: "Beta", Dir: "/code/beta"},
		},
		Sessions: []proto.Session{
			{ID: "s1", Project: "p1", Name: "one", Pane: proto.Pane{ID: "a", Process: "zsh", Dir: "/code/alpha"}, Panes: []proto.Pane{{ID: "a", Process: "zsh", Dir: "/code/alpha"}}},
			{ID: "s2", Project: "p1", Name: "two", Pane: proto.Pane{ID: "b", Process: "zsh", Dir: "/code/alpha"}, Panes: []proto.Pane{{ID: "b", Process: "zsh", Dir: "/code/alpha"}}},
			{ID: "s3", Project: "p2", Name: "three", Pane: proto.Pane{ID: "c", Process: "zsh", Dir: "/code/beta"}, Panes: []proto.Pane{{ID: "c", Process: "zsh", Dir: "/code/beta"}}},
			{ID: "s4", Project: "p2", Name: "four", Pane: proto.Pane{ID: "d", Process: "zsh", Dir: "/code/beta"}, Panes: []proto.Pane{{ID: "d", Process: "zsh", Dir: "/code/beta"}}},
		},
	}
	a.selected = "s1"
	a.selectedProject = "p1"
	for _, s := range a.st.Sessions {
		for _, p := range s.Panes {
			a.terms[p.ID] = &termEntry{}
		}
	}
	return a
}

func TestTopTabsSettingToggle(t *testing.T) {
	a := testApp(t)
	if a.set.TopTabs {
		t.Fatal("TopTabs should default to false")
	}
	tt := ui.NewTester(a.settingsView, 780, 900)
	a.ss.query = "top-tabs"
	tt.Frame()
	if !tt.HasText(locales.SetTopTabs()) {
		t.Fatalf("missing setting %q in search results; texts=%q", locales.SetTopTabs(), tt.Texts())
	}
	row, ok := tt.Find(locales.SetTopTabs())
	if !ok {
		t.Fatal("missing setting row bounds")
	}
	// Click the toggle switch near the right edge of the setting row.
	tt.ClickAt(716, row.Y+row.H)
	tt.Frame()
	if !a.set.TopTabs {
		t.Fatalf("clicking top-tabs switch did not enable TopTabs (row=%+v)", row)
	}
}

func TestTopTabsLayoutAndProjectSwitching(t *testing.T) {
	a := topTabsTestApp(t)
	tt := ui.NewTester(a.view, 1100, 640)
	tt.Frame()

	// Projects are in the left sidebar; non-selected project sessions are not.
	alpha, ok := tt.Find("Alpha")
	if !ok || alpha.X >= a.prefs.SidebarWidth {
		t.Fatalf("Alpha project not in sidebar: found=%v bounds=%+v", ok, alpha)
	}
	beta, ok := tt.Find("Beta")
	if !ok || beta.X >= a.prefs.SidebarWidth {
		t.Fatalf("Beta project not in sidebar: found=%v bounds=%+v", ok, beta)
	}
	if tt.HasText("three") || tt.HasText("four") {
		t.Fatalf("sessions of unselected project should not appear; texts=%q", tt.Texts())
	}

	// Selected project's sessions appear horizontally along the top bar.
	tab1, ok1 := tt.Find("one")
	tab2, ok2 := tt.Find("two")
	if !ok1 || !ok2 {
		t.Fatalf("missing top tabs: one=%v two=%v texts=%q", ok1, ok2, tt.Texts())
	}
	if tab1.X < a.prefs.SidebarWidth || tab2.X <= tab1.X || tab1.Y >= topBar || tab2.Y >= topBar {
		t.Fatalf("tabs not positioned horizontally in top bar: tab1=%+v tab2=%+v", tab1, tab2)
	}

	// Clicking tab two selects s2.
	if err := tt.Click("two"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.selected != "s2" {
		t.Fatalf("selected = %q, want s2", a.selected)
	}

	// Switching project in sidebar shows Beta's tabs along the top.
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.selected != "s3" {
		t.Fatalf("after clicking Beta, selected = %q, want s3", a.selected)
	}
	if tt.HasText("two") || !tt.HasText("three") || !tt.HasText("four") {
		t.Fatalf("top bar did not switch to Beta tabs: texts=%q", tt.Texts())
	}

	// Select tab four in Beta, then jump back to Alpha -> Alpha remembers s2.
	if err := tt.Click("four"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.selected != "s4" {
		t.Fatalf("selected = %q, want s4", a.selected)
	}
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.selected != "s2" {
		t.Fatalf("returning to Alpha selected %q, want remembered s2", a.selected)
	}

	// Next/Prev session stays within the selected project's tabs.
	a.selectOffset(1)
	if a.selected != "s1" {
		t.Fatalf("selectOffset(1) from s2 = %q, want s1", a.selected)
	}

	// Cmd/Ctrl+2 switches to project 2 (Beta), restoring s4.
	tt.Key(ui.Cmd, ui.Key2)
	tt.Frame()
	if a.selected != "s4" {
		t.Fatalf("Cmd+2 selected %q, want Beta's remembered s4", a.selected)
	}
}

// A workspace's row ends in no status, as a session's tab shows none but
// for a shell that exited: nothing while its sessions run programs, sit at
// their prompts or exited. Its close button takes that place while the row
// is hovered.
func TestTopTabsProjectNoStatus(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%t", dark), func(t *testing.T) {
			a := topTabsTestApp(t)
			tt := ui.NewTester(a.view, 1100, 640)
			tt.SetDark(dark)
			tt.Frame()
			// The place at the end of a workspace's row, which its close
			// button takes while the row is hovered.
			slot := func(name string) image.Rectangle {
				t.Helper()
				row, ok := tt.Find(name)
				if !ok {
					t.Fatalf("no workspace %q; texts %q", name, tt.Texts())
				}
				tt.Move(row.X+row.W/2, row.Y+row.H/2)
				tt.Frame()
				b, ok := tt.Find(locales.SidebarCloseProject())
				if !ok {
					t.Fatalf("hovering %s showed no close button", name)
				}
				tt.Move(1000, 600)
				tt.Advance(time.Second)
				tt.Frame()
				return image.Rect(int(b.X), int(b.Y), int(b.X+b.W), int(b.Y+b.H))
			}
			// blank tells a place shows nothing: one color throughout.
			blank := func(r image.Rectangle) bool {
				img := tt.Image()
				first := img.RGBAAt(r.Min.X, r.Min.Y)
				for y := r.Min.Y; y < r.Max.Y; y++ {
					for x := r.Min.X; x < r.Max.X; x++ {
						if img.RGBAAt(x, y) != first {
							return false
						}
					}
				}
				return true
			}
			alpha, beta := slot("Alpha"), slot("Beta")
			shot(t, tt, fmt.Sprintf("project-status-dark=%t", dark))
			for _, st := range []proto.Status{proto.Idle, proto.Exited} {
				for i := range a.st.Sessions {
					a.st.Sessions[i].Status = st
				}
				tt.Frame()
				if !blank(alpha) {
					t.Errorf("the workspace shown, its sessions %s, shows a status", st)
				}
				if !blank(beta) {
					t.Errorf("a workspace whose sessions are %s shows a status", st)
				}
			}
		})
	}
}

func TestTopTabsEmptyProjectAndNewSession(t *testing.T) {
	a := topTabsTestApp(t)
	a.st.Projects = append(a.st.Projects, proto.Project{ID: "p3", Name: "EmptyProj", Dir: "/code/empty"})

	created := make(chan proto.CreateParams, 1)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method == "create" {
			var p proto.CreateParams
			_ = json.Unmarshal(raw, &p)
			created <- p
			return proto.Session{ID: "s5", Project: p.Project, Name: "five"}, nil
		}
		return nil, nil
	})
	a.local().conn = connReady
	a.local().cl = cl
	defer stop()

	tt := ui.NewTester(a.view, 1100, 640)
	tt.Frame()
	if err := tt.Click("EmptyProj"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.selected != "" {
		t.Fatalf("empty project left session %q selected", a.selected)
	}
	if !tt.HasText(locales.NewSessionIn("EmptyProj")) {
		t.Fatalf("missing empty project CTA; texts=%q", tt.Texts())
	}
	if err := tt.Click(locales.NewSessionIn("EmptyProj")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	select {
	case p := <-created:
		if p.Project != "p3" {
			t.Fatalf("created project = %q, want p3", p.Project)
		}
	case <-time.After(time.Second):
		t.Fatal("clicking new session in empty project did not call create")
	}
}

func TestTopTabsHoverCloseAndHiddenSidebar(t *testing.T) {
	a := topTabsTestApp(t)
	a.st.Sessions[0].Process = ""
	a.st.Sessions[0].Status = proto.Idle // non-busy so close proceeds directly
	closed := make(chan string, 1)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method == "close" {
			var p proto.CloseParams
			_ = json.Unmarshal(raw, &p)
			closed <- p.ID
		}
		return nil, nil
	})
	a.local().cl = cl
	defer stop()

	tt := ui.NewTester(a.view, 1100, 640)
	tt.Frame()

	// Hover tab one and click its close button without selecting another project.
	tab1, ok := tt.Find("one")
	if !ok {
		t.Fatal("missing tab one")
	}
	tt.Move(tab1.X+tab1.W/2, tab1.Y+tab1.H/2)
	tt.Frame()
	btn, ok := tt.Find(locales.ActionCloseSession())
	if !ok {
		t.Fatal("tab close button did not appear on hover")
	}
	tt.ClickAt(btn.X+btn.W/2, btn.Y+btn.H/2)
	tt.Frame()
	select {
	case id := <-closed:
		if id != "s1" {
			t.Fatalf("closed = %q, want s1", id)
		}
	case <-time.After(time.Second):
		t.Fatal("close RPC was not called")
	}
	if a.selected != "s2" {
		t.Fatalf("after closing s1, selected = %q, want s2", a.selected)
	}

	// Hide left sidebar and confirm show-sidebar button sits left of tabs without overlap.
	a.prefs.SidebarHidden = true
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	showBtn, ok := tt.Find(a.tip(locales.SidebarShow(), "sidebar.toggle"))
	if !ok {
		t.Fatalf("show-sidebar button missing from top bar when sidebar hidden; texts=%q", tt.Texts())
	}
	tab2, ok := tt.Find("two")
	if !ok {
		t.Fatal("missing remaining tab two")
	}
	if showBtn.Y >= topBar || showBtn.X+showBtn.W > tab2.X {
		t.Fatalf("show-sidebar %+v overlaps tab2 %+v or outside topBar", showBtn, tab2)
	}
	tt.ClickAt(showBtn.X+showBtn.W/2, showBtn.Y+showBtn.H/2)
	tt.Frame()
	if a.prefs.SidebarHidden {
		t.Fatal("clicking show-sidebar did not restore sidebar")
	}
}

func TestTopTabsDragReorder(t *testing.T) {
	a := topTabsTestApp(t)
	a.st.Sessions = []proto.Session{
		{ID: "s1", Project: "p1", Name: "one", Pane: proto.Pane{ID: "a", Process: "zsh", Dir: "/code/alpha"}, Panes: []proto.Pane{{ID: "a"}}},
		{ID: "s2", Project: "p1", Name: "two", Pane: proto.Pane{ID: "b", Process: "zsh", Dir: "/code/alpha"}, Panes: []proto.Pane{{ID: "b"}}},
		{ID: "s3", Project: "p1", Name: "three", Pane: proto.Pane{ID: "c", Process: "zsh", Dir: "/code/alpha"}, Panes: []proto.Pane{{ID: "c"}}},
	}
	a.terms["c"] = &termEntry{}
	moved := make(chan proto.MoveParams, 1)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method == "move" {
			var p proto.MoveParams
			_ = json.Unmarshal(raw, &p)
			moved <- p
		}
		return nil, nil
	})
	a.local().cl = cl
	defer stop()

	tt := ui.NewTester(a.view, 1100, 640)
	tt.Frame()
	tab1, ok1 := tt.Find("one")
	tab3, ok3 := tt.Find("three")
	if !ok1 || !ok3 {
		t.Fatalf("missing tabs: one=%v three=%v", ok1, ok3)
	}
	sx, sy := tab1.X+tab1.W/2, tab1.Y+tab1.H/2
	tx, ty := tab3.X+tab3.W-6, tab3.Y+tab3.H/2
	tt.Press(sx, sy)
	for step := 1; step <= 8; step++ {
		f := float32(step) / 8
		tt.Move(sx+(tx-sx)*f, sy+(ty-sy)*f)
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	tt.Release(tx, ty)
	tt.Frame()
	tt.Frame()
	select {
	case p := <-moved:
		if p.ID != "s1" || p.Project != "p1" || p.Index != 2 {
			t.Fatalf("moved = %+v, want ID=s1 Project=p1 Index=2", p)
		}
	case <-time.After(time.Second):
		t.Fatal("dragging tab did not send move RPC")
	}
}

func TestTopTabsMiddleClickClose(t *testing.T) {
	a := topTabsTestApp(t)
	a.st.Sessions[0].Process = ""
	a.st.Sessions[0].Status = proto.Idle
	a.st.Sessions[1].Process = ""
	a.st.Sessions[1].Status = proto.Idle
	closed := make(chan string, 4)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method == "close" {
			var p proto.CloseParams
			_ = json.Unmarshal(raw, &p)
			closed <- p.ID
		}
		return nil, nil
	})
	a.local().cl = cl
	defer stop()

	tt := ui.NewTester(a.view, 1100, 640)
	tt.Frame()

	tab1, ok1 := tt.Find("one")
	tab2, ok2 := tt.Find("two")
	if !ok1 || !ok2 {
		t.Fatalf("missing tabs: one=%v two=%v", ok1, ok2)
	}

	// Dragging off the tab before releasing middle button does not close it.
	tt.PressButton(2, tab2.X+tab2.W/2, tab2.Y+tab2.H/2)
	tt.Frame()
	tt.Move(tab2.X+tab2.W/2, tab2.Y+tab2.H+40)
	tt.ReleaseButton(2, tab2.X+tab2.W/2, tab2.Y+tab2.H+40)
	tt.Frame()
	select {
	case id := <-closed:
		t.Fatalf("releasing outside tab closed %q", id)
	default:
	}

	// Canceling a middle press does not close the tab.
	tt.PressButton(2, tab2.X+tab2.W/2, tab2.Y+tab2.H/2)
	tt.Frame()
	tt.CancelPress()
	tt.Frame()
	select {
	case id := <-closed:
		t.Fatalf("canceled middle press closed %q", id)
	default:
	}

	// Middle-clicking while renaming does not close the tab.
	a.startRename("s2")
	tt.Frame()
	tt.PressButton(2, tab2.X+tab2.W/2, tab2.Y+tab2.H/2)
	tt.ReleaseButton(2, tab2.X+tab2.W/2, tab2.Y+tab2.H/2)
	tt.Frame()
	select {
	case id := <-closed:
		t.Fatalf("middle-clicking renaming tab closed %q", id)
	default:
	}
	a.renaming = ""
	tt.Frame()

	// Middle-clicking an inactive tab closes it without changing a.selected.
	tt.PressButton(2, tab2.X+tab2.W/2, tab2.Y+tab2.H/2)
	tt.ReleaseButton(2, tab2.X+tab2.W/2, tab2.Y+tab2.H/2)
	tt.Frame()
	select {
	case id := <-closed:
		if id != "s2" {
			t.Fatalf("closed = %q, want s2", id)
		}
	case <-time.After(time.Second):
		t.Fatal("middle-clicking inactive tab did not close it")
	}
	if a.selected != "s1" {
		t.Fatalf("selected = %q, want s1", a.selected)
	}

	// Middle-clicking a busy tab when ConfirmClose is enabled opens confirmation.
	a.set.ConfirmClose = true
	a.st.Sessions[0].Process = "vim"
	tt.Frame()
	tab1, ok1 = tt.Find("one")
	if !ok1 {
		t.Fatal("missing tab one")
	}
	tt.PressButton(2, tab1.X+tab1.W/2, tab1.Y+tab1.H/2)
	tt.ReleaseButton(2, tab1.X+tab1.W/2, tab1.Y+tab1.H/2)
	tt.Frame()
	if a.confirm == nil || !a.confirm.open {
		t.Fatal("middle-clicking busy tab did not open confirmation dialog")
	}
	select {
	case id := <-closed:
		t.Fatalf("busy tab closed without confirmation: %q", id)
	default:
	}
	a.confirm = nil

	// Middle-clicking a non-busy active tab closes it immediately.
	a.st.Sessions[0].Process = ""
	a.st.Sessions[0].Status = proto.Idle
	tt.Frame()
	tt.PressButton(2, tab1.X+tab1.W/2, tab1.Y+tab1.H/2)
	tt.ReleaseButton(2, tab1.X+tab1.W/2, tab1.Y+tab1.H/2)
	tt.Frame()
	select {
	case id := <-closed:
		if id != "s1" {
			t.Fatalf("closed = %q, want s1", id)
		}
	case <-time.After(time.Second):
		t.Fatal("middle-clicking active tab did not close it")
	}
}

func TestTopTabsNewTabRightClickShellMenu(t *testing.T) {
	a := topTabsTestApp(t)
	a.st.Projects[0].Command = "npm run dev"
	a.st.Projects[0].Shell = "pwsh"
	a.st.Projects = append(a.st.Projects, proto.Project{ID: "p3", Name: "EmptyProj", Dir: "/code/empty", Command: "vite", Shell: "pwsh"})
	a.st.Sessions[0].Dir = "/code/alpha/sub"
	a.st.Sessions[0].Panes[0].Dir = "/code/alpha/sub"

	customDir := t.TempDir()
	a.set.NewSessionDir = "custom"
	a.set.NewSessionPath = customDir
	a.set.Shell = "/custom/fish"

	a.local().shellsLoaded = true
	a.local().shells = []proto.ShellOption{
		{ID: "pwsh", Name: "PowerShell", Kind: "pwsh"},
		{ID: "cmd", Name: "Command Prompt", Kind: "cmd"},
		{ID: "wsl:Ubuntu", Name: "Ubuntu", Kind: "wsl"},
	}

	created := make(chan proto.CreateParams, 4)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method == "create" {
			var p proto.CreateParams
			_ = json.Unmarshal(raw, &p)
			created <- p
			return proto.Session{ID: "s-new-" + p.Shell, Project: p.Project, Name: p.Shell}, nil
		}
		return nil, nil
	})
	a.local().conn = connReady
	a.local().cl = cl
	defer stop()

	tt := ui.NewTester(a.view, 1100, 640)
	tt.Frame()

	newTabLabel := a.tip(locales.ActionNewSession(), "session.new")

	// Left-click keeps standard new-tab behavior (applying NewSessionDir).
	if err := tt.Click(newTabLabel); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	select {
	case p := <-created:
		if p.Project != "p1" || p.NoDefaults || p.Dir != customDir {
			t.Fatalf("left-click create = %+v, want Project=p1 NoDefaults=false Dir=%q", p, customDir)
		}
	case <-time.After(time.Second):
		t.Fatal("left-clicking new-tab + did not create a session")
	}

	// Re-select s1 and set NewSessionDir = "current", then right-click + and choose Ubuntu.
	a.selectSession("s1")
	a.set.NewSessionDir = "current"
	tt.Frame()

	// The menu is the new-tab menu, drawn in the window where + is clicked.
	choose := func(item string) {
		t.Helper()
		if err := tt.RightClick(newTabLabel); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !a.newTabContext {
			t.Fatal("right-clicking + did not open the new-tab menu")
		}
		if err := tt.Click(item); err != nil {
			t.Fatalf("%v; texts %q", err, tt.Texts())
		}
		tt.Frame()
	}
	choose("Ubuntu")
	select {
	case p := <-created:
		if p.Project != "p1" || p.After != "s1" || p.Shell != "wsl:Ubuntu" || !p.NoDefaults || p.Dir != "" || len(p.Command) != 0 {
			t.Fatalf("right-click Ubuntu create = %+v, want Project=p1 After=s1 Shell=wsl:Ubuntu NoDefaults=true Dir=\"\" Command=nil", p)
		}
	case <-time.After(time.Second):
		t.Fatal("right-click Ubuntu did not call create")
	}

	// Right-click + and choose Command Prompt (localized label) in an empty workspace.
	if err := tt.Click("EmptyProj"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	choose(locales.ShellCommandPrompt())
	select {
	case p := <-created:
		if p.Project != "p3" || p.Shell != "cmd" || !p.NoDefaults || p.Dir != "" || len(p.Command) != 0 {
			t.Fatalf("empty workspace cmd create = %+v, want Project=p3 Shell=cmd NoDefaults=true Dir=\"\" Command=nil", p)
		}
	case <-time.After(time.Second):
		t.Fatal("right-click cmd in empty workspace did not call create")
	}

	// Custom configured shell (not in host shells list) is also selectable.
	choose("fish")
	select {
	case p := <-created:
		if p.Project != "p3" || p.Shell != "/custom/fish" || !p.NoDefaults || p.Dir != "" {
			t.Fatalf("custom shell create = %+v, want Project=p3 Shell=/custom/fish NoDefaults=true Dir=\"\"", p)
		}
	case <-time.After(time.Second):
		t.Fatal("right-click custom shell did not call create")
	}
}

// The new-tab button is a split button: its chevron opens a menu of the
// shells, each with its Ctrl+Shift+number, then Settings, the command
// palette and About; a shell chosen there, or by its keys, starts as the
// right-click menu's do, without the defaults.
func TestTopTabsNewTabSplitMenu(t *testing.T) {
	a := topTabsTestApp(t)
	a.st.Projects[0].Command = "npm run dev"
	a.local().shellsLoaded = true
	a.local().shells = []proto.ShellOption{
		{ID: "pwsh", Name: "PowerShell", Kind: "pwsh"},
		{ID: "cmd", Name: "Command Prompt", Kind: "cmd"},
		{ID: "wsl:Ubuntu", Name: "Ubuntu", Kind: "wsl"},
	}
	created := make(chan proto.CreateParams, 4)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method == "create" {
			var p proto.CreateParams
			_ = json.Unmarshal(raw, &p)
			created <- p
			return proto.Session{ID: "s-new-" + p.Shell, Project: p.Project, Name: p.Shell}, nil
		}
		return nil, nil
	})
	a.local().conn = connReady
	a.local().cl = cl
	defer stop()
	want := func(what, shell string) {
		t.Helper()
		select {
		case p := <-created:
			if p.Project != "p1" || p.Shell != shell || !p.NoDefaults || len(p.Command) != 0 {
				t.Fatalf("%s created %+v, want Project=p1 Shell=%s NoDefaults=true and no command", what, p, shell)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s did not create a session", what)
		}
	}

	tt := ui.NewTester(a.view, 1100, 640)
	tt.Frame()
	if tt.HasText("Ubuntu") {
		t.Fatal("the new-tab menu shows before the chevron is clicked")
	}
	if err := tt.Click(locales.TabsNewSessionMenu()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.newTabMenu {
		t.Fatal("clicking the chevron did not open the new-tab menu")
	}
	shot(t, tt, "new-tab-menu")
	settings := strings.TrimSuffix(actionTitle("settings.open"), "…")
	for _, s := range []string{"PowerShell", locales.ShellCommandPrompt(), "Ubuntu", settings, locales.TabsCommandPalette(), locales.TabsAbout(),
		shellKeysText(0), shellKeysText(2), a.keys("settings.open"), a.keys("palette.open")} {
		if !tt.HasText(s) {
			t.Errorf("the new-tab menu has no %q; texts %q", s, tt.Texts())
		}
	}
	plus, _ := tt.Find(a.tip(locales.ActionNewSession(), "session.new"))
	ubuntu, _ := tt.Find("Ubuntu")
	if ubuntu.Y < plus.Y+plus.H || ubuntu.X < plus.X {
		t.Errorf("the menu is not below the button: Ubuntu at %+v, + at %+v", ubuntu, plus)
	}
	if err := tt.Click("Ubuntu"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	want("choosing Ubuntu", "wsl:Ubuntu")
	if a.newTabMenu || tt.HasText(locales.TabsCommandPalette()) {
		t.Fatal("the new-tab menu stayed open after choosing a shell")
	}

	// The keys move through it, and Enter chooses.
	a.selectSession("s1")
	if err := tt.Click(locales.TabsNewSessionMenu()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	want("Down, Down, Enter", "cmd")

	// Ctrl+Shift+number starts the shell of that place.
	a.selectSession("s1")
	tt.Frame()
	tt.Key(shellKeyMods, ui.Key1)
	tt.Frame()
	want("Ctrl+Shift+1", "pwsh")
	tt.Key(shellKeyMods, ui.Key9) // past the shells: nothing
	tt.Frame()
	select {
	case p := <-created:
		t.Fatalf("Ctrl+Shift+9 with three shells created %+v", p)
	case <-time.After(100 * time.Millisecond):
	}

	// The command palette, from the menu.
	if err := tt.Click(locales.TabsNewSessionMenu()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(locales.TabsCommandPalette()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.pal.open {
		t.Fatal("Command Palette in the new-tab menu did not open the palette")
	}
}

// The new-tab menu's shells: those found, then Settings' own when it is
// none of them, with the one + starts marked: the workspace's shell, else
// Settings', else the login shell.
func TestNewTabShells(t *testing.T) {
	a := topTabsTestApp(t)
	a.local().shellsLoaded = true
	a.local().shells = []proto.ShellOption{
		{ID: "pwsh", Name: "PowerShell", Path: `C:\Program Files\PowerShell\7\pwsh.exe`, Kind: "pwsh"},
		{ID: "cmd", Name: "Command Prompt", Path: `C:\Windows\System32\cmd.exe`, Kind: "cmd"},
		{ID: "wsl:Ubuntu", Name: "Ubuntu", Kind: "wsl"},
	}
	defaults := func(project string) []string {
		var ids []string
		for _, sh := range a.newTabShells(project) {
			if sh.def {
				ids = append(ids, sh.id)
			}
		}
		return ids
	}
	ids := func(project string) []string {
		var ids []string
		for _, sh := range a.newTabShells(project) {
			ids = append(ids, sh.id)
		}
		return ids
	}

	a.set.Shell = "wsl:Ubuntu"
	if got := defaults("p1"); !slices.Equal(got, []string{"wsl:Ubuntu"}) {
		t.Errorf("default with Settings' shell = %q, want wsl:Ubuntu", got)
	}
	a.st.Projects[0].Shell = "CMD.EXE"
	if got := defaults("p1"); !slices.Equal(got, []string{"cmd"}) {
		t.Errorf("default with the workspace's cmd.exe = %q, want cmd", got)
	}
	if got := defaults("p2"); !slices.Equal(got, []string{"wsl:Ubuntu"}) {
		t.Errorf("default of another workspace = %q, want Settings' wsl:Ubuntu", got)
	}

	// Settings' shell by a path of one found is that one, not another item.
	a.set.Shell = `c:\program files\powershell\7\pwsh.exe`
	if got := ids("p2"); !slices.Equal(got, []string{"pwsh", "cmd", "wsl:Ubuntu"}) {
		t.Errorf("shells with Settings' pwsh path = %q, want the three found", got)
	}
	if got := defaults("p2"); !slices.Equal(got, []string{"pwsh"}) {
		t.Errorf("default with Settings' pwsh path = %q, want pwsh", got)
	}
	// One that is none of them comes last, and is the default.
	a.set.Shell = "/custom/fish"
	if got := ids("p2"); !slices.Equal(got, []string{"pwsh", "cmd", "wsl:Ubuntu", "/custom/fish"}) {
		t.Errorf("shells with a custom shell = %q", got)
	}
	if got := defaults("p2"); !slices.Equal(got, []string{"/custom/fish"}) {
		t.Errorf("default with a custom shell = %q, want /custom/fish", got)
	}

	if got, want := shellKeysText(0), actions.Glyphs("Ctrl+Shift+1"); got != want {
		t.Errorf("first shell's keys = %q, want %q", got, want)
	}
	if got := shellKeysText(9); got != "" {
		t.Errorf("tenth shell's keys = %q, want none", got)
	}
	for _, c := range []struct{ sh, kind string }{
		{"pwsh", "pwsh"}, {`C:\Program Files\PowerShell\7\pwsh.exe`, "pwsh"}, {"powershell.exe", "powershell"},
		{"cmd", "cmd"}, {"wsl:Debian", "wsl"}, {"/usr/bin/fish", ""},
	} {
		if got := shellKindOf(c.sh); got != c.kind {
			t.Errorf("shellKindOf(%q) = %q, want %q", c.sh, got, c.kind)
		}
	}
}

// About opens Settings' General page at the version, which is past the
// page's first screen.
func TestAboutRevealsVersion(t *testing.T) {
	for _, reveal := range []bool{false, true} {
		a := testApp(t)
		a.ss.page = "general"
		if reveal {
			a.ss.revealOnce = locales.SetVersion()
		}
		tt := ui.NewTester(a.settingsView, 820, 620)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find(locales.SetVersion())
		shown := ok && r.Y >= 0 && r.Y+r.H <= 620
		if shown != reveal {
			t.Errorf("reveal %v: the version row at %+v (found %v), shown %v", reveal, r, ok, shown)
		}
		if a.ss.revealOnce != "" {
			t.Errorf("reveal %v: revealOnce stayed %q", reveal, a.ss.revealOnce)
		}
	}
}
