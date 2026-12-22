package main

import (
	"context"
	"errors"
	"time"
)

// This is one HTTPS response check through the active local proxy entry point.
// Current routing rules can still send that destination direct or block it.
type routeDiagnostic161 struct {
	Status     string    `json:"status"`
	CheckedAt  time.Time `json:"checkedAt"`
	ResponseMS int64     `json:"responseMs"`
}

// Borrow the API owner's lock. Keep connect/disconnect and process exit
// authoritative, and never attach a late result to a different process.
func (a *App) verifyActiveRoute161(ctx context.Context) (int64, error) {
	proc := a.proc
	if proc == nil {
		return 0, errors.New("Connect first")
	}
	if a.routeChecking161 {
		return 0, errors.New("HTTPS verification already in progress")
	}
	port := a.d.Settings.HTTP
	run := a.routeProbe161
	if run == nil {
		run = probe
	}
	a.routeChecking161 = true
	a.mu.Unlock()
	ms, err := run(ctx, port)
	a.mu.Lock()
	if proc != a.proc {
		return 0, errors.New("Proxy changed during connection verification")
	}
	a.routeChecking161 = false
	// A caller that closed the tab had not requested a probe outcome after
	// cancellation; leave any previously completed result intact.
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	status := "verified"
	if err != nil {
		status, ms = "failed", 0
	}
	a.routeResult161 = &routeDiagnostic161{Status: status, CheckedAt: time.Now().UTC(), ResponseMS: ms}
	a.verified = err == nil
	return ms, err
}

func (a *App) resetRoute161() {
	a.verified = false
	a.routeResult161 = nil
	a.routeChecking161 = false
}
