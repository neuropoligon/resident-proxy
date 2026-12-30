package agent

import (
	"context"
	"io"
	"log"
	"path/filepath"
	"slices"
	"testing"

	"exitnode/internal/egress"
	"exitnode/internal/limits"
)

func TestRouteCheckRequiresAnExplicitAllowedSiteAndHTTPSPort(t *testing.T) {
	guard, err := NewGuard("80")
	if err != nil {
		t.Fatal(err)
	}
	a := &Agent{
		guard:         guard,
		defaultLimits: limits.Values{Domains: "Example.COM, localhost, 127.0.0.1"},
		keys:          []limits.AccessKey{{Limits: limits.Values{Domains: "*.example.org, example.com"}}, {}},
	}
	if got := a.routeCheckHostsLocked(); !slices.Equal(got, []string{"example.com", "example.org"}) {
		t.Fatalf("unexpected diagnostic hosts: %v", got)
	}
	for _, host := range []string{"other.example.net", "www.example.org", "127.0.0.1", "https://example.com"} {
		if result := a.CheckEgress(t.Context(), host); result.Status != "host_denied" {
			t.Errorf("probe for %q was not rejected: %+v", host, result)
		}
	}
	if result := a.CheckEgress(t.Context(), "example.com"); result.Status != "port_denied" {
		t.Fatalf("probe ignored the node's allowed ports: %+v", result)
	}
}

func TestRouteSettingsChangeCancelsAnEgressCheck(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	a := &Agent{
		log:        log.New(io.Discard, "", 0),
		egressMode: egress.VPN,
		egressPath: filepath.Join(t.TempDir(), "egress-mode"),
		routeCheck: &routeCheck{host: "example.com", cancel: cancel},
	}
	if err := a.SetEgressMode(egress.System); err != nil {
		t.Fatal(err)
	}
	if ctx.Err() == nil {
		t.Fatal("pending diagnostic survived a route policy change")
	}
}

func TestVPNRouteCheckBlocksWhenDNSPathCannotBeConfirmed(t *testing.T) {
	if !egress.CanConfigureVPN() {
		t.Skip("Linux VPN configuration is unavailable")
	}
	guard, err := NewGuard("443")
	if err != nil {
		t.Fatal(err)
	}
	a := &Agent{
		log:           log.New(io.Discard, "", 0),
		guard:         guard,
		egressMode:    egress.VPN,
		defaultLimits: limits.Values{Domains: "example.com"},
	}
	got := a.CheckEgress(t.Context(), "example.com")
	if got.Mode != egress.VPN || got.Status != "blocked" || got.DNSStatus != "vpn_blocked" || a.egressLast != nil || a.routeCheck != nil {
		t.Fatalf("unexpected blocked diagnostic result: %+v", got)
	}
}
