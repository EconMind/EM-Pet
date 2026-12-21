package main

import (
	"image/color"
	"math"
	"net/url"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
)

var (
	navy   = color.RGBA{13, 27, 39, 255}
	panel  = color.RGBA{26, 48, 60, 255}
	accent = color.RGBA{255, 216, 152, 255}
	cream  = color.RGBA{250, 244, 227, 255}
	muted  = color.RGBA{175, 202, 202, 255}
)

type ui struct {
	dst  *ebiten.Image
	d    float64
	font font.Face
}

func (c ui) image(img *ebiten.Image, x, y, w float64) {
	opt := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	scale := w * c.d / float64(img.Bounds().Dx())
	opt.GeoM.Scale(scale, scale)
	opt.GeoM.Translate((x-w/2)*c.d, (y-w/2)*c.d)
	c.dst.DrawImage(img, opt)
}
func (c ui) dot(x, y, r float64, col color.Color) {
	vector.FillCircle(c.dst, float32(c.d*x), float32(c.d*y), float32(c.d*r), col, true)
}
func (c ui) line(x, y, u, v, w float64, col color.Color) {
	vector.StrokeLine(c.dst, float32(x*c.d), float32(y*c.d), float32(u*c.d), float32(v*c.d), float32(w*c.d), col, true)
}
func (c ui) box(x, y, w, h, r float64, col color.Color) {
	for _, a := range []float64{x + r, x + w - r} {
		for _, b := range []float64{y + r, y + h - r} {
			c.dot(a, b, r, col)
		}
	}
	rect := func(x, y, w, h float64) {
		vector.FillRect(c.dst, float32(x*c.d), float32(y*c.d), float32(w*c.d), float32(h*c.d), col, false)
	}
	rect(x+r, y, w-2*r, h)
	rect(x, y+r, w, h-2*r)
}
func (c ui) width(s string) float64 { return float64(font.MeasureString(c.font, s).Ceil()) / c.d }
func (c ui) label(s string, x, y float64, col color.Color) {
	text.Draw(c.dst, s, c.font, int(math.Round((x-c.width(s)/2)*c.d)), int(math.Round(y*c.d)), col)
}
func (c ui) pill(msg string, x, y float64) {
	w := c.width(msg) + 26
	c.box(x-w/2, y-14, w, 28, 14, navy)
	c.label(msg, x, y+5, accent)
}
func (c ui) row(x, y, top, highlight int, names [3]string) {
	over := actionAt(x, y, top)
	for i, n := range names {
		bg, fg := panel, cream
		if i == highlight {
			bg, fg = accent, navy
		}
		if i == over {
			bg, fg = cream, navy
		}
		a, b := float64(14+108*i), float64(top)
		c.box(a, b, 100, 36, 11, bg)
		c.label(n, a+50, b+23, fg)
	}
}
func (p *pet) drawForm(c ui, x, y int) {
	if p.mode == "account" {
		p.drawAccount(c, x, y)
		return
	}
	title, hint, action := "Redeem a charm", "Copy the code from your medal wall.", "Redeem"
	if p.mode == "edit" {
		title, hint, action = "Edit shortcut", "Enter a website or clear it to remove.", "Save"
	}
	c.image(p.badge, 34, 32, 31)
	c.label(title, 172, 37, cream)
	c.box(16, 66, 312, 44, 10, panel)
	s := []rune(p.input)
	for len(s) > 0 && c.width(string(s)) > 280 {
		s = s[1:]
	}
	visible := string(s)
	c.label(visible, 30+c.width(visible)/2, 93, cream)
	if !p.busy && p.tick%30 < 19 {
		v := 31 + c.width(visible)
		c.line(v, 78, v, 98, 1.5, accent)
	}
	if p.notice != "" {
		hint = p.notice
	}
	if p.busy {
		action = "Checking…"
	}
	c.label(hint, 172, 136, muted)
	c.row(x, y, 156, 1, [3]string{"Paste", action, "Back"})
}
func (p *pet) drawRing(c ui, x, y int) {
	over := shortcutAt(x, y)
	hint := "Right-click a shortcut to edit"
	for i, u := range p.Sites {
		ix, iy := center(i)
		a, b := float64(ix), float64(iy)
		border, r := panel, 21.
		if i == over {
			border, r = accent, 23
			hint = "Add a website"
			if link, err := url.Parse(u); err == nil && link.Hostname() != "" {
				hint = link.Hostname()
				if c.width(hint) > 300 {
					hint = "Open website"
				}
			}
		}
		c.dot(a, b, r, border)
		c.dot(a, b, r-2, navy)
		if p.icons[i] != nil {
			c.image(p.icons[i], a, b, 27)
		} else if u == "" {
			c.line(a-6, b, a+6, b, 2, muted)
			c.line(a, b-6, a, b+6, 2, muted)
		} else {
			first := "·"
			if name := []rune(strings.TrimPrefix(u, "https://")); len(name) > 0 {
				first = strings.ToUpper(string(name[0]))
			}
			c.label(first, a, b+5, accent)
		}
	}
	if p.tick < p.flashUntil {
		hint = p.flash
	}
	bg, fg := panel, accent
	if accountAt(x, y) {
		bg, fg = cream, navy
	}
	c.box(48, 205, 148, 32, 11, bg)
	caption := "Sign in / offline"
	if p.LinkID != "" {
		caption = "Account"
	}
	c.label(caption, 122, 226, fg)
	c.label(hint, 172, 253, muted)
	c.row(x, y, 266, 0, [3]string{"Redeem", "Switch", "Done"})
	scale, pin := "Compact", "Unpin"
	if p.Compact {
		scale = "Full size"
	}
	if p.Unpinned {
		pin = "Pin on top"
	}
	c.row(x, y, 309, -1, [3]string{scale, pin, "Quit"})
}
func (p *pet) Draw(dst *ebiten.Image) {
	if p.faceScale != p.dpi {
		if p.face != nil {
			p.face.Close()
		}
		ft, err := opentype.Parse(gomedium.TTF)
		must(err)
		p.face, err = opentype.NewFace(ft, &opentype.FaceOptions{Size: 14, DPI: 72 * p.dpi, Hinting: font.HintingFull})
		must(err)
		p.faceScale = p.dpi
	}
	c := ui{dst, p.dpi, p.face}
	mx, my := p.cursor()
	side := float64(p.side())
	x, y, w := side/2, side*.465, side*.82
	if p.mode != "" {
		width, height := p.dimensions()
		c.box(1, 1, float64(width-2), float64(height-2), 23, panel)
		c.box(3, 3, float64(width-6), float64(height-6), 21, navy)
		if p.mode != "ring" {
			p.drawForm(c, mx, my)
			return
		}
		x, y, w = 122, 114, 178
	} else if p.down > 0 {
		w *= .93
	} else if p.hover {
		w *= 1.035
	}
	elapsed := float64(p.tick-p.hit) / 30
	if elapsed < 1.1 && p.mode == "" {
		w *= 1 + .18*math.Sin(15*elapsed)*math.Exp(-3*elapsed)
	}
	if p.Selected == globe {
		p.drawGlobe(c, x, y, w, elapsed)
	} else {
		c.image(p.badge, x, y+3*math.Sin(float64(p.tick)/20), w*.76)
	}
	if p.mode == "ring" {
		p.drawRing(c, mx, my)
		return
	}
	if p.down > 0 && !p.dragging {
		progress := min(1., float64(p.tick-p.down+1)/15)
		c.box(x-42, side-10, 84, 6, 3, panel)
		c.box(x-42, side-10, max(6., 84*progress), 6, 3, accent)
	} else if p.tick < p.flashUntil {
		c.pill(p.flash, x, side-15)
	} else if p.hover && !p.dragging {
		msg := "Hold for menu"
		if p.Selected != globe {
			msg = "Tap for account"
		} else if p.song != nil && p.song.IsPlaying() {
			msg = "Pause"
		}
		c.pill(msg, x, side-15)
	}
}

