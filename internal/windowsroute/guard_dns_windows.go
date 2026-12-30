package windowsroute

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"exitnode/internal/routeprofile"
)

const firefoxResolver = "https://mozilla.cloudflare-dns.com/dns-query"

type dohRecord struct {
	Name string `json:"name"`
	Type int    `json:"type"`
	Data string `json:"data"`
}

type dohResult struct {
	Status   *int        `json:"Status"`
	TC       bool        `json:"TC"`
	Question []dohRecord `json:"Question"`
	Answer   []dohRecord `json:"Answer"`
}

type addressLookup struct {
	addrs []netip.Addr
	err   error
}

// GPT: Include both Windows DNS and the Firefox Cloudflare DoH addresses before installing hosts.
func GuardAddresses(parent context.Context, domain, relay string) ([]string, error) {
	if !routeprofile.ValidDomain(domain) {
		return nil, ErrHostConflict
	}
	ctx, cancel := context.WithTimeout(parent, 6*time.Second)
	defer cancel()
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	resolver := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	responses := make(chan addressLookup, 4)
	go func() {
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", domain)
		responses <- addressLookup{ips, err}
	}()
	for _, kind := range []int{1, 28, 65} {
		go func() {
			ips, err := lookupFirefoxDNS(ctx, resolver, domain, kind)
			responses <- addressLookup{ips, err}
		}()
	}
	var ips []netip.Addr
	for range 4 {
		select {
		case answer := <-responses:
			if answer.err != nil {
				return nil, answer.err
			}
			ips = append(ips, answer.addrs...)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	addresses, err := publicGuardAddresses(ips)
	if err != nil {
		return nil, err
	}
	host, port, err := net.SplitHostPort(relay)
	if err != nil {
		return nil, err
	}
	if port == "443" {
		relayIPs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		for _, ip := range relayIPs {
			if slices.Contains(addresses, ip.Unmap().String()) {
				return nil, errors.New("site firewall addresses overlap the relay")
			}
		}
	}
	return addresses, nil
}

func lookupFirefoxDNS(ctx context.Context, resolver *http.Client, domain string, kind int) ([]netip.Addr, error) {
	q := url.Values{"name": {domain}, "type": {strconv.Itoa(kind)}}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, firefoxResolver+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/dns-json")
	resp, err := resolver.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Firefox DoH response: HTTP %d", resp.StatusCode)
	}
	var answer dohResult
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<10)).Decode(&answer); err != nil {
		return nil, err
	}
	if answer.Status == nil || *answer.Status != 0 || answer.TC || len(answer.Question) != 1 ||
		normalHost(answer.Question[0].Name) != domain || answer.Question[0].Type != kind {
		return nil, errors.New("invalid DNS response for the Firefox resolver")
	}
	var ips []netip.Addr
	for _, record := range answer.Answer {
		if record.Type != kind {
			continue
		}
		if kind == 65 {
			hints, err := httpsAddressHints(record.Data)
			if err != nil {
				return nil, err
			}
			ips = append(ips, hints...)
			continue
		}
		ip, err := netip.ParseAddr(record.Data)
		if err != nil || (kind == 1 && !ip.Is4()) || (kind == 28 && !ip.Is6()) {
			return nil, errors.New("invalid address from the Firefox resolver")
		}
		ips = append(ips, ip)
	}
	return ips, nil
}

// GPT: Include browser HTTPS address hints and reject service redirects this preview cannot guard.
func httpsAddressHints(data string) ([]netip.Addr, error) {
	fields := strings.Fields(data)
	if len(fields) < 2 || fields[0] == "0" || fields[1] != "." {
		return nil, errors.New("the HTTPS DNS record points to an alternate service")
	}
	var ips []netip.Addr
	for _, param := range fields[2:] {
		name, value, _ := strings.Cut(param, "=")
		value = strings.Trim(value, `"`)
		switch name {
		case "port":
			if value != "443" {
				return nil, errors.New("the HTTPS DNS record uses a non-default port")
			}
		case "ipv4hint", "ipv6hint":
			for _, raw := range strings.Split(value, ",") {
				ip, err := netip.ParseAddr(raw)
				if err != nil || (name == "ipv4hint" && !ip.Is4()) || (name == "ipv6hint" && !ip.Is6()) {
					return nil, errors.New("invalid HTTPS DNS address hint")
				}
				ips = append(ips, ip)
			}
		}
	}
	return ips, nil
}

var nonPublicGuard = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001:db8::/32"),
}

func publicGuardAddresses(ips []netip.Addr) ([]string, error) {
	var result []string
	for _, ip := range ips {
		ip = ip.Unmap()
		if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
			return nil, errors.New("site resolution included a non-public address")
		}
		for _, prefix := range nonPublicGuard {
			if prefix.Contains(ip) {
				return nil, errors.New("site resolution included a reserved address")
			}
		}
		result = append(result, ip.String())
	}
	slices.Sort(result)
	result = slices.Compact(result)
	if len(result) == 0 || len(result) > 32 {
		return nil, errors.New("unexpected number of site firewall addresses")
	}
	return result, nil
}
