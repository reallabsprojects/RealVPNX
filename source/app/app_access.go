package main

import (
	"errors"
	"fmt"
	"path/filepath"
)

func validBrowser15(id string) bool { return id == "edge" || id == "chrome" }

func browserArgs15(id, dir string, port int) ([]string, error) {
	if !validBrowser15(id) || port < 1024 || port > 65535 || !filepath.IsAbs(dir) {
		return nil, errors.New("invalid app-only browser settings")
	}
	// Explicit single proxy, never a DIRECT fallback. The normal browser profile is not reused.
	profile := filepath.Join(dir, "PerAppBrowser", id, fmt.Sprintf("port-%d", port))
	return []string{
		"--user-data-dir=" + profile,
		fmt.Sprintf("--proxy-server=http://127.0.0.1:%d", port),
		"--no-first-run",
		"--disable-background-networking",
		"--disable-quic",
		"--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
		"--new-window", "about:blank",
	}, nil
}

func (a *App) appBrowserReady15() bool {
	if a.d.Settings.Mode != "local" || a.proc == nil || a.procDone == nil || a.started.IsZero() {
		return false
	}
	select {
	case <-a.procDone:
		return false
	default:
		return true
	}
}
