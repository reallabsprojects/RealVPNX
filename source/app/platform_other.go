//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

type ProxyBackup struct{}

func hide(c *exec.Cmd)                    {}
func snapshotProxy() (ProxyBackup, error) { return ProxyBackup{}, fmt.Errorf("Windows only") }
func applyProxy(int) error                { return fmt.Errorf("Windows only") }
func restoreProxy(ProxyBackup) error      { return nil }
func openUI(s, d string) error            { fmt.Println(s); return nil }
func lockInstance() error                 { return nil }
func showError(s string)                  { fmt.Println(s) }
func resizeUI(string) error               { return fmt.Errorf("Windows only") }
