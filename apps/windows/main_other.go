//go:build !windows

package main

import (
	"fmt"
	"os"
)

// The tray app only runs on Windows; this lets the shared code build and be
// tested on any platform.
func main() {
	fmt.Fprintln(os.Stderr, "Darvazeh for Windows only runs on Windows")
	os.Exit(1)
}
