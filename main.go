package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"github.com/EconMind/EM-Pet/internal/updates"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/webp"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const size = 224

//go:embed assets/music-box.webp
var art []byte

//go:embed assets/econmind-badge-192.png
var logo []byte

//go:embed assets/snow-globe.mp3
var tune []byte

//go:embed assets/globe-lights.json
var lights []byte
var lamps [][2]float32
var ink = color.RGBA{10, 29, 48, 255}
var gold = color.RGBA{253, 215, 145, 255}

type answer struct {
	id  string
	err error
}
type pet struct {
	collection
	path                            string
	sprite, badge, layer            *ebiten.Image
	icons                           [5]*ebiten.Image
	inbox                           chan icon
	result                          chan answer
	song                            *audio.Player
	face                            font.Face
	tick, hit, startX, startY, down int
	snow                            float64
	dragging, busy                  bool
	mode, input, notice             string
	slot                            int
}

func (p *pet) change(mode string) {
	p.mode = mode
	p.down = 0
	p.input = ""
	p.notice = ""
	if mode == "" {
		ebiten.SetWindowSize(size, size)
	} else {
		ebiten.SetWindowSize(312, 282)
	}
	if mode == "edit" {
		p.input = p.Sites[p.slot]
	}
}
func (p *pet) toggle() {
	if p.Selected != globe {
		p.change("redeem")
		return
	}
	if p.song.IsPlaying() {
		p.song.Pause()
		return
	}
	if p.song.Rewind() == nil {
		p.hit = p.tick
		p.song.Play()
	}
}
func (p *pet) selectNext() {
	items := append([]string{emblem}, p.Owned...)
	c := p.collection
	c.Selected = items[(slices.Index(items, c.Selected)+1)%len(items)]
	if p.save(c) {
		p.song.Pause()
		p.change("")
	}
}
func (p *pet) submit() {
	raw := strings.TrimSpace(p.input)
	if p.mode == "edit" {
		c := p.collection
		c.Sites[p.slot] = site(raw)
		if raw != "" && c.Sites[p.slot] == "" {
			p.notice = "Enter an HTTPS address"
			return
		}
		if p.save(c) {
			p.fetchIcon(p.slot)
			p.change("ring")
		}
		return
	}
	if raw == "" || p.busy {
		return
	}
	p.busy = true
	p.notice = "Checking your code…"
	go func() { id, e := redeem(raw); p.result <- answer{id, e} }()
}
func (p *pet) accept() {
	select {
	case icon := <-p.inbox:
		if p.Sites[icon.slot] == icon.url {
			p.icons[icon.slot] = ebiten.NewImageFromImage(icon.img)
		}
	case a := <-p.result:
		p.busy = false
		if a.err != nil {
			p.notice = a.err.Error()
			return
		}
		c := p.collection
		if !slices.Contains(c.Owned, a.id) {
			c.Owned = append(c.Owned, a.id)
		}
		c.Selected = a.id
		if p.save(c) {
			p.change("")
			if !p.song.IsPlaying() {
				p.toggle()
			}
		}
	default:
	}
}
func center(i int) (int, int) {
	angle := float64(i-2) * .48
	return 135 + int(143*math.Cos(angle)), 126 + int(131*math.Sin(angle))
}
func (p *pet) ring(x, y int, right bool) {
	for i, u := range p.Sites {
		cx, cy := center(i)
		if math.Hypot(float64(x-cx), float64(y-cy)) <= 23 {
			if right || u == "" {
				p.slot = i
				p.change("edit")
			} else {
				openWebsite(u)
				p.change("")
			}
			return
		}
	}
	if y > 237 && x < 106 {
		p.change("redeem")
		return
	}
	if y > 237 && x < 211 {
		p.selectNext()
		return
	}
	p.change("")
}
func just(k ebiten.Key) bool { return inpututil.IsKeyJustPressed(k) }
func (p *pet) inputBox(x, y int, left bool) {
	if p.busy {
		return
	}
	if left && y >= 192 {
		if x < 105 {
			p.input = clipboard()
		} else if x < 207 {
			p.submit()
			return
		} else {
			p.change("ring")
			return
		}
	} else if just(ebiten.KeyEnter) {
		p.submit()
		return
	} else if ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) {
		if just(ebiten.KeyV) {
			p.input = clipboard()
		}
		if just(ebiten.KeyA) {
			p.input = ""
		}
	} else {
		p.input += string(ebiten.AppendInputChars(nil))
		if n := inpututil.KeyPressDuration(ebiten.KeyBackspace); (n == 1 || n > 12) && p.input != "" {
			_, sz := utf8.DecodeLastRuneInString(p.input)
			p.input = p.input[:len(p.input)-sz]
		}
	}
	if len(p.input) > 500 {
		p.input = p.input[:500]
	}
}
func (p *pet) Update() error {
	p.tick++
	p.snow += .003
	if p.song.IsPlaying() {
		p.snow += .009
	}
	p.accept()
	x, y := ebiten.CursorPosition()
	left := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	right := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	if just(ebiten.KeyEscape) {
		if p.mode == "" {
			return ebiten.Termination
		}
		p.change("")
		return nil
	}
	if p.mode == "ring" {
		if left || right {
			p.ring(x, y, right)
		}
		return nil
	}
	if p.mode != "" {
		p.inputBox(x, y, left)
		return nil
	}
	if right {
		p.change("ring")
		return nil
	}
	if just(ebiten.KeySpace) {
		p.toggle()
	}
	if left {
		if x > size-27 && y < 27 {
			return ebiten.Termination
		}
		p.down = p.tick
		p.dragging = false
		p.startX = x
		p.startY = y
	}
	if p.down > 0 {
		dx, dy := x-p.startX, y-p.startY
		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			p.down = 0
			if !p.dragging && inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
				p.toggle()
			}
		} else if p.dragging || dx*dx+dy*dy > 25 {
			p.dragging = true
			wx, wy := ebiten.WindowPosition()
			ebiten.SetWindowPosition(wx+dx, wy+dy)
		} else if p.tick-p.down >= 15 {
			p.change("ring")
		}
	}
	return nil
}
func drawAt(dst, img *ebiten.Image, x, y, width float64) {
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	s := width / float64(img.Bounds().Dx())
	o.GeoM.Scale(s, s)
	o.GeoM.Translate(x-width/2, y-width/2)
	dst.DrawImage(img, o)
}
func (p *pet) Draw(dst *ebiten.Image) {
	label := func(s string, x, y int) { text.Draw(dst, s, p.face, x, y, gold) }
	if p.mode == "redeem" || p.mode == "edit" {
		vector.FillRect(dst, 4, 42, 304, 197, ink, false)
		title := "Paste your medal wall code"
		if p.mode == "edit" {
			title = "Website URL · empty to remove"
		}
		label(title, 22, 78)
		vector.FillRect(dst, 18, 95, 276, 40, color.RGBA{36, 62, 86, 255}, false)
		s := []rune(p.input)
		for len(s) > 0 && font.MeasureString(p.face, string(s)).Ceil() > 251 {
			s = s[1:]
		}
		label(string(s)+"|", 26, 120)
		label(p.notice, 22, 166)
		label("Paste", 29, 218)
		label("Save", 135, 218)
		label("Back", 243, 218)
		return
	}
	if p.Selected == globe {
		p.layer.Clear()
		p.drawGlobe(p.layer)
		scale := 1.
		if p.song.IsPlaying() {
			t := float64(p.tick-p.hit) / 30
			scale += .065*math.Sin(13*t)*math.Exp(-2*t) + .014*math.Sin(5.5*t)
		}
		drawAt(dst, p.layer, 112, 112, size*scale)
	} else {
		drawAt(dst, p.badge, 110, 103+3*math.Sin(float64(p.tick)/20), 162)
		vector.FillRect(dst, 33, 186, 156, 28, ink, false)
		label("Hold for shortcuts", 47, 206)
	}
	if p.mode == "ring" {
		for i, u := range p.Sites {
			x, y := center(i)
			vector.FillCircle(dst, float32(x), float32(y), 22, gold, true)
			vector.FillCircle(dst, float32(x), float32(y), 20, ink, true)
			if p.icons[i] != nil {
				drawAt(dst, p.icons[i], float64(x), float64(y), 30)
			} else if u == "" {
				label("+", x-4, y+5)
			} else {
				label(strings.ToUpper(strings.TrimPrefix(u, "https://")[:1]), x-5, y+5)
			}
		}
		vector.FillRect(dst, 2, 218, 308, 62, ink, false)
		label("Right-click an icon to edit its site", 34, 238)
		label("Redeem", 20, 267)
		label("Switch", 132, 267)
		label("Close", 242, 267)
	} else if x, y := ebiten.CursorPosition(); x >= 0 && x < size && y >= 0 && y < size {
		vector.FillCircle(dst, 211, 13, 12, ink, true)
		label("×", 206, 18)
	}
}
func (p *pet) Layout(w, h int) (int, int) { return w, h }
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func main() {
	picture, err := webp.Decode(bytes.NewReader(art))
	must(err)
	badge, _, err := image.Decode(bytes.NewReader(logo))
	must(err)
	track, err := mp3.DecodeWithSampleRate(44100, bytes.NewReader(tune))
	must(err)
	must(json.Unmarshal(lights, &lamps))
	if len(os.Args) > 1 && os.Args[1] == "--check" {
		if len(lamps) < 2 || picture.Bounds().Dx() != 640 || track.Length() < 44100*4*20 {
			os.Exit(2)
		}
		return
	}
	dir, err := os.UserConfigDir()
	must(err)
	dir = filepath.Join(dir, "EM-Pet")
	must(os.MkdirAll(dir, 0700))
	if updates.Launch(dir) {
		return
	}
	path := filepath.Join(dir, "collection.json")
	owned, err := load(path)
	must(err)
	ft, err := opentype.Parse(goregular.TTF)
	must(err)
	face, err := opentype.NewFace(ft, &opentype.FaceOptions{Size: 15, DPI: 72})
	must(err)
	ctx := audio.NewContext(44100)
	player, err := ctx.NewPlayer(track)
	must(err)
	defer player.Close()
	ebiten.SetWindowIcon([]image.Image{picture})
	ebiten.SetWindowSize(size, size)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetWindowTitle("EM-Pet")
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetTPS(30)
	p := &pet{collection: owned, path: path, face: face, sprite: ebiten.NewImageFromImage(picture), badge: ebiten.NewImageFromImage(badge), layer: ebiten.NewImage(size, size), song: player, inbox: make(chan icon, 10), result: make(chan answer, 1)}
	for i := range p.Sites {
		p.fetchIcon(i)
	}
	go updates.Watch(dir)
	must(ebiten.RunGameWithOptions(p, &ebiten.RunGameOptions{ScreenTransparent: true}))
}
