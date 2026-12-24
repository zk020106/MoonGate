package main

import (
	_ "embed"
	"log"
	"os"

	"bastion-ui/internal/bastion"
	"bastion-ui/internal/nativeui"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed resources/icon.png
var appIconPNG []byte

func main() {
	// Fast-path: if invoked by tunnel.exe as putty.exe / bastion-bridge.exe, handle Netcatty/Motty/DBX/PuTTY bridge
	// immediately without initializing any GUI subsystem or touching the single-instance lock.
	if bastion.MaybeRunBridge(os.Args, "") {
		return
	}

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	userDataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil || userDataDir == "" {
		userDataDir = "."
	}
	cacheDir, err := mygo.App.Path(mygo.PathCache)
	if err != nil || cacheDir == "" {
		cacheDir = userDataDir
	}

	app := nativeui.NewApp(userDataDir, cacheDir)
	app.SetTrayIcon(appIconPNG)

	var quitting bool
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		quitting = true
		app.CleanupDesktopIntegrations()
	})
	mygo.App.OnQuitCanceled(func() {
		quitting = false
	})
	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		app.ShowMainWindow()
	})

	mygo.App.WhenReady(func() {
		startHidden := app.ShouldStartHidden(mygo.App.WasOpenedAtLogin())
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "BastionHub",
			Width:           1180,
			Height:          760,
			MinWidth:        880,
			MinHeight:       560,
			BackgroundColor: "light-dark(#f5f6f8, #15171c)",
			StateKey:        "main",
			Hidden:          startHidden,
			Content:         ui.View(app.View),
		})
		win.OnClose(func(e *mygo.CloseEvent) {
			if !quitting && app.ShouldCloseToTray() {
				e.PreventDefault()
				win.Hide()
			}
		})
		app.SetWindow(win)
		app.InitDesktopIntegrations()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
