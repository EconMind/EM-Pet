package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"image"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/EconMind/EM-Pet/internal/petlink"
	"github.com/EconMind/EM-Pet/internal/updates"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.org/x/image/font"
	"golang.org/x/image/webp"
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

type answer struct {
	id  string
	err error
}
type pet struct {
	account accountState
	collection
	path                            string
	sprite, badge                   *ebiten.Image
	icons                           [5]*ebiten.Image
	inbox                           chan icon
	result                          chan answer
	song                            *audio.Player
	face                            font.Face
	paused                          bool
	dpi, faceScale                  float64
	homeX, homeY, flashUntil        int
	flash                           string
	hover, pass                     bool
	alpha                           *image.Alpha
	tick, hit, startX, startY, down int
	snow                            float64
	dragging, busy                  bool
	mode, input, notice             string
	slot                            int
}

func (p *pet) change(mode string) {
	if p.mode == "" && mode != "" {
		p.homeX, p.homeY = ebiten.WindowPosition()
	}
	p.mode = mode
	p.down = 0
	p.input = ""
	p.notice = ""
	p.dragging = false
	p.flashUntil = 0
	if mode == "edit" {
		p.input = p.Sites[p.slot]
	}
	w, h := p.dimensions()
	sw, sh := ebiten.Monitor().Size()
	small := p.side()
	x, y := p.homeX+(small-w)/2, p.homeY+(small-h)/2
	if mode == "" {
		x, y = p.homeX, p.homeY
	} else {
		x, y = fitPanel(x, y, w, h, sw, sh)
	}
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowPosition(x, y)
}
func (p *pet) feedback(s string) {
	p.hit = p.tick
	p.flash = s
	p.flashUntil = p.tick + 48
}
func (p *pet) toggle() {
	if p.Selected != globe {
		p.change("account")
		return
	}
	if p.song.IsPlaying() {
		p.song.Pause()
		p.paused = true
		p.feedback("Paused")
		return
	}
	if !p.paused {
		if p.song.Rewind() != nil {
			p.feedback("Audio unavailable")
			return
		}
	}
	p.paused = false
	p.song.Play()
	p.feedback("Playing")
}
func (p *pet) selectNext() {
	items := petlink.Items(p.Owned, p.Synced)
	c := p.collection
	c.Selected = items[(slices.Index(items, c.Selected)+1)%len(items)]
	if p.save(c) {
		p.song.Pause()
		p.paused = false
		p.change("")
		p.feedback("Switched")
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
			p.feedback("Shortcut saved")
		}
		return
	}
	if raw == "" {
		p.notice = "Enter your code first"
		return
	}
	if p.busy {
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
			p.feedback("Unlocked")
		}
	default:
	}
}
func just(k ebiten.Key) bool { return inpututil.IsKeyJustPressed(k) }
func (p *pet) inputBox(x, y int, left bool) {
	if p.busy {
		return
	}
	if left && actionAt(x, y, 156) >= 0 {
		button := actionAt(x, y, 156)
		if button == 0 {
			p.input = strings.TrimSpace(clipboard())
		} else if button == 1 {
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
	if r := []rune(p.input); len(r) > 500 {
		p.input = string(r[:500])
	}
}
func (p *pet) Update() error {
	p.tick++
	p.snow += .003
	if p.song.IsPlaying() {
		p.snow += .009
	}
	p.accountTick()
	p.accept()
	x, y := p.cursor()
	active := p.hitTest(x, y)
	if pass := !active && p.down == 0; pass != p.pass {
		p.pass = pass
		ebiten.SetWindowMousePassthrough(pass)
	}
	p.hover = active
	if active && p.mode == "" {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	} else {
		ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	}
	left := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	right := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	if just(ebiten.KeyEscape) && !p.busy {
		if p.mode == "account" {
			p.cancelLogin()
		}
		if p.mode == "" {
			return ebiten.Termination
		}
		p.change("")
		return nil
	}
	if p.mode == "account" {
		p.accountInput(x, y, left)
		return nil
	}
	if p.mode == "ring" {
		if (left || right) && active {
			if p.ring(x, y, right) {
				return ebiten.Termination
			}
		}
		return nil
	}
	if p.mode != "" {
		p.inputBox(x, y, left)
		return nil
	}
	if right && active {
		p.change("ring")
		return nil
	}
	if just(ebiten.KeySpace) {
		p.toggle()
	}
	if left && active {
		p.down = p.tick
		p.dragging = false
		p.startX = x
		p.startY = y
	}
	if p.down > 0 {
		dx, dy := x-p.startX, y-p.startY
		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			p.down = 0
			if !p.dragging && active && inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
				p.toggle()
			}
			p.dragging = false
		} else if p.dragging || dx*dx+dy*dy > 25 {
			p.dragging = true
			wx, wy := ebiten.WindowPosition()
			sw, sh := ebiten.Monitor().Size()
			side := p.side()
			ebiten.SetWindowPosition(max(40-side, min(sw-40, wx+dx)), max(32-side/2, min(sh-side/2-32, wy+dy)))
		} else if p.tick-p.down >= 15 {
			p.change("ring")
		}
	}
	return nil
}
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
	_, statErr := os.Stat(path)
	owned, err := load(path)
	must(err)
	ctx := audio.NewContext(44100)
	player, err := ctx.NewPlayer(track)
	must(err)
	defer player.Close()
	ebiten.SetWindowIcon([]image.Image{picture})
	side := sideFor(owned.Compact)
	ebiten.SetWindowSize(side, side)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(!owned.Unpinned)
	ebiten.SetWindowTitle("EM-Pet")
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetTPS(30)
	p := &pet{
		account:    accountState{welcome: os.IsNotExist(statErr)},
		collection: owned, path: path, dpi: 1, hit: -100,
		alpha: mask(picture), sprite: ebiten.NewImageFromImage(picture),
		badge: ebiten.NewImageFromImage(badge), song: player,
		inbox: make(chan icon, 10), result: make(chan answer, 1),
	}
	for i := range p.Sites {
		p.fetchIcon(i)
	}
	go updates.Watch(dir)
	defer p.endPoll()
	defer p.cancelLogin()
	must(ebiten.RunGameWithOptions(p, &ebiten.RunGameOptions{ScreenTransparent: true}))
}
