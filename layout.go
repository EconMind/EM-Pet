package main

import (
	"image"
	"image/draw"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const panelW = 344
const ringH = 360
const inputH = 210

func sideFor(compact bool) int {
	if compact {
		return 144
	}
	return size
}
func (p *pet) side() int { return sideFor(p.Compact) }
func (p *pet) dimensions() (int, int) {
	switch p.mode {
	case "":
		return p.side(), p.side()
	case "ring":
		return panelW, ringH
	default:
		return panelW, inputH
	}
}
func fitPanel(x, y, w, h, sw, sh int) (int, int) {
	return max(0, min(x, sw-w)), max(0, min(max(30, y), sh-64-h))
}
func center(i int) (int, int) {
	a := float64(i-2) * .455
	return 137 + int(158*math.Cos(a)), 121 + int(116*math.Sin(a))
}
func shortcutAt(x, y int) int {
	for i := 0; i < 5; i++ {
		cx, cy := center(i)
		if (cx-x)*(cx-x)+(cy-y)*(cy-y) <= 22*22 {
			return i
		}
	}
	return -1
}
func actionAt(x, y, top int) int {
	if y < top || y >= top+36 {
		return -1
	}
	for i := 0; i < 3; i++ {
		if x >= 14+i*108 && x < 114+i*108 {
			return i
		}
	}
	return -1
}
func mask(img image.Image) *image.Alpha {
	a := image.NewAlpha(img.Bounds())
	draw.Draw(a, a.Bounds(), img, img.Bounds().Min, draw.Src)
	return a
}
func (p *pet) hitTest(x, y int) bool {
	w, h := p.dimensions()
	if x < 0 || x >= w || y < 0 || y >= h {
		return false
	}
	if p.mode != "" {
		return true
	}
	if p.Selected != globe {
		dx, dy := x-w/2, y-h/2
		return dx*dx+dy*dy <= w*w/9
	}
	// Keep glass draggable, but let clicks through around the silhouette.
	u, v := float64(x)/float64(w), float64(y)/float64(h)
	if math.Hypot(u-.49, v-.41) < .30 {
		return true
	}
	r := p.alpha.Bounds()
	return p.alpha.AlphaAt(int((u-.09)*float64(r.Dx())/.82), int((v-.055)*float64(r.Dy())/.82)).A > 28
}
func accountAt(x, y int) bool { return x >= 48 && x < 196 && y >= 205 && y < 237 }
func (p *pet) ring(x, y int, right bool) bool {
	if i := shortcutAt(x, y); i >= 0 {
		if right || p.Sites[i] == "" {
			p.slot = i
			p.change("edit")
		} else {
			openWebsite(p.Sites[i])
			p.change("")
		}
		return false
	}
	if right {
		return false
	}
	if accountAt(x, y) {
		p.change("account")
		return false
	}
	switch actionAt(x, y, 266) {
	case 0:
		p.change("redeem")
		return false
	case 1:
		if len(p.Owned)+len(p.Synced) == 0 {
			p.feedback("Sign in or redeem a charm first")
		} else {
			p.selectNext()
		}
		return false
	case 2:
		p.change("")
		return false
	}
	switch actionAt(x, y, 309) {
	case 0:
		c := p.collection
		c.Compact = !c.Compact
		old := p.side()
		if p.save(c) {
			p.homeX += (old - p.side()) / 2
			p.homeY += (old - p.side()) / 2
			p.change("")
		}
	case 1:
		c := p.collection
		c.Unpinned = !c.Unpinned
		if p.save(c) {
			ebiten.SetWindowFloating(!c.Unpinned)
			p.change("")
			if c.Unpinned {
				p.feedback("Unpinned")
			} else {
				p.feedback("Pinned")
			}
		}
	case 2:
		return true
	default:
		p.change("")
	}
	return false
}
func (p *pet) Layout(w, h int) (int, int) {
	p.dpi = min(2., max(1., ebiten.Monitor().DeviceScaleFactor()))
	return int(math.Round(float64(w) * p.dpi)), int(math.Round(float64(h) * p.dpi))
}
func (p *pet) cursor() (int, int) {
	x, y := ebiten.CursorPosition()
	return int(math.Floor(float64(x) / p.dpi)), int(math.Floor(float64(y) / p.dpi))
}
