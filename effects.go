package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"math"
)

func (p *pet) drawGlobe(dst *ebiten.Image) {
	opt := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	scale := float64(size) / float64(p.sprite.Bounds().Dx())
	opt.GeoM.Scale(scale, scale)
	dst.DrawImage(p.sprite, opt)
	t := float64(p.tick) / 30
	for i := 0; i < 38; i++ {
		n := float64(i)
		x := 110 + 68*math.Sin(n*37.2) + 5*math.Sin(t+n)
		y := 6 + 122*math.Mod(n*.579+p.snow*(1+.4*math.Cos(n)), 1)
		if math.Hypot(x-110, y-80) < 74 {
			vector.FillCircle(dst, float32(x), float32(y), float32(.7+.42*math.Cos(n)), color.NRGBA{255, 252, 231, 189}, true)
		}
	}
	if p.song.IsPlaying() {
		t *= 2.8
	}
	for i, l := range lamps {
		x, y := l[0]*size/100, l[1]*size/100
		a := .5 + .5*math.Sin(t*2+float64(i)*1.6)
		if i == 0 {
			vector.FillCircle(dst, x, y, 10, color.NRGBA{255, 175, 53, uint8(110 * a)}, true)
			if p.song.IsPlaying() {
				r := float32(5 + 12*a)
				c := color.NRGBA{255, 249, 212, uint8(245 * a)}
				vector.StrokeLine(dst, x-r, y, x+r, y, 1.4, c, true)
				vector.StrokeLine(dst, x, y-r, x, y+r, 1.4, c, true)
			}
		}
		vector.FillCircle(dst, x, y, 5, color.NRGBA{255, 193, 45, uint8(95 * a)}, true)
		vector.FillCircle(dst, x, y, 2, color.NRGBA{255, 249, 191, uint8(245 * a)}, true)
	}

	if p.song.IsPlaying() {
		for i := 0; i < 20; i++ {
			progress := math.Mod(float64(p.tick-p.hit)/40+float64(i%4)*.07, 1)
			r := float32(12 + progress*95)
			angle := float64(i) * 2.4
			x, y := 110+r*float32(math.Cos(angle)), 81+r*.8*float32(math.Sin(angle))
			a := color.NRGBA{255, 221, 129, uint8((1 - progress) * 255)}
			vector.StrokeLine(dst, x-3, y, x+3, y, 1.5, a, true)
			vector.StrokeLine(dst, x, y-4, x, y+4, 1.5, a, true)
		}
	}
}
