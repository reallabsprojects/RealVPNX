//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func launchAppBrowser15(id, dir string, port int) error {
	args, err := browserArgs15(id, dir, port)
	if err != nil {
		return err
	}
	parts := []string{"Microsoft", "Edge", "Application", "msedge.exe"}
	if id == "chrome" {
		parts = []string{"Google", "Chrome", "Application", "chrome.exe"}
	}
	for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
		if !filepath.IsAbs(base) {
			continue
		}
		path := filepath.Join(append([]string{base}, parts...)...)
		fi, e := os.Stat(path)
		if e != nil || !fi.Mode().IsRegular() {
			continue
		}
		profile := strings.TrimPrefix(args[0], "--user-data-dir=")
		if os.MkdirAll(profile, 0700) != nil {
			return errors.New("browser-profile-unavailable")
		}
		cmd := exec.Command(path, args...)
		if cmd.Start() != nil {
			return errors.New("browser-launch-failed")
		}
		go cmd.Wait()
		return nil
	}
	return errors.New("browser-not-installed")
}
