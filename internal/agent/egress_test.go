package agent

import (
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"

	"exitnode/internal/egress"
)

func testVPNConfig() egress.VPNConfig {
	if egress.CanConfigureVPN() {
		return egress.VPNConfig{Interface: "test-tun", DNS: "10.77.0.1"}
	}
	return egress.VPNConfig{}
}

func TestVPNDNSChangePersistsAndCancelsStreams(t *testing.T) {
	if !egress.CanConfigureVPN() {
		t.Skip("Linux VPN configuration is unavailable")
	}
	path := filepath.Join(t.TempDir(), "egress-mode")
	initial := testVPNConfig()
	if err := os.WriteFile(path, []byte("vpn\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	legacy, err := egress.LoadSettings(path, initial)
	if err != nil || legacy.Mode != egress.VPN || legacy.VPN != initial {
		t.Fatalf("legacy settings = %+v, %v", legacy, err)
	}
	a := &Agent{log: log.New(io.Discard, "", 0), egressMode: legacy.Mode, egressVPN: legacy.VPN, egressPath: path}
	a.SetEnabled(true)
	pending := testAgentStream(t, a, "one")
	active := testAgentStream(t, a, "two")
	testAttachTarget(t, a, active)
	if err := a.SetEgressSettings(context.Background(), egress.VPN, egress.VPNConfig{Interface: initial.Interface}); err == nil ||
		pending.ctx.Err() != nil || active.ctx.Err() != nil {
		t.Fatal("a partial VPN configuration was applied or canceled streams")
	}
	next := initial
	next.DNS = "10.77.0.2"
	if err := a.SetEgressSettings(context.Background(), egress.VPN, next); err != nil {
		t.Fatal(err)
	}
	if pending.ctx.Err() == nil || active.ctx.Err() == nil {
		t.Fatal("one or more old streams survived the DNS change")
	}
	for _, defaults := range []egress.VPNConfig{{}, initial} {
		got, err := egress.LoadSettings(path, defaults)
		if err != nil || got.Mode != egress.VPN || got.VPN != next {
			t.Fatalf("persisted settings = %+v, %v", got, err)
		}
	}
}

func TestEgressModeChangeCancelsActiveAndPendingStreams(t *testing.T) {
	old, next := egress.Direct, egress.System
	if egress.Supported() {
		old, next = egress.System, egress.VPN
	}
	path := filepath.Join(t.TempDir(), "egress-mode")
	if err := os.WriteFile(path, []byte(old+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &Agent{log: log.New(io.Discard, "", 0), egressMode: old, egressPath: path,
		egressVPN: testVPNConfig()}
	a.SetEnabled(true)
	pending := testAgentStream(t, a, "one")
	active := testAgentStream(t, a, "two")
	testAttachTarget(t, a, active)
	if err := a.SetEgressMode(next); err != nil {
		t.Fatal(err)
	}
	if pending.ctx.Err() == nil || active.ctx.Err() == nil {
		t.Fatal("one or more old streams survived the mode change")
	}
	if mode, err := egress.Load(path); mode != next || err != nil {
		t.Fatalf("persisted mode = %q, %v", mode, err)
	}
}

func TestEgressSaveFailureKeepsPolicy(t *testing.T) {
	a := &Agent{
		log: log.New(io.Discard, "", 0), egressMode: egress.Direct,
		egressPath: filepath.Join(t.TempDir(), "missing", "egress-mode"),
	}
	a.SetEnabled(true)
	flow := testAgentStream(t, a, "key")
	if err := a.SetEgressMode(egress.System); err == nil {
		t.Fatal("mode change unexpectedly succeeded without persistence")
	}
	if settings, _ := a.currentEgress(); settings.Mode != egress.Direct || flow.ctx.Err() != nil {
		t.Fatal("a failed change modified the policy or canceled an active request")
	}
}
