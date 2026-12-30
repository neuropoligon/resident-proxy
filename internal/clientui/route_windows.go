package clientui

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"exitnode/internal/client"
	"exitnode/internal/protocol"
	"exitnode/internal/routeprofile"
	"exitnode/internal/windowsroute"
)

type windowsRoute struct {
	hosts         *windowsroute.SandboxHosts
	apps          *windowsroute.ManagedApps
	log           *log.Logger
	action        *sync.Mutex
	mu            sync.Mutex
	view          systemRouteView
	invite        routeprofile.Invitation
	run           *windowsRouteRun
	retainedFixed bool
}

type windowsRouteRun struct {
	ctx       context.Context
	cancel    context.CancelFunc
	domain    string
	start     time.Time
	listener  net.Listener
	invite    routeprofile.Invitation
	addresses []string
	programs  []string
	password  string
}

// GPT: Restore the state of any hosts mapping or persistent firewall rules after a crash.
func openWindowsRoute(action *sync.Mutex, logger *log.Logger, preview bool) (routeBackend, error) {
	view := systemRouteView{Preview: preview, ManagedOnly: !preview, State: "off", AppProxy: windowsroute.ManagedProxyAddress}
	if view.ManagedOnly {
		var password [18]byte
		if _, err := rand.Read(password[:]); err != nil {
			return nil, err
		}
		view.AppProxyPassword = hex.EncodeToString(password[:])
	}
	var hosts *windowsroute.SandboxHosts
	var domain string
	var apps *windowsroute.ManagedApps
	var err error
	if preview {
		hosts, domain, err = recoverSandboxRoute(&view)
		if err != nil {
			return nil, err
		}
		apps, err = windowsroute.OpenManagedApps()
	} else {
		apps, err = windowsroute.OpenCurrentUserApps()
	}
	if err != nil {
		if hosts != nil {
			hosts.Close()
		}
		return nil, err
	}
	retained, err := apps.Inspect(context.Background())
	if err != nil {
		apps.Close()
		if hosts != nil {
			hosts.Close()
		}
		return nil, err
	}
	if len(retained.Programs) != 0 {
		view.Programs, view.Enabled, view.State = retained.Programs, true, "unguarded"
		if retained.Effective {
			view.State = "blocked"
		}
		logger.Printf("Windows managed route: retained protection for %d applications", len(retained.Programs))
	}
	return &windowsRoute{hosts: hosts, apps: apps, log: logger, action: action, view: view, retainedFixed: domain != "" && len(retained.Programs) != 0}, nil
}

// GPT: Keep the hosts-based route exclusive to the elevated Sandbox preview.
func recoverSandboxRoute(view *systemRouteView) (*windowsroute.SandboxHosts, string, error) {
	hosts, err := windowsroute.OpenSandboxHosts()
	if err != nil {
		return nil, "", err
	}
	domain, err := hosts.Selected()
	if err != nil {
		hosts.Close()
		return nil, "", err
	}
	firewall, err := hosts.InspectFirewall()
	if err != nil || domain != "" && firewall.Domain != "" && domain != firewall.Domain {
		hosts.Close()
		if err == nil {
			err = errors.New("Windows route hosts and firewall entries disagree")
		}
		return nil, "", err
	}
	if domain == "" {
		domain = firewall.Domain
	}
	if domain != "" {
		view.Domain, view.State, view.Enabled = domain, "unguarded", true
		if firewall.Effective {
			view.State = "blocked"
		}
	}
	return hosts, domain, nil
}

func (r *windowsRoute) status() systemRouteView {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.view
}

func (r *windowsRoute) close() {
	if r.run != nil {
		r.run.cancel()
		_ = r.run.listener.Close()
	}
	r.apps.Close()
	if r.hosts != nil {
		r.hosts.Close()
	}
}

