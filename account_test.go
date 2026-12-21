package main

import (
	"encoding/json"
	"github.com/EconMind/EM-Pet/internal/petlink"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAccountControlAndRing(t *testing.T) {
	for x := 0; x < panelW; x++ {
		for y := 0; y < ringH; y++ {
			if accountAt(x, y) && (shortcutAt(x, y) >= 0 || actionAt(x, y, 266) >= 0 || actionAt(x, y, 309) >= 0) {
				t.Fatal("account overlaps a shortcut")
			}
		}
	}
	if !accountAt(122, 221) || accountAt(47, 220) || accountAt(100, 237) {
		t.Fatal("account bounds")
	}
}

func TestExistingCollectionRemainsOffline(t *testing.T) {
	file := filepath.Join(t.TempDir(), "collection.json")
	old := []byte(`{"Compact":true,"Unpinned":true,"Sites":["https://econmind.group","https://example.com"],"Owned":["globe-2026"],"Selected":"globe-2026"}`)
	if err := os.WriteFile(file, old, 0600); err != nil {
		t.Fatal(err)
	}
	original, err := load(file)
	if err != nil || original.LinkID != "" || len(original.Owned) != 1 {
		t.Fatal("migration")
	}
	p := pet{collection: original, path: file}
	key := "1798164600." + strings.Repeat("b", 64)
	p.account.key = key
	if !p.applyLink(petlink.Event{ID: petlink.Digest(key), Result: petlink.Result{Status: "connected", Charms: []string{globe}}}, true) {
		t.Fatal("could not save")
	}
	b, err := os.ReadFile(file)
	if err != nil || !json.Valid(b) || strings.Contains(string(b), key) {
		t.Fatal("unexpected collection data")
	}
	if !p.applyLink(petlink.Event{Result: petlink.Result{Status: "disconnected"}}, false) {
		t.Fatal("sign out")
	}
	c, err := load(file)
	if err != nil || c.LinkID != "" || len(c.Synced) > 0 || c.Selected != globe || !c.Compact || !c.Unpinned || c.Sites != original.Sites || len(c.Owned) != 1 {
		t.Fatal("manual collection changed")
	}
}
