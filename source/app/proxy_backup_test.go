package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecodeProxyBackupAcceptsExistingWriterFormat(t *testing.T) {
	cases := []ProxyBackup{
		{},
		{Enable: RegValue{true, "REG_DWORD", "0x00000000"}, Server: RegValue{true, "REG_SZ", ""}},
		{Enable: RegValue{true, "REG_DWORD", "1"}, Server: RegValue{true, "REG_EXPAND_SZ", "%PROXY%"}},
	}
	for _, want := range cases {
		data, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		got, err := decodeProxyBackup(data)
		if err != nil || got != want {
			t.Fatalf("want %#v; got %#v, %v", want, got, err)
		}
	}
}

func TestDecodeProxyBackupRejectsIncompleteAndIncompatibleEntries(t *testing.T) {
	cases := []string{
		`null`, `{}`, `{"Enable":{},"Server":{}}`,
		`{"Enable":{"Exists":false,"Kind":"","Value":""}}`,
		`{"Enable":{"Exists":null,"Kind":"","Value":""},"Server":{"Exists":false,"Kind":"","Value":""}}`,
		`{"Enable":{"Exists":true,"Kind":"REG_DWORD","Value":"0x100000000"},"Server":{"Exists":false,"Kind":"","Value":""}}`,
		`{"Enable":{"Exists":false,"Kind":"REG_DWORD","Value":"1"},"Server":{"Exists":false,"Kind":"","Value":""}}`,
		`{"Enable":{"Exists":false,"Kind":"","Value":""},"Server":{"Exists":true,"Kind":"REG_BINARY","Value":""}}`,
	}
	for _, data := range cases {
		if _, err := decodeProxyBackup([]byte(data)); err == nil {
			t.Fatalf("accepted invalid backup %q", data)
		}
	}
}

func TestPartialStructuredBackupIsKeptWhenDisconnectCannotRestore(t *testing.T) {
	a := &App{dir: t.TempDir()}
	p := filepath.Join(a.dir, "proxy-backup.json")
	data := "{}"
	if err := os.WriteFile(p, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.stop(); err == nil || !strings.Contains(err.Error(), "recovery file was kept") {
		t.Fatalf("expected an explicit incomplete-backup failure, got %v", err)
	}
	if got, err := os.ReadFile(p); err != nil || string(got) != data {
		t.Fatalf("backup not preserved; got %q, %v", got, err)
	}
}

func TestUnexpectedSnapshotIsNotWrittenForLaterRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "proxy-backup.json")
	bad := ProxyBackup{Enable: RegValue{true, "REG_SZ", "unexpected"}}
	if err := saveValidatedProxyBackup(path, bad); err == nil {
		t.Fatal("accepted invalid snapshot")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("wrote invalid backup: %v", err)
	}
}
