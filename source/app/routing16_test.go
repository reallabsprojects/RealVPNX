package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRoutingConfig16(t *testing.T) {
	p := &RoutePolicy16{Strategy: "IPIfNonMatch", DNS: []string{"https://resolver.example.invalid/dns-query", "192.0.2.53"}, Rules: []RouteRule16{
		{"full", "One.Example.invalid", "block"}, {"domain", "example.invalid", "proxy"}, {"cidr", "192.0.2.0/24", "direct"},
	}}
	if e := validateRouting16(p); e != nil {
		t.Fatal(e)
	}
	c := makeConfig(Profile{Outbound: M{"protocol": "trojan"}}, Settings{HTTP: 10809, SOCKS: 10808, Bypass: true, Routing: p})
	r := c["routing"].(M)
	if r["domainStrategy"] != "IPIfNonMatch" || len(r["rules"].([]M)) != 4 {
		t.Fatalf("%v", r)
	}
	rules := r["rules"].([]M)
	if rules[0]["outboundTag"] != "block" || rules[0]["domain"].([]string)[0] != "full:one.example.invalid" || rules[1]["domain"].([]string)[0] != "domain:example.invalid" || rules[2]["ip"].([]string)[0] != "192.0.2.0/24" {
		t.Fatal(rules)
	}
	if c["outbounds"].([]M)[0]["tag"] != "proxy" || c["outbounds"].([]M)[2]["protocol"] != "blackhole" || len(c["dns"].(M)["servers"].([]string)) != 2 {
		t.Fatal(c)
	}
	data, _ := json.Marshal(Settings{Routing: p})
	var round Settings
	if e := json.Unmarshal(data, &round); e != nil || round.Routing.Rules[1].Match != "example.invalid" {
		t.Fatal(e)
	}
}
func TestRoutingValidation16(t *testing.T) {
	for _, r := range []RouteRule16{{"regexp", "one.example.invalid", "direct"}, {"full", "*.example.invalid", "direct"}, {"full", "https://example.invalid", "direct"}, {"cidr", "127.0.0.1%eth0", "direct"}, {"cidr", "fdaa::/800", "proxy"}, {"domain", "one.example.invalid", "shell"}} {
		if validateRouting16(&RoutePolicy16{Rules: []RouteRule16{r}}) == nil {
			t.Fatal("invalid rule accepted", r)
		}
	}
	for _, v := range []string{"http://example.invalid/dns", "https://user:pass@example.invalid/dns", "https://example.invalid/dns?token=secret", "0.0.0.0", "ff02::1", "file:///tmp/hosts"} {
		if e := validateRouting16(&RoutePolicy16{DNS: []string{v}}); e == nil || strings.Contains(e.Error(), v) {
			t.Fatal("invalid resolver accepted or echoed")
		}
	}
	if e := validateRouting16(nil); e != nil {
		t.Fatal(e)
	}
}

func TestGeoRouting16(t *testing.T) {
	p := &RoutePolicy16{Rules: []RouteRule16{{"geosite", "Category-Example", "block"}, {"geoip", "Private", "direct"}}}
	if err := validateRouting16(p); err != nil {
		t.Fatal(err)
	}
	c := makeConfig(Profile{Outbound: M{"protocol": "trojan"}}, Settings{Routing: p})
	r := c["routing"].(M)["rules"].([]M)
	if r[0]["domain"].([]string)[0] != "geosite:category-example" || r[1]["ip"].([]string)[0] != "geoip:private" {
		t.Fatal(r)
	}
	if validateRouting16(&RoutePolicy16{Rules: []RouteRule16{{"geoip", "ext:user.dat:secret", "proxy"}}}) == nil {
		t.Fatal("external file syntax accepted")
	}
}
