package egress

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsPreserveLegacyAndRejectInvalidMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "egress-mode")
	if mode, err := Load(path); mode != System || err != nil {
		t.Fatalf("legacy mode = %q, %v", mode, err)
	}
	if err := Save(path, "unsupported"); err == nil {
		t.Fatal("invalid mode was saved")
	}
	if err := os.WriteFile(path, []byte("invalid\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("invalid saved mode fell back to a permissive policy")
	}
	if err := Save(path, System); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); got != System || err != nil {
		t.Fatalf("saved mode = %q, %v", got, err)
	}
}

// GPT: Both strict modes must reject an unknown route without attempting a network connection.
func TestStrictEgressRejectsUnknownRoute(t *testing.T) {
	for mode, unavailable := range map[string]error{Direct: ErrDirectUnavailable, VPN: ErrVPNUnavailable} {
		conn, path, err := Dial(context.Background(), mode, "cannot-resolve.invalid:443")
		if conn != nil || path.Kind != Unknown || !errors.Is(err, unavailable) {
			t.Errorf("%s: unverified destination was not blocked: %+v, %v", mode, path, err)
		}
	}
}

// GPT: Exchanging an adapter, interface index, or route type must terminate a pinned stream.
func TestSamePinnedRequiresSameAdapter(t *testing.T) {
	pinned := Route{Kind: Tunnel, index: 21, luid: 42}
	if !pinned.SamePinned(pinned) {
		t.Fatal("the same VPN interface should remain usable")
	}
	for _, route := range []Route{
		{Kind: Physical, index: 21, luid: 42},
		{Kind: Tunnel, index: 21, luid: 43},
		{Kind: Tunnel, index: 22, luid: 42},
		{Kind: Unknown},
	} {
		if pinned.SamePinned(route) {
			t.Fatalf("accepted a different or unavailable adapter: %+v", route)
		}
	}
}
