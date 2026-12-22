//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

//go:embed payload/RealVPNX.exe
var payload []byte

func msg(s string, flags uintptr) uintptr {
	p := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(s)
	n, _ := syscall.UTF16PtrFromString("RealVPNX Desktop Setup")
	r, _, _ := p.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(n)), flags)
	return r
}
func cmd(n string, args ...string) error {
	c := exec.Command(n, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	b, e := c.CombinedOutput()
	if e != nil {
		return fmt.Errorf("%s: %w (%s)", n, e, strings.TrimSpace(string(b)))
	}
	return nil
}
func psq(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func shellFolders() (string, string) {
	return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "RealVPNX"), filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
}
func shortcuts(exe, uninstaller string) error {
	menu, _ := shellFolders()
	if e := os.MkdirAll(menu, 0755); e != nil {
		return e
	}
	s := `$ErrorActionPreference='Stop';$w=New-Object -ComObject WScript.Shell;$d=[Environment]::GetFolderPath('DesktopDirectory');` + `$l=$w.CreateShortcut((Join-Path $d 'RealVPNX.lnk'));$l.TargetPath=` + psq(exe) + `;$l.WorkingDirectory=` + psq(filepath.Dir(exe)) + `;$l.Save();` + `$l=$w.CreateShortcut(` + psq(filepath.Join(menu, "RealVPNX.lnk")) + `);$l.TargetPath=` + psq(exe) + `;$l.WorkingDirectory=` + psq(filepath.Dir(exe)) + `;$l.Save();` + `$l=$w.CreateShortcut(` + psq(filepath.Join(menu, "Uninstall RealVPNX.lnk")) + `);$l.TargetPath=` + psq(uninstaller) + `;$l.Arguments='--uninstall';$l.Save();`
	return cmd("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", s)
}

const reg = `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\RealVPNX`

func regadd(k, v string) error {
	return cmd("reg.exe", "add", reg, "/v", k, "/t", "REG_SZ", "/d", v, "/f")
}
func running() bool {
	p := syscall.NewLazyDLL("kernel32.dll").NewProc("OpenMutexW")
	n, _ := syscall.UTF16PtrFromString(`Local\RealVPNX-Desktop-1`)
	h, _, _ := p.Call(0x100000, 0, uintptr(unsafe.Pointer(n)))
	if h != 0 {
		syscall.CloseHandle(syscall.Handle(h))
		return true
	}
	return false
}

// Copy a complete, synced executable into place instead of truncating an existing install.
func writeInstalledFile15(target string, payload []byte) error {
	f, e := os.CreateTemp(filepath.Dir(target), ".setup-*.tmp")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, e = f.Write(payload)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	oldPath, e := syscall.UTF16PtrFromString(tmp)
	if e != nil {
		return e
	}
	newPath, e := syscall.UTF16PtrFromString(target)
	if e != nil {
		return e
	}
	move := syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")
	ok, _, winErr := move.Call(uintptr(unsafe.Pointer(oldPath)), uintptr(unsafe.Pointer(newPath)), 0x1|0x8)
	if ok == 0 {
		return fmt.Errorf("Could not replace the installed file: %w", winErr)
	}
	return nil
}

func run() error {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return fmt.Errorf("LOCALAPPDATA unavailable")
	}
	dir := filepath.Join(base, "Programs", "RealVPNX")
	exe := filepath.Join(dir, "RealVPNX.exe")
	un := filepath.Join(dir, "Uninstall.exe")
	if running() {
		return fmt.Errorf("Close RealVPNX using Exit safely before installing or uninstalling.")
	}
	if len(os.Args) > 1 && os.Args[1] == "--uninstall" {
		if msg("Remove RealVPNX Desktop? Your profiles and Xray core will be kept in AppData.", 0x24) != 6 {
			return nil
		}
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return fmt.Errorf("Cannot check proxy recovery because APPDATA is unavailable. No files have been removed.")
		}
		if _, e := os.Stat(filepath.Join(appData, "RealVPNX", "proxy-backup.json")); !os.IsNotExist(e) {
			return fmt.Errorf("A proxy recovery backup exists or cannot be checked. Restore previous proxy settings before uninstalling. No files have been removed.")
		}
		if e := os.Remove(exe); e != nil && !os.IsNotExist(e) {
			return e
		}
		menu, _ := shellFolders()
		os.RemoveAll(menu)
		cmd("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", `Remove-Item -LiteralPath (Join-Path ([Environment]::GetFolderPath('DesktopDirectory')) 'RealVPNX.lnk') -ErrorAction SilentlyContinue`)
		cmd("reg.exe", "delete", reg, "/f")
		msg("Application removed. Local profile data retained. The uninstaller will attempt to remove itself.", 0x40)
		c := exec.Command("cmd.exe", "/d", "/c", `ping 127.0.0.1 -n 3 >nul & del /f /q "`+un+`" & rmdir "`+dir+`"`)
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		c.Start()
		return nil
	}
	if msg("Install RealVPNX Falcon 1.6.4-rc.1 for the current user?\n\nWindows 10/11 x64 · No Python required\nXray core is installed separately inside the app.", 0x24) != 6 {
		return nil
	}
	if e := os.MkdirAll(dir, 0755); e != nil {
		return e
	}
	self, e := os.Executable()
	if e != nil {
		return e
	}
	b, e := os.ReadFile(self)
	if e != nil {
		return e
	}
	if !strings.EqualFold(self, un) {
		if e = writeInstalledFile15(un, b); e != nil {
			return e
		}
	}
	if running() {
		return fmt.Errorf("Close RealVPNX using Exit safely and try again.")
	}
	if e = writeInstalledFile15(exe, payload); e != nil {
		return e
	}
	if e = shortcuts(exe, un); e != nil {
		return e
	}
	for k, v := range map[string]string{"DisplayName": "RealVPNX Desktop", "DisplayVersion": "1.6.4-rc.1", "Publisher": "RealVPNX", "InstallLocation": dir, "DisplayIcon": exe, "UninstallString": "\"" + un + "\" --uninstall"} {
		if e = regadd(k, v); e != nil {
			return e
		}
	}
	if msg("Installation complete.\n\nLaunch RealVPNX now?", 0x24) == 6 {
		c := exec.Command(exe)
		c.Dir = dir
		return c.Start()
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		msg(e.Error(), 0x10)
	}
}
