//go:build linux

package egress

import (
	"encoding/json"
	"testing"
)

func TestLinuxLinkMustBeTunnel(t *testing.T) {
	tests := []struct {
		link string
		want bool
	}{
		{`{"ifname":"custom0","linkinfo":{"info_kind":"tun","info_data":{"type":"tun"}}}`, true},
		{`{"ifname":"office0","linkinfo":{"info_kind":"wireguard"}}`, true},
		{`{"ifname":"vpn0","linkinfo":{"info_kind":"tun","info_data":{"type":"tap"}}}`, false},
		{`{"ifname":"vpn0","linkinfo":{"info_kind":"veth"}}`, false},
		{`{"ifname":"vpn0"}`, false},
	}
	for _, entry := range tests {
		var link linuxLink
		if err := json.Unmarshal([]byte(entry.link), &link); err != nil {
			t.Fatal(err)
		}
		if got := link.isVPN(); got != entry.want {
			t.Errorf("isVPN(%s) = %v, want %v", entry.link, got, entry.want)
		}
	}
}

func TestLinuxVPNConfiguration(t *testing.T) {
	valid := VPNConfig{Interface: "custom0", DNS: "10.77.0.1"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, config := range []VPNConfig{
		{Interface: valid.Interface},
		{DNS: valid.DNS},
		{Interface: valid.Interface, DNS: "127.0.0.53"},
		{Interface: valid.Interface, DNS: "dns.example"},
		{Interface: "../tun0", DNS: valid.DNS},
	} {
		if err := config.Validate(); err == nil {
			t.Errorf("accepted unsafe VPN configuration %+v", config)
		}
	}
	for _, other := range []Route{
		{Kind: Tunnel, Interface: "another-tunnel"},
		{Kind: Physical, Interface: valid.Interface},
		{Kind: Unknown, Interface: valid.Interface},
	} {
		if valid.Allows(other) {
			t.Errorf("accepted route %+v", other)
		}
	}
	if !valid.Allows(Route{Kind: Tunnel, Interface: valid.Interface}) {
		t.Fatal("rejected configured VPN tunnel")
	}
}
