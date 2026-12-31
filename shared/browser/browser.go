// Package browser opens web pages in the user's default browser.
package browser

import (
	"errors"
	"log"
	"os"
	"os/exec"
	"runtime"
)

// errNoBrowser is returned when a browser would open somewhere the user can't see it, if at all.
var errNoBrowser = errors.New("no browser available")

// Open shows the web page in the user's default browser. It returns an error if there's
// no browser to open, such as in a container or over SSH.
func Open(url string) error {
	cmd, err := command(runtime.GOOS, os.Getenv, url)
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// Some systems keep the command running as long as the browser, so don't wait for it here
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("Open browser: %v", err)
		}
	}()
	return nil
}

// command returns the operating system's command for opening a web page.
func command(goos string, getenv func(string) string, url string) (*exec.Cmd, error) {
	if getenv("SSH_CONNECTION") != "" {
		return nil, errNoBrowser
	}

	switch goos {
	case "darwin":
		return exec.Command("open", url), nil
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url), nil
	default:
		// Without a desktop, xdg-open may start a text browser on top of the app
		if getenv("DISPLAY") == "" && getenv("WAYLAND_DISPLAY") == "" {
			return nil, errNoBrowser
		}
		return exec.Command("xdg-open", url), nil
	}
}
