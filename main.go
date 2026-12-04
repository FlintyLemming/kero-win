// kero is a terminal: sessions grouped by project in a
// sidebar that shows which work, which need you and which are done. The
// sessions run in the app's session engine (package daemon): they end as
// kero quits, and start again where they were, with their scrollback, as
// it opens.
package main

import (
	"log"
	"os"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"

	"kero/internal/heapdump"
	"kero/internal/proto"

	"kero/locales"
)

func main() {
	// An earlier Kero started its kerod as kero __kerod: there is none
	// now, and no window to open for it either.
	if len(os.Args) > 1 && os.Args[1] == "__kerod" {
		return
	}
	runApp()
}

func runApp() {
	// Started from a pane of an earlier Kero, as Kero Dev by `mygo dev`:
	// the pane's variables name that Kero's kerod, not this build's, which
	// the engine would stop as its own (client.StopDaemon).
	if os.Getenv("KERO_PANE") != "" {
		for _, k := range []string{"KERO_SOCKET", "KERO_SESSION", "KERO_PANE"} {
			os.Unsetenv(k)
		}
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	// KERO_HEAP_PROFILE: a heap profile per SIGUSR1, and one at the exit,
	// which covers the session engine too, as it runs in this process.
	heapdump.Enable()
	// Updates from Kero's GitHub releases, in a window of native UI.
	mygo.Use(native.Plugin)
	a := newApp()
	loadFonts()
	mygo.Theme.SetSource(mygo.ThemeSource(a.set.Appearance))
	mygo.App.SetLocale(localeTag(a.set.Language))
	mygo.App.SetMenu(a.menu())
	// Windows draw anew in another language; the menu and the titles,
	// set once, are made again in it.
	mygo.App.OnLocaleChanged(func(string) {
		a.update(func() {
			mygo.App.SetMenu(a.menu())
			if a.setWin != nil {
				a.setWin.SetTitle(locales.SettingsTitle())
			}
			if a.tray != nil {
				a.tray.SetMenu(a.trayMenu())
			}
		})
	})
	mygo.App.OnSecondInstance(func([]string, string) { a.showWindow() })
	mygo.App.OnDidBecomeActive(func() {
		mygo.ClearNotifications()
		a.update(func() { a.active = true; a.reportView() })
	})
	mygo.App.OnDidResignActive(func() {
		a.update(func() { a.active = false; a.reportView() })
	})
	mygo.App.OnActivate(func(hasVisible bool) {
		if !hasVisible {
			a.showWindow()
		}
	})
	mygo.App.OnWindowAllClosed(a.lastWindowClosed)
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.savePrefs()
		a.backupOnQuit()
	})
	// The sessions end with the app, which saves them for the next run to
	// start again: as it quits, and as the system ends it, as at a
	// logoff, which runs no other quit listener on Windows.
	mygo.App.OnQuit(a.local().closeEngine)
	// Windows leaves an icon in the notification area after its app until
	// the pointer passes over it.
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.tray != nil {
			a.tray.Destroy()
		}
	})
	// No Dock icon from the start for the menu bar alone.
	if runtime.GOOS == "darwin" {
		mygo.App.SetActivationPolicy(activationPolicy(a.set))
	}
	mygo.App.WhenReady(func() {
		followWindowButtons()
		a.keepAwake()
		a.openWindow()
		a.applyTray()
		a.applyGlobalShortcuts()
		a.connect()
		go a.watchConfig()
	})
	err := mygo.App.Run()
	heapdump.Dump()
	if err != nil {
		log.Fatal(err)
	}
}

// openWindow makes the main window: as Kero starts, and again after
// closing it left Kero running in the menu bar or the notification area.
func (a *App) openWindow() {
	a.win = mygo.NewWindow(framed(mygo.WindowOptions{
		Title:     "Kero",
		Width:     1180,
		Height:    760,
		MinWidth:  560,
		MinHeight: 360,
		StateKey:  "main",
		Vibrancy:  vibrancyFor(a.set),
		Content:   ui.View(a.view),
	}))
	a.winOpen = true
	a.updateTitle()
	a.win.OnFocus(func() { a.update(func() { a.focused = true; a.claimShown(); a.reportView() }) })
	a.win.OnBlur(func() { a.update(func() { a.focused = false; a.reportView() }) })
	a.win.OnClosed(a.windowClosed)
}

// newSessionAt starts a session in a directory, in its project.
func (a *App) newSessionAt(dir string) { a.create(proto.CreateParams{Dir: dir}, "") }
