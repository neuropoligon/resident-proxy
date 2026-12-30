package clientui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"exitnode/internal/agent"
	"exitnode/internal/client"
	"exitnode/internal/windowsroute"
)

// GPT: Change executable selection only while protection is off.
func (r *windowsRoute) changeApps(ctx context.Context, view systemRouteView, req routeAction) string {
	if view.Enabled {
		return "stop_before_select"
	}
	program := req.Program
	if req.Action == "pick_app" {
		var err error
		program, err = r.apps.Pick(ctx)
		if err != nil {
			r.log.Printf("Select managed program: %v", err)
			return "app_pick_failed"
		}
		if program == "" {
			return ""
		}
	}
	programs := slices.Clone(view.Programs)
	if req.Action == "remove_app" {
		programs = slices.DeleteFunc(programs, func(path string) bool {
			return strings.EqualFold(path, program)
		})
	} else {
		path, err := windowsroute.ValidateProgram(strings.TrimSpace(program))
		if err != nil {
			return "app_invalid"
		}
		if slices.ContainsFunc(programs, func(p string) bool { return strings.EqualFold(p, path) }) {
			return ""
		}
		if len(programs) >= 8 {
			return "app_limit"
		}
		programs = append(programs, path)
	}
	r.mu.Lock()
	r.view.Programs = programs
	r.mu.Unlock()
	return ""
}

// GPT: Bind a dedicated loopback proxy and verify the application rules before serving.
func (r *windowsRoute) startManaged(ctx context.Context, view systemRouteView, policy *invitePolicyView) string {
	cfg, err := client.InvitationConfig(r.invite)
	if err != nil {
		return "invite_bad"
	}
	guard, err := agent.NewGuard("443")
	if err != nil {
		return "preview_control_failed"
	}
	ln, err := r.apps.Listen(ctx)
	if err != nil {
		r.log.Printf("Managed HTTPS bind: %v", err)
		return "preview_control_failed"
	}
	if err := r.apps.Install(ctx, view.Programs); err != nil {
		_ = ln.Close()
		if errors.Is(err, windowsroute.ErrElevationCanceled) {
			return "elevation_canceled"
		}
		r.log.Printf("Managed HTTPS protection: %v", err)
		state, inspectErr := r.apps.Inspect(context.Background())
		if inspectErr != nil || len(state.Programs) != 0 {
			r.mu.Lock()
			r.view.Enabled, r.view.State = true, "unguarded"
			r.mu.Unlock()
		}
		return "preview_guard_failed"
	}

	bridgeCtx, cancel := context.WithCancel(context.Background())
	run := &windowsRouteRun{
		ctx: bridgeCtx, cancel: cancel, domain: view.Domain, start: time.Now(),
		listener: ln, invite: r.invite, programs: view.Programs, password: view.AppProxyPassword,
	}
	r.run = run
	r.mu.Lock()
	r.view.Enabled, r.view.State, r.view.Policy = true, "changing", policy
	r.mu.Unlock()
	if view.ManagedOnly && !r.apps.Verify(context.WithoutCancel(ctx), run.programs) {
		cancel()
		_ = ln.Close()
		r.run = nil
		r.setResult("unguarded", "failed")
		return "preview_guard_failed"
	}

	mgr := client.NewManager(r.log)
	go func() {
		defer cancel()
		if err := mgr.ServeManagedHTTPSAuthenticated(bridgeCtx, ln, cfg, run.domain, run.password, func(ctx context.Context, host string, port int) (string, error) {
			return guard.Resolve(ctx, host, port, "")
		}); err != nil {
			r.log.Printf("Managed HTTPS proxy: %v", err)
		}
	}()
	r.probe(context.WithoutCancel(ctx), run)
	go r.watch(run)
	return ""
}

func (r *windowsRoute) verifyProtection(ctx context.Context, run *windowsRouteRun) bool {
	if len(run.programs) != 0 {
		return r.apps.Verify(ctx, run.programs)
	}
	return r.hosts.VerifyFirewall(ctx, run.domain, run.addresses)
}

// GPT: Keep the rules after a crash and release them only through an explicit stop.
func (r *windowsRoute) stopManaged(view systemRouteView) string {
	if !view.Enabled {
		return ""
	}
	if err := r.apps.Remove(context.Background()); err != nil {
		if errors.Is(err, windowsroute.ErrElevationCanceled) {
			return "elevation_canceled"
		}
		r.log.Printf("Managed HTTPS rule removal: %v", err)
		r.setResult("unguarded", "failed")
		return "preview_control_failed"
	}
	if r.run != nil {
		r.run.cancel()
		_ = r.run.listener.Close()
		r.run = nil
	}
	if r.retainedFixed {
		r.retainedFixed = false
		r.mu.Lock()
		r.view.Programs = nil
		r.mu.Unlock()
		return r.stop(view)
	}
	r.mu.Lock()
	r.view.Enabled, r.view.State, r.view.Probe, r.view.CheckedAt = false, "off", "", ""
	r.mu.Unlock()
	return ""
}
