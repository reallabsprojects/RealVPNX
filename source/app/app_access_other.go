//go:build !windows

package main

import "errors"

func launchAppBrowser15(id, dir string, port int) error { return errors.New("browser-windows-only") }
