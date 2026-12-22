package main

import (
	"context"
	"errors"
	"net/url"
	"time"
)

type autoSubscription16 struct {
	next   time.Time
	status string
	cancel context.CancelFunc
}
type subscriptionJob16 struct {
	sub  Subscription
	port int
	next time.Time
}
type autoSubscriptionFetch16 func(context.Context, int, *url.URL) ([]byte, error)

var errSubAutoInterval16 = errors.New("Choose off, 15, 30, 60, 360 or 1440 minutes")

func validAutoInterval16(n int) bool {
	switch n {
	case 0, 15, 30, 60, 360, 1440:
		return true
	}
	return false
}
func autoInterval16(n int) time.Duration { return time.Duration(n) * time.Minute }
func (a *App) stateAutoSubscription16(s Subscription) (status, next string) {
	if !validAutoInterval16(s.AutoIntervalMinutes) || s.AutoIntervalMinutes == 0 {
		return "disabled", ""
	}
	runtime := a.autoSubs16[s.ID]
	status = runtime.status
	if status == "" {
		status = "waiting"
	}
	if !runtime.next.IsZero() {
		next = runtime.next.UTC().Format(time.RFC3339)
	}
	return
}

// Called with the application mutex; schedule changes are committed before becoming active.
func (a *App) setSubscriptionAuto16(id string, minutes int, viaProxy bool, now time.Time) error {
	if !validAutoInterval16(minutes) {
		return errSubAutoInterval16
	}
	i := a.subscriptionIndex(id)
	if i < 0 {
		return errors.New("Subscription not found")
	}
	before := a.d.Subs
	next := append([]Subscription(nil), before...)
	next[i].AutoIntervalMinutes, next[i].AutoViaProxy = minutes, minutes > 0 && viaProxy
	a.d.Subs = next
	if err := a.save(); err != nil {
		a.d.Subs = before
		return errors.New("Could not save subscription refresh settings")
	}
	if a.autoSubs16 == nil {
		a.autoSubs16 = make(map[string]autoSubscription16)
	}
	a.forgetSubscriptionAuto16(id)
	if minutes != 0 {
		a.autoSubs16[id] = autoSubscription16{next: now.Add(autoInterval16(minutes)), status: "waiting"}
	}
	return nil
}

// Through the app ticker, reserve only one already-enabled, due feed. A freshly
// initialized runtime, including app restart, waits one full interval.
func (a *App) claimSubscriptionRefresh16(now time.Time) *subscriptionJob16 {
	if a.busy || a.autoSubRunning16 {
		return nil
	}
	if a.autoSubs16 == nil {
		a.autoSubs16 = make(map[string]autoSubscription16)
	}
	var choice *subscriptionJob16
	for _, s := range a.d.Subs {
		if !validAutoInterval16(s.AutoIntervalMinutes) || s.AutoIntervalMinutes == 0 {
			continue
		}
		rt := a.autoSubs16[s.ID]
		if rt.next.IsZero() {
			a.autoSubs16[s.ID] = autoSubscription16{next: now.Add(autoInterval16(s.AutoIntervalMinutes)), status: "waiting"}
			continue
		}
		if now.Before(rt.next) {
			continue
		}
		port := 0
		if s.AutoViaProxy {
			if a.proc == nil {
				a.autoSubs16[s.ID] = autoSubscription16{next: now.Add(time.Minute), status: "proxy_wait"}
				continue
			}
			port = a.d.Settings.HTTP
		}
		if choice == nil || rt.next.Before(choice.next) {
			choice = &subscriptionJob16{s, port, rt.next}
		}
	}
	if choice != nil {
		choice.next = now.Add(autoInterval16(choice.sub.AutoIntervalMinutes))
		a.autoSubs16[choice.sub.ID] = autoSubscription16{next: choice.next, status: "running"}
		a.autoSubRunning16 = true
	}
	return choice
}

func (a *App) tickSubscriptionRefresh16(ctx context.Context, now time.Time, fetch autoSubscriptionFetch16) {
	if ctx.Err() != nil {
		return
	}
	a.mu.Lock()
	job := a.claimSubscriptionRefresh16(now)
	if job == nil {
		a.mu.Unlock()
		return
	}
	proc := a.proc
	requestCtx, cancel := context.WithTimeout(ctx, 31*time.Second)
	rt := a.autoSubs16[job.sub.ID]
	rt.cancel = cancel
	a.autoSubs16[job.sub.ID] = rt
	a.mu.Unlock()
	go func() {
		defer cancel()
		url, e := subscriptionURL(job.sub.URL)
		var raw []byte
		if e == nil {
			raw, e = fetch(requestCtx, job.port, url)
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		a.autoSubRunning16 = false
		i := a.subscriptionIndex(job.sub.ID)
		rt := a.autoSubs16[job.sub.ID]
		if ctx.Err() != nil || i < 0 || a.d.Subs[i] != job.sub || rt.status != "running" || !rt.next.Equal(job.next) {
			return
		}
		if a.busy || job.sub.AutoViaProxy && (a.proc == nil || a.proc != proc || a.d.Settings.HTTP != job.port) {
			a.autoSubs16[job.sub.ID] = autoSubscription16{next: time.Now().Add(time.Minute), status: "waiting"}
			return
		}
		if e == nil {
			_, _, e = a.persistSubscription(job.sub.ID, job.sub.Name, job.sub.URL, string(raw), false)
		}
		status := "ok"
		if e != nil {
			status = "failed"
		}
		a.autoSubs16[job.sub.ID] = autoSubscription16{next: job.next, status: status}
	}()
}
func fetchAutoSubscription16(ctx context.Context, port int, link *url.URL) ([]byte, error) {
	return downloadSubscription(ctx, subscriptionClient(port), link)
}

// Safe after removal or replacement of a schedule (application mutex held).
func (a *App) forgetSubscriptionAuto16(id string) {
	if c := a.autoSubs16[id].cancel; c != nil {
		c()
	}
	delete(a.autoSubs16, id)
}
