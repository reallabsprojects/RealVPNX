package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type Traffic struct {
	Down int64 `json:"down"`
	Up   int64 `json:"up"`
}

func freePort() (int, error) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return 0, e
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}
func withMetrics(c M, p int) M {
	c["stats"] = M{}
	c["policy"] = M{"system": M{"statsOutboundDownlink": true, "statsOutboundUplink": true}}
	c["metrics"] = M{"listen": addr("127.0.0.1", p)}
	return c
}
func (a *App) sampleTraffic() {
	if a.metricsPort == 0 {
		return
	}
	c := http.Client{Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}, Timeout: 900 * time.Millisecond}
	r, e := c.Get("http://" + addr("127.0.0.1", a.metricsPort) + "/debug/vars")
	if e != nil {
		a.statsOK = false
		return
	}
	defer r.Body.Close()
	var v struct {
		Stats struct {
			Outbound map[string]struct {
				Downlink int64
				Uplink   int64
			}
		}
	}
	if r.StatusCode != 200 || json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&v) != nil || v.Stats.Outbound == nil {
		a.statsOK = false
		return
	}
	p := v.Stats.Outbound["proxy"]
	d, u := p.Downlink-a.session.Down, p.Uplink-a.session.Up
	if d < 0 || u < 0 {
		a.statsOK = false
		return
	}
	a.session = Traffic{p.Downlink, p.Uplink}
	a.statsOK = true
	a.d.Total.Down += d
	a.d.Total.Up += u
	if d+u > 0 {
		if e := a.save(); e != nil {
			a.log("Traffic save failed")
		}
	}
}
func (a *App) ensureSelected() {
	for _, p := range a.d.Profiles {
		if p.ID == a.d.Selected {
			return
		}
	}
	a.d.Selected = ""
	if len(a.d.Profiles) > 0 {
		a.d.Selected = a.d.Profiles[0].ID
	}
}
func (a *App) subscriptionIndex(id string) int {
	if id != "" {
		for i, sub := range a.d.Subs {
			if sub.ID == id {
				return i
			}
		}
	}
	return -1
}

func (a *App) persistSubscription(id, name, link, text string, add bool) (int, int, error) {
	index := a.subscriptionIndex(id)
	if (add && index >= 0) || (!add && index < 0) || id == "" {
		return 0, 0, errors.New("Invalid subscription ID")
	}
	before := a.d
	n, bad, err := a.replaceSub(id, name, text)
	if err != nil {
		return 0, bad, err
	}
	if a.proc != nil && a.d.Selected != before.Selected {
		a.d = before
		return 0, bad, errSubscriptionActive
	}
	a.d.Subs = append([]Subscription(nil), before.Subs...)
	updated := time.Now().Format(time.RFC3339)
	if add {
		a.d.Subs = append(a.d.Subs, Subscription{ID: id, Name: name, URL: link, Updated: updated})
	} else {
		a.d.Subs[index].Updated = updated
	}
	if err = a.save(); err != nil {
		a.d = before
		return 0, bad, err
	}
	return n, bad, nil
}

func (a *App) deleteSubscription(id string) error {
	index := a.subscriptionIndex(id)
	if index < 0 {
		return errors.New("Subscription not found")
	}
	before := a.d
	a.d.Profiles = make([]Profile, 0, len(before.Profiles))
	for _, p := range before.Profiles {
		if p.SubID != id {
			a.d.Profiles = append(a.d.Profiles, p)
		}
	}
	a.d.Subs = make([]Subscription, 0, len(before.Subs)-1)
	a.d.Subs = append(a.d.Subs, before.Subs[:index]...)
	a.d.Subs = append(a.d.Subs, before.Subs[index+1:]...)
	a.ensureSelected()
	if err := a.save(); err != nil {
		a.d = before
		return err
	}
	a.forgetSubscriptionAuto16(id)
	return nil
}

