package main

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestSubscriptionURLDoesNotKeepFragment(t *testing.T) {
	u, e := subscriptionURL(" \uFEFF https://public.invalid/feed?token=ABC#browser \r\n")
	if e != nil || u.String() != "https://public.invalid/feed?token=ABC" {
		t.Fatalf("got %v %v", u, e)
	}
	for _, x := range []string{"http://public.invalid", "https://user:token@public.invalid/sub", "https:secret", "https://public.invalid:99999", "https://"} {
		if _, e = subscriptionURL(x); !errors.Is(e, errSubscriptionHTTPS) {
			t.Fatalf("expected rejection for %q", x)
		}
	}
}

func TestSubscriptionTLSBoundariesAndSafeMessages(t *testing.T) {
	var unencrypted atomic.Int32
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { unencrypted.Add(1) }))
	defer plain.Close()
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ref := r.Header.Get("Referer"); ref != "" {
			t.Errorf("secret exposed in Referer: %q", ref)
		}
		if ua := r.Header.Get("User-Agent"); !strings.Contains(ua, "Xray") {
			t.Errorf("wrong provider negotiation UA: %q", ua)
		}
		fmt.Fprint(w, stabilityFeedTwo)
	}))
	defer target.Close()
	feed := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			fmt.Fprint(w, stabilityFeedOne)
		case "/https":
			http.Redirect(w, r, target.URL, http.StatusFound)
		case "/http":
			http.Redirect(w, r, plain.URL, http.StatusFound)
		case "/cycle":
			http.Redirect(w, r, "/cycle", http.StatusFound)
		case "/missing":
			w.WriteHeader(http.StatusForbidden)
		case "/page":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<p>Not data</p>")
		case "/large":
			w.Header().Set("Content-Length", fmt.Sprint(subMaxBytes+1))
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer feed.Close()
	client := subscriptionClient(0)
	pool := x509.NewCertPool()
	pool.AddCert(feed.Certificate())
	pool.AddCert(target.Certificate())
	client.Transport.(*http.Transport).TLSClientConfig.RootCAs = pool
	for _, fixture := range []struct{ path, want string }{
		{"/ok", stabilityFeedOne}, {"/https", stabilityFeedTwo},
	} {
		u, _ := subscriptionURL(feed.URL + fixture.path + "?token=test-secret-not-for-display")
		got, e := downloadSubscription(context.Background(), client, u)
		if e != nil || string(got) != fixture.want {
			t.Fatalf("%s: %v %v", fixture.path, string(got), e)
		}
	}
	for _, fixture := range []struct{ path, want string }{
		{"/http", errSubscriptionRedirect.Error()}, {"/cycle", errSubscriptionRedirectLimit.Error()},
		{"/missing", "Subscription server returned HTTP 403"}, {"/page", "Subscription address returned a web page, not profiles"}, {"/large", "Subscription response is too large"},
	} {
		u, _ := subscriptionURL(feed.URL + fixture.path + "?token=test-secret-not-for-display")
		_, e := downloadSubscription(context.Background(), client, u)
		if e == nil || e.Error() != fixture.want {
			t.Fatalf("%s: %v", fixture.path, e)
		}
	}
	u, _ := subscriptionURL(feed.URL + "/ok?token=test-secret-not-for-display")
	if _, e := downloadSubscription(context.Background(), subscriptionClient(0), u); e == nil || e.Error() != "Subscription TLS certificate could not be verified" {
		t.Fatalf("untrusted TLS %v", e)
	}
	if unencrypted.Load() != 0 {
		t.Fatal("HTTPS downgrade reached its destination")
	}
}

func TestSubscriptionBodyFormatsAndConnectedRefresh(t *testing.T) {
	a := App{dir: t.TempDir()}
	raw := base64.RawURLEncoding.EncodeToString([]byte("\ufeff# Title\r\n" + stabilityFeedOne + "\r\n" + stabilityFeedTwo + "\r\n" + stabilityFeedTwo))
	wrapped := "\ufeff " + raw[:len(raw)/2] + "\r\n " + raw[len(raw)/2:]
	n, b, e := a.persistSubscription("test", "Provider", "https://test.invalid/feed", wrapped, true)
	if e != nil || n != 2 || b != 0 || a.proc != nil {
		t.Fatalf("wrapped: n=%d b=%d %v", n, b, e)
	}
	a.proc = &exec.Cmd{} // state-only fixture, no real process or network.
	before := a.d
	if _, _, e = a.persistSubscription("test", "Provider", "https://test.invalid/feed", stabilityFeedTwo, false); !errors.Is(e, errSubscriptionActive) || !reflect.DeepEqual(a.d, before) {
		t.Fatalf("active remove changed prior: %v", e)
	}
	for _, input := range []struct {
		body    string
		wantErr error
	}{{"", errSubscriptionEmpty}, {"<html>invalid</html>", errSubscriptionEmpty}, {"\ufeffproxies:\n - name: test", errSubscriptionClash}} {
		if _, _, e = a.persistSubscription("test", "Provider", "https://test.invalid/feed", input.body, false); !errors.Is(e, input.wantErr) || !reflect.DeepEqual(a.d, before) {
			t.Fatalf("invalid update changed prior: %v", e)
		}
	}
	jsonFeed := fmt.Sprintf("[%q, {\"protocol\":\"trojan\",\"tag\":\"json\",\"settings\":{\"servers\":[]}}, \"unsupported://fixture\"]", stabilityFeedOne)
	if n, b, e = a.persistSubscription("test", "Provider", "https://test.invalid/feed", jsonFeed, false); e != nil || n != 2 || b != 1 || a.d.Selected != before.Selected {
		t.Fatalf("JSON and active profile: n=%d b=%d %v", n, b, e)
	}
	full := `{"outbounds":[{"protocol":"freedom","settings":{}},{"protocol":"trojan","settings":{"servers":[]}},{"protocol":"blackhole","settings":{}}]}`
	if actual := splitSubscription(full); len(actual) != 1 || !strings.Contains(actual[0], "trojan") {
		t.Fatal(actual)
	}
}
