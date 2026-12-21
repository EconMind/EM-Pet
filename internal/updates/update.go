// Package updates stages signed releases. The original installed app remains the launcher.
package updates

import (
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const Version = 3
const endpoint = "https://github.com/EconMind/EM-Pet/releases/latest/download/"
const limit = 48 << 20

//go:embed release.pub
var encodedKey string
var key, _ = hex.DecodeString(strings.TrimSpace(encodedKey))
var platform = runtime.GOOS + "-" + runtime.GOARCH

type manifest struct {
	Version         int
	Hash, Signature string
}

func (m manifest) valid() bool {
	sig, err := hex.DecodeString(m.Signature)
	digest, e := hex.DecodeString(m.Hash)
	message := fmt.Sprintf("EM-Pet/%s/%d/%s", platform, m.Version, m.Hash)
	return err == nil && e == nil && len(digest) == sha256.Size && m.Version > Version && ed25519.Verify(key, []byte(message), sig)
}
func (m manifest) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("EM-Pet-%d-%s.exe", m.Version, platform))
}
func (m manifest) matches(data []byte) bool { return fmt.Sprintf("%x", sha256.Sum256(data)) == m.Hash }
func Launch(dir string) bool {
	var m manifest
	data, err := os.ReadFile(filepath.Join(dir, platform+".json"))
	if err != nil || json.Unmarshal(data, &m) != nil || !m.valid() {
		return false
	}
	path := m.path(dir)
	binary, err := os.ReadFile(path)
	if err != nil || !m.matches(binary) {
		return false
	}
	return exec.Command(path).Start() == nil
}
func fetch(file string, max int64) ([]byte, error) {
	client := http.Client{Timeout: 90 * time.Second}
	resp, err := client.Get(endpoint + "EM-Pet-" + platform + file)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("release: %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, max))
}
func Save(path string, content []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".stage-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(content)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Chmod(f.Name(), mode); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func check(dir string) {
	raw, err := fetch(".json", 4096)
	var m manifest
	if err != nil || json.Unmarshal(raw, &m) != nil || !m.valid() {
		return
	}
	index := filepath.Join(dir, platform+".json")
	var previous manifest
	if data, e := os.ReadFile(index); e == nil && json.Unmarshal(data, &previous) == nil && previous.valid() && previous.Version >= m.Version {
		if b, e := os.ReadFile(previous.path(dir)); e == nil && previous.matches(b) {
			return
		}
	}
	binary, err := fetch(".bin", limit)
	if err != nil || !m.matches(binary) || Save(m.path(dir), binary, 0700) != nil {
		return
	}
	if exec.Command(m.path(dir), "--check").Run() != nil {
		return
	}
	if Save(index, raw, 0600) == nil && previous.valid() && previous.Version < m.Version && previous.Version != Version {
		os.Remove(previous.path(dir))
	}
}
func Watch(dir string) {
	for {
		check(dir)
		time.Sleep(12 * time.Hour)
	}
}
