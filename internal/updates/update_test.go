package updates

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

func TestSignedRelease(t *testing.T) {
	if len(key) != ed25519.PublicKeySize {
		t.Fatal("invalid embedded public key")
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	old := key
	defer func() { key = old }()
	key = pub
	payload := []byte("next release")
	digest := fmt.Sprintf("%x", sha256.Sum256(payload))
	signed := func(target string, version int) manifest {
		msg := fmt.Sprintf("EM-Pet/%s/%d/%s", target, version, digest)
		return manifest{version, digest, hex.EncodeToString(ed25519.Sign(priv, []byte(msg)))}
	}
	m := signed(platform, Version+1)
	if !m.valid() || !m.matches(payload) || m.matches([]byte("altered")) {
		t.Fatal("payload check")
	}
	if signed(platform, Version).valid() || signed(platform, Version-1).valid() || signed("other", Version+1).valid() {
		t.Fatal("accepted wrong release")
	}
	m.Version++
	if m.valid() {
		t.Fatal("accepted changed version")
	}
	m = signed(platform, Version+1)
	m.Hash = fmt.Sprintf("%x", sha256.Sum256(nil))
	if m.valid() {
		t.Fatal("accepted changed digest")
	}
}
