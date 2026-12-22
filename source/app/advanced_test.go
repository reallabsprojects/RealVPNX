package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplaceSubscription(t *testing.T) {
	a := App{}
	x := "trojan://p@host:443?security=tls"
	y := "trojan://q@host:443?security=tls"
	n, _, e := a.replaceSub("one", "a", x+"\n"+y)
	if n != 2 || e != nil {
		t.Fatal(n, e)
	}
	id := a.d.Profiles[0].ID
	a.d.Profiles[0].Favorite = true
	_, _, e = a.replaceSub("one", "b", x)
	if e != nil || len(a.d.Profiles) != 1 || a.d.Profiles[0].ID != id || !a.d.Profiles[0].Favorite {
		t.Fatal("replace failed")
	}
	_, _, e = a.replaceSub("one", "b", "invalid")
	if e == nil || len(a.d.Profiles) != 1 {
		t.Fatal("invalid feed replaced data")
	}
}
func TestMetrics(t *testing.T) {
	d, u := int64(100), int64(25)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(M{"stats": M{"outbound": M{"proxy": M{"downlink": d, "uplink": u}, "direct": M{"downlink": 999}}}})
	}))
	defer server.Close()
	port := server.Listener.Addr().(*net.TCPAddr).Port
	a := App{dir: t.TempDir(), metricsPort: port}
	a.sampleTraffic()
	a.sampleTraffic()
	if !a.statsOK || a.d.Total != (Traffic{100, 25}) {
		t.Fatal(a.d.Total)
	}
	d += 70
	u += 5
	a.sampleTraffic()
	if a.d.Total != (Traffic{170, 30}) {
		t.Fatal(a.d.Total)
	}
	b, e := os.ReadFile(filepath.Join(a.dir, "profiles.json"))
	if e != nil || !strings.Contains(string(b), `"down": 170`) {
		t.Fatal("not persisted")
	}
}
func TestMetricsConfig(t *testing.T) {
	c := withMetrics(M{}, 22222)
	b, _ := json.Marshal(c)
	for _, v := range []string{`"statsOutboundDownlink":true`, `"statsOutboundUplink":true`, `"listen":"127.0.0.1:22222"`} {
		if !strings.Contains(string(b), v) {
			t.Fatal(v)
		}
	}
}
func TestProfileBulkAndConnectMissingCore(t *testing.T) {
	a := App{dir: t.TempDir(), key: "test"}
	a.importText("trojan://p@host:443?security=tls", "")
	id := a.d.Selected
	call := func(action, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://127.0.0.1:123/api/"+action, strings.NewReader(body))
		r.Header.Set("X-RealVPNX", "test")
		w := httptest.NewRecorder()
		a.api(w, r)
		return w
	}
	if w := call("connect", "{}"); w.Code != 400 || !strings.Contains(w.Body.String(), "Install Xray") {
		t.Fatal(w.Body.String())
	}
	if w := call("favorite", `{"id":"`+id+`"}`); w.Code != 200 || !a.d.Profiles[0].Favorite {
		t.Fatal(w.Body.String())
	}
	if w := call("group", `{"ids":["`+id+`"],"name":"testgroup"}`); w.Code != 200 || a.d.Profiles[0].Group != "testgroup" {
		t.Fatal(w.Body.String())
	}
	if w := call("bulkdelete", `{"ids":["`+id+`"]}`); w.Code != 200 || len(a.d.Profiles) != 0 || a.d.Selected != "" {
		t.Fatal(w.Body.String())
	}
}
