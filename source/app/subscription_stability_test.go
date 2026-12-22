package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const stabilityStandalone = "trojan://manual@manual.example:443?security=tls"
const stabilityFeedOne = "trojan://first@first.example:443?security=tls"
const stabilityFeedTwo = "trojan://second@second.example:443?security=tls"

func TestUnknownSubscriptionCannotRefreshOrDeleteStandalone(t *testing.T) {
	a := App{dir: t.TempDir(), key: "synthetic"}
	a.importText(stabilityStandalone, "")
	selected := a.d.Selected
	for _, test := range []struct{ action, body string }{
		{"subdelete", "{}"},
		{"subdelete", `{"id":"unknown"}`},
		{"subrefresh", `{"id":"unknown","url":"https://unused.invalid/feed"}`},
	} {
		r := httptest.NewRequest("POST", "http://127.0.0.1:123/api/"+test.action, strings.NewReader(test.body))
		r.Header.Set("X-RealVPNX", "synthetic")
		w := httptest.NewRecorder()
		a.api(w, r)
		if w.Code != 400 || !strings.Contains(w.Body.String(), "Subscription not found") {
			t.Fatalf("%s: %d %q", test.action, w.Code, w.Body.String())
		}
	}
	if len(a.d.Profiles) != 1 || a.d.Profiles[0].Source != stabilityStandalone || a.d.Selected != selected || len(a.d.Subs) != 0 {
		t.Fatal("unknown subscription changed unrelated profiles")
	}
}

func TestSubscriptionChangesRollBackOnSaveFailure(t *testing.T) {
	a := App{dir: t.TempDir()}
	if n, _, err := a.persistSubscription("one", "Test feed", "https://unused.invalid/feed", stabilityFeedOne, true); n != 1 || err != nil {
		t.Fatalf("add fixture: %d %v", n, err)
	}
	a.importText(stabilityStandalone, "")
	a.d.Profiles[0].Favorite = true
	original := a.d
	a.dir = filepath.Join(a.dir, "nonexistent")
	for _, change := range []func() error{
		func() error {
			_, _, err := a.persistSubscription("one", "Test feed", "https://unused.invalid/feed", stabilityFeedTwo, false)
			return err
		},
		func() error {
			_, _, err := a.persistSubscription("two", "Second feed", "https://unused.invalid/second", stabilityFeedTwo, true)
			return err
		},
		func() error { return a.deleteSubscription("one") },
	} {
		if err := change(); !os.IsNotExist(err) || !reflect.DeepEqual(a.d, original) || a.d.Subs[0].ID != "one" || a.d.Profiles[0].Source != stabilityFeedOne {
			t.Fatalf("save failure did not preserve state: %v", err)
		}
	}
}

func TestStateSubscriptionCountsAndSafeDelete(t *testing.T) {
	a := App{dir: t.TempDir()}
	a.importText(stabilityStandalone, "")
	selected := a.d.Selected
	for _, item := range []struct{ id, feed string }{
		{"one", stabilityFeedOne + "\n" + stabilityFeedTwo},
		{"two", stabilityFeedTwo},
	} {
		if _, _, err := a.persistSubscription(item.id, item.id, "https://unused.invalid/feed", item.feed, true); err != nil {
			t.Fatal(err)
		}
	}
	subs := a.state()["subs"].([]M)
	if len(subs) != 2 || subs[0]["count"] != 2 || subs[1]["count"] != 1 {
		t.Fatal(subs)
	}
	if err := a.deleteSubscription("one"); err != nil {
		t.Fatal(err)
	}
	if len(a.d.Profiles) != 2 || a.d.Selected != selected || a.d.Profiles[1].SubID != "two" {
		t.Fatal("delete did not preserve unrelated profiles")
	}
}
