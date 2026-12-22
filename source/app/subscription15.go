package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var errSubscriptionHTTPS = errors.New("Subscription must be an HTTPS URL")
var errSubscriptionRedirect = errors.New("Subscription redirect blocked: only HTTPS is allowed")
var errSubscriptionRedirectLimit = errors.New("Subscription redirect limit reached")
var errSubscriptionClash = errors.New("Clash or Mihomo YAML is not supported; ask the provider for an Xray subscription")
var errSubscriptionEmpty = errors.New("No valid profiles; previous subscription preserved")
var errSubscriptionActive = errors.New("Update would remove the active profile; disconnect first")

const subMaxBytes int64 = 8 << 20

func subscriptionURL(input string) (*url.URL, error) {
	s := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(input), "\ufeff"))
	if len(s) > 8192 {
		return nil, errSubscriptionHTTPS
	}
	u, e := url.Parse(s)
	if e != nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" || u.User != nil || u.Opaque != "" || (u.Port() != "" && !validSubscriptionPort(u.Port())) {
		return nil, errSubscriptionHTTPS
	}
	u.Scheme = "https"
	u.Fragment = ""
	u.RawFragment = ""
	return u, nil
}
func validSubscriptionPort(p string) bool {
	n, e := strconv.Atoi(p)
	return e == nil && n > 0 && n <= 65535
}

func checkSubscriptionRedirect(r *http.Request, via []*http.Request) error {
	if len(via) >= 6 {
		return errSubscriptionRedirectLimit
	}
	if _, e := subscriptionURL(r.URL.String()); e != nil {
		return errSubscriptionRedirect
	}
	// Query or path can be the access token even when no credentials are in the URL authority.
	r.Header.Del("Referer")
	r.Header.Del("Authorization")
	r.Header.Del("Cookie")
	return nil
}

func subscriptionClient(port int) *http.Client {
	t := &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, DialContext: (&net.Dialer{Timeout: 9 * time.Second}).DialContext, TLSHandshakeTimeout: 9 * time.Second, ResponseHeaderTimeout: 15 * time.Second, DisableKeepAlives: true, ForceAttemptHTTP2: true}
	if port > 0 {
		t.Proxy = http.ProxyURL(&url.URL{Scheme: "http", Host: addr("127.0.0.1", port)})
	}
	return &http.Client{Transport: t, Timeout: 30 * time.Second, CheckRedirect: checkSubscriptionRedirect}
}

func subscriptionDownloadError(e error) error {
	if e == nil {
		return nil
	}
	// Do not return error.Error() from net/http; it typically includes the full secret URL.
	if errors.Is(e, errSubscriptionRedirect) {
		return errSubscriptionRedirect
	}
	if errors.Is(e, errSubscriptionRedirectLimit) {
		return errSubscriptionRedirectLimit
	}
	var cert *tls.CertificateVerificationError
	var authority x509.UnknownAuthorityError
	var host x509.HostnameError
	if errors.As(e, &cert) || errors.As(e, &authority) || errors.As(e, &host) {
		return errors.New("Subscription TLS certificate could not be verified")
	}
	var dns *net.DNSError
	if errors.As(e, &dns) {
		return errors.New("Subscription server name could not be resolved")
	}
	var timeout net.Error
	if errors.Is(e, context.DeadlineExceeded) || (errors.As(e, &timeout) && timeout.Timeout()) {
		return errors.New("Subscription download timed out")
	}
	return errors.New("Subscription download failed")
}

func downloadSubscription(ctx context.Context, client *http.Client, link *url.URL) ([]byte, error) {
	if link == nil || link.Scheme != "https" {
		return nil, errSubscriptionHTTPS
	}
	r, e := http.NewRequestWithContext(ctx, http.MethodGet, link.String(), nil)
	if e != nil {
		return nil, errSubscriptionHTTPS
	}
	r.Header.Set("Accept", "text/plain, application/json, application/octet-stream;q=0.9, */*;q=0.1")
	r.Header.Set("User-Agent", "RealVPNX/1.5 (Xray; v2rayN subscription format)")
	resp, e := client.Do(r)
	if e != nil {
		return nil, subscriptionDownloadError(e)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Subscription server returned HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > subMaxBytes {
		return nil, errors.New("Subscription response is too large")
	}
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
		return nil, errors.New("Subscription address returned a web page, not profiles")
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, subMaxBytes+1))
	if int64(len(b)) > subMaxBytes {
		return nil, errors.New("Subscription response is too large")
	}
	if e != nil {
		return nil, subscriptionDownloadError(e)
	}
	return b, nil
}

func cleanFeedText(s string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "\ufeff"))
}

func splitSubscription(s string) []string {
	s = cleanFeedText(s)
	if s == "" || !utf8.ValidString(s) {
		return nil
	}
	if !strings.Contains(s, "://") && !strings.HasPrefix(s, "{") && !strings.HasPrefix(s, "[") {
		if d, e := decode64(strings.Join(strings.Fields(s), "")); e == nil {
			s = cleanFeedText(string(d))
		}
	}
	if !utf8.ValidString(s) || s == "" {
		return nil
	}
	if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		var root any
		if json.Unmarshal([]byte(s), &root) != nil {
			return nil
		}
		out := []string{}
		var add func(any)
		add = func(v any) {
			switch item := v.(type) {
			case string:
				if entry := cleanFeedText(item); entry != "" {
					out = append(out, entry)
				}
			case map[string]any:
				if group, ok := item["outbounds"].([]any); ok {
					for _, x := range group {
						if o, ok := x.(map[string]any); ok && subscriptionProtocol(str(o, "protocol")) {
							b, e := json.Marshal(o)
							if e == nil {
								out = append(out, string(b))
							}
						}
					}
					return
				}
				b, e := json.Marshal(item)
				if e == nil {
					out = append(out, string(b))
				}
			}
		}
		switch item := root.(type) {
		case []any:
			for _, x := range item {
				add(x)
			}
		default:
			add(item)
		}
		return out
	}
	if strings.HasPrefix(s, "<") {
		return nil
	}
	out := []string{}
	for _, line := range strings.Split(s, "\n") {
		line = cleanFeedText(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, strings.Fields(line)...)
	}
	return out
}

func subscriptionProtocol(p string) bool {
	switch p {
	case "vless", "vmess", "trojan", "shadowsocks", "socks", "http":
		return true
	}
	return false
}

func looksLikeClashFeed(s string) bool {
	for _, line := range strings.Split(cleanFeedText(s), "\n") {
		key, _, ok := strings.Cut(strings.TrimSpace(line), ":")
		if ok {
			switch strings.ToLower(key) {
			case "proxies", "proxy-groups", "proxy-providers":
				return true
			}
		}
	}
	return false
}