func (p *pet) drawGlobe(c ui, x, y, w, elapsed float64) {
	t := float64(p.tick) / 30
	playing := p.song != nil && p.song.IsPlaying()
	if playing {
		w *= 1 + .016*math.Sin(6*t)
	}
	c.image(p.sprite, x, y, w)
	unit := w / 224
	for j := 0; j < 38; j++ {
		n := float64(j)
		dx := 68*math.Sin(n*37.2) + 6*math.Sin(t+n)
		dy := -74 + 144*math.Mod(n*.579+p.snow*(1+.4*math.Cos(n)), 1)
		if dx*dx+dy*dy < 72*72 {
			c.dot(x+unit*(dx-2), y+unit*(dy-32), unit*(1+.46*math.Cos(n)), color.NRGBA{255, 252, 231, 185})
		}
	}
	if playing {
		t *= 2.8
	}
	for i, l := range lamps {
		a, b := x+w*(float64(l[0])/100-.5), y+w*(float64(l[1])/100-.5)
		pulse := .5 + .5*math.Sin(t*2+float64(i)*1.6)
		r := unit * (4 + 3*pulse)
		if playing {
			r *= 1.45
		}
		if i == 0 {
			r *= 1.6
			c.line(a-r, b, a+r, b, unit*1.2, cream)
			c.line(a, b-r, a, b+r, unit*1.2, cream)
		}
		c.dot(a, b, r, color.NRGBA{255, 164, 46, uint8(76 * pulse)})
		c.dot(a, b, unit*(1.5+pulse), color.NRGBA{255, 248, 194, uint8(82 + 170*pulse)})
	}
	if elapsed < 1 && p.mode == "" {
		for i := 0; i < 16; i++ {
			angle := float64(i)*2.4 + elapsed*.35
			dist := unit * (52 + (1-math.Pow(1-elapsed, 3))*(40+float64(i%4)*4))
			a, b := x+dist*math.Cos(angle), y-14*unit+.92*dist*math.Sin(angle)
			col := color.NRGBA{255, 222, 142, uint8(255 * (1 - elapsed))}
			r := unit * (4 - 3*elapsed)
			c.line(a-r*.75, b, a+r*.75, b, unit, col)
			c.line(a, b-r, a, b+r, unit, col)
		}
	}
	if playing {
		for i := 0; i < 5; i++ {
			a := x + w*.39 + float64(i-2)*4*unit
			r := unit * (3 + 5*(1+math.Sin(t*3+float64(i))))
			c.line(a, y+unit*(58-r), a, y+unit*(58+r), unit*2.5, accent)
		}
	}
}
