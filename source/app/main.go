package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"
)

//go:embed ui.html brand
var assets embed.FS

type Data struct {
	Profiles []Profile      `json:"profiles"`
	Selected string         `json:"selected"`
	Settings Settings       `json:"settings"`
	Subs     []Subscription `json:"subs"`
	Total    Traffic        `json:"total"`
}
type Subscription struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	URL                 string `json:"url"`
	Updated             string `json:"updated,omitempty"`
	AutoIntervalMinutes int    `json:"autoIntervalMinutes,omitempty"`
	AutoViaProxy        bool   `json:"autoViaProxy,omitempty"`
}
type App struct {
	mu               sync.Mutex
	d                Data
	dir, key         string
	proc             *exec.Cmd
	procDone         <-chan struct{}
	started          time.Time
	logs             []string
	busy             bool
	done             chan struct{}
	stopOnce         sync.Once
	lastSeen         time.Time
	metricsPort      int
	session          Traffic
	statsOK          bool
	progress         string
	results          map[string]int64
	cancelQuick      context.CancelFunc
	verified         bool
	routeResult161   *routeDiagnostic161
	routeChecking161 bool
	routeProbe161    func(context.Context, int) (int64, error)
	autoSubs16       map[string]autoSubscription16
	autoSubRunning16 bool
}

func (a *App) log(s string) {
	a.logs = append(a.logs, time.Now().Format("15:04:05")+"  "+s)
	if len(a.logs) > 150 {
		a.logs = a.logs[len(a.logs)-150:]
	}
}
func writeJSON(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	t, e := os.CreateTemp(filepath.Dir(path), "save-*")
	if e != nil {
		return e
	}
	n := t.Name()
	defer os.Remove(n)
	_, e = t.Write(b)
	if e == nil {
		e = t.Sync()
	}
	closeErr := t.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(n, path)
}
func (a *App) save() error  { return writeJSON(filepath.Join(a.dir, "profiles.json"), a.d) }
func (a *App) core() string { return filepath.Join(a.dir, "core", "xray.exe") }
func (a *App) recover() error {
	p := filepath.Join(a.dir, "proxy-backup.json")
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var v ProxyBackup
	if e = json.Unmarshal(b, &v); e != nil {
		return e
	}
	if e = restoreProxy(v); e != nil {
		return e
	}
	return os.Remove(p)
}
func (a *App) stop() error {
	if a.proc != nil {
		a.sampleTraffic()
		if err := a.proc.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			return fmt.Errorf("Could not stop proxy process: %w", err)
		}
		select {
		case <-a.procDone:
		case <-time.After(2 * time.Second):
			return errors.New("Proxy is still stopping; try again shortly")
		}
		a.proc = nil
		a.procDone = nil
	}
	a.started = time.Time{}
	a.metricsPort = 0
	a.resetRoute161()
	a.statsOK = false
	os.Remove(filepath.Join(a.dir, "active.json"))
	if err := a.recover(); err != nil {
		a.log("Disconnected locally; previous Windows proxy settings still need recovery.")
		return fmt.Errorf("Could not restore previous proxy settings; the recovery file was kept: %w", err)
	}
	a.log("Disconnected")
	return nil
}

