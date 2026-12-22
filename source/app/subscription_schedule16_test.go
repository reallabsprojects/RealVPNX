package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func waitSubAuto16(t *testing.T, a *App) {
	t.Helper()
	for end := time.Now().Add(time.Second); time.Now().Before(end); {
		a.mu.Lock()
		busy := a.autoSubRunning16
		a.mu.Unlock()
		if !busy {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("subscription worker did not finish")
}
func fakeFeed16(id string) Subscription {
	return Subscription{ID: id, Name: "Fixture", URL: "https://test.invalid/feed?token=forbidden-to-disclose"}
}
func TestSubscriptionAutoOptInRestartAndAPI16(t *testing.T) {
	a := App{dir: t.TempDir(), key: "test-key"}
	a.d.Subs = []Subscription{fakeFeed16("one")}
	now := time.Now()
	var hits atomic.Int32
	stub := func(context.Context, int, *url.URL) ([]byte, error) {
		hits.Add(1)
		return []byte(stabilityFeedOne), nil
	}
	a.tickSubscriptionRefresh16(context.Background(), now.Add(time.Hour), stub)
	waitSubAuto16(t, &a)
	if hits.Load() != 0 {
		t.Fatal("the default triggered a request")
	}
	post := func(s string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://127.0.0.1:3/api/subauto", strings.NewReader(s))
		r.Header.Set("X-RealVPNX", "test-key")
		w := httptest.NewRecorder()
		a.api(w, r)
		return w
	}
	if w := post(`{"id":"one","autoIntervalMinutes":2,"autoViaProxy":true}`); w.Code != 400 {
		t.Fatalf("incorrect interval: %d", w.Code)
	}
	if w := post(`{"id":"one","autoIntervalMinutes":15,"autoViaProxy":false}`); w.Code != 200 {
		t.Fatalf("configuration: %d %q", w.Code, w.Body.String())
	}
	var b Data
	saved, err := os.ReadFile(filepath.Join(a.dir, "profiles.json"))
	if err != nil || json.Unmarshal(saved, &b) != nil || b.Subs[0].AutoIntervalMinutes != 15 {
		t.Fatalf("expected persisted preference: %v", err)
	}
	// Restart begins its own in-memory grace interval so no burst on launch.
	restarted := App{d: b, dir: t.TempDir()}
	restarted.tickSubscriptionRefresh16(context.Background(), now, stub)
	restarted.tickSubscriptionRefresh16(context.Background(), now.Add(14*time.Minute), stub)
	waitSubAuto16(t, &restarted)
	if hits.Load() != 0 {
		t.Fatal("enable/restart requested immediately")
	}
	restarted.tickSubscriptionRefresh16(context.Background(), now.Add(15*time.Minute), stub)
	waitSubAuto16(t, &restarted)
	if hits.Load() != 1 || len(restarted.d.Profiles) != 1 || restarted.proc != nil {
		t.Fatalf("eligible request failed or opened proxy: %d", hits.Load())
	}
	stat, _ := restarted.stateAutoSubscription16(restarted.d.Subs[0])
	if stat != "ok" {
		t.Fatalf("unexpected status: %s", stat)
	}
	view, _ := json.Marshal(restarted.state())
	if strings.Contains(string(view), "forbidden-to-disclose") {
		t.Fatal("secret URL leaked in application status")
	}
}
func TestSubscriptionAutoSerialPreservesAndTurnsOff16(t *testing.T) {
	a := App{dir: t.TempDir()}
	a.d.Subs = []Subscription{fakeFeed16("one"), fakeFeed16("two")}
	if _, _, e := a.persistSubscription("one", "Fixture", a.d.Subs[0].URL, stabilityFeedOne, false); e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	for _, id := range []string{"one", "two"} {
		if e := a.setSubscriptionAuto16(id, 15, false, now); e != nil {
			t.Fatal(e)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	start, canceled := make(chan struct{}, 2), make(chan struct{}, 2)
	stub := func(ctx context.Context, _ int, _ *url.URL) ([]byte, error) {
		start <- struct{}{}
		<-ctx.Done()
		canceled <- struct{}{}
		// Even when a transport doesn't report its cancellation, the old bytes cannot be committed.
		return []byte(stabilityFeedTwo), nil
	}
	a.tickSubscriptionRefresh16(ctx, now.Add(15*time.Minute), stub)
	select {
	case <-start:
	case <-time.After(time.Second):
		t.Fatal("worker didn't start")
	}
	a.tickSubscriptionRefresh16(ctx, now.Add(16*time.Minute), stub)
	select {
	case <-start:
		t.Fatal("overlapping refresh")
	default:
	}
	a.mu.Lock()
	err := a.setSubscriptionAuto16("one", 0, false, now.Add(16*time.Minute))
	a.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("turning off did not cancel its request")
	}
	waitSubAuto16(t, &a)
	if len(a.d.Profiles) != 1 || a.d.Profiles[0].Source != stabilityFeedOne {
		t.Fatal("disabled request committed")
	}
	// The remaining feed may attempt after the worker finishes, one at a time.
	failed := func(context.Context, int, *url.URL) ([]byte, error) { return []byte("proxies: []"), nil }
	a.tickSubscriptionRefresh16(ctx, now.Add(17*time.Minute), failed)
	waitSubAuto16(t, &a)
	stat, _ := a.stateAutoSubscription16(a.d.Subs[1])
	if stat != "failed" || len(a.d.Profiles) != 1 || a.d.Profiles[0].Source != stabilityFeedOne {
		t.Fatalf("invalid result changed prior data: %s", stat)
	}
}
func TestSubscriptionAutoProxyNeverFallsBackDirect16(t *testing.T) {
	a := App{dir: t.TempDir()}
	a.d.Subs = []Subscription{fakeFeed16("one")}
	now := time.Now()
	if e := a.setSubscriptionAuto16("one", 15, true, now); e != nil {
		t.Fatal(e)
	}
	var port atomic.Int32
	stub := func(_ context.Context, p int, _ *url.URL) ([]byte, error) {
		port.Store(int32(p))
		return []byte(stabilityFeedOne), nil
	}
	a.tickSubscriptionRefresh16(context.Background(), now.Add(15*time.Minute), stub)
	waitSubAuto16(t, &a)
	stat, _ := a.stateAutoSubscription16(a.d.Subs[0])
	if stat != "proxy_wait" || port.Load() != 0 {
		t.Fatal("missing proxy wasn't skipped")
	}
	a.proc = &exec.Cmd{}
	a.d.Settings.HTTP = 10809
	a.tickSubscriptionRefresh16(context.Background(), now.Add(16*time.Minute), stub)
	waitSubAuto16(t, &a)
	if port.Load() != 10809 {
		t.Fatal("request did not use configured active proxy")
	}
}
