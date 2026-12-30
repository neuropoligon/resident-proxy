package agent

import (
	"context"
	"errors"
	"time"

	"exitnode/internal/egress"
	"exitnode/internal/ui"
)

// GPT: Only recommend VPNs that have passed the guarded DNS and HTTPS check.
func (a *Agent) FindVPN(ctx context.Context, host string) (result ui.VPNFinderResult) {
	if !egress.CanConfigureVPN() {
		return ui.VPNFinderResult{Status: "unavailable"}
	}
	ctx, _, status := a.beginRouteCheck(ctx, host, 12*time.Second)
	if status != "" {
		return ui.VPNFinderResult{Status: status}
	}
	defer func() {
		if a.finishRouteCheck(ctx) {
			result = ui.VPNFinderResult{Status: "canceled"}
		}
		a.log.Printf("VPN discovery for %q: status=%s choices=%d", host, result.Status, len(result.Choices))
	}()
	links, err := egress.VPNLinks(ctx)
	if err != nil {
		return ui.VPNFinderResult{Status: "unavailable"}
	}
	if len(links) == 0 {
		return ui.VPNFinderResult{Status: "no_interfaces"}
	}
	result.Status = "no_dns"
	for _, link := range links {
		for _, server := range link.Servers {
			if ctx.Err() != nil {
				break
			}
			result.Status = "no_route"
			config := egress.VPNConfig{Interface: link.Interface, DNS: server}
			settings := egress.Settings{Mode: egress.VPN, VPN: config}
			probeCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
			probe := a.probeHTTPS(probeCtx, settings, ui.EgressCheckResult{Host: host, Mode: egress.VPN})
			cancel()
			if probe.Status == "connected" && probe.Interface == config.Interface {
				result.Choices = append(result.Choices, ui.VPNChoice{VPNConfig: config, Label: link.Label})
				break
			}
		}
	}
	switch {
	case len(result.Choices) > 0:
		result.Status = "found"
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		result.Status = "timeout"
	}
	return result
}
