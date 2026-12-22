package main

import (
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type RouteRule16 struct {
	Kind   string `json:"kind"` // full, domain, cidr, geosite, geoip
	Match  string `json:"match"`
	Action string `json:"action"` // proxy, direct, block
}
type RoutePolicy16 struct {
	Strategy string        `json:"strategy,omitempty"`
	Rules    []RouteRule16 `json:"rules,omitempty"`
	DNS      []string      `json:"dns,omitempty"`
}

var routeDomain16 = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

var routeGeoCategory16 = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,62}$`)

func validDomain16(v string) bool {
	if len(v) < 1 || len(v) > 253 {
		return false
	}
	for _, part := range strings.Split(v, ".") {
		if !routeDomain16.MatchString(part) {
			return false
		}
	}
	return true
}
func validDNS16(v string) bool {
	if a, e := netip.ParseAddr(v); e == nil {
		return a.Zone() == "" && !a.IsUnspecified() && !a.IsMulticast()
	}
	u, e := url.Parse(v)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" || u.Fragment != "" || u.ForceQuery || u.RawQuery != "" || u.Path == "" {
		return false
	}
	if port := u.Port(); port != "" {
		p, e := strconv.Atoi(port)
		if e != nil || p < 1 || p > 65535 {
			return false
		}
	}
	if a, e := netip.ParseAddr(u.Hostname()); e == nil {
		return a.Zone() == "" && !a.IsUnspecified() && !a.IsMulticast()
	}
	return validDomain16(u.Hostname())
}
func validateRouting16(p *RoutePolicy16) error {
	if p == nil {
		return nil
	}
	switch p.Strategy {
	case "", "AsIs", "IPIfNonMatch", "IPOnDemand":
	default:
		return fmt.Errorf("route-strategy-invalid")
	}
	if len(p.Rules) > 48 {
		return fmt.Errorf("route-rule-limit")
	}
	for i, r := range p.Rules {
		valid := false
		switch r.Kind {
		case "full", "domain":
			valid = validDomain16(r.Match)
		case "geosite", "geoip":
			valid = routeGeoCategory16.MatchString(r.Match)
		case "cidr":
			if a, e := netip.ParseAddr(r.Match); e == nil {
				valid = a.Zone() == ""
			} else if p, e := netip.ParsePrefix(r.Match); e == nil {
				valid = p.IsValid()
			}
		}
		if !valid || (r.Action != "proxy" && r.Action != "direct" && r.Action != "block") {
			return fmt.Errorf("route-rule-invalid:%d", i+1)
		}
	}
	if len(p.DNS) > 4 {
		return fmt.Errorf("route-dns-limit")
	}
	for i, v := range p.DNS {
		if len(v) > 300 || !validDNS16(v) {
			return fmt.Errorf("route-dns-invalid:%d", i+1)
		}
	}
	return nil
}

// Rules only affect this Xray instance. The OS resolver/firewall is not modified.
// Explicit rules are first, then the existing optional private-network bypass.
func routingConfig16(c M, s Settings) {
	existing := c["routing"].(M)
	built := []M{}
	strategy := "AsIs"
	needsBlock := false
	p := s.Routing
	if p != nil && validateRouting16(p) == nil {
		if p.Strategy != "" {
			strategy = p.Strategy
		}
		for _, rule := range p.Rules {
			v := M{"type": "field", "outboundTag": rule.Action}
			if rule.Action == "block" {
				needsBlock = true
			}
			switch rule.Kind {
			case "cidr":
				v["ip"] = []string{rule.Match}
			case "geoip":
				v["ip"] = []string{"geoip:" + strings.ToLower(rule.Match)}
			default:
				v["domain"] = []string{rule.Kind + ":" + strings.ToLower(rule.Match)}
			}
			built = append(built, v)
		}
		if len(p.DNS) > 0 {
			c["dns"] = M{"servers": append([]string(nil), p.DNS...)}
		}
	}
	built = append(built, existing["rules"].([]M)...)
	existing["rules"], existing["domainStrategy"] = built, strategy
	if needsBlock {
		c["outbounds"] = append(c["outbounds"].([]M), M{"tag": "block", "protocol": "blackhole"})
	}
}