func (a *App) replaceSub(id, name, text string) (int, int, error) {
	if looksLikeClashFeed(text) {
		return 0, 0, errSubscriptionClash
	}
	old := map[string]Profile{}
	next := []Profile{}
	for _, p := range a.d.Profiles {
		if p.SubID == id {
			old[p.Source] = p
		} else {
			next = append(next, p)
		}
	}
	seen := map[string]bool{}
	n, bad := 0, 0
	for _, v := range splitSubscription(text) {
		p, e := parseLink(v)
		if e != nil || !subscriptionProtocol(p.Protocol) {
			bad++
			continue
		}
		if seen[p.Source] {
			continue
		}
		seen[p.Source] = true
		if len(next) >= 3000 {
			return 0, bad, errors.New("Profile limit exceeded; old subscription preserved")
		}
		if prev, ok := old[p.Source]; ok {
			p = prev
		}
		p.SubID = id
		p.Group = name
		next = append(next, p)
		n++
	}
	if n == 0 {
		return 0, bad, errSubscriptionEmpty
	}
	a.d.Profiles = next
	a.ensureSelected()
	return n, bad, nil
}
func proxyClient(port int, timeout time.Duration) *http.Client {
	u, _ := url.Parse("http://" + addr("127.0.0.1", port))
	return &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u), DisableKeepAlives: true, DisableCompression: true}, Timeout: timeout, CheckRedirect: func(r *http.Request, v []*http.Request) error { return http.ErrUseLastResponse }}
}
func probe(ctx context.Context, port int) (int64, error) {
	c := proxyClient(port, 8*time.Second)
	t := time.Now()
	r, _ := http.NewRequestWithContext(ctx, "GET", "https://www.gstatic.com/generate_204", nil)
	res, e := c.Do(r)
	if e != nil {
		return 0, e
	}
	defer res.Body.Close()
	if res.StatusCode != 204 {
		return 0, errors.New("Unexpected status")
	}
	return time.Since(t).Milliseconds(), nil
}
func (a *App) probeProfile(ctx context.Context, p Profile, s Settings) (int64, error) {
	h, e := freePort()
	if e != nil {
		return 0, e
	}
	s.HTTP = h
	s.SOCKS = h
	cfg := makeConfig(p, s)
	cfg["inbounds"] = []M{{"tag": "http", "listen": "127.0.0.1", "port": h, "protocol": "http", "settings": M{}}}
	f, e := os.CreateTemp(a.dir, "probe-*.json")
	if e != nil {
		return 0, e
	}
	name := f.Name()
	defer os.Remove(name)
	e = json.NewEncoder(f).Encode(cfg)
	f.Close()
	if e != nil {
		return 0, e
	}
	cmd := exec.CommandContext(ctx, a.core(), "run", "-config", name)
	cmd.Dir = filepath.Dir(a.core())
	hide(cmd)
	if e = cmd.Start(); e != nil {
		return 0, e
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	for i := 0; i < 25; i++ {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		c, e := net.DialTimeout("tcp", addr("127.0.0.1", h), 100*time.Millisecond)
		if e == nil {
			c.Close()
			return probe(ctx, h)
		}
		time.Sleep(100 * time.Millisecond)
	}
	return 0, errors.New("Proxy not ready")
}
func (a *App) quick(ctx context.Context, ps []Profile, s Settings) {
	jobs := make(chan Profile)
	var wg sync.WaitGroup
	best := int64(1 << 62)
	id := ""
	done := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				ms, e := a.probeProfile(ctx, p, s)
				a.mu.Lock()
				done++
				if e != nil {
					a.results[p.ID] = -1
				} else {
					a.results[p.ID] = ms
					if ms < best {
						best = ms
						id = p.ID
					}
				}
				a.progress = fmt.Sprintf("%d / %d", done, len(ps))
				a.mu.Unlock()
			}
		}()
	}
