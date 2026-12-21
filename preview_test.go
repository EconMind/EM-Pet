package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/webp"
)

// Opt-in render of the actual desktop components. No network, audio or profile access.
type preview struct {
	done bool
	path string
	err  error
}

func (v *preview) Layout(int, int) (int, int) { return 4, 4 }
func (v *preview) Update() error {
	if v.done {
		return ebiten.Termination
	}
	return nil
}
func (v *preview) Draw(_ *ebiten.Image) {
	if v.done {
		return
	}
	v.done = true
	pic, e := webp.Decode(bytes.NewReader(art))
	must(e)
	crest, e := png.Decode(bytes.NewReader(logo))
	must(e)
	must(json.Unmarshal(lights, &lamps))
	p := pet{sprite: ebiten.NewImageFromImage(pic), badge: ebiten.NewImageFromImage(crest), dpi: 1.5, tick: 50, hit: 44, flashUntil: 78, flash: "Playing"}
	p.Selected = globe
	p.Sites = [5]string{home, "https://scholar.google.com", "https://chatgpt.com"}
	p.icons[0] = p.badge
	sheet := ebiten.NewImage(900, 592)
	sheet.Fill(panel)
	for i, mode := range []string{"", "ring", "redeem"} {
		p.mode = mode
		if i > 0 {
			p.flashUntil = 0
		}
		w, h := p.dimensions()
		dst := ebiten.NewImage(w*3/2, h*3/2)
		p.Draw(dst)
		o := &ebiten.DrawImageOptions{}
		o.GeoM.Translate([]float64{20, 364, 20}[i], []float64{20, 26, 352}[i])
		if i == 2 {
			o.GeoM.Reset()
			o.GeoM.Scale(.63, .63)
			o.GeoM.Translate(24, 378)
		}
		sheet.DrawImage(dst, o)
	}
	dst := image.NewRGBA(sheet.Bounds())
	sheet.ReadPixels(dst.Pix)
	f, e := os.OpenFile(v.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		v.err = e
		return
	}
	defer f.Close()
	v.err = png.Encode(f, dst)
}
func TestPreview(t *testing.T) {
	path := os.Getenv("EM_PET_PREVIEW")
	if path == "" {
		t.Skip("set EM_PET_PREVIEW to render PNG")
	}
	v := &preview{path: path}
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowSize(4, 4)
	if err := ebiten.RunGameWithOptions(v, &ebiten.RunGameOptions{ScreenTransparent: true, InitUnfocused: true}); err != nil {
		t.Fatal(err)
	}
	if v.err != nil {
		t.Fatal(v.err)
	}
}
