package webui

import (
	"os/exec"
	"runtime"
)

// startCommand runs cmd without waiting for it; replaced in tests.
var startCommand = func(cmd *exec.Cmd) error { return cmd.Start() }

// OpenBrowser opens url in the system default browser.
func OpenBrowser(url string) error {
	return startCommand(browserCommand(runtime.GOOS, url))
}

// browserCommand returns the command that opens url on the given OS.
func browserCommand(goos, url string) *exec.Cmd {
	switch goos {
	case "darwin":
		return exec.Command("open", url)
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return exec.Command("xdg-open", url)
	}
}
