// Package petlink handles read-only desktop collection grants.
// The website never receives an OS credential or hands its login session to the desktop.
package petlink

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const Home = "https://econmind.group"
const TTL = 10 * time.Minute

var keyFormat = regexp.MustCompile(`^[0-9]{10}\.[a-f0-9]{64}$`)
var unavailable = errors.New("collection service unavailable")

type Request struct {
	Key   string
	Until time.Time
}

func New(now time.Time) Request {
	var b [32]byte
	rand.Read(b[:])
	end := now.Add(TTL).Truncate(time.Second)
	return Request{strconv.FormatInt(end.Unix(), 10) + "." + hex.EncodeToString(b[:]), end}
}
func Digest(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
func Label(key string) string {
	s := Digest(key)
	return strings.ToUpper(s[:4] + " " + s[4:8])
}
func (r Request) URL() string {
	return Home + "/em-pet/connect/#connect=" + Digest(r.Key) + "." + strconv.FormatInt(r.Until.Unix(), 10)
}

type Result struct {
	Status string   `json:"status"`
	Charms []string `json:"charms"`
}

type Client struct {
	// Provide a transport in isolated tests. Production uses the system trust store.
	Transport http.RoundTripper
}

func (c Client) send(req *http.Request, out any) error {
	client := http.Client{Transport: c.Transport, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return unavailable
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return unavailable
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 4097))
	if err != nil || len(b) > 4096 || json.Unmarshal(b, out) != nil {
		return unavailable
	}
	return nil
}

func (c Client) call(ctx context.Context, key, action string, out any) error {
	if !keyFormat.MatchString(key) {
		return unavailable
	}
	cfgReq, err := http.NewRequestWithContext(ctx, "GET", Home+"/em-pet.json", nil)
	if err != nil {
		return unavailable
	}
	var cfg struct{ URL, Key string }
	if c.send(cfgReq, &cfg) != nil || cfg.Key == "" {
		return unavailable
	}
	origin, err := url.Parse(cfg.URL)
	if err != nil || origin.Scheme != "https" || origin.User != nil || origin.Hostname() == "" || origin.RawQuery != "" || origin.Fragment != "" || (origin.Path != "" && origin.Path != "/") || origin.Port() != "" {
		return unavailable
	}
	// Restrict the device-only key to the direct project API or a first-party API.
	h := strings.ToLower(origin.Hostname())
	if !strings.HasSuffix(h, ".supabase.co") && !strings.HasSuffix(h, ".econmind.group") && h != "econmind.group" {
		return unavailable
	}
	b, _ := json.Marshal(map[string]string{"p_device_key": key})
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimSuffix(origin.String(), "/")+"/rest/v1/rpc/"+action, bytes.NewReader(b))
	if err != nil {
		return unavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", cfg.Key)
	req.Header.Set("Cache-Control", "no-store")
	return c.send(req, out)
}
func (c Client) Sync(ctx context.Context, key string) (Result, error) {
	var res Result
	if err := c.call(ctx, key, "sync_em_pet", &res); err != nil {
		return Result{}, err
	}
	switch res.Status {
	case "pending", "disconnected":
		return res, nil
	case "connected":
		if res.Charms != nil {
			return res, nil
		}
	}
	return Result{}, unavailable
}
func (c Client) Disconnect(ctx context.Context, key string) error {
	var revoked bool
	if c.call(ctx, key, "unlink_em_pet", &revoked) != nil || !revoked {
		return unavailable
	}
	return nil
}
