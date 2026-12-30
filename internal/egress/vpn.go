package egress

import (
	"errors"
	"net"
	"net/netip"
	"runtime"
	"strings"
)

type VPNConfig struct {
	Interface string `json:"interface"`
	DNS       string `json:"dns"`
}

type VPNLink struct {
	Interface string
	Label     string
	Servers   []string
}

// GPT: Accept a specific Linux adapter and numeric VPN DNS endpoint.
func (c VPNConfig) Validate() error {
	if c.Interface == "" && c.DNS == "" {
		return nil
	}
	ip, err := netip.ParseAddr(c.DNS)
	if runtime.GOOS != "linux" || !validVPNInterface(c.Interface) || err != nil ||
		ip.Zone() != "" || ip.Is4In6() || !ip.IsGlobalUnicast() {
		return errors.New("Linux VPN mode requires a VPN interface and a numeric unicast DNS address")
	}
	return nil
}

func CanConfigureVPN() bool { return runtime.GOOS == "linux" && Supported() }

func (c VPNConfig) Ready() bool {
	return runtime.GOOS != "linux" || Supported() && c.Interface != "" && c.DNS != "" && c.Validate() == nil
}

func (c VPNConfig) DNSAddress() string {
	return net.JoinHostPort(c.DNS, "53")
}

func (c VPNConfig) Allows(r Route) bool {
	return r.Kind == Tunnel && (c.Interface == "" || r.Interface == c.Interface)
}

func validVPNInterface(name string) bool {
	return name != "" && len(name) < 16 && name != "." && name != ".." && !strings.ContainsAny(name, "/ :\t\r\n")
}
