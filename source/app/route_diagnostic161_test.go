package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func testRouteRequest161(a *App, method, label, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:1234/api/"+label, strings.NewReader(body))
	r.Header.Set("X-RealVPNX", "fixture")
	w := httptest.NewRecorder()
	a.api(w, r)
	return w
}
func TestRouteDiagnosticReloadFailureAndDisconnect161(t *testing.T) {
	a := &App{proc: &exec.Cmd{}, dir: t.TempDir(), key: "fixture", d: Data{Settings: Settings{HTTP: 12080}}}
	read := func() map[string]any {
		t.Helper()
		w := testRouteRequest161(a, "GET", "state", "")
		var v map[string]any
		if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil || w.Code != 200 {
			t.Fatalf("state failed: %v %d", e, w.Code)
		}
		return v
	}
	if read()["httpsProbe"] != nil {
		t.Fatal("unmeasured route advertised a result")
	}
	a.routeProbe161 = func(_ context.Context, port int) (int64, error) {
		if port != 12080 {
			t.Errorf("used port %d, want active HTTP ingress 12080", port)
		}
		return 0, nil // A measured zero must not look untested.
	}
	if w := testRouteRequest161(a, "POST", "verify", "{}"); w.Code != 200 {
		t.Fatalf("verify: %d %s", w.Code, w.Body)
	}
	first := read()["httpsProbe"].(map[string]any)
	if first["status"] != "verified" || first["responseMs"] != float64(0) || read()["verified"] != true {
		t.Fatalf("bad verification: %#v", first)
	}
	if parsed, e := time.Parse(time.RFC3339Nano, first["checkedAt"].(string)); e != nil || time.Since(parsed) > 2*time.Second {
		t.Fatalf("invalid measurement time: %v %v", parsed, e)
	}
	if reload := read()["httpsProbe"].(map[string]any); reload["checkedAt"] != first["checkedAt"] || reload["responseMs"] != first["responseMs"] {
		t.Fatalf("state dropped probe: %#v", reload)
	}
	a.routeProbe161 = func(context.Context, int) (int64, error) { return 9, errors.New("mock failure") }
	if w := testRouteRequest161(a, "POST", "verify", "{}"); w.Code != 400 {
		t.Fatalf("failed probe: %d %s", w.Code, w.Body)
	}
	failed := read()["httpsProbe"].(map[string]any)
	if failed["status"] != "failed" || failed["responseMs"] != float64(0) || read()["verified"] != false || failed["checkedAt"] == "" {
		t.Fatalf("stale success after failure: %#v", failed)
	}
	a.proc = nil
	if err := a.stop(); err != nil {
		t.Fatal(err)
	}
	if now := read(); now["httpsProbe"] != nil || now["httpsChecking"] != false || now["verified"] != false {
		t.Fatalf("stale probe after stop: %#v", now)
	}
}
func TestRouteDiagnosticStaleProbeCannotOverwriteNewProcess161(t *testing.T) {
	a := &App{proc: &exec.Cmd{}, dir: t.TempDir(), key: "fixture"}
	started, release := make(chan struct{}), make(chan struct{})
	a.routeProbe161 = func(context.Context, int) (int64, error) { close(started); <-release; return 99, nil }
	result := make(chan int, 1)
	go func() { result <- testRouteRequest161(a, "POST", "verify", "{}").Code }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("probe did not start")
	}
	if w := testRouteRequest161(a, "POST", "verify", "{}"); w.Code != 400 {
		t.Error("allowed a duplicate probe")
	}
	a.mu.Lock()
	a.proc = &exec.Cmd{}
	a.resetRoute161()
	a.mu.Unlock()
	close(release)
	select {
	case code := <-result:
		if code != 400 {
			t.Error("stale probe returned success")
		}
	case <-time.After(time.Second):
		t.Fatal("probe did not finish")
	}
	if a.routeResult161 != nil || a.routeChecking161 || a.verified {
		t.Fatal("stale probe affected new connection")
	}
}
func TestRouteDiagnosticSelectingNewProfileClearsState161(t *testing.T) {
	a := &App{key: "fixture", dir: t.TempDir(), d: Data{Profiles: []Profile{{ID: "one"}, {ID: "two"}}, Selected: "one"}, verified: true, routeResult161: &routeDiagnostic161{Status: "verified", ResponseMS: 400}}
	if w := testRouteRequest161(a, "POST", "select", `{"id":"two"}`); w.Code != 200 {
		t.Fatalf("select: %d %s", w.Code, w.Body)
	}
	if a.d.Selected != "two" || a.verified || a.routeResult161 != nil {
		t.Fatal("route tied to another profile")
	}
}