// GPT: Keep application selection under the route panel's existing private POST protection.
func (r *windowsRoute) execute(ctx context.Context, req routeAction) string {
	view := r.status()
	switch req.Action {
	case "invite":
		if view.Enabled {
			return "stop_before_select"
		}
		if view.Preview && req.Invite != nil && req.Invite.Version == protocol.LANInvitationVersion {
			return "invite_bad"
		}
		policy, code := fetchWindowsPolicy(ctx, req.Invite)
		if code != "" {
			return code
		}
		r.invite = *req.Invite
		r.mu.Lock()
		r.view.Policy, r.view.Owner, r.view.Domain = policy, policy.Owner, ""
		r.view.LANAddress = req.Invite.Address
		r.mu.Unlock()
	case "select":
		if view.Enabled {
			return "stop_before_select"
		}
		if view.Policy == nil || !slices.Contains(view.Policy.Domains, req.Domain) {
			return "domain_not_allowed"
		}
		r.mu.Lock()
		r.view.Domain = req.Domain
		r.mu.Unlock()
	case "add_app", "pick_app", "remove_app":
		return r.changeApps(ctx, view, req)
	case "start":
		return r.start(ctx, view)
	case "stop":
		if len(view.Programs) != 0 {
			return r.stopManaged(view)
		}
		return r.stop(view)
	case "probe":
		if r.run == nil {
			return "not_ready"
		}
		if !r.verifyProtection(ctx, r.run) {
			r.setResult("unguarded", "failed")
			return "preview_guard_failed"
		}
		r.probe(ctx, r.run)
	default:
		return "bad_request"
	}
	return ""
}

// GPT: Trust owner terms only after the authenticated invitation reaches the owner.
func fetchWindowsPolicy(ctx context.Context, invite *routeprofile.Invitation) (*invitePolicyView, string) {
	if invite == nil || invite.Version == 0 {
		return nil, "invite_bad"
	}
	cfg, err := client.InvitationConfig(*invite)
	if err != nil {
		return nil, "invite_bad"
	}
	host := ""
	if invite.Version == 1 {
		relay, port, err := net.SplitHostPort(invite.Server)
		n, numberErr := strconv.Atoi(port)
		host = strings.ToLower(strings.TrimSuffix(relay, "."))
		if err != nil || numberErr != nil || n < 1 || n > 65535 || !routeprofile.ValidDomain(host) {
			return nil, "invite_bad"
		}
	}
	policy, err := client.QueryPolicyWithConfig(ctx, cfg)
	if err != nil {
		if invite.Version == protocol.LANInvitationVersion {
			return nil, "lan_unavailable"
		}
		return nil, "policy_unavailable"
	}
	policy.Domains = slices.DeleteFunc(policy.Domains, func(domain string) bool {
		return domain == host || !routeprofile.ValidDomain(domain)
	})
	return &invitePolicyView{Policy: policy, CheckedAt: time.Now().Format(time.RFC3339Nano)}, ""
}

