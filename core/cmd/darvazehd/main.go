// darvazehd is the Darvazeh background service for desktop platforms.
//
//	darvazehd [-data DIR] [-port N]                 run the service: relay, PAC file and local API
//	darvazehd [-data DIR] [-port N] pac install     point Windows or macOS proxy settings at the PAC (once)
//	darvazehd [-data DIR] pac uninstall|status      put the previous settings back, or show the state
//	darvazehd [-port N] firefox install|uninstall   the same in every Firefox profile of this user
//	darvazehd version
//
// On macOS "pac install" changes every network service and needs an
// administrator, so apps run it once with the password prompt; "firefox"
// always runs as the user.
//
// The service listens on 127.0.0.1:<port> (8899 or "port" in settings.json).
// Desktop apps run it in the background and talk to it through docs/api.md.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/darvazeh/darvazeh/core"
	"github.com/darvazeh/darvazeh/core/api"
	"github.com/darvazeh/darvazeh/core/config"
	"github.com/darvazeh/darvazeh/core/controller"
	"github.com/darvazeh/darvazeh/core/firefox"
	"github.com/darvazeh/darvazeh/core/sysproxy"
)

func main() {
	dataDir := flag.String("data", config.DefaultDir(), "directory for settings, server list and log")
	port := flag.Int("port", 0, "port on 127.0.0.1 for the relay, PAC file and API (default: settings.json, else 8899)")
	flag.Parse()
	d := config.New(*dataDir)
	if *port == 0 {
		*port = d.LoadSettings().Port
	}
	switch flag.Arg(0) {
	case "":
		if err := serve(d, *port); err != nil {
			log.Fatal(err)
		}
	case "pac":
		if err := pac(d, *port, flag.Arg(1)); err != nil {
			fmt.Fprintln(os.Stderr, "darvazehd:", err)
			os.Exit(1)
		}
	case "firefox":
		if err := ff(*port, flag.Arg(1)); err != nil {
			fmt.Fprintln(os.Stderr, "darvazehd:", err)
			os.Exit(1)
		}
	case "version":
		fmt.Println(core.Version)
	default:
		fmt.Fprintf(os.Stderr, "darvazehd: unknown command %q\n", flag.Arg(0))
		os.Exit(2)
	}
}

func serve(d *config.Dir, port int) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return fmt.Errorf("port %d is taken (is Darvazeh already running?): %w", port, err)
	}
	if runtime.GOOS != "linux" { // the Linux app does this in Python
		// Safe on every start; picks up Firefox profiles created since.
		if err := firefox.Install(firefox.DefaultRoots(), port); err != nil {
			log.Printf("firefox: %v", err)
		}
	}
	c := controller.New(d)
	c.SetPort(port)
	c.Relay.Local = api.Handler(port, c)
	errc := make(chan error, 1)
	go func() { errc <- c.Relay.Serve(ctx, ln) }()
	log.Printf("darvazehd %s listening on %s, data in %s", core.Version, ln.Addr(), d.Path)
	c.Run(ctx)
	return <-errc
}

type installer interface {
	Install(port int) (sysproxy.Backup, error)
	Uninstall(b sysproxy.Backup) error
}

func system() (installer, error) {
	switch runtime.GOOS {
	case "darwin":
		return sysproxy.MacOS{Run: sysproxy.Exec}, nil
	case "windows":
		return sysproxy.Windows{Run: sysproxy.Exec}, nil
	}
	return nil, sysproxy.ErrUnsupported
}

// pac installs or removes the PAC in system settings. The first install
// keeps a backup of what was there; later installs (e.g. a new network
// service) keep that first backup so uninstall restores the original.
func pac(d *config.Dir, port int, action string) error {
	sys, err := system()
	if err != nil {
		return err
	}
	var old sysproxy.Backup
	have := config.LoadJSON(d.Backup(), &old)
	switch action {
	case "install":
		b, err := sys.Install(port)
		if have {
			for k, v := range b {
				if _, ok := old[k]; !ok {
					old[k] = v
				}
			}
			b = old
		}
		if b != nil {
			if serr := d.SaveJSON(d.Backup(), b); serr != nil && err == nil {
				err = serr
			}
		}
		return err
	case "uninstall":
		if !have {
			return errors.New("nothing to uninstall: no backup in " + d.Backup())
		}
		if err := sys.Uninstall(old); err != nil {
			return err
		}
		return os.Remove(d.Backup())
	case "status":
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"installed": have, "url": sysproxy.PACURL(port)})
	}
	return fmt.Errorf("pac: want install, uninstall or status, got %q", action)
}

func ff(port int, action string) error {
	roots := firefox.DefaultRoots()
	switch action {
	case "install":
		return firefox.Install(roots, port)
	case "uninstall":
		return firefox.Uninstall(roots)
	case "status":
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"installed": firefox.Installed(roots, port), "profiles": firefox.Profiles(roots)})
	}
	return fmt.Errorf("firefox: want install, uninstall or status, got %q", action)
}