// Keep the original error and any rollback failure visible at the same time.
func (a *App) rollbackConnection(cause error) error {
	return errors.Join(cause, a.stop())
}
func (a *App) connect() error {
	if a.busy {
		return errors.New("core installation in progress")
	}
	if a.proc != nil {
		return nil
	}
	if _, e := os.Stat(a.core()); e != nil {
		return errors.New("Install Xray core first in Settings")
	}
	var p Profile
	for _, v := range a.d.Profiles {
		if v.ID == a.d.Selected {
			p = v
		}
	}
	if p.ID == "" {
		return errors.New("Select a profile first")
	}
	if e := a.recover(); e != nil {
		return e
	}
	for _, port := range []int{a.d.Settings.HTTP, a.d.Settings.SOCKS} {
		l, e := net.Listen("tcp", addr("127.0.0.1", port))
		if e != nil {
			return fmt.Errorf("local port %d unavailable", port)
		}
		l.Close()
	}
	path := filepath.Join(a.dir, "active.json")
	mp, err := freePort()
	if err != nil {
		return err
	}
	cfg := withMetrics(makeConfig(p, a.d.Settings), mp)
	if e := writeJSON(path, cfg); e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	check := exec.CommandContext(ctx, a.core(), "run", "-test", "-config", path)
	check.Dir = filepath.Dir(a.core())
	hide(check)
	b, e := check.CombinedOutput()
	if e != nil {
		os.Remove(path)
		a.log("Xray configuration validation failed. Try updating core, checking profile fields, or a different profile.")
		return fmt.Errorf("Xray rejected config (%d bytes of diagnostics); check protocol, transport and core version", len(b))
	}
	cmd := exec.Command(a.core(), "run", "-config", path)
	cmd.Dir = filepath.Dir(a.core())
	hide(cmd)
	if e = cmd.Start(); e != nil {
		os.Remove(path)
		return e
	}
	exited := make(chan struct{})
	a.proc = cmd
	a.procDone = exited
	a.metricsPort = mp
	a.session = Traffic{}
	a.statsOK = false
	a.resetRoute161()
	go func() {
		e := cmd.Wait()
		close(exited) // Publish process exit even while the API owns a.mu.
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.proc == cmd {
			a.proc = nil
			a.procDone = nil
			a.started = time.Time{}
			a.metricsPort = 0
			a.resetRoute161()
			a.statsOK = false
			os.Remove(path)
			if er := a.recover(); er != nil {
				a.log("Proxy restore failed: " + er.Error())
			}
			a.log(fmt.Sprintf("Core exited: %v", e))
		}
	}()
	readyCtx, finishReady := context.WithTimeout(context.Background(), 4*time.Second)
	defer finishReady()
	if err := waitLocalProxy(readyCtx, exited, a.d.Settings.HTTP, a.d.Settings.SOCKS); err != nil {
		return a.rollbackConnection(err)
	}
	if a.d.Settings.Mode == "system" {
		snap, e := snapshotProxy()
		if e != nil {
			return a.rollbackConnection(e)
		}
		if e = writeJSON(filepath.Join(a.dir, "proxy-backup.json"), snap); e != nil {
			return a.rollbackConnection(e)
		}
		if e = applyProxy(a.d.Settings.HTTP); e != nil {
			return a.rollbackConnection(e)
		}
	}
	a.started = time.Now()
	// Profile names can contain confidential account or customer labels.
	a.log("Local proxy started")
	return nil
}
func (a *App) importText(s, g string) (int, int) {
	ok, bad := 0, 0
	seen := map[string]bool{}
	for _, p := range a.d.Profiles {
		seen[p.Source] = true
	}
	for _, v := range splitImport(s) {
		if len(a.d.Profiles) >= 3000 {
			bad++
			break
		}
		p, e := parseLink(v)
		if e != nil {
			bad++
			continue
		}
		if seen[p.Source] {
			continue
		}
		p.Group = g
		a.d.Profiles = append(a.d.Profiles, p)
		seen[p.Source] = true
		ok++
		if a.d.Selected == "" {
			a.d.Selected = p.ID
		}
	}
	return ok, bad
}
func (a *App) state() M {
	_, e := os.Stat(a.core())
	elapsed := 0
	if !a.started.IsZero() {
		elapsed = int(time.Since(a.started).Seconds())
	}
	profiles := make([]M, 0, len(a.d.Profiles))
	counts := make(map[string]int, len(a.d.Subs))
	for _, p := range a.d.Profiles {
		if p.SubID != "" {
			counts[p.SubID]++
		}
		profiles = append(profiles, M{"id": p.ID, "name": p.Name, "protocol": p.Protocol, "host": p.Host, "port": p.Port, "group": p.Group, "favorite": p.Favorite, "subId": p.SubID})
	}
	subs := make([]M, 0, len(a.d.Subs))
	for _, s := range a.d.Subs {
		status, next := a.stateAutoSubscription16(s)
		subs = append(subs, M{"id": s.ID, "name": s.Name, "updated": s.Updated, "count": counts[s.ID], "autoIntervalMinutes": s.AutoIntervalMinutes, "autoViaProxy": s.AutoViaProxy, "autoNextAt": next, "autoStatus": status})
	}
	return M{"profiles": profiles, "selected": a.d.Selected, "settings": a.d.Settings, "subs": subs, "core": e == nil, "connected": a.proc != nil, "elapsed": elapsed, "logs": a.logs, "busy": a.busy, "progress": a.progress, "results": a.results, "session": a.session, "total": a.d.Total, "statsOK": a.statsOK, "verified": a.verified, "httpsProbe": a.routeResult161, "httpsChecking": a.routeChecking161}
}
func reply(w http.ResponseWriter, v any, e error) {
	w.Header().Set("Content-Type", "application/json")
	if e != nil {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(M{"error": e.Error()})
		return
	}
	json.NewEncoder(w).Encode(v)
}
func (a *App) api(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-RealVPNX") != a.key || !strings.HasPrefix(r.Host, "127.0.0.1:") {
		http.Error(w, "Forbidden", 403)
		return
	}
	if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
		http.Error(w, "Forbidden", 403)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lastSeen = time.Now()
	action := strings.TrimPrefix(r.URL.Path, "/api/")
	if action == "state" && r.Method == "GET" {
		reply(w, a.state(), nil)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method", 405)
		return
	}
	var in struct {
		Text, ID, Name, URL string
		ViaProxy            bool
		AutoIntervalMinutes int
		AutoViaProxy        bool
		IDs                 []string
		Size                string
		Settings            Settings
	}
	if action != "corefile" {
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&in); e != nil {
			reply(w, nil, e)
			return
		}
	}
	if a.busy && action != "cancelquick" {
		reply(w, nil, errors.New("Operation in progress"))
		return
	}
	var e error
	var out any = M{"ok": true}
	switch action {
	case "import":
		n, b := a.importText(in.Text, "")
		e = a.save()
		out = M{"added": n, "invalid": b}
	case "select":
		if a.proc != nil {
			e = errors.New("Disconnect before switching profiles")
			break
		}
		prior := a.d.Selected
		found := false
		for _, p := range a.d.Profiles {
			if p.ID == in.ID {
				found = true
				a.d.Selected = p.ID
				break
			}
		}
		if !found {
			e = errors.New("Profile not found")
		} else if e = a.save(); e != nil {
			a.d.Selected = prior
		} else if prior != a.d.Selected {
			a.resetRoute161()
		}
	case "rename":
		for i, p := range a.d.Profiles {
			if p.ID == in.ID && strings.TrimSpace(in.Name) != "" {
				a.d.Profiles[i].Name = strings.TrimSpace(in.Name)
				e = a.save()
				break
			}
		}
	case "delete":
		if a.proc != nil && a.d.Selected == in.ID {
			e = errors.New("Disconnect first")
			break
		}
		for i, p := range a.d.Profiles {
			if p.ID == in.ID {
				a.d.Profiles = append(a.d.Profiles[:i], a.d.Profiles[i+1:]...)
				break
			}
		}
		if a.d.Selected == in.ID {
			a.d.Selected = ""
			if len(a.d.Profiles) > 0 {
				a.d.Selected = a.d.Profiles[0].ID
			}
		}
		e = a.save()
	case "export":
		for _, p := range a.d.Profiles {
			if p.ID == in.ID {
				out = M{"text": p.Source}
				break
			}
		}
	case "backup":
		out = a.d
	case "restorebackup":
		if a.proc != nil {
			e = errors.New("Disconnect before restoring a backup")
			break
		}
		var b Data
		if e = json.Unmarshal([]byte(in.Text), &b); e != nil {
			break
		}
		if e = validateSettings(b.Settings); e != nil {
			break
		}
		if len(b.Profiles) > 3000 || len(b.Subs) > 1000 {
			e = errors.New("Backup too large")
			break
		}
		clean := Data{Settings: b.Settings, Total: b.Total}
		ids := map[string]bool{}
		for _, old := range b.Profiles {
			p, er := parseLink(old.Source)
			if er != nil {
				e = errors.New("Backup contains invalid profile")
				break
			}
			if old.ID == "" || ids[old.ID] {
				e = errors.New("Backup has invalid or duplicate IDs")
				break
			}
			ids[old.ID] = true
			if old.ID == b.Selected {
				clean.Selected = p.ID
			}
			p.Name = val(old.Name, p.Name)
			p.Group = old.Group
			p.Favorite = old.Favorite
			p.SubID = old.SubID
			clean.Profiles = append(clean.Profiles, p)
		}
		if e != nil {
			break
		}
		for _, sub := range b.Subs {
			u, er := subscriptionURL(sub.URL)
			if er != nil {
				e = errors.New("Backup contains invalid subscription URL")
				break
			}
			// preserve subscription IDs for ownership
			sub.URL = u.String()
			sub.AutoIntervalMinutes, sub.AutoViaProxy = 0, false
			clean.Subs = append(clean.Subs, sub)
		}
		if e != nil {
			break
		}
		if clean.Selected == "" && len(clean.Profiles) > 0 {
			clean.Selected = clean.Profiles[0].ID
		}
		old := a.d
		a.d = clean
		if e = a.save(); e != nil {
			a.d = old
		}
	case "settings":
		if a.proc != nil && (a.d.Settings.HTTP != in.Settings.HTTP || a.d.Settings.SOCKS != in.Settings.SOCKS || a.d.Settings.Mode != in.Settings.Mode || a.d.Settings.Bypass != in.Settings.Bypass || !reflect.DeepEqual(a.d.Settings.Routing, in.Settings.Routing)) {
			e = errors.New("Disconnect before changing connection settings")
			break
		}
		if e = validateSettings(in.Settings); e == nil {
			prior := a.d.Settings
			a.d.Settings = in.Settings
			if e = a.save(); e != nil {
				a.d.Settings = prior
			}
		}
	case "connect":
		e = a.connect()
		if e == nil {
			a.busy = true
			a.progress = "verify"
			proc := a.proc
			ms, er := a.verifyActiveRoute161(r.Context())
			a.busy = false
			a.progress = ""
			if a.proc != proc || proc == nil {
				e = errors.New("Proxy stopped during connection verification")
				break
			}
			if er != nil {
				a.log("Proxy started but internet verification failed")
				out = M{"warning": "Local proxy started, but internet test failed. Try another profile or Quick Connect."}
			} else {
				out = M{"ms": ms}
			}
		}
	case "quick":
		if a.proc != nil {
			e = errors.New("Disconnect first")
			break
		}
		if _, er := os.Stat(a.core()); er != nil {
			e = errors.New("Install Xray core first")
			break
		}
		if len(a.d.Profiles) == 0 {
			e = errors.New("Import profiles first")
			break
		}
		ctx, cancel := context.WithCancel(context.Background())
		a.cancelQuick = cancel
		a.busy = true
		a.progress = "0 / " + fmt.Sprint(len(a.d.Profiles))
		a.results = map[string]int64{}
		ps := append([]Profile(nil), a.d.Profiles...)
		go a.quick(ctx, ps, a.d.Settings)
	case "cancelquick":
		if a.cancelQuick != nil {
			a.cancelQuick()
		}
	case "speed":
		if a.proc == nil {
			e = errors.New("Connect first")
			break
		}
		a.busy = true
		a.progress = "speed"
		port := a.d.Settings.HTTP
		a.mu.Unlock()
		out, e = speedTest(port)
		a.mu.Lock()
		a.busy = false
		a.progress = ""
		a.sampleTraffic()
	case "resettraffic":
		a.sampleTraffic()
		a.d.Total = Traffic{}
		e = a.save()
	case "favorite", "group", "bulkdelete":
		ids := map[string]bool{}
		for _, id := range in.IDs {
			ids[id] = true
		}
		ids[in.ID] = true
		if action == "bulkdelete" && a.proc != nil && ids[a.d.Selected] {
			e = errors.New("Disconnect first")
			break
		}
		ps := []Profile{}
		for _, p := range a.d.Profiles {
			if ids[p.ID] {
				switch action {
				case "favorite":
					p.Favorite = !p.Favorite
				case "group":
					p.Group = strings.TrimSpace(in.Name)
				case "bulkdelete":
					continue
				}
			}
			ps = append(ps, p)
		}
		a.d.Profiles = ps
		a.ensureSelected()
		e = a.save()
	case "appbrowser15":
		switch {
		case !validBrowser15(in.ID):
			e = errors.New("browser-invalid")
		case a.d.Settings.Mode != "local":
			e = errors.New("browser-local-required")
		case !a.appBrowserReady15():
			e = errors.New("browser-connect-first")
		default:
			e = launchAppBrowser15(in.ID, a.dir, a.d.Settings.HTTP)
		}
	case "resize":
		e = resizeUI(in.Size)
	case "edit":
		if a.proc != nil && a.d.Selected == in.ID {
			e = errors.New("Disconnect first")
			break
		}
		p, er := parseLink(in.Text)
		if er != nil {
			e = er
			break
		}
		for i, old := range a.d.Profiles {
			if old.ID == in.ID {
				p.ID = old.ID
				p.Group = old.Group
				p.SubID = old.SubID
				p.Favorite = old.Favorite
				a.d.Profiles[i] = p
				e = a.save()
				break
			}
		}

	case "disconnect":
		e = a.stop()
	case "recover":
		if a.proc != nil {
			e = errors.New("Disconnect first")
		} else {
			e = a.recover()
		}
	case "test":
		var p Profile
		for _, v := range a.d.Profiles {
			if v.ID == in.ID {
				p = v
			}
		}
		if p.Port == 0 {
			e = errors.New("No address for TCP test")
			break
		}
		a.mu.Unlock()
		t := time.Now()
		c, er := net.DialTimeout("tcp", addr(p.Host, p.Port), 4*time.Second)
		ms := time.Since(t).Milliseconds()
		if er == nil {
			c.Close()
			out = M{"ms": ms}
		} else {
			e = errors.New("TCP connection failed")
		}
		a.mu.Lock()
	case "verify":
		ms, er := a.verifyActiveRoute161(r.Context())
		if er != nil {
			e = errors.New("Proxied HTTPS request failed")
		} else {
			out = M{"ms": ms}
		}
	case "subauto":
		e = a.setSubscriptionAuto16(in.ID, in.AutoIntervalMinutes, in.AutoViaProxy, time.Now())
	case "subadd", "subrefresh":
		if a.autoSubRunning16 {
			e = errors.New("Automatic subscription refresh in progress")
			break
		}
		if action == "subrefresh" {
			index := a.subscriptionIndex(in.ID)
			if index < 0 {
				e = errors.New("Subscription not found")
				break
			}
			in.URL = a.d.Subs[index].URL
			in.Name = a.d.Subs[index].Name
		}
		u, er := subscriptionURL(in.URL)
		if er != nil {
			e = er
			break
		}
		port := 0
		if in.ViaProxy {
			if a.proc == nil {
				e = errors.New("Connect first to download through the active proxy")
				break
			}
			port = a.d.Settings.HTTP
		}
		a.busy = true
		a.progress = "subscription"
		a.mu.Unlock()
		content, er := downloadSubscription(r.Context(), subscriptionClient(port), u)
		a.mu.Lock()
		a.busy = false
		a.progress = ""
		if er != nil {
			e = er
			break
		}
		id := in.ID
		if action == "subadd" {
			id = token()
		}
		in.Name = strings.TrimSpace(in.Name)
		if in.Name == "" {
			in.Name = u.Host
		}
		n, bad, er := a.persistSubscription(id, in.Name, u.String(), string(content), action == "subadd")
		e = er
		out = M{"added": n, "invalid": bad, "subId": id}
	case "subdelete":
		if a.proc != nil {
			e = errors.New("Disconnect first")
			break
		}
		e = a.deleteSubscription(in.ID)
	case "coreinstall", "corefile":
		if a.proc != nil || a.busy {
			e = errors.New("Disconnect and wait for current installation")
			break
		}
		a.busy = true
		a.mu.Unlock()
		if action == "coreinstall" {
			e = installCore(a.dir)
		} else {
			f, er := os.CreateTemp(a.dir, "manual-*.zip")
			if er == nil {
				_, er = io.Copy(f, http.MaxBytesReader(w, r.Body, 150<<20))
				f.Close()
				if er == nil {
					er = extractCore(a.dir, f.Name())
				}
				os.Remove(f.Name())
			}
			e = er
		}
		a.mu.Lock()
		a.busy = false
		if e == nil {
			a.log("Core installed")
		}
	case "exit":
		if a.busy {
			e = errors.New("Core installation in progress")
			break
		}
		e = a.stop()
		if e == nil {
			a.stopOnce.Do(func() { close(a.done) })
		}
	default:
		e = errors.New("Unknown action")
	}
	reply(w, out, e)
}
func run() error {
	if e := lockInstance(); e != nil {
		return e
	}
	base, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	dir := filepath.Join(base, "RealVPNX")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	a := &App{dir: dir, key: token(), done: make(chan struct{}), lastSeen: time.Now(), d: Data{Settings: Settings{HTTP: 10809, SOCKS: 10808, Mode: "system", Lang: "fa", Theme: "dark", Bypass: true}}}
	if b, e := os.ReadFile(filepath.Join(dir, "profiles.json")); e == nil {
		if e = json.Unmarshal(b, &a.d); e != nil {
			return fmt.Errorf("Cannot read profile data: %w", e)
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	// Migrate legacy profiles linked only by unique subscription name.
	for i, p := range a.d.Profiles {
		if p.SubID == "" && p.Group != "" {
			id := ""
			count := 0
			for _, sub := range a.d.Subs {
				if sub.Name == p.Group {
					id = sub.ID
					count++
				}
			}
			if count == 1 {
				a.d.Profiles[i].SubID = id
			}
		}
	}
	if e = validateSettings(a.d.Settings); e != nil {
		return e
	}
	if e = a.recover(); e != nil {
		return fmt.Errorf("Previous proxy settings could not be restored: %w", e)
	}
	os.Remove(filepath.Join(dir, "active.json"))
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return e
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", a.api)
	mux.HandleFunc("/brand/", func(w http.ResponseWriter, r *http.Request) {
		name, _ := strings.CutPrefix(r.URL.Path, "/brand/")
		switch name {
		case "horizontal_black.svg", "horizontal_white.svg", "symbol_black.svg", "symbol_white.svg", "connected.svg", "connecting.svg", "disconnected.svg", "error.svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case "real-labs-34b-07.png":
			w.Header().Set("Content-Type", "image/png")
		case "RealVPNX.ico":
			w.Header().Set("Content-Type", "image/x-icon")
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; sandbox")
		b, err := assets.ReadFile("brand/" + name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" || r.URL.Query().Get("key") != a.key {
			http.NotFound(w, r)
			return
		}
		b, _ := assets.ReadFile("ui.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; frame-ancestors 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Write(bytes.ReplaceAll(b, []byte("__SESSION_KEY__"), []byte(a.key)))
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go srv.Serve(l)
	if e = openUI("http://"+l.Addr().String()+"/?key="+a.key, dir); e != nil {
		return e
	}
	autoCtx, stopAuto := context.WithCancel(context.Background())
	defer stopAuto()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	var retryIdleStopAt time.Time
	for {
		select {
		case <-a.done:
			ctx, c := context.WithTimeout(context.Background(), 3*time.Second)
			defer c()
			return srv.Shutdown(ctx)
		case <-sig:
			a.mu.Lock()
			err := a.stop()
			a.mu.Unlock()
			return err
		case now := <-tick.C:
			a.mu.Lock()
			if a.proc != nil {
				a.sampleTraffic()
			}
			if !a.busy && now.Sub(a.lastSeen) > 2*time.Minute && !now.Before(retryIdleStopAt) {
				err := a.stop()
				a.mu.Unlock()
				if err == nil {
					return nil
				}
				// Keep the UI and recovery action reachable after a failed restore.
				// Skip subscription jobs until this iteration has recovered.
				retryIdleStopAt = now.Add(30 * time.Second)
				continue
			}
			if !retryIdleStopAt.IsZero() && now.Sub(a.lastSeen) > 2*time.Minute {
				a.mu.Unlock()
				continue
			}
			retryIdleStopAt = time.Time{}
			a.mu.Unlock()
			a.tickSubscriptionRefresh16(autoCtx, time.Now(), fetchAutoSubscription16)
		}
	}
}
func main() {
	if e := run(); e != nil {
		showError(e.Error())
	}
}
