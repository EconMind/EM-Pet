package main

import (
	"path/filepath"
	"reflect"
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
