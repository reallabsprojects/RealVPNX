package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAppBrowserIsolation15(t *testing.T) {
	dir := t.TempDir()
	args, e := browserArgs15("edge", dir, 10809)
	if e != nil {
		t.Fatal(e)
	}
	want := "--user-data-dir=" + filepath.Join(dir, "PerAppBrowser", "edge", "port-10809")
	if args[0] != want || args[1] != "--proxy-server=http://127.0.0.1:10809" || strings.Contains(strings.Join(args, " "), "direct://") {
		t.Fatal(args)
	}
	other, e := browserArgs15("chrome", dir, 10809)
	if e != nil || other[0] == args[0] {
		t.Fatal(other, e)
	}
	diff, e := browserArgs15("edge", dir, 10810)
	if e != nil || diff[0] == args[0] {
		t.Fatal(diff, e)
	}
	for _, id := range []string{"", "powershell", "../edge", "https://example.invalid", "firefox"} {
		if _, e := browserArgs15(id, dir, 10809); e == nil {
			t.Fatal("unapproved executable accepted")
		}
	}
	if _, e := browserArgs15("edge", dir, 0); e == nil {
		t.Fatal("invalid port accepted")
	}
	if _, e := browserArgs15("edge", ".", 10809); e == nil {
		t.Fatal("relative app directory accepted")
	}
}
func TestAppBrowserLocalReady15(t *testing.T) {
	done := make(chan struct{})
	a := &App{proc: &exec.Cmd{}, started: time.Now(), procDone: done, d: Data{Settings: Settings{Mode: "system"}}}
	if a.appBrowserReady15() {
		t.Fatal("system mode must not launch app-only browser")
	}
	a.d.Settings.Mode = "local"
	if !a.appBrowserReady15() {
		t.Fatal("local proxy is ready")
	}
	close(done)
	if a.appBrowserReady15() {
		t.Fatal("exited core must not launch app-only browser")
	}
}
