package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/EconMind/EM-Pet/internal/updates"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const home = "https://econmind.group"
const globe = "globe-2026"
const emblem = "EconMind"

type collection struct {
	Compact, Unpinned bool
	Sites             [5]string
	Selected          string
	Owned             []string
	Synced            []string `json:",omitempty"`
	LinkID            string   `json:",omitempty"`
	SyncPaused        bool     `json:",omitempty"`
}

func load(path string) (collection, error) {
	c := collection{Sites: [5]string{home, "https://scholar.google.com", "https://chatgpt.com"}, Selected: emblem}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(data, &c)
	return c, err
}
func (p *pet) save(c collection) bool {
	data, err := json.Marshal(c)
	if err != nil || updates.Save(p.path, data, 0600) != nil {
		p.notice = "Could not save changes"
		return false
	}
	p.collection = c
	return true
}
func site(raw string) string {
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return ""
	}
	return u.String()
}

var client = http.Client{Timeout: 9 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if r.URL.Scheme != "https" || len(via) > 4 || r.Method == "POST" {
		return http.ErrUseLastResponse
	}
	return nil
}}

func request(r *http.Request, max int64) ([]byte, error) {
	resp, err := client.Do(r)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New("request failed")
	}
	return io.ReadAll(io.LimitReader(resp.Body, max))
}
func redeem(code string) (string, error) {
	req, _ := http.NewRequest("GET", home+"/em-pet.json", nil)
	raw, err := request(req, 4096)
	var cfg struct{ URL, Key string }
	if err != nil || json.Unmarshal(raw, &cfg) != nil || site(cfg.URL) == "" || cfg.Key == "" {
		return "", errors.New("Connect to EconMind and retry")
	}
	payload, _ := json.Marshal(map[string]string{"p_code": code})
	req, err = http.NewRequest("POST", cfg.URL+"/rest/v1/rpc/redeem_pet_code", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("apikey", cfg.Key)
	req.Header.Set("Content-Type", "application/json")
	data, err := request(req, 256)
	if err != nil {
		return "", errors.New("Service unavailable. Try again.")
	}
	var id string
	if json.Unmarshal(data, &id) != nil || id == "" {
		return "", errors.New("Check your code and try again")
	}
	if id != globe {
		return "", errors.New("This charm needs a newer release")
	}
	return id, nil
}

type icon struct {
	slot int
	url  string
	img  image.Image
}

func decodeIcon(data []byte) image.Image {
	cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil || cfg.Width > 512 || cfg.Height > 512 {
		return nil
	}
	img, _, _ := image.Decode(bytes.NewReader(data))
	return img
}
func (p *pet) fetchIcon(i int) {
	p.icons[i] = nil
	raw := p.Sites[i]
	if raw == "" {
		return
	}
	if raw == home {
		p.icons[i] = p.badge
		return
	}
	path := filepath.Join(filepath.Dir(p.path), fmt.Sprintf("%x.png", sha256.Sum256([]byte(raw))))
	go func() {
		u, err := url.Parse(site(raw))
		if err != nil || u.Hostname() == "" {
			return
		}
		if b, e := os.ReadFile(path); e == nil {
			if img := decodeIcon(b); img != nil {
				p.inbox <- icon{i, raw, img}
			}
		}
		req, _ := http.NewRequest("GET", "https://www.google.com/s2/favicons?sz=64&domain="+url.QueryEscape(u.Hostname()), nil)
		data, err := request(req, 256<<10)
		if err != nil {
			return
		}
		if img := decodeIcon(data); img != nil {
			_ = updates.Save(path, data, 0600)
			p.inbox <- icon{i, raw, img}
		}
	}()
}
