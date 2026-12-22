package main

import (
	"archive/zip"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinks(t *testing.T) {
	vm := base64.StdEncoding.EncodeToString([]byte(`{"ps":"VM","add":"example.org","port":"443","id":"11111111-1111-4111-8111-111111111111","net":"ws","tls":"tls","path":"/abc"}`))
	for _, x := range []struct{ link, proto string }{{"vless://11111111-1111-4111-8111-111111111111@example.org:443?security=reality&sni=example.org&pbk=key&sid=aa&type=tcp&flow=xtls-rprx-vision#Reality", "vless"}, {"vmess://" + vm, "vmess"}, {"trojan://password@example.org:443?security=tls&type=grpc&serviceName=foo#Trojan", "trojan"}, {"ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-256-gcm:secret")) + "@example.org:8388#SS", "shadowsocks"}, {`{"protocol":"socks","settings":{"servers":[{"address":"example.org","port":1080}]}}`, "socks"}} {
		p, e := parseLink(x.link)
		if e != nil || p.Protocol != x.proto {
			t.Fatalf("%s %v", x.proto, e)
		}
		c := makeConfig(p, Settings{HTTP: 10809, SOCKS: 10808, Bypass: true})
		b, e := json.Marshal(c)
		if e != nil || !strings.Contains(string(b), `"127.0.0.1"`) {
			t.Fatal("bad config")
		}
	}
}
func TestReject(t *testing.T) {
	for _, s := range []string{"https://foo", "vless://id@host:0", "vless://id@host:443?security=reality", "trojan://p@host:443?type=unknown", "ss://abc@host:8388"} {
		if _, e := parseLink(s); e == nil {
			t.Fatal("accepted invalid link", s)
		}
	}
}
func TestSubscription(t *testing.T) {
	s := "trojan://p@host:443?security=tls\nvless://id@host:443"
	if n := len(splitImport(base64.StdEncoding.EncodeToString([]byte(s)))); n != 2 {
		t.Fatal(n)
	}
	a := App{}
	n, b := a.importText(s, "group")
	if n != 2 || b != 0 {
		t.Fatal(n, b)
	}
	n, _ = a.importText(s, "group")
	if n != 0 {
		t.Fatal("duplicate imported")
	}
}
func TestSettings(t *testing.T) {
	s := Settings{HTTP: 10809, SOCKS: 10808, Mode: "system", Lang: "fa", Theme: "dark"}
	if e := validateSettings(s); e != nil {
		t.Fatal(e)
	}
	s.SOCKS = s.HTTP
	if validateSettings(s) == nil {
		t.Fatal("duplicate port")
	}
}
func TestArchive(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "core.zip")
	f, _ := os.Create(p)
	z := zip.NewWriter(f)
	w, _ := z.Create("xray.exe")
	w.Write([]byte("dummy"))
	w, _ = z.Create("../../evil.exe")
	w.Write([]byte("bad"))
	z.Close()
	f.Close()
	if e := extractCore(d, p); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(d, "core", "xray.exe")); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(d, "evil.exe")); !os.IsNotExist(e) {
		t.Fatal("unexpected file")
	}
}
func TestAPIAuth(t *testing.T) {
	a := App{key: "secret"}
	r := httptest.NewRequest("GET", "http://127.0.0.1:123/api/state", nil)
	w := httptest.NewRecorder()
	a.api(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatal(w.Code)
	}
	r.Header.Set("X-RealVPNX", "secret")
	r.Header.Set("Origin", "https://evil.example")
	w = httptest.NewRecorder()
	a.api(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
