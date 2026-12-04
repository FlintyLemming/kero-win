package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"kero/internal/actions"
	"kero/internal/proto"
	"kero/internal/shell"
	"kero/locales"
)

// The top tab bar's new-tab button is a split button, as Windows
// Terminal's: + starts a session as Kero's defaults have it, and the
// chevron beside it opens the new-tab menu: the shells, each with its icon
// and its Ctrl+Shift+number, the one + starts in bold, then Settings, the
// command palette and About.

// newTabShell is a shell of the new-tab menu.
type newTabShell struct {
	id, label, kind string
	def             bool // the one + starts
}

// shellKeys start the new-tab menu's first nine shells with
// shellKeyMods, as Windows Terminal's start its profiles.
var shellKeys = []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}

const shellKeyMods = ui.Ctrl | ui.Shift

// shellKeysText is the shortcut of the new-tab menu's i'th shell, as the
// menus show it, "" past the ninth.
func shellKeysText(i int) string {
	if i < 0 || i >= len(shellKeys) {
		return ""
	}
	return actions.Glyphs(fmt.Sprintf("Ctrl+Shift+%d", i+1))
}

// newTabShells are the shells the new-tab menu offers in projectID's
// workspace: those found on this machine, in Windows Terminal's order,
// then the one Settings names when it is none of them. The one + starts
// there is marked: the workspace's default shell, else Settings', else
// the login shell.
func (a *App) newTabShells(projectID string) []newTabShell {
	opts, _ := a.shellOptions()
	all := append([]proto.ShellOption(nil), opts...)
	if sh := strings.TrimSpace(a.set.Shell); sh != "" && shellIndex(all, sh) < 0 {
		all = append(all, proto.ShellOption{ID: sh, Name: a.shellLabel(sh), Kind: shellKindOf(sh)})
	}
	def := ""
	if p := a.project(projectID); p != nil {
		def = strings.TrimSpace(p.Shell)
	}
	if def == "" {
		def = strings.TrimSpace(a.set.Shell)
	}
	if def == "" {
		def = shell.Login()
	}
	at := shellIndex(all, def)
	out := make([]newTabShell, len(all))
	for i, opt := range all {
		out[i] = newTabShell{id: opt.ID, label: shellOptionLabel(opt), kind: opt.Kind, def: i == at}
	}
	return out
}

// shellIndex returns the place in opts of the shell sh, an ID or a path as
// Settings and workspaces keep it: the option of that ID or path, else the
// one whose ID is its program's name, as pwsh for pwsh.exe; -1 for none.
func shellIndex(opts []proto.ShellOption, sh string) int {
	sh = strings.TrimSpace(sh)
	if sh == "" {
		return -1
	}
	for i, opt := range opts {
		if opt.ID == sh || opt.Path != "" && strings.EqualFold(opt.Path, sh) {
			return i
		}
	}
	name := shellProgram(sh)
	for i, opt := range opts {
		if strings.EqualFold(opt.ID, name) {
			return i
		}
	}
	return -1
}

