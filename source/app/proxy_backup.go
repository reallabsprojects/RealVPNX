package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Shared between Windows restore and the platform-independent validation tests.
// Retain the format written by previous releases.
type RegValue struct {
	Exists      bool
	Kind, Value string
}

type ProxyBackup struct{ Enable, Server RegValue }

type savedRegValue struct {
	Exists      *bool
	Kind, Value *string
}

// A partially written or unexpectedly shaped backup must never be interpreted
// as an instruction to remove both Windows registry values.
func decodeProxyBackup(data []byte) (ProxyBackup, error) {
	var raw struct{ Enable, Server *savedRegValue }
	if err := json.Unmarshal(data, &raw); err != nil {
		return ProxyBackup{}, fmt.Errorf("unreadable proxy recovery backup: %w", err)
	}
	enable, err := readSavedRegValue("ProxyEnable", raw.Enable)
	if err != nil {
		return ProxyBackup{}, err
	}
	server, err := readSavedRegValue("ProxyServer", raw.Server)
	if err != nil {
		return ProxyBackup{}, err
	}
	return ProxyBackup{Enable: enable, Server: server}, nil
}

func readSavedRegValue(name string, entry *savedRegValue) (RegValue, error) {
	if entry == nil || entry.Exists == nil || entry.Kind == nil || entry.Value == nil {
		return RegValue{}, fmt.Errorf("proxy recovery backup has an incomplete %s entry", name)
	}
	v := RegValue{Exists: *entry.Exists, Kind: *entry.Kind, Value: *entry.Value}
	if !v.Exists {
		if v.Kind != "" || v.Value != "" {
			return RegValue{}, fmt.Errorf("proxy recovery backup has contradictory %s data", name)
		}
		return RegValue{}, nil
	}
	switch name {
	case "ProxyEnable":
		if v.Kind != "REG_DWORD" {
			return RegValue{}, errors.New("proxy recovery backup has an invalid ProxyEnable type")
		}
		number, base := v.Value, 10
		if strings.HasPrefix(number, "0x") || strings.HasPrefix(number, "0X") {
			number, base = number[2:], 16
		}
		if _, err := strconv.ParseUint(number, base, 32); err != nil {
			return RegValue{}, errors.New("proxy recovery backup has an invalid ProxyEnable value")
		}
	case "ProxyServer":
		if v.Kind != "REG_SZ" && v.Kind != "REG_EXPAND_SZ" {
			return RegValue{}, errors.New("proxy recovery backup has an invalid ProxyServer type")
		}
		if strings.ContainsRune(v.Value, '\x00') {
			return RegValue{}, errors.New("proxy recovery backup has an invalid ProxyServer value")
		}
	}
	return v, nil
}

// Do not switch Windows into system mode if the previous settings cannot be
// represented and verified using the same parser we will use to restore them.
func saveValidatedProxyBackup(path string, snapshot ProxyBackup) error {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	if _, err = decodeProxyBackup(data); err != nil {
		return err
	}
	return writeJSON(path, snapshot)
}
