package main

import (
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOfflineCollection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "collection.json")
	c, err := load(path)
	if err != nil || c.Selected != emblem || c.Sites != [5]string{home, "https://scholar.google.com", "https://chatgpt.com"} {
		t.Fatal(c, err)
	}
	p := pet{path: path}
	c.Owned = []string{globe}
	c.Compact = true
	c.Unpinned = true
	c.Selected = globe
	c.Sites[4] = site("example.org/path")
	for _, selected := range []string{globe, emblem} {
		c.Selected = selected
		if !p.save(c) {
			t.Fatal(p.notice)
		}
		got, err := load(path)
		if err != nil || !reflect.DeepEqual(got, c) {
			t.Fatal(got, err)
		}
	}
}

func TestShortcut(t *testing.T) {
	if site("example.org/path") != "https://example.org/path" {
		t.Fatal("missing scheme")
	}
	for _, u := range []string{"", "file:///dir", "http://example.org", "https://user:password@example.org"} {
		if site(u) != "" {
			t.Fatal(u)
		}
	}
}

type redemptionTransport func(*http.Request) (*http.Response, error)

func (fn redemptionTransport) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestRedeem(t *testing.T) {
	prior := client.Transport
	defer func() { client.Transport = prior }()
	const code = "00000000-0000-0000-0000-000000000009"
	response := `"globe-2026"`
	client.Transport = redemptionTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.Method + " " + r.URL.String() {
		case "GET " + home + "/em-pet.json":
			body = `{"url":"https://project.example","key":"test-publishable"}`
		case "POST https://project.example/rest/v1/rpc/redeem_pet_code":
			payload, _ := io.ReadAll(r.Body)
			r.Body.Close()
			if string(payload) != `{"p_code":"`+code+`"}` || r.Header.Get("apikey") != "test-publishable" {
				t.Fatal("unexpected redemption request")
			}
			body = response
		default:
			t.Fatal("unexpected endpoint", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	if got, err := redeem(code); err != nil || got != globe {
		t.Fatal(got, err)
	}
	for _, bad := range []string{"null", `"unknown"`, ""} {
		response = bad
		if got, err := redeem(code); err == nil || got != "" {
			t.Fatal("unrecognized charm accepted")
		}
	}
}
