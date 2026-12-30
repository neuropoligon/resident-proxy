package agent

import (
	"context"
	"crypto/tls"
	"errors"
	"slices"
	"time"

	"exitnode/internal/egress"
	"exitnode/internal/limits"
	"exitnode/internal/protocol"
	"exitnode/internal/ui"
)

const routeCheckPort = 443

type routeCheck struct {
	host   string
	cancel context.CancelFunc
}

// GPT: Only offer explicitly listed DNS names, including the defaults for new invitations.
func (a *Agent) routeCheckHostsLocked() []string {
	hosts := make(map[string]bool)
	add := func(spec string) {
		for _, host := range limits.DomainList(spec) {
			if protocol.ValidDomain(host) {
				hosts[host] = true
			}
		}
	}
	add(a.defaultLimits.Domains)
	for _, key := range a.keys {
		add(key.Limits.Domains)
	}
	result := make([]string, 0, len(hosts))
	for host := range hosts {
		result = append(result, host)
	}
	slices.Sort(result)
	return result
}

func (a *Agent) cancelDisallowedRouteCheckLocked() {
	if a.routeCheck != nil && !slices.Contains(a.routeCheckHostsLocked(), a.routeCheck.host) {
		a.routeCheck.cancel()
	}
}

// GPT: Share allowlist, cancellation and concurrency rules with VPN discovery.
func (a *Agent) beginRouteCheck(ctx context.Context, host string, timeout time.Duration) (context.Context, egress.Settings, string) {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	settings := a.egressSettingsLocked()
	switch {
	case !slices.Contains(a.routeCheckHostsLocked(), host):
		return ctx, settings, "host_denied"
	case !a.guard.allowed(routeCheckPort):
		return ctx, settings, "port_denied"
	case a.routeCheck != nil:
		return ctx, settings, "busy"
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	a.routeCheck = &routeCheck{host: host, cancel: cancel}
	return ctx, settings, ""
}

func (a *Agent) finishRouteCheck(ctx context.Context) bool {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	canceled := errors.Is(ctx.Err(), context.Canceled)
	a.routeCheck.cancel()
	a.routeCheck = nil
	return canceled
}

// GPT: Check HTTPS from the volunteer node using its saved client egress policy.
func (a *Agent) CheckEgress(ctx context.Context, host string) (result ui.EgressCheckResult) {
	ctx, settings, status := a.beginRouteCheck(ctx, host, 8*time.Second)
	result = ui.EgressCheckResult{Host: host, Mode: settings.Mode, Status: status}
	if status != "" {
		return result
	}
	defer func() {
		if a.finishRouteCheck(ctx) {
			result = ui.EgressCheckResult{Host: host, Mode: settings.Mode, Status: "canceled"}
		}
		a.log.Printf("route check for %q: mode=%s dns=%s status=%s interface=%q",
			host, settings.Mode, result.DNSStatus, result.Status, result.Interface)
	}()
	return a.probeHTTPS(ctx, settings, result)
}

func (a *Agent) probeHTTPS(ctx context.Context, settings egress.Settings, result ui.EgressCheckResult) ui.EgressCheckResult {
	address, dnsRoute, err := a.resolveEgress(ctx, result.Host, routeCheckPort, result.Host, settings)
	result.DNSInterface = dnsRoute.Interface
	switch {
	case errors.Is(err, egress.ErrVPNUnavailable):
		result.DNSStatus, result.Status = "vpn_blocked", "blocked"
		return result
	case err != nil:
		var denied *protocol.OpenError
		if errors.As(err, &denied) && denied.Code == protocol.CodeNotAllowed {
			result.DNSStatus, result.Status = "address_denied", "blocked"
		} else {
			result.DNSStatus, result.Status = "failed", "dns_failed"
		}
		return result
	}
	result.DNSStatus = "ok"

	conn, route, err := egress.DialWithVPN(ctx, settings.Mode, address, settings.VPN)
	result.Kind, result.Interface = route.Kind, route.Interface
	switch {
	case errors.Is(err, egress.ErrVPNUnavailable), errors.Is(err, egress.ErrDirectUnavailable):
		result.Status = "blocked"
		return result
	case err != nil:
		result.Status = "failed"
		return result
	}
	defer conn.Close()

	secure := tls.Client(conn, &tls.Config{ServerName: result.Host})
	err = secure.HandshakeContext(ctx)
	if settings.Mode == egress.VPN || settings.Mode == egress.Direct {
		current := egress.Lookup(address)
		if !route.SamePinned(current) {
			result.Kind, result.Interface, result.Status = current.Kind, current.Interface, "blocked"
			return result
		}
	}
	if err != nil {
		result.Status = "tls_failed"
		return result
	}
	result.Status = "connected"
	return result
}
