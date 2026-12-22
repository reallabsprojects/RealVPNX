package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStopRetainsUnparseableProxyBackupAndReportsPartialDisconnect(t *testing.T) {
	a := &App{dir: t.TempDir()}
	p := filepath.Join(a.dir, "proxy-backup.json")
	if err := os.WriteFile(p, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	err := a.stop()
	if err == nil || !strings.Contains(err.Error(), "recovery file was kept") {
		t.Fatalf("expected explicit rollback failure; got %v", err)
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "{" {
		t.Fatalf("backup was lost or changed: %q, %v", b, err)
	}
	if len(a.logs) != 1 || !strings.Contains(a.logs[0], "still need recovery") {
		t.Fatalf("incorrect disconnect log: %v", a.logs)
	}
}

func TestConnectionRollbackIncludesBothErrorsWhenRecoveryFails(t *testing.T) {
	a := &App{dir: t.TempDir()}
	if err := os.Mkdir(filepath.Join(a.dir, "proxy-backup.json"), 0700); err != nil {
		t.Fatal(err)
	}
	init := errors.New("connect failed")
	err := a.rollbackConnection(init)
	if !errors.Is(err, init) || !strings.Contains(err.Error(), "Could not restore previous proxy settings") {
		t.Fatalf("unreported errors: %v", err)
	}
}

func TestConnectionRollbackKeepsOriginalCauseOnSuccessfulStop(t *testing.T) {
	a := &App{dir: t.TempDir()}
	init := errors.New("connect failed")
	err := a.rollbackConnection(init)
	if !errors.Is(err, init) || err.Error() != init.Error() {
		t.Fatalf("unexpected joined error: %v", err)
	}
}
