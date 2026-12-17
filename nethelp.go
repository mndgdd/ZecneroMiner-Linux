package main

import (
	"context"
	"net"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

func listen(port int) (net.Listener, error) {
	return net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
}

func timeoutCtx(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

// uiAvailable: is there a desktop session to open a browser in?
func uiAvailable() bool {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return true
	}
	return envAny("DISPLAY", "WAYLAND_DISPLAY")
}

func openBrowser(url string) bool {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		if p, err := exec.LookPath("xdg-open"); err == nil {
			cmd = exec.Command(p, url)
		} else if p, err := exec.LookPath("gio"); err == nil {
			cmd = exec.Command(p, "open", url)
		} else if p, err := exec.LookPath("sensible-browser"); err == nil {
			cmd = exec.Command(p, url)
		}
	}
	if cmd == nil {
		return false
	}
	return cmd.Start() == nil
}