send:
	for _, p := range ps {
		select {
		case jobs <- p:
		case <-ctx.Done():
			break send
		}
	}
	close(jobs)
	wg.Wait()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.busy = false
	a.cancelQuick = nil
	a.progress = ""
	if ctx.Err() != nil {
		a.log("Quick Connect cancelled")
		return
	}
	if id == "" {
		a.log("Quick Connect: no working profile")
		a.progress = "No working profile"
		return
	}
	a.d.Selected = id
	a.save()
	if e := a.connect(); e != nil {
		a.log("Quick Connect: " + e.Error())
		a.progress = "Connection failed"
		return
	}
	a.log(fmt.Sprintf("Quick Connect selected %d ms (candidate probe)", best))
	// Candidate testing uses a temporary inbound. The dashboard reports
	// only the separate check of the actual active connection.
	a.busy = true
	a.progress = "verify"
	_, err := a.verifyActiveRoute161(context.Background())
	a.progress = ""
	a.busy = false
	if err != nil {
		a.log("Quick Connect verification on active proxy failed")
	}
}
func speedTest(port int) (M, error) {
	c := proxyClient(port, 30*time.Second)
	var samples []float64
	for i := 0; i < 3; i++ {
		t := time.Now()
		r, e := c.Get("https://speed.cloudflare.com/__down?bytes=0")
		if e != nil {
			return nil, errors.New("Speed test latency failed")
		}
		r.Body.Close()
		if r.StatusCode != 200 {
			return nil, errors.New("Speed test endpoint unavailable")
		}
		samples = append(samples, float64(time.Since(t).Microseconds())/1000)
	}
	ping := (samples[0] + samples[1] + samples[2]) / 3
	t := time.Now()
	r, e := c.Get("https://speed.cloudflare.com/__down?bytes=5000000")
	if e != nil {
		return nil, errors.New("Download test failed")
	}
	n, e := io.Copy(io.Discard, io.LimitReader(r.Body, 5000001))
	r.Body.Close()
	if e != nil || r.StatusCode != 200 || n != 5000000 {
		return nil, errors.New("Download incomplete")
	}
	down := float64(n) * 8 / time.Since(t).Seconds() / 1e6
	data := make([]byte, 2000000)
	if _, e = rand.Read(data); e != nil {
		return nil, e
	}
	t = time.Now()
	r, e = c.Post("https://speed.cloudflare.com/__up", "application/octet-stream", bytes.NewReader(data))
	if e != nil {
		return nil, errors.New("Upload test failed")
	}
	_, e = io.Copy(io.Discard, io.LimitReader(r.Body, 65536))
	r.Body.Close()
	if e != nil || r.StatusCode < 200 || r.StatusCode >= 300 {
		return nil, errors.New("Upload test rejected")
	}
	return M{"ping": ping, "download": down, "upload": float64(len(data)) * 8 / time.Since(t).Seconds() / 1e6, "bytes": n + int64(len(data))}, nil
}

// A live process and both local listeners are prerequisites for starting the
// session. An external connectivity test runs separately afterwards.
func waitLocalProxy(ctx context.Context, exited <-chan struct{}, ports ...int) error {
	dial := net.Dialer{Timeout: 100 * time.Millisecond}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-exited:
			return errors.New("Proxy process exited before local listeners were ready")
		case <-ctx.Done():
			return errors.New("Xray did not open the local HTTP and SOCKS proxy ports")
		default:
		}
		ready := true
		for _, port := range ports {
			conn, err := dial.DialContext(ctx, "tcp", addr("127.0.0.1", port))
			if err != nil {
				ready = false
				break
			}
			_ = conn.Close()
		}
		if ready {
			select {
			case <-exited:
				return errors.New("Proxy process exited before local listeners were ready")
			default:
				return nil
			}
		}
		select {
		case <-exited:
			return errors.New("Proxy process exited before local listeners were ready")
		case <-ctx.Done():
			return errors.New("Xray did not open the local HTTP and SOCKS proxy ports")
		case <-ticker.C:
		}
	}
}
