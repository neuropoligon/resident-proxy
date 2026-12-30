package protocol

import (
	"errors"
	"net"
	"net/netip"
)

const LANInvitationVersion = 2

type Invitation struct {
	Version int    `json:"version,omitempty"`
	Server  string `json:"server,omitempty"`
	Address string `json:"lan_address,omitempty"`
	Subnet  string `json:"lan_subnet,omitempty"`
	KeyID   string `json:"key_id,omitempty"`
	Key     string `json:"key"`
	Name    string `json:"name,omitempty"`
}

type LANHello struct {
	Version int    `json:"version"`
	KeyID   string `json:"key_id"`
}

// GPT: LAN invitations have a distinct endpoint and cannot be opened as VPS invitations.
func (i Invitation) LANEndpoint() (netip.AddrPort, netip.Prefix, error) {
	addr, addrErr := ParseLANAddress(i.Address)
	prefix, prefixErr := netip.ParsePrefix(i.Subnet)
	if i.Version != LANInvitationVersion || i.Server != "" || !ValidLANKeyID(i.KeyID) ||
		i.Key == "" || len(i.Key) > 255 || addrErr != nil || prefixErr != nil ||
		!prefix.Addr().Is4() || prefix != prefix.Masked() || prefix.Bits() == 0 || !prefix.Contains(addr.Addr()) {
		return netip.AddrPort{}, netip.Prefix{}, errors.New("invalid LAN invitation")
	}
	return addr, prefix, nil
}

// GPT: Limit LAN addresses to specific private IPv4 interfaces.
func ParseLANAddress(value string) (netip.AddrPort, error) {
	addr, err := netip.ParseAddrPort(value)
	if err != nil || !addr.Addr().Is4() || !addr.Addr().IsPrivate() || addr.Port() == 0 || addr.String() != value {
		return netip.AddrPort{}, errors.New("expected a private IPv4 address and port")
	}
	return addr, nil
}

func ValidLANKeyID(id string) bool {
	if len(id) < 8 || len(id) > 64 {
		return false
	}
	for _, character := range id {
		if !(character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' || character == '-' || character == '_') {
			return false
		}
	}
	return true
}

// GPT: Select addresses from active interfaces so LAN traffic uses a real on-link route.
func LANInterfaces() ([]netip.Prefix, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var result []netip.Prefix
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagPointToPoint != 0 {
			continue
		}
		addresses, err := iface.Addrs()
		if err != nil {
			return nil, err
		}
		for _, address := range addresses {
			prefix, err := netip.ParsePrefix(address.String())
			if err == nil && prefix.Addr().Is4() && prefix.Addr().IsPrivate() && prefix.Bits() > 0 {
				result = append(result, prefix)
			}
		}
	}
	return result, nil
}
