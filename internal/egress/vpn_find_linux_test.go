//go:build linux

package egress

import (
	"slices"
	"testing"
)

func TestVPNFinderReadsOnlyNumericPerLinkDNS(t *testing.T) {
	got := parseResolvedDNS(`Global: 9.9.9.9
Link 4 (tun0): 10.77.0.1 127.0.0.53 fe80::53%tun0 8.8.8.8#dns.google
Link 5 (wg0): 2001:0db8::53 [2001:db8::54]:5353
Link 6 (tailscale0):
`)
	if len(got) != 2 || !slices.Equal(got["tun0"], []string{"10.77.0.1"}) ||
		!slices.Equal(got["wg0"], []string{"2001:db8::53"}) {
		t.Fatalf("unexpected per-link DNS: %v", got)
	}
}

func TestVPNFinderReadsNetworkManagerNamesAndDNS(t *testing.T) {
	got := parseNetworkManagerDNS(`GENERAL.DEVICE:tun0
GENERAL.CONNECTION:My company: VPN
IP4.DNS[1]:10.77.0.1
IP6.DNS[1]:2001:db8::53
IP4.DNS[2]:127.0.0.53

IP4.DNS[1]:9.9.9.9
GENERAL.DEVICE:wg0
GENERAL.CONNECTION:--
IP4.DNS[1]:10.77.1.1
`)
	if len(got) != 2 || got["tun0"].label != "My company: VPN" ||
		!slices.Equal(got["tun0"].servers, []string{"10.77.0.1", "2001:db8::53"}) ||
		got["wg0"].label != "" || !slices.Equal(got["wg0"].servers, []string{"10.77.1.1"}) {
		t.Fatalf("unexpected per-link DNS: %v", got)
	}
}
