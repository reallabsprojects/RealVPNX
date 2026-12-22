//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unsafe"
)

const regKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func command(name string, args ...string) (string, error) {
	c := exec.Command(name, args...)
	hide(c)
	b, e := c.CombinedOutput()
	return string(b), e
}

type RegValue struct {
	Exists      bool
	Kind, Value string
}
type ProxyBackup struct{ Enable, Server RegValue }

func regRead(name string) (RegValue, error) {
	b, e := command("reg.exe", "query", regKey, "/v", name)
	if e != nil {
		if _, e2 := command("reg.exe", "query", regKey); e2 != nil {
			return RegValue{}, fmt.Errorf("cannot read proxy registry")
		}
		return RegValue{}, nil
	}
	r := regexp.MustCompile(`(?mi)^\s*` + name + `\s+(REG_\w+)\s*(.*?)\r?$`).FindStringSubmatch(b)
	if len(r) != 3 {
		return RegValue{}, fmt.Errorf("cannot parse proxy registry")
	}
	return RegValue{true, r[1], strings.TrimSpace(r[2])}, nil
}
func regWrite(name string, v RegValue) error {
	if !v.Exists {
		old, e := regRead(name)
		if e != nil {
			return e
		}
		if !old.Exists {
			return nil
		}
		_, e = command("reg.exe", "delete", regKey, "/v", name, "/f")
		return e
	}
	_, e := command("reg.exe", "add", regKey, "/v", name, "/t", v.Kind, "/d", v.Value, "/f")
	return e
}
func snapshotProxy() (ProxyBackup, error) {
	a, e := regRead("ProxyEnable")
	if e != nil {
		return ProxyBackup{}, e
	}
	b, e := regRead("ProxyServer")
	return ProxyBackup{a, b}, e
}
func notifyProxy() {
	p := syscall.NewLazyDLL("wininet.dll").NewProc("InternetSetOptionW")
	p.Call(0, 39, 0, 0)
	p.Call(0, 37, 0, 0)
}
func applyProxy(port int) error {
	if e := regWrite("ProxyServer", RegValue{true, "REG_SZ", fmt.Sprintf("127.0.0.1:%d", port)}); e != nil {
		return e
	}
	e := regWrite("ProxyEnable", RegValue{true, "REG_DWORD", "1"})
	notifyProxy()
	return e
}
func restoreProxy(b ProxyBackup) error {
	e := regWrite("ProxyServer", b.Server)
	e2 := regWrite("ProxyEnable", b.Enable)
	notifyProxy()
	if e != nil {
		return e
	}
	return e2
}
func openUI(link, dir string) error {
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		p := filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe")
		if _, e := os.Stat(p); e == nil {
			c := exec.Command(p, "--app="+link, "--user-data-dir="+filepath.Join(dir, "UI"), "--no-first-run", "--no-proxy-server", "--window-size=1160,780")
			return c.Start()
		}
	}
	_, e := command("rundll32.exe", "url.dll,FileProtocolHandler", link)
	return e
}
func lockInstance() error {
	p := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW")
	n, _ := syscall.UTF16PtrFromString(`Local\RealVPNX-Desktop-1`)
	h, _, e := p.Call(0, 0, uintptr(unsafe.Pointer(n)))
	if h == 0 {
		return e
	}
	if e == syscall.Errno(183) {
		return fmt.Errorf("RealVPNX is already running. Use the existing window.")
	}
	return nil
}
func showError(s string) {
	p := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(s)
	n, _ := syscall.UTF16PtrFromString("RealVPNX")
	p.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(n)), 0x10)
}

func resizeUI(size string) error {
	sizes := map[string][2]int{"compact": {520, 760}, "standard": {1050, 760}, "wide": {1440, 900}}
	v, ok := sizes[size]
	if !ok {
		return fmt.Errorf("Invalid size")
	}
	u := syscall.NewLazyDLL("user32.dll")
	enum := u.NewProc("EnumWindows")
	get := u.NewProc("GetWindowTextW")
	vis := u.NewProc("IsWindowVisible")
	pos := u.NewProc("SetWindowPos")
	found := false
	cb := syscall.NewCallback(func(h uintptr, l uintptr) uintptr {
		r, _, _ := vis.Call(h)
		if r == 0 {
			return 1
		}
		var b [512]uint16
		get.Call(h, uintptr(unsafe.Pointer(&b[0])), 512)
		if strings.Contains(syscall.UTF16ToString(b[:]), "RealVPNX Falcon") {
			r, _, _ := pos.Call(h, 0, 0, 0, uintptr(v[0]), uintptr(v[1]), 0x0002|0x0004|0x0010)
			found = r != 0
			return 0
		}
		return 1
	})
	enum.Call(cb, 0)
	if !found {
		return fmt.Errorf("Resize unavailable; drag window edges manually")
	}
	return nil
}