// GPT: Block direct traffic before publishing the verified loopback route.
func (r *windowsRoute) start(ctx context.Context, view systemRouteView) string {
	if view.Enabled {
		return "stop_before_select"
	}
	if view.ManagedOnly && len(view.Programs) == 0 {
		return "app_required"
	}
	if view.Domain == "" || view.Policy == nil {
		return "domain_not_allowed"
	}
	policy, code := fetchWindowsPolicy(ctx, &r.invite)
	if code != "" {
		return code
	}
	if policy.Owner != view.Owner {
		return "invite_mismatch"
	}
	if !slices.Contains(policy.Domains, view.Domain) {
		return "domain_not_allowed"
	}

	if len(view.Programs) != 0 {
		return r.startManaged(ctx, view, policy)
	}

	addresses, err := windowsroute.GuardAddresses(ctx, view.Domain, r.invite.Server)
	if err != nil {
		r.log.Printf("Windows direct protection for %s: %v", view.Domain, err)
		return "preview_guard_failed"
	}
	ln, err := windowsroute.Listen(ctx)
	if err != nil {
		r.log.Printf("Windows route bind: %v", err)
		return "preview_control_failed"
	}
	if err := r.hosts.InstallFirewall(ctx, view.Domain, addresses); err != nil {
		_ = ln.Close()
		r.log.Printf("Windows direct protection setup: %v", err)
		r.retainFirewallState()
		return "preview_guard_failed"
	}
	if err := r.hosts.Apply(view.Domain); err != nil {
		_ = ln.Close()
		if cleanupErr := r.hosts.RemoveFirewall(view.Domain); cleanupErr != nil {
			r.log.Printf("Windows direct protection rollback: %v", cleanupErr)
			r.retainFirewallState()
		}
		r.log.Printf("Windows route apply: %v", err)
		if errors.Is(err, windowsroute.ErrHostConflict) {
			return "preview_hosts_conflict"
		}
		return "preview_control_failed"
	}
	bridgeCtx, cancel := context.WithCancel(context.Background())
	run := &windowsRouteRun{ctx: bridgeCtx, cancel: cancel, domain: view.Domain, start: time.Now(), listener: ln, invite: r.invite, addresses: addresses}
	r.run = run
	r.mu.Lock()
	r.view.Enabled, r.view.State, r.view.Policy = true, "changing", policy
	r.mu.Unlock()

	mgr := client.NewManager(r.log)
	cfg := client.Config{Server: r.invite.Server, Key: r.invite.Key, TLS: true}
	go func() {
		if err := mgr.ServeFixedHTTPS(bridgeCtx, ln, cfg, view.Domain); err != nil {
			r.log.Printf("Windows route bridge: %v", err)
			cancel()
		}
	}()
	if err := r.hosts.Flush(); err != nil {
		r.log.Printf("Windows route DNS flush: %v", err)
		_ = r.stop(r.status())
		return "preview_control_failed"
	}

	if !windowsDNSMatches(ctx, run.domain) {
		_ = r.stop(r.status())
		return "preview_dns_failed"
	}
	r.probe(ctx, run)
	go r.watch(run)
	return ""
}

// GPT: Offer explicit cleanup if installing or rolling back the firewall was interrupted.
func (r *windowsRoute) retainFirewallState() {
	firewall, err := r.hosts.InspectFirewall()
	if err == nil && firewall.Domain == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.view.Enabled, r.view.State = true, "unguarded"
}

// GPT: Restore DNS and the listener before allowing direct traffic again.
func (r *windowsRoute) stop(view systemRouteView) string {
	if !view.Enabled {
		return ""
	}
	domain, err := r.hosts.Selected()
	if err == nil && domain != "" {
		err = r.hosts.Remove(view.Domain)
	}
	if err != nil {
		r.log.Printf("Windows route restore: %v", err)
		r.setResult("blocked", "failed")
		return "preview_control_failed"
	}
	if err := r.hosts.Flush(); err != nil {
		r.log.Printf("Windows route restore DNS: %v", err)
		r.setResult("blocked", "failed")
		return "preview_control_failed"
	}
	if r.run != nil {
		r.run.cancel()
		_ = r.run.listener.Close()
		r.run = nil
	}
	if err := r.hosts.RemoveFirewall(view.Domain); err != nil {
		r.log.Printf("Windows direct protection removal: %v", err)
		r.setResult("unguarded", "failed")
		return "preview_control_failed"
	}
	r.mu.Lock()
	r.view.Enabled, r.view.State, r.view.Probe, r.view.CheckedAt = false, "off", "", ""
	if r.view.Policy == nil {
		r.view.Domain = ""
	}
	r.mu.Unlock()
	return ""
}

func (r *windowsRoute) setResult(state, result string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.view.State, r.view.Probe, r.view.CheckedAt = state, result, time.Now().Format(time.RFC3339)
}
