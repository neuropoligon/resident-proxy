//go:build linux

package egress

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func Supported() bool       { return ipProgram != "" }
func DirectSupported() bool { return false }

var ipProgram = func() string {
	for _, path := range []string{"/usr/sbin/ip", "/usr/bin/ip", "/sbin/ip", "/bin/ip"} {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode()&0111 != 0 {
			return path
		}
	}
	return ""
}()

// GPT: Query Linux policy routing for the chosen address and verify the actual link kind.
func lookup(ip netip.Addr) Route {
	if ipProgram == "" {
		return Route{Kind: Unknown}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	family := "-6"
	if ip.Is4() {
		family = "-4"
	}
	var routes []struct {
		Dev string `json:"dev"`
	}
	if !readIPJSON(ctx, &routes, "-j", family, "route", "get", ip.String()) || len(routes) != 1 {
		return Route{Kind: Unknown}
	}
	name := routes[0].Dev
	iface, err := net.InterfaceByName(name)
	if err != nil || iface.Index <= 0 || iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
		return Route{Kind: Unknown, Interface: name}
	}
	var links []linuxLink
	if !readIPJSON(ctx, &links, "-j", "-d", "link", "show", "dev", name) || len(links) != 1 ||
		links[0].Index != iface.Index || links[0].Name != name {
		return Route{Kind: Unknown, Interface: name}
	}
	path := Route{Kind: Unknown, Interface: name, index: uint32(iface.Index), luid: uint64(iface.Index)}
	if links[0].isVPN() {
		path.Kind = Tunnel
	} else if _, err := os.Stat(filepath.Join("/sys/class/net", name, "device")); err == nil {
		path.Kind = Physical
	}
	return path
}

type linuxLink struct {
	Index int    `json:"ifindex"`
	Name  string `json:"ifname"`
	Info  struct {
		Kind string `json:"info_kind"`
		Data struct {
			Type string `json:"type"`
		} `json:"info_data"`
	} `json:"linkinfo"`
}

func (link linuxLink) isVPN() bool {
	return link.Info.Kind == "wireguard" || link.Info.Kind == "tun" && link.Info.Data.Type == "tun"
}

// GPT: Offer the same tunnel kinds that the strict socket policy recognizes.
func VPNInterfaces(ctx context.Context) ([]string, error) {
	if !CanConfigureVPN() {
		return nil, ErrVPNUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	var links []linuxLink
	if !readIPJSON(ctx, &links, "-j", "-d", "link", "show") {
		return nil, errors.New("cannot list VPN interfaces")
	}
	names := make([]string, 0)
	for _, link := range links {
		if link.isVPN() && validVPNInterface(link.Name) {
			names = append(names, link.Name)
		}
	}
	slices.Sort(names)
	return names, nil
}

func readIPJSON(ctx context.Context, result any, args ...string) bool {
	buf, err := exec.CommandContext(ctx, ipProgram, args...).Output()
	return err == nil && json.Unmarshal(buf, result) == nil
}

// GPT: Pin the socket by kernel interface index before connect, for both TCP and DNS.
func pin(dialer *net.Dialer, path Route, _ string) {
	dialer.ControlContext = func(_ context.Context, _, _ string, raw syscall.RawConn) error {
		iface, err := net.InterfaceByIndex(int(path.index))
		if err != nil || iface.Name != path.Interface || iface.Flags&net.FlagUp == 0 {
			return ErrVPNUnavailable
		}
		var socketErr error
		if err := raw.Control(func(fd uintptr) {
			socketErr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_BINDTOIFINDEX, int(path.index))
		}); err != nil {
			return err
		}
		return socketErr
	}
}

// GPT: Never hand strict Linux queries to the system stub or to an unbound socket.
func (config VPNConfig) Resolver() *net.Resolver {
	return &net.Resolver{
		PreferGo:     true,
		StrictErrors: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			address := config.DNSAddress()
			path := Lookup(address)
			if !config.Allows(path) {
				return nil, ErrVPNUnavailable
			}
			family := "6"
			if ip, err := netip.ParseAddr(config.DNS); err == nil && ip.Is4() {
				family = "4"
			}
			switch network {
			case "udp":
				network = "udp" + family
			case "tcp":
				network = "tcp" + family
			default:
				return nil, errors.New("unexpected DNS network")
			}
			dialer := net.Dialer{Timeout: 3 * time.Second}
			pin(&dialer, path, network)
			conn, err := dialer.DialContext(ctx, network, address)
			if err != nil {
				return nil, err
			}
			if !path.SamePinned(Lookup(address)) {
				_ = conn.Close()
				return nil, ErrVPNUnavailable
			}
			return conn, nil
		},
	}
}
