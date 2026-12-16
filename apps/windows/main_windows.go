//go:build windows

// Darvazeh for Windows: a tray app on top of darvazehd (core/cmd/darvazehd).
//
//	Darvazeh.exe              open the window and run the tray
//	Darvazeh.exe --background run the tray only (the login entry uses this)
//	Darvazeh.exe --uninstall  restore proxy settings, Firefox and the login entry (the uninstaller runs this)
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/darvazeh/darvazeh/core/firefox"
	"github.com/darvazeh/darvazeh/core/sysproxy"
)

func main() {
	port := flag.Int("port", 8899, "port of darvazehd on 127.0.0.1")
	uninstall := flag.Bool("uninstall", false, "undo every system change and exit")
	atLogin := flag.Bool("background", false, "start in the tray without opening the window (used at login)")
	flag.Parse()

	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Darvazeh")
	_ = os.MkdirAll(dir, 0o755)
	if f, err := os.OpenFile(filepath.Join(dir, "tray.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644); err == nil {
		log.SetOutput(f)
	}
	exe, _ := os.Executable()
	setup := Setup{Dir: dir, Proxy: sysproxy.Windows{Run: sysproxy.Exec}, FirefoxRoots: firefox.DefaultRoots()}

	if *uninstall {
		if err := setStartup(false, exe); err != nil {
			log.Print(err)
		}
		if err := setup.Uninstall(*port); err != nil {
			log.Print(err)
			os.Exit(1)
		}
		return
	}

	if !singleInstance() {
		if !askRunningToShow() {
			message("دروازه همین الان اجراست. آیکونش کنار ساعت ویندوز است.", false)
		}
		return
	}
	if err := setup.Install(*port); err != nil {
		log.Printf("setup: %v", err)
	}
	// On the very first run, start with Windows. After that the user decides.
	marker := filepath.Join(dir, "first-run-done")
	_, statErr := os.Stat(marker)
	firstRun := os.IsNotExist(statErr)
	if firstRun {
		if err := setStartup(true, exe); err != nil {
			log.Print(err)
		}
		_ = os.WriteFile(marker, nil, 0o644)
	}

	client := NewClient(*port)
	runTray(&Tray{
		Client:  client,
		Service: NewService(filepath.Dir(exe), *port, client),
		Exe:     exe,
		Dir:     dir,
		// At login stay in the tray; when started by hand or for the first time, show the window.
		OpenOnStart: firstRun || !*atLogin,
	})
}
