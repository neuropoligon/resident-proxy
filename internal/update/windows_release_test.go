package update

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"testing"
)

func TestWindowsReleaseRequiresExactNewerVersion(t *testing.T) {
	for _, v := range []string{"0.0.31", "0.0.32", "0.0.033", "v0.0.33", "0.0.33-rc1", "../setup"} {
		if Newer(v, "0.0.32") {
			t.Errorf("accepted %q", v)
		}
	}
	if !Newer("0.0.100", "0.0.32") || !Newer("1.0.0", "0.99.99") {
		t.Fatal("failed to compare numerical versions")
	}
}

func TestWindowsManifestBindsInstallerAndVersion(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	previous := PublicKey
	PublicKey = public
	t.Cleanup(func() { PublicKey = previous })
	version := "0.0.33"
	sum := sha256.Sum256([]byte("setup"))
	f := File{Name: windowsSetupName(version), Size: 5, SHA256: hex.EncodeToString(sum[:])}
	m := &Manifest{Version: version, Files: []File{f}}
	if err := Sign(private, m); err != nil {
		t.Fatal(err)
	}
	if got, err := signedSetup(m, version); err != nil || got != f {
		t.Fatalf("signed package rejected: %+v, %v", got, err)
	}
	if _, err := signedSetup(m, "0.0.34"); !errors.Is(err, ErrVersion) {
		t.Fatalf("wrong version: %v", err)
	}
	m.Files[0].Size++
	if _, err := signedSetup(m, version); !errors.Is(err, ErrSignature) {
		t.Fatalf("modified signed metadata: %v", err)
	}
	m.Files = []File{f, f}
	if err := Sign(private, m); err != nil {
		t.Fatal(err)
	}
	if _, err := signedSetup(m, version); !errors.Is(err, ErrNoInstaller) {
		t.Fatalf("duplicate installer metadata: %v", err)
	}
	for _, contents := range [][]byte{[]byte("seTop"), []byte("setup!"), []byte("setu")} {
		if err := copyVerified(io.Discard, bytes.NewReader(contents), f); !errors.Is(err, ErrInstallerHash) {
			t.Errorf("bad installer %q produced %v", contents, err)
		}
	}
	if err := copyVerified(io.Discard, bytes.NewReader([]byte("setup")), f); err != nil {
		t.Fatal(err)
	}
}