// shellProgram is the name of a shell's program, lowercase and without
// .exe: pwsh for C:\Program Files\PowerShell\7\pwsh.exe.
func shellProgram(sh string) string {
	base := strings.ToLower(filepath.Base(strings.ReplaceAll(strings.TrimSpace(sh), `\`, "/")))
	return strings.TrimSuffix(base, ".exe")
}

// shellKindOf is the kind of a shell Settings names by its ID or path, as
// a ShellOption has it: pwsh, powershell, cmd or wsl, else "".
func shellKindOf(sh string) string {
	if strings.HasPrefix(strings.TrimSpace(sh), shell.WSLPrefix) {
		return "wsl"
	}
	switch name := shellProgram(sh); name {
	case "pwsh", "powershell", "cmd":
		return name
	}
	return ""
}

// newTabProject is the workspace the new-tab button starts sessions in:
// the one whose tabs show, with the top tab bar; else "", the shown
// session's.
func (a *App) newTabProject() string {
	if a.set.TopTabs {
		if g, ok := a.selectedGroup(); ok {
			return g.project.ID
		}
	}
	return ""
}

// newShellSession starts a session with the new-tab menu's i'th shell, as
// Ctrl+Shift+1 to 9 do, ignoring the default folder and command as the
// menu does (newSessionWithShell).
func (a *App) newShellSession(i int) {
	projectID := a.newTabProject()
	if shells := a.newTabShells(projectID); i >= 0 && i < len(shells) {
		a.newTabMenu, a.newTabContext = false, false
		a.newSessionWithShell(projectID, shells[i].id)
	}
}

// showAbout shows what Kero is, its version and its updates, as About
// does in Windows Terminal's menu: where Settings shows them.
func (a *App) showAbout() {
	a.ss.query = ""
	a.ss.revealOnce = locales.SetVersion()
	a.openSettings("general")
	if a.setWin != nil {
		a.setWin.Invalidate()
	}
}

// The new-tab button's size: + as the other buttons of the bar, the
// chevron narrower, a hairline between them.
const (
	newTabH      = 26
	newTabPlusW  = 28
	newTabChevW  = 20
	newTabRadius = 6
)

// newTabButton is the top tab bar's new-tab button: + runs plus, starting a
// session in projectID's workspace as Kero's defaults have it, and the
// chevron opens the new-tab menu below them, as a right click on + does
// where it clicks.
func (a *App) newTabButton(c *ui.Context, pal *palette, projectID string, plus func()) {
	open := a.newTabMenu || a.newTabContext
	group := ui.Row(c.Key("new-tab-group")).Height(newTabH).Radius(newTabRadius).AlignItems(ui.Center).Shrink(0)
	hot := open || group.Hovered()
	bg := ui.Transparent
	if hot {
		bg = pal.rowHover
	}
	group.Background(group.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	var add ui.Element
	group.Children(func() {
		label := a.tip(locales.ActionNewSession(), "session.new")
		add = ui.ButtonBase(c.Key("new-tab")).Size(newTabPlusW, newTabH).Radius(newTabRadius, 0, 0, newTabRadius).Center().
			TextColor(pal.textMuted).Label(label).Tooltip(label)
		splitHalf(add, pal, add.Hovered() || a.newTabContext)
		add.Children(func() { ui.Icon(c, plusIcon).Size(16, 16) })
		if add.Clicked() {
			plus()
		}
		line := ui.Transparent
		if hot {
			line = pal.text.Alpha(0.12)
		}
		ui.Box(c.Key("new-tab-line")).Size(1, 14).Shrink(0).Background(line)
		m := ui.MenuBase(c.Key("new-tab-menu"), &a.newTabMenu)
		chev := m.Trigger.Size(newTabChevW, newTabH).Radius(0, newTabRadius, newTabRadius, 0).Center().
			TextColor(pal.textMuted).Label(locales.TabsNewSessionMenu()).Tooltip(locales.TabsNewSessionMenu())
		splitHalf(chev, pal, chev.Hovered() || a.newTabMenu)
		chev.Children(func() { ui.Icon(c, chevronDownIcon).Size(11, 11) })
		m.Popup(func(panel ui.Element) {
			// Below the whole button, lined up with +, as Windows
			// Terminal's.
			panel.AttachTo(group, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(4, 0, 0, 0)
			a.newTabItems(c, pal, m, panel, projectID)
		})
	})
	ctx := ui.ContextMenuBase(c, add, &a.newTabContext)
	ctx.Popup(func(panel ui.Element) { a.newTabItems(c, pal, ctx, panel, projectID) })
}

// splitHalf styles a half of the new-tab button: a tint over the button's
// own as the pointer is on it or its menu shows, deeper as it is pressed.
func splitHalf(b ui.Element, pal *palette, lit bool) {
	switch {
	case b.Pressed():
		b.Background(pal.rowHover.Alpha(0.12)).TextColor(pal.text)
	case lit:
		b.Background(pal.rowHover).TextColor(pal.text)
	}
}

// newTabItems builds the new-tab menu in panel, m's: the shells, each with
// its Ctrl+Shift+number, the one + starts in bold; then Settings, the
// command palette and About, with their shortcuts.
func (a *App) newTabItems(c *ui.Context, pal *palette, m ui.MenuParts, panel ui.Element, projectID string) {
	menu(panel.Padding(4).Radius(9).MinWidth(280), pal)
	ready := a.local().cl != nil
	for i, sh := range a.newTabShells(projectID) {
		c.Key("shell-" + sh.id)
		item := m.Item().Label(sh.label).Disabled(!ready)
		if i < len(shellKeys) {
			item.KeyShortcuts(shellKeyMods, shellKeys[i])
		}
		newTabRow(c, item, pal, sh.label, shellKeysText(i), sh.def, func() {
			ui.Image(c, shellIcon(sh.kind, sh.label)).Size(16, 16).Shrink(0)
		})
		if item.Clicked() {
			id := sh.id
			a.defer_(func() { a.newSessionWithShell(projectID, id) })
		}
	}
	ui.Box(c.Key("separator")).Height(1).Margin(4, 6).Shrink(0).Background(pal.text.Alpha(0.1))
	for _, it := range []struct {
		key, label, keys string
		icon             *ui.SVG
		run              func()
	}{
		{"settings", strings.TrimSuffix(actionTitle("settings.open"), "…"), a.keys("settings.open"), gearIcon, func() { a.openSettings("") }},
		{"palette", locales.TabsCommandPalette(), a.keys("palette.open"), paletteIcon, a.openPalette},
		{"about", locales.TabsAbout(), "", aboutIcon, a.showAbout},
	} {
		c.Key(it.key)
		item := m.Item().Label(it.label)
		icon := it.icon
		newTabRow(c, item, pal, it.label, it.keys, false, func() {
			ui.Icon(c, icon).Size(16, 16).Shrink(0)
		})
		if item.Clicked() {
			a.defer_(it.run)
		}
	}
}

// newTabRow lays out an item of the new-tab menu, as Windows Terminal's:
// its icon, its label, bold for the default shell, and its shortcut at the
// end; a soft tint under the one the pointer or the keys are on.
func newTabRow(c *ui.Context, item ui.Element, pal *palette, label, keys string, bold bool, icon func()) {
	item.Height(32).Padding(0, 12, 0, 10).Gap(12).Radius(5).AlignItems(ui.Center)
	if item.Highlighted() {
		item.Background(menuHighlight(pal))
	}
	item.TextColor(pal.text).Children(func() {
		icon()
		t := ui.Text(c, label).FontSize(13.5).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
		if bold {
			t.FontWeight(650)
		}
		if keys != "" {
			ui.Text(c, keys).FontSize(12.5).TextColor(pal.textMuted).SingleLine().Shrink(0).Margin(0, 0, 0, 20)
		}
	})
}

// menuHighlight is the tint under the new-tab menu's highlighted item.
func menuHighlight(pal *palette) ui.Color {
	if pal.dark {
		return ui.RGBA(255, 255, 255, 0.08)
	}
	return ui.RGBA(0, 0, 0, 0.055)
}

// The new-tab menu's icons beside Settings, the command palette and
// About, as Windows Terminal's: a bolt and a question mark, kero's own.
var (
	paletteIcon = icon(`<path d="M9.2 1.8 3.6 9h4.1l-1 5.2L12.4 7H8.3z"/>`)
	aboutIcon   = icon(`<circle cx="8" cy="8" r="6.2"/><path d="M6.2 6.3a1.85 1.85 0 1 1 2.6 1.7c-.5.25-.8.6-.8 1.1v.4"/><circle cx="8" cy="11.4" r=".35" fill="currentColor"/>`)
)

// Shells' icons are kero's own: a tile in a color for each shell, as
// Windows Terminal's profiles each show theirs, with its prompt on it:
// >_ for PowerShell and Command Prompt, whose tile has a console window's
// bar, and a POSIX shell's $ for WSL's distributions, Git Bash and the
// shells of macOS and Linux. A distribution's tile takes a color of its
// own, from its name.
const (
	promptGlyph = `<path d="M4.4 5.3 7.1 8l-2.7 2.7M8.4 10.9h3.2"/>`
	cmdGlyph    = `<path d="M4.3 7.4 6.4 9.4l-2.1 2M7.6 11.6h3.2"/>`
	dollarGlyph = `<path d="M10.1 5.7c-.35-.75-1.15-1.2-2.1-1.2-1.2 0-2.05.65-2.05 1.6 0 2.2 4.25 1.15 4.25 3.45 0 1-.9 1.7-2.2 1.7-1 0-1.85-.5-2.2-1.25M8 3.3v9.4"/>`
)

// shellTiles are each kind's tile, its colors at its top and bottom, and
// whether it has a window's bar.
var shellTiles = map[string]struct {
	top, bottom, glyph string
	bar                bool
}{
	"pwsh":       {"#4f6fb5", "#26386b", promptGlyph, false},
	"powershell": {"#3b8eea", "#1c5fbf", promptGlyph, false},
	"cmd":        {"#3a3a40", "#141417", cmdGlyph, true},
	"wsl":        {"#2fb39a", "#14806b", dollarGlyph, false},
	"bash":       {"#f26a4b", "#cc3b21", dollarGlyph, false},
	"unix":       {"#6b7480", "#3f4651", dollarGlyph, false},
	"":           {"#6b7480", "#3f4651", promptGlyph, false},
}

// distroColors are WSL distributions' tiles, by a word of their names.
var distroColors = []struct{ word, top, bottom string }{
	{"ubuntu", "#f47a4c", "#d4431a"},
	{"debian", "#d8406b", "#9e1240"},
	{"kali", "#4a8cf2", "#1f5fcc"},
	{"suse", "#7cc243", "#4a9419"},
	{"sles", "#7cc243", "#4a9419"},
	{"arch", "#3aaee6", "#1277b3"},
	{"fedora", "#5d8fd8", "#2d5ca6"},
	{"alpine", "#2f80ad", "#0e4e73"},
	{"oracle", "#e0644d", "#b03420"},
}

// shellIconCache holds the shells' icons made, by kind and colors.
var shellIconCache = map[string]*ui.SVG{}

// shellIcon is the icon of a shell of kind, named name.
func shellIcon(kind, name string) *ui.SVG {
	t, ok := shellTiles[kind]
	if !ok {
		t = shellTiles[""]
	}
	if kind == "wsl" {
		lower := strings.ToLower(name)
		for _, d := range distroColors {
			if strings.Contains(lower, d.word) {
				t.top, t.bottom = d.top, d.bottom
				break
			}
		}
	}
	key := t.top + t.bottom + t.glyph
	if t.bar {
		key += "|bar"
	}
	if s := shellIconCache[key]; s != nil {
		return s
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">`)
	b.WriteString(`<defs><linearGradient id="g" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="` + t.top + `"/><stop offset="1" stop-color="` + t.bottom + `"/></linearGradient></defs>`)
	b.WriteString(`<rect x="1" y="1" width="14" height="14" rx="3.5" fill="url(#g)"/>`)
	if t.bar {
		b.WriteString(`<path d="M4.5 1h7A3.5 3.5 0 0 1 15 4.5V5H1v-.5A3.5 3.5 0 0 1 4.5 1z" fill="#ffffff" fill-opacity=".2"/>`)
	}
	// A rim of light, which keeps a dark tile apart from a dark menu.
	b.WriteString(`<rect x="1.5" y="1.5" width="13" height="13" rx="3" fill="none" stroke="#ffffff" stroke-opacity=".16"/>`)
	b.WriteString(`<g fill="none" stroke="#ffffff" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">` + t.glyph + `</g>`)
	b.WriteString(`</svg>`)
	s := ui.MustParseSVG([]byte(b.String()))
	shellIconCache[key] = s
	return s
}
