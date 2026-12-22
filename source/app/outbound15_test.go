package main

import "testing"

func TestStandardProxyOutbound15(t *testing.T) {
	for _, c := range []struct {
		link, p string
		port    int
		tls     bool
	}{
		{"socks5://127.0.0.1:1085#Local", "socks", 1085, false},
		{"socks5://sample:secret@127.0.0.1", "socks", 1080, false},
		{"http-proxy://localhost", "http", 8080, false},
		{"https-proxy://sample:p%40ss@proxy.example.invalid#Test", "http", 443, true},
	} {
		got, e := parseLink(c.link)
		if e != nil || got.Protocol != c.p || got.Port != c.port {
			t.Fatalf("invalid result for fixture: %v", e)
		}
		sc, found := got.Outbound["streamSettings"]
		if found != c.tls {
			t.Fatalf("TLS mismatch")
		}
		if found && (sc.(M)["tlsSettings"].(M)["allowInsecure"] != false) {
			t.Fatal("TLS not verified")
		}
	}
	for _, s := range []string{"socks5://", "socks5://user@host", "http-proxy://host:0", "https-proxy://host?allowInsecure=true", "https://example.invalid/sub"} {
		if _, e := parseLink(s); e == nil {
			t.Fatal("non-profile accepted")
		}
	}
}
