package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type M = map[string]any
type Profile struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Outbound M      `json:"outbound"`
	Source   string `json:"source,omitempty"`
	Group    string `json:"group,omitempty"`
	Favorite bool   `json:"favorite,omitempty"`
	SubID    string `json:"subId,omitempty"`
}
type Settings struct {
	HTTP    int            `json:"http"`
	SOCKS   int            `json:"socks"`
	Mode    string         `json:"mode"`
	Lang    string         `json:"lang"`
	Theme   string         `json:"theme"`
	Bypass  bool           `json:"bypass"`
	Routing *RoutePolicy16 `json:"routing,omitempty"`
}

func token() string {
	b := make([]byte, 24)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func decode64(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	for _, enc := range []*base64.Encoding{base64.RawStdEncoding, base64.StdEncoding, base64.RawURLEncoding, base64.URLEncoding} {
		if b, e := enc.DecodeString(s); e == nil {
			return b, nil
		}
	}
	return nil, errors.New("invalid base64")
}
func str(m M, k string) string {
	if m[k] == nil {
		return ""
	}
	return fmt.Sprint(m[k])
}
func val(s, d string) string {
	if s == "" {
		return d
	}
	return s
}
func portNum(s string) (int, error) {
	n, e := strconv.Atoi(s)
	if e != nil || n < 1 || n > 65535 {
		return 0, errors.New("invalid port")
	}
	return n, nil
}
func stream(q url.Values) (M, error) {
	n := val(q.Get("type"), "tcp")
	sec := val(q.Get("security"), "none")
	s := M{"network": n, "security": sec}
	switch n {
	case "tcp", "raw":
		if h := q.Get("headerType"); h != "" && h != "none" {
			return nil, errors.New("TCP header camouflage requires raw JSON import")
		}
	case "ws":
		s["wsSettings"] = M{"path": val(q.Get("path"), "/"), "headers": M{"Host": q.Get("host")}}
	case "grpc":
		s["grpcSettings"] = M{"serviceName": q.Get("serviceName"), "multiMode": q.Get("mode") == "multi", "authority": q.Get("authority")}
	case "httpupgrade":
		s["httpupgradeSettings"] = M{"path": val(q.Get("path"), "/"), "host": q.Get("host")}
	case "xhttp", "splithttp":
		s["network"] = "xhttp"
		x := M{"path": val(q.Get("path"), "/"), "host": q.Get("host"), "mode": val(q.Get("mode"), "auto")}
		if v := q.Get("extra"); v != "" {
			var extra M
			if json.Unmarshal([]byte(v), &extra) != nil {
				return nil, errors.New("invalid xhttp extra")
			}
			x["extra"] = extra
		}
		s["xhttpSettings"] = x
	default:
		return nil, fmt.Errorf("unsupported transport: %s (use outbound JSON)", n)
	}
	switch sec {
	case "none":
	case "tls":
		t := M{"allowInsecure": false}
		if v := q.Get("sni"); v != "" {
			t["serverName"] = v
		}
		if v := q.Get("fp"); v != "" {
			t["fingerprint"] = v
		}
		if v := q.Get("alpn"); v != "" {
			t["alpn"] = strings.Split(v, ",")
		}
		s["tlsSettings"] = t
	case "reality":
		if q.Get("pbk") == "" || q.Get("sni") == "" {
			return nil, errors.New("REALITY requires public key and SNI")
		}
		s["realitySettings"] = M{"serverName": q.Get("sni"), "fingerprint": val(q.Get("fp"), "chrome"), "publicKey": q.Get("pbk"), "shortId": q.Get("sid"), "spiderX": q.Get("spx")}
	default:
		return nil, fmt.Errorf("unsupported security: %s", sec)
	}
	return s, nil
}
func parseLink(line string) (Profile, error) {
	p := Profile{ID: token()}
	line = strings.TrimSpace(line)
	p.Source = line
	if candidate, recognized, err := parseStandardProxy15(line, p); recognized {
		return candidate, err
	}
	if strings.HasPrefix(line, "{") {
		var x M
		if e := json.Unmarshal([]byte(line), &x); e != nil {
			return p, e
		}
		if a, ok := x["outbounds"].([]any); ok {
			for _, v := range a {
				if o, ok := v.(M); ok {
					pr := str(o, "protocol")
					if pr != "freedom" && pr != "blackhole" && pr != "dns" {
						x = o
						break
					}
				}
			}
		}
		pr := str(x, "protocol")
		if pr == "" || x["settings"] == nil {
			return p, errors.New("expected Xray outbound JSON")
		}
		p.Protocol = pr
		p.Name = val(str(x, "tag"), "Imported JSON")
		p.Host = "JSON outbound"
		p.Outbound = x
		return p, nil
	}
	if strings.HasPrefix(line, "vmess://") {
		b, e := decode64(strings.TrimPrefix(line, "vmess://"))
		if e != nil {
			return p, e
		}
		var x M
		if e = json.Unmarshal(b, &x); e != nil {
			return p, e
		}
		p.Protocol = "vmess"
		p.Host = str(x, "add")
		p.Port, e = portNum(str(x, "port"))
		if e != nil || p.Host == "" || str(x, "id") == "" {
			return p, errors.New("invalid VMess server")
		}
		p.Name = val(str(x, "ps"), p.Host)
		aid, _ := strconv.Atoi(str(x, "aid"))
		q := url.Values{}
		for k, v := range map[string]string{"type": str(x, "net"), "security": val(str(x, "tls"), "none"), "path": str(x, "path"), "host": str(x, "host"), "sni": str(x, "sni"), "fp": str(x, "fp"), "alpn": str(x, "alpn"), "serviceName": str(x, "path"), "headerType": str(x, "type")} {
			q.Set(k, v)
		}
		s, e := stream(q)
		if e != nil {
			return p, e
		}
		p.Outbound = M{"protocol": "vmess", "settings": M{"vnext": []M{{"address": p.Host, "port": p.Port, "users": []M{{"id": str(x, "id"), "alterId": aid, "security": val(str(x, "scy"), "auto")}}}}}, "streamSettings": s}
		return p, nil
	}
	if strings.HasPrefix(line, "ss://") {
		raw := strings.TrimPrefix(line, "ss://")
		if !strings.Contains(strings.SplitN(raw, "#", 2)[0], "@") {
			parts := strings.SplitN(raw, "#", 2)
			b, e := decode64(parts[0])
			if e != nil {
				return p, e
			}
			line = "ss://" + string(b)
			if len(parts) > 1 {
				line += "#" + parts[1]
			}
		}
	}
	u, e := url.Parse(line)
	if e != nil {
		return p, e
	}
	p.Protocol = strings.ToLower(u.Scheme)
	p.Host = u.Hostname()
	p.Port, e = portNum(u.Port())
	if e != nil || p.Host == "" || u.User == nil {
		return p, errors.New("missing server address, port or credentials")
	}
	p.Name = val(u.Fragment, p.Host)
	q := u.Query()
	if p.Protocol == "ss" {
		p.Protocol = "shadowsocks"
		if q.Get("plugin") != "" {
			return p, errors.New("Shadowsocks plugins not supported")
		}
		method := u.User.Username()
		password, ok := u.User.Password()
		if !ok {
			b, e := decode64(method)
			if e != nil {
				return p, e
			}
			method, password, ok = strings.Cut(string(b), ":")
		}
		if !ok || password == "" {
			return p, errors.New("invalid Shadowsocks credentials")
		}
		p.Outbound = M{"protocol": "shadowsocks", "settings": M{"servers": []M{{"address": p.Host, "port": p.Port, "method": method, "password": password}}}}
		return p, nil
	}
	s, e := stream(q)
	if e != nil {
		return p, e
	}
	cred := u.User.Username()
	if cred == "" {
		return p, errors.New("missing credentials")
	}
	switch p.Protocol {
	case "vless":
		user := M{"id": cred, "encryption": val(q.Get("encryption"), "none")}
		if v := q.Get("flow"); v != "" {
			user["flow"] = v
		}
		p.Outbound = M{"protocol": "vless", "settings": M{"vnext": []M{{"address": p.Host, "port": p.Port, "users": []M{user}}}}, "streamSettings": s}
	case "trojan":
		p.Outbound = M{"protocol": "trojan", "settings": M{"servers": []M{{"address": p.Host, "port": p.Port, "password": cred}}}, "streamSettings": s}
	default:
		return p, errors.New("unsupported link protocol")
	}
	return p, nil
}
func splitImport(s string) []string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "{") {
		return []string{s}
	}
	if !strings.Contains(s, "://") {
		if b, e := decode64(s); e == nil {
			s = string(b)
		}
	}
	return strings.Fields(s)
}
func makeConfig(p Profile, s Settings) M {
	o := M{}
	for k, v := range p.Outbound {
		o[k] = v
	}
	o["tag"] = "proxy"
	rules := []M{}
	if s.Bypass {
		rules = append(rules, M{"type": "field", "ip": []string{"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "::1/128", "fc00::/7", "fe80::/10"}, "outboundTag": "direct"})
	}
	cfg := M{"log": M{"loglevel": "warning"}, "inbounds": []M{{"tag": "socks", "listen": "127.0.0.1", "port": s.SOCKS, "protocol": "socks", "settings": M{"auth": "noauth", "udp": true}}, {"tag": "http", "listen": "127.0.0.1", "port": s.HTTP, "protocol": "http", "settings": M{}}}, "outbounds": []M{o, {"tag": "direct", "protocol": "freedom"}}, "routing": M{"domainStrategy": "AsIs", "rules": rules}}
	routingConfig16(cfg, s)
	return cfg
}
func validateSettings(s Settings) error {
	if s.HTTP < 1024 || s.HTTP > 65535 || s.SOCKS < 1024 || s.SOCKS > 65535 || s.HTTP == s.SOCKS {
		return errors.New("choose two distinct ports (1024–65535)")
	}
	if s.Mode != "system" && s.Mode != "local" {
		return errors.New("invalid mode")
	}
	if s.Lang != "en" && s.Lang != "fa" {
		return errors.New("invalid language")
	}
	if s.Theme != "dark" && s.Theme != "light" {
		return errors.New("invalid theme")
	}
	return validateRouting16(s.Routing)
}
func addr(host string, port int) string { return net.JoinHostPort(host, strconv.Itoa(port)) }
