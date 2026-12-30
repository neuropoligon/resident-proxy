//go:build linux

package egress

import (
	"context"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type linkDNS struct {
	label   string
	servers []string
}

// GPT: Read per-link DNS metadata locally and only offer active, supported tunnels.
func VPNLinks(ctx context.Context) ([]VPNLink, error) {
	names, err := VPNInterfaces(ctx)
	if err != nil {
		return nil, err
	}
	var links []VPNLink
	for _, name := range names {
		iface, err := net.InterfaceByName(name)
		if err == nil && iface.Flags&net.FlagUp != 0 {
			links = append(links, VPNLink{Interface: name})
		}
	}
	if len(links) == 0 {
		return nil, nil
	}
	resolved := parseResolvedDNS(localDNSMetadata(ctx, "resolvectl", "--no-pager", "dns"))
	managed := parseNetworkManagerDNS(localDNSMetadata(ctx, "nmcli", "-t", "--escape", "no",
		"-f", "GENERAL.DEVICE,GENERAL.CONNECTION,IP4.DNS,IP6.DNS", "device", "show"))
	for i := range links {
		link := &links[i]
		nm := managed[link.Interface]
		link.Label = nm.label
		for _, server := range append(resolved[link.Interface], nm.servers...) {
			if !slices.Contains(link.Servers, server) {
				link.Servers = append(link.Servers, server)
			}
		}
	}
	return links, nil
}

func localDNSMetadata(ctx context.Context, program string, args ...string) string {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	for _, dir := range []string{"/usr/bin", "/bin"} {
		path := filepath.Join(dir, program)
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
			continue
		}
		cmd := exec.CommandContext(ctx, path, args...)
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		buf, err := cmd.Output()
		if err == nil {
			return string(buf)
		}
		break
	}
	return ""
}

// GPT: Ignore global DNS and descriptors that require a scope, TLS name or custom port.
func numericDNS(value string) string {
	ip, err := netip.ParseAddr(strings.TrimSpace(value))
	if err != nil || ip.Zone() != "" || ip.Is4In6() || !ip.IsGlobalUnicast() {
		return ""
	}
	return ip.String()
}

func parseResolvedDNS(output string) map[string][]string {
	result := make(map[string][]string)
	for _, line := range strings.Split(output, "\n") {
		link, servers, ok := strings.Cut(line, "):")
		if !ok || !strings.HasPrefix(link, "Link ") {
			continue
		}
		_, name, ok := strings.Cut(link, " (")
		if !ok || !validVPNInterface(name) {
			continue
		}
		for _, raw := range strings.Fields(servers) {
			if server := numericDNS(raw); server != "" {
				result[name] = append(result[name], server)
			}
		}
	}
	return result
}

func parseNetworkManagerDNS(output string) map[string]linkDNS {
	result := make(map[string]linkDNS)
	var name string
	for _, line := range strings.Split(output, "\n") {
		if line == "" {
			name = ""
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if key == "GENERAL.DEVICE" {
			name = value
			continue
		}
		if !validVPNInterface(name) {
			continue
		}
		link := result[name]
		switch {
		case key == "GENERAL.CONNECTION" && value != "--":
			link.label = value
		case strings.HasPrefix(key, "IP4.DNS[") || strings.HasPrefix(key, "IP6.DNS["):
			if server := numericDNS(value); server != "" {
				link.servers = append(link.servers, server)
			}
		}
		result[name] = link
	}
	return result
}
