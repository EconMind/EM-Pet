package main

import (
	"bytes"
	"math"
	"testing"

	"golang.org/x/image/webp"
)

func TestRingTargets(t *testing.T) {
	for i := 0; i < 5; i++ {
		x, y := center(i)
		if shortcutAt(x, y) != i || x+23 >= panelW || y-23 < 0 || y+23 >= 240 {
			t.Fatalf("clipped shortcut %d", i)
		}
		for j := 0; j < i; j++ {
			a, b := center(j)
			if math.Hypot(float64(x-a), float64(y-b)) < 46 {
				t.Fatal("overlap")
			}
		}
	}
	for _, top := range []int{156, 266, 309} {
		for i := 0; i < 3; i++ {
			if actionAt(64+108*i, top+18, top) != i || actionAt(117+108*i, top+18, top) != -1 {
				t.Fatal("button gap")
			}
		}
	}
}
func TestPopupFitsScreen(t *testing.T) {
	for _, x := range []int{-180, 500, 1250} {
		for _, y := range []int{-80, 350, 760} {
			u, v := fitPanel(x, y, panelW, ringH, 1280, 800)
			if u < 0 || v < 30 || u+panelW > 1280 || v+ringH > 736 {
				t.Fatal("popup off screen")
			}
		}
	}
}
func TestTransparentCorners(t *testing.T) {
	img, err := webp.Decode(bytes.NewReader(art))
	if err != nil {
		t.Fatal(err)
	}
	p := pet{alpha: mask(img)}
	for _, id := range []string{emblem, globe} {
		p.Selected = id
		for _, compact := range []bool{true, false} {
			p.Compact = compact
			w := p.side()
			if !p.hitTest(w/2, w/2) || p.hitTest(2, 2) || p.hitTest(w-2, w-2) || p.hitTest(-1, 0) {
				t.Fatal("silhouette", id, w)
			}
		}
	}
}
