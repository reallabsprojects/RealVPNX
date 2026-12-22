package main

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

func TestLocalProxyReadinessRequiresBothPortsAndLiveProcess(t *testing.T) {
	http, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer http.Close()
	socks, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socks.Close()
	httpPort := http.Addr().(*net.TCPAddr).Port
	socksPort := socks.Addr().(*net.TCPAddr).Port
	exited := make(chan struct{})
	if err = waitLocalProxy(context.Background(), exited, httpPort, socksPort); err != nil {
		t.Fatal(err)
	}
	_ = socks.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Millisecond)
	defer cancel()
	if err = waitLocalProxy(ctx, exited, httpPort, socksPort); err == nil || !strings.Contains(err.Error(), "HTTP and SOCKS") {
		t.Fatalf("single port accepted: %v", err)
	}
	close(exited)
	if err = waitLocalProxy(context.Background(), exited, httpPort); err == nil || !strings.Contains(err.Error(), "process exited") {
		t.Fatalf("exited process accepted: %v", err)
	}
}
