package egress

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"time"
)

const (
	System = "system"
	Direct = "direct"
	VPN    = "vpn"

	Physical = "physical"
	Tunnel   = "tunnel"
	Unknown  = "unknown"
)

var (
	ErrDirectUnavailable = errors.New("a direct interface could not be confirmed")
	ErrVPNUnavailable    = errors.New("a VPN interface could not be confirmed")
)

type Route struct {
	Kind      string
	Interface string
	index     uint32
	luid      uint64
}

// GPT: Classify the exact IP already resolved and checked by the destination guard.
func Lookup(address string) Route {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return Route{Kind: Unknown}
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || ip.Zone() != "" {
		return Route{Kind: Unknown}
	}
	return lookup(ip.Unmap())
}

// GPT: Require and pin the selected interface for strict outgoing modes.
func Dial(ctx context.Context, mode, address string) (net.Conn, Route, error) {
	return DialWithVPN(ctx, mode, address, VPNConfig{})
}

// GPT: Use the selected VPN adapter in addition to the strict route class.
func DialWithVPN(ctx context.Context, mode, address string, vpn VPNConfig) (net.Conn, Route, error) {
	path := Lookup(address)
	dialer := net.Dialer{Timeout: 15 * time.Second}
	network := "tcp"
	var requiredKind string
	var unavailable error
	switch mode {
	case Direct:
		requiredKind, unavailable = Physical, ErrDirectUnavailable
	case VPN:
		requiredKind, unavailable = Tunnel, ErrVPNUnavailable
	}
	if unavailable != nil {
		if path.Kind != requiredKind || (mode == VPN && !vpn.Allows(path)) {
			return nil, path, unavailable
		}
		host, _, _ := net.SplitHostPort(address)
		ip, err := netip.ParseAddr(host)
		if err != nil {
			return nil, path, unavailable
		}
		network = "tcp6"
		if ip.Unmap().Is4() {
			network = "tcp4"
		}
		pin(&dialer, path, network)
	}
	conn, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		if errors.Is(err, ErrVPNUnavailable) {
			return nil, path, unavailable
		}
		return nil, path, err
	}
	current := Lookup(address)
	if unavailable != nil && !path.SamePinned(current) {
		_ = conn.Close()
		return nil, current, unavailable
	}
	return conn, current, nil
}

// GPT: A pinned socket remains valid only on the same active adapter and route type.
func (r Route) SamePinned(other Route) bool {
	return r.Kind == other.Kind && r.Interface == other.Interface && r.index != 0 && r.index == other.index && r.luid != 0 && r.luid == other.luid
}

func validMode(mode string) bool { return mode == System || mode == Direct || mode == VPN }

func readMode(text string) (string, error) {
	mode := strings.TrimSpace(text)
	if !validMode(mode) {
		return "", errors.New("invalid saved egress mode")
	}
	return mode, nil
}
