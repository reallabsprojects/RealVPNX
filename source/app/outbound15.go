package main

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// These are explicit proxy-profile schemes, not HTTPS subscription URLs.
// No third-party proxy code is embedded; Xray owns the actual protocol handling.
func parseStandardProxy15(line string, p Profile) (Profile, bool, error) {
	scheme, _, _ := strings.Cut(strings.ToLower(line), ":")
	switch scheme {
	case "socks5", "http-proxy", "https-proxy":
	default:
		return p, false, nil
	}
	fail := errors.New("invalid SOCKS5 or HTTP proxy profile")
	u, e := url.Parse(line)
	if e != nil || u.Hostname() == "" || u.RawQuery != "" || (u.Path != "" && u.Path != "/") {
		return p, true, fail
	}
	port := 1080
	switch scheme {
	case "http-proxy":
		port = 8080
	case "https-proxy":
		port = 443
	}
	if u.Port() != "" {
		port, e = strconv.Atoi(u.Port())
		if e != nil || port < 1 || port > 65535 {
			return p, true, fail
		}
	}
	p.Host, p.Port = u.Hostname(), port
	p.Name = val(u.Fragment, p.Host)
	p.Protocol = "http"
	if scheme == "socks5" {
		p.Protocol = "socks"
	}
	settings := M{"address": p.Host, "port": port}
	if u.User != nil {
		user := u.User.Username()
		pass, ok := u.User.Password()
		if user == "" || !ok || pass == "" {
			return p, true, fail
		}
		settings["user"], settings["pass"] = user, pass
	}
	p.Outbound = M{"protocol": p.Protocol, "settings": settings}
	if scheme == "https-proxy" {
		p.Outbound["streamSettings"] = M{"network": "tcp", "security": "tls", "tlsSettings": M{"allowInsecure": false, "serverName": p.Host}}
	}
	return p, true, nil
}
