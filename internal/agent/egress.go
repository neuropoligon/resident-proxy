package agent

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"time"

	"exitnode/internal/egress"
	"exitnode/internal/protocol"
)

func (a *Agent) egressModeLocked() string {
	if a.egressMode == "" {
		return egress.System
	}
	return a.egressMode
}

func (a *Agent) egressSettingsLocked() egress.Settings {
	return egress.Settings{Mode: a.egressModeLocked(), VPN: a.egressVPN}
}

func (a *Agent) currentEgress() (egress.Settings, *protocol.EgressObservation) {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	return a.egressSettingsLocked(), a.egressLast
}

func (a *Agent) SetEgressMode(mode string) error {
	return a.setEgressSettings(context.Background(), mode, nil)
}

// GPT: Validate and save the owner's interface and DNS with the selected mode.
func (a *Agent) SetEgressSettings(ctx context.Context, mode string, vpn egress.VPNConfig) error {
	if !egress.CanConfigureVPN() {
		return egress.ErrVPNUnavailable
	}
	return a.setEgressSettings(ctx, mode, &vpn)
}

// GPT: Publish the new policy only after saving and retire streams using the old policy.
func (a *Agent) setEgressSettings(ctx context.Context, mode string, vpn *egress.VPNConfig) error {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	current := a.egressSettingsLocked()
	next := egress.Settings{Mode: mode, VPN: current.VPN}
	if vpn != nil {
		next.VPN = *vpn
		if err := next.VPN.Validate(); err != nil {
			return err
		}
		if next.VPN.Interface != "" && next.VPN.Interface != current.VPN.Interface {
			names, err := egress.VPNInterfaces(ctx)
			if err != nil {
				return err
			}
			if !slices.Contains(names, next.VPN.Interface) {
				return errors.New("selected VPN interface is unavailable")
			}
		}
	}
	if mode == egress.VPN && !vpnModeAvailable(next.VPN) {
		return egress.ErrVPNUnavailable
	}
	if next == current && vpn == nil {
		return nil
	}
	if err := egress.SaveSettings(a.egressPath, next); err != nil {
		return err
	}
	if next != current {
		a.egressMode, a.egressVPN = next.Mode, next.VPN
		a.egressLast = nil
		a.egressByKey = nil
		if a.routeCheck != nil {
			a.routeCheck.cancel()
		}
		for flow := range a.streams {
			flow.stopLocked()
		}
		a.log.Printf("egress settings updated: mode=%s interface=%q", mode, next.VPN.Interface)
	}
	return nil
}

func vpnModeAvailable(vpn egress.VPNConfig) bool {
	return egress.Supported() && vpn.Ready()
}

// GPT: Resolve strict Linux traffic through the same configured adapter as the website socket.
func (a *Agent) resolveEgress(ctx context.Context, host string, port int, domains string, settings egress.Settings) (string, egress.Route, error) {
	cfg := settings.VPN
	if settings.Mode == egress.VPN && !vpnModeAvailable(cfg) {
		return "", egress.Route{Kind: egress.Unknown}, egress.ErrVPNUnavailable
	}
	if settings.Mode != egress.VPN || cfg.Interface == "" {
		addr, err := a.guard.Resolve(ctx, host, port, domains)
		return addr, egress.Route{}, err
	}
	dnsRoute := egress.Lookup(cfg.DNSAddress())
	if !cfg.Allows(dnsRoute) {
		return "", dnsRoute, egress.ErrVPNUnavailable
	}
	resolver := cfg.Resolver()
	addr, err := a.guard.resolve(ctx, host, port, domains, func(ctx context.Context, name string) ([]net.IPAddr, error) {
		if net.ParseIP(name) == nil {
			name = strings.TrimSuffix(name, ".") + "."
		}
		return resolver.LookupIPAddr(ctx, name)
	})
	if err != nil {
		current := egress.Lookup(cfg.DNSAddress())
		if !dnsRoute.SamePinned(current) {
			return "", current, egress.ErrVPNUnavailable
		}
	}
	return addr, dnsRoute, err
}

func (a *Agent) recordEgressLocked(flow *agentStream, host string, port int, route egress.Route, outcome string) {
	if flow.ctx.Err() != nil {
		return
	}
	next := &protocol.EgressObservation{
		Host: host, Port: port, Interface: route.Interface, Kind: route.Kind,
		Outcome: outcome, CheckedAt: time.Now(),
	}
	a.egressLast = next
	if a.egressByKey == nil {
		a.egressByKey = make(map[string]*protocol.EgressObservation)
	}
	a.egressByKey[flow.keyID] = next
}

func (a *Agent) recordEgress(flow *agentStream, host string, port int, route egress.Route, outcome string) {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	a.recordEgressLocked(flow, host, port, route, outcome)
}

// GPT: End strict streams if the selected physical or VPN interface changes.
func (a *Agent) watchPinnedEgress(flow *agentStream, destination string, host string, port int, initial egress.Route) {
	watch := time.NewTicker(time.Second)
	defer watch.Stop()
	for {
		select {
		case <-flow.ctx.Done():
			return
		case <-watch.C:
			current := egress.Lookup(destination)
			if initial.SamePinned(current) {
				continue
			}
			a.stateMu.Lock()
			if flow.ctx.Err() == nil {
				a.recordEgressLocked(flow, host, port, current, "blocked")
				flow.stopLocked()
				a.log.Printf("egress route changed for %q:%d", host, port)
			}
			a.stateMu.Unlock()
			return
		}
	}
}
